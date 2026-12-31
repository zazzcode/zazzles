package cli

import (
	"maps"
	"slices"
	"strconv"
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
				Reason: gap.Reason, NextStep: gap.NextStep, Excluded: gap.Excluded,
			})
		}
	}
	if rt := entry.Runtime; rt != nil {
		out := model.CandidateRuntimeSummary{
			Project: entry.Dir, Ecosystem: entry.Ecosystem, Runtime: rt.Runtime, Current: rt.Current, CurrentSource: rt.CurrentSource,
			CurrentStatus: rt.CurrentStatus, CurrentEOL: rt.CurrentEOL, Recommended: rt.Recommended, RecommendedEOL: rt.RecommendedEOL,
			Evaluated: rt.Evaluated, Schedule: rt.Schedule, ImpactUnavailable: rt.ImpactUnavailable,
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
	if plan := entry.Plan; plan != nil {
		out := model.CandidatePlanSummary{Project: entry.Dir, Ecosystem: entry.Ecosystem, Recommendations: plan.Recommendations,
			Covered: len(plan.Covered), Remaining: locationView(plan.Remaining, entry.ReleaseAge)}
		for _, action := range plan.Actions {
			out.Actions = append(out.Actions, model.CandidatePlanAction{CandidateActionSummary: actionView(action.RecommendationAction),
				Recommendations: action.Recommendations, Joint: action.Joint})
		}
		for _, conflict := range plan.Conflicts {
			out.Conflicts = append(out.Conflicts, model.CandidatePlanConflict{Package: conflict.Package, Location: conflict.Location,
				Targets: conflict.Targets, Recommendations: conflict.Recommendations})
		}
		for _, excluded := range plan.Excluded {
			out.Excluded = append(out.Excluded, model.CandidatePlanExclusion{Recommendation: excluded.Recommendation, Reason: excluded.Reason})
		}
		overview.Plans = append(overview.Plans, out)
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
		out.InstalledDeprecated = recommendation.InstalledDeprecated != nil && *recommendation.InstalledDeprecated
		out.HeldBy = heldBy(recommendation)
		for _, action := range recommendation.Actions {
			out.Actions = append(out.Actions, actionView(action))
		}
		if option := recommendation.RuntimeOption; option != nil {
			out.RuntimeOption = &model.CandidateRuntimeOption{Target: option.Target}
			for _, name := range slices.Sorted(maps.Keys(option.Engines)) {
				out.RuntimeOption.Engines = append(out.RuntimeOption.Engines, strings.TrimSpace(name+" "+option.Engines[name]))
			}
		}
		for _, alternative := range recommendation.Alternatives {
			view := &model.CandidateMinimum{Target: alternative.Target, ChangeSize: alternative.ChangeSize, Coverage: alternative.Coverage, Covered: alternative.Covered}
			switch alternative.Kind {
			case "minimum":
				out.Minimum = view
			case "full_coverage":
				out.FullCoverage = view
			}
		}
		out.Covered = locationView(recommendation.Covered, entry.ReleaseAge)
		out.Remaining = locationView(recommendation.Remaining, entry.ReleaseAge)
		overview.Required = append(overview.Required, requirements(entry, recommendation)...)
		overview.Recommendations = append(overview.Recommendations, out)
	}
}

func actionView(action facts.RecommendationAction) model.CandidateActionSummary {
	return model.CandidateActionSummary{
		Action: action.Action, Package: action.Package, Location: action.Location, Current: action.Current,
		Target: action.Target, Declaration: action.Declaration, ManifestEdit: action.ManifestEdit, ResolvesTo: action.ResolvesTo, ResolvesStatus: action.ResolvesStatus, ManifestEdits: selectorView(action.ManifestEdits), Selectors: selectorView(action.Selectors),
		ChangeSize: action.ChangeSize, RefactorRequired: action.RefactorRequired, UnmetPeers: action.UnmetPeers, UndatedDependencies: action.UndatedDependencies,
	}
}

// stepView words a next step so a planner needs no registry lookup, and says when the change
// needs a refactor specification.
func stepView(step facts.RecommendationStep, age *facts.ReleaseAgeRecord) string {
	text := stepText(step, age)
	if step.RefactorRequired {
		text += " · major change: refactor specification"
	}
	return text
}

func stepText(step facts.RecommendationStep, age *facts.ReleaseAgeRecord) string {
	at := step.Package
	if step.Location != "" {
		at += " at " + step.Location
	}
	blockers := strings.Join(selectorView(step.Selectors), ", ")
	switch step.Action {
	case "refresh":
		text := "refresh the lock for " + at + " → " + step.Target + " (selectors already admit it"
		if step.ResolvesTo != "" {
			text += "; resolves to " + step.ResolvesTo
			switch step.ResolvesStatus {
			case "clears":
				text += ", clears"
			case "affected":
				text += ", still affected"
			}
		}
		if len(step.UndatedDependencies) > 0 {
			text += "; publish time unknown: " + strings.Join(step.UndatedDependencies, ", ")
		}
		return text + ")"
	case "manifest-edit":
		return "edit the declaration so " + at + " admits " + step.Target + " (" + blockers + ")"
	case "parent-upgrade":
		text := "upgrade parent " + at + " → " + step.Target
		if len(step.Through) > 0 {
			text += " (installs " + strings.Join(step.Through, ", ") + ")"
		} else if admitted, ok := strings.CutPrefix(step.Reason, "admits_"); ok {
			text += " (admits " + admitted + ")"
		}
		return text
	case "override":
		return "override " + at + " → " + step.Target + " (blocked by " + blockers + ")"
	case "upgrade-blocked":
		if published, ok := strings.CutPrefix(step.Reason, "release_too_new:"); ok {
			text := at + " → " + step.Target + " clears it but is newer than the minimum release age (published " + published
			if age != nil {
				if end := facts.InstallableAt(published, age.MinutesFor(step.Package, step.Target)); end != "" {
					text += "; can be installed from " + end
				}
			}
			return text + ")"
		}
		if dependency, ok := strings.CutPrefix(step.Reason, "dependency_too_new:"); ok {
			return at + " → " + step.Target + " clears it but needs a package newer than the minimum release age (" + dependency + ")"
		}
		if ids, ok := strings.CutPrefix(step.Reason, "affected_release:"); ok {
			fixes := "fixes it"
			if step.Release != nil && slices.ContainsFunc(step.Release.NamedBy, func(a facts.StepAdvisory) bool { return a.Undecided }) {
				fixes = "may fix it"
			}
			return at + " → " + step.Target + " " + fixes + " but has an advisory of its own: " + ids
		}
		if ids, ok := strings.CutPrefix(step.Reason, "advisory_range_unknown:"); ok {
			return at + " → " + step.Target + " may clear it: the text does not settle whether it is affected by " + ids
		}
		if read, ok := strings.CutPrefix(step.Reason, "release_not_listed"); ok {
			text := at + " → " + step.Target + " clears it, as its advisory says, but Audit's list of releases does not have it"
			if read != "" {
				text += " (list read " + strings.TrimPrefix(read, ":") + ")"
			}
			return text + "; run Audit again"
		}
		if other, ok := strings.CutPrefix(step.Reason, "set_search_limit:"); ok {
			return at + " → " + step.Target + " clears it but conflicts with " + other + "; the search for versions that fit together stopped at its limit"
		}
		if other, ok := strings.CutPrefix(step.Reason, "set_ends_worse:"); ok {
			return at + " → " + step.Target + " clears it, but the versions that fit it would bring back a conflict with or an affected version of " + other
		}
		return at + " → " + step.Target + " clears it but is blocked: " + strings.ReplaceAll(step.Reason, "_", " ")
	case "replace":
		text := "replace " + step.Package + ": no clearing release"
		if strings.HasSuffix(step.Reason, "_deprecated") {
			text += " (newest release is deprecated)"
		}
		if step.Release != nil {
			text += "; " + step.Release.Version + " leaves the fewest advisories (" + strconv.Itoa(len(step.Release.NamedBy)) + ")"
		}
		return text
	}
	return strings.TrimSpace(step.Action + " " + at + " " + step.Target)
}

// heldBy lists the blockers behind held trials: all of them when no candidate was found,
// otherwise those of trials other than the newest evaluated.
func heldBy(recommendation facts.Recommendation) []string {
	var out []string
	// Only held trials carry blockers, so the chosen target never contributes one.
	for _, trial := range recommendation.Evaluated {
		for _, blocker := range trial.Blockers {
			if !slices.Contains(out, blocker) {
				out = append(out, blocker)
			}
		}
	}
	return out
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

func locationView(copies []facts.RecommendationCopy, age *facts.ReleaseAgeRecord) []model.CandidateLocationSummary {
	var out []model.CandidateLocationSummary
	for _, copy := range copies {
		var targets []string
		for _, step := range copy.NextSteps {
			if step.RefactorRequired && step.Action == "override" && step.Location == copy.Location && step.Package == copy.Name && step.Target != "" {
				targets = append(targets, step.Target)
			}
		}
		out = append(out, model.CandidateLocationSummary{RefactorTargets: targets,
			Location: copy.Location, Package: copy.Name, Version: copy.Version,
			Target: copy.Target, Reason: copy.Reason, AdvisoryIDs: copy.AdvisoryIDs, Selectors: selectorView(copy.Selectors),
			NextSteps: stepTexts(copy.NextSteps, age), Becomes: copy.Becomes,
		})
	}
	return out
}

func stepTexts(steps []facts.RecommendationStep, age *facts.ReleaseAgeRecord) []string {
	var out []string
	for _, step := range steps {
		out = append(out, stepView(step, age))
	}
	return out
}
