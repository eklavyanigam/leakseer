package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fakeKeyLine = "AWS_ACCESS_KEY_ID=AKIAFAKEFAKEFAKEFAKE\n"

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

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

func TestAwsDetectorFind(t *testing.T) {
	d := awsDetector{}

	tests := []struct {
		line      string
		wantMatch string
		wantFound bool
	}{
		{"AWS_ACCESS_KEY_ID=AKIAFAKEFAKEFAKEFAKE", "AKIAFAKEFAKEFAKEFAKE", true},
		{"# AWS=AKIAIOSFODNN7EXAMPLE", "AKIAIOSFODNN7EXAMPLE", true},
		{`{"key": "AKIAFAKEFAKEFAKEFAKE"}`, "AKIAFAKEFAKEFAKEFAKE", true},
		{"AKIAIOSFODNN7EXAMPLEE", "", false},
		{"AKIAiOSFODNN7EXAMPLE", "", false},
		{"xAKIAFAKEFAKEFAKEFAKE", "", false},
		{"your_api_key_here", "", false},
	}

	for _, tc := range tests {
		got, found := d.Find(tc.line)
		if found != tc.wantFound {
			t.Errorf("Find(%q): got found=%v, want %v", tc.line, found, tc.wantFound)
		}
		if got != tc.wantMatch {
			t.Errorf("Find(%q): got match %q, want %q", tc.line, got, tc.wantMatch)
		}
	}
}

func TestScanFolderFixture(t *testing.T) {
	findings, scanErrs, err := scanFolder("testdata/walk")
	if err != nil {
		t.Fatalf("scanFolder returned a fatal error: %v", err)
	}
	if len(scanErrs) != 0 {
		t.Errorf("got %d collected errors, want 0: %v", len(scanErrs), scanErrs)
	}
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want %d", len(findings), 1)
	}
	if findings[0].Line != 1 {
		t.Errorf("got line %d, want %d", findings[0].Line, 1)
	}
	if !strings.HasSuffix(findings[0].File, "c.txt") {
		t.Errorf("got file %q, want a path ending in c.txt", findings[0].File)
	}
}

func TestScanFolderMessy(t *testing.T) {
	root := t.TempDir()

	writeFile(t, filepath.Join(root, "a", "b", "key.env"), fakeKeyLine)
	writeFile(t, filepath.Join(root, ".git", "config"), fakeKeyLine)
	writeFile(t, filepath.Join(root, "node_modules", "x.txt"), fakeKeyLine)
	writeFile(t, filepath.Join(root, "empty.txt"), "")
	writeFile(t, filepath.Join(root, "big.txt"), strings.Repeat("a\n", maxSize/2+1))

	wantErrors := 1 // the oversized file
	canTestPermissions := os.Geteuid() != 0
	if canTestPermissions {
		locked := filepath.Join(root, "locked.txt")
		writeFile(t, locked, fakeKeyLine)
		if err := os.Chmod(locked, 0); err != nil {
			t.Fatalf("chmod: %v", err)
		}
		wantErrors = 2 // the oversized file and the unreadable file
	}

	findings, scanErrs, err := scanFolder(root)
	if err != nil {
		t.Fatalf("scanFolder returned a fatal error: %v", err)
	}
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want %d: %v", len(findings), 1, findings)
	}
	if !strings.Contains(findings[0].File, "key.env") {
		t.Errorf("got file %q, want a path containing key.env", findings[0].File)
	}
	if len(scanErrs) != wantErrors {
		t.Errorf("got %d collected errors, want %d: %v", len(scanErrs), wantErrors, scanErrs)
	}

	if canTestPermissions {
		sawPermission := false
		for _, e := range scanErrs {
			if errors.Is(e, fs.ErrPermission) {
				sawPermission = true
			}
		}
		if !sawPermission {
			t.Errorf("no collected error wraps fs.ErrPermission: %v", scanErrs)
		}
	}
}

func TestScanFolderRootNamedNodeModules(t *testing.T) {
	root := filepath.Join(t.TempDir(), "node_modules")
	writeFile(t, filepath.Join(root, "x.txt"), fakeKeyLine)

	findings, scanErrs, err := scanFolder(root)
	if err != nil {
		t.Fatalf("scanFolder returned a fatal error: %v", err)
	}
	if len(scanErrs) != 0 {
		t.Errorf("got %d collected errors, want 0: %v", len(scanErrs), scanErrs)
	}
	if len(findings) != 1 {
		t.Errorf("got %d findings, want %d", len(findings), 1)
	}
}

func TestScanFolderBadRoot(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist")

	_, _, err := scanFolder(missing)
	if err == nil {
		t.Fatalf("got nil error for a missing root, want a fatal error")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got error %v, want one that wraps fs.ErrNotExist", err)
	}
}
