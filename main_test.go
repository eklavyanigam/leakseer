package main

import "testing"

func TestScanFile(t *testing.T) {
	findings, err := scanFile("testdata/sample.env")
	if err != nil {
		t.Fatalf("scanFile returned an error: %v", err)
	}
	if len(findings) != 2 {
		t.Fatalf("got %d findings, want %d", len(findings), 2)
	}

	wantLines := []int{4, 5}
	for i, f := range findings {
		if f.Line != wantLines[i] {
			t.Errorf("finding %d: got line %d, want %d", i, f.Line, wantLines[i])
		}
		if f.Rule != "aws_access_key" {
			t.Errorf("finding %d: got rule %q, want %q", i, f.Rule, "aws_access_key")
		}
		if f.Preview != "AKIA****" {
			t.Errorf("finding %d: got preview %q, want %q", i, f.Preview, "AKIA****")
		}
	}
}
