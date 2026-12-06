package cli

import (
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func recordCandidateSources(record *facts.ProjectCandidates, project model.Project, run *model.RunRecord) {
	record.Tool = project.Tool.Name
	switch record.Tool {
	case "npm", "pnpm", "composer":
		record.Tool += " audit"
	}
	switch project.Ecosystem {
	case "npm", "pnpm":
		record.Registry = "npm registry"
	case "python":
		record.Registry = "PyPI"
	case "php":
		record.Registry = "Packagist"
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
				Reason: gap.Reason, NextStep: gap.NextStep, Excluded: gap.Excluded,
			})
		}
	}
	if entry.Recommendations == nil {
		return
	}
	for _, recommendation := range *entry.Recommendations {
		root := recommendation.Controller
		out := model.CandidateRecommendationSummary{
			Project: entry.Dir, Ecosystem: entry.Ecosystem, ID: recommendation.ID,
			Controller: root.Name, Location: root.To, Manifest: root.Manifest, Declaration: root.Range, Scope: recommendation.Scope,
			Status: recommendation.Status, Coverage: recommendation.Coverage, Eligibility: recommendation.Eligibility,
			AdvisoryScope: recommendation.AdvisoryScope, Reason: recommendation.Reason,
			MinimumKnown: recommendation.MinimumKnown, RequiresResolution: recommendation.RequiresResolution,
			ConditionalCopies: recommendation.ConditionalCopies, GapIDs: recommendation.GapIDs,
		}
		for _, action := range recommendation.Actions {
			out.Actions = append(out.Actions, model.CandidateActionSummary{
				Action: action.Action, Package: action.Package, Location: action.Location, Current: action.Current,
				Target: action.Target, Declaration: action.Declaration, ManifestEdit: action.ManifestEdit, ManifestEdits: selectorView(action.ManifestEdits), Selectors: selectorView(action.Selectors),
			})
		}
		out.Covered = locationView(recommendation.Covered)
		out.Remaining = locationView(recommendation.Remaining)
		overview.Recommendations = append(overview.Recommendations, out)
	}
}

func selectorView(edges []facts.Edge) []string {
	var out []string
	for _, edge := range edges {
		from := edge.From
		if from == "" {
			from = edge.Manifest
		}
		text := strings.TrimSpace(from + " → " + edge.Name + " " + edge.Range)
		if edge.Kind != "" {
			text += " (" + edge.Kind + ")"
		}
		out = append(out, text)
	}
	return out
}

func locationView(copies []facts.RecommendationCopy) []model.CandidateLocationSummary {
	var out []model.CandidateLocationSummary
	for _, copy := range copies {
		out = append(out, model.CandidateLocationSummary{
			Location: copy.Location, Package: copy.Name, Version: copy.Version,
			Target: copy.Target, Reason: copy.Reason, AdvisoryIDs: copy.AdvisoryIDs, Selectors: selectorView(copy.Selectors),
		})
	}
	return out
}
