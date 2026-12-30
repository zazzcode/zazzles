// Package facts assesses installed dependency copies against saved audit evidence.
package facts

import (
	"cmp"
	"slices"
)

// Graph preserves locked locations and the declarations that resolve to them.
type Graph struct {
	Nodes            map[string]Node
	Edges            []Edge
	WorkspaceMembers []string
	MemberReason     string
	// SourceNames lists packages from a path, git or URL that are locked without a node, so a
	// declaration of one is not taken for a missing release.
	SourceNames []string
	// Followed holds, for a name that one manifest declares in several sections, the declaration that the package
	// manager follows, where Edges has another one.
	Followed []Edge
}

// Origins of a node that is no registry release.
const (
	OriginSource  = "source"
	OriginProject = "project"
)

// Node is one locked installation or a local workspace link target.
type Node struct {
	Location                 string
	Member                   string
	Ecosystem                string
	Environment              map[string]string
	InventoryOnly            bool
	ExcludedBy               string
	Platforms, Architectures []string
	Name                     string
	Version                  string
	Scope                    string
	Public                   bool
	// Origin is OriginSource for a copy that is no registry release (git, URL, path or workspace)
	// and OriginProject for the audited project itself; empty for a registry release.
	Origin      string
	Bundled     *bool
	BundleOwner string
	Override    *Override
	// OverridesByEdgeName is set when the project's overrides bind the name a dependency is
	// declared under, not the package a copy is (a Yarn resolution): an override reaches the
	// copy only through the edges of its selector's name, and none reaches an alias.
	OverridesByEdgeName bool
	// Conflicts maps a package name to the version constraint this locked copy refuses to
	// coexist with (Composer `conflict`). Nil when the lock evidences none.
	Conflicts map[string]string
	// FlexRequire is the Symfony Flex `extra.symfony.require` constraint of the root manifest,
	// set on symfony/* copies when symfony/flex is locked. Flex filters those packages to it, so
	// it binds a copy whose locked version already satisfies it.
	FlexRequire string
	// ReleaseAge is the package manager's minimum release age for this project, nil when none
	// applies or it is not evidenced.
	ReleaseAge *ReleaseAgePolicy
	// AdvisoryUndecided is set when the text of a publisher's advisory does not settle whether it
	// affects this version.
	AdvisoryUndecided bool
}

// Override is a recorded declaration that applies to the locked copy.
type Override struct {
	Source   string `json:"source"`
	Selector string `json:"selector"`
	Range    string `json:"range"`
	Verified bool   `json:"verified"`
}

// Edge records a dependency declaration and its resolved location, when known.
// A manifest root has an empty From and a project-relative Manifest path.
type Edge struct {
	From       string `json:"from,omitempty"`
	To         string `json:"to,omitempty"`
	Manifest   string `json:"manifest,omitempty"`
	Name       string `json:"name,omitempty"`
	Range      string `json:"range,omitempty"`
	Kind       string `json:"kind,omitempty"`
	Reason     string `json:"reason,omitempty"`
	Pin        *bool  `json:"pin,omitempty"`
	ExcludedBy string `json:"excluded_by,omitempty"`
	Group      string `json:"group,omitempty"`
	Workspace  string `json:"workspace,omitempty"`
	Marker     string `json:"marker,omitempty"`
}

// Route is one shortest explanatory path from a manifest declaration.
type Route struct {
	Manifest  string   `json:"manifest"`
	Name      string   `json:"name"`
	Range     string   `json:"range,omitempty"`
	Kind      string   `json:"kind"`
	Scope     string   `json:"scope"`
	Locations []string `json:"locations"`
}

type scopeSet uint8

const (
	production scopeSet = 1 << iota
	development
)

func rootScope(kind string) scopeSet {
	if kind == "dev" {
		return development
	}
	if traversable(kind) {
		return production
	}
	return 0
}

func traversable(kind string) bool {
	return kind == "prod" || kind == "optional" || kind == "peer"
}

func (s scopeSet) name() string {
	switch {
	case s&production != 0:
		return "prod"
	case s&development != 0:
		return "dev"
	default:
		return "unknown"
	}
}

type graphIndex struct {
	nodes    map[string]Node
	roots    []Edge
	incoming map[string][]Edge
	outgoing map[string][]Edge
	// byName lists the sorted locations of every locked node of a package name.
	byName map[string][]string
	// conflictors lists the sorted locations of nodes whose Conflicts name a package.
	conflictors map[string][]string
}

func indexGraph(graph Graph) graphIndex {
	index := graphIndex{
		nodes: graph.Nodes, incoming: make(map[string][]Edge), outgoing: make(map[string][]Edge),
		byName: make(map[string][]string), conflictors: make(map[string][]string),
	}
	for location, node := range graph.Nodes {
		index.byName[node.Name] = append(index.byName[node.Name], location)
		for name := range node.Conflicts {
			index.conflictors[name] = append(index.conflictors[name], location)
		}
	}
	for _, locations := range index.byName {
		slices.Sort(locations)
	}
	for _, locations := range index.conflictors {
		slices.Sort(locations)
	}
	for _, edge := range graph.Edges {
		if edge.From == "" {
			index.roots = append(index.roots, edge)
		} else {
			index.outgoing[edge.From] = append(index.outgoing[edge.From], edge)
		}
		if edge.To != "" {
			index.incoming[edge.To] = append(index.incoming[edge.To], edge)
		}
	}
	slices.SortFunc(index.roots, compareEdge)
	index.roots = slices.CompactFunc(index.roots, equalEdge)
	for location, edges := range index.incoming {
		slices.SortFunc(edges, compareEdge)
		index.incoming[location] = slices.CompactFunc(edges, equalEdge)
	}
	for location, edges := range index.outgoing {
		slices.SortFunc(edges, compareEdge)
		index.outgoing[location] = slices.CompactFunc(edges, equalEdge)
	}
	return index
}

func compareEdge(a, b Edge) int {
	return cmp.Or(
		cmp.Compare(a.To, b.To), cmp.Compare(a.From, b.From), cmp.Compare(a.Manifest, b.Manifest),
		cmp.Compare(a.Name, b.Name), cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Range, b.Range),
		cmp.Compare(a.Reason, b.Reason), cmp.Compare(a.ExcludedBy, b.ExcludedBy),
		cmp.Compare(a.Group, b.Group), cmp.Compare(a.Workspace, b.Workspace), cmp.Compare(a.Marker, b.Marker),
	)
}

func equalEdge(a, b Edge) bool {
	return compareEdge(a, b) == 0
}

type reachability struct {
	scopes map[string]scopeSet
	gaps   map[string]scopeSet
}

func (index graphIndex) reachability() reachability {
	reached := index.reachFrom(index.roots)
	for location, node := range index.nodes {
		if node.InventoryOnly {
			reached.scopes[location] |= rootScope(node.Scope)
		}
	}
	return reached
}

func (index graphIndex) reachFrom(roots []Edge) reachability {
	reached := reachability{scopes: make(map[string]scopeSet), gaps: make(map[string]scopeSet)}
	type entry struct {
		location string
		scope    scopeSet
	}
	var queue []entry
	follow := func(edge Edge, scope scopeSet) {
		if edge.ExcludedBy != "" || reached.scopes[edge.To]&scope != 0 {
			return
		}
		_, installed := index.nodes[edge.To]
		if edge.To == "" || !installed {
			reached.gaps[edgeGap(edge, "unresolved_dependency")] |= scope
			return
		}
		reached.scopes[edge.To] |= scope
		queue = append(queue, entry{edge.To, scope})
	}
	for _, edge := range roots {
		scope := rootScope(edge.Kind)
		if scope == 0 || edge.Manifest == "" {
			reached.gaps[edgeGap(edge, "manifest_scope_missing")] |= production | development
			continue
		}
		follow(edge, scope)
	}
	for i := 0; i < len(queue); i++ {
		for _, edge := range index.outgoing[queue[i].location] {
			switch {
			case traversable(edge.Kind):
				follow(edge, queue[i].scope)
			case edge.Kind != "dev":
				reached.gaps[edgeGap(edge, "dependency_scope_missing")] |= queue[i].scope
			}
		}
	}
	return reached
}

func edgeGap(edge Edge, fallback string) string {
	if edge.Reason != "" {
		return edge.Reason
	}
	return fallback
}

// Limit the work spent on descriptions of routes. Scope membership uses its own
// full-graph traversal, so an unfinished display never implies an absent route.
const graphRouteBudget = 2_000_000

func (index graphIndex) routes(target string, budget *int) ([]Route, bool) {
	paths := []Route{}
	distance := map[string]int{target: 0}
	queue := []string{target}
	for i := 0; i < len(queue); i++ {
		location := queue[i]
		for _, edge := range index.incoming[location] {
			if !spendVisit(budget) {
				return paths, false
			}
			_, known := index.nodes[edge.From]
			if edge.From == "" || !known || !traversable(edge.Kind) {
				continue
			}
			if _, seen := distance[edge.From]; !seen {
				distance[edge.From] = distance[location] + 1
				queue = append(queue, edge.From)
			}
		}
	}
	for _, root := range index.roots {
		if !spendVisit(budget) {
			return paths, false
		}
		count, ok := distance[root.To]
		scope := rootScope(root.Kind)
		if !ok || scope == 0 || root.Manifest == "" {
			continue
		}
		locations := []string{root.To}
		for count > 0 {
			last := locations[len(locations)-1]
			for _, next := range index.outgoing[last] {
				if !spendVisit(budget) {
					return paths, false
				}
				if remaining, exists := distance[next.To]; traversable(next.Kind) && exists && remaining == count-1 {
					locations = append(locations, next.To)
					count--
					break
				}
			}
		}
		paths = append(paths, Route{root.Manifest, root.Name, root.Range, root.Kind, scope.name(), locations})
	}
	return paths, true
}

func spendVisit(budget *int) bool {
	if *budget <= 0 {
		return false
	}
	*budget -= 1
	return true
}
