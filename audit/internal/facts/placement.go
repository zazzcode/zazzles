package facts

import (
	"maps"
	"path"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// DependencyPaths returns, for the named package versions, the shortest path from each manifest
// that needs one of its copies, as the audit tools show them. With production, paths that start at
// a development dependency are left out.
func DependencyPaths(graph Graph, wanted map[RecordKey]bool, production bool) map[RecordKey][]model.Path {
	index := indexGraph(graph)
	budget := graphRouteBudget
	paths := map[RecordKey][]model.Path{}
	for _, location := range slices.Sorted(maps.Keys(graph.Nodes)) {
		node := graph.Nodes[location]
		key := RecordKey{node.Name, node.Version}
		if !wanted[key] {
			continue
		}
		routes, _ := index.routes(location, &budget)
		for _, route := range routes {
			if production && route.Scope == "dev" {
				continue
			}
			chain := []string{model.CleanText(route.Name)}
			for i := 1; i < len(route.Locations); i++ {
				chain = append(chain, model.CleanText(edgeName(index, route.Locations[i-1], route.Locations[i])))
			}
			paths[key] = append(paths[key], model.Path{Workspace: path.Dir(route.Manifest), Chain: chain})
		}
	}
	return paths
}
