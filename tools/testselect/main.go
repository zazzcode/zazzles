/*
Command testselect chooses the Go test packages a change can affect and groups them
by area for the CI test jobs.

It reads the changed files between two commits, the module's package graph from
go list (test imports included), the files each package embeds, and the paths each
package's tests read outside their own directory. It prints every selected package
with the reason it was selected. With -all, or when anything goes wrong, it selects
every package: a selection mistake must cost time, never coverage.

Usage:

	go run ./tools/testselect -base <commit> -head <commit> [-github-output <file>]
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
	reads := flags.Bool("reads", false, "list what each package's tests read outside its directory, then exit")
	output := flags.String("github-output", "", "append the matrix to this GitHub Actions output file")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: go run ./tools/testselect -base <commit> [-head <commit>] | -all [-github-output <file>] | -reads")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *reads && flags.NArg() == 0 && *base == "" && !*all {
		m, err := loadModule(dir)
		if err != nil {
			fmt.Fprintf(stderr, "testselect: %v\n", err)
			return 1
		}
		m.printReads(stdout)
		return 0
	}
	if flags.NArg() != 0 || *reads || (*base == "") == !*all {
		flags.Usage()
		return 2
	}

	var sel selection
	m, err := loadModule(dir)
	switch {
	case err != nil:
		// Without the package graph nothing can be narrowed: test the whole module in
		// one job, and every test without the race detector too, since the race-skipped
		// tests are unknown.
		fmt.Fprintf(stderr, "::warning::testselect: %v; selecting every package\n", err)
		sel = selection{fallback: "package graph unavailable: " + err.Error()}
	case *all:
		sel = selectAll(m, "every package requested (-all)")
	default:
		changed, err := changedFiles(dir, *base, *head)
		if err != nil {
			fmt.Fprintf(stderr, "::warning::testselect: %v; selecting every package\n", err)
			sel = selectAll(m, "changed files unknown: "+err.Error())
		} else {
			sel = choose(m, changed)
		}
	}

	sel.print(stdout)
	{
		c := sel.checks(dir)
		fmt.Fprintf(stdout, "checks: gofmt %q; go vet %q; shipped assets lint %t; installer syntax %t\n",
			c.GoFiles, c.Vet, c.LintAssets, c.Installer)
	}
	if *output != "" {
		if err := writeOutput(dir, *output, sel); err != nil {
			fmt.Fprintf(stderr, "testselect: %v\n", err)
			return 1
		}
	}
	return 0
}

// matrixEntry is one test job: the packages of one area, and the race-skipped tests
// it must run again without the race detector.
type matrixEntry struct {
	Area           string `json:"area"`
	Packages       string `json:"packages"`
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
	_, err = fmt.Fprintf(f, "matrix=%s\nareas=%s\ngo_files=%s\nvet=%s\nlint_assets=%t\ninstaller=%t\n",
		data, strings.Join(areas, " "), c.GoFiles, c.Vet, c.LintAssets, c.Installer)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
