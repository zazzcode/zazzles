package facts

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// ReasonReleasesRefuse marks a planned release that does not go with another one of the plan.
const ReasonReleasesRefuse = "planned_releases_refuse_each_other"

// claim is what a release says about another package: that it needs a version of a range, or refuses one.
type claim struct {
	name, selector string
	needs          bool
}

// clash is a claim that the version of the other package does not meet. A package that is new to the project
// has no location, so its claims count for the location that brings it.
type clash struct {
	from, to string
	claim
}

// endState is the project after every move of a plan, where the package manager installs one version of
// each package: which packages are still there, which of them do not go together, and which are affected.
type endState struct {
	here     map[string]bool
	clashes  map[clash]bool
	affected map[string]bool
	// unread are the packages that come in and whose releases the run did not read, with what brings them.
	unread map[string]string
}

// worseThan names the packages of a clash, or one with an advisory, that the other state does not have.
func (e endState) worseThan(o endState) []string {
	for _, c := range slices.SortedFunc(maps.Keys(e.clashes), compareClashes) {
		if !o.clashes[c] {
			return []string{c.to, c.from}
		}
	}
	for _, location := range slices.Sorted(maps.Keys(e.affected)) {
		if !o.affected[location] {
			return []string{location}
		}
	}
	return nil
}

// refuses says whether the version at a location does not go with another one.
func (e endState) refuses(location string) bool {
	for c := range e.clashes {
		if c.from == location || c.to == location {
			return true
		}
	}
	return false
}

func compareClashes(a, b clash) int {
	return cmp.Or(strings.Compare(a.from, b.from), strings.Compare(a.to, b.to), strings.Compare(a.selector, b.selector))
}

// claims lists what the version that the plan has at a location says about other packages. For the version of
// today that is what the lockfile shows. known is false when the release was not read in full.
func (t *together) claims(location string) (out []claim, known bool) {
	node := t.graph.nodes[location]
	if version, moved := t.at[location]; moved {
		return t.claimsOf(location+"\x00"+version, t.release(location))
	}
	for _, edge := range t.graph.outgoing[location] {
		if edge.ExcludedBy == "" && traversable(edge.Kind) {
			out = append(out, claim{edge.Name, edge.Range, true})
		}
	}
	for _, name := range slices.Sorted(maps.Keys(node.Conflicts)) {
		out = append(out, claim{name, node.Conflicts[name], false})
	}
	return out, true
}

func (t *together) claimsOf(key string, release Release) ([]claim, bool) {
	if saved, ok := t.read[key]; ok {
		return saved, saved != nil
	}
	var out []claim
	if dependencies, known := releaseDependencies(release); known {
		out = []claim{}
		for _, d := range dependencies {
			out = append(out, claim{d.name, d.selector, true})
		}
		for _, name := range slices.Sorted(maps.Keys(release.Conflicts)) {
			out = append(out, claim{name, release.Conflicts[name], false})
		}
	}
	t.read[key] = out
	return out, out != nil
}

// meets says whether a version meets a claim. known is false when the range cannot be read.
func (t *together) meets(c claim, version string) (ok, known bool) {
	_, selector := t.constraint(c.name, c.selector)
	holds, known := t.match(version, selector)
	return holds == c.needs, known
}

// end works out the state after every move. A package is there when the project declares it, when a package
// that is there needs it, or when nothing that Audit read needs it today either.
func (t *together) end() endState {
	e := endState{here: map[string]bool{}, clashes: map[clash]bool{}, affected: map[string]bool{}, unread: map[string]string{}}
	var queue []string
	add := func(location string) {
		if location != "" && !e.here[location] {
			e.here[location] = true
			queue = append(queue, location)
		}
	}
	for _, edge := range t.graph.roots {
		if edge.ExcludedBy == "" {
			add(edge.To)
		}
	}
	for _, location := range t.loose {
		add(location)
	}
	said, fresh := map[clash]bool{}, map[claim]bool{}
	var follow func(from string, all []claim)
	follow = func(from string, all []claim) {
		for _, c := range all {
			installed := t.graph.byName[c.name]
			for _, location := range installed {
				if said[clash{from, location, c}] = len(installed) == 1; c.needs {
					add(location)
				}
			}
			if !c.needs || len(installed) > 0 || fresh[c] {
				continue
			}
			fresh[c] = true
			if brought, known := t.brought(from, c); known {
				follow(from, brought)
			} else {
				e.unread[c.name] = from
			}
		}
	}
	for i := 0; i < len(queue); i++ {
		all, _ := t.claims(queue[i])
		follow(queue[i], all)
	}
	for c, one := range said { // The rule is for one version of each package.
		if one && c.from != c.to && e.here[c.to] {
			if ok, known := t.meets(c.claim, t.version(c.to)); known && !ok {
				e.clashes[c] = true
			}
		}
	}
	for location, copy := range t.copies {
		if version, moved := t.at[location]; e.here[location] {
			if status, _ := t.classifyVersion(copy, version); !moved || status == rejected {
				e.affected[location] = true
			}
		}
	}
	return e
}

// brought lists the claims of a package that is new to the project, at the release that the package manager is
// expected to take. It makes no request: known is false when the run did not read the releases.
func (t *together) brought(from string, c claim) ([]claim, bool) {
	saved, root := t.source, t.root
	t.source, t.root = &cachedSource{}, Edge{To: from}
	defer func() { t.source, t.root = saved, root }()
	_, selector := t.constraint(c.name, c.selector)
	version, release, ok := t.expectedVersion(c.name, selector)
	if !ok {
		return nil, false
	}
	return t.claimsOf(c.name+"\x00"+version, release)
}
