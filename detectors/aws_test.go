package detectors

import "testing"

func TestAwsDetectorFind(t *testing.T) {
	d := AWSDetector{}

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
