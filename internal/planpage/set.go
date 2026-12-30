package planpage

import (
	"cmp"
	"fmt"
	"slices"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// This file says what the search for one set of versions gave.

func (p *project) set() *plan.VersionSet {
	if p.Beside == nil {
		return nil
	}
	return p.Beside.Set
}

// setFor names the runtime for which a set was looked for.
func (p *project) setFor() string {
	s := p.set()
	if s.Line == "" {
		return runtimeName(s.Runtime)
	}
	return fmt.Sprintf(runtimeLine, runtimeName(s.Runtime), code(s.Line))
}

// setLines is what the box of a set says: that it holds as a whole, as far as Audit could read its parts, what
// can stop its install, and which of its steps are large.
func (p *project) setLines(steps []plan.Step) []string {
	fits := []string{fmt.Sprintf(setFits, p.setFor())}
	if unread := p.setParts(false); len(unread) > 0 {
		fits[0] = fmt.Sprintf(setFitsSoFar, p.setFor(), someNames(unread))
	} else if slices.ContainsFunc(p.set().NotChecked, func(u plan.SetUnproven) bool { return u.NeedsCanDiffer }) {
		fits[0] = fmt.Sprintf(setFitsAsRead, p.setFor())
	}
	if built := p.setParts(true); len(built) > 0 {
		fits = append(fits, setBuilds.of(len(built), someNames(built), p.setFor()))
	}
	out := append(p.apart(), sentences(append(fits, setTogether)...))
	var large []string
	for _, s := range steps {
		if m := p.setMove(s); m != nil && m.Large {
			large = append(large, sentences(append([]string{code(s.Name)}, versionsOf(s)...)...))
		}
	}
	if n := len(large); n > 0 {
		out = append(out, setLarge.of(n, someNames(large)))
	}
	return append(out, setNotListed)
}

// apart says which files are not installed together, and because of which packages.
func (p *project) apart() []string {
	var out []string
	var said [][]string
	for _, a := range p.set().Apart {
		if slices.ContainsFunc(said, func(files []string) bool { return slices.Equal(files, a.Files) }) {
			continue
		}
		said = append(said, a.Files)
		var packages, files []string
		for _, o := range p.set().Apart {
			if slices.Equal(o.Files, a.Files) {
				packages = append(packages, code(o.Package))
			}
		}
		for _, file := range a.Files {
			files = append(files, code(file))
		}
		out = append(out, setApart.of(len(packages), someNames(packages), someNames(files)))
	}
	if out == nil {
		return nil
	}
	return []string{sentences(append(out, setApartEach)...)}
}

// changesOf counts how often a set changes a package or leaves out a fix of it. Only files that are not
// installed together have a package more than once.
func (p *project) changesOf(name string) int {
	n := len(slices.DeleteFunc(slices.Clone(p.Steps), func(s plan.Step) bool { return s.Name != name || p.setMove(s) == nil }))
	for _, l := range p.set().LeftOut {
		if l.Package == name {
			n++
		}
	}
	return n
}

// nameOf names a step. When a set changes its package more than once, the versions tell the steps apart.
func (p *project) nameOf(s plan.Step) string {
	if p.setMove(s) == nil || p.changesOf(s.Name) < 2 {
		return code(s.Name)
	}
	same := func(o plan.Step) bool { return o.ID != s.ID && o.Name == s.Name && o.Moves[0].From == s.Moves[0].From }
	if slices.ContainsFunc(p.Steps, same) {
		return moveText(s.Moves[0])
	}
	return code(sentences(s.Name, s.Moves[0].From))
}

// namesOf is stepNames with the names of nameOf.
func (p *project) namesOf(steps []plan.Step) names {
	out := stepNames(steps)
	for i, s := range steps {
		out.Items[i] = p.nameOf(s)
	}
	return out
}

// canBeRefused says that the set has a part because of which the package manager can refuse the whole set. What
// the page counts of the set then has that limit.
func (p *project) canBeRefused() bool { return p.set() != nil && len(p.set().NotChecked) > 0 }

// ifAccepted puts that limit behind a count of what the plan fixes.
func (p *project) ifAccepted(count string) string {
	if !p.canBeRefused() {
		return count
	}
	return fmt.Sprintf(setIfAccepted, count)
}

// setParts names the parts for which the package manager can refuse the set: those whose needs the search knew,
// or the others.
func (p *project) setParts(needsRead bool) []string {
	var out []string
	for _, u := range p.set().NotChecked {
		if u.NeedsRead == needsRead {
			out = append(out, partOfSet(u.Part))
		}
	}
	return out
}

// installStops lists all of these parts in the details, and each reason once.
func (p *project) installStops() (warning, bool) {
	w := warning{Label: warnSetParts, Amber: true}
	if !p.canBeRefused() {
		return w, false
	}
	var seen []plan.SetUnproven
	for _, u := range p.set().NotChecked {
		same := func(o plan.SetUnproven) bool { return o.NeedsRead == u.NeedsRead && o.Reason == u.Reason }
		if slices.ContainsFunc(seen, same) {
			continue
		}
		seen = append(seen, u)
		all := names{Of: partNoun}
		for _, o := range p.set().NotChecked {
			if same(o) {
				all.Items = append(all.Items, partOfSet(o.Part))
			}
		}
		statement, n := setPartUnread, len(all.Items)
		if u.NeedsRead {
			statement = setPartBuilds
		}
		l := line{Text: statement.of(n, cmp.Or(u.Reason.Text, u.Reason.Code), all.Items[0])}
		if n > 1 {
			l.Names = all
		}
		w.Lines = append(w.Lines, l)
	}
	return w, true
}

func (p *project) setMove(s plan.Step) *plan.SetMove {
	if p.set() == nil {
		return nil
	}
	i := slices.IndexFunc(p.set().Moves, func(m plan.SetMove) bool { return m.Step == s.ID })
	if i < 0 {
		return nil
	}
	return &p.set().Moves[i]
}

// setSays gives the reason of a move, what is not known of its release, and what else its line in the file needs.
func (p *project) setSays(s plan.Step, m plan.SetMove) []string {
	var out []string
	if len(m.Because) > 0 {
		statement := setMoved
		if m.Fixes {
			statement = setPastFix
		}
		out = append(out, fmt.Sprintf(statement, p.causes(m.Because, "")))
	}
	if m.Open != nil {
		out = append(out, setAdvised(s, m))
	}
	if n := len(m.Hashes); n > 0 {
		var files []string
		for _, file := range m.Hashes {
			files = append(files, code(file))
		}
		out = append(out, setHashes.of(n, listed(files)))
	}
	return out
}

// setAdvised says that a new release was not compared with the advisories.
func setAdvised(s plan.Step, m plan.SetMove) string {
	return fmt.Sprintf(setNotCompared, code(sentences(s.Moves[0].Name, s.Moves[0].To)), cmp.Or(m.Open.Text, m.Open.Code))
}

// notCompared says why an installed version stays open although a step of the set moves it, or "".
func (p *project) notCompared(e plan.StaysOpen) string {
	for _, s := range p.Steps {
		m := p.setMove(s)
		if m != nil && m.Open != nil && slices.ContainsFunc(e.Packages, func(o plan.PackageCount) bool { return o.Name == s.Moves[0].Name && o.Version == s.Moves[0].From }) {
			return setAdvised(s, *m)
		}
	}
	return ""
}

// partOfSet names a release, a package or a line of a file.
func partOfSet(part plan.SetPart) string {
	name, file := sentences(part.Package, part.Version), code(part.File)
	if file != "" && part.Line > 0 {
		file = fmt.Sprintf(setLine, part.Line, file)
	}
	switch {
	case name == "":
		return file
	case file == "":
		return code(name)
	}
	return fmt.Sprintf(withKind, code(name), file)
}

// causes joins what stands in the way of a version. self is the release that the sentence is about. It is
// named again where another cause stands beside its own.
func (p *project) causes(all []plan.SetCause, self string) string {
	var out []string
	for _, c := range all {
		by, own, text := partOfSet(c.By), len(all) == 1 && partOfSet(c.By) == self, ""
		switch {
		case c.Problem != nil && own:
			text = cmp.Or(c.Problem.Text, c.Problem.Code)
		case c.Problem != nil:
			text = fmt.Sprintf(setProblem, by, cmp.Or(c.Problem.Text, c.Problem.Code))
		case c.Runtime && c.Range != "" && own:
			text = fmt.Sprintf(setRuntimeOwn, runtimeName(p.set().Runtime), code(c.Range), p.setFor())
		case c.Runtime && c.Range != "":
			text = fmt.Sprintf(setNeedsRuntime, by, runtimeName(p.set().Runtime), code(c.Range), p.setFor())
		case c.Needs != "" && c.Range != "" && own:
			text = fmt.Sprintf(setNeedsOwn, code(c.Needs), code(c.Range))
		case c.Needs != "" && c.Range != "":
			text = fmt.Sprintf(setNeeds, by, code(c.Needs), code(c.Range))
		default:
			continue
		}
		if c.Condition != "" {
			text = fmt.Sprintf(setCondition, text, code(c.Condition))
		}
		out = append(out, text)
	}
	if len(out) == 0 {
		return setNoCause
	}
	return listed(out)
}

// setLeftOut says why a release with a fix is not in the set, or with no set, why no fix can be taken.
func (p *project) setLeftOut(l plan.SetLeftOut) string {
	release := code(sentences(l.Package, l.Release))
	name := release
	if p.changesOf(l.Package) > 1 { // Another change can have this release in the set.
		name = moveText(plan.Move{Name: l.Package, From: l.Today, To: l.Release})
	}
	switch {
	case l.Open != nil && len(l.Because) == 0:
		return fmt.Sprintf(setFitOpen, name, cmp.Or(l.Open.Text, l.Open.Code))
	case l.Open != nil:
		return sentences(fmt.Sprintf(setFitOpen, name, cmp.Or(l.Open.Text, l.Open.Code)), fmt.Sprintf(setInTheWay, p.causes(l.Because, release)))
	}
	statement := setWithout
	if p.set().Reason != nil {
		statement = setBlocks
	}
	out := fmt.Sprintf(statement, name, p.causes(l.Because, release))
	if len(l.Because) == 1 && l.Because[0].Problem != nil && partOfSet(l.Because[0].By) == release {
		out = sentences(out, setNoLater)
	}
	return out
}

// leftOutOfSet is the release with a fix for an installed version that is not in the set, or nil.
func (p *project) leftOutOfSet(e plan.StaysOpen) *plan.SetLeftOut {
	if p.set() == nil {
		return nil
	}
	i := slices.IndexFunc(p.set().LeftOut, func(l plan.SetLeftOut) bool {
		return slices.ContainsFunc(e.Packages, func(o plan.PackageCount) bool { return o.Name == l.Package && o.Version == l.Today })
	})
	if i < 0 {
		return nil
	}
	return &p.set().LeftOut[i]
}

// noSet says that a project has no set, or that this is not known and why.
func (p *project) noSet() string {
	s := p.set()
	if s.None {
		return sentences(append(p.apart(), setNone)...)
	}
	why := cmp.Or(s.Reason.Text, s.Reason.Code)
	if s.At != nil {
		why = fmt.Sprintf(withKind, why, partOfSet(*s.At))
	}
	return sentences(append(p.apart(), fmt.Sprintf(setNotKnown, why))...)
}

// withoutSet replaces what single pins say by what the search for a set says: each fix that it tried stands
// once, with its advisories and what is in its way.
func (p *project) withoutSet(v *noPlanView) {
	if p.set() == nil || p.set().Reason == nil {
		return
	}
	// Only files that are not installed together can state two versions of a package.
	tried := func(name, today string) bool {
		return slices.ContainsFunc(p.set().LeftOut, func(l plan.SetLeftOut) bool {
			return l.Package == name && (l.Today == today || p.set().Apart == nil)
		})
	}
	v.Reason[0].Text, v.Order = p.noSet(), needsAreNoOrder
	for _, l := range p.set().LeftOut {
		row := triedFix{Package: l.Package, Today: l.Today, Release: l.Release, Why: p.setLeftOut(l), AdvisoriesTitle: advisoryNoun.count(len(l.Advisories))}
		for _, a := range l.Advisories {
			row.Advisories = append(row.Advisories, linked(code(a.ID), a.URL))
		}
		v.Tried = append(v.Tried, row)
	}
	if len(v.Tried) > 0 && p.set().None {
		v.Needs = nil // What stands in the way says more. When that is not known, these are what is known.
	}
	v.Pins = slices.DeleteFunc(slices.Clone(v.Pins), func(pin plan.Pin) bool { return tried(pin.Package, pin.Today) })
	v.Open = slices.DeleteFunc(v.Open, func(o openPin) bool { return tried(o.Package, o.Today) })
}

// newAdvisories says what is known of the advisories of the new versions.
func (p *project) newAdvisories() string {
	switch {
	case p.set() == nil:
		return advisoriesNew
	case slices.ContainsFunc(p.set().Moves, func(m plan.SetMove) bool { return m.Open != nil }):
		return setNewOpen
	}
	return setNewClear
}

// setAge says which minimum age the search for a set used, or "" when there was none or it is not known.
func (p *project) setAge(age plan.ReleaseAge) string {
	switch {
	case p.set() == nil:
		return ""
	case age.State == plan.AgeNotApplied:
		return setNoMinAge
	case age.State == plan.AgeApplied && age.Minutes != nil:
		return fmt.Sprintf(setMinAge, minutes(*age.Minutes))
	}
	return ""
}

// setNoLines says what the versions of a set, which state no line, tell of code changes.
func (p *project) setNoLines() string {
	n := 0
	for _, m := range p.set().Moves {
		if m.Large {
			n++
		}
	}
	if n == 0 {
		return fmt.Sprintf(setNoLines, setNoneLarge)
	}
	return fmt.Sprintf(setNoLines, setSomeLarge.of(n, n))
}
