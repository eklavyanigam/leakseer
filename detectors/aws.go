package detectors

import "regexp"

func (a AWSDetector) Name() string {
	return "aws_access_key"
}

func (a AWSDetector) Find(line string) (string, bool) {
	key := awsPattern.FindString(line)
	if key != "" {
		return key, true
	}
	return key, false
}

type AWSDetector struct{}

var awsPattern = regexp.MustCompile(`\bAKIA[A-Z0-9]{16}\b`)
