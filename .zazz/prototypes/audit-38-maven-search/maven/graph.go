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
	// Unversioned are the declarations in files of the target that have no version after
	// management. Maven refuses such a project. The resolution leaves them out and names them in
	// the limit declarations_not_read; here each one is a Value with an empty Text, and Apply
	// writes a version into the declaration. In the order of the model.
	Unversioned []Value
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
// Requirement is the version text that Maven worked with: that of the declaration or, where the
// file's management sets the version, that of the management. Asked is the version text before
// the file's management replaced it: that of the declaration in the POM of From or, when the
// package was relocated, the version that the relocation names. Maven's verbose tree prints it
// as "version managed from". For a declaration of the file that nothing overruled, the two are
// the same.
type Edge struct{ From, To, Requirement, Scope, Asked string }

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
	// LimitRegistryNotAskedForOwnName names a module of the project that is required with a range.
	// Maven takes the highest version of the range that the project or the registry holds. Audit
	// does not ask a registry for the list of versions of a name of the project, so it knows the
	// project's versions only. Another version of such a name, by its exact coordinates, is asked
	// for: see the specification, "What is asked of the registry about the project's own names".
	LimitRegistryNotAskedForOwnName = "registry_not_asked_for_own_name"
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
	result := Graph{Name: r.own.name(), Version: r.own.version}
	result.Files = r.files()
	for _, e := range r.top.model.left {
		if e.kind == declaration && e.origin.inTarget() && e.settled.ArtifactID != "" && e.settled.Version == "" {
			v := entryText(nil, e).value
			v.File, v.Text, v.Readers = e.origin.path, "", []string{v.Artifact}
			result.Unversioned = append(result.Unversioned, v)
		}
	}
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
		for _, needed := range r.settled.collected[from.children] {
			// A dependency that is still in the tree is its own end. One that lost leads to the
			// winner of its group, when there is one.
			end := needed
			if !alive[end] {
				end = r.settled.winners[needed.group]
			}
			if end == nil || !alive[end] {
				continue
			}
			to := r.nodeKey(end)
			if fromKey == "" && to == "" {
				continue // The file needs itself: no edge says more than the node does.
			}
			result.Edges = append(result.Edges, Edge{From: fromKey, To: to, Requirement: needed.text, Scope: knownScope(needed.edgeScope), Asked: needed.wanted})
			if fromKey == "" {
				packages[to].Direct = packages[to].Direct || from == r.root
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
			cmp.Compare(a.Requirement, b.Requirement), cmp.Compare(a.Scope, b.Scope), cmp.Compare(a.Asked, b.Asked))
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
