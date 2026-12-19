package main

import (
	"fmt"
	"os"

	"github.com/eklavyanigam/leakseer/report"
	"github.com/eklavyanigam/leakseer/scanner"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: leakseer <folder>")
		os.Exit(2)
	}

	folderFindings, allErr, err := scanner.ScanFolder(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	report.PrintFindings(folderFindings)
	report.PrintErrors(allErr)
}
