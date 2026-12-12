package cli

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func TestCIReconcilesSavedEvidence(t *testing.T) {
	plan, observed := ciFixture()
	result, _ := ciResult(t, plan, observed)
	if result.Status != "match" || result.Repository != plan["repository"] || result.Head != plan["head"] ||
		result.Issues == nil || len(result.Issues) != 0 {
		t.Fatalf("matching evidence = %+v", result)
	}
}

func TestCIHoldsUnconfirmedEvidence(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(map[string]any)
		code string
	}{
		{"foreign repository", func(o map[string]any) { o["repository"] = "other/demo" }, "repository_mismatch"},
		{"foreign candidate", func(o map[string]any) { o["head"] = strings.Repeat("d", 40) }, "head_mismatch"},
		{"stale run", func(o map[string]any) { ciJob(o, 0)["run_id"] = 105 }, "run_id_mismatch"},
		{"stale attempt", func(o map[string]any) { ciJob(o, 0)["attempt"] = 1 }, "attempt_mismatch"},
		{"push tested different commit", func(o map[string]any) { ciJob(o, 0)["tested"] = ciJob(o, 2)["tested"] }, "tested_commit_mismatch"},
		{"stale base", func(o map[string]any) { ciJob(o, 2)["base"] = strings.Repeat("d", 40) }, "base_commit_mismatch"},
		{"different PR", func(o map[string]any) { ciJob(o, 2)["pull_request"] = 46 }, "pr_number_mismatch"},
		{"PR head substituted for tested merge", func(o map[string]any) { ciJob(o, 2)["tested"] = o["head"] }, "tested_commit_mismatch"},
		{"wrong workflow label", func(o map[string]any) { ciJob(o, 3)["workflow"] = ".github/workflows/other.yml" }, "missing_job"},
		{"wrong matrix row", func(o map[string]any) { ciJob(o, 1)["name"] = "Tests (24)" }, "unexpected_job"},
		{"wrong event", func(o map[string]any) { ciJob(o, 1)["event"] = "pull_request" }, "unexpected_job"},
		{"missing job", func(o map[string]any) { o["jobs"] = o["jobs"].([]map[string]any)[1:] }, "missing_job"},
		{"missing all jobs", func(o map[string]any) { o["jobs"] = []map[string]any{} }, "missing_job"},
		{"duplicate matrix identity despite different attempt", func(o map[string]any) {
			duplicate := maps.Clone(ciJob(o, 0))
			duplicate["attempt"] = 3
			o["jobs"] = append(o["jobs"].([]map[string]any), duplicate)
		}, "duplicate_job"},
		{"queued job", func(o map[string]any) { delete(ciJob(o, 0), "conclusion") }, "job_not_successful"},
		{"cancelled job", func(o map[string]any) { ciJob(o, 0)["conclusion"] = "cancelled" }, "job_not_successful"},
		{"skipped selected step", func(o map[string]any) {
			ciJob(o, 0)["steps"] = []map[string]any{{"name": "Run tests", "conclusion": "skipped"}}
		}, "step_not_successful"},
		{"successful wrapper with no steps", func(o map[string]any) { delete(ciJob(o, 0), "steps") }, "missing_step"},
		{"duplicated selected step", func(o map[string]any) {
			job := ciJob(o, 0)
			steps := job["steps"].([]map[string]any)
			job["steps"] = append(steps, steps[0])
		}, "duplicate_step"},
		{"successful wrapper with no tests", func(o map[string]any) { delete(ciJob(o, 0), "tests") }, "tests_not_passing"},
		{"zero passes", func(o map[string]any) { ciJob(o, 0)["tests"].(map[string]int)["passed"] = 0 }, "tests_not_passing"},
		{"nonzero failures", func(o map[string]any) { ciJob(o, 0)["tests"].(map[string]int)["failed"] = 1 }, "tests_not_passing"},
		{"no failure count", func(o map[string]any) { delete(ciJob(o, 0)["tests"].(map[string]int), "failed") }, "tests_not_passing"},
		{"missing custom profile", func(o map[string]any) { ciJob(o, 2)["profiles"] = ciProfiles(o)[:1] }, "missing_profile"},
		{"default profile repeated", func(o map[string]any) { ciProfiles(o)[1]["configuration"] = "default" }, "duplicate_profile"},
		{"different profile", func(o map[string]any) { ciProfiles(o)[1]["configuration"] = "other.conf" }, "unexpected_profile"},
		{"custom profile empty", func(o map[string]any) { ciProfiles(o)[1]["passed"] = 0 }, "profile_not_passing"},
		{"profile missing failure count", func(o map[string]any) { delete(ciProfiles(o)[1], "failed") }, "profile_not_passing"},
		{"profile counts do not sum", func(o map[string]any) { ciProfiles(o)[1]["passed"] = 7 }, "profile_totals_mismatch"},
		{"profile count overflow", func(o map[string]any) { ciProfiles(o)[1]["passed"] = int64(1<<63 - 1) }, "profile_totals_mismatch"},
		{"non-test job labeled by counts", func(o map[string]any) { ciJob(o, 3)["tests"] = ciJob(o, 0)["tests"] }, "unexpected_tests"},
		{"non-test job with skipped setup", func(o map[string]any) {
			ciJob(o, 3)["steps"] = []map[string]any{{"name": "Set up", "conclusion": "skipped"}}
		}, "step_not_successful"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, observed := ciFixture()
			tc.edit(observed)
			result, _ := ciResult(t, plan, observed)
			if result.Status != "hold" || !slices.ContainsFunc(result.Issues, func(i ciTestIssue) bool { return i.Code == tc.code }) {
				t.Fatalf("expected hold for %s, got %+v", tc.code, result)
			}
		})
	}
}

func TestCIDistinguishesStepConclusions(t *testing.T) {
	for _, tc := range []struct {
		name       string
		steps      []map[string]any
		code       string
		conclusion string
	}{
		{"failed", []map[string]any{{"name": "Run tests", "conclusion": "failure"}}, "step_not_successful", "failure"},
		{"skipped", []map[string]any{{"name": "Run tests", "conclusion": "skipped"}}, "step_not_successful", "skipped"},
		{"cancelled", []map[string]any{{"name": "Run tests", "conclusion": "cancelled"}}, "step_not_successful", "cancelled"},
		{"unrecognized", []map[string]any{{"name": "Run tests", "conclusion": "Failure "}}, "step_not_successful", "Failure "},
		{"empty", []map[string]any{{"name": "Run tests", "conclusion": ""}}, "step_not_successful", ""},
		{"absent", []map[string]any{{"name": "Run tests"}}, "step_not_successful", ""},
		{"missing", nil, "missing_step", ""},
		{"duplicate", []map[string]any{
			{"name": "Run tests", "conclusion": "failure"},
			{"name": "Run tests", "conclusion": "success"},
		}, "duplicate_step", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, observed := ciFixture()
			ciJob(observed, 0)["steps"] = tc.steps
			result, raw := ciResult(t, plan, observed)
			if result.Status != "hold" || len(result.Issues) != 1 {
				t.Fatalf("expected one step issue on hold, got %s", raw)
			}
			issue := result.Issues[0]
			if issue.Code != tc.code || issue.Detail != "Run tests" {
				t.Fatalf("expected %s for Run tests, got %s", tc.code, raw)
			}
			if tc.conclusion == "" {
				if len(issue.Conclusion) != 0 {
					t.Fatalf("expected conclusion to be omitted, got %s", raw)
				}
			} else if string(issue.Conclusion) != strconv.Quote(tc.conclusion) {
				t.Fatalf("expected conclusion %q, got %s", tc.conclusion, raw)
			}
		})
	}
}

func TestCIRejectsMalformedEvidence(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(map[string]any)
	}{
		{"repository URL", func(p map[string]any) { p["repository"] = "https://github.com/owner/demo" }},
		{"short SHA", func(p map[string]any) { p["head"] = "abcd" }},
		{"absent jobs", func(p map[string]any) { delete(p, "jobs") }},
		{"empty jobs", func(p map[string]any) { p["jobs"] = []map[string]any{} }},
		{"path traversal", func(p map[string]any) { ciJob(p, 0)["workflow"] = ".github/workflows/../not-a-workflow.yml" }},
		{"unsupported event", func(p map[string]any) { ciJob(p, 0)["event"] = "pull_request_target" }},
		{"missing run ID", func(p map[string]any) { delete(ciJob(p, 0), "run_id") }},
		{"absent attempt", func(p map[string]any) { delete(ciJob(p, 0), "attempt") }},
		{"conflicting workflow attempt", func(p map[string]any) { ciJob(p, 0)["attempt"] = 3 }},
		{"run ID reused across workflows", func(p map[string]any) { ciJob(p, 3)["run_id"] = ciJob(p, 2)["run_id"] }},
		{"push pins different tested commit", func(p map[string]any) { ciJob(p, 0)["tested"] = ciJob(p, 2)["tested"] }},
		{"push supplies PR base", func(p map[string]any) { ciJob(p, 0)["base"] = ciJob(p, 2)["base"] }},
		{"PR missing base", func(p map[string]any) { delete(ciJob(p, 2), "base") }},
		{"PR missing number", func(p map[string]any) { delete(ciJob(p, 2), "pull_request") }},
		{"PR different bases", func(p map[string]any) { ciJob(p, 2)["base"] = strings.Repeat("d", 40) }},
		{"duplicate job identity", func(p map[string]any) { ciJob(p, 1)["name"] = ciJob(p, 0)["name"] }},
		{"unknown kind", func(p map[string]any) { ciJob(p, 0)["kind"] = "wrapper" }},
		{"empty steps", func(p map[string]any) { ciJob(p, 0)["steps"] = []string{} }},
		{"duplicate selected step", func(p map[string]any) { ciJob(p, 0)["steps"] = []string{"Run tests", "Run tests"} }},
		{"duplicate profile expectation", func(p map[string]any) { ciJob(p, 2)["profiles"] = []string{"default", "default"} }},
		{"profile expectation for non-test job", func(p map[string]any) { ciJob(p, 3)["profiles"] = []string{"default"} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, observed := ciFixture()
			tc.edit(plan)
			exit, out, diag := ciRun(t, plan, observed)
			if exit != 1 || len(out) != 0 || !strings.Contains(diag, "CI plan") {
				t.Fatalf("malformed CI plan exit=%d out=%s diagnostic=%q", exit, out, diag)
			}
		})
	}

	for _, tc := range []struct {
		name, raw, diagnostic string
	}{
		{"unknown field", `{"jobs":[],"unexpected":true}`, "unknown object member"},
		{"duplicate key", `{"jobs":[],"jobs":[]}`, "duplicate object member"},
		{"nested case alias", `{"jobs":[{"steps":[{"name":"step","Name":"step"}]}]}`, "unknown object member"},
		{"trailing JSON", `{"jobs":[]} {}`, "after top-level value"},
		{"invalid UTF-8", "{\"repository\":\"owner/\xff\"}", "UTF-8"},
		{"null root", `null`, "CI observations"},
		{"absent jobs", `{"repository":"owner/demo","head":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`, "CI observations"},
		{"null jobs", `{"repository":"owner/demo","head":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","jobs":null}`, "CI observations"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, _ := ciFixture()
			exit, out, diag := ciRun(t, plan, []byte(tc.raw))
			if exit != 1 || len(out) != 0 || !strings.Contains(diag, tc.diagnostic) {
				t.Fatalf("malformed CI observations exit=%d out=%s diagnostic=%q", exit, out, diag)
			}
		})
	}
}

func TestCIReportIsOrderIndependent(t *testing.T) {
	plan, observed := ciFixture()
	ciJob(observed, 0)["attempt"] = 1
	ciJob(observed, 1)["conclusion"] = "failure"
	ciProfiles(observed)[0]["passed"] = 0
	ciProfiles(observed)[1]["configuration"] = "other.conf"
	ciJob(plan, 1)["steps"] = []string{"Run tests", "Build", "Cleanup"}
	ciJob(observed, 1)["steps"].([]map[string]any)[0]["conclusion"] = "cancelled"
	_, first := ciResult(t, plan, observed)
	slices.Reverse(ciJob(plan, 1)["steps"].([]string))
	slices.Reverse(ciJob(observed, 1)["steps"].([]map[string]any))
	slices.Reverse(ciJob(plan, 2)["profiles"].([]string))
	slices.Reverse(ciProfiles(observed))
	slices.Reverse(plan["jobs"].([]map[string]any))
	slices.Reverse(observed["jobs"].([]map[string]any))
	_, second := ciResult(t, plan, observed)
	if !bytes.Equal(first, second) {
		t.Fatalf("permuting CI inputs changed output:\n%s\n%s", first, second)
	}
}

func TestCIBoundsFileReads(t *testing.T) {
	plan, observed := ciFixture()
	dir := t.TempDir()
	planPath := put(t, filepath.Join(dir, "plan.json"), plan)
	observedPath := put(t, filepath.Join(dir, "observed.json"), observed)
	file, err := os.OpenFile(observedPath, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	resizeErr := file.Truncate(33 << 20)
	closeErr := file.Close()
	if resizeErr != nil || closeErr != nil {
		t.Fatalf("resize observation: %v, close: %v", resizeErr, closeErr)
	}
	fifo := filepath.Join(dir, "pipe")
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	for _, input := range []struct{ path, diagnostic string }{
		{observedPath, "oversized"},
		{dir, "regular file"},
		{fifo, "regular file"},
	} {
		var out, diag bytes.Buffer
		exit := Run([]string{"ci", planPath, input.path}, nil, &out, &diag)
		if exit != 1 || out.Len() != 0 || !strings.Contains(diag.String(), input.diagnostic) {
			t.Fatalf("invalid file exit=%d out=%s diagnostic=%q", exit, &out, &diag)
		}
	}
}

type ciTestReport struct {
	Repository string
	Head       string
	Status     string
	Issues     []ciTestIssue
}

type ciTestIssue struct {
	Code       string
	Detail     string
	Conclusion json.RawMessage
}

func ciResult(t *testing.T, plan, observed any) (ciTestReport, []byte) {
	t.Helper()
	exit, raw, diag := ciRun(t, plan, observed)
	if exit != 0 || diag != "" {
		t.Fatalf("ci exit=%d out=%s diagnostic=%q", exit, raw, diag)
	}
	var report ciTestReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	return report, raw
}

func ciRun(t *testing.T, plan, observed any) (int, []byte, string) {
	t.Helper()
	dir := t.TempDir()
	files := []string{
		put(t, filepath.Join(dir, "plan.json"), plan),
		put(t, filepath.Join(dir, "observed.json"), observed),
	}
	type snapshot struct {
		bytes []byte
		info  os.FileInfo
	}
	before := make(map[string]snapshot, len(files))
	for _, path := range files {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		before[path] = snapshot{bytes: get(t, path), info: info}
	}
	var out, diag bytes.Buffer
	exit := Run(append([]string{"ci"}, files...), nil, &out, &diag)
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != len(files) {
		t.Fatalf("ci changed input directory: %v %v", entries, err)
	}
	for _, path := range files {
		old := before[path]
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if !os.SameFile(info, old.info) || !info.ModTime().Equal(old.info.ModTime()) ||
			info.Mode() != old.info.Mode() || !bytes.Equal(get(t, path), old.bytes) {
			t.Fatalf("ci changed %s", path)
		}
	}
	return exit, out.Bytes(), diag.String()
}

func ciJob(input map[string]any, i int) map[string]any {
	return input["jobs"].([]map[string]any)[i]
}

func ciProfiles(input map[string]any) []map[string]any {
	return ciJob(input, 2)["profiles"].([]map[string]any)
}

func ciFixture() (map[string]any, map[string]any) {
	head, base, merge := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40)
	makeJob := func(workflow, event, name string, run, attempt int, tested string) map[string]any {
		j := map[string]any{"workflow": ".github/workflows/" + workflow, "event": event, "name": name,
			"run_id": run, "attempt": attempt, "tested": tested}
		if event == "pull_request" {
			j["pull_request"], j["base"] = 45, base
		}
		return j
	}
	jobs := []map[string]any{
		makeJob("ci.yml", "push", "Tests (20)", 101, 2, head),
		makeJob("ci.yml", "push", "Tests (22)", 101, 2, head),
		makeJob("ci.yml", "pull_request", "Tests (20)", 102, 1, merge),
		makeJob("setup.yaml", "pull_request", "Tests (20)", 103, 1, merge),
	}
	observedJobs := make([]map[string]any, len(jobs))
	for i, job := range jobs {
		seen := maps.Clone(job)
		kind, step := "test", "Run tests"
		if i == 3 {
			kind, step = "non_test", "Set up"
		}
		job["kind"], job["steps"] = kind, []string{step}
		seen["conclusion"] = "success"
		seen["steps"] = []map[string]any{{"name": step, "conclusion": "success"}, {"name": "Cleanup", "conclusion": "skipped"}}
		if kind == "test" {
			seen["tests"] = map[string]int{"passed": 5, "failed": 0}
		}
		if i == 2 {
			job["profiles"] = []string{"default", "custom.conf"}
			seen["profiles"] = []map[string]any{{"configuration": "default", "passed": 2, "failed": 0},
				{"configuration": "custom.conf", "passed": 3, "failed": 0}}
		}
		observedJobs[i] = seen
	}
	return map[string]any{"repository": "owner/demo", "head": head, "jobs": jobs},
		map[string]any{"repository": "owner/demo", "head": head, "jobs": observedJobs}
}
