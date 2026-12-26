package maven

import (
	"cmp"
	"maps"
	"slices"
)

// Graph is what Maven would install for one file, and who needs what.
type Graph struct {
	Name, Version string // the file's own coordinates
	Nodes         []Node
	Edges         []Edge
	// Files are the files of the target that the resolution read, by their path in the target,
	// sorted: the file itself, its parents in the target, the BOMs that it imports from the target,
	// and the same for every module of the project that was collected. Each of them decides the
	// graph, also one that is no module and is not named pom.xml.
	Files []string
}

// Node is one package of the graph.
type Node struct {
	Name, Version, Scope string // Name is groupId:artifactId
	Direct               bool   // the file declares it
	// Missing is empty, or group:artifact:version of the document that the registry does not hold:
	// the package's own, or a parent or an imported BOM of it. The package has no edges then.
	Missing string
	// Invalid is empty, or the reason why a document of the package cannot be used as a POM. Maven
	// warns and installs the package without its dependencies, and so the package has no edges.
	Invalid string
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
	LimitRelocated                   = "relocated"
	// LimitRegistryDocumentsNotRead names a package of the graph whose POM, or a parent or a BOM of
	// it, is held and cannot be used. See Node.Invalid.
	LimitRegistryDocumentsNotRead = "registry_documents_not_read"
	// LimitRegistryProfilesNotJudged names a profile in a POM of the registry, or of another module,
	// that would change what the POM requires and that Maven judges on the computer that builds.
	LimitRegistryProfilesNotJudged = "registry_profiles_not_judged"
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

// graph turns the settled tree into the sorted graph of packages. A package is one node, whatever
// the number of its artifacts: it takes the widest of their scopes. A package with the file's own
// coordinates is the file.
func (r *resolution) graph() Graph {
	result := Graph{Name: r.own.name(), Version: r.own.version, Files: r.files()}
	installed := r.installed()
	alive := map[*node]bool{}
	packages := map[string]*Node{}
	for _, n := range installed {
		alive[n] = true
		key := r.nodeKey(n)
		if key == "" {
			continue
		}
		known := packages[key]
		if known == nil {
			known = &Node{Name: n.artifact.name, Version: n.installedVersion(), Scope: knownScope(n.scope)}
			packages[key] = known
		}
		if scope := knownScope(n.scope); width[scope] > width[known.Scope] {
			known.Scope = scope
		}
		known.Missing, known.Invalid = cmp.Or(known.Missing, n.missing), cmp.Or(known.Invalid, n.invalid)
	}
	for _, from := range append([]*node{r.root}, installed...) {
		fromKey := r.nodeKey(from)
		if from != r.root && fromKey == "" {
			continue // The file's own dependencies are the edges of the file.
		}
		for _, needed := range r.settled.collected[from.children] {
			winner := r.settled.winners[needed.group]
			if winner == nil || !alive[winner] {
				continue
			}
			to := r.nodeKey(winner)
			result.Edges = append(result.Edges, Edge{From: fromKey, To: to, Requirement: needed.text, Scope: knownScope(needed.edgeScope)})
			if from == r.root && to != "" {
				packages[to].Direct = true
			}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(packages)) {
		result.Nodes = append(result.Nodes, *packages[key])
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

// nodeKey is Name@Version of a node, and "" for the file and for a package with its coordinates.
func (r *resolution) nodeKey(n *node) string {
	if n == r.root || n.artifact.name == r.own.name() && n.installedVersion() == r.own.version {
		return ""
	}
	return n.artifact.name + "@" + n.installedVersion()
}

// width orders the scopes for a package with several artifacts.
var width = map[string]int{"compile": 5, "runtime": 4, "provided": 3, "test": 2, "system": 1}
