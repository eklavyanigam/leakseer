package detectors

import "regexp"

func (a GitHubDetector) Name() string {
	return "github_token"
}

func (a GitHubDetector) Find(line string) (string, bool) {
	key := githubPattern.FindString(line)
	if key != "" {
		return key, true
	}
	return key, false
}

type GitHubDetector struct{}

var githubPattern = regexp.MustCompile(`\bghp_[A-Za-z0-9]{36}\b`)
