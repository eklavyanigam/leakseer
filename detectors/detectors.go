package detectors

type Detector interface {
	Name() string
	Find(string) (string, bool)
}

func All() []Detector {
	return []Detector{AWSDetector{}, GitHubDetector{}}
}
