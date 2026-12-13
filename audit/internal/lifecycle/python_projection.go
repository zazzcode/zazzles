package lifecycle

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	python "github.com/zazzcode/zazzles/audit/internal/parse/python"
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
// (requires_newer_than_recommended) when it admits no older line; with the specifier when it
// admits an older line (excludes_recommended) or no schedule line at all
// (requires_unscheduled_line, a line newer than the schedule lists).
func CandidateOnLine(requires, line string, schedule *freshness.Snapshot) (status, reason string) {
	switch on, _ := model.PythonSpecifierOnLine(requires, line); on {
	case model.LineAll:
		return "conditional", ""
	case model.LineSome:
		return "conditional", "patch_dependent"
	case model.LineNone:
		newer, older := "", false
		if rt := schedule.Runtime("python"); rt != nil {
			lines := slices.Clone(rt.Lines)
			slices.SortFunc(lines, func(a, b freshness.ScheduleLine) int { return freshness.CompareLineKeys(a.Line, b.Line) })
			for _, entry := range lines {
				on, _ := model.PythonSpecifierOnLine(requires, entry.Line)
				admitted := on == model.LineAll || on == model.LineSome
				if admitted && freshness.CompareLineKeys(entry.Line, line) < 0 {
					newer, older = "", true
					break
				}
				if admitted && newer == "" {
					newer = entry.Line
				}
			}
		}
		switch {
		case newer != "":
			return "blocked", "requires_newer_than_recommended:" + newer
		case !older:
			return "blocked", "requires_unscheduled_line:" + model.CleanText(requires)
		}
		return "blocked", "excludes_recommended:" + model.CleanText(requires)
	}
	return "unknown", "runtime_selector_unknown"
}

// ProjectedStatus combines a target release's standing on the line, from CandidateOnLine, with
// whether the projected assessment found it eligible and, when it did not, the reason that holds
// it. A release the line admits is conditional only when nothing but the line holds it: the
// projected assessment can only leave a release admitted on part of the line open
// (runtime_selector_unknown), so that release stays conditional; any other hold makes the
// outcome unknown with that hold. patch reports a release the line admits only in part, a limit
// whatever the outcome.
func ProjectedStatus(status, why string, found bool, hold string) (string, string, bool) {
	patch := why == "patch_dependent"
	if status == "conditional" && !found && !(patch && (hold == "" || hold == "runtime_selector_unknown")) {
		return "unknown", hold, patch
	}
	return status, why, patch
}

// markerVariable finds the environment variables a marker reads.
var markerVariable = regexp.MustCompile(`\b(python_full_version|python_version|implementation_version|implementation_name|platform_python_implementation|sys_platform|platform_system|platform_machine|platform_release|platform_version|os_name|extra|dependency_groups|extras)\b`)

// MarkerLimits names why a marker stays undecided in an environment: implementation_unknown
// for an unbound interpreter implementation, marker_unbound:<variable> for any other unbound
// variable, and patch_dependent when a python_full_version comparison admits only part of the
// line.
func MarkerLimits(marker string, env map[string]string) []string {
	var limits []string
	for _, variable := range markerVariable.FindAllString(marker, -1) {
		if _, bound := env[variable]; bound {
			continue
		}
		switch variable {
		case "platform_python_implementation", "implementation_name", "implementation_version":
			limits = append(limits, "implementation_unknown")
		default:
			limits = append(limits, "marker_unbound:"+variable)
		}
	}
	if model.PythonMarkerPatchOpen(marker, env) {
		limits = append(limits, "patch_dependent")
	}
	return limits
}

type edgeState struct {
	edge                           facts.Edge
	workspaceRoot, candidate, mark string
	state                          string
	extras, variant                bool
}

var edgeChange = map[string]string{"active": "activated", "excluded": "removed", "unknown": "unknown"}

// markerEdges retains one comparison per declaration and per conditional lock variant. The
// parser supplies selector-compatible candidates and the actual resolved edge.
func markerEdges(graph python.ProjectionGraph) map[string]edgeState {
	out := map[string]edgeState{}
	for _, item := range graph.Markers {
		base := edgeState{edge: item.Edge, workspaceRoot: item.RootWorkspace, state: item.State,
			mark: item.Edge.Marker, extras: item.Extras}
		key := strings.Join([]string{base.edge.From, base.edge.Manifest, base.edge.Workspace, base.edge.Group,
			base.edge.Name, base.edge.Range, base.edge.Marker, strconv.FormatBool(item.Extras)}, "\x00")
		if item.Extras {
			base.state = "unknown"
		}
		hasVariant := slices.ContainsFunc(item.Candidates, func(c python.MarkerCandidate) bool {
			return c.Predicate != "" || c.State == "unknown"
		})
		if !hasVariant || item.Extras {
			if len(item.Candidates) == 1 {
				base.candidate = item.Candidates[0].Location
				base.mark = joinedMarker(base.mark, item.Candidates[0].Predicate)
			}
			out[key] = base
			continue
		}
		for _, candidate := range item.Candidates {
			row := base
			row.mark = joinedMarker(base.mark, candidate.Predicate)
			row.candidate, row.variant = candidate.Location, true
			switch {
			case base.state == "excluded" || candidate.State == "excluded":
				row.state = "excluded"
			case base.state == "unknown" || candidate.State == "unknown":
				row.state = "unknown"
			}
			if row.edge.To != row.candidate {
				row.edge.To = ""
			}
			out[key+"\x00"+candidate.Location] = row
		}
	}
	return out
}

func joinedMarker(declaration, variant string) string {
	switch {
	case declaration == "":
		return variant
	case variant == "":
		return declaration
	}
	return "(" + declaration + ") and (" + variant + ")"
}

var minorBoundaryMarker = regexp.MustCompile(`^\s*python_(?:full_)?version\s*(<|>=)\s*["']([0-9]+\.[0-9]+)["']\s*$`)

// mirrorPredicate recognizes the minor boundary UV can store as a full-version comparison.
// Both comparisons agree on the final patches of every projected line.
func mirrorPredicate(marker string) string {
	if parts := minorBoundaryMarker.FindStringSubmatch(marker); parts != nil {
		return parts[1] + parts[2]
	}
	return marker
}

// EdgeChanges compares captured declaration and lock variant selection across environments.
// Removed and uncertain edges can retain a selector-compatible lock location. An activation
// names a locked location only when the projected graph resolves it.
func EdgeChanges(current, projected python.ProjectionGraph, affected map[string]bool) ([]facts.ProjectionEdge, []string) {
	before, after := markerEdges(current), markerEdges(projected)
	type mirrorKey struct {
		workspace, group, name, marker, rangeValue, to, change string
		extras                                                 bool
	}
	type lockEdge struct {
		edge facts.ProjectionEdge
		key  mirrorKey
	}
	var out []facts.ProjectionEdge
	var fromLock []lockEdge
	var limits []string
	declared := map[mirrorKey]bool{}
	for _, key := range slices.Sorted(maps.Keys(after)) {
		now, was := after[key], before[key]
		to := now.edge.To
		if now.state != "active" && to == "" {
			to = was.edge.To
			if to == "" {
				to = now.candidate
			}
		}
		uncertain := now.state == "unknown" && (now.variant || affected[to])
		if now.state == "unknown" {
			limits = append(limits, MarkerLimits(now.mark, projected.Environment)...)
			if !now.extras && (was.state != now.state || uncertain) {
				limits = append(limits, "marker_change_unverified")
			}
		}
		if was.state == now.state && !now.extras && !uncertain {
			continue
		}
		from := now.edge.From
		if from == "" {
			from = now.edge.Manifest
		}
		locked := to != "" && (projected.Nodes[to].Name != "" || current.Nodes[to].Name != "")
		if !locked {
			to = now.edge.Name
		}
		if now.extras {
			limits = append(limits, "extras_unbound:"+model.CleanText(now.edge.Name))
		}
		edge := facts.ProjectionEdge{From: from, To: to, Marker: model.CleanText(now.mark), Change: edgeChange[now.state],
			Locked: locked, Affected: affected[to], Group: now.edge.Group}
		group := edge.Group
		if group == "" || group == "default" || group == "main" {
			group = ""
		}
		mirror := mirrorKey{now.workspaceRoot, group, now.edge.Name, mirrorPredicate(now.mark), now.edge.Range, to, edge.Change, now.extras}
		if now.edge.From != "" {
			fromLock = append(fromLock, lockEdge{edge: edge, key: mirror})
			continue
		}
		mirror.workspace = now.edge.Workspace
		declared[mirror] = true
		out = append(out, edge)
	}
	for _, lock := range fromLock {
		if lock.key.workspace == "" || !declared[lock.key] {
			out = append(out, lock.edge)
		}
	}
	return out, limits
}

// markerState is a marker's state in an environment: active, excluded or unknown.
func markerState(marker string, env map[string]string) string {
	switch active, known := model.PythonMarker(marker, env); {
	case !known:
		return "unknown"
	case active:
		return "active"
	}
	return "excluded"
}

// FlatEdgeChanges compares the marker-conditioned entries of a flat input, a requirements file
// or Pipfile.lock, in the current and the projected environment, as EdgeChanges compares a
// rooted graph's edges, and returns the changes with their limits. A flat graph keeps no edge
// for an entry its marker excludes or leaves open, so the entries are read from the input. Each
// entry is pinned, so its edge is locked at its own location, from the input file. An entry that
// requests extras is unknown with extras_unbound:<name>, and one whose marker the line leaves
// open adds the limits that keep it open.
func FlatEdgeChanges(input string, entries []python.FlatEntry, current, projected map[string]string,
	affected map[string]bool) ([]facts.ProjectionEdge, []string) {
	var out []facts.ProjectionEdge
	var limits []string
	for _, entry := range entries {
		if entry.Marker == "" && !entry.Extras {
			continue
		}
		was, now := markerState(entry.Marker, current), markerState(entry.Marker, projected)
		switch {
		case entry.Extras:
			now = "unknown"
			limits = append(limits, "extras_unbound:"+model.CleanText(entry.Name))
		case now == "unknown":
			limits = append(limits, MarkerLimits(entry.Marker, projected)...)
			if was != now {
				limits = append(limits, "marker_change_unverified")
			}
		}
		if was == now && !entry.Extras {
			continue
		}
		out = append(out, facts.ProjectionEdge{From: input, To: entry.Location, Marker: model.CleanText(entry.Marker),
			Change: edgeChange[now], Locked: true, Affected: affected[entry.Location], Group: entry.Group})
	}
	return out, limits
}

// GraphUnavailable names the graph-level gap that keeps a Python input's graph from being
// built: an unreadable or unsupported lockfile, a missing manifest, an unbound PDM target or a
// pylock.toml without dependency references. It is empty for a graph that was built.
func GraphUnavailable(graph facts.Graph) string {
	for _, edge := range graph.Edges {
		if edge.From != "" || edge.To != "" || edge.Name != "" {
			continue
		}
		switch edge.Reason {
		case "lockfile_graph_unavailable", "lockfile_version", "manifest_missing", "target_unbound", "dependency_references_missing":
			return edge.Reason
		}
	}
	return ""
}

// ProjectedOnly lists the reasons and run-wide limits the projected assessment of an input
// reached that its current assessment did not, such as an evidence budget stop, a joint limit
// or an edge gap, so a partial projected result stays visible. Runtime reasons are left out:
// the projection's changes and blockers state them.
func ProjectedOnly(current, projected facts.ProjectCandidates) []string {
	var out []string
	for _, reason := range slices.Concat(projected.Reasons, projected.Limits) {
		if !strings.HasPrefix(reason, "runtime_") && !slices.Contains(current.Reasons, reason) &&
			!slices.Contains(current.Limits, reason) {
			out = append(out, reason)
		}
	}
	return out
}

// FinishProjection orders a projection's lists, removes duplicates and sets its status:
// blocked when the project's own Requires-Python excludes the line, unknown when the caller
// found that no recommendation could be judged on the line, compatible when nothing changes
// and nothing limits the result, conditional otherwise.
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
	case slices.ContainsFunc(p.Blockers, func(b facts.ProjectionBlocker) bool { return b.Kind == "project_requires_python" }):
		p.Status = "blocked"
	case p.Status == "unknown":
	case len(p.Changes) == 0 && len(p.Blockers) == 0 && len(p.Edges) == 0 && len(p.Regeneration) == 0 && len(p.Limits) == 0:
		p.Status = "compatible"
	default:
		p.Status = "conditional"
	}
}
