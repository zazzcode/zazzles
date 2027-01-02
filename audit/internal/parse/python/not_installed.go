package python

import (
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// NotOnPython has the locations that are locked only for another Python than the one of the graph. Of a package
// that this does not prove, such as one for another platform, it says nothing.
func (g ProjectionGraph) NotOnPython() map[string]bool {
	env := map[string]string{}
	for _, name := range []string{"python_version", "python_full_version"} {
		if value, known := g.Environment[name]; known {
			env[name] = value
		}
	}
	excludes := func(marker string) bool {
		active, known := model.PythonMarker(marker, env)
		return known && !active
	}
	out := map[string]bool{}
	// The marker of a package itself stands at an edge that leads from nowhere to its place.
	own := func(e facts.Edge) bool { return e.From == "" && e.To != "" && e.ExcludedBy != "" }
	var edges []facts.Edge
	for _, e := range g.Edges {
		if !own(e) {
			edges = append(edges, e)
		} else if excludes(e.Marker) {
			out[e.To] = true
		}
	}
	// What an extra brings in, and a dependency without a name, can lead to any package.
	if slices.ContainsFunc(g.Markers, func(m MarkerDependency) bool { return m.Extras && !excludes(m.Edge.Marker) }) ||
		slices.ContainsFunc(edges, func(e facts.Edge) bool { return e.Name == "" }) {
		return out
	}
	here := g.reached(edges, func(e facts.Edge) bool { return excludes(e.Marker) || out[e.From] })
	for location := range g.reached(edges, func(facts.Edge) bool { return false }) {
		if !here[location] {
			out[location] = true
		}
	}
	return out
}

// reached has the locations that the project can lead to without the edges that skip names. Which of several
// locked versions an edge selects is not asked, so it can have too many, and never too few.
func (g ProjectionGraph) reached(edges []facts.Edge, skip func(facts.Edge) bool) map[string]bool {
	byName, from := map[string][]string{}, map[string][]facts.Edge{}
	for location, node := range g.Nodes {
		byName[node.Name] = append(byName[node.Name], location)
	}
	for _, e := range edges {
		from[e.From] = append(from[e.From], e)
	}
	out, next := map[string]bool{}, []string{""}
	for len(next) > 0 {
		at := next[0]
		next = next[1:]
		for _, e := range from[at] {
			if skip(e) {
				continue
			}
			for _, location := range byName[e.Name] {
				if !out[location] {
					out[location], next = true, append(next, location)
				}
			}
		}
	}
	return out
}
