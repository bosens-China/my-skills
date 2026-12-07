package main

import (
	"fmt"
	"os"

	"github.com/bosens-china/my-skills/packages/file-line-audit/internal/audit"
)

func main() {
	result, err := audit.Run(audit.Options{
		Args: os.Args[1:],
		Cwd:  ".",
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "line-audit failed: %v\n", err)
		os.Exit(audit.ExitError)
	}

	if result.Output != "" {
		fmt.Println(result.Output)
	}

	os.Exit(result.ExitCode)
}
