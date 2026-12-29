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
	In     string // the project, for the names of the regions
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
	v := &staysView{In: p.in, Unit: p.noun.many}
	all := true
	for _, end := range p.Ends {
		why := ""
		if end.Cleared.Value == nil {
			why = lowerNot(notWorkedOut)
		} else if because := p.openNotKnown(end); because != "" {
			why = "not known, because " + because
		}
		if why != "" {
			v.Lines = append(v.Lines, line{Text: "After " + p.stopName(end.Place) + ": " + why + "."})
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
		} else { // of a plan with one end nothingOpen says it
			v.Lines = append(v.Lines, line{Text: "After " + p.stopName(end.Place) + ": nothing of what Audit found."})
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
	if look := p.staysOpenLook(); look != "" {
		v.Lines = append(v.Lines, line{Text: staysOpenCut, Look: look})
	}
	v.Lines = append(v.Lines, p.judgedBeforeRuntime()...)
	v.Tables = p.staysTables()
	return v
}

// staysOpenLook gives the places to look for what the list of what stays open lacks, "" when it is whole.
func (p *project) staysOpenLook() string {
	var looks []string
	for _, o := range p.Open {
		if o.About == aboutStaysOpen && !slices.Contains(looks, o.Look) {
			looks = append(looks, o.Look)
		}
	}
	return strings.Join(looks, "; ")
}

// staysOpenAs says whether the list of what stays open has an installed version by this name.
func (p *project) staysOpenAs(name, version string) bool {
	return slices.ContainsFunc(p.Beside.StaysOpen, func(e plan.StaysOpen) bool {
		return slices.ContainsFunc(e.Packages, func(o plan.PackageCount) bool { return o.Name == name && o.Version == version })
	})
}

// judgedBeforeRuntime names what stays open although a step moves it, because the step waits for a
// runtime and the plan was worked out on the one of today.
func (p *project) judgedBeforeRuntime() []line {
	on := p.Beside.JudgedOn
	if on == nil || on.Line == nil || on.IsToday != plan.IsTodayYes {
		return nil
	}
	var out []line
	waits := func(s plan.Step) bool {
		return s.Runtime.State == plan.RuntimeNeeded && p.runtime(s.Runtime.Runtime).Name == on.Name
	}
	for _, part := range p.byPart(slices.DeleteFunc(slices.Clone(p.Steps), func(s plan.Step) bool { return !waits(s) })) {
		moved := names{Of: packageNoun}
		for _, e := range p.Beside.StaysOpen {
			if part.place != plan.PlaceCommon && !slices.Contains(e.OpenAt, part.place) {
				continue
			}
			for _, o := range e.Packages {
				name := code(o.Name + " " + o.Version)
				if !slices.Contains(moved.Items, name) && slices.ContainsFunc(part.steps, func(s plan.Step) bool {
					return slices.ContainsFunc(s.Moves, func(m plan.Move) bool { return m.Name == o.Name && m.From == o.Version })
				}) {
					moved.Items = append(moved.Items, name)
				}
			}
		}
		if len(moved.Items) > 0 {
			out = append(out, line{Text: part.says + "For these the plan also has a step that waits for the change of " + on.Name + ":", Names: moved})
		}
	}
	if len(out) == 0 {
		return nil
	}
	return append([]line{{Text: "What stays open was worked out on " + on.Name + " " + code(*on.Line) + ", the runtime of today."}}, out...)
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
	r := staysRow{Packages: names{Of: packageNoun}, Count: e.Count, Severity: p.severity(e.Severity), SeverityClass: e.Severity,
		Reason: cmp.Or(e.Reason.Text, "Not known."), Way: cmp.Or(e.Way.Text, "Not known.")}
	for _, o := range e.Packages {
		name := code(o.Name + " " + o.Version)
		if len(e.Packages) > 1 || o.Count != e.Count {
			name += ", " + p.noun.count(o.Count)
		}
		r.Packages.Items = append(r.Packages.Items, name)
	}
	if e.PackagesMore > 0 {
		r.More = fmt.Sprintf("and %d more, which the saved list left out", e.PackagesMore)
	}
	for _, a := range e.Advisories {
		r.Advisories = append(r.Advisories, linked(code(a.ID), a.URL))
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
	None     []string       // why there is no release, or how many steps of each part the list lacks
	Releases []releaseTable // one for each part
	Support  []line
}

type releaseTable struct {
	Says string // which part it is
	Rows []releaseRow
}

type releaseRow struct {
	Release   ref
	Published string
}

// Any says whether there is something to print.
func (v referencesView) Any() bool {
	return v.Missing != nil || len(v.None)+len(v.Releases)+len(v.Support) > 0
}

func (p *project) references() referencesView {
	v := referencesView{Missing: p.besideMissing()}
	if v.Missing != nil {
		return v
	}
	for _, part := range p.byPart(p.Steps) {
		if rows := p.releasesOf(part.place); len(rows) > 0 {
			v.Releases = append(v.Releases, releaseTable{part.says, rows})
		}
	}
	v.None = p.releasesMissing()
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
		v.Support = append(v.Support, line{Text: text + ":", Links: []ref{linked(code(strings.TrimPrefix(*s.ScheduleURL, "https://")), s.ScheduleURL)}})
	}
	return v
}

// releasesOf gives each release that the steps of a part write once.
func (p *project) releasesOf(place string) []releaseRow {
	var out []releaseRow
	for _, t := range p.Beside.Targets {
		if t.Place != place {
			continue
		}
		published := "Not known"
		if t.Published != nil {
			published = moment(*t.Published)
		}
		if row := (releaseRow{linked(code(t.Package+" "+t.Version), t.URL), published}); !slices.Contains(out, row) {
			out = append(out, row)
		}
	}
	return out
}

// releasesMissing compares the list of releases with the steps that write one. Only the steps say
// whether there is a release to list.
func (p *project) releasesMissing() []string {
	writes := func(s plan.Step) bool {
		return slices.ContainsFunc(s.Edits, func(e plan.Edit) bool { return !e.Removes })
	}
	if p.NoPlan == nil && !slices.ContainsFunc(p.Steps, writes) {
		return []string{"No step writes a release."}
	}
	var out []string
	for _, part := range p.byPart(slices.DeleteFunc(slices.Clone(p.Steps), func(s plan.Step) bool { return !writes(s) })) {
		without := 0
		for _, s := range part.steps {
			if !slices.ContainsFunc(p.Beside.Targets, func(t plan.TargetRelease) bool { return t.Place == s.Place && t.Step == s.ID }) {
				without++
			}
		}
		if without > 0 {
			out = append(out, fmt.Sprintf("%sSteps that write a release which the list of this record does not have: %d of %d.", part.says, without, len(part.steps)))
		}
	}
	return out
}
