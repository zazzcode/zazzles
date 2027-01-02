package remediationplan

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
)

// This file carries the work on one plan over to the next one.

// Carry gives the work on an old plan as the projects of a record about a new one. The work fits the old plan, and its entries
// have the titles that the page of that plan gives them. Rule: an entry follows what its pull request does. When the new plan has
// a pull request that does the same, the entry is about that one. Every other entry goes into Earlier with the reason, and one
// that nobody began is left out. An entry of Earlier is asked the same again. Only one that was done does not go back: its work
// had ended, and a plan in between did not ask for it, so the plan that asks again needs it again.
// Every plan with a pull request asks for the tests, so that says nothing about them. An entry of a shared pull request is
// about every project that shares it, and stands where the new plan has it.
//
// A planned pull request has one entry. Several can be about it, such as two upgrades of a runtime that is shared now. The
// place goes to one that lives before one that is closed or was not made, and then to an upgrade that is known to change the same
// file before one of an unknown file. Between equals an entry of the old plan comes before
// one of Earlier, because another project can have its pull request, and then the order of the record decides. One that lives and
// that the new plan replaced can be brought up to it only when no other one has or gets that place.
func Carry(old Record, work Work, now Record) []WorkProject {
	work = work.Once()
	out := Work{Projects: slices.Clone(work.Projects)}
	for i := range out.Projects {
		out.Projects[i].Requests, out.Projects[i].Earlier = []Request{}, nil
	}
	type carried struct {
		Earlier
		project int      // the one that had it
		to      SeenUnit // the planned pull request that it is about now, if there is one
		double  bool     // another entry has that one
	}
	var entries []carried
	for i, p := range work.Projects {
		for _, r := range p.Requests {
			if r.Begun() {
				was := old.Projects[old.at(p.name())]
				unit := was.unit(r.Unit)
				entries = append(entries, carried{Earlier: Earlier{Request: r, Does: was.does(unit), StatedFile: was.statedFile(unit)}, project: i})
			}
		}
	}
	for i, p := range work.Projects {
		for _, e := range p.Earlier {
			entries = append(entries, carried{Earlier: e, project: i})
		}
	}

	type place struct {
		project int
		unit    string
	}
	taken := map[place]*carried{}
	var livingFirst []*carried
	for i := range entries {
		livingFirst = append(livingFirst, &entries[i])
	}
	slices.SortStableFunc(livingFirst, func(a, b *carried) int { return falseFirst(!a.lives(), !b.lives()) })
	settle := func(e *carried, at []SeenUnit) {
		for _, u := range at {
			if e.to.Named == "" && taken[place{u.Project, u.Named}] == nil {
				taken[place{u.Project, u.Named}], e.to = e, u
			}
		}
		e.double = e.to.Named == "" && (e.double || len(at) > 0)
	}
	for _, lives := range []bool{true, false} {
		those := slices.DeleteFunc(slices.Clone(livingFirst), func(e *carried) bool { return e.lives() != lives })
		for _, e := range those {
			inFile, _ := now.doing(e.Earlier, work.Projects[e.project].name())
			settle(e, inFile)
		}
		for _, e := range those {
			_, unknown := now.doing(e.Earlier, work.Projects[e.project].name())
			settle(e, unknown)
		}
	}
	for _, e := range livingFirst {
		switch {
		case e.double:
			e.Reason = EarlierDuplicate
		case e.to.Named == "" && !e.done():
			var instead SeenUnit
			e.Reason, instead = now.without(work.Projects[e.project].name(), e.Request)
			if at := (place{instead.Project, instead.Named}); e.lives() && e.Reason == EarlierReplaced {
				switch {
				case taken[at] == nil || !taken[at].Made(): // an entry without a pull request has no draft to go on with
					taken[at] = e
				case !taken[at].real(e.Request): // one real pull request can stand for two planned ones
					e.Reason = EarlierDuplicate
				}
			}
		}
	}

	for _, e := range entries {
		e.Name = ""
		if e.to.Named == "" {
			out.Projects[e.project].Earlier = append(out.Projects[e.project].Earlier, e.Earlier)
			continue
		}
		of := now.Projects[e.to.Project]
		to := out.of(of.name())
		if to < 0 {
			to, out.Projects = len(out.Projects), append(out.Projects, WorkProject{Dir: of.Dir, Ecosystem: of.Ecosystem, Requests: []Request{}})
		}
		e.Unit, e.Title = e.to.Named, ""
		out.Projects[to].Requests = append(out.Projects[to].Requests, e.Request)
	}
	return out.Once().Projects
}

// doing lists the planned pull requests that do the same as an entry, none for one that was done. inFile are those of every
// project that change the version in the same file, and unknown those of its own project where one of the two files is not
// known. Two upgrades in different files are not the same. Its own project, and the same ID, come first.
func (r Record) doing(e Earlier, own ProjectName) (inFile, unknown []SeenUnit) {
	for i, p := range r.Projects {
		for _, u := range r.Seen(i) {
			of := r.Projects[u.Project]
			unit := of.unit(u.Named)
			file, mine := of.statedFile(unit), p.name() == own
			switch {
			case of.does(unit) != e.Does || e.done() && unit.Kind != UnitTests:
			case file != "" && file == e.StatedFile && mine:
				inFile = slices.Insert(inFile, 0, u)
			case file != "" && file == e.StatedFile:
				inFile = append(inFile, u)
			case mine && (file == "" || e.StatedFile == ""):
				unknown = append(unknown, u)
			}
		}
	}
	slices.SortStableFunc(unknown, func(a, b SeenUnit) int { return falseFirst(a.Named != e.Unit, b.Named != e.Unit) })
	return inFile, unknown
}

// statedFile is the file whose version a pull request for a runtime changes, "" when that is not known, and for each other one.
func (p Project) statedFile(u Unit) string {
	for _, r := range p.Runtimes {
		if r.ID == u.Runtime {
			return r.StatedFile
		}
	}
	return ""
}

// lives tells an entry whose pull request can still be merged, or was.
func (r Request) lives() bool { return r.Made() && !r.Gone() }

// ended tells whether the remediation has nothing more to do for an entry. A closed one is left out: there the owner decided.
func (r Request) ended() bool { return r.State == WorkMerged || r.State == WorkNotMade }

// done tells an entry whose work had ended, and that a later plan did not ask for any more.
func (e Earlier) done() bool { return e.Reason == EarlierDone && e.ended() }

// StillAsked names each planned pull request whose work ended and that the plan asks for all the same, without the tests.
func (w Work) StillAsked(r Record) []string {
	var out []string
	for _, p := range w.Projects {
		for _, e := range p.Requests {
			if e.ended() && r.Projects[r.at(p.name())].unit(e.Unit).Kind != UnitTests {
				out = append(out, fmt.Sprintf("project %q (%s), unit %q (%s)", p.Dir, p.Ecosystem, e.Unit, e.State))
			}
		}
	}
	return out
}

// at gives the position of a project, -1 when the record does not have it.
func (r Record) at(name ProjectName) int {
	return slices.IndexFunc(r.Projects, func(p Project) bool { return p.name() == name })
}

func (w Work) of(name ProjectName) int {
	return slices.IndexFunc(w.Projects, func(p WorkProject) bool { return p.name() == name })
}

func (p WorkProject) name() ProjectName { return ProjectName{p.Dir, p.Ecosystem} }

// without says why an entry has no place among the pull requests of a project, and which one is there instead.
func (r Record) without(project ProjectName, entry Request) (string, SeenUnit) {
	at := r.at(project)
	switch {
	case at < 0 || r.Projects[at].NoPlan != nil && r.Projects[at].NoPlan.Reason != NoPlanNothingAffected:
		return EarlierNoOrder, SeenUnit{}
	case entry.ended():
		return EarlierDone, SeenUnit{}
	}
	for _, u := range r.Seen(at) {
		if u.ID == entry.Unit {
			return EarlierReplaced, u
		}
	}
	return EarlierNotNeeded, SeenUnit{}
}

// Once gives the record with each real pull request in one place. The entry in Requests is the newer word on it, so the one
// in Earlier is left out. One without an order stays, because its project can come back, and it gets the newer state.
func (w Work) Once() Work {
	w.Projects = slices.Clone(w.Projects)
	requests := []Request{}
	for _, p := range w.Projects {
		requests = append(requests, p.Requests...)
	}
	for i, p := range w.Projects {
		var earlier []Earlier
		for _, e := range p.Earlier {
			newer := slices.IndexFunc(requests, e.real)
			if newer >= 0 && e.Reason != EarlierNoOrder {
				continue
			}
			if newer >= 0 {
				r := requests[newer]
				e.State, e.Number, e.URL, e.Tests = r.State, r.Number, r.URL, r.Tests
			}
			earlier = append(earlier, e)
		}
		w.Projects[i].Earlier = earlier
	}
	w.Projects = slices.DeleteFunc(w.Projects, func(p WorkProject) bool { return len(p.Requests)+len(p.Earlier) == 0 })
	return w
}

// Stands tells whether one reaches the end from each planned pull request when one follows what it stands on. So none is
// missing, and nothing stands on itself, also through another project.
func (r Record) Stands() bool {
	all := 0
	for _, p := range r.Projects {
		all += len(p.Units)
	}
	for _, p := range r.Projects {
		for _, u := range p.Units {
			for steps, in := 0, p; u.Parent != ""; steps++ {
				if u.ParentProject != nil {
					at := r.at(*u.ParentProject)
					if at < 0 {
						return false
					}
					in = r.Projects[at]
				}
				if u = in.unit(u.Parent); u.ID == "" || steps > all {
					return false
				}
			}
		}
	}
	return true
}

// unit gives the planned pull request with an ID, or an empty one.
func (p Project) unit(id string) Unit {
	if i := slices.IndexFunc(p.Units, func(u Unit) bool { return u.ID == id }); i >= 0 {
		return p.Units[i]
	}
	return Unit{}
}

// does names what a planned pull request does: its kind, its steps with the package, the files and the target versions, and the
// change of a runtime. Where it stands in the plan, its ID and what the files say today can change while it stays the same.
func (p Project) does(u Unit) string {
	type change struct{ File, Target string }
	type step struct {
		Kind, Name string
		Changes    []change
	}
	what := struct {
		Kind    string
		Steps   []step
		Runtime []string
	}{Kind: u.Kind}
	for _, s := range p.Steps {
		if s.Place != u.Place || !slices.Contains(u.Steps, s.ID) {
			continue
		}
		of := step{Kind: s.Kind, Name: s.Name}
		for _, e := range s.Edits {
			of.Changes = append(of.Changes, change{e.File, e.Target})
		}
		slices.SortFunc(of.Changes, func(a, b change) int { return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Target, b.Target)) })
		of.Changes = slices.Compact(of.Changes)
		what.Steps = append(what.Steps, of)
	}
	slices.SortFunc(what.Steps, func(a, b step) int { return cmp.Compare(form(a), form(b)) })
	for _, r := range p.Runtimes {
		if r.ID == u.Runtime {
			what.Runtime = []string{r.Name, r.Change, r.TargetLine, r.TargetPublisher}
		}
	}
	return SHA256([]byte(form(what)))
}

// form writes a value of plain texts and lists, which always works.
func form(value any) string {
	data, _ := json.Marshal(value)
	return string(data)
}
