package remediationplan

import (
	"cmp"
	"slices"
	"strings"
)

// source is what several projects can take a runtime from.
type source struct{ runtime, file string }

// sharer is a project with the change of the runtime that it can share.
type sharer struct {
	project int
	runtime Runtime
	unit    string // the ID of the unit that changes it
	trunk   string // the unit that the runtime stands on when the project is alone
}

// joinRuntimes joins projects that take a runtime from one file. Each was placed as if it stood alone, and
// that file has one line to change. So projects with one target share the pull request of the runtime, and
// another target gets one on top, the higher on the lower.
//
// A pull request has one base, and the tests of all these projects must pass on the new version. So their
// trunks stand on each other in the order of the record, and the runtime stands on the last. Each
// trunk can be in one such line only. So a project joins one line, with the first of its runtimes whose
// file and target are known.
func joinRuntimes(projects []Project) {
	shares := map[source][]sharer{}
	var order []source
	for i, p := range projects {
		for _, r := range p.Runtimes {
			at := slices.IndexFunc(p.Units, func(u Unit) bool { return u.Runtime == r.ID })
			if at < 0 || !r.canBeShared() {
				continue
			}
			from := source{r.Name, r.StatedFile}
			if shares[from] == nil {
				order = append(order, from)
			}
			shares[from] = append(shares[from], sharer{i, r, p.Units[at].ID, p.Units[at].Parent})
			break
		}
	}
	for _, from := range order {
		join(projects, shares[from])
	}
}

// canBeShared says that it is known which file the change is made in, and what to.
func (r Runtime) canBeShared() bool {
	return r.StatedFile != "" && r.TargetLine != "" && (r.Change != ChangeBuild || r.TargetPublisher != "")
}

// join puts the trunks of projects that change one line of one file under each other, and the
// changes of that line on the last trunk.
func join(projects []Project, sharers []sharer) {
	if len(sharers) < 2 {
		return
	}
	standsOn := func(i int, u *Unit, in int, parent string) {
		u.Parent, u.ParentProject = parent, nil
		if in != i {
			u.ParentProject = ptrTo(projects[in].name())
		}
	}
	for n, s := range sharers[1:] {
		below := sharers[n]
		standsOn(s.project, &projects[s.project].Units[0], below.project, below.trunk)
	}
	last := sharers[len(sharers)-1]
	in, parent := last.project, last.trunk
	slices.SortStableFunc(sharers, func(a, b sharer) int { return compareLines(a.runtime.TargetLine, b.runtime.TargetLine) })
	for len(sharers) > 0 {
		first := sharers[0]
		same := func(s sharer) bool {
			a, b := first.runtime, s.runtime
			return a.Change == b.Change && a.TargetLine == b.TargetLine && a.TargetPublisher == b.TargetPublisher
		}
		owner := &projects[first.project]
		at := slices.IndexFunc(owner.Units, func(u Unit) bool { return u.ID == first.unit })
		for _, s := range sharers[1:] {
			if !same(s) {
				continue
			}
			p := &projects[s.project]
			owner.Units[at].SharedWith = append(owner.Units[at].SharedWith, p.name())
			p.Units = slices.DeleteFunc(p.Units, func(u Unit) bool { return u.ID == s.unit })
			for i := range p.Units {
				if u := &p.Units[i]; u.ParentProject == nil && u.Parent == s.unit {
					standsOn(s.project, u, first.project, first.unit)
				}
			}
		}
		standsOn(first.project, &owner.Units[at], in, parent)
		in, parent = first.project, first.unit
		sharers = slices.DeleteFunc(sharers, same)
	}
}

// compareLines compares two lines of one runtime by their numbers. Lines without a number are equal to it.
func compareLines(a, b string) int {
	numbers := func(line string) []string {
		return strings.FieldsFunc(line, func(r rune) bool { return r < '0' || r > '9' })
	}
	return slices.CompareFunc(numbers(a), numbers(b), func(a, b string) int {
		a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
		return cmp.Or(cmp.Compare(len(a), len(b)), cmp.Compare(a, b))
	})
}

func (p Project) name() ProjectName { return ProjectName{p.Dir, p.Ecosystem} }

func ptrTo[T any](v T) *T { return &v }

// SeenUnit is a unit as a project sees it: with the place, the parent and the runtime that it has when the
// project stands alone. Project is the position of the project that has it in the record, and Named its ID
// there. They are another project's when that one has the pull request for both.
type SeenUnit struct {
	Unit
	Project int
	Named   string
}

// Seen lists the planned pull requests of a project in reading order, also the one that another project
// has for it. What each one really stands on is said by the record, at Project and Named.
func (r Record) Seen(project int) []SeenUnit {
	p := r.Projects[project]
	own := func(u Unit) SeenUnit { return SeenUnit{Unit: u, Project: project, Named: u.ID} }
	joined, others := false, []SeenUnit{}
	for i, of := range r.Projects {
		for _, u := range of.Units {
			joined = joined || i == project && (u.ParentProject != nil || len(u.SharedWith) > 0)
			if slices.Contains(u.SharedWith, p.name()) {
				others = append(others, SeenUnit{Project: i, Named: u.ID})
			}
		}
	}
	var out []SeenUnit
	if joined || len(others) > 0 {
		for _, u := range buildProject(p.input()).Units {
			seen := own(u)
			if p.unit(u.ID).ID == "" && len(others) > 0 {
				seen.Project, seen.Named, others = others[0].Project, others[0].Named, others[1:]
			}
			out = append(out, seen)
		}
		known := func(s SeenUnit) bool { return r.Projects[s.Project].unit(s.Named).ID != "" }
		if len(others) == 0 && !slices.ContainsFunc(out, func(s SeenUnit) bool { return !known(s) }) {
			return out
		}
		out = nil // Other rules made this record. Its own units are still known.
	}
	for _, u := range p.Units {
		if u.ParentProject != nil {
			u.Parent, u.ParentProject = "", nil
		}
		out = append(out, own(u))
	}
	return out
}

// otherProject gives the project that has a pull request of this project for both, nil when this one has it.
func (r Record) otherProject(project ProjectName, unit string) *ProjectName {
	at := r.at(project)
	if at < 0 || r.Projects[at].unit(unit).ID != "" {
		return nil
	}
	for _, u := range r.Seen(at) {
		if u.ID == unit {
			return ptrTo(r.Projects[u.Project].name())
		}
	}
	return nil
}
