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
