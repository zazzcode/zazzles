package main

import (
	"crypto/rand"
	"errors"
	"flag"
	"io"
	"regexp"
	"strconv"
	"strings"
)

type attempt struct {
	Version   int          `json:"version"`
	ID        string       `json:"id"`
	Condition string       `json:"condition"`
	Task      string       `json:"task"`
	Revision  string       `json:"revision"`
	Client    string       `json:"client"`
	CLI       string       `json:"cli"`
	Model     string       `json:"model"`
	Effort    string       `json:"effort"`
	ElapsedMS int64        `json:"elapsed_ms"`
	Exit      int          `json:"exit"`
	Grade     string       `json:"grade"`
	Usage     *usageRecord `json:"usage,omitempty"`
}

var (
	taskID         = regexp.MustCompile("^[GMX][12]$")
	commitID       = regexp.MustCompile("^[0-9a-f]{40}$")
	cliVersion     = regexp.MustCompile(`^[0-9]{1,5}\.[0-9]{1,5}\.[0-9]{1,5}$`)
	invalidAttempt = errors.New("expected one Sol medium baseline attempt with valid metadata and grade")
)

func collect(args []string, in io.Reader) (attempt, error) {
	r := attempt{Version: 1, ID: rand.Text(), Condition: "A", Client: "codex"}
	f := flag.NewFlagSet("collect", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.StringVar(&r.Task, "task", "", "")
	f.StringVar(&r.Revision, "revision", "", "")
	f.StringVar(&r.CLI, "cli", "", "")
	f.StringVar(&r.Model, "model", "", "")
	f.StringVar(&r.Effort, "effort", "", "")
	ms := f.String("ms", "", "")
	status := f.String("exit", "", "")
	f.StringVar(&r.Grade, "grade", "", "")
	// Require exactly one separate value per option, including the producer exit code.
	for i := 0; i < len(args); i += 2 {
		if strings.Contains(args[i], "=") {
			return attempt{}, invalidAttempt
		}
	}
	if len(args) != 16 || f.Parse(args) != nil || f.NFlag() != 8 || f.NArg() != 0 ||
		!taskID.MatchString(r.Task) || !commitID.MatchString(r.Revision) || !cliVersion.MatchString(r.CLI) ||
		r.Model != "gpt-6.2-sol" || r.Effort != "medium" {
		return attempt{}, invalidAttempt
	}
	elapsed, timeErr := strconv.ParseUint(*ms, 10, 63)
	exit, exitErr := strconv.ParseUint(*status, 10, 8)
	if timeErr != nil || exitErr != nil {
		return attempt{}, invalidAttempt
	}
	r.ElapsedMS, r.Exit = int64(elapsed), int(exit)
	if r.Exit != 0 {
		if r.Grade != "error" {
			return attempt{}, invalidAttempt
		}
		return r, nil
	}
	if r.Grade != "pass" && r.Grade != "fail" {
		return attempt{}, invalidAttempt
	}
	u, err := readUsage(r.Client, in)
	if err != nil {
		return attempt{}, err
	}
	r.Usage = &u
	return r, nil
}
