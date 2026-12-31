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

// pair names the two packages of a refusal. What needs a new package is one pair with it, because one release of the
// new package has to do for all of them.
func (r refusal) pair() [2]string {
	if r.to == "" {
		return [2]string{"", r.claim.name}
	}
	return [2]string{r.name, r.claim.name}
}

// fitting looks for a project in which every claim is met.
//
// Rule: the plan holds when each package that no action moves, and each new one whose releases the run read, has a
// release with which every claim is met. Every pair that is not met is set aside first. Then one after the other is
// taken back, and is solved when the project holds with it. So a pair that nothing solves does not stand in the way of the
// others, and the pairs that are left are the refusals. To solve one, each release of the two packages is tried, and of
// what needs them, and the search goes back when that does not help. It uses only what the run has read.
type fitting struct {
	*together
	kept  map[string]bool   // the packages whose release is decided
	fresh map[string]string // the release of each new package
	// aside are the pairs that need not be met. The value says that the search for one ran to its end.
	aside map[[2]string]bool
	left  int // how many projects may still be looked at, for all pairs together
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

// holds looks for releases with which every claim is met that is not set aside, and leaves them in place when it finds
// them. At the limit the whole search ends, and nothing is looked at any more.
func (f *fitting) holds() bool {
	if !spendVisit(&f.left) {
		return false
	}
	wrong := slices.DeleteFunc(f.unmet(), func(r refusal) bool { _, aside := f.aside[r.pair()]; return aside })
	if len(wrong) == 0 {
		return true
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
		if f.left == 0 {
			return false
		}
		tried, f.kept[name] = append(tried, name), true
		put, key, options := f.at, name, []string(nil)
		if at := f.graph.byName[name]; len(at) == 1 {
			key = at[0]
			options, _ = f.options(key)
		} else {
			put, options = f.fresh, f.newOptions(wrong[0])
		}
		before, had := put[key]
		if had {
			options = append(options, "") // It can also stay as it is today.
		}
		for i := 0; i < len(options) && f.left > 0; i++ {
			if put[key] = options[i]; options[i] == "" {
				delete(put, key)
			}
			if f.holds() {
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

// fit takes back one pair after the other, and gives the project that is found and the refusals that are left. It never
// asks the registry for anything.
func (t *together) fit() (*fitting, []refusal) {
	own := *t
	own.source, own.at = &cachedSource{}, maps.Clone(t.at)
	f := &fitting{&own, nil, map[string]string{}, map[[2]string]bool{}, togetherVisits}
	wrong := f.unmet()
	// Two planned releases go together only when one of the packages leaves the project. They come last, so that a search
	// that mostly finds nothing does not take the tries of the others.
	planned := func(r refusal) int {
		if t.fixed[r.at] && t.fixed[r.to] {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(wrong, func(a, b refusal) int { return planned(a) - planned(b) })
	for _, r := range wrong {
		f.aside[r.pair()] = false
	}
	try := func(follow bool) bool {
		f.fresh, f.kept = map[string]string{}, map[string]bool{}
		for location, node := range t.graph.nodes {
			f.kept[node.Name] = !follow || t.fixed[location]
		}
		return f.holds()
	}
	for _, r := range wrong {
		if ended, aside := f.aside[r.pair()]; !aside || ended {
			continue
		}
		fresh := f.fresh
		delete(f.aside, r.pair())
		if !try(false) && !try(true) { // First only new packages change: that is a short search, and often enough.
			f.fresh, f.aside[r.pair()] = fresh, f.left > 0
		}
	}
	return f, f.unmet()
}

// says puts a refusal in words: the two packages at the versions of the plan, and what Audit knows of the one that
// would have to move or to come.
func (f *fitting) says(r refusal) string {
	out, stuck, all := r.name+" "+r.version, "", f.aside[r.pair()]
	for _, side := range [][2]string{{r.at, r.name}, {r.to, r.claim.name}} {
		if f.at[side[0]] == "" {
			if stuck = side[1]; side[0] != "" {
				_, read := f.options(side[0])
				all = all && read
			}
		}
	}
	if out += " needs " + r.claim.name; r.to != "" {
		out = r.name + " " + r.version + " refuses " + r.claim.name + " " + f.version(r.to)
	}
	switch {
	case stuck == "":
		return out
	case all:
		return out + ", and Audit found no version of " + stuck + " to go with the plan"
	}
	return out + ", and Audit could not check every version of " + stuck
}
