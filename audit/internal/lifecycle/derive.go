package lifecycle

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

type rowKey struct{ project, runtime, environment, context string }

// Derive computes findings.runtimes from a saved object, its snapshot and its assessment
// instant only, so a replay with a later clock or binary reproduces it.
func Derive(raw Raw, s *freshness.Snapshot) (model.Runtimes, error) {
	return derive(raw, s, false)
}

// DeriveWithoutTargets reproduces rows recorded before the target and fallback fields existed.
func DeriveWithoutTargets(raw Raw, s *freshness.Snapshot) (model.Runtimes, error) {
	return derive(raw, s, true)
}

func derive(raw Raw, s *freshness.Snapshot, legacyTargets bool) (model.Runtimes, error) {
	at, err := time.Parse(time.RFC3339Nano, raw.AssessedAt)
	if err != nil {
		return model.Runtimes{}, errors.New("runtime lifecycle assessed_at is not a time")
	}
	if s == nil || raw.Schedule.ID != s.ID || raw.Schedule.SHA256 != s.SHA256() {
		return model.Runtimes{}, errors.New("runtime lifecycle names a schedule snapshot the bundle does not hold")
	}
	out := model.Runtimes{Algorithm: Algorithm, AssessedAt: raw.AssessedAt,
		Schedule: model.RuntimeScheduleState{ID: s.ID, SHA256: s.SHA256()},
		Summary:  []model.RuntimeRow{}, Declarations: append([]model.RuntimeDeclaration{}, raw.Declarations...),
		Limits: append([]string{}, raw.Limits...)}
	if s.Retrieved != nil {
		out.Schedule.Retrieved = *s.Retrieved
	}
	if days, ok := s.AgeDays(at); ok {
		out.Schedule.AgeDays = &days
	}
	groups := map[rowKey][]model.RuntimeDeclaration{}
	keys := map[projectRuntime][]rowKey{}
	for _, d := range raw.Declarations {
		key := rowKey{d.Project, d.Runtime, d.Environment, d.Context}
		if _, seen := groups[key]; !seen {
			project := projectRuntime{d.Project, d.Runtime}
			keys[project] = append(keys[project], key)
		}
		groups[key] = append(groups[key], d)
	}
	var runtimes []string
	for _, p := range raw.Projects {
		runtime := model.RuntimeOfEcosystem(p.Ecosystem)
		runtimes = append(runtimes, runtime)
		project := rowKey{p.Project, runtime, "project", ""}
		projectRow := deriveRow(p.Ecosystem, project, groups[project], s, at, "", legacyTargets)
		var rows []model.RuntimeRow
		deployed := false
		for _, key := range keys[projectRuntime{p.Project, runtime}] {
			if key == project {
				continue
			}
			rows = append(rows, deriveRow(p.Ecosystem, key, groups[key], s, at, lowest(projectRow), legacyTargets))
			deployed = deployed || key.environment == "runtime" || strings.HasPrefix(key.environment, "observed:")
		}
		if !deployed {
			projectRow.Limits = sortedSet(append(projectRow.Limits, "deployment_unobserved"))
		}
		if runtime == javaRuntime {
			// An image can name the Java that runs; Audit does not read it yet.
			projectRow.Limits = sortedSet(append(projectRow.Limits, "image_java_not_read"))
		}
		slices.SortStableFunc(rows, func(a, b model.RuntimeRow) int {
			return cmp.Or(cmp.Compare(environmentRank(a.Environment), environmentRank(b.Environment)),
				cmp.Compare(a.Environment, b.Environment), cmp.Compare(a.Context, b.Context))
		})
		out.Summary = append(append(out.Summary, projectRow), rows...)
	}
	slices.Sort(runtimes)
	for _, runtime := range slices.Compact(runtimes) {
		out.Limits = append(out.Limits, s.RuntimeLimits(runtime, at)...)
	}
	out.Limits = sortedSet(out.Limits)
	return out, nil
}

func lowest(row model.RuntimeRow) string {
	if len(row.Lines) == 0 {
		return ""
	}
	return row.Lines[0].Line
}

// deriveRow summarizes one row. Exact pins and lines govern; without them floors and ranges
// govern. The detector's interpreter is listed and never governs.
func deriveRow(ecosystem string, key rowKey, declarations []model.RuntimeDeclaration, s *freshness.Snapshot, at time.Time, projectFloor string, legacyTargets bool) model.RuntimeRow {
	row := model.RuntimeRow{Project: key.project, Ecosystem: ecosystem, Runtime: key.runtime, Environment: key.environment,
		Context: key.context, Status: "unknown", Reasons: []string{}, Governing: "none", Lines: []model.RuntimeLine{},
		Listed: []model.RuntimeListed{}, Declarations: []string{}, Limits: []string{}}
	var exact, floors []model.RuntimeDeclaration
	openBuild := false
	for _, d := range declarations {
		row.Declarations = append(row.Declarations, d.ID)
		row.Limits = append(row.Limits, d.Limits...)
		switch {
		case d.Source == "detector_interpreter":
			row.Reasons = append(row.Reasons, "detector_interpreter")
			for _, line := range d.Normalized {
				row.Listed = append(row.Listed, model.RuntimeListed{Line: line, Kind: d.Kind})
			}
		case len(d.Normalized) > 0 && (d.Kind == "exact" || d.Kind == "line"):
			exact = append(exact, d)
		case len(d.Normalized) > 0 && (d.Kind == "floor" || d.Kind == "range"):
			floors = append(floors, d)
		default:
			row.Reasons = append(row.Reasons, d.Kind)
			// Every level of a Java build counts, so one that is not known can be the oldest.
			openBuild = openBuild || key.runtime == javaRuntime && key.environment == "project"
		}
	}
	if len(declarations) == 0 {
		row.Reasons = append(row.Reasons, "no_declaration")
	}
	governing := floors
	switch {
	case len(exact) > 0:
		row.Governing, governing = "exact", exact
		for _, d := range floors {
			for _, line := range d.Normalized {
				row.Listed = append(row.Listed, model.RuntimeListed{Line: line, Kind: d.Kind})
			}
		}
	case len(floors) > 0:
		row.Governing = "floor"
	}
	var lines []string
	single := map[string]bool{}
	matrixUnknown := false
	for _, d := range governing {
		lines = append(lines, d.Normalized...)
		// Only single-valued pins conflict: a floor or range names its lowest admitted line, and a
		// matrix or several lock targets are a finite set.
		matrix := strings.HasPrefix(d.Source, "setup_") && expression.MatchString(d.Declaration)
		if matrix {
			for _, limit := range d.Limits {
				switch limit {
				case "floating_tag":
					row.Reasons = append(row.Reasons, "floating")
					matrixUnknown = true
				case "unsupported_syntax", "unsupported_implementation":
					row.Reasons = append(row.Reasons, limit)
					matrixUnknown = true
				}
			}
		} else if (d.Kind == "exact" || d.Kind == "line") && len(d.Normalized) == 1 {
			single[d.Normalized[0]] = true
		}
	}
	row.Conflict = len(single) > 1
	slices.SortFunc(lines, freshness.CompareLineKeys)
	for _, line := range slices.Compact(lines) {
		status := s.Status(key.runtime, line, at)
		row.Lines = append(row.Lines, model.RuntimeLine{Line: line, Status: status.Status, End: status.End,
			Precision: status.Precision, Provisional: slices.Contains(status.Reasons, "provisional_date")})
		row.Reasons = append(row.Reasons, status.Reasons...)
		if len(row.Lines) == 1 || model.RuntimeStatusRank(status.Status) > model.RuntimeStatusRank(row.Status) {
			row.Status = status.Status
		}
	}
	if (matrixUnknown || openBuild) && row.Status == "supported" {
		row.Status = "unknown"
	}
	if key.runtime == javaRuntime {
		// No suggestion: which line comes next depends on the vendor, which is not read.
		javaRow(&row, s)
	} else if len(row.Lines) > 0 {
		floor := row.Lines[len(row.Lines)-1].Line
		if projectFloor != "" && freshness.CompareLineKeys(projectFloor, floor) > 0 {
			floor = projectFloor
		}
		if legacyTargets {
			line, end, reason := s.Recommend(key.runtime, floor, at)
			row.Suggested, row.SuggestedEnd = line, end
			if reason != "" {
				row.Reasons = append(row.Reasons, reason)
			}
		} else {
			// Lifecycle suggestions consult the saved schedule and governing declaration.
			choice := s.Choose(key.runtime, floor, at, nil)
			row.Suggested, row.SuggestedEnd, row.SuggestedReason = choice.Line, choice.End, choice.Reason
			row.Fallback, row.FallbackEnd = choice.Fallback, choice.FallbackEnd
			row.Reasons = append(row.Reasons, choice.Limits...)
		}
	}
	slices.SortFunc(row.Listed, func(a, b model.RuntimeListed) int {
		return cmp.Or(freshness.CompareLineKeys(a.Line, b.Line), cmp.Compare(a.Kind, b.Kind))
	})
	row.Listed = slices.Compact(row.Listed)
	row.Reasons, row.Limits = sortedSet(row.Reasons), sortedSet(row.Limits)
	return row
}
