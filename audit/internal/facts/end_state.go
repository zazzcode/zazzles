package facts

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// claim is what a release says about another package: that it needs a version of a range, or refuses one.
type claim struct {
	name, selector string
	needs          bool
}

// clash is a claim that the version of the other package does not meet. Both are installed today, so the plan
// says which version they have.
type clash struct {
	from, to string
	claim
}

// endState is the project after every move of a plan, where the package manager installs one version of
// each package: which packages are still there, which of them do not go together, and which are affected.
//
// Rule: which release of a new package the package manager takes is not known before it runs. So a new package
// is never part of a clash. Of its releases that go with the plan the highest one is expected, and what that
// one needs is still there. A package without such a release, or whose releases the run did not read, is open,
// and so is a planned release whose own needs could not be read.
type endState struct {
	here     map[string]bool
	clashes  map[clash]bool
	affected map[string]bool
	open     map[string]unread
}

// unread is a package of which Audit cannot tell what it needs in the end. from is the location that brings it.
// inPlan says that it is a planned release itself, which concerns the plan even when no affected package is gone.
// read says that the run read its releases and none goes with the plan: that is one of the refusals.
type unread struct {
	from         string
	inPlan, read bool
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
// today that is what the lockfile shows, with the range of its release where a lockfile has none and the run read
// it. known is false when the release was not read in full.
func (t *together) claims(location string) (out []claim, known bool) {
	node := t.graph.nodes[location]
	if version, moved := t.at[location]; moved {
		return t.claimsOf(location+"\x00"+version, t.release(location))
	}
	for _, edge := range t.graph.outgoing[location] {
		if edge.ExcludedBy == "" && traversable(edge.Kind) {
			if edge.Range == "" {
				edge.Range = t.readRange(location, edge.Name)
			}
			out = append(out, claim{edge.Name, edge.Range, true})
		}
	}
	for _, name := range slices.Sorted(maps.Keys(node.Conflicts)) {
		out = append(out, claim{name, node.Conflicts[name], false})
	}
	return out, true
}

// readRange is what the release of today asks of a package, "" when the run did not read it.
func (t *together) readRange(location, name string) string {
	source, node := t.source, t.graph.nodes[location]
	t.source, node.Location = &cachedSource{}, location
	defer func() { t.source = source }()
	release, read := t.snapshot(node).Releases[node.Version]
	if !read {
		return ""
	}
	all, _ := t.claimsOf(location+"\x00"+node.Version, release)
	if i := slices.IndexFunc(all, func(c claim) bool { return c.needs && c.name == name }); i >= 0 {
		return all[i].selector
	}
	return ""
}

func (t *together) claimsOf(key string, release Release) ([]claim, bool) {
	if saved, ok := t.read[key]; ok {
		return saved, saved != nil
	}
	t.read[key], _ = t.claimsIn(release)
	return t.read[key], t.read[key] != nil
}

// claimsIn reads the claims of a release, nil when it was not read in full.
func (t *together) claimsIn(release Release) (out []claim, known bool) {
	if dependencies, known := releaseDependencies(release); known {
		out = []claim{}
		for _, d := range dependencies {
			out = append(out, claim{d.name, d.selector, true})
		}
		for _, name := range slices.Sorted(maps.Keys(release.Conflicts)) {
			out = append(out, claim{name, release.Conflicts[name], false})
		}
	}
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
	e := endState{here: map[string]bool{}, clashes: map[clash]bool{}, affected: map[string]bool{}, open: map[string]unread{}}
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
	type need struct {
		from string
		claim
	}
	var fresh []need
	clashes := map[clash]bool{}
	walk := func() {
		for ; len(queue) > 0; queue = queue[1:] {
			from := queue[0]
			all, known := t.claims(from)
			if !known {
				e.open[t.graph.nodes[from].Name] = unread{from, true, false}
			}
			for _, c := range all {
				installed := t.graph.byName[c.name]
				if len(installed) == 1 && installed[0] != from { // The rule is for one version of each package.
					if ok, known := t.meets(c, t.version(installed[0])); known && !ok {
						clashes[clash{from, installed[0], c}] = true
					}
				}
				if c.needs {
					for _, location := range installed {
						add(location)
					}
					if len(installed) == 0 && !t.needsToday(from, c.name) {
						fresh = append(fresh, need{from, c})
					}
				}
			}
		}
	}
	walk()
	for c := range clashes {
		if e.here[c.to] {
			e.clashes[c] = true
		}
	}
	for seen := map[claim]bool{}; len(fresh) > 0; walk() {
		n := fresh[0]
		if fresh = fresh[1:]; seen[n.claim] {
			continue
		}
		seen[n.claim] = true
		all, known := t.brought(n.from, n.claim, func(c claim) bool {
			for _, location := range t.graph.byName[c.name] {
				if ok, known := t.meets(c, t.version(location)); known && !ok && (c.needs || e.here[location]) {
					return false
				}
			}
			return true
		})
		if all == nil {
			e.open[n.name] = unread{n.from, false, known}
		}
		for _, c := range all {
			if !c.needs {
				continue
			}
			for _, location := range t.graph.byName[c.name] {
				add(location)
			}
			if len(t.graph.byName[c.name]) == 0 {
				fresh = append(fresh, need{n.from, c})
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

// needsToday says whether today's version of a location needs a package too. Then the project does without it
// today, and the plan brings nothing new.
func (t *together) needsToday(location, name string) bool {
	return slices.ContainsFunc(t.graph.outgoing[location], func(e Edge) bool { return e.Name == name })
}

// brought lists the claims of the highest release of a new package of which every claim fits, or gives nil.
// known says whether the run read its releases: it makes no request.
func (t *together) brought(from string, c claim, fits func(claim) bool) (claims []claim, known bool) {
	saved, root := t.source, t.root
	t.source, t.root = &cachedSource{}, Edge{To: from}
	defer func() { t.source, t.root = saved, root }()
	_, selector := t.constraint(c.name, c.selector)
	known = t.snapshot(Node{Location: "resolved:" + c.name, Name: c.name, Public: true}).Complete
	t.expectedThat(c.name, selector, func(release Release) bool {
		all, read := t.claimsIn(release)
		if read && slices.ContainsFunc(all, func(c claim) bool { return !fits(c) }) {
			return false
		}
		claims, known = all, read
		return true
	})
	return claims, known
}
