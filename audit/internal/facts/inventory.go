package facts

import (
	"maps"
	"slices"
)

// Located is one locked location of a package with the identity Assess gives its copies.
type Located struct {
	Copy
	// Parents lists the incoming declarations as "<parent package or manifest>>declared name",
	// sorted and unique: the stable declaring-edge lineage of the location.
	Parents []string
	// Scope is the strongest scope at which any root reaches the location.
	ReachScope string
}

// Inventory is the located view of a whole lockfile graph: every location of the named
// packages with its anchor and ID, the reach of every node, and the graph's gaps.
type Inventory struct {
	Copies []Located
	// Reach maps every node location to the members that reach it; nil without member
	// attribution, when MemberReason says why.
	Reach          map[string][]MemberReach
	MemberClosures []MemberClosure
	MemberReason   string
	// Gaps lists the sorted reasons a traversal could not resolve a declaration.
	Gaps []string
	// RoutesComplete is false when the route budget stopped a route description.
	RoutesComplete bool
}

// Locate lists every location of the named packages with the anchors, IDs, routes and member
// reach Assess computes, without judging advisories, and the member reach of every node.
func Locate(graph Graph, dir, ecosystem string, names map[string]bool) Inventory {
	index := indexGraph(graph)
	reached := index.reachability()
	all := func(string, Node) bool { return true }
	reach, closures, reason := index.memberReach(graph, all)
	inv := Inventory{Reach: reach, MemberClosures: closures, MemberReason: reason, RoutesComplete: true}
	inv.Gaps = slices.Sorted(maps.Keys(reached.gaps))
	budget := graphRouteBudget
	copies := []Copy{}
	for _, location := range slices.Sorted(maps.Keys(graph.Nodes)) {
		node := graph.Nodes[location]
		if !names[node.Name] {
			continue
		}
		paths, complete := index.routes(location, &budget)
		inv.RoutesComplete = inv.RoutesComplete && complete
		copies = append(copies, Copy{
			Location: location, Name: node.Name, Version: node.Version, Scope: reached.scopes[location].name(),
			Paths: paths, Members: reach[location], Public: node.Public, Bundled: node.Bundled, BundleOwner: node.BundleOwner,
			Dependents: index.incoming[location],
		})
	}
	assignCopyIDs(dir, ecosystem, copies, index)
	for _, c := range copies {
		parents := map[string]bool{}
		for _, edge := range index.incoming[c.Location] {
			from := edge.Manifest
			if edge.From != "" {
				from = index.nodes[edge.From].Name
			}
			parents[from+">"+edge.Name] = true
		}
		inv.Copies = append(inv.Copies, Located{Copy: c, Parents: slices.Sorted(maps.Keys(parents)), ReachScope: c.Scope})
	}
	return inv
}
