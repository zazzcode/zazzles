package planpage

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"html/template"
	"strconv"
	"strings"
	"unicode/utf8"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// This file has the rules of the list of pull requests at the beginning of the page: what stands in it, and how it is
// read again from a page.

// listView is the list, and what its script needs to show it. The list is a copy of the record of the work with an entry
// for each planned pull request.
type listView struct {
	JSON     template.JS
	States   []listState
	Results  []listState
	Plan     string // the digest of the plan that the page is drawn from
	Merged   string // how many are merged, with a place for the number
	Boxes    []listBox
	projects []plan.WorkProject
}

// listBox says which box of the page is about an entry of the list: Key is the project and the ID in the plan.
type listBox struct{ ID, Key string }

func (v listView) Any() bool { return len(v.projects) > 0 }

func (v listView) NoAddress() string { return plan.NoAddress }

func (v listView) Number() string { return requestReal }

func (v listView) AddressForm() string { return plan.AddressForm }

// listState is a state that the list can give, with its words on the page and the class of its label.
type listState struct{ Status, Class, Text string }

func listStates() []listState {
	out := []listState{{plan.WorkPlanned, plan.WorkPlanned, statePlanned}}
	for _, status := range []string{plan.WorkOpen, plan.WorkReady, plan.WorkMerged, plan.WorkClosed, plan.WorkNotMade} {
		out = append(out, listState{status, map[string]string{plan.WorkReady: "a", plan.WorkMerged: "b"}[status], stateWords[status]})
	}
	return out
}

// listResults are the results of tests that the list can give, with the class that the page after the work has.
func listResults() []listState {
	return []listState{{plan.TestsPassed, "", testWords[plan.TestsPassed]}, {plan.TestsFailed, plan.TestsFailed, testWords[plan.TestsFailed]},
		{plan.TestsNotRun, plan.TestsNotRun, testWords[plan.TestsNotRun]}}
}

// add puts the planned pull requests of a project into the list, in the order of the page.
func (v *listView) add(p *project) {
	of := plan.WorkProject{Dir: clean(p.Dir), Ecosystem: clean(p.Ecosystem)}
	for _, g := range p.groups {
		for _, u := range g.units {
			if !p.has(u) {
				continue // its entry stands in the project that has it
			}
			entry := p.entry(u)
			entry.Name, entry.Title = clean(p.names[u.ID]), clean(p.titleOfRequest(g, u))
			of.Requests = append(of.Requests, entry)
			v.Boxes = append(v.Boxes, listBox{p.labels[u.ID], strings.Join([]string{p.Dir, p.Ecosystem, u.ID}, "\n")})
		}
	}
	if len(of.Requests) > 0 {
		v.projects = append(v.projects, of)
	}
}

// entry is what the list says of a pull request: of a plan that nobody began it, and after the work what became of it.
func (p *project) entry(u plan.Unit) plan.Request {
	entry, written := p.entries[u.ID]
	if !written {
		return plan.Untouched(clean(u.ID))
	}
	entry.Unit, entry.URL, entry.Note = clean(entry.Unit), clean(entry.URL), clean(entry.Note)
	return entry
}

// drawn is what the script compares with the list on a page after the work, where the record of the work decides.
func (p *project) drawn(u plan.Unit) string {
	if p.entries == nil {
		return ""
	}
	entry, number := p.entry(u), ""
	if entry.Number != 0 {
		number = strconv.Itoa(entry.Number)
	}
	return strings.Join([]string{entry.State, number, entry.URL, entry.Tests, entry.Note}, "\n")
}

// clean drops from a value of the list what write drops from the page, so that both have the same text.
func clean(text string) string { return strings.Map(printable, text) }

// fill writes the list for the page: that of the plan, of its work, or with what an older page of the same plan has.
func (v *listView) fill(r plan.Record, work, old *plan.Work) error {
	l := plan.Work{About: listAbout, Schema: plan.WorkSchema, Projects: append([]plan.WorkProject{}, v.projects...)}
	if work != nil {
		l.About, l.PlanSHA256, l.ReadAt = listAboutWork, work.PlanSHA256, work.ReadAt
	} else {
		file, err := plan.Encode(r) // Audit writes these bytes as remediation-plan.json.
		if err != nil {
			return err
		}
		l.PlanSHA256 = plan.SHA256(file)
	}
	if old != nil {
		var err error
		if l, err = l.Keep(*old); err != nil {
			return fmt.Errorf(listNotKept, err)
		}
	}
	if from := cmp.Or(work, old); from != nil {
		l = l.WithEarlier(*from)
	}
	data, err := l.Encode()
	if err != nil {
		return err
	}
	v.JSON, v.Plan, v.States, v.Results, v.Merged = template.JS(data), l.PlanSHA256, listStates(), listResults(), fmt.Sprintf(listMerged, len(v.Boxes))
	return nil
}

// ReadList reads the list of a page, nil when the page has none, or has that of an earlier build which nobody changed.
// Whoever changed it can have made a mistake, which is the error. Rule: a page with a script has a list, and Audit writes
// UTF-8. When the list is not found or the bytes are others, another tool changed the page, and what somebody wrote would be
// lost without an error.
func ReadList(page []byte) (*plan.Work, error) {
	_, rest, found := bytes.Cut(page, []byte(`<script type="application/json" id="pull-requests">`))
	if !utf8.Valid(page) || bytes.IndexByte(page, 0) >= 0 || !found && bytes.Contains(bytes.ToLower(page), []byte("<script")) {
		return nil, errors.New(listNotFound)
	}
	if !found {
		return nil, nil
	}
	data, _, _ := bytes.Cut(rest, []byte("</script"))
	return plan.DecodeList(data)
}
