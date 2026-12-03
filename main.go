package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const maxSize = 1024 * 1024

type Finding struct {
	File    string
	Line    int
	Rule    string
	Preview string
}

type Detector interface {
	Name() string
	Find(string) (string, bool)
}

type awsDetector struct{}

var awsPattern = regexp.MustCompile(`\bAKIA[A-Z0-9]{16}\b`)

func (a awsDetector) Name() string {
	return "aws_access_key"
}

func (a awsDetector) Find(line string) (string, bool) {
	key := awsPattern.FindString(line)
	if key != "" {
		return key, true
	}
	return key, false
}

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
		_, value, ok := extractValue(currentLine)
		if !ok {
			continue
		}
		rule, ok := awsDetect(value)
		if !ok {
			continue
		}
		finding := Finding{
			File:    path,
			Line:    lineNum,
			Rule:    rule,
			Preview: maskValue(value),
		}
		findings = append(findings, finding)
	}
	err = scanner.Err()
	if err != nil {
		return findings, err
	}
	return findings, nil
}

func scanFolder(root string) ([]Finding, []error, error) {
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

func awsDetect(value string) (string, bool) {
	if len(value) == 20 && strings.HasPrefix(value, "AKIA") {
		for _, c := range value[4:] {
			if !((c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
				return "", false
			}
		}
		return "aws_access_key", true
	}
	return "", false
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: leakseer <folder>")
		os.Exit(2)
	}
	folderFindings, allErr, err := scanFolder(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Println("Folder findings:", len(folderFindings))
	for _, finding := range folderFindings {
		fmt.Printf("%s:%d  %s  %s\n", finding.File, finding.Line, finding.Rule, finding.Preview)
	}
	for _, e := range allErr {
		fmt.Fprintln(os.Stderr, e)
	}
}
