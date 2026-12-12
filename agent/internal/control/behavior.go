package control

import (
	"errors"
	"fmt"
)

// Contract pins observable behavior before a reviewer accepts a candidate.
type Contract struct {
	Harness, Runner string
	Cases           []Case
}

// Case identifies a concrete assertion at an API boundary.
type Case struct {
	ID, API, Kind, Before, After string
	ChangeReason                 string
}

// Run contains observed values and results from deliberately perturbed controls.
// Exit is required even when zero. A verifier vouches for the raw test provenance.
type Run struct {
	JournalHead, Capture                          string `json:",omitempty"`
	Commit, Harness, Runner, Setup, Teardown, Log string
	Exit                                          *int
	Executed, Skipped, Failed                     int
	Actual, Control                               map[string]string
}

// Pair binds both runs to the same reviewed assertion contract.
type Pair struct{ Baseline, Candidate Run }

func (c Contract) validate(apis, gaps []string) error {
	if !hash(c.Harness) || !hash(c.Runner) || len(c.Cases) == 0 {
		return errors.New("missing harness, runner or assertions")
	}
	seen := map[string]bool{}
	kinds := map[string]int{}
	for _, a := range c.Cases {
		if seen[a.ID] || !filled(a.ID, a.API, a.Before, a.After) || a.Before != a.After && !filled(a.ChangeReason) {
			return fmt.Errorf("duplicate, empty or unexplained assertion %q", a.ID)
		}
		seen[a.ID] = true
		switch a.Kind {
		case "success":
			kinds[a.API] |= 1
		case "error":
			kinds[a.API] |= 2
		default:
			return errors.New("assertion must cover success or error")
		}
	}
	for _, api := range apis {
		if kinds[api] != 3 {
			return fmt.Errorf("uncovered API %s", api)
		}
	}
	for api, v := range kinds {
		if v != 3 {
			return fmt.Errorf("missing success or error for %s", api)
		}
	}
	for _, id := range gaps {
		if !seen[id] {
			return fmt.Errorf("uncovered gap %s", id)
		}
	}
	return nil
}

func (p Pair) validate(c Contract, base, candidate string) error {
	if err := c.validate(nil, nil); err != nil {
		return err
	}
	for i, r := range []Run{p.Baseline, p.Candidate} {
		if r.Commit != []string{base, candidate}[i] || r.Harness != c.Harness || r.Runner != c.Runner ||
			r.Exit == nil || *r.Exit != 0 || r.Failed != 0 || r.Skipped != 0 || r.Executed != len(c.Cases) || len(r.Actual) != r.Executed || len(r.Control) != r.Executed ||
			!hash(r.Setup) || !hash(r.Teardown) || !hash(r.Log) {
			return fmt.Errorf("invalid test execution on side %d", i)
		}
		for _, a := range c.Cases {
			want := []string{a.Before, a.After}[i]
			if r.Actual[a.ID] != want || !filled(r.Control[a.ID]) || r.Control[a.ID] == want {
				return fmt.Errorf("assertion or negative control failed for %s on side %d", a.ID, i)
			}
		}
	}
	return nil
}
