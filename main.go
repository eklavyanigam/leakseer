package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Finding struct {
	File    string
	Line    int
	Rule    string
	Preview string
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

func scanFolder(root string) ([]Finding, error, []error) {
	findings := []Finding{}
	scanErrors := []error{}
	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			scanErrors = append(scanErrors, err)
			return nil
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		findingsFile, err := scanFile(path)
		if err != nil {
			scanErrors = append(scanErrors, err)
			return nil
		}
		findings = append(findings, findingsFile...)
		return nil
	})
	return findings, walkErr, scanErrors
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
	findings, err := scanFile("testdata/sample.env")
	if err != nil {
		panic(err)
	}
	fmt.Println("Number of findings:", len(findings))
	for _, finding := range findings {
		fmt.Printf("%s:%d  %s  %s\n", finding.File, finding.Line, finding.Rule, finding.Preview)
	}
	folderFindings, err, errors := scanFolder("testdata/walk")
	if err != nil {
		panic(err)
	}
	fmt.Println("Folder findings:", len(folderFindings))
	fmt.Println(errors)
}
