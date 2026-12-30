package remediationplan

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// WorkSchema is the schema identifier of the record of the work.
const WorkSchema = "zazzles.remediation.plan-work/v1"

// WorkLimit bounds the bytes of the record of the work, and ReasonLimit the characters of a reason in it.
const (
	WorkLimit   = 1 << 20
	ReasonLimit = 500
)

// What became of a planned pull request.
const (
	WorkOpen    = "open"
	WorkReady   = "ready"
	WorkMerged  = "merged"
	WorkClosed  = "closed"
	WorkNotMade = "not_made"
)

// The result of the tests of a pull request.
const (
	TestsPassed = "passed"
	TestsFailed = "failed"
	TestsNotRun = "not_run"
)

var (
	workStates  = []string{WorkOpen, WorkReady, WorkMerged, WorkClosed, WorkNotMade}
	testResults = []string{TestsPassed, TestsFailed, TestsNotRun}
	sha256Form  = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// Work says which planned pull request became which real one, and what became of it. The remediation writes it, and
// Audit only reads it. It follows one plan, by the digest of that plan's file.
type Work struct {
	Schema     string        `json:"schema"`
	PlanSHA256 string        `json:"plan_sha256"`
	ReadAt     string        `json:"read_at"` // when the states were read, RFC 3339 in UTC
	Projects   []WorkProject `json:"projects"`
}

// WorkProject is the work on one project of the plan.
type WorkProject struct {
	Dir       string    `json:"dir"`
	Ecosystem string    `json:"ecosystem"`
	Requests  []Request `json:"requests"`
}

// Request is what became of the planned pull request with the ID Unit. A unit without an entry was not begun.
type Request struct {
	Unit   string `json:"unit"`
	State  string `json:"state"`
	Number int    `json:"number,omitempty"`
	URL    string `json:"url,omitempty"`
	Tests  string `json:"tests,omitempty"`
	Reason string `json:"reason,omitempty"` // why it was not made
}

// Gone says whether nothing of a pull request can be merged.
func (r Request) Gone() bool { return r.State == WorkClosed || r.State == WorkNotMade }

// DecodeWork reads a saved record of the work. Its keys are read as those of a plan. What they say is asked by Check.
func DecodeWork(data []byte) (Work, error) {
	if len(data) > WorkLimit {
		return Work{}, fmt.Errorf("it exceeds its %d-byte limit", WorkLimit)
	}
	if !json.Valid(data) {
		return Work{}, errors.New("it is not one JSON document")
	}
	keys := keyReader{tokens: json.NewDecoder(bytes.NewReader(data))}
	keys.tokens.UseNumber()
	if err := keys.value(); err != nil {
		var twice *DoubledKeyError
		if errors.As(err, &twice) {
			return Work{}, fmt.Errorf("%q is given twice", twice.Place)
		}
		return Work{}, err
	}
	var head map[string]json.RawMessage
	var schema string
	if json.Unmarshal(data, &head) != nil || json.Unmarshal(head["schema"], &schema) != nil || schema != WorkSchema {
		return Work{}, errors.New("it has another schema than " + WorkSchema)
	}
	if keys.foreign != "" {
		return Work{}, fmt.Errorf("%q is no field of %s", keys.foreign, WorkSchema)
	}
	var w Work
	if err := readWhole(data, &w); err != nil {
		return Work{}, fmt.Errorf("it is no record of %s: %w", WorkSchema, err)
	}
	if at := missingList(w); at != "" {
		return Work{}, fmt.Errorf("%s has no value", at)
	}
	return w, nil
}

// Follows refuses the work of another plan than the one with these bytes.
func (w Work) Follows(plan []byte) error { return follows(w.PlanSHA256, plan) }

// Follows refuses the list of another plan than the one with these bytes.
func (l List) Follows(plan []byte) error { return follows(l.PlanSHA256, plan) }

func follows(digest string, plan []byte) error {
	if !sha256Form.MatchString(digest) {
		return errors.New("its plan_sha256 is no SHA-256 in small letters")
	}
	if found := SHA256(plan); found != digest {
		return fmt.Errorf("it is about plan %s, and remediation-plan.json is %s", digest[:12], found[:12])
	}
	return nil
}

// SHA256 names the bytes of a plan's file, as the record of the work and the list of pull requests do.
func SHA256(plan []byte) string {
	sum := sha256.Sum256(plan)
	return hex.EncodeToString(sum[:])
}

// Check refuses work that does not fit a plan, or that says of a pull request what its state cannot have.
func (w Work) Check(r Record) error {
	if w.Schema != WorkSchema {
		return errors.New("it has another schema than " + WorkSchema)
	}
	if at, err := time.Parse(time.RFC3339, w.ReadAt); err != nil || at.Format("Z07:00") != "Z" {
		return errors.New("its read_at is no time of RFC 3339 in UTC")
	}
	if !slices.ContainsFunc(r.Projects, func(p Project) bool { return len(p.Units) > 0 }) {
		return errors.New("the plan has no pull request")
	}
	type name struct{ dir, ecosystem string }
	seen := map[name]bool{}
	taken := map[string]bool{}
	for _, p := range w.Projects {
		i := slices.IndexFunc(r.Projects, func(of Project) bool { return of.Dir == p.Dir && of.Ecosystem == p.Ecosystem })
		where := fmt.Sprintf("project %q (%s)", p.Dir, p.Ecosystem)
		switch at := (name{p.Dir, p.Ecosystem}); {
		case i < 0:
			return fmt.Errorf("%s is not in the plan", where)
		case seen[at]:
			return fmt.Errorf("%s is given twice", where)
		default:
			seen[at] = true
		}
		units := map[string]bool{}
		for _, request := range p.Requests {
			problem := request.problem()
			switch {
			case !slices.ContainsFunc(r.Projects[i].Units, func(u Unit) bool { return u.ID == request.Unit }):
				problem = "it is not in the plan"
			case units[request.Unit]:
				problem = "it is given twice"
			}
			units[request.Unit] = true
			for _, name := range request.names() {
				if problem == "" && taken[name] {
					problem = "another unit has its " + name
				}
				taken[name] = true
			}
			if problem != "" {
				return fmt.Errorf("%s, unit %q: %s", where, request.Unit, problem)
			}
		}
	}
	return nil
}

// names are what tells one real pull request from another one.
func (r Request) names() []string {
	var out []string
	if r.Number != 0 {
		out = append(out, fmt.Sprintf("number %d", r.Number))
	}
	if r.URL != "" {
		out = append(out, "address "+r.URL)
	}
	return out
}

func (r Request) problem() string {
	if problem := outside(word{"state", r.State, workStates}); problem != "" {
		return problem
	}
	if r.State == WorkNotMade {
		switch {
		case r.Number != 0 || r.URL != "" || r.Tests != "":
			return "it was not made, and it has a number, an address or tests"
		case strings.TrimSpace(r.Reason) == "":
			return "it was not made, and no reason says why"
		case utf8.RuneCountInString(r.Reason) > ReasonLimit:
			return fmt.Sprintf("its reason has more than %d characters", ReasonLimit)
		case strings.ContainsFunc(r.Reason, unicode.IsControl):
			return "its reason has a control character"
		}
		return ""
	}
	if problem := outside(word{"tests", r.Tests, testResults}); problem != "" {
		return problem
	}
	switch {
	case r.Reason != "":
		return "it has a reason, which only a pull request that was not made has"
	case r.Number < 1:
		return "it has no number"
	case r.State == WorkReady && r.Tests != TestsPassed:
		return "it is ready, and its tests did not pass"
	case r.URL != "" && !plainAddress(r.URL):
		return "its address is not plain HTTPS without a user, a query or a fragment"
	}
	return ""
}

// plainAddress refuses an address that could hold a token.
func plainAddress(address string) bool {
	u, err := url.Parse(address)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && !u.ForceQuery && !strings.Contains(address, "#")
}
