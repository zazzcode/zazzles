package cli

import (
	"maps"
	"slices"
	"strconv"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func runBuild(env Env) model.RunBuild {
	result := model.RunBuild{AuditVersion: version}
	info, ok := env.buildInfo()
	if !ok {
		return result
	}
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			if gitSHA.MatchString(setting.Value) {
				result.VCSRevision = setting.Value
			}
		case "vcs.modified":
			if modified, err := strconv.ParseBool(setting.Value); err == nil {
				result.VCSModified = &modified
			}
		}
	}
	return result
}

func (o enrichmentFlags) savedOptions() model.AdvisoryOptions {
	sources := make([]string, 0, len(o.selected))
	for _, source := range o.selected {
		sources = append(sources, string(source))
	}
	saved := model.AdvisoryOptions{Sources: sources, Offline: o.offline, MaxAge: o.maxAge.String(),
		RemediationFacts: &o.remediationFacts, InspectArtifacts: &o.inspectArtifacts}
	if o.remediationFacts {
		saved.MinReleaseAge = o.minReleaseAge.String()
	}
	return saved
}

func (b *bundle) recordOrigin(command string, common commonFlags, detail enrichmentFlags, freshness freshnessFlags,
	timeout time.Duration, noInput, promptAllowed *bool, env Env) {
	options := model.RunOptions{
		Scope: common.scope, Ecosystems: append([]string{}, common.selected...), FailOn: common.failOn,
		AdvisoryOptions: detail.savedOptions(), PackageFreshness: freshness.enabled,
		PackageFreshnessInclude: append([]string{}, slices.Sorted(maps.Keys(freshness.include))...),
		NoInput:                 noInput,
	}
	if noInput != nil {
		options.Timeout = timeout.String()
	}
	build := runBuild(env)
	b.Manifest.Run = &model.RunRecord{
		Command: command, Options: &options, Args: options.Arguments(), Build: &build,
		Tools: b.recordedTools(), PromptAllowed: promptAllowed,
	}
}

func (b bundle) recordedTools() []model.RunTool {
	origin := "observed"
	if b.Manifest.Mode == "external" {
		origin = "supplied"
	}
	var tools []model.RunTool
	for _, p := range b.Manifest.Projects {
		if len(p.Passes) == 0 && !slices.ContainsFunc(p.Python, func(input pythonRun) bool { return input.Pass != nil }) {
			continue
		}
		tools = append(tools, model.AuditToolObservation(p.Project, origin))
	}
	return model.SortRunTools(tools)
}

func (b bundle) validRunOrigin() bool {
	m := b.Manifest
	if m.Run == nil || m.Run.Command == "" {
		return true
	}
	command := "run"
	if m.Mode == "external" {
		command = "ingest"
	}
	return m.Run.Command == command && slices.Equal(m.Run.Options.Ecosystems, m.EcosystemFilter) &&
		slices.EqualFunc(m.Run.Tools, b.recordedTools(), func(a, b model.RunTool) bool {
			return model.CompareRunTools(a, b) == 0
		})
}

func recordEnrichStep(f *model.Findings, detail enrichmentFlags, env Env) {
	saved := model.RunRecord{}
	if f.Run != nil {
		saved = *f.Run
	}
	options := detail.savedOptions()
	saved.Steps = append(slices.Clone(saved.Steps), model.EnrichStep{
		Command: "enrich", Build: runBuild(env), Options: options, Args: options.Arguments(),
	})
	f.Run = &saved
}

func computeTotals(f *model.Findings) {
	totals := model.ComputeTotals(*f)
	f.Totals = &totals
}
