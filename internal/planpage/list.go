package planpage

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// This file has the rules of the list of pull requests at the beginning of the page: what stands in it, and how it is
// read again from a page.

// listView is the list, and what its script needs to show it.
type listView struct {
	JSON     template.JS
	States   []listState
	Merged   string // how many are merged, with a place for the number
	requests []plan.Listed
}

func (v listView) Any() bool { return len(v.requests) > 0 }

func (v listView) NoAddress() string { return plan.NoAddress }

func (v listView) Number() string { return requestReal }

// listState is a state that the list can give, with its words on the page and the class of its label.
type listState struct{ Status, Class, Text string }

func listStates() []listState {
	out := []listState{{plan.ListPlanned, plan.ListPlanned, statePlanned}}
	for _, status := range []string{plan.WorkOpen, plan.WorkReady, plan.WorkMerged, plan.WorkClosed, plan.WorkNotMade} {
		out = append(out, listState{status, map[string]string{plan.WorkReady: "a", plan.WorkMerged: "b"}[status], stateWords[status]})
	}
	return out
}

// add puts the planned pull requests of a project into the list, in the order of the page.
func (v *listView) add(p *project) {
	for _, g := range p.groups {
		for _, u := range g.units {
			v.requests = append(v.requests, p.listed(g, u))
		}
	}
}

// listed is what the list says of a pull request: of a plan that it is planned, and after the work what became of it.
func (p *project) listed(g *group, u plan.Unit) plan.Listed {
	l := p.became(u)
	l.ID, l.Directory, l.Name, l.Title = p.labels[u.ID], clean(p.Dir), clean(p.names[u.ID]), clean(p.titleOfRequest(g, u))
	return l
}

func (p *project) became(u plan.Unit) plan.Listed {
	request, begun := p.requests[u.ID]
	switch {
	case !begun:
		return plan.Listed{Status: plan.ListPlanned, URL: plan.NoAddress}
	case request.State == plan.WorkNotMade:
		return plan.Listed{Status: request.State, URL: plan.NoAddress, Note: clean(request.Reason)}
	}
	l := plan.Listed{Status: request.State, URL: clean(request.URL), Note: say(p.words, setTests, testWords, request.Tests)}
	if l.URL == "" {
		l.Note = fmt.Sprintf(listNumbered, fmt.Sprintf(requestReal, request.Number), l.Note)
	}
	return l
}

// drawn is what the script compares with the list on a page after the work, where the record of the work decides.
func (p *project) drawn(u plan.Unit) string {
	if p.requests == nil {
		return ""
	}
	l := p.became(u)
	return strings.Join([]string{l.Status, l.URL, l.Note}, "\n")
}

// clean drops from a value of the list what write drops from the page, so that both have the same text.
func clean(text string) string { return strings.Map(printable, text) }

// fill writes the list for the page: that of the plan, of its work, or with what an older page of the same plan has.
func (v *listView) fill(r plan.Record, work *plan.Work, old *plan.List) error {
	l := plan.List{About: listAbout, Schema: plan.ListSchema, PullRequests: append([]plan.Listed{}, v.requests...)}
	if work != nil {
		l.About, l.PlanSHA256 = listAboutWork, work.PlanSHA256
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
	data, err := l.Encode()
	if err != nil {
		return err
	}
	v.JSON, v.States, v.Merged = template.JS(data), listStates(), fmt.Sprintf(listMerged, len(v.requests))
	return nil
}

// ReadList reads the list of a page, nil when the page has none. Whoever changed it can have made a mistake, which is
// the error.
func ReadList(page []byte) (*plan.List, error) {
	_, rest, found := bytes.Cut(page, []byte(`<script type="application/json" id="pull-requests">`))
	if !found {
		return nil, nil
	}
	data, _, _ := bytes.Cut(rest, []byte("</script"))
	l, err := plan.DecodeList(data)
	if err != nil {
		return nil, err
	}
	return &l, nil
}
