package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/judge"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

func runAnalysis(root, entry, checksFile, provider, model string, limit int, asJSON, asSARIF bool, outputDir, traceDir string, skipped []string, stdout, stderr io.Writer, scope analysis.EntrySelection) int {
	return runAnalysisConfigured(root, entry, checksFile, provider, model, limit, asJSON, asSARIF, outputDir, traceDir, skipped, nil, stdout, stderr, scope, discoveryOptions{}, runInputOptions{})
}

func runAnalysisConfigured(root, entry, checksFile, provider, model string, limit int, asJSON, asSARIF bool, outputDir, traceDir string, skipped, only []string, stdout, stderr io.Writer, scope analysis.EntrySelection, discovery discoveryOptions, inputOptions runInputOptions, runtime ...judgeRuntime) int {
	var client *judge.Client
	if provider != "" {
		var err error
		model, key, err := judgeConfiguration(provider, model, os.Getenv)
		if err != nil {
			fmt.Fprintf(stderr, "scan: %v\n", err)
			return exitError
		}
		client, err = newJudgeClient(provider, model, key)
		if err != nil {
			fmt.Fprintf(stderr, "scan: %v\n", err)
			return exitError
		}
		if len(runtime) > 0 {
			if err := client.SetLimits(runtime[0].limits); err != nil {
				fmt.Fprintf(stderr, "scan: %v\n", err)
				return exitUsage
			}
		}
	}
	var inputs *analysis.InputRecorder
	var accounting *judge.Accounting
	var before targetObservation
	var checksSHA string
	var checksDigest *string
	if inputOptions.enabled {
		inputs = analysis.NewInputRecorder(root)
		accounting = judge.NewAccounting(client, discovery.Enabled, discovery.Limit)
		before = observeTarget(root)
		checksDigest = &checksSHA
	}
	checks, err := loadChecks(checksFile, checksDigest)
	if err != nil {
		fmt.Fprintf(stderr, "scan: %v\n", err)
		return exitError
	}
	report, err := pipeline.AnalyzeWithOptions(root, entry, checks, pipeline.Options{DiscoverRoutes: discovery.Enabled, Inputs: inputs})
	if err != nil {
		fmt.Fprintf(stderr, "scan: %v\n", err)
		return exitError
	}
	var eligible []string
	var coverageEvents []analysis.Observation
	if inputs != nil {
		eligible = recordEntryIDs(report)
		coverageEvents = report.ObserveCoverageScope(checks)
	}
	if scope.Route != "" || scope.Kind != "" || scope.ID != "" {
		if err := report.FilterEntries(scope); err != nil {
			fmt.Fprintf(stderr, "scan: %v\n", err)
			return exitError
		}
	} else {
		report.SelectedScope = &scope
	}
	report.RecordCheckMatches(checks)
	failed := false
	ctx := judge.WithAccounting(analysis.WithInputRecorder(context.Background(), inputs), accounting)
	if discovery.Enabled {
		failed = runNodeDiscovery(ctx, root, entry, report, client, discovery.Limit, traceDir, stderr, inputs)
	}
	limited := client != nil && len(runtime) > 0 && runtime[0].limited
	if limited {
		fmt.Fprintf(stderr, "scan: test run with --judge-limit %d: judged requests are capped for testing or debugging; findings past the limit stay unjudged\n", limit)
	}
	if client != nil {
		opts := judge.ScheduleOptions{Limit: limit, SkippedFamilies: skipped, OnlyFamilies: only}
		if len(runtime) > 0 {
			opts.Concurrency = runtime[0].concurrency
		}
		if traceDir != "" {
			opts.SaveTrace = func(id string, trace judge.DecisionTrace) error { return writeTrace(traceDir, id, trace) }
		}
		if client.AssessScheduled(ctx, report, opts) {
			failed = true
		}
	}

	if client != nil {
		if summary := client.LimitSummary(); summary != "" {
			report.Limitations = append(report.Limitations, summary)
		}
	}
	if limited {
		unjudged := analysis.CountJudgeRequestLimited(report)
		report.Limitations = append(report.Limitations, analysis.LimitedTestRunLimitation(limit, unjudged))
		if unjudged > 0 {
			fmt.Fprintf(stderr, "scan: warning: limited test run: %s not judged because of --judge-limit %d; this report is not complete\n", analysis.RecordsWere(unjudged), limit)
		} else {
			fmt.Fprintf(stderr, "scan: test run with --judge-limit %d; the limit was not reached\n", limit)
		}
	}
	// The records are final: prepare them once for every output of the run.
	prepared := reportpkg.PrepareFresh(report)
	bundleDir := ""
	if outputDir != "" {
		if inputs != nil {
			recordTrackedFiles(root, before, inputs)
			after := observeTarget(root)
			manifest := buildInputsRunManifest(inputOptions, inputs, before, after, checks, checksSHA, scope, discovery, skipped, only, eligible, recordEntryIDs(report))
			coverageEvents = append(coverageEvents, analysis.CoverageUnsupported(manifest.Scope.Applied.Exclusions)...)
			coverage, coverageErr := analysis.BuildCoverage(report, analysis.SelectCoverageObservations(report, coverageEvents))
			if coverageErr != nil {
				fmt.Fprintf(stderr, "scan: could not record coverage: %v\n", coverageErr)
				return exitError
			}
			claims := analysis.DescribeClaims(report, coverage.Rows)
			coverage.Counts.BlockedClaims = analysis.CountBlockedRunClaims(claims)
			judgment := accounting.Snapshot(report)
			manifest.Profile, manifest.Coverage, manifest.Judgment, manifest.Claims = analysis.RunCoverageProfile, &coverage, &judgment, claims
			manifest.Limits = slices.DeleteFunc(manifest.Limits, func(code string) bool { return code == "coverage_unrecorded" })
			bundleDir, err = reportpkg.WritePreparedRunBundle(outputDir, prepared, manifest)
			if err == nil && client != nil {
				c := judgment.Counts
				fmt.Fprintf(stderr, "scan: judgment completed=%d reused=%d skipped=%d failed=%d not_run=%d transport_attempts=%d%s; see judgment.uses in scan-run.json for per-use outcomes\n",
					c.Completed, c.Reused, c.Skipped, c.Failed, c.NotRun, c.TransportAttempts, skippedJudgmentSummary(judgment.Uses))
			}
		} else {
			bundleDir, err = reportpkg.WritePreparedBundle(outputDir, prepared)
		}
		if err != nil {
			fmt.Fprintf(stderr, "scan: output bundle incomplete at %s: %v\n", bundleDir, err)
			return exitError
		}
		reportpkg.SharedCodeConsoleLinePrepared(stderr, prepared)
		reportpkg.SensitiveFieldsConsoleLine(stderr, report)
		if asJSON || asSARIF {
			fmt.Fprintf(stderr, "scan: findings saved to %s\n", bundleDir)
		}
	}
	if asJSON || asSARIF {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		var output any = report
		if asSARIF {
			output = reportpkg.SARIFPrepared(prepared)
		}
		if err := enc.Encode(output); err != nil {
			fmt.Fprintf(stderr, "scan: %v\n", err)
			return exitError
		}
	} else if bundleDir != "" {
		_, err := fmt.Fprintf(stdout, "Findings saved to %s\nJSON: findings.json\nHTML: findings.html\nSARIF: findings.sarif\n", bundleDir)
		if inputs != nil && err != nil {
			fmt.Fprintf(stderr, "scan: %v\n", err)
			return exitError
		}
	} else {
		reportpkg.TextPrepared(stdout, prepared)
	}
	return judgedExit(client, report, failed, stderr)
}

// Only emit fixed reason names, never per-use labels or source text.
func skippedJudgmentSummary(uses []analysis.JudgmentUse) string {
	counts := make(map[string]int)
	for i := range uses {
		u := &uses[i]
		if u.Outcome != "skipped" || u.Reason == nil {
			continue
		}
		counts[*u.Reason]++
	}
	var parts []string
	for _, code := range []string{"evidence_gate", "family_filter", "observation_only", "request_cap", "request_preflight"} {
		if n := counts[code]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s=%d", code, n))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return " skipped_by_reason[" + strings.Join(parts, ",") + "]"
}

type runInputOptions struct {
	enabled                      bool
	repository                   string
	requestedSkip, requestedOnly []string
}

func buildInputsRunManifest(options runInputOptions, inputs *analysis.InputRecorder, before, after targetObservation,
	checks []analysis.Check, checksSHA string, scope analysis.EntrySelection, discovery discoveryOptions,
	skipped, only, eligible, selected []string,
) analysis.RunManifest {
	requested := selectRunPolicy(inputs, checks, checksSHA, scope, discovery, options.requestedSkip, options.requestedOnly)
	repository := safeRunDeclaration(inputs, options.repository, func(s string) bool { return analysis.SafeInputLabel(s, 128) })
	observed := inputs.Snapshot()
	target := finalizeTarget(before, after, inputs, observed, targetValue(requested.Entry))
	beforeState, afterState := before.TargetState, after.TargetState
	m := reportpkg.NewReportRunManifest()
	m.Profile = analysis.RunInputsProfile
	m.Target = &analysis.RunTarget{
		RepositoryID: repository, Revision: target.Revision, Tree: target.Tree, ObjectFormat: target.ObjectFormat,
		Worktree: target.Worktree, Before: beforeState, After: afterState, Inputs: observed.Inputs,
		InputsSHA256: observed.SHA256, RootChildren: observed.RootChildren,
	}
	exclusions := append(observed.Exclusions, excludedEntryIDs(eligible, selected)...)
	slices.SortFunc(exclusions, analysis.CompareInputExclusions)
	m.Scope = &analysis.RunScope{
		Requested: requested, RequestedSHA256: analysis.RunSelectorsDigest(requested),
		Applied: analysis.AppliedRunScope{
			Entry: requested.Entry, Route: requested.Route, EntryKind: requested.EntryKind, EntryID: requested.EntryID,
			ChecksSHA256: requested.ChecksSHA256, CheckIDs: requested.CheckIDs, LoggingPrivacy: requested.LoggingPrivacy, OnlyFamilies: sortedRunSet(only),
			SkipFamilies: sortedRunSet(skipped), DiscoverRoutes: requested.DiscoverRoutes, DiscoveryLimit: requested.DiscoveryLimit,
			Runners: observed.Runners, EligibleEntries: eligible, SelectedEntries: selected,
			Exclusions: slices.CompactFunc(exclusions, func(a, b analysis.InputExclusion) bool { return analysis.CompareInputExclusions(a, b) == 0 }),
		},
	}
	m.Limits = slices.DeleteFunc(m.Limits, func(s string) bool { return s == "inputs_unrecorded" })
	m.Limits = append(m.Limits, observed.Limits...)
	m.Limits = append(m.Limits, beforeState.Limits...)
	m.Limits = append(m.Limits, afterState.Limits...)
	m.Limits = append(m.Limits, target.Limits...)
	if observed.RootChildren == nil {
		m.Limits = append(m.Limits, "directory_inventory_unrecorded")
	}
	if repository == nil {
		m.Limits = append(m.Limits, "repository_id_unrecorded")
	}
	m.Limits = sortedRunSet(m.Limits)
	return m
}

func selectRunPolicy(inputs *analysis.InputRecorder, checks []analysis.Check, checksSHA string,
	scope analysis.EntrySelection, discovery discoveryOptions, skip, only []string,
) analysis.RunSelectors {
	ids := make([]string, 0, len(checks))
	for _, check := range checks {
		if safeRunDeclaration(inputs, check.ID, func(s string) bool { return analysis.SafeInputLabel(s, 128) }) != nil {
			ids = append(ids, check.ID)
		}
	}
	var digest *string
	if checksSHA != "" {
		digest = &checksSHA
	}
	var capPtr *int
	if discovery.Enabled {
		capPtr = &discovery.Limit
	}
	return analysis.RunSelectors{
		Entry:        safeRunDeclaration(inputs, scope.RegistrationFile, analysis.SafeInputPath),
		Route:        safeRunDeclaration(inputs, scope.Route, analysis.SafeInputRoute),
		EntryKind:    safeRunDeclaration(inputs, scope.Kind, analysis.KnownEntryKind),
		EntryID:      safeRunDeclaration(inputs, scope.ID, func(s string) bool { return analysis.SafeInputLabel(s, 256) }),
		ChecksSHA256: digest, CheckIDs: sortedRunSet(ids), LoggingPrivacy: analysis.LoggingCheckPins(checks), OnlyFamilies: sortedRunSet(only), SkipFamilies: sortedRunSet(skip),
		DiscoverRoutes: discovery.Enabled, DiscoveryLimit: capPtr,
	}
}

func safeRunDeclaration(inputs *analysis.InputRecorder, value string, valid func(string) bool) *string {
	if value == "" {
		return nil
	}
	if !valid(value) {
		inputs.Limit("scope_value_redacted")
		return nil
	}
	return &value
}

func sortedRunSet(values []string) []string {
	out := append([]string{}, values...)
	slices.Sort(out)
	return slices.Compact(out)
}

func recordEntryIDs(report *analysis.AnalysisReport) []string {
	ids := make([]string, 0, len(report.Entries))
	for _, entry := range report.Entries {
		ids = append(ids, entry.ID)
	}
	return sortedRunSet(ids)
}

func excludedEntryIDs(eligible, selected []string) []analysis.InputExclusion {
	keep := make(map[string]bool, len(selected))
	for _, id := range selected {
		keep[id] = true
	}
	var excluded []analysis.InputExclusion
	for _, id := range eligible {
		if !keep[id] {
			excluded = append(excluded, analysis.InputExclusion{Stage: "entry_selection", EntryID: &id, Reason: "entry_not_selected"})
		}
	}
	return excluded
}

// judgedExit maps a finished scan to its exit status. Only a stopped judge —
// rejected credentials, an exhausted quota or an unresponsive decision model —
// fails the run; incomplete individual assessments are reported, warned
// about, and exit 0 so CI pipelines keep running.
func judgedExit(client *judge.Client, report *analysis.AnalysisReport, incomplete bool, stderr io.Writer) int {
	if client != nil {
		if stop := client.StopReason(); stop != "" {
			fmt.Fprintf(stderr, "scan: judge stopped: %s; completed assessments are kept in the report\n", stop)
			return exitError
		}
	}
	// Deliberately unassessed records do not count as unfinished assessments.
	total, unfinished := 0, 0
	for _, u := range report.Uses {
		if !judge.AssessableUse(u) || strings.Contains(u.Assessment.Reason, "analyzer not used for this run") || strings.HasPrefix(u.Assessment.Reason, judge.ValidationUndecidable+":") || strings.HasPrefix(u.Assessment.Reason, judge.BlockerUnresolvable+":") ||
			u.Assessment.Reason == judge.ConfiguredDestinationRoleUnresolved || analysis.StoredDocumentOnly(u) {
			continue
		}
		total++
		if u.Assessment.Status != "completed" {
			unfinished++
		}
	}
	switch {
	case client != nil && unfinished > 0:
		fmt.Fprintf(stderr, "scan: warning: some assessments are incomplete (%d of %d); each record gives the reason\n", unfinished, total)
	case incomplete:
		fmt.Fprintln(stderr, "scan: warning: some assessments are incomplete; each record and the report limitations give the reason")
	}
	return exitOK
}

func queryUse(use analysis.CandidateUse) bool {
	return judge.AssessableUse(use) && use.Kind != "input_validation_candidate"
}

func parseSkipFamilies(value string) ([]string, error) {
	if value == "" {
		return nil, nil
	}
	var out []string
	seen := map[string]bool{}
	for _, name := range strings.Split(value, ",") {
		name = strings.TrimSpace(name)
		if !analysispacks.ValidCLIFamily(name) {
			return nil, fmt.Errorf("unsupported family %q", name)
		}
		if !seen[name] {
			out = append(out, name)
			seen[name] = true
		}
	}

	return out, nil
}

// newJudgeClient builds the selected provider client; tests replace it with a stub.
var newJudgeClient = judge.New

// writeTrace saves one exact request/response trace. Traces contain the
// transmitted source and no credentials; the directory is private.
func writeTrace(dir, id string, trace judge.DecisionTrace) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	safe := strings.NewReplacer(":", "_", "/", "_", "\\", "_").Replace(id)
	data, err := json.Marshal(trace)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, safe+".json"), data, 0o600)
}
