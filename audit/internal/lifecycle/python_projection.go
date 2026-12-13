package lifecycle

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// ProjectedEnvironment clones a Python marker environment and moves it to a release line:
// python_version is the line and python_full_version the line token ("line:3.12"), which marker
// and Requires-Python comparisons evaluate over the whole line. Every other binding stays.
func ProjectedEnvironment(env map[string]string, line string) map[string]string {
	projected := maps.Clone(env)
	if projected == nil {
		projected = map[string]string{}
	}
	projected["python_version"] = line
	projected["python_full_version"] = model.LinePrefix + line
	return projected
}

// ProjectedPolicy is a Python version policy whose Match evaluates a requirement against a line
// token: admitted on the whole line matches, admitted on none does not, and admitted on part of
// the line, or not evaluable, is unknown. Every other version goes to the base policy.
func ProjectedPolicy(base facts.VersionPolicy) facts.VersionPolicy {
	match := base.Match
	base.Match = func(version, specifier string) (bool, bool) {
		line, ok := strings.CutPrefix(version, model.LinePrefix)
		if !ok {
			return match(version, specifier)
		}
		switch on, _ := model.PythonSpecifierOnLine(specifier, line); on {
		case model.LineAll:
			return true, true
		case model.LineNone:
			return false, true
		}
		return false, false
	}
	return base
}

// CandidateOnLine classifies a release by its Requires-Python on the projected line: the whole
// line is conditional, part of it conditional with patch_dependent, and an unreadable specifier
// unknown. One that admits none of it is blocked: with the lowest newer schedule line it admits
// (requires_newer_than_recommended) when it admits no older line, else with the specifier
// (excludes_recommended).
func CandidateOnLine(requires, line string, schedule *freshness.Snapshot) (status, reason string) {
	switch on, _ := model.PythonSpecifierOnLine(requires, line); on {
	case model.LineAll:
		return "conditional", ""
	case model.LineSome:
		return "conditional", "patch_dependent"
	case model.LineNone:
		newer := ""
		if rt := schedule.Runtime("python"); rt != nil {
			lines := slices.Clone(rt.Lines)
			slices.SortFunc(lines, func(a, b freshness.ScheduleLine) int { return freshness.CompareLineKeys(a.Line, b.Line) })
			for _, entry := range lines {
				on, _ := model.PythonSpecifierOnLine(requires, entry.Line)
				admitted := on == model.LineAll || on == model.LineSome
				older := freshness.CompareLineKeys(entry.Line, line) < 0
				if admitted && older {
					newer = ""
					break
				}
				if admitted && !older && newer == "" {
					newer = entry.Line
				}
			}
		}
		if newer != "" {
			return "blocked", "requires_newer_than_recommended:" + newer
		}
		return "blocked", "excludes_recommended:" + model.CleanText(requires)
	}
	return "unknown", "runtime_selector_unknown"
}

// markerVariable finds the environment variables a marker reads.
var markerVariable = regexp.MustCompile(`\b(python_full_version|python_version|implementation_version|implementation_name|platform_python_implementation|sys_platform|platform_system|platform_machine|platform_release|platform_version|os_name|extra|dependency_groups|extras)\b`)

// MarkerLimits names why a marker stays undecided in an environment: implementation_unknown
// for an unbound interpreter implementation, marker_unbound:<variable> for any other unbound
// variable, and patch_dependent when only the line token leaves it open.
func MarkerLimits(marker string, env map[string]string) []string {
	var limits []string
	for _, variable := range markerVariable.FindAllString(marker, -1) {
		if _, bound := env[variable]; bound {
			if variable == "python_full_version" && strings.HasPrefix(env[variable], model.LinePrefix) {
				limits = append(limits, "patch_dependent")
			}
			continue
		}
		switch variable {
		case "platform_python_implementation", "implementation_name", "implementation_version":
			limits = append(limits, "implementation_unknown")
		default:
			limits = append(limits, "marker_unbound:"+variable)
		}
	}
	return limits
}

// edgeState is a marker-conditioned edge's state in one graph.
type edgeState struct {
	edge  facts.Edge
	state string // active, excluded or unknown
}

// markerEdges indexes a graph's marker-conditioned dependency edges by their declaration.
func markerEdges(graph facts.Graph) map[string]edgeState {
	out := map[string]edgeState{}
	for _, edge := range graph.Edges {
		if edge.Marker == "" || edge.Name == "" {
			continue
		}
		state := "active"
		switch edge.Reason {
		case "marker_excluded":
			state = "excluded"
		case "marker_unbound", "extra_unbound":
			state = "unknown"
		}
		out[strings.Join([]string{edge.From, edge.Manifest, edge.Group, edge.Name, edge.Marker}, "\x00")] = edgeState{edge, state}
	}
	return out
}

// EdgeChanges compares the marker-conditioned edges of the current and projected graphs. An
// edge the projected line excludes is removed, one it selects that the current graph does not
// is activated, and one its marker leaves open there is unknown. An edge the marker kept from
// linking points at the one locked release of its name. Affected names the affected copies by
// location; a removed affected edge keeps its flag, and its finding stays.
func EdgeChanges(current, projected facts.Graph, affected map[string]bool) []facts.ProjectionEdge {
	before, after := markerEdges(current), markerEdges(projected)
	var out []facts.ProjectionEdge
	for _, key := range slices.Sorted(maps.Keys(after)) {
		now, was := after[key], before[key]
		if was.state == now.state {
			continue
		}
		change := map[string]string{"active": "activated", "excluded": "removed", "unknown": "unknown"}[now.state]
		to := now.edge.To
		if to == "" {
			to = was.edge.To
		}
		from := now.edge.From
		if from == "" {
			from = now.edge.Manifest
		}
		if to == "" {
			to = lockedByName(current, now.edge.Name)
		}
		locked := to != "" && (projected.Nodes[to].Name != "" || current.Nodes[to].Name != "")
		if !locked {
			to = now.edge.Name
		}
		out = append(out, facts.ProjectionEdge{From: from, To: to, Marker: model.CleanText(now.edge.Marker), Change: change,
			Locked: locked, Affected: affected[to], Group: now.edge.Group})
	}
	return out
}

// lockedByName is the location of the one locked release of a package, or empty when none or
// several serve it.
func lockedByName(graph facts.Graph, name string) string {
	found := ""
	for _, location := range slices.Sorted(maps.Keys(graph.Nodes)) {
		if graph.Nodes[location].Name != name {
			continue
		}
		if found != "" {
			return ""
		}
		found = location
	}
	return found
}

// FinishProjection orders a projection's lists, removes duplicates and sets its status:
// blocked when the project's own Requires-Python excludes the line, compatible when nothing
// changes and nothing limits the result, conditional otherwise.
func FinishProjection(p *facts.RuntimeProjection) {
	slices.SortStableFunc(p.Blockers, func(a, b facts.ProjectionBlocker) int {
		return cmp.Or(strings.Compare(a.Kind, b.Kind), strings.Compare(a.File, b.File), strings.Compare(a.Package, b.Package),
			strings.Compare(a.Version, b.Version))
	})
	p.Blockers = slices.Compact(p.Blockers)
	slices.SortStableFunc(p.Edges, func(a, b facts.ProjectionEdge) int {
		return cmp.Or(strings.Compare(a.From, b.From), strings.Compare(a.To, b.To), strings.Compare(a.Marker, b.Marker))
	})
	p.Edges = slices.Compact(p.Edges)
	slices.SortFunc(p.Regeneration, func(a, b facts.ProjectionRegeneration) int {
		return cmp.Or(strings.Compare(a.File, b.File), strings.Compare(a.Reason, b.Reason))
	})
	p.Regeneration = slices.Compact(p.Regeneration)
	slices.Sort(p.Limits)
	p.Limits = slices.Compact(p.Limits)
	switch {
	case p.Status == "unknown":
	case slices.ContainsFunc(p.Blockers, func(b facts.ProjectionBlocker) bool { return b.Kind == "project_requires_python" }):
		p.Status = "blocked"
	case len(p.Changes) == 0 && len(p.Blockers) == 0 && len(p.Edges) == 0 && len(p.Regeneration) == 0 && len(p.Limits) == 0:
		p.Status = "compatible"
	default:
		p.Status = "conditional"
	}
}
