package yarn

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	usagescan "github.com/zazzcode/zazzles/audit/internal/usage"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// CopyGraph builds the keyed copy graph of a yarn.lock and its saved declarations: one node per
// locked name and version, whatever folders an installer places it in, one per followed local
// package, a member node for each workspace member a dependency links to, and one edge per
// declaration, resolved by lockfile key or named as a gap (D-5, D-7; Audit 23). It shares the resolution of the scope and path walk.
//
// A registry copy that no declared root reaches, such as a peer the package manager installed
// itself, keeps production scope (D-7): its node is inventory evidence with scope prod, so the
// assessment reads its scope as the records do.
func CopyGraph(lockData, declData []byte) (facts.Graph, error) {
	g, err := read(lockData, declData)
	if err != nil {
		return facts.Graph{}, err
	}
	scopes, _ := g.scopes()
	reached := g.reach(g.roots)
	graph := facts.Graph{Nodes: make(map[string]facts.Node, len(g.copies))}
	// A local package is a node as a copy is, never public (Audit 23 D-5).
	for _, key := range append(slices.Clone(g.copies), g.locals...) {
		n := g.nodes[key]
		node := facts.Node{Location: key, Name: n.name, Version: n.version, Public: n.public,
			Platforms: n.platforms, Architectures: n.architectures}
		if n.local {
			node.Origin = facts.OriginSource
		}
		if !reached[key] {
			node.InventoryOnly, node.Scope = true, scopes[key]
		}
		graph.Nodes[key] = node
	}
	linked := map[string]bool{}
	for _, l := range g.links {
		if n := g.nodes[l.to]; n != nil && n.source {
			// A git or URL package is listed, not followed: its edge stays a gap (Audit 23 D-7).
			l.to, l.reason = "", "unsupported_resolution"
		}
		if l.from == "" {
			graph.Edges = append(graph.Edges, l.edge(path.Join(l.member, "package.json")))
		} else {
			graph.Edges = append(graph.Edges, l.edge(""))
		}
		if member, ok := strings.CutPrefix(l.to, memberPrefix); ok {
			linked[member] = true
		}
	}
	// A member another member links to is a node; its production roots are its edges, as pnpm's
	// linked importers have.
	for _, member := range slices.Sorted(maps.Keys(linked)) {
		key := memberPrefix + member
		graph.Nodes[key] = facts.Node{Location: key, Member: member, Origin: facts.OriginSource}
		for _, l := range g.links {
			if l.from == "" && l.member == member && l.kind != kindDev {
				l.from = key
				graph.Edges = append(graph.Edges, l.edge(""))
			}
		}
	}
	for _, m := range g.decl.Members {
		graph.WorkspaceMembers = append(graph.WorkspaceMembers, m.Dir)
	}
	slices.Sort(graph.WorkspaceMembers)
	return graph, nil
}

// edge is the copy graph's edge of a link. A dependency key that is no package name keeps no
// name, as pnpm's reader keeps none.
func (l link) edge(manifest string) facts.Edge {
	e := facts.Edge{From: l.from, Manifest: manifest, Name: l.name, Range: copyRange(l.rng), Kind: l.kind, To: l.to, Reason: l.reason}
	if !yarnlock.ValidName(l.name) {
		e.Name, e.Range, e.To, e.Reason = "", "", "", "unsupported_dependency_name"
	}
	return e
}

// copyRange is a declared range as the copy graph keeps it (D-5): a plain range loses its
// leading npm: so the range matchers read it; an alias, a workspace: range and anything else
// pass through pnpm's selector rule, which keeps a safe form and drops the rest, digests
// included.
func copyRange(rng string) string {
	if rest, ok := strings.CutPrefix(rng, "npm:"); ok && !strings.Contains(rest, "@") {
		rng = rest
	}
	return pnpm.CopySelector(rng)
}

// ExactCopyAdvisories maps each copy's location to the advisory IDs OSV-Scanner reported for
// its name and version (D-6, D-7). A record with no copy in the graph, such as a vulnerable git
// dependency, maps nothing: the assessment then names its location as missing.
func ExactCopyAdvisories(libraries []model.Library, graph facts.Graph) map[string][]string {
	exact := map[string][]string{}
	for _, l := range libraries {
		location := l.Name + "@" + l.Version
		if _, ok := graph.Nodes[location]; !ok {
			continue
		}
		for _, advisory := range l.Advisories {
			if advisory.Source == model.SourcePublisher {
				continue
			}
			exact[location] = append(exact[location], advisory.IDs...)
		}
	}
	for location, ids := range exact {
		slices.Sort(ids)
		exact[location] = slices.Compact(ids)
	}
	return exact
}

// UsageFacts lists each member's declared direct dependencies for the usage scan. The installed
// package gives the bin names and the install script when the caller can read it. Otherwise a
// lockfile of Yarn 4 or later gives the bin names; an older one is not used, and bin_unknown then
// holds the result. No yarn.lock records install scripts, so InstallScriptUnknown says so. A name
// some entry declares as a peer is marked so.
func UsageFacts(lockData, declData []byte, installed func(member, name string) (usagescan.Installed, bool)) (usagescan.LockFacts, error) {
	g, err := read(lockData, declData)
	if err != nil {
		return usagescan.LockFacts{}, err
	}
	peers := map[string]bool{}
	for _, e := range g.lock.Entries {
		for name := range e.Peers {
			peers[name] = true
		}
	}
	lock := usagescan.LockFacts{Dependencies: map[string]usagescan.Dependency{}}
	for _, m := range g.decl.Members {
		for _, deps := range []map[string]string{m.Dependencies, m.Optional, m.Development} {
			for _, name := range slices.Sorted(maps.Keys(deps)) {
				d := usagescan.Dependency{Name: name, HasBin: true, InstallScriptUnknown: true, Peer: peers[name], Members: []string{m.Dir}}
				if target, gap := g.lock.ResolveMember(m, name, deps[name], g.decl); gap == "" && target.Entry >= 0 {
					if e := g.lock.Entries[target.Entry]; e.BinsKnown {
						d.Bins, d.BinsKnown, d.HasBin = slices.Clone(e.Bins), true, len(e.Bins) > 0
					}
				}
				if installed != nil {
					if found, ok := installed(m.Dir, name); ok {
						d.Bins, d.BinsKnown, d.HasBin = found.Bins, true, len(found.Bins) > 0
						d.InstallScript, d.InstallScriptUnknown = found.InstallScript, false
					}
				}
				lock.Add(d)
			}
		}
	}
	return lock, nil
}
