/*
Command prsize counts the files a pull request changes, by review class.

It compares a head commit with its pinned base and puts every changed path in
exactly one class: counted, fixtures, generated, mirrors, renames or excluded.
Declared generated output and a declared exception come from a fenced pr-size
block in the pull request body. The limits, fixture directories, excluded
files and mirrors come from the pull_request_size section of the YAML
settings file at the base commit, so a pull request cannot change the settings
it is measured against. The command only reads the repository.

Exit status is 0 for a pull request within the cap or with a declared
exception, 1 for one at the cap without an exception, and 2 for an invalid
invocation, commit, settings file or declaration. These are the statuses of
the built command; go run reports every failure as 1.

Usage:

	go run ./tools/prsize -base <commit> [-head <commit>] [-body <file>] [-settings <path>] [-json]
*/
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// bodyLimit bounds the pull request body read from disk.
const bodyLimit = 1 << 20

func main() {
	os.Exit(run(".", os.Args[1:], os.Stdout, os.Stderr))
}

func run(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("prsize", flag.ContinueOnError)
	flags.SetOutput(stderr)
	base := flags.String("base", "", "pinned base commit of the pull request")
	head := flags.String("head", "HEAD", "head commit of the pull request")
	body := flags.String("body", "", "file holding the pull request body with an optional pr-size block")
	settings := flags.String("settings", defaultSettings, "repository path of the settings file")
	asJSON := flags.Bool("json", false, "print the report as JSON")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: go run ./tools/prsize -base <commit> [-head <commit>] [-body <file>] [-settings <path>] [-json]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *base == "" {
		flags.Usage()
		return 2
	}
	report, err := measure(dir, *base, *head, *body, *settings)
	if err != nil {
		fmt.Fprintf(stderr, "prsize: %v\n", err)
		return 2
	}
	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(report); err != nil {
			fmt.Fprintf(stderr, "prsize: %v\n", err)
			return 2
		}
	} else {
		report.print(stdout)
	}
	if report.OverCap {
		return 1
	}
	return 0
}

func measure(dir, base, head, body, settings string) (Report, error) {
	var declared declaration
	if body != "" {
		if !filepath.IsAbs(body) {
			body = filepath.Join(dir, body)
		}
		text, err := readLimited(body)
		if err != nil {
			return Report{}, fmt.Errorf("read pull request body: %w", err)
		}
		if declared, err = parseBody(text); err != nil {
			return Report{}, err
		}
	}
	return count(dir, base, head, settings, declared)
}

func readLimited(name string) (string, error) {
	file, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, bodyLimit+1))
	if err != nil {
		return "", err
	}
	if len(data) > bodyLimit {
		return "", fmt.Errorf("%s exceeds %d bytes", filepath.Base(name), bodyLimit)
	}
	return string(data), nil
}
