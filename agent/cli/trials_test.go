package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/agent/internal/intake"
	audit "github.com/zazzcode/zazzles/audit/cli"
)

func TestTrialsCompareBoundCaptures(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "project")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	frozenFixture(t, dir, repo)
	start := time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC)
	base := captureTrialFixture(t, dir, repo, "base", "", "1.0.0", start)
	control := captureTrialFixture(t, dir, repo, "control", base.Revision, "1.0.0", start.Add(time.Minute))
	fixed := captureTrialFixture(t, dir, repo, "fixed", base.Revision, "1.1.0", start.Add(2*time.Minute+500*time.Millisecond))
	second := captureTrialFixture(t, dir, repo, "second", base.Revision, "1.2.0", start.Add(3*time.Minute))
	older := captureTrialFixture(t, dir, repo, "older", base.Revision, "1.3.0", start.Add(-time.Minute))
	foreign := captureTrialFixture(t, dir, repo, "foreign", fixed.Revision, "1.4.0", start.Add(4*time.Minute))
	native := map[string]string{"label": "a-native", "kind": "native", "candidate": "control.json"}
	targeted := map[string]string{"label": "z-targeted", "kind": "targeted", "candidate": "fixed.json",
		"first_draft_utc": "2026-01-03T12:00:31.25+00:00", "published_commit": fixed.Revision}
	plan := func(entries ...map[string]string) any {
		return map[string]any{"baseline": "base.json", "trials": entries}
	}
	cli := func(t *testing.T, req any) (int, []byte, string) {
		t.Helper()
		path := put(t, filepath.Join(dir, "plan.json"), req)
		var out, diag bytes.Buffer
		exit := Run([]string{"trials", repo, path}, nil, &out, &diag)
		return exit, out.Bytes(), diag.String()
	}
	readReport := func(t *testing.T, req any) (reportedTrials, []byte) {
		t.Helper()
		exit, raw, diag := cli(t, req)
		if exit != 0 || diag != "" {
			t.Fatalf("trials exit %d: %s", exit, diag)
		}
		var got reportedTrials
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		return got, raw
	}

	t.Run("changed and unchanged trials", func(t *testing.T) {
		got, raw := readReport(t, plan(targeted, native))
		if got.Complete || got.Baseline.Revision != base.Revision || !got.Baseline.AssessedAt.Equal(start) || got.Baseline.Original != 1 ||
			got.Baseline.ManifestSHA256 != base.Bundles[0].ManifestSHA256 || got.Baseline.FindingsSHA256 != base.Bundles[0].FindingsSHA256 ||
			got.Baseline.AffectedCopies != (copyCounts{All: 1, Production: 1}) || len(got.Trials) != 2 {
			t.Fatalf("baseline = %+v, trials = %d", got.Baseline, len(got.Trials))
		}
		x, y := got.Trials[0], got.Trials[1]
		if x.Label != "a-native" || x.Kind != "native" || x.Outcome.After != control.Revision || x.Outcome.State != "unchanged_control" ||
			x.ElapsedCaptureSeconds != 60 || x.FirstDraft != nil || x.ExclusiveClearKeys == nil || len(x.ExclusiveClearKeys) != 0 ||
			x.Outcome.Current != 1 || x.Outcome.Cleared != 0 || x.Outcome.AfterCopies != (copyCounts{All: 1, Production: 1}) ||
			x.Outcome.Comparison.WholeTransitions.Remaining != 1 {
			t.Fatalf("native = %+v", x)
		}
		if y.Label != "z-targeted" || y.Kind != "targeted" || y.Outcome.After != fixed.Revision || y.Outcome.State != "observed_zero" ||
			y.ElapsedCaptureSeconds != 120 || !y.AssessedAt.Equal(start.Add(2*time.Minute+500*time.Millisecond)) || y.Outcome.Complete ||
			y.Outcome.Current != 0 || y.Outcome.Cleared != 1 || y.Outcome.AfterCopies != (copyCounts{}) ||
			y.Outcome.Comparison.WholeTransitions.Cleared != 1 || !slices.Contains(y.Outcome.Comparison.Holds, "frozen_source_pin_required") ||
			len(y.ExclusiveClearKeys) != 1 || !slices.Equal(y.ExclusiveClearKeys, y.Outcome.Comparison.Cleared) || y.FirstDraft == nil ||
			y.FirstDraft.PublishedCommit != fixed.Revision || y.FirstDraft.Source != "provided" || y.FirstDraft.ElapsedSeconds != 31 ||
			!y.FirstDraft.UTC.Equal(start.Add(31*time.Second+250*time.Millisecond)) {
			t.Fatalf("targeted = %+v", y)
		}
		_, reversed := readReport(t, plan(native, targeted))
		if !bytes.Equal(raw, reversed) {
			t.Fatal("changing trial input order changed the report")
		}
	})

	t.Run("shared clears and single trial", func(t *testing.T) {
		alternate := map[string]string{"label": "another", "kind": "native", "candidate": "second.json", "first_draft_utc": "2026-01-03T12:10:00Z", "published_commit": second.Revision}
		got, _ := readReport(t, plan(targeted, alternate))
		if len(got.Trials) != 2 || len(got.Trials[0].ExclusiveClearKeys) != 0 || len(got.Trials[1].ExclusiveClearKeys) != 0 ||
			len(got.Trials[0].Outcome.Comparison.Cleared) != 1 || len(got.Trials[1].Outcome.Comparison.Cleared) != 1 ||
			got.Trials[0].FirstDraft == nil || got.Trials[0].FirstDraft.ElapsedSeconds != 600 {
			t.Fatalf("shared clears = %+v", got.Trials)
		}
		one, _ := readReport(t, plan(targeted))
		if len(one.Trials) != 1 || len(one.Trials[0].ExclusiveClearKeys) != 0 || one.Trials[0].Outcome.Cleared != 1 {
			t.Fatalf("single trial = %+v", one.Trials)
		}
	})

	t.Run("refuses incomplete or inconsistent evidence", func(t *testing.T) {
		bad := func(label, candidate string) map[string]string {
			return map[string]string{"label": label, "kind": "native", "candidate": candidate}
		}
		altered := older
		altered.Tree = foreign.Tree
		put(t, filepath.Join(dir, "altered.json"), altered)
		for _, tc := range []struct {
			name, message string
			input         any
		}{
			{"empty", "at least one trial", plan()},
			{"unknown field", `unknown field "winner"`, []byte(`{"baseline":"base.json","trials":[],"winner":"first"}`)},
			{"duplicate key", "duplicate", []byte(`{"baseline":"base.json","baseline":"control.json","trials":[]}`)},
			{"duplicate label", "duplicate trial label", plan(native, bad("a-native", "fixed.json"))},
			{"duplicate head", "repeated candidate head", plan(native, bad("another", "control.json"))},
			{"baseline as trial", "repeated candidate head", plan(bad("same", "base.json"))},
			{"missing candidate", "candidate inventory", plan(bad("missing", "no-file.json"))},
			{"different baseline", "baseline revision", plan(bad("foreign", "foreign.json"))},
			{"altered tree", "committed revision", plan(bad("altered", "altered.json"))},
			{"invalid kind", "native or targeted", plan(map[string]string{"label": "invalid", "kind": "winner", "candidate": "fixed.json"})},
			{"older candidate", "capture precedes baseline", plan(bad("older", "older.json"))},
			{"draft with no commit", "first_draft_utc and published_commit", plan(map[string]string{"label": "draft", "kind": "native", "candidate": "fixed.json", "first_draft_utc": "2026-01-03T12:01:00Z"})},
			{"draft on another head", "published commit differs", plan(map[string]string{"label": "draft", "kind": "native", "candidate": "fixed.json", "first_draft_utc": "2026-01-03T12:01:00Z", "published_commit": control.Revision})},
			{"draft with non-UTC time", "UTC timestamp", plan(map[string]string{"label": "draft", "kind": "native", "candidate": "fixed.json", "first_draft_utc": "2026-01-03T13:01:00+01:00", "published_commit": fixed.Revision})},
			{"draft with single-digit hour", "UTC timestamp", plan(map[string]string{"label": "draft", "kind": "native", "candidate": "fixed.json", "first_draft_utc": "2026-01-04T9:01:00Z", "published_commit": fixed.Revision})},
			{"draft with comma fraction", "UTC timestamp", plan(map[string]string{"label": "draft", "kind": "native", "candidate": "fixed.json", "first_draft_utc": "2026-01-03T12:01:00,25Z", "published_commit": fixed.Revision})},
			{"draft before baseline", "draft precedes baseline", plan(map[string]string{"label": "draft", "kind": "native", "candidate": "fixed.json", "first_draft_utc": "2026-01-03T11:59:00Z", "published_commit": fixed.Revision})},
		} {
			t.Run(tc.name, func(t *testing.T) {
				exit, out, diag := cli(t, tc.input)
				if exit == 0 || len(out) != 0 || !strings.Contains(diag, tc.message) {
					t.Fatalf("exit=%d report_bytes=%d diagnostic=%s", exit, len(out), diag)
				}
			})
		}
	})
}

type reportedTrials struct {
	Complete bool
	Baseline struct {
		Revision       string
		ManifestSHA256 string    `json:"manifest_sha256"`
		FindingsSHA256 string    `json:"findings_sha256"`
		AssessedAt     time.Time `json:"assessed_at"`
		Original       int
		AffectedCopies copyCounts `json:"affected_copies"`
	}
	Trials []struct {
		Label                 string
		Kind                  string
		AssessedAt            time.Time `json:"assessed_at"`
		ElapsedCaptureSeconds int64     `json:"elapsed_capture_seconds"`
		FirstDraft            *struct {
			UTC             time.Time
			PublishedCommit string `json:"published_commit"`
			ElapsedSeconds  int64  `json:"elapsed_seconds"`
			Source          string
		} `json:"first_draft"`
		ExclusiveClearKeys []string `json:"exclusive_clear_keys"`
		Outcome            observation
	}
}

func captureTrialFixture(t *testing.T, dir, repo, label, baseline, version string, at time.Time) intake.Request {
	t.Helper()
	manifest := fmt.Sprintf(`{"name":"app","dependencies":{"leaf":%q}}`, version)
	lock := fmt.Sprintf(`{"name":"app","lockfileVersion":3,"packages":{"":%s,"node_modules/leaf":{"version":%q}}}`, manifest, version)
	put(t, filepath.Join(repo, "package.json"), []byte(manifest))
	put(t, filepath.Join(repo, "package-lock.json"), []byte(lock))
	put(t, filepath.Join(repo, "README"), []byte(label))
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("/usr/bin/git", args...)
		cmd.Dir = repo
		raw, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, raw)
		}
		return strings.TrimSpace(string(raw))
	}
	git("add", ".")
	git("commit", "-qm", label)
	revision := git("rev-parse", "HEAD")
	if baseline == "" {
		baseline = revision
	}
	report := `{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"total":0}}}`
	t.Setenv("FAKE_AUDIT_CODE", "0")
	if version == "1.0.0" {
		report = `{"auditReportVersion":2,"vulnerabilities":{"leaf":{"name":"leaf","severity":"high","range":"<1.1.0","isDirect":true,"effects":[],"nodes":["node_modules/leaf"],"via":[{"source":1001,"name":"leaf","dependency":"leaf","title":"Synthetic advisory","url":"https://github.com/advisories/GHSA-aaaa-aaaa-aaaa","severity":"high","range":"<1.1.0"}],"fixAvailable":true}},"metadata":{"vulnerabilities":{"high":1,"total":1}}}`
		t.Setenv("FAKE_AUDIT_CODE", "1")
	}
	feed := pin(t, filepath.Join(dir, "feed"))
	var receipts []map[string]string
	for _, scope := range []string{"all", "prod"} {
		response := pin(t, put(t, filepath.Join(dir, scope+".json"), []byte(report)))
		request := pin(t, put(t, filepath.Join(dir, scope+".request"), []byte(scope+" "+label)))
		receipts = append(receipts, map[string]string{"request_sha256": request, "response_sha256": response, "fixture_sha256": feed})
	}
	var context map[string]any
	if err := json.Unmarshal(get(t, "../../audit/testdata/compare/contexts/npm.json"), &context); err != nil {
		t.Fatal(err)
	}
	context["baseline_revision"] = baseline
	context["evidence_origin"] = map[string]any{"class": "frozen_fixture", "feed_fixture": "fixture", "feed_fixture_sha256": feed, "feed_fixture_file": "feed", "receipts": receipts}
	decl := put(t, filepath.Join(dir, "ctx.json"), context)
	bundle := filepath.Join(dir, "trial-capture-"+label)
	var out bytes.Buffer
	if code := audit.Run([]string{"run", "--target", repo, "--out", bundle, "--offline", "--no-input", "--no-cache", "--comparison-context", decl}, audit.Env{Now: func() time.Time { return at }}, &out, &out); code != 0 {
		t.Fatalf("audit exit %d: %s", code, out.String())
	}
	r, err := inventory(repo, revision, bundle)
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, label+".json"), r)
	return r
}
