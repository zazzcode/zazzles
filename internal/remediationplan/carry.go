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
// that nobody began is left out. An entry of Earlier is asked the same again, after those of the old plan. Only one that was done
// does not go back: its work had ended, and a plan in between did not ask for it, so the plan that asks again needs it again.
// Every plan with a pull request asks for the tests, so that says nothing about them.
func Carry(old Record, work Work, now Record) []WorkProject {
	work = work.Once()
	out := Work{Projects: []WorkProject{}}
	at := func(r Record, p WorkProject) Project {
		i := slices.IndexFunc(r.Projects, func(o Project) bool { return p.same(WorkProject{Dir: o.Dir, Ecosystem: o.Ecosystem}) })
		if i < 0 {
			return Project{NoPlan: &Open{}}
		}
		return r.Projects[i]
	}
	for _, p := range work.Projects {
		was, is := at(old, p), at(now, p)
		does := map[string]string{}
		for _, u := range is.Units {
			does[u.ID] = is.does(u)
		}
		var entries []Earlier
		for _, r := range p.Requests {
			if r.Begun() {
				entries = append(entries, Earlier{Request: r, Does: was.does(was.unit(r.Unit))})
			}
		}
		to := WorkProject{Dir: p.Dir, Ecosystem: p.Ecosystem, Requests: []Request{}}
		for _, e := range append(entries, p.Earlier...) {
			e.Name = ""
			free := func(u Unit) bool {
				return does[u.ID] == e.Does && !slices.ContainsFunc(to.Requests, func(r Request) bool { return r.Unit == u.ID })
			}
			i := slices.IndexFunc(is.Units, func(u Unit) bool { return u.ID == e.Unit && free(u) })
			if i < 0 {
				i = slices.IndexFunc(is.Units, free)
			}
			if i >= 0 && (!e.done() || is.Units[i].Kind == UnitTests) {
				e.Unit, e.Title = is.Units[i].ID, ""
				to.Requests = append(to.Requests, e.Request)
				continue
			}
			if !e.done() {
				e.Reason = is.without(e.Request)
			}
			to.Earlier = append(to.Earlier, e)
		}
		if len(to.Requests)+len(to.Earlier) > 0 {
			out.Projects = append(out.Projects, to)
		}
	}
	return out.Once().Projects
}

// ended tells whether the remediation has nothing more to do for an entry. A closed one is left out: there the owner decided.
func (r Request) ended() bool { return r.State == WorkMerged || r.State == WorkNotMade }

// done tells an entry whose work had ended, and that a later plan did not ask for any more.
func (e Earlier) done() bool { return e.Reason == EarlierDone && e.ended() }

// StillAsked names each planned pull request whose work ended and that the plan asks for all the same, without the tests.
func (w Work) StillAsked(r Record) []string {
	var out []string
	for _, p := range w.Projects {
		for _, of := range r.Projects {
			for _, e := range p.Requests {
				if p.same(WorkProject{Dir: of.Dir, Ecosystem: of.Ecosystem}) && e.ended() && of.unit(e.Unit).Kind != UnitTests {
					out = append(out, fmt.Sprintf("project %q (%s), unit %q (%s)", p.Dir, p.Ecosystem, e.Unit, e.State))
				}
			}
		}
	}
	return out
}

// without says why an entry has no place among the pull requests of a project.
func (p Project) without(r Request) string {
	switch {
	case p.NoPlan != nil && p.NoPlan.Reason != NoPlanNothingAffected:
		return EarlierNoOrder
	case r.ended():
		return EarlierDone
	case p.unit(r.Unit).ID != "":
		return EarlierReplaced
	}
	return EarlierNotNeeded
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

// ParentsFirst tells whether what each planned pull request stands on comes before it. So nothing stands on itself, on a later
// one or on one that is missing.
func (r Record) ParentsFirst() bool {
	for _, p := range r.Projects {
		for i, u := range p.Units {
			if u.Parent != "" && !slices.ContainsFunc(p.Units[:i], func(o Unit) bool { return o.ID == u.Parent }) {
				return false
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
