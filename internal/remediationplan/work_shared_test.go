package remediationplan

import (
	"fmt"
	"strings"
	"testing"
)

// One real pull request can stand for several planned ones, such as the runtime that two projects take from one file. Then
// all that is said of it is the same. Otherwise one of the entries is a mistake.
func TestOnePullRequestForSeveral(t *testing.T) {
	plan := workedPlan(t)
	entry := func(unit int) Request {
		return Request{Unit: plan.Projects[0].Units[unit].ID, State: WorkOpen, URL: "https://git.example/app/pull/7", Tests: TestsPassed}
	}
	check := func(change func(*Request)) error {
		last := entry(0)
		change(&last)
		return Work{Schema: WorkSchema, PlanSHA256: strings.Repeat("ab", 32), ReadAt: "2027-01-01T12:00:00Z", Projects: []WorkProject{
			{Dir: plan.Projects[0].Dir, Ecosystem: plan.Projects[0].Ecosystem, Requests: []Request{entry(0), entry(1)}},
			{Dir: plan.Projects[1].Dir, Ecosystem: plan.Projects[1].Ecosystem, Requests: []Request{last}},
		}}.Check(plan)
	}
	for name, change := range map[string]func(*Request){
		"the same":            func(*Request) {},
		"with a note":         func(r *Request) { r.Note = "The same pull request." },
		"with its number too": func(r *Request) { r.Number = 7 },
	} {
		if err := check(change); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, change := range map[string]func(*Request){
		"another state":   func(r *Request) { r.State = WorkMerged },
		"another result":  func(r *Request) { r.Tests = TestsFailed },
		"another address": func(r *Request) { r.URL = "https://git.example/cafe/pull/7" },
		"no address":      func(r *Request) { r.Number, r.URL = 7, "" },
		"another number":  func(r *Request) { r.Number = 8 },
	} {
		if err := check(change); err == nil || !strings.Contains(err.Error(), "another unit has its ") || !strings.Contains(err.Error(), fmt.Sprintf("not the same url, state and tests: %q", entry(1).Unit)) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
