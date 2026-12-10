package facts

import (
	"maps"
	"path"
	"slices"
)

// MemberReach records the strongest scope at which a workspace member reaches a copy.
type MemberReach struct {
	Dir   string `json:"dir"`
	Scope string `json:"scope"`
}

// MemberClosure records the member and the workspaces reachable through its local links.
type MemberClosure struct {
	Dir     string   `json:"dir"`
	Closure []string `json:"closure"`
}

// MemberScope returns production if any selected member reaches the copy in production.
func MemberScope(reach []MemberReach, dirs []string) string {
	scope := ""
	for _, member := range reach {
		if !slices.Contains(dirs, member.Dir) {
			continue
		}
		if member.Scope == "prod" {
			return "prod"
		}
		scope = "dev"
	}
	return scope
}

// ExclusiveTo reports whether every non-root member reaching a copy is in the closure.
func ExclusiveTo(reach []MemberReach, closure map[string]bool) bool {
	return !slices.ContainsFunc(reach, func(member MemberReach) bool {
		return member.Dir != "." && !closure[member.Dir]
	})
}

// MemberAttributionReason identifies lockfiles whose root edges cannot support a member view.
func MemberAttributionReason(graph Graph) string {
	if graph.MemberReason != "" {
		return graph.MemberReason
	}
	for _, edge := range graph.Edges {
		if edge.From == "" && (!slices.Contains(graph.WorkspaceMembers, path.Dir(edge.Manifest)) ||
			edge.Manifest == "" || edge.Reason == "manifest_missing" || edge.Reason == "missing_importer") {
			return "lockfile graph does not identify every workspace root"
		}
	}
	return ""
}

// WorkspaceReach attributes changed locations to members, even when no advisory flags them.
func WorkspaceReach(graph Graph, locations map[string]bool) map[string][]MemberReach {
	reach, _, _ := indexGraph(graph).memberReach(graph, func(location string, _ Node) bool {
		return locations[location]
	})
	return reach
}

func (index graphIndex) memberReach(graph Graph, interested func(string, Node) bool) (map[string][]MemberReach, []MemberClosure, string) {
	if len(graph.WorkspaceMembers) == 0 {
		return nil, nil, graph.MemberReason
	}
	if reason := MemberAttributionReason(graph); reason != "" {
		return nil, nil, reason
	}
	roots := make(map[string][]Edge)
	for _, edge := range index.roots {
		dir := path.Dir(edge.Manifest)
		roots[dir] = append(roots[dir], edge)
	}
	members := make(map[string][]MemberReach)
	var closures []MemberClosure
	for _, member := range graph.WorkspaceMembers {
		closure := map[string]bool{member: true}
		reach := index.reachFrom(roots[member])
		for location, scope := range reach.scopes {
			node := index.nodes[location]
			if node.Member != "" {
				closure[node.Member] = true
			}
			if interested != nil && interested(location, node) {
				members[location] = append(members[location], MemberReach{Dir: member, Scope: scope.name()})
			}
		}
		closures = append(closures, MemberClosure{Dir: member, Closure: slices.Sorted(maps.Keys(closure))})
	}
	return members, closures, ""
}
