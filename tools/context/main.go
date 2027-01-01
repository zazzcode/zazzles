// Command context verifies a local Zazzles checkout and reduces client usage to numeric records.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

func run(args []string, in io.Reader, out, diagnostics io.Writer) int {
	var result any
	var err error
	switch {
	case (len(args) == 2 || len(args) == 4 && args[2] == "--root") && args[0] == "doctor" && args[1] == "--json":
		root, cwdErr := os.Getwd()
		if cwdErr != nil || len(args) == 4 && args[3] != root {
			fmt.Fprintln(diagnostics, "working directory differs from assigned root")
			return 2
		}
		result, err = inspect(root, execute)
	case len(args) == 2 && args[0] == "usage":
		result, err = readUsage(args[1], in)
	case len(args) > 0 && args[0] == "collect":
		result, err = collect(args[1:], in)
	case len(args) > 0 && args[0] == "docs":
		result, err = lookupDocs(args[1:])
	default:
		fmt.Fprintln(diagnostics, "usage: zazz-context doctor --json [--root PATH] | usage codex | usage claude | collect [options] | docs COLLECTION QUERY [--expand]")
		return 2
	}
	if err != nil {
		// Diagnostics must never include client data or subprocess output.
		fmt.Fprintln(diagnostics, err)
		if errors.Is(err, errSearch) {
			return 3
		}
		return 2
	}
	if json.NewEncoder(out).Encode(result) != nil {
		fmt.Fprintln(diagnostics, "cannot write result")
		return 3
	}
	return 0
}
