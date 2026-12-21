package evidence

import (
	"cmp"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
)

// Unchecked edge classes, a closed list: none is ever reported inconsistent.
const (
	uncheckedOverride    = "override"
	uncheckedAlias       = "alias_spec"
	uncheckedLocal       = "local_spec"
	uncheckedVCS         = "vcs_or_tarball_spec"
	uncheckedBundled     = "bundled"
	uncheckedExcluded    = "excluded"
	uncheckedUnparseable = "unparseable_range"
)

// Inconsistencies a lock can show on its own.
const (
	inconsistentRange    = "range_unsatisfied"
	inconsistentUnlocked = "declared_not_locked"
)

// lockCheck checks one project's saved lock against its own declarations.
type lockCheck struct {
	project   model.Project
	graph     *facts.Graph
	declared  declared
	overrides []string
	policy    facts.VersionPolicy
}

// consistency checks every saved Node lock of the selected projects. It reads the
// lock only, never an installed tree, and adds a limit when a project's overrides were not
// captured.
func consistency(in Input, views []projectView) (Graph, []string) {
	g := Graph{InconsistentEdges: []InconsistentEdge{}, UncheckedEdges: map[string]int{}, Gaps: map[string]int{}}
	var limits []string
	for _, v := range views {
		p := v.project
		if !model.NodeEcosystem(p.Ecosystem) || in.Graph == nil {
			continue
		}
		var drift []Drift
		if in.Run != nil && v.index < len(in.Run.Projects) {
			drift = in.Run.Projects[v.index].Drift
		}
		c := lockCheck{project: p, graph: in.Graph(v.index), policy: in.Policy(p.Ecosystem)}
		if c.graph == nil {
			addDrift(&g, p.Dir, drift)
			continue
		}
		if in.RawLock != nil {
			if data, err := in.RawLock(v.index); err == nil {
				c.declared = readDeclared(p.Ecosystem, data)
			}
		}
		c.overrides = c.declared.overrides
		if in.Overrides != nil {
			names, captured := in.Overrides(v.index)
			c.overrides = append(c.overrides, names...)
			if !captured && p.Ecosystem == "npm" {
				limits = append(limits, limitLegacyBundle+"copy_declarations")
			}
		}
		c.check(&g)
		addDrift(&g, p.Dir, drift)
	}
	return g, limits
}

func (c lockCheck) check(g *Graph) {
	for _, edge := range c.graph.Edges {
		if edge.Reason != "" && edge.ExcludedBy == "" {
			g.Gaps[edge.Reason]++
		}
		spec, ok := c.declared.spec(c.project.Ecosystem, edge)
		if edge.Name == "" || !ok {
			// A pnpm snapshot records the resolved version only: no declaration to check.
			continue
		}
		target := c.graph.Nodes[edge.To]
		if class := c.unchecked(edge, spec, target); class != "" {
			g.UncheckedEdges[class]++
			continue
		}
		bad := InconsistentEdge{Project: c.project.Dir, From: declaringLocation(edge), Name: edge.Name, Range: model.CleanText(spec)}
		switch {
		case edge.To == "" && edge.From == "" && (edge.Reason == "unresolved_dependency" || edge.Reason == "missing_snapshot"):
			bad.Reason = inconsistentUnlocked
		case edge.To == "" || target.Version == "":
			// An unresolved transitive edge is a copy-graph gap; a version the lock does not
			// state cannot be checked.
			continue
		default:
			matches, supported := c.policy.Match(target.Version, spec)
			if !supported {
				g.UncheckedEdges[uncheckedUnparseable]++
				continue
			}
			if matches {
				continue
			}
			bad.Reason, bad.ResolvedVersion = inconsistentRange, text(target.Version)
		}
		g.InconsistentEdges = append(g.InconsistentEdges, bad)
	}
}

// unchecked names the class of an edge the lock cannot check against its declaration. An npm
// or pnpm override names the package an edge resolves to; a Yarn resolution names the declared
// name, so it does not bind an alias of the package it names.
func (c lockCheck) unchecked(edge facts.Edge, spec string, target facts.Node) string {
	name := cmp.Or(target.Name, edge.Name)
	if c.project.Ecosystem == model.EcosystemYarn {
		name = edge.Name
	}
	switch {
	case edge.ExcludedBy != "" || edge.Marker != "" || target.ExcludedBy != "" || edge.To == "" && edge.Kind == "optional":
		return uncheckedExcluded
	case target.Override != nil || slices.Contains(c.overrides, name):
		return uncheckedOverride
	case target.Bundled != nil && *target.Bundled:
		return uncheckedBundled
	case strings.HasPrefix(spec, "workspace:") || strings.HasPrefix(spec, "link:") || strings.HasPrefix(spec, "file:") ||
		strings.HasPrefix(edge.To, pnpm.ImporterPrefix) || c.project.Ecosystem == "npm" && edge.To == "" && c.declared.linked(edge):
		return uncheckedLocal
	case strings.HasPrefix(spec, "npm:"):
		return uncheckedAlias
	case strings.ContainsAny(spec, "/:") || strings.HasSuffix(spec, ".tgz") || strings.HasSuffix(spec, ".tar.gz"):
		// A range never holds a slash or colon: the spec names a repository, URL or archive.
		return uncheckedVCS
	}
	return ""
}

// declaringLocation names an edge's declarer: its manifest, or the locked location.
func declaringLocation(edge facts.Edge) string {
	switch {
	case edge.From == "":
		return edge.Manifest
	case strings.HasPrefix(edge.From, pnpm.ImporterPrefix):
		return path.Join(strings.TrimPrefix(edge.From, pnpm.ImporterPrefix), "package.json")
	}
	return edge.From
}
