package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/judge"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

// limitedRunFixture writes a synthetic app whose three routes each send one
// record to the judge, and points the judge at a local stub that answers
// every question with its first choice.
func limitedRunFixture(t *testing.T) (root string, calls *atomic.Int64) {
	t.Helper()
	for _, key := range []string{"SCAN_OPENAI_MODEL", "SCAN_FINDINGS_DIR", "JUDGE_RPM", "JUDGE_TPM", "JUDGE_CONCURRENCY", "JUDGE_SKIP_FAMILY", "JUDGE_ONLY_FAMILY", "JUDGE_LIMIT"} {
		t.Setenv(key, "")
	}
	t.Setenv("JUDGE_DECISION_MODEL", "fixture-model")
	t.Setenv("OPENAI_API_KEY", "synthetic-noncredential")
	root = t.TempDir()
	source := `import express from 'express';import fs from 'node:fs';const app=express();` +
		`app.get('/one',(req,res)=>{fs.readFileSync(req.query.a);});` +
		`app.get('/two',(req,res)=>{fs.readFileSync(req.query.b);});` +
		`app.get('/three',(req,res)=>{fs.readFileSync(req.query.c);});`
	if err := os.WriteFile(filepath.Join(root, "app.js"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	calls = new(atomic.Int64)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var body struct {
			Questions []struct {
				Name    string
				Choices []struct{ Value string }
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		answers := []map[string]string{}
		for _, q := range body.Questions {
			answers = append(answers, map[string]string{"type": "choice", "name": q.Name, "choice": q.Choices[0].Value})
		}
		json.NewEncoder(w).Encode(map[string]any{"model": "fixture-model", "answers": answers, "usage": map[string]int{"input_tokens": 10}})
	}))
	t.Cleanup(server.Close)
	old := newJudgeClient
	t.Cleanup(func() { newJudgeClient = old })
	newJudgeClient = func(provider, model, key string) (*judge.Client, error) {
		c, err := judge.New(provider, model, key)
		if err == nil {
			c.UseEndpoint(server.URL, server.Client())
		}
		return c, err
	}
	return root, calls
}

func limitedRunBundle(t *testing.T, root string, extra ...string) (dir, stderr string) {
	t.Helper()
	out := t.TempDir()
	args := append([]string{"--analyze", "--run-manifest", "--judge", "openai", "--judge-concurrency", "1", "--output-dir", out}, extra...)
	var stdout, errOut bytes.Buffer
	if code := run(append(args, root), &stdout, &errOut); code != exitOK {
		t.Fatalf("code=%d stderr=%s", code, errOut.String())
	}
	found, err := filepath.Glob(filepath.Join(out, "*", "*", "findings.json"))
	if err != nil || len(found) != 1 {
		t.Fatalf("bundle %v %v", found, err)
	}
	return filepath.Dir(found[0]), errOut.String()
}

func readLimitedRunFile(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestLimitedTestRunIsUnmistakable(t *testing.T) {
	root, calls := limitedRunFixture(t)

	// An ordinary run judges every record and records no limit.
	dir, stderr := limitedRunBundle(t, root)
	sent := calls.Load()
	if sent < 3 || strings.Contains(strings.ToLower(stderr), "limited") {
		t.Fatalf("ordinary run: calls=%d stderr=%s", sent, stderr)
	}
	var manifest analysis.RunManifest
	if err := json.Unmarshal([]byte(readLimitedRunFile(t, dir, "scan-run.json")), &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Judgment.Caps.UseLimit != noJudgeLimit {
		t.Fatalf("ordinary use_limit=%d", manifest.Judgment.Caps.UseLimit)
	}
	for _, name := range []string{"findings.json", "findings.html", "findings.sarif"} {
		if text := readLimitedRunFile(t, dir, name); strings.Contains(text, "Limited test run") || strings.Contains(text, "data-limited-run") {
			t.Fatalf("ordinary %s reads as limited", name)
		}
	}

	// The same scan with the test parameter says so in every output.
	calls.Store(0)
	dir, stderr = limitedRunBundle(t, root, "--judge-limit", "1")
	if calls.Load() != 1 {
		t.Fatalf("limited run sent %d requests", calls.Load())
	}
	var report analysis.AnalysisReport
	if err := json.Unmarshal([]byte(readLimitedRunFile(t, dir, "findings.json")), &report); err != nil {
		t.Fatal(err)
	}
	unjudged := analysis.CountJudgeRequestLimited(&report)
	if unjudged < 2 {
		t.Fatalf("limited run left %d records unjudged", unjudged)
	}
	want := analysis.LimitedTestRunLimitation(1, unjudged)
	if !strings.Contains(want, analysis.RecordsWere(unjudged)+" not judged because of it") || !strings.Contains(want, "This report is not complete") {
		t.Fatalf("limitation is not plain: %q", want)
	}
	if !strings.Contains(stderr, "scan: test run with --judge-limit 1: ") ||
		!strings.Contains(stderr, "scan: warning: limited test run: "+analysis.RecordsWere(unjudged)+" not judged because of --judge-limit 1; this report is not complete") {
		t.Fatalf("console: %s", stderr)
	}
	if n := countLimitations(report.Limitations, want); n != 1 {
		t.Fatalf("findings.json carries the limited-run limitation %d times: %v", n, report.Limitations)
	}
	html := readLimitedRunFile(t, dir, "findings.html")
	head, _, _ := strings.Cut(html, `class="stats`)
	if !strings.Contains(head, `data-limited-run="true"`) || !strings.Contains(head, "Limited test run · this report is not complete.") {
		t.Fatal("HTML lacks the limited-run notice above the totals")
	}
	assertLimitedSARIF(t, readLimitedRunFile(t, dir, "findings.sarif"), want)
	if err := json.Unmarshal([]byte(readLimitedRunFile(t, dir, "scan-run.json")), &manifest); err != nil {
		t.Fatal(err)
	}
	capped := 0
	for _, u := range manifest.Judgment.Uses {
		if u.Reason != nil && *u.Reason == "request_cap" {
			capped++
		}
	}
	if manifest.Judgment.Caps.UseLimit != 1 || capped != unjudged {
		t.Fatalf("manifest use_limit=%d request_cap uses=%d", manifest.Judgment.Caps.UseLimit, capped)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"--validate-run", dir}, &out, &errOut); code != exitOK {
		t.Fatalf("limited run does not validate: %s", errOut.String())
	}
}

// A report without the limited-run limitation whose records carry the
// request-limit reason, as the scheduler gives a record it did not send
// before a halt, still puts the notice first.
func TestLimitedRunNoticeWithoutLimitation(t *testing.T) {
	root, _ := limitedRunFixture(t)
	dir, _ := limitedRunBundle(t, root, "--judge-limit", "1")
	var report analysis.AnalysisReport
	if err := json.Unmarshal([]byte(readLimitedRunFile(t, dir, "findings.json")), &report); err != nil {
		t.Fatal(err)
	}
	kept := report.Limitations[:0]
	for _, l := range report.Limitations {
		if !strings.HasPrefix(l, analysis.LimitedTestRunPrefix) {
			kept = append(kept, l)
		}
	}
	report.Limitations = kept
	want := "Limited run: " + analysis.RecordsWere(analysis.CountJudgeRequestLimited(&report)) + " not judged because a judge request limit was reached. This report is not complete."
	if got := analysis.LimitedRunNotice(&report); got != want {
		t.Fatalf("notice %q", got)
	}
	var html bytes.Buffer
	if err := reportpkg.HTML(&html, &report); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html.String(), `data-limited-run="true"`) || !strings.Contains(html.String(), want) ||
		!strings.Contains(html.String(), "Limited run · this report is not complete.") || strings.Contains(html.String(), "Limited test run") {
		t.Fatal("the page lacks the notice")
	}
	sarif, err := json.Marshal(reportpkg.SARIF(&report))
	if err != nil {
		t.Fatal(err)
	}
	assertLimitedSARIF(t, string(sarif), want)
}

func TestJudgeLimitEnvironmentIgnored(t *testing.T) {
	root, calls := limitedRunFixture(t)
	t.Setenv("JUDGE_LIMIT", "424242")
	_, stderr := limitedRunBundle(t, root)
	if strings.Count(stderr, ignoredJudgeLimitWarning+"\n") != 1 || strings.Contains(stderr, "424242") || strings.Contains(strings.ToLower(stderr), "test run") {
		t.Fatalf("stderr: %s", stderr)
	}
	if calls.Load() < 3 {
		t.Fatalf("the variable still limited the run: %d requests", calls.Load())
	}
	t.Setenv("JUDGE_LIMIT", "1")
	calls.Store(0)
	dir, _ := limitedRunBundle(t, root)
	var report analysis.AnalysisReport
	if err := json.Unmarshal([]byte(readLimitedRunFile(t, dir, "findings.json")), &report); err != nil {
		t.Fatal(err)
	}
	if calls.Load() < 3 || analysis.CountJudgeRequestLimited(&report) != 0 || analysis.LimitedRunNotice(&report) != "" {
		t.Fatalf("JUDGE_LIMIT=1 limited the run: calls=%d", calls.Load())
	}
}

// TestJudgeLimitBoundary: a limit equal to the primary requests an ordinary
// run sends is never reached, and the run is complete; one less leaves one
// record unjudged and the run is a limited test run.
func TestJudgeLimitBoundary(t *testing.T) {
	root, _ := limitedRunFixture(t)
	dir, _ := limitedRunBundle(t, root)
	var manifest analysis.RunManifest
	if err := json.Unmarshal([]byte(readLimitedRunFile(t, dir, "scan-run.json")), &manifest); err != nil {
		t.Fatal(err)
	}
	needed := manifest.Judgment.Counts.AssessmentRequests + manifest.Judgment.Counts.SplitRequests
	if needed < 2 {
		t.Fatalf("fixture needs %d primary requests", needed)
	}

	dir, stderr := limitedRunBundle(t, root, "--judge-limit", itoa(needed))
	var report analysis.AnalysisReport
	if err := json.Unmarshal([]byte(readLimitedRunFile(t, dir, "findings.json")), &report); err != nil {
		t.Fatal(err)
	}
	reached := "Test run with --judge-limit " + itoa(needed) + "; the limit was not reached."
	if analysis.CountJudgeRequestLimited(&report) != 0 || countLimitations(report.Limitations, reached) != 1 ||
		analysis.LimitedRunNotice(&report) != "" || strings.Contains(strings.Join(report.Limitations, "\n"), "not complete") {
		t.Fatalf("limit not reached: %v", report.Limitations)
	}
	if !strings.Contains(stderr, "scan: test run with --judge-limit "+itoa(needed)+"; the limit was not reached\n") ||
		strings.Contains(stderr, "not judged") || strings.Contains(stderr, "not complete") {
		t.Fatalf("console: %s", stderr)
	}
	if html := readLimitedRunFile(t, dir, "findings.html"); strings.Contains(html, "data-limited-run") || !strings.Contains(html, reached) {
		t.Fatal("HTML of a complete test run")
	}
	var log struct {
		Runs []struct {
			Invocations []struct {
				ExecutionSuccessful bool `json:"executionSuccessful"`
			} `json:"invocations"`
		} `json:"runs"`
	}
	if err := json.Unmarshal([]byte(readLimitedRunFile(t, dir, "findings.sarif")), &log); err != nil || !log.Runs[0].Invocations[0].ExecutionSuccessful {
		t.Fatalf("SARIF of a complete test run: %v", err)
	}

	dir, stderr = limitedRunBundle(t, root, "--judge-limit", itoa(needed-1))
	if err := json.Unmarshal([]byte(readLimitedRunFile(t, dir, "findings.json")), &report); err != nil {
		t.Fatal(err)
	}
	want := analysis.LimitedTestRunLimitation(needed-1, 1)
	if analysis.CountJudgeRequestLimited(&report) != 1 || countLimitations(report.Limitations, want) != 1 ||
		!strings.Contains(stderr, "scan: warning: limited test run: 1 record was not judged because of --judge-limit "+itoa(needed-1)) {
		t.Fatalf("one less: %v %s", report.Limitations, stderr)
	}
	assertLimitedSARIF(t, readLimitedRunFile(t, dir, "findings.sarif"), want)
}

func assertLimitedSARIF(t *testing.T, text, notice string) {
	t.Helper()
	var log struct {
		Runs []struct {
			Invocations []struct {
				ExecutionSuccessful bool `json:"executionSuccessful"`
				Notifications       []struct {
					Level   string `json:"level"`
					Message struct {
						Text string `json:"text"`
					} `json:"message"`
				} `json:"toolExecutionNotifications"`
			} `json:"invocations"`
		} `json:"runs"`
	}
	if err := json.Unmarshal([]byte(text), &log); err != nil || len(log.Runs) != 1 || len(log.Runs[0].Invocations) != 1 {
		t.Fatalf("SARIF shape: %v", err)
	}
	inv := log.Runs[0].Invocations[0]
	found := false
	for _, n := range inv.Notifications {
		found = found || n.Level == "warning" && n.Message.Text == notice
	}
	if inv.ExecutionSuccessful || !found {
		t.Fatalf("SARIF reads as complete: successful=%v notice found=%v", inv.ExecutionSuccessful, found)
	}
}

func countLimitations(limitations []string, want string) int {
	n := 0
	for _, l := range limitations {
		if l == want {
			n++
		}
	}
	return n
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// TestJudgeLimitUsage: a value that is not a positive integer names the rule,
// and the parameter without --judge says it has no effect.
func TestJudgeLimitUsage(t *testing.T) {
	root, calls := limitedRunFixture(t)
	for _, value := range []string{"0", "-1", "two", "1.5", ""} {
		var out, stderr bytes.Buffer
		if code := run([]string{"--analyze", "--judge", "openai", "--judge-limit=" + value, root}, &out, &stderr); code != exitUsage ||
			stderr.String() != "scan: --judge-limit requires a positive integer\n" {
			t.Errorf("%q: exit %d stderr %q", value, code, stderr.String())
		}
	}
	var out, stderr bytes.Buffer
	if code := run([]string{"--analyze", "--json", "--judge-limit", "3", root}, &out, &stderr); code != exitOK ||
		!strings.Contains(stderr.String(), "scan: --judge-limit has no effect without --judge\n") || strings.Contains(stderr.String(), "test run") {
		t.Fatalf("exit %d stderr %q", code, stderr.String())
	}
	if calls.Load() != 0 {
		t.Fatalf("usage errors sent %d requests", calls.Load())
	}
}
