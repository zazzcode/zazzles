package evidence

import (
	"cmp"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	// locationCap bounds the rows; audit query copy stays the route to the rest.
	locationCap = 2000
	// listCap bounds each row's roots and parents.
	listCap = 5
)

// locations lists every affected or unknown-status copy of the selected projects at copy
// precision. Copies outside the requested scope are not rows.
func locations(in Input, views []projectView) ([]Location, int) {
	var rows []Location
	for _, v := range views {
		if v.copies == nil {
			continue
		}
		var graph *facts.Graph
		loaded := false
		for _, c := range v.copies.Copies {
			if c.Status != statusAffected && (c.Status != statusUnknown || c.Reason == reasonOutOfScope) {
				continue
			}
			if !loaded && in.Graph != nil && slices.ContainsFunc(c.Dependents, func(e facts.Edge) bool { return e.From != "" }) {
				graph, loaded = in.Graph(v.index), true
			}
			rows = append(rows, location(v, c, graph))
		}
	}
	slices.SortStableFunc(rows, func(a, b Location) int { return cmp.Compare(a.Project, b.Project) })
	if len(rows) > locationCap {
		return rows[:locationCap], len(rows) - locationCap
	}
	return rows, 0
}

func location(v projectView, c facts.Copy, graph *facts.Graph) Location {
	row := Location{Copy: optional(c.ID), Project: v.project.Dir, Package: c.Name, Version: optional(c.Version),
		Scope: c.Scope, Status: c.Status, Roots: []Root{}, Parents: []Parent{}, Advisories: primaryIDs(v.project, c), Origin: "lockfile"}
	if c.Reason == reasonUnmatchedAdvisory {
		row.Origin = "native_report"
	}
	var roots []Root
	for _, route := range c.Paths {
		roots = append(roots, Root{Manifest: route.Manifest, Name: route.Name, Range: optional(route.Range)})
	}
	roots = uniqueSorted(roots, func(a, b Root) int {
		return cmp.Or(cmp.Compare(a.Manifest, b.Manifest), cmp.Compare(a.Name, b.Name), compareOptional(a.Range, b.Range))
	})
	row.RootsTotal = len(roots)
	row.Roots = append(row.Roots, roots[:min(len(roots), listCap)]...)
	var parents []Parent
	for _, e := range c.Dependents {
		parent := Parent{Name: e.Manifest, Range: optional(e.Range)}
		if e.From != "" {
			// Without the graph node the parent is named by its location.
			parent.Name = e.From
			if graph != nil {
				if node, ok := graph.Nodes[e.From]; ok {
					parent.Name = cmp.Or(node.Name, parent.Name)
					parent.Version = optional(node.Version)
				}
			}
		}
		parents = append(parents, parent)
	}
	parents = uniqueSorted(parents, func(a, b Parent) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), compareOptional(a.Version, b.Version), compareOptional(a.Range, b.Range))
	})
	row.ParentsTotal = len(parents)
	row.Parents = append(row.Parents, parents[:min(len(parents), listCap)]...)
	return row
}

// primaryIDs maps the copy's native advisory IDs to the primary IDs of its record's advisories.
func primaryIDs(p model.Project, c facts.Copy) []string {
	key := facts.RecordKey{Name: c.Name, Version: c.Version}
	if c.Record != nil {
		key = *c.Record
	}
	ids := []string{}
	for _, native := range c.AdvisoryIDs {
		id := native
		for _, l := range p.Libraries {
			if l.Name != key.Name || l.Version != key.Version {
				continue
			}
			for _, a := range l.Advisories {
				if slices.Contains(a.IDs, native) {
					id = a.ID()
				}
			}
		}
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

func compareOptional(a, b *string) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	return cmp.Compare(*a, *b)
}

func uniqueSorted[T any](items []T, compare func(a, b T) int) []T {
	slices.SortFunc(items, compare)
	return slices.CompactFunc(items, func(a, b T) bool { return compare(a, b) == 0 })
}
