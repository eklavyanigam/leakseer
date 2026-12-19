package scanner

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/eklavyanigam/leakseer/detectors"
)

type Finding struct {
	File    string
	Line    int
	Rule    string
	Preview string
}

const maxSize = 1024 * 1024

func scanFile(path string) ([]Finding, error) {
	findings := []Finding{}
	lineNum := 0
	f, err := os.Open(path)
	if err != nil {
		return findings, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lineNum++
		currentLine := scanner.Text()
		for _, d := range detectors.All() {
			match, ok := d.Find(currentLine)
			if ok {
				finding := Finding{
					File:    path,
					Line:    lineNum,
					Rule:    d.Name(),
					Preview: maskValue(match),
				}
				findings = append(findings, finding)
			}
		}
	}
	err = scanner.Err()
	if err != nil {
		return findings, err
	}
	return findings, nil
}

func ScanFolder(root string) ([]Finding, []error, error) {
	findings := []Finding{}
	scanErrors := []error{}
	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == root {
				return err
			}
			wrapped := fmt.Errorf("Walking %s: %w", path, err)
			scanErrors = append(scanErrors, wrapped)
			return nil
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") && (path != root) {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			wrapped := fmt.Errorf("Reading File %s: %w", path, err)
			scanErrors = append(scanErrors, wrapped)
			return nil
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		if info.Size() > maxSize {
			wrapped := fmt.Errorf("Skipping %s file, size too large %d bytes", path, info.Size())
			scanErrors = append(scanErrors, wrapped)
			return nil
		}
		findingsFile, err := scanFile(path)
		findings = append(findings, findingsFile...)
		if err != nil {
			wrapped := fmt.Errorf("Scanning File %s: %w", path, err)
			scanErrors = append(scanErrors, wrapped)
			return nil
		}
		return nil
	})
	return findings, scanErrors, walkErr
}

func maskValue(value string) string {
	if len(value) <= 12 {
		return "****"
	} else {
		return value[0:4] + "****"
	}
}

func extractValue(line string) (string, string, bool) {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "#")
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "export ")
	key, value, found := strings.Cut(line, "=")
	if !found {
		return "", "", false
	}
	key = strings.TrimSpace(key)
	value = strings.TrimSpace(value)
	value = strings.Trim(value, `"'`)
	if key == "" || value == "" {
		return "", "", false
	}
	return key, value, true
}
