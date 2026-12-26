package maven

import (
	"cmp"
	"slices"

	"deps.dev/util/resolve"
	"deps.dev/util/resolve/dep"
)

// Graph is what Maven would install for one file, and who needs what.
type Graph struct {
	Name, Version string // the file's own coordinates
	Nodes         []Node
	Edges         []Edge
}

// Node is one package of the graph.
type Node struct {
	Name, Version, Scope string // Name is groupId:artifactId
	Direct               bool   // the file declares it
	// Missing is empty, or group:artifact:version of the document that the registry does not hold:
	// the package's own, or a parent or an imported BOM of it. The package has no edges then.
	Missing string
}

// Edge says that one package needs another. From and To are Name@Version; the file itself is "".
type Edge struct{ From, To, Requirement, Scope string }

// Limit names what a resolution did not read or did not apply, or a choice that it made.
type Limit struct {
	Kind     string
	Subjects []string
}

// The kinds of a Limit. LimitDeclarationsNotRead concerns files of the target only.
const (
	LimitDeclarationsNotRead         = "declarations_not_read"
	LimitRegistryDeclarationsNotRead = "registry_declarations_not_read"
	LimitRepositoriesNotContacted    = "repositories_not_contacted"
	LimitProfilesNotActive           = "profiles_not_active"
	LimitProfileConditionsNotRead    = "profile_conditions_not_read"
	LimitJavaLevel                   = "java_level"
	LimitJavaLevelUnknown            = "java_level_unknown"
	LimitManagedNotApplied           = "managed_not_applied"
	LimitRelocated                   = "relocated"
)

// limits collects subjects by kind.
type limits map[string][]string

func (l limits) add(kind, subject string) { l[kind] = append(l[kind], subject) }

func (l limits) sorted() []Limit {
	var result []Limit
	for kind, subjects := range l {
		slices.Sort(subjects)
		result = append(result, Limit{Kind: kind, Subjects: slices.Compact(subjects)})
	}
	slices.SortFunc(result, func(a, b Limit) int { return cmp.Compare(a.Kind, b.Kind) })
	return result
}

// newGraph turns the library's graph into a sorted one with Maven's scopes.
func newGraph(c coordinates, g *resolve.Graph, missing map[resolve.VersionKey]coordinates) Graph {
	result := Graph{Name: c.name(), Version: c.version}
	scopes := mavenScopes(g)
	direct := map[resolve.NodeID]bool{}
	for _, edge := range g.Edges {
		direct[edge.To] = direct[edge.To] || edge.From == 0
		result.Edges = append(result.Edges, Edge{From: nodeName(g, edge.From), To: nodeName(g, edge.To),
			Requirement: edge.Requirement, Scope: edgeScope(edge.Type)})
	}
	for id, node := range g.Nodes[1:] {
		id := resolve.NodeID(id + 1)
		n := Node{Name: node.Version.Name, Version: node.Version.Version, Scope: scopes[id], Direct: direct[id]}
		if document, ok := missing[node.Version]; ok {
			n.Missing = document.String()
		}
		result.Nodes = append(result.Nodes, n)
	}
	slices.SortFunc(result.Nodes, func(a, b Node) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Version, b.Version))
	})
	slices.SortFunc(result.Edges, func(a, b Edge) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To),
			cmp.Compare(a.Requirement, b.Requirement), cmp.Compare(a.Scope, b.Scope))
	})
	result.Edges = slices.Compact(result.Edges)
	return result
}

func nodeName(g *resolve.Graph, id resolve.NodeID) string {
	if id == 0 {
		return ""
	}
	key := g.Nodes[id].Version
	return key.Name + "@" + key.Version
}

// edgeScope is the scope that the declaration behind an edge gives.
func edgeScope(edge dep.Type) string {
	if edge.HasAttr(dep.Test) {
		return "test"
	}
	if scope, ok := edge.GetAttr(dep.Scope); ok {
		return scope
	}
	return "compile"
}

// width orders the scopes. system is the narrowest: it counts when nothing else gives a scope.
// An unknown scope, "", is narrower than all.
var width = map[string]int{"compile": 5, "runtime": 4, "provided": 3, "test": 2, "system": 1}

// mavenScopes gives every package its scope as Maven settles it, which is for each artifact:
//
//  1. A declaration of the file fixes the scope of the artifact it names.
//  2. Any other artifact takes the widest scope that the edges to it hand down.
//  3. A package takes the widest scope of its artifacts, and hands that down.
//
// The steps repeat until nothing changes. A scope only gets wider, so this ends, also on a cycle.
func mavenScopes(g *resolve.Graph) []string {
	type placed struct {
		node     resolve.NodeID
		artifact artifact
	}
	on := func(edge resolve.Edge) placed {
		return placed{edge.To, artifactOn(g.Nodes[edge.To].Version.Name, edge.Type)}
	}
	packages := make([]string, len(g.Nodes))
	widen := func(node resolve.NodeID, scope string) bool {
		if width[scope] <= width[packages[node]] {
			return false
		}
		packages[node] = scope
		return true
	}
	declared := map[placed]bool{}
	for _, edge := range g.Edges {
		// Two declarations can name one artifact after a relocation. Maven keeps the first.
		if at := on(edge); edge.From == 0 && !declared[at] {
			declared[at] = true
			widen(edge.To, edgeScope(edge.Type))
		}
	}
	for changed := true; changed; {
		changed = false
		for _, edge := range g.Edges {
			if edge.From == 0 || packages[edge.From] == "" || declared[on(edge)] {
				continue
			}
			if widen(edge.To, handedDown(edgeScope(edge.Type), packages[edge.From])) {
				changed = true
			}
		}
	}
	return packages
}

// handedDown is the scope that an edge gives below a parent with this scope.
func handedDown(own, parent string) string {
	if own == "system" || own == "test" || parent == "compile" {
		return own
	}
	return parent
}
