package facts

import (
	"maps"
	"slices"
)

// ReasonCanBeRefused marks a planned release because of which the package manager can refuse the plan.
const ReasonCanBeRefused = "package_manager_can_refuse"

// refusal is a claim that nothing meets: at is the installed package that makes it, or that brings the new package
// that does. to is the installed package that does not meet it, "" for a new one.
type refusal struct {
	at, name, version, to string
	claim                 claim
}

// fitting looks for a project in which every claim is met.
//
// Rule: the plan holds when each package that no action moves, and each new one whose releases the run read, has a
// release with which every claim is met. Where a claim is not met, each release of the two packages is tried, and of
// what needs them, and the search goes back when that does not help. So the order of the packages does not matter.
// It uses only what the run has read. When there is no such project, the claims that are left say who refuses whom.
type fitting struct {
	*together
	kept  map[string]bool   // the packages whose release is decided
	fresh map[string]string // the release of each new package
	left  int
}

// member is a package of the project after the plan. at is its location, or for a new one the one that brings it.
type member struct {
	at, name, version string
	fresh             bool
}

// unmet lists the claims that no version meets. A new package whose releases the run did not read meets every claim.
func (f *fitting) unmet() (out []refusal) {
	var queue []member
	here, conflicts := map[string]bool{}, []refusal{}
	add := func(m member) {
		if !here[m.name] {
			here[m.name] = true
			queue = append(queue, m)
		}
	}
	installed := func(location string) {
		if location != "" {
			add(member{location, f.graph.nodes[location].Name, f.version(location), false})
		}
	}
	for _, edge := range f.graph.roots {
		if edge.ExcludedBy == "" {
			installed(edge.To)
		}
	}
	for _, location := range f.loose {
		installed(location)
	}
	for ; len(queue) > 0; queue = queue[1:] {
		m := queue[0]
		for _, c := range f.claimsAt(m) {
			r := refusal{m.at, m.name, m.version, "", c}
			version, taken := f.fresh[c.name]
			switch at := f.graph.byName[c.name]; {
			case c.name == m.name:
				continue
			case len(at) > 1: // The rule is for one version of each package.
				if c.needs {
					for _, location := range at {
						installed(location)
					}
				}
				continue
			case len(at) == 1:
				r.to, version, taken = at[0], f.version(at[0]), true
				if c.needs {
					installed(at[0])
				}
				if _, moved := f.at[at[0]]; !moved && !m.fresh && f.at[m.at] == "" {
					continue // It was like this before the plan.
				}
			case !c.needs && !taken, !m.fresh && f.needsToday(m.at, c.name), !f.releases(c.name).Complete:
				continue
			case taken && c.needs:
				add(member{m.at, c.name, version, true})
			}
			if ok, known := f.meets(c, version); taken && (ok || !known) {
				continue
			}
			if c.needs {
				out = append(out, r)
			} else {
				conflicts = append(conflicts, r)
			}
		}
	}
	for _, r := range conflicts {
		if here[r.claim.name] {
			out = append(out, r)
		}
	}
	return out
}

func (f *fitting) claimsAt(m member) (out []claim) {
	if m.fresh {
		out, _ = f.claimsOf("resolved:"+m.name+"\x00"+m.version, f.releases(m.name).Releases[m.version])
	} else {
		out, _ = f.claims(m.at)
	}
	return out
}

// releases are those that the run read of a new package.
func (f *fitting) releases(name string) ReleaseSnapshot { return f.snapshot(resolved(name)) }

func resolved(name string) Node { return Node{Location: "resolved:" + name, Name: name, Public: true} }

// holds looks for releases with which every claim is met, and leaves them in place when it finds them.
func (f *fitting) holds() bool {
	wrong := f.unmet()
	if len(wrong) == 0 {
		return true
	}
	if !spendVisit(&f.left) {
		return false
	}
	// What is changed here is given back when it does not help. The packages of this claim that were tried keep
	// their release then, because every other one failed.
	var tried []string
	defer func() {
		for _, name := range tried {
			delete(f.kept, name)
		}
	}()
	for _, name := range f.around(wrong[0]) {
		tried, f.kept[name] = append(tried, name), true
		put, before, had := f.at, "", false
		key, options := name, []string(nil)
		if at := f.graph.byName[name]; len(at) == 1 {
			key = at[0]
			options, _ = f.options(key)
		} else {
			put, options = f.fresh, f.newOptions(wrong[0])
		}
		before, had = put[key]
		for _, version := range options {
			if put[key] = version; f.holds() {
				tried = nil
				return true
			}
		}
		if delete(put, key); had {
			put[key] = before
		}
		if len(f.graph.byName[name]) == 0 {
			delete(f.kept, name) // Another claim can allow other releases of a new package.
		}
	}
	return false
}

// around lists what can change so that a claim is met: the two packages, and then what needs them.
func (f *fitting) around(r refusal) (out []string) {
	seen := map[string]bool{}
	next := []string{r.claim.name, r.name, f.graph.nodes[r.at].Name}
	for ; len(next) > 0; next = next[1:] {
		name := next[0]
		if seen[name] {
			continue
		}
		seen[name] = true
		at := f.graph.byName[name]
		if !f.kept[name] && (len(at) == 1 || len(at) == 0) {
			out = append(out, name)
		}
		for _, location := range at {
			for _, edge := range f.graph.incoming[location] {
				if edge.From != "" {
					next = append(next, f.graph.nodes[edge.From].Name)
				}
			}
		}
	}
	return out
}

// options are the other releases of an installed package that the project allows: those of its line first, as for
// a set, and the highest first. all is false when there can be more, because something was not read.
func (t *together) options(location string) (out []string, all bool) {
	node := t.graph.nodes[location]
	node.Location = location
	snapshot := t.snapshot(node)
	all = snapshot.Complete
	var far []string
	for _, version := range slices.Backward(t.versions(snapshot)) {
		if !t.newer(node.Version, version) || !t.allowed(node, version, snapshot.Releases[version]) {
			continue
		}
		switch _, known := t.claimsOf(location+"\x00"+version, snapshot.Releases[version]); {
		case !known:
			all = false
		case t.compatible(node.Version, version):
			out = append(out, version)
		default:
			far = append(far, version)
		}
	}
	return append(out, far...), all
}

// newOptions are the releases of a new package that meet the claim of a refusal, the highest first.
func (f *fitting) newOptions(r refusal) (out []string) {
	c, snapshot, node := r.claim, f.releases(r.claim.name), resolved(r.claim.name)
	node.Environment, node.ReleaseAge = f.graph.nodes[r.at].Environment, f.graph.nodes[r.at].ReleaseAge
	for _, version := range slices.Backward(f.versions(snapshot)) {
		ok, _ := f.meets(c, version)
		eligibility, _ := f.eligibility(node, version, snapshot.Releases[version], false)
		if ok && f.policy.Stable(version) && eligibility != "ineligible" {
			out = append(out, version)
		}
	}
	return out
}

// fit asks whether the plan holds as it is. With search, other releases of the packages that no action moves are
// tried too. It gives the release of each moved package, and never asks the registry for anything.
func (t *together) fit(search bool) (at map[string]string, holds bool) {
	source := t.source
	t.source = &cachedSource{}
	defer func() { t.source = source }()
	own := *t
	f := &fitting{together: &own, kept: map[string]bool{}, fresh: map[string]string{}, left: togetherVisits}
	f.together.at = maps.Clone(t.at)
	for location, node := range t.graph.nodes {
		if f.kept[node.Name] = !search || t.fixed[location]; !f.kept[node.Name] {
			delete(f.together.at, location)
		}
	}
	holds = f.holds()
	return f.together.at, holds
}

// refused lists the claims because of which a plan does not hold. A new package takes the highest release that goes
// with every installed one. Without such a release, each package that needs it is named.
func (t *together) refused() []refusal {
	source := t.source
	t.source = &cachedSource{}
	defer func() { t.source = source }()
	f := &fitting{together: t, fresh: map[string]string{}}
	for tried := map[string]bool{}; ; {
		wrong := f.unmet()
		i := slices.IndexFunc(wrong, func(r refusal) bool { return r.to == "" && !tried[r.claim.name] })
		if i < 0 {
			return wrong
		}
		name := wrong[i].claim.name
		tried[name] = true
		refuses := func(r refusal) bool { return r.claim.name == name || r.name == name && r.to != "" }
		for _, version := range f.newOptions(wrong[i]) {
			if f.fresh[name] = version; !slices.ContainsFunc(f.unmet(), refuses) {
				break
			}
			delete(f.fresh, name)
		}
	}
}

// says puts a refusal in words: the two packages at the versions of the plan, and what Audit knows of the one that
// would have to move or to come.
func (t *together) says(r refusal) string {
	out, stuck, all := r.name+" "+r.version, "", true
	for _, side := range [][2]string{{r.at, r.name}, {r.to, r.claim.name}} {
		if t.at[side[0]] == "" {
			if stuck = side[1]; side[0] != "" {
				_, all = t.options(side[0])
			}
		}
	}
	if out += " needs " + r.claim.name; r.to != "" {
		out = r.name + " " + r.version + " refuses " + r.claim.name + " " + t.version(r.to)
	}
	switch {
	case stuck == "":
		return out
	case all:
		return out + ", and Audit found no version of " + stuck + " to go with the plan"
	}
	return out + ", and Audit could not read every version of " + stuck
}
