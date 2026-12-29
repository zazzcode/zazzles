package planpage

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

const aboutStaysOpen = "beside.stays_open"

// staysView is what stays open, at every end or at one end only.
type staysView struct {
	Lines  []line
	Tables []staysTable
	Unit   string
}

type staysTable struct {
	Title string
	Rows  []staysRow
}

type staysRow struct {
	Packages                names
	More                    string
	Count                   int
	Severity, SeverityClass string
	Advisories              []ref
	AdvisoriesTitle         string
	Reason, Way             string
}

func (p *project) stays() *staysView {
	v := &staysView{Unit: p.noun.many}
	all := true
	for _, end := range p.Ends {
		if p.Affected.Value == nil || end.Cleared.Value == nil {
			v.Lines = append(v.Lines, line{Text: "After " + p.stopName(end.Place) + ": " + lowerNot(notWorkedOut) + "."})
			all = false
			continue
		}
		open := *p.Affected.Value - *end.Cleared.Value
		all = all && open == 0
		if open > 0 {
			stay := "stay"
			if open == 1 {
				stay = "stays"
			}
			v.Lines = append(v.Lines, line{Text: fmt.Sprintf("After %s, %s %s open.", p.stopName(end.Place), p.noun.count(open), stay)})
		} else if len(p.Ends) > 1 {
			v.Lines = append(v.Lines, line{Text: "After " + p.stopName(end.Place) + ": nothing."})
		}
	}
	if all {
		v.Lines = []line{{Text: nothingOpen}}
	}
	if p.twoStops() && p.end(plan.PlaceOptionA) == nil {
		v.Lines = append(v.Lines, line{Text: "What stays open after the first place to stop: " + lowerNot(notWorkedOut) + "."})
	}
	if missing := p.besideMissing(); missing != nil {
		if !all {
			v.Lines = append(v.Lines, line{Text: "Which they are, and why: " + lowerNot(missing.Text), Look: missing.Look})
		}
		return v
	}
	for _, o := range p.Open {
		if o.About == aboutStaysOpen {
			text := staysOpenCut
			if o.Reason != plan.ReasonListCut {
				text = say(p.words, "reason", openWords, o.Reason)
			}
			v.Lines = append(v.Lines, line{Text: text, Look: o.Look})
		}
	}
	v.Tables = p.staysTables()
	return v
}

// staysTables puts what is open at every end first, and then what is open at one end only.
func (p *project) staysTables() []staysTable {
	open := func(fits func(plan.StaysOpen) bool) []staysRow {
		var out []staysRow
		for _, e := range p.Beside.StaysOpen {
			if fits(e) {
				out = append(out, p.staysRow(e))
			}
		}
		return out
	}
	everywhere := func(e plan.StaysOpen) bool { return len(e.OpenAt) == len(p.Ends) }
	title := "Open after each of the two"
	if len(p.Ends) == 1 {
		title = "Open after " + p.stopName(p.Ends[0].Place)
	}
	var out []staysTable
	if rows := open(everywhere); len(rows) > 0 {
		out = append(out, staysTable{title, rows})
	}
	for _, end := range p.Ends {
		rows := open(func(e plan.StaysOpen) bool { return !everywhere(e) && slices.Contains(e.OpenAt, end.Place) })
		if len(rows) > 0 {
			out = append(out, staysTable{"Open only after " + p.stopName(end.Place), rows})
		}
	}
	return out
}

func (p *project) staysRow(e plan.StaysOpen) staysRow {
	r := staysRow{Packages: names{Of: packageNoun}, Count: e.Count, Severity: say(p.words, "severity", severityWords, e.Severity), SeverityClass: e.Severity,
		Reason: cmp.Or(e.Reason.Text, "Not known."), Way: cmp.Or(e.Way.Text, "Not known.")}
	for _, o := range e.Packages {
		name := o.Name + " " + o.Version
		if len(e.Packages) > 1 || o.Count != e.Count {
			name += ", " + p.noun.count(o.Count)
		}
		r.Packages.Items = append(r.Packages.Items, name)
	}
	if e.PackagesMore > 0 {
		r.More = fmt.Sprintf("and %d more, which the saved list left out", e.PackagesMore)
	}
	for _, a := range e.Advisories {
		r.Advisories = append(r.Advisories, linked(a.ID, a.URL))
	}
	r.AdvisoriesTitle = noun{"advisory", "advisories"}.count(len(e.Advisories))
	if e.AdvisoriesMore > 0 {
		r.AdvisoriesTitle += fmt.Sprintf(", and %d more, which the saved list left out", e.AdvisoriesMore)
	}
	return r
}

// referencesView has the addresses of one project.
type referencesView struct {
	Missing  *line
	Releases []releaseRow
	Support  []line
}

type releaseRow struct {
	Release   ref
	Published string
}

func (p *project) references() referencesView {
	v := referencesView{Missing: p.besideMissing()}
	if v.Missing != nil {
		return v
	}
	for _, t := range p.Beside.Targets {
		published := "Not known"
		if t.Published != nil {
			published = moment(*t.Published)
		}
		row := releaseRow{linked(t.Package+" "+t.Version, t.URL), published}
		if !slices.Contains(v.Releases, row) {
			v.Releases = append(v.Releases, row)
		}
	}
	for _, s := range p.Beside.Support {
		text := "The schedule of support of " + s.Name
		if s.ScheduleRead != nil {
			text += ", read on " + *s.ScheduleRead
		} else {
			text += ", read on a day that is not known"
		}
		if s.ScheduleURL == nil {
			v.Support = append(v.Support, line{Text: text + ": its address is not known."})
			continue
		}
		v.Support = append(v.Support, line{Text: text + ":", Links: []ref{linked(strings.TrimPrefix(*s.ScheduleURL, "https://"), s.ScheduleURL)}})
	}
	return v
}
