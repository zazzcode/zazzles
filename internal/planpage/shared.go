package planpage

import (
	"fmt"
	"slices"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// This file has the pull request of a runtime that several projects share, and the projects that stand on each other
// because of it. Each project draws the shared one as its own, so its steps and reasons read as if it stood alone. What a
// pull request really stands on, and what follows when it is closed, is asked of the record, across the projects.

// spot is a planned pull request where the record has it: the project, and its ID there. Without a project it is none.
type spot struct {
	in *project
	id string
}

// join gives each project its pull requests as it sees them, and links those that stand on each other.
func join(r plan.Record, all []*project) {
	var line []*project
	for i, p := range all {
		p.spots, p.line, p.called = map[string]spot{}, []*project{p}, code(p.Dir)
		if slices.ContainsFunc(all, func(o *project) bool { return o != p && o.Dir == p.Dir }) {
			p.called = fmt.Sprintf(withKind, p.called, p.Ecosystem)
		}
		linked := slices.ContainsFunc(p.Units, func(u plan.Unit) bool { return u.ParentProject != nil || len(u.SharedWith) > 0 })
		p.saved, p.Units = p.Units, nil
		for _, u := range r.Seen(i) {
			p.Units = append(p.Units, u.Unit)
			p.spots[u.ID] = spot{all[u.Project], u.Named}
			if of := all[u.Project]; of != p && p.entries != nil {
				if entry, written := of.entries[u.Named]; written {
					p.entries[u.ID] = entry
				}
			}
		}
		if linked {
			line = append(line, p)
		}
	}
	for _, p := range line {
		p.line = line
	}
}

func (p *project) at(u plan.Unit) spot { return p.spots[u.ID] }

// has says whether the record has a pull request in this project, and not in another one that shares it.
func (p *project) has(u plan.Unit) bool { return p.at(u).in == p }

// count gives how many pull requests this project has. So a shared one counts once on the page.
func (p *project) count(units []plan.Unit) int {
	return len(slices.DeleteFunc(slices.Clone(units), func(u plan.Unit) bool { return !p.has(u) }))
}

// seen gives a pull request as this project sees it.
func (p *project) seen(s spot) (plan.Unit, bool) {
	i := slices.IndexFunc(p.Units, func(u plan.Unit) bool { return p.at(u) == s })
	if i < 0 {
		return plan.Unit{}, false
	}
	return p.Units[i], true
}

func (s spot) saved() plan.Unit {
	return s.in.saved[slices.IndexFunc(s.in.saved, func(u plan.Unit) bool { return u.ID == s.id })]
}

func (s spot) request() plan.Request { return s.in.requests[s.id] }

// below gives the one that a pull request stands on.
func (s spot) below() spot {
	u := s.saved()
	switch {
	case u.Parent == "":
		return spot{}
	case u.ParentProject == nil:
		return spot{s.in, u.Parent}
	}
	return spot{s.in.linked(*u.ParentProject), u.Parent}
}

// above gives the ones that stand right on a pull request.
func (s spot) above() []spot {
	return slices.DeleteFunc(s.in.stacked(), func(o spot) bool { return o.below() != s })
}

func (p *project) linked(name plan.ProjectName) *project {
	return p.line[slices.IndexFunc(p.line, func(o *project) bool { return o.Dir == name.Dir && o.Ecosystem == name.Ecosystem })]
}

// stacked lists the pull requests of all projects that stand on each other, each after the one that it stands on.
func (p *project) stacked() []spot {
	var out []spot
	done := map[spot]bool{{}: true}
	var add func(spot)
	add = func(s spot) {
		if !done[s] {
			add(s.below())
			done[s], out = true, append(out, s)
		}
	}
	for _, of := range p.line {
		for _, u := range of.saved {
			add(spot{of, u.ID})
		}
	}
	return out
}

// others are the other projects whose pull requests stand on those of this one, or below them.
func (p *project) others() []*project {
	return slices.DeleteFunc(slices.Clone(p.line), func(o *project) bool { return o == p })
}

// sharers are the other projects that a pull request is for.
func (p *project) sharers(u plan.Unit) []*project {
	s := p.at(u)
	var out []*project
	for _, of := range p.others() {
		name := plan.ProjectName{Dir: of.Dir, Ecosystem: of.Ecosystem}
		if of == s.in || slices.Contains(s.saved().SharedWith, name) {
			out = append(out, of)
		}
	}
	return out
}

// projects are those that a pull request is for, first the one that has it.
func (s spot) projects() []*project {
	return append([]*project{s.in}, s.in.sharers(s.in.unit(s.id))...)
}

// changes lists the pull requests of all projects that change a runtime in the file that states it here, the lowest version
// first. Each stands on the one before it.
func (p *project) changes(r plan.Runtime) []spot {
	return slices.DeleteFunc(p.stacked(), func(s spot) bool {
		u := s.in.unit(s.id)
		if u.Kind != plan.UnitRuntime || r.StatedFile == "" {
			return true
		}
		of := s.in.runtime(u.Runtime)
		return of.Name != r.Name || of.StatedFile != r.StatedFile
	})
}

// changedWith are the projects whose runtime changes with the file that states it here, in the order of the record.
func (p *project) changedWith(r plan.Runtime) []*project {
	changes := p.changes(r)
	return slices.DeleteFunc(slices.Clone(p.line), func(o *project) bool {
		return !slices.ContainsFunc(changes, func(s spot) bool { return slices.Contains(s.projects(), o) })
	})
}

// ---- its words ----

func calledOf(projects []*project) string {
	var out []string
	for _, p := range projects {
		out = append(out, p.called)
	}
	return listed(out)
}

// nameShared names each shared pull request in all its projects as the one that has it does. All numbers are known then.
func (p *project) nameShared() {
	for _, u := range p.Units {
		if len(p.sharers(u)) == 0 {
			continue
		}
		s := p.at(u)
		mine, _ := s.in.seen(s)
		short := fmt.Sprintf(requestOfProject, s.in.short[s.id], s.in.called)
		p.names[u.ID] = fmt.Sprintf(requestShared, capital(short), calledOf(s.in.sharers(mine)))
		if s.in != p {
			p.short[u.ID] = short
		}
	}
}

// shortOf names a pull request inside a sentence of this project.
func (p *project) shortOf(s spot) string {
	if u, found := p.seen(s); found {
		return p.short[u.ID]
	}
	return fmt.Sprintf(requestOfProject, s.in.short[s.id], s.in.called)
}

// linkTo leads to the label of a pull request, in this project when it has a box here.
func (p *project) linkTo(s spot) ref {
	if u, found := p.seen(s); found {
		return ref{p.short[u.ID], "#" + p.labels[u.ID]}
	}
	return ref{p.shortOf(s), "#" + s.in.labels[s.id]}
}

// stateOfShared leads from a box of a plan to the one that shows the state. The list at the beginning of the page has one
// entry for a pull request, and its script fills one box.
func (p *project) stateOfShared(s spot) *ref {
	if p.entries != nil {
		return nil
	}
	return &ref{fmt.Sprintf(stateShownAt, s.in.called), "#" + s.in.labels[s.id]}
}

// afterAnother says why the tests of a project stand on the updates of another one, while that is still to be merged.
func (p *project) afterAnother() string {
	on := p.at(p.Units[0]).standsOn()
	if on.in == nil || on.in == p || p.decided(p.Units[:1]) {
		return ""
	}
	for _, r := range p.Runtimes {
		if slices.ContainsFunc(on.in.Runtimes, func(o plan.Runtime) bool { return o.Name == r.Name && o.StatedFile == r.StatedFile }) {
			return fmt.Sprintf(headAfterAnother, p.shortOf(on), code(r.StatedFile), runtimeName(r.Name), calledOf(p.changedWith(r)))
		}
	}
	return ""
}

// whyOneRuntime says which projects share the change of a runtime, why it stands on another change of it, and for which other
// projects the version changes with it.
func (p *project) whyOneRuntime(u plan.Unit) []string {
	r := p.runtime(u.Runtime)
	sharers, out := p.sharers(u), []string{}
	if len(sharers) > 0 {
		out = append(out, fmt.Sprintf(runtimeShared, code(r.StatedFile), runtimeName(r.Name), calledOf(sharers)))
	}
	if on := p.at(u).below(); on.in != nil && on.in.unit(on.id).Kind == plan.UnitRuntime {
		out = append(out, fmt.Sprintf(runtimeAgain, code(r.StatedFile), runtimeName(r.Name), calledOf(on.projects()), on.leadsTo()))
	}
	also := slices.DeleteFunc(p.changedWith(r), func(o *project) bool { return o == p || slices.Contains(sharers, o) })
	if len(also) > 0 {
		out = append(out, fmt.Sprintf(runtimeAlso, runtimeName(r.Name), calledOf(also), code(r.StatedFile)))
	}
	return out
}

// leadsTo names the version that a change of a runtime leads to.
func (s spot) leadsTo() string { return runtimeTo(s.in.runtime(s.in.unit(s.id).Runtime)) }

// changesToo says which pull requests for other projects change a runtime here too, beyond what some places of this project
// have. One in these places has the lower ones below it.
func (p *project) changesToo(places []string) string {
	var out []string
	for _, r := range p.Runtimes {
		var said []string
		for _, s := range p.changes(r) {
			u, here := p.seen(s)
			switch {
			case here && slices.Contains(places, u.Place):
				said = nil
			case s.request().Gone() || here && len(p.sharers(u)) == 0:
			case s.in == p:
				said = append(said, fmt.Sprintf(changesHereFor, runtimeName(r.Name), p.shortOf(s), calledOf(p.sharers(u))))
			default:
				said = append(said, fmt.Sprintf(changesHere, runtimeName(r.Name), p.shortOf(s)))
			}
		}
		out = append(out, said...)
	}
	return sentences(out...)
}

// leftWithout says what stays when the change of a runtime is closed: the version of the nearest lower change in the same file
// that is merged, or else that of today. One that was closed or not made changes nothing.
func (p *project) leftWithout(u plan.Unit) string {
	var out []string
	last := p.stayOn(p.runtime(u.Runtime))
	for on := p.at(u).below(); on.in != nil && on.in.unit(on.id).Kind == plan.UnitRuntime; on = on.below() {
		if on.request().State == plan.WorkMerged {
			last = fmt.Sprintf(stayOnLower, on.leadsTo())
			break
		}
		if on.request().Gone() {
			continue
		}
		statement := stayIfNext
		if len(out) == 0 {
			statement = stayIfMerged
		}
		out = append(out, fmt.Sprintf(statement, p.shortOf(on), on.leadsTo()))
	}
	if len(out) > 0 {
		last = fmt.Sprintf(stayIfNot, last)
	}
	return sentences(append(out, last)...)
}
