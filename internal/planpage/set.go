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

// setLines is what the box of a set says: that it holds as a whole, which of its steps are large, and what
// was not checked.
func (p *project) setLines(steps []plan.Step) []string {
	out := []string{fmt.Sprintf(setFits, p.setFor())}
	var large []string
	for _, s := range steps {
		if m := p.setMove(s); m != nil && m.Large {
			large = append(large, sentences(append([]string{code(s.Name)}, versionsOf(s)...)...))
		}
	}
	if n := len(large); n > 0 {
		out = append(out, setLarge.of(n, someNames(large)))
	}
	var reasons []string
	parts := map[string][]string{}
	for _, u := range p.set().NotChecked {
		if parts[u.Reason.Text] == nil {
			reasons = append(reasons, u.Reason.Text)
		}
		parts[u.Reason.Text] = append(parts[u.Reason.Text], partOfSet(u.Part))
	}
	for _, reason := range reasons {
		out = append(out, setUnproven.of(len(parts[reason]), reason, listed(parts[reason])))
	}
	return append(out, setNotListed)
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
	switch {
	case l.Open != nil && len(l.Because) == 0:
		return fmt.Sprintf(setFitOpen, release, cmp.Or(l.Open.Text, l.Open.Code))
	case l.Open != nil:
		return sentences(fmt.Sprintf(setFitOpen, release, cmp.Or(l.Open.Text, l.Open.Code)), fmt.Sprintf(setInTheWay, p.causes(l.Because, release)))
	}
	statement := setWithout
	if p.set().Reason != nil {
		statement = setBlocks
	}
	out := fmt.Sprintf(statement, release, p.causes(l.Because, release))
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
		return setNone
	}
	why := cmp.Or(s.Reason.Text, s.Reason.Code)
	if s.At != nil {
		why = fmt.Sprintf(withKind, why, partOfSet(*s.At))
	}
	return fmt.Sprintf(setNotKnown, why)
}

// withoutSet replaces what single pins say by what the search for a set says: each fix that it tried stands
// once, with its advisories and what is in its way.
func (p *project) withoutSet(v *noPlanView) {
	if p.set() == nil || p.set().Reason == nil {
		return
	}
	// The files name one version of each package, or there was no search.
	tried := func(name string) bool {
		return slices.ContainsFunc(p.set().LeftOut, func(l plan.SetLeftOut) bool { return l.Package == name })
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
	v.Pins = slices.DeleteFunc(slices.Clone(v.Pins), func(pin plan.Pin) bool { return tried(pin.Package) })
	v.Open = slices.DeleteFunc(v.Open, func(o openPin) bool { return tried(o.Package) })
}
