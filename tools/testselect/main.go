/*
Command testselect chooses the Go test packages a change can affect and groups them
by area for the CI test jobs.

It identifies documentation-only diffs before loading the Go package graph.
For other changes it uses go list (test imports included), embedded files, and
paths each package's tests read outside their own directory. It prints every
selected package and its reason. A package on the reviewed list in select.go
that is selected only by non-Go files its tests read runs only the tests that
read them, with the -run pattern printed. With -all, or when selection is
uncertain, it selects every package. With -push only a verified documentation
diff narrows it.

Usage:

	go run ./tools/testselect -base <commit> -head <commit> [-github-output <file>]
	go run ./tools/testselect -push -base <commit> -head <commit> [-github-output <file>]
	go run ./tools/testselect -all [-github-output <file>]
	go run ./tools/testselect -reads
*/
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	os.Exit(run(".", os.Args[1:], os.Stdout, os.Stderr))
}

func run(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("testselect", flag.ContinueOnError)
	flags.SetOutput(stderr)
	base := flags.String("base", "", "base commit of the change")
	head := flags.String("head", "HEAD", "head commit of the change")
	all := flags.Bool("all", false, "select every package")
	push := flags.Bool("push", false, "select every package unless an ancestor diff contains only documentation")
	reads := flags.Bool("reads", false, "list what each package's tests read outside its directory, then exit")
	output := flags.String("github-output", "", "append the matrix to this GitHub Actions output file")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: go run ./tools/testselect [-push] -base <commit> [-head <commit>] | -all [-github-output <file>] | -reads")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *reads && flags.NArg() == 0 && *base == "" && !*all && !*push {
		m, err := loadModule(dir)
		if err != nil {
			fmt.Fprintf(stderr, "testselect: %v\n", err)
			return 1
		}
		m.printReads(stdout)
		return 0
	}
	if flags.NArg() != 0 || *reads || (*all && (*base != "" || *push)) || (!*all && !*push && *base == "") {
		flags.Usage()
		return 2
	}

	sel := planSelection(dir, *base, *head, *all, *push, stderr)
	sel.print(stdout)
	{
		c := sel.checks(dir)
		fmt.Fprintf(stdout, "checks: gofmt %q; go vet %q; shipped assets lint %t; installer syntax %t; documentation guard %t; evaluation tests %t\n",
			c.GoFiles, c.Vet, c.LintAssets, c.Installer, c.DocGuard, c.EvalTests)
	}
	if *output != "" {
		if err := writeOutput(dir, *output, sel); err != nil {
			fmt.Fprintf(stderr, "testselect: %v\n", err)
			return 1
		}
	}
	return 0
}

func planSelection(dir, base, head string, all, push bool, stderr io.Writer) selection {
	var diff changeSet
	var diffErr error
	if !all {
		if push && (base == "" || !isAncestor(dir, base, head)) {
			diffErr = fmt.Errorf("push base is missing or cannot be verified as an ancestor")
		} else {
			diff, diffErr = changedFiles(dir, base, head)
			if diffErr == nil && diff.docsOnly {
				if packages, run, ok := docLaneSelection(dir, diff.files); ok {
					return selection{docsOnly: true, changed: diff.files, docTests: packages, docTestsRun: run}
				}
			}
		}
	}
	m, err := loadModule(dir, diff.files...)
	switch {
	case err != nil:
		// Without the graph, race-skipped tests are also unknown. Run the whole
		// module with and without the race detector in the fallback job.
		fmt.Fprintf(stderr, "::warning::testselect: %v; selecting every package\n", err)
		return selection{fallback: "package graph unavailable: " + err.Error()}
	case diffErr != nil:
		fmt.Fprintf(stderr, "::warning::testselect: %v; selecting every package\n", diffErr)
		return selectAll(m, "changed files unknown: "+diffErr.Error())
	case all:
		return selectAll(m, "every package requested (-all)")
	case push:
		return selectAll(m, "push without a documentation-only diff")
	default:
		return choose(m, diff.files)
	}
}

// matrixEntry is one test job: the packages of one area, the packages that run only
// the tests reading changed files with the Run pattern, and the race-skipped tests
// it must run again without the race detector.
type matrixEntry struct {
	Area           string `json:"area"`
	Packages       string `json:"packages"`
	RunPackages    string `json:"run_packages"`
	Run            string `json:"run"`
	NoRacePackages string `json:"norace_packages"`
	NoRaceRun      string `json:"norace_run"`
}

func writeOutput(dir, name string, sel selection) error {
	entries := sel.matrix()
	data, err := json.Marshal(map[string][]matrixEntry{"include": entries})
	if err != nil {
		return err
	}
	f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	areas := make([]string, 0, len(entries))
	for _, e := range entries {
		areas = append(areas, e.Area)
	}
	c := sel.checks(dir)
	_, err = fmt.Fprintf(f, "matrix=%s\nareas=%s\ngo_files=%s\nvet=%s\nlint_assets=%t\ninstaller=%t\ndoc_guard=%t\ndoc_tests=%s\ndoc_tests_run=%s\neval_tests=%t\ndocs_only=%t\n",
		data, strings.Join(areas, " "), c.GoFiles, c.Vet, c.LintAssets, c.Installer, c.DocGuard, c.DocTests, c.DocTestsRun, c.EvalTests, sel.docsOnly)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
