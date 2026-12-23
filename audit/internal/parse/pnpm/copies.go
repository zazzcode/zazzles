package pnpm

import (
	"errors"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// ImporterPrefix marks a workspace importer node in the copy graph.
const ImporterPrefix = "importer:"

// ErrCopyLockVersion identifies a pnpm lockfile outside the copy reader's supported formats.
var ErrCopyLockVersion = errors.New("copy inventory requires a pnpm v9 lockfile")

var (
	snapshotLocation = regexp.MustCompile(`^[a-zA-Z0-9@/._+()=-]+$`)
	selectorToken    = regexp.MustCompile(`^[a-zA-Z0-9._+*^~<>=| -]+$`)
)

// CopyGraph reads the installed registry snapshots and importer dependency edges of a v9 lockfile.
func CopyGraph(data []byte, members []string) (facts.Graph, error) {
	lock, err := readInventoryLock(data)
	if err != nil {
		return facts.Graph{}, err
	}
	if lock.Version != "" && lock.Version != "9.0" {
		return facts.Graph{}, ErrCopyLockVersion
	}
	if lock.Version != "9.0" || lock.Importers == nil {
		return facts.Graph{}, errors.New("pnpm copy inventory is missing importer declarations")
	}
	graph := copyGraph{Graph: facts.Graph{Nodes: make(map[string]facts.Node, len(lock.Snapshots))}}
	for _, location := range slices.Sorted(maps.Keys(lock.Snapshots)) {
		name, version, key, snapshot := registryReference("", location)
		if key == "" || snapshot != location || !snapshotLocation.MatchString(location) {
			continue
		}
		pkg := lock.Packages[key]
		var platforms, architectures []string
		if pkg.OS.Decode(&platforms) != nil {
			platforms = nil
		}
		if pkg.CPU.Decode(&architectures) != nil {
			architectures = nil
		}
		graph.Nodes[location] = facts.Node{
			Platforms: platforms, Architectures: architectures,
			Location: location, Name: name, Version: version,
			Public: pkg.publicRegistry(name, version) && !strings.Contains(location, "(patch_hash="),
		}
	}
	for _, location := range slices.Sorted(maps.Keys(graph.Nodes)) {
		node, snapshot := graph.Nodes[location], lock.Snapshots[location]
		peers := lock.Packages[node.Name+"@"+node.Version].PeerDependencies
		graph.addSnapshotEdges(location, "prod", snapshot.Dependencies, peers)
		graph.addSnapshotEdges(location, "optional", snapshot.Optional, peers)
	}
	graph.addImporterEdges(lock.Importers, members)
	graph.WorkspaceMembers = slices.Sorted(maps.Keys(lock.Importers))
	if lock.Settings.ExcludeLinksFromLockfile {
		graph.MemberReason = "excludeLinksFromLockfile: true"
	}
	return graph.Graph, nil
}

type copyGraph struct{ facts.Graph }

func (g *copyGraph) addSnapshotEdges(from, kind string, dependencies, peers map[string]string) {
	for _, name := range slices.Sorted(maps.Keys(dependencies)) {
		edge := facts.Edge{From: from, Name: name, Kind: kind}
		if selector, ok := peers[name]; ok {
			edge.Kind, edge.Range = "peer", CopySelector(selector)
		}
		g.Edges = append(g.Edges, g.resolveRegistry(edge, dependencies[name]))
	}
}

func (g *copyGraph) addImporterEdges(importers map[string]inventoryImporter, members []string) {
	roots := slices.Clone(members)
	slices.Sort(roots)
	var pending []string
	seen := make(map[string]bool)
	for _, member := range slices.Compact(roots) {
		if !safeImporterPath(member) {
			g.Edges = append(g.Edges, facts.Edge{Reason: "unsupported_importer"})
			continue
		}
		manifest := path.Join(member, "package.json")
		if importer, ok := importers[member]; ok {
			pending = append(pending, g.importerEdges(importers, member, "", manifest, importer)...)
		} else {
			g.Edges = append(g.Edges, facts.Edge{Manifest: manifest, Reason: "missing_importer"})
		}
	}
	for i := 0; i < len(pending); i++ {
		target := pending[i]
		if seen[target] {
			continue
		}
		seen[target] = true
		pending = append(pending, g.importerEdges(importers, target, ImporterPrefix+target, "", importers[target])...)
	}
}

func (g *copyGraph) importerEdges(importers map[string]inventoryImporter, member, from, manifest string, importer inventoryImporter) []string {
	var linked []string
	for _, dependencyGroup := range []struct {
		kind string
		deps map[string]inventoryDependency
	}{
		{"prod", importer.Dependencies},
		{"optional", importer.Optional},
		{"dev", importer.Development},
	} {
		if from != "" && dependencyGroup.kind == "dev" {
			continue
		}
		for _, name := range slices.Sorted(maps.Keys(dependencyGroup.deps)) {
			dep := dependencyGroup.deps[name]
			edge := facts.Edge{From: from, Manifest: manifest, Name: name, Range: CopySelector(dep.Specifier), Kind: dependencyGroup.kind}
			if reference, ok := strings.CutPrefix(dep.Version, "link:"); ok && model.IsNPMPackageName(name) {
				if target, ok := workspaceLink(importers, member, reference); ok {
					edge.To = ImporterPrefix + target
					g.Nodes[edge.To] = facts.Node{Location: edge.To, Member: target, Origin: facts.OriginSource}
					linked = append(linked, target)
				} else {
					edge.Reason = "unsupported_workspace_link"
				}
			} else {
				edge = g.resolveRegistry(edge, dep.Version)
			}
			g.Edges = append(g.Edges, edge)
		}
	}
	return linked
}

func (g *copyGraph) resolveRegistry(edge facts.Edge, reference string) facts.Edge {
	if !model.IsNPMPackageName(edge.Name) {
		edge.Name, edge.Range, edge.Reason = "", "", "unsupported_dependency_name"
	} else if _, _, _, snapshot := registryReference(edge.Name, reference); !snapshotLocation.MatchString(snapshot) {
		edge.Reason = "unsupported_resolution"
	} else if _, ok := g.Nodes[snapshot]; !ok {
		edge.Reason = "missing_snapshot"
	} else {
		edge.To = snapshot
	}
	return edge
}

func workspaceLink(importers map[string]inventoryImporter, member, reference string) (string, bool) {
	if reference == "" || path.IsAbs(reference) || strings.ContainsAny(reference, "\\:\x00") {
		return "", false
	}
	target := path.Join(member, reference)
	_, ok := importers[target]
	return target, ok && safeImporterPath(target)
}

func safeImporterPath(p string) bool {
	return p != "" && !path.IsAbs(p) && path.Clean(p) == p && p != ".." && !strings.HasPrefix(p, "../") &&
		!strings.ContainsAny(p, "\\:\x00") && model.CleanText(p) == p
}

// CopySelector saves semver constraints and safe local-protocol selector forms without retaining URLs.
func CopySelector(raw string) string {
	if len(raw) > 256 {
		return ""
	}
	value := raw
	if prefix, tail, ok := strings.Cut(raw, ":"); ok {
		if prefix != "npm" && prefix != "workspace" {
			return ""
		}
		value = tail
		if at := strings.LastIndex(value, "@"); at >= 0 {
			if !model.IsNPMPackageName(value[:at]) {
				return ""
			}
			value = value[at+1:]
		}
	}
	if !selectorToken.MatchString(value) {
		return ""
	}
	return raw
}
