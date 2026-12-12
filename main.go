// ParcelLedger reconciles courier COD remittances using integer paise.
package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Shipment struct {
	ID    string
	Paise int64
}
type Discrepancy struct {
	ID       string `json:"id"`
	Expected int64  `json:"expected_paise"`
	Received int64  `json:"received_paise"`
	Status   string `json:"status"`
}
type Summary struct {
	Expected   int64         `json:"expected_paise"`
	Received   int64         `json:"received_paise"`
	Difference int64         `json:"difference_paise"`
	Matched    int           `json:"matched"`
	Exceptions []Discrepancy `json:"exceptions"`
}

var idPattern = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_-]{0,59}$")

const maxRows = 100000

func amount(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	parts := strings.Split(s, ".")
	if len(parts) > 2 || len(parts[0]) == 0 || len(parts[0]) > 9 {
		return 0, errors.New("amount outside allowed INR format")
	}
	for _, part := range parts {
		for _, c := range part {
			if c < '0' || c > '9' {
				return 0, errors.New("amount must be nonnegative INR without currency, commas or exponents")
			}
		}
	}
	rupees, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, err
	}
	var paise int64
	if len(parts) == 2 {
		frac := parts[1]
		if len(frac) == 1 {
			frac += "0"
		}
		if len(frac) != 2 {
			return 0, errors.New("use at most two decimal places")
		}
		paise, err = strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return 0, err
		}
	}
	return rupees*100 + paise, nil
}

func readRows(r io.Reader, amountHeader string) (map[string]Shipment, error) {
	// Strip a UTF-8 BOM before CSV parsing so a quoted first header is valid.
	input := bufio.NewReader(r)
	if prefix, _ := input.Peek(3); string(prefix) == "\ufeff" {
		_, _ = input.Discard(3)
	}
	reader := csv.NewReader(input)
	reader.FieldsPerRecord = 2
	header, err := reader.Read()
	if err != nil {
		return nil, err
	}
	if header[0] != "shipment_id" || header[1] != amountHeader {
		return nil, fmt.Errorf("expected header shipment_id,%s", amountHeader)
	}
	data := make(map[string]Shipment)
	firstLine := make(map[string]int)
	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		i, _ := reader.FieldPos(0)
		if len(data) >= maxRows {
			return nil, errors.New("too many CSV rows")
		}
		id := strings.TrimSpace(row[0])
		if !idPattern.MatchString(id) {
			return nil, fmt.Errorf("row %d: invalid shipment ID", i)
		}
		if first, exists := firstLine[id]; exists {
			return nil, fmt.Errorf("row %d: duplicate shipment ID (first seen on row %d)", i, first)
		}
		n, err := amount(row[1])
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", i, err)
		}
		firstLine[id] = i
		data[id] = Shipment{id, n}
	}
	return data, nil
}

func check(expected, received map[string]Shipment) Summary {
	result := Summary{Exceptions: []Discrepancy{}}
	keys := make(map[string]bool)
	for k, s := range expected {
		keys[k] = true
		result.Expected += s.Paise
	}
	for k, s := range received {
		keys[k] = true
		result.Received += s.Paise
	}
	result.Difference = result.Expected - result.Received
	ordered := make([]string, 0, len(keys))
	for k := range keys {
		ordered = append(ordered, k)
	}
	sort.Strings(ordered)
	for _, id := range ordered {
		e, haveExpected := expected[id]
		r, haveReceived := received[id]
		status := ""
		switch {
		case !haveExpected:
			status = "unexpected"
		case !haveReceived:
			status = "missing"
		case e.Paise > r.Paise:
			status = "short"
		case e.Paise < r.Paise:
			status = "over"
		default:
			result.Matched++
		}
		if status != "" {
			result.Exceptions = append(result.Exceptions, Discrepancy{id, e.Paise, r.Paise, status})
		}
	}
	return result
}

func input(path, header string) (map[string]Shipment, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 16<<20 {
		return nil, errors.New("input must be a regular CSV file no larger than 16 MiB")
	}
	return readRows(io.LimitReader(f, 16<<20), header)
}

func writeExceptions(out io.Writer, result Summary) error {
	w := csv.NewWriter(out)
	if err := w.Write([]string{"shipment_id", "status", "expected_paise", "received_paise", "difference_paise"}); err != nil {
		return err
	}
	for _, x := range result.Exceptions {
		row := []string{x.ID, x.Status, strconv.FormatInt(x.Expected, 10), strconv.FormatInt(x.Received, 10), strconv.FormatInt(x.Expected-x.Received, 10)}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

func run(argv []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("parcelledger", flag.ContinueOnError)
	fs.SetOutput(stderr)
	exp := fs.String("expected", "", "expected CSV")
	rec := fs.String("received", "", "received CSV")
	format := fs.String("format", "json", "report format (json or csv)")
	strict := fs.Bool("strict", false, "return exit code 1 when discrepancies exist")
	if err := fs.Parse(argv); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if (*format != "json" && *format != "csv") || *exp == "" || *rec == "" || fs.NArg() != 0 {
		fmt.Fprintln(stderr, "usage: parcelledger -expected expected.csv -received received.csv [-strict] [-format json|csv]")
		return 2
	}
	a, err := input(*exp, "expected_inr")
	if err != nil {
		fmt.Fprintln(stderr, "Expected CSV:", err)
		return 2
	}
	b, err := input(*rec, "received_inr")
	if err != nil {
		fmt.Fprintln(stderr, "Received CSV:", err)
		return 2
	}
	result := check(a, b)
	if *format == "csv" {
		err = writeExceptions(stdout, result)
	} else {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		err = enc.Encode(result)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if *strict && len(result.Exceptions) > 0 {
		return 1
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
