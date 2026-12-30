package npm

import (
	"encoding/json"
	"errors"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/nodelocal"
)

// ErrCopyLockVersion identifies a v1 lockfile without exact install locations.
var ErrCopyLockVersion = errors.New("npm v1 lockfile has no installed copy locations")

// CopyGraph reads npm v2 or v3 lockfile locations, retaining each resolved dependency edge.
func CopyGraph(data []byte, members []string) (facts.Graph, error) {
	lock, err := readLockfile(data)
	if err != nil {
		return facts.Graph{}, err
	}
	if lock.Version == 1 {
		return facts.Graph{}, ErrCopyLockVersion
	}
	graph := facts.Graph{Nodes: make(map[string]facts.Node)}
	if len(members) == 0 {
		members = []string{"."}
	}
	members = slices.Compact(slices.Sorted(slices.Values(members)))
	graph.WorkspaceMembers = slices.Clone(members)
	locals := make(map[string]bool)
	for _, member := range members {
		locals[member] = true
	}
	for location, entry := range lock.Packages {
		if entry == nil || !entry.Link {
			continue
		}
		if nodelocal.Inside(entry.Resolved) {
			locals[entry.Resolved] = true
		} else if _, name, installed := nodelocal.Installation(location); installed {
			// A link to a folder outside the project has no node.
			graph.SourceNames = append(graph.SourceNames, name)
		}
	}
	slices.Sort(graph.SourceNames)
	for location, entry := range lock.Packages {
		if entry == nil || entry.Link || !nodelocal.Inside(location) {
			continue
		}
		_, name, installed := nodelocal.Installation(location)
		if !installed && !locals[location] {
			continue
		}
		if entry.Name != "" {
			name = entry.Name
		} else if !installed {
			name = path.Base(location)
			if scope := path.Base(path.Dir(location)); strings.HasPrefix(scope, "@") {
				name = scope + "/" + name
			}
		}
		if !model.IsNPMPackageName(name) {
			continue
		}
		node := facts.Node{Location: location, Name: name, Scope: "prod", Bundled: &entry.InBundle}
		if !installed && slices.Contains(members, location) {
			node.Member = location
		}
		if json.Unmarshal(entry.OS, &node.Platforms) != nil {
			node.Platforms = nil
		}
		if json.Unmarshal(entry.CPU, &node.Architectures) != nil {
			node.Architectures = nil
		}
		switch {
		case entry.Extraneous, !installed:
			node.Scope = "unknown"
		case entry.Dev:
			node.Scope = "dev"
		}
		if !installed || sourceDependency(entry.Resolved) {
			node.Origin = facts.OriginSource
		}
		if model.IsVersion(entry.Version) {
			node.Version = entry.Version
			node.Public = installed && registryCopy(name, entry.Version, entry.Resolved, entry.InBundle)
		}
		graph.Nodes[location] = node
	}
	for _, member := range members {
		root := member
		if member == "." {
			root = ""
		} else if !nodelocal.Inside(member) {
			return facts.Graph{}, errors.New("invalid npm workspace location")
		}
		manifest := path.Join(member, "package.json")
		entry := lock.Packages[root]
		if entry == nil || entry.Link {
			graph.Edges = append(graph.Edges, facts.Edge{Manifest: manifest, Kind: "prod", Reason: "manifest_missing"})
			continue
		}
		first := len(graph.Edges)
		graph.Edges = appendCopyEdges(graph.Edges, graph.Nodes, lock, root, manifest, entry)
		for _, edge := range graph.Edges[first:] {
			// npm follows dev, then optional, then peer, then prod. The edges above keep optional, prod, peer, dev.
			if declared, both := entry.Development[edge.Name]; both && edge.Kind != "dev" {
				edge.Range, edge.Kind = copyRange(declared), "dev"
				graph.Followed = append(graph.Followed, edge)
			} else if declared, both := entry.Peer[edge.Name]; both && edge.Kind == "prod" {
				edge.Range, edge.Kind = copyRange(declared), "peer"
				graph.Followed = append(graph.Followed, edge)
			}
		}
	}
	for _, location := range slices.Sorted(maps.Keys(graph.Nodes)) {
		entry := lock.Packages[location]
		if entry.InBundle {
			node := graph.Nodes[location]
			node.BundleOwner = bundleOwner(graph.Nodes, location)
			graph.Nodes[location] = node
		}
		graph.Edges = appendCopyEdges(graph.Edges, graph.Nodes, lock, location, "", entry)
	}
	return graph, nil
}

// sourceDependency reports whether npm resolved a package from git, a file or a plain URL. A
// registry's tarball address has "/-/" in it, or "/download/" on GitHub Packages.
func sourceDependency(resolved string) bool {
	return resolved != "" && (!strings.HasPrefix(resolved, "https://") && !strings.HasPrefix(resolved, "http://") ||
		!strings.Contains(resolved, "/-/") && !strings.Contains(resolved, "/download/"))
}

func bundleOwner(nodes map[string]facts.Node, location string) string {
	for {
		parent, _, _ := nodelocal.Installation(location)
		node, ok := nodes[parent]
		if !ok {
			return ""
		}
		if node.Bundled != nil && !*node.Bundled {
			return parent
		}
		location = parent
	}
}

func appendCopyEdges(edges []facts.Edge, nodes map[string]facts.Node, lock lockfile,
	location, manifest string, entry *packageEntry) []facts.Edge {
	declarations := make(map[string]facts.Edge)
	// npm treats a dependency declared optional as optional even when it is also
	// listed under dependencies. Development declarations apply at manifest roots.
	for _, section := range []struct {
		kind   string
		ranges map[string]string
	}{
		{"dev", entry.Development},
		{"peer", entry.Peer},
		{"prod", entry.Dependencies},
		{"optional", entry.Optional},
	} {
		if section.kind == "dev" && manifest == "" {
			continue
		}
		for name, declared := range section.ranges {
			declarations[name] = facts.Edge{From: location, Manifest: manifest, Name: name, Range: copyRange(declared), Kind: section.kind}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(declarations)) {
		edge := declarations[name]
		if manifest != "" {
			edge.From = ""
		}
		if !model.IsNPMPackageName(name) {
			edge.Name, edge.Range, edge.Reason = "", "", "unsupported_dependency_name"
			edges = append(edges, edge)
			continue
		}
		from := location
		if parent, _, installed := nodelocal.Installation(location); edge.Kind == "peer" && manifest == "" && installed {
			// A peer resolves beside or above an installed package.
			from = parent
		}
		target := resolve(lock, from, name)
		switch {
		case target == "" && edge.Kind == "peer" && entry.optionalPeerOnly(name):
			edge.Reason, edge.ExcludedBy = "optional_peer_absent", "npm-optional-peer"
		case nodes[target].Location == "":
			edge.Reason = "unresolved_dependency"
		case edge.Range == "":
			edge.To, edge.Reason = target, "unavailable_range"
		default:
			edge.To = target
		}
		edges = append(edges, edge)
	}
	return edges
}

var safeCopySelector = regexp.MustCompile(`^[0-9A-Za-z._+*~^<>=| -]+$`)

func copyRange(declared string) string {
	selector := declared
	if alias, found := strings.CutPrefix(declared, "npm:"); found {
		index := strings.LastIndex(alias, "@")
		if index <= 0 {
			if model.IsNPMPackageName(alias) {
				return declared
			}
			return ""
		}
		if !model.IsNPMPackageName(alias[:index]) {
			return ""
		}
		selector = alias[index+1:]
	}
	if strings.TrimSpace(selector) == "" || !safeCopySelector.MatchString(selector) {
		return ""
	}
	return declared
}

// ExactCopyAdvisories joins saved npm nodes to the advisories that identify their copies.
func ExactCopyAdvisories(data []byte, graph facts.Graph) map[string][]string {
	src, err := readReport(data)
	if err != nil {
		return nil
	}
	exact := make(map[string][]string)
	for name, entry := range src.Vulnerabilities {
		advisories, err := readEntry(name, entry, nil)
		if err != nil {
			return nil
		}
		singleAdvisory := len(entry.Via) == 1 && len(advisories) == 1
		for _, location := range entry.Nodes {
			node, ok := graph.Nodes[location]
			if !ok || name != node.Name || node.Version == "" {
				continue
			}
			for _, advisory := range advisories {
				if advisory.name != node.Name || strings.TrimSpace(advisory.Affected) == "" {
					continue
				}
				matches, supported := MatchRange(node.Version, advisory.Affected)
				// A sole direct advisory accounts for every exact node reported by npm.
				if supported && matches || !supported && singleAdvisory {
					exact[location] = append(exact[location], advisory.IDs[len(advisory.IDs)-1])
				}
			}
		}
	}
	for location, ids := range exact {
		slices.Sort(ids)
		exact[location] = slices.Compact(ids)
	}
	return exact
}
