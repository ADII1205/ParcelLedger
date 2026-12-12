package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDecimal(t *testing.T) {
	for s, n := range map[string]int64{"10": 1000, " 1.2 ": 120, "0.05": 5, "999999999.99": 99999999999} {
		got, e := amount(s)
		if got != n || e != nil {
			t.Fatalf("amount(%q)=%d, %v", s, got, e)
		}
	}
	for _, s := range []string{"-1", "1.000", "2e4", "NaN", "1,000", "4.", "+3", "1000000000"} {
		if _, e := amount(s); e == nil {
			t.Fatalf("accepted %q", s)
		}
	}
}
func TestReconcile(t *testing.T) {
	a, e := readRows(strings.NewReader("shipment_id,expected_inr\nS-1,0.10\nS-2,12.50\nS-3,4"), "expected_inr")
	if e != nil {
		t.Fatal(e)
	}
	b, e := readRows(strings.NewReader("shipment_id,received_inr\nS-1,0.10\nS-2,12.49\nS-4,3"), "received_inr")
	if e != nil {
		t.Fatal(e)
	}
	s := check(a, b)
	if s.Matched != 1 || s.Difference != 101 || len(s.Exceptions) != 3 {
		t.Fatalf("bad result: %+v", s)
	}
	for i, status := range []string{"short", "missing", "unexpected"} {
		if s.Exceptions[i].Status != status {
			t.Fatalf("order/status: %+v", s.Exceptions)
		}
	}
}
func TestDuplicateAndStrict(t *testing.T) {
	_, e := readRows(strings.NewReader("shipment_id,expected_inr\nX,1\nX,2"), "expected_inr")
	if e == nil {
		t.Fatal("duplicate accepted")
	}
	var out, err bytes.Buffer
	status := run([]string{"-expected", "examples/expected.csv", "-received", "examples/received.csv", "-strict"}, &out, &err)
	if status != 1 || !strings.Contains(out.String(), "unexpected") || err.Len() > 0 {
		t.Fatalf("status=%d out=%s err=%s", status, out.String(), err.String())
	}
}

func TestOffsettingExceptions(t *testing.T) {
	expected := map[string]Shipment{"A": {ID: "A", Paise: 1000}, "B": {ID: "B", Paise: 1000}}
	received := map[string]Shipment{"A": {ID: "A", Paise: 1200}, "B": {ID: "B", Paise: 800}}
	s := check(expected, received)
	if s.Difference != 0 || s.Matched != 0 || len(s.Exceptions) != 2 {
		t.Fatalf("balanced totals hid exceptions: %+v", s)
	}
	if s.Exceptions[0].ID != "A" || s.Exceptions[0].Status != "over" || s.Exceptions[1].ID != "B" || s.Exceptions[1].Status != "short" {
		t.Fatalf("unexpected exception order or status: %+v", s.Exceptions)
	}
}

func TestBOMBeforeHeader(t *testing.T) {
	for _, header := range []string{"shipment_id,expected_inr", `"shipment_id","expected_inr"`} {
		input := "\ufeff" + header + "\r\nS-1,12.34\r\n"
		rows, err := readRows(strings.NewReader(input), "expected_inr")
		if err != nil || rows["S-1"].Paise != 1234 {
			t.Fatalf("header %q: got %v, %v", header, rows, err)
		}
	}
}

func TestCSVReport(t *testing.T) {
	args := []string{"-expected", "examples/expected.csv", "-received", "examples/received.csv", "-strict", "-format"}
	var out, stderr bytes.Buffer
	status := run(append(args, "csv"), &out, &stderr)
	want := "shipment_id,status,expected_paise,received_paise,difference_paise\n" +
		"S-101,short,52050,50050,2000\nS-102,missing,24900,0,24900\n" +
		"S-103,over,17500,18000,-500\nS-104,unexpected,0,9900,-9900\n"
	if status != 1 || out.String() != want || stderr.Len() != 0 {
		t.Fatalf("status=%d out=%s err=%s", status, out.String(), stderr.String())
	}
	out.Reset()
	if run(append(args, "unknown"), &out, &stderr) != 2 || out.Len() != 0 {
		t.Fatal("invalid report format accepted")
	}
	if err := writeExceptions(&out, Summary{}); err != nil || strings.Count(out.String(), "\n") != 1 {
		t.Fatalf("expected header only, got %s, %v", out.String(), err)
	}
}

func TestPhysicalSourceRows(t *testing.T) {
	prefix := "shipment_id,expected_inr\n\nX,1\n\n"
	_, err := readRows(strings.NewReader(prefix+"X,2"), "expected_inr")
	if err == nil || !strings.Contains(err.Error(), "row 5: duplicate shipment ID (first seen on row 3)") {
		t.Fatalf("wrong duplicate locations: %v", err)
	}
	_, err = readRows(strings.NewReader(prefix+"Y,invalid"), "expected_inr")
	if err == nil || !strings.Contains(err.Error(), "row 5:") {
		t.Fatalf("wrong amount location: %v", err)
	}
}
