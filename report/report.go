package report

import (
	"fmt"
	"os"

	"github.com/eklavyanigam/leakseer/scanner"
)

func PrintFindings(folderFindings []scanner.Finding) {
	fmt.Println("Folder findings:", len(folderFindings))
	for _, finding := range folderFindings {
		fmt.Printf("%s:%d  %s  %s\n", finding.File, finding.Line, finding.Rule, finding.Preview)
	}
}

func PrintErrors(folderErrors []error) {
	for _, e := range folderErrors {
		fmt.Fprintln(os.Stderr, e)
	}
}
