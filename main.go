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

func scanFolder(root string) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}
		fmt.Println(path)
		return nil
	})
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
	err = scanFolder("testdata/walk")
	if err != nil {
		panic(err)
	}
}
