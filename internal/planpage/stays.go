package planpage

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// Fields of the record that can be open, by its names.
const (
	aboutStaysOpen = "beside.stays_open"
	aboutMoves     = "moves"
)

// staysView is what stays open, at every end or at one end only.
type staysView struct {
	In     string // the project, for the names of the regions
	ID     string // the place of the project, when the lists follow a choice
	Title  string
	Lines  []line
	Tables []staysTable
}

type staysTable struct {
	Caption string // "" when the plan has one end
	Rows    []staysRow
	Chosen  []line // the captions when an option is chosen, when they are others
	Not     string // the class of the option without which the list stands
	option  string // the end at which alone the rows are open, "" for every end
}

type staysRow struct {
	Packages                names
	More                    string
	Severity, SeverityClass string
	Advisories              []ref
	AdvisoriesTitle         string
	Reason, Way             string
	Exact                   string // Audit's own words for the reason, when they name more than the sentence does
}

func (p *project) stays() *staysView {
	v := p.staysOnPlan()
	v.Lines = append(p.doubtLines(), v.Lines...)
	p.follow(v)
	return v
}

func (p *project) staysOnPlan() *staysView {
	v := &staysView{In: p.in, Title: staysWhole}
	if len(p.Ends) > 1 {
		v.Title = staysTitle
	}
	if !slices.ContainsFunc(p.Ends, func(e plan.End) bool { return p.openNotKnown(e) != "" || *e.Cleared.Value < *p.Affected.Value }) {
		words, fork := nothingOpen, p.Shape == plan.ShapeFork
		if slices.ContainsFunc(p.Ends, func(e plan.End) bool { return len(p.Doubts(e.Place)) > 0 }) {
			words = nothingElse
		}
		v.Lines = []line{{Text: fmt.Sprintf(words, plan.WhenMerged(!fork, fork))}}
		if p.Beside == nil {
			return v
		}
	}
	if missing := p.besideMissing(); missing != nil {
		v.Lines = []line{{Text: fmt.Sprintf(staysNotKnown, lowerNot(missing.Text)), Look: missing.Look}}
		return v
	}
	v.Lines = append(p.undecidedLines(), v.Lines...)
	if look := p.staysOpenLook(); look != "" {
		v.Lines = append(v.Lines, line{Text: staysOpenCut, Look: look})
	}
	v.Lines = append(v.Lines, p.judgedBeforeRuntime()...)
	v.Tables = p.staysTables()
	return v
}

// doubtLines says what the steps of each part do not confirm.
func (p *project) doubtLines() []line {
	var out []line
	for _, part := range p.byPart(p.Steps) {
		for _, d := range plan.DoubtsOf(part.steps) {
			out = append(out, line{Text: part.says + withCode(d.Said), option: part.place})
		}
	}
	return out
}

// undecidedLines names each planned release that an advisory does not settle, at each part that plans it.
func (p *project) undecidedLines() []line {
	var out []line
	for _, u := range p.Beside.Undecided {
		for _, part := range p.byPart(slices.DeleteFunc(slices.Clone(p.Steps), func(s plan.Step) bool { return !s.MovesTo(u) })) {
			out = append(out, line{Text: fmt.Sprintf(undecidedStay, part.says, code(u.Package), code(u.Version), lowerFirst(p.severity(u.Severity))),
				Links: []ref{linked(code(u.Advisory.ID), u.Advisory.URL)}, option: part.place})
		}
	}
	return out
}

// releaseSays says what a release would change for a package that stays open, "" when that is not known.
func (p *project) releaseSays(r *plan.ReleaseEffect) string {
	if r == nil {
		return ""
	}
	var stays, named, unsure []string
	for _, a := range r.NamedBy {
		text := fmt.Sprintf(undecidedOf, code(a.Advisory.ID), lowerFirst(p.severity(a.Severity)))
		switch {
		case a.Undecided:
			unsure = append(unsure, text)
		case a.Today:
			stays = append(stays, text)
		default:
			named = append(named, text)
		}
	}
	out := fmt.Sprintf(releaseRemoves, code(r.Version), r.Removes, advisoryNoun.count(r.Of))
	if r.Removes == r.Of {
		if out = releaseAll.of(r.Of, code(r.Version), r.Of); r.Of == 2 {
			out = fmt.Sprintf(releaseBoth, code(r.Version))
		}
	}
	for _, part := range []struct {
		says  plural
		items []string
	}{{releaseStays, stays}, {releaseNamed, named}, {releaseUnsure, unsure}} {
		if n := len(part.items); n > 0 {
			out = sentences(out, part.says.of(n, listed(part.items)))
		}
	}
	return out
}

// staysOpenLook gives the places to look for what the list of what stays open lacks, "" when it is whole.
func (p *project) staysOpenLook() string {
	var looks []string
	for _, o := range p.Open {
		if o.About == aboutStaysOpen && !slices.Contains(looks, o.Look) {
			looks = append(looks, o.Look)
		}
	}
	return inGroups(looks)
}

// staysOpenAs says whether the list of what stays open has an installed version by this name.
func (p *project) staysOpenAs(name, version string) bool {
	return slices.ContainsFunc(p.Beside.StaysOpen, func(e plan.StaysOpen) bool {
		return slices.ContainsFunc(e.Packages, func(o plan.PackageCount) bool { return o.Name == name && o.Version == version })
	})
}

// judgedBeforeRuntime names what stays open although a step moves it, because the step waits for a
// runtime and the plan was worked out on the one of today, or on the lowest one that the project allows.
func (p *project) judgedBeforeRuntime() []line {
	on := p.Beside.JudgedOn
	if on == nil || on.Line == nil {
		return nil
	}
	judged := staysJudgedToday
	if on.IsToday != plan.IsTodayYes {
		if !slices.ContainsFunc(p.Beside.Support, func(s plan.Support) bool { return s.Name == on.Name && s.LowerBound && s.Today.Line == *on.Line }) {
			return nil
		}
		judged = staysJudgedLowest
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
			out = append(out, line{Text: fmt.Sprintf(staysWaitsRuntime, part.says, runtimeName(on.Name)), Names: moved, option: part.place})
		}
	}
	if len(out) == 0 {
		return nil
	}
	return append([]line{{Text: fmt.Sprintf(judged, runtimeName(on.Name), code(*on.Line))}}, out...)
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
		slices.SortStableFunc(out, func(a, b staysRow) int {
			return slices.Index(plan.Severities, a.SeverityClass) - slices.Index(plan.Severities, b.SeverityClass)
		})
		return out
	}
	everywhere := func(e plan.StaysOpen) bool { return len(e.OpenAt) == len(p.Ends) }
	title := ""
	if len(p.Ends) > 1 {
		title = fmt.Sprintf(staysAfterBoth, p.stopName(p.Ends[0].Place), p.stopName(p.Ends[1].Place))
	}
	var out []staysTable
	if rows := open(everywhere); len(rows) > 0 {
		out = append(out, staysTable{Caption: title, Rows: rows})
	}
	for _, end := range p.Ends {
		rows := open(func(e plan.StaysOpen) bool { return !everywhere(e) && slices.Contains(e.OpenAt, end.Place) })
		if len(rows) > 0 {
			out = append(out, staysTable{Caption: fmt.Sprintf(staysOnlyAfter, p.stopName(end.Place)), Rows: rows, option: end.Place})
		}
	}
	return out
}

// reasonOf is the sentence for a reason, beside what the best release would change.
func reasonOf(reason string, best *plan.ReleaseEffect) (string, bool) {
	if words, ok := reasonBeside[reason]; ok && best != nil && best.Removes > 0 {
		return words, true
	}
	words, ok := reasonWords[reason]
	return words, ok
}

func (p *project) staysRow(e plan.StaysOpen) staysRow {
	r := staysRow{Packages: names{Of: packageNoun}, Severity: p.severity(e.Severity), SeverityClass: e.Severity,
		Reason: cmp.Or(e.Reason.Text, notKnown), Way: cmp.Or(e.Way.Text, notKnown)}
	if plain, ok := reasonOf(e.Reason.Code, e.Release); ok {
		if strings.Contains(e.Reason.Text, ":") { // it names what is in the way
			r.Exact = e.Reason.Text
		}
		r.Reason = plain
	}
	if e.NoFix != nil {
		none, _ := reasonOf(e.NoFix.Code, e.Release)
		none = cmp.Or(none, e.NoFix.Text)
		if _, plain := reasonWords[e.Reason.Code]; plain {
			none = sentences(none, r.Reason)
		} else {
			r.Exact = e.Reason.Text
		}
		r.Reason = none
	}
	if e.Way.Action == plan.WayNone {
		r.Way = noKnownWay
	}
	var left []plan.SetLeftOut
	for _, o := range e.Packages {
		left = append(left, p.leftOutOfSet(o.Name, o.Version)...)
	}
	open := p.notCompared(e)
	if len(left) > 0 {
		r.Reason, r.Exact = sentences(open, p.whyLeftOut(left)), ""
		if len(p.Runtimes) == 1 && !slices.ContainsFunc(left, func(l plan.SetLeftOut) bool { return !l.Later }) {
			r.Way = fmt.Sprintf(setAfterRuntime, runtimeTo(p.Runtimes[0]))
		}
	} else {
		r.Reason = cmp.Or(open, r.Reason)
	}
	r.Reason = sentences(r.Reason, p.releaseSays(e.Release))
	for _, o := range e.Packages {
		name := code(o.Name + " " + o.Version)
		if o.Count > 1 {
			name = fmt.Sprintf(staysCopies, name, p.noun.count(o.Count))
		}
		r.Packages.Items = append(r.Packages.Items, name)
	}
	if e.PackagesMore > 0 {
		r.More = fmt.Sprintf(savedCutMore, e.PackagesMore)
	}
	for _, a := range e.Advisories {
		r.Advisories = append(r.Advisories, linked(code(a.ID), a.URL))
	}
	r.AdvisoriesTitle = advisoryNoun.count(len(e.Advisories))
	if e.AdvisoriesMore > 0 {
		r.AdvisoriesTitle = fmt.Sprintf(advisoriesMore, r.AdvisoriesTitle, e.AdvisoriesMore)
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
	Title string // with the part, when there are several
	Rows  []releaseRow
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
			v.Releases = append(v.Releases, releaseTable{fmt.Sprintf(releasesWritten, part.says), rows})
		}
	}
	v.None = p.releasesMissing()
	for _, s := range p.Beside.Support {
		v.Support = append(v.Support, scheduleLine(s))
	}
	return v
}

// scheduleLine says where the schedule of a runtime stands, and when it was read.
func scheduleLine(s plan.Support) line {
	var out line
	read, notRead := scheduleRead, scheduleReadOpen
	if s.ScheduleURL == nil {
		read, notRead = scheduleNoAddress, scheduleNothing
	} else {
		out.Links = []ref{linked(code(strings.TrimPrefix(*s.ScheduleURL, "https://")), s.ScheduleURL)}
	}
	if s.ScheduleRead == nil {
		out.Text = fmt.Sprintf(notRead, runtimeName(s.Name))
	} else {
		out.Text = fmt.Sprintf(read, runtimeName(s.Name), *s.ScheduleRead)
	}
	return out
}

// releasesOf gives each release that the steps of a part write once.
func (p *project) releasesOf(place string) []releaseRow {
	var out []releaseRow
	dated := p.set() == nil // The findings have no dates for the releases of a set.
	for _, t := range p.Beside.Targets {
		if t.Place != place {
			continue
		}
		published := publishedNotKnown
		if t.Published != nil {
			published = moment(*t.Published)
		}
		dated = dated || t.Published != nil
		if row := (releaseRow{linked(code(t.Package+" "+t.Version), t.URL), published}); !slices.Contains(out, row) {
			out = append(out, row)
		}
	}
	if !dated {
		return nil // The steps name the releases, so the table would say nothing new.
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
		return []string{noStepWritesRelease}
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
			out = append(out, fmt.Sprintf(releasesNotListed, part.says, without, len(part.steps)))
		}
	}
	return out
}
