package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/judge"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

func runAnalysis(root, entry, checksFile, provider, model string, limit int, asJSON, asSARIF bool, outputDir, traceDir string, skipped []string, stdout, stderr io.Writer, scope analysis.EntrySelection) int {
	return runAnalysisConfigured(root, entry, checksFile, provider, model, limit, asJSON, asSARIF, outputDir, traceDir, skipped, nil, stdout, stderr, scope, discoveryOptions{}, false)
}

func runAnalysisConfigured(root, entry, checksFile, provider, model string, limit int, asJSON, asSARIF bool, outputDir, traceDir string, skipped, only []string, stdout, stderr io.Writer, scope analysis.EntrySelection, discovery discoveryOptions, runManifest bool, runtime ...judgeRuntime) int {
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
	checks, err := loadChecks(checksFile)
	if err != nil {
		fmt.Fprintf(stderr, "scan: %v\n", err)
		return exitError
	}
	report, err := pipeline.AnalyzeWithOptions(root, entry, checks, pipeline.Options{DiscoverRoutes: discovery.Enabled})
	if err != nil {
		fmt.Fprintf(stderr, "scan: %v\n", err)
		return exitError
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
	if discovery.Enabled {
		failed = runNodeDiscovery(root, entry, report, client, discovery.Limit, traceDir, stderr)
	}
	if client != nil {
		opts := judge.ScheduleOptions{Limit: limit, SkippedFamilies: skipped, OnlyFamilies: only}
		if len(runtime) > 0 {
			opts.Concurrency = runtime[0].concurrency
		}
		if traceDir != "" {
			opts.SaveTrace = func(id string, trace judge.DecisionTrace) error { return writeTrace(traceDir, id, trace) }
		}
		if client.AssessScheduled(context.Background(), report, opts) {
			failed = true
		}
	}

	if client != nil {
		if summary := client.LimitSummary(); summary != "" {
			report.Limitations = append(report.Limitations, summary)
		}
	}
	reportpkg.Enrich(report)
	bundleDir := ""
	if outputDir != "" {
		if runManifest {
			bundleDir, err = reportpkg.WriteRunBundle(outputDir, report, reportpkg.NewReportRunManifest())
		} else {
			bundleDir, err = reportpkg.WriteBundle(outputDir, report)
		}
		if err != nil {
			fmt.Fprintf(stderr, "scan: output bundle incomplete at %s: %v\n", bundleDir, err)
			return exitError
		}
		if asJSON || asSARIF {
			fmt.Fprintf(stderr, "scan: findings saved to %s\n", bundleDir)
		}
	}
	if asJSON || asSARIF {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		var output any = report
		if asSARIF {
			output = reportpkg.SARIF(report)
		}
		if err := enc.Encode(output); err != nil {
			fmt.Fprintf(stderr, "scan: %v\n", err)
			return exitError
		}
	} else if bundleDir != "" {
		_, err := fmt.Fprintf(stdout, "Findings saved to %s\nJSON: findings.json\nHTML: findings.html\nSARIF: findings.sarif\n", bundleDir)
		if runManifest && err != nil {
			fmt.Fprintf(stderr, "scan: %v\n", err)
			return exitError
		}
	} else {
		reportpkg.Text(stdout, report)
	}
	return judgedExit(client, report, failed, stderr)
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
