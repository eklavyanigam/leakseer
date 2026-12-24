package detectors

import (
	"strings"
	"testing"
)

func TestGitHubDetectorFind(t *testing.T) {
	d := GitHubDetector{}

	tok := "ghp_" + strings.Repeat("FAKE", 9)

	tests := []struct {
		line      string
		wantMatch string
		wantFound bool
	}{
		{tok, tok, true},
		{"GITHUB_TOKEN=" + tok, tok, true},
		{tok[:len(tok)-1], "", false},
		{tok + "A", "", false},
		{"ghx_" + strings.Repeat("FAKE", 9), "", false},
		{"x" + tok, "", false},
		{tok + "x", "", false},
		{"your_token_here", "", false},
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
