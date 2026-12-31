package cli

import (
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
)

// noAdvisoryLookups is the status of every advisory source of an audited project with no advisory.
const noAdvisoryLookups = "none to look up: no advisories found"

func recordCandidateSources(record *facts.ProjectCandidates, project model.Project, run *model.RunRecord) {
	row := model.EcosystemOf(project.Ecosystem)
	record.Tool, record.Registry = project.Tool.Name, row.Registry
	if row.AuditCommand != "" && slices.Contains(row.Tools, project.Tool.Name) {
		record.Tool = row.AuditCommand
	}
	if run == nil {
		return
	}
	options := run.EffectiveAdvisoryOptions()
	states := make(map[string]map[string]bool)
	for _, source := range options.Sources {
		states[source] = make(map[string]bool)
	}
	for _, lib := range project.Libraries {
		for _, advisory := range lib.Advisories {
			var status model.SourceStatus
			if advisory.Enrichment != nil {
				status = advisory.Enrichment.Status
			}
			for source, value := range map[string]string{"osv": status.OSV, "nvd": status.NVD, "kev": status.KEV, "epss": status.EPSS} {
				if selected := states[source]; selected != nil {
					if value == "" {
						value = "unavailable"
					}
					selected[value] = true
				}
			}
		}
	}
	for _, source := range slices.Sorted(maps.Keys(states)) {
		keys := slices.Sorted(maps.Keys(states[source]))
		for i, status := range keys {
			if status == "failed" || status == "not_found" || status == "skipped" {
				keys[i] = "unavailable (" + status + ")"
			}
		}
		value := strings.Join(keys, ", ")
		if value == "" {
			value = "no captured advisory lookups"
			// Rule: enrichment sends the identifiers of the advisories the detection tool found, so
			// an audited project that found none sent nothing; say so rather than imply a skipped source.
			if project.Status == "audited" && len(project.Libraries) == 0 {
				value = noAdvisoryLookups
			}
		}
		name := map[string]string{"osv": "OSV", "nvd": "NVD", "kev": "CISA KEV", "epss": "FIRST EPSS"}[source]
		record.AdvisorySources = append(record.AdvisorySources, model.CandidateSourceSummary{Name: name, Status: value})
	}
	if record.Recommendations != nil && slices.Contains(options.Sources, "osv") {
		for i := range *record.Recommendations {
			item := &(*record.Recommendations)[i]
			if len(states["osv"]) != 1 || !states["osv"]["fetched"] {
				item.AdvisoryScope = "partial"
			}
		}
	}
}

func projectCandidateView(overview *model.CandidateOverview, entry facts.ProjectCandidates) {
	if entry.Tool != "" {
		overview.Sources = append(overview.Sources, model.CandidateProjectSources{
			Project: entry.Dir, Ecosystem: entry.Ecosystem, Tool: entry.Tool, Registry: entry.Registry, Advisories: entry.AdvisorySources,
		})
		if age := entry.ReleaseAge; age != nil && age.Minutes > 0 {
			source := &overview.Sources[len(overview.Sources)-1]
			source.ReleaseAgeMinutes, source.ReleaseAgeSource, source.NewUnchecked = age.Minutes, age.Source, age.NewUnchecked
		}
	}
	if entry.EdgeGaps != nil {
		for _, gap := range *entry.EdgeGaps {
			location := gap.Edge.From
			if location == "" {
				location = gap.Edge.Manifest
			}
			overview.EdgeGaps = append(overview.EdgeGaps, model.CandidateGapSummary{
				Project: entry.Dir, Ecosystem: entry.Ecosystem, ID: gap.ID, Location: location, Target: gap.Edge.To,
				Package: gap.Edge.Name, Selector: gap.Edge.Range, Kind: gap.Edge.Kind, Scope: gap.Scope,
				Reason: gap.Reason, NextStep: gap.NextStep,
			})
		}
	}
	if rt := entry.Runtime; rt != nil {
		out := model.CandidateRuntimeSummary{
			Project: entry.Dir, Ecosystem: entry.Ecosystem, Runtime: rt.Runtime, Current: rt.Current, CurrentSource: rt.CurrentSource,
			CurrentStatus: rt.CurrentStatus, CurrentEOL: rt.CurrentEOL, Recommended: rt.Recommended,
			Evaluated: rt.Evaluated, Schedule: rt.Schedule,
			CurrentEndPrecision: rt.CurrentEndPrecision, RecommendedEndPrecision: rt.RecommendedEndPrecision,
			ScheduleID: rt.ScheduleID, ScheduleSHA256: rt.ScheduleSHA256, CurrentBasis: rt.CurrentBasis, Limits: rt.Limits,
			RecommendedReason: rt.RecommendedReason, Stays: rt.Recommended != "" && !entry.UpgradesRuntime(),
		}
		for _, impact := range rt.MoveImpact() {
			out.Impact = append(out.Impact, model.CandidateRuntimeImpact{Package: impact.Package, Version: impact.Version, Location: impact.Location, Requires: impact.Requires})
		}
		for _, impact := range evaluatedImpact(rt) {
			out.Blockers = append(out.Blockers, model.CandidateRuntimeImpact{Package: impact.Package, Version: impact.Version,
				Location: impact.Location, Requires: impact.Requires, Reason: impact.Reason})
		}
		for _, projection := range rt.Projections {
			for _, blocker := range projection.Blockers {
				out.Blockers = append(out.Blockers, model.CandidateRuntimeImpact{Package: blocker.Package, Version: blocker.Version,
					Location: blocker.File, Requires: blocker.Requires, Reason: blocker.Kind, ProjectionLine: projection.Line})
			}
		}
		overview.Runtimes = append(overview.Runtimes, out)
	}
	if entry.Recommendations == nil {
		return
	}
	for _, recommendation := range *entry.Recommendations {
		root := recommendation.Controller
		out := model.CandidateRecommendationSummary{
			Project: entry.Dir, Ecosystem: entry.Ecosystem, ID: recommendation.ID,
			Controller: root.Name, Location: root.To, Manifest: root.Manifest, Declaration: root.Range, Scope: recommendation.Scope,
			Covered: locationView(recommendation.Covered), Remaining: locationView(recommendation.Remaining),
		}
		out.InstalledDeprecated = recommendation.InstalledDeprecated != nil && *recommendation.InstalledDeprecated
		for _, action := range recommendation.Actions {
			out.Actions = append(out.Actions, model.CandidateActionSummary{Package: action.Package, Location: action.Location, Current: action.Current})
		}
		overview.Required = append(overview.Required, requirements(entry, recommendation)...)
		overview.Recommendations = append(overview.Recommendations, out)
	}
}

// requirements lists what packages require of a recommendation's affected copies. What a project itself declares is
// not listed. The range of a package that the recommendation moves is marked: it is that of the proposed release.
func requirements(entry facts.ProjectCandidates, r facts.Recommendation) []model.CandidateRequirement {
	moved := map[string]bool{}
	for _, a := range r.Actions {
		moved[a.Location] = moved[a.Location] || a.Target != ""
	}
	var out []model.CandidateRequirement
	for _, copy := range slices.Concat(r.Covered, r.Remaining) {
		for _, edge := range copy.Selectors {
			if edge.From == "" || strings.HasPrefix(edge.From, pnpm.ImporterPrefix) {
				continue
			}
			out = append(out, model.CandidateRequirement{Project: entry.Dir, Ecosystem: entry.Ecosystem, Package: copy.Name, Version: copy.Version,
				From: edge.From, Range: edge.Range, Kind: edge.Kind, Moved: moved[edge.From]})
		}
	}
	return out
}

func locationView(copies []facts.RecommendationCopy) []model.CandidateLocationSummary {
	var out []model.CandidateLocationSummary
	for _, copy := range copies {
		out = append(out, model.CandidateLocationSummary{Location: copy.Location, Package: copy.Name, Version: copy.Version})
	}
	return out
}
