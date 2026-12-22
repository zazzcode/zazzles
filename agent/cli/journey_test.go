package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/comparison"
	"github.com/zazzcode/zazzles/agent/internal/control"
	"github.com/zazzcode/zazzles/agent/internal/intake"
	audit "github.com/zazzcode/zazzles/audit/cli"
)

func put(t *testing.T, name string, v any) string {
	t.Helper()
	raw, ok := v.([]byte)
	if !ok {
		var err error
		raw, err = json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(name, raw, 0600); err != nil {
		t.Fatal(err)
	}
	return name
}
func get(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func pin(t *testing.T, file string) string {
	t.Helper()
	hash, err := fileSum(file)
	if err != nil {
		t.Fatal(err)
	}
	return hash
}

var installedTool = flag.String("installed-tool", "", "exercise a trusted target-local launcher in fresh processes")

func journeyCommand(args []string, seed string, out, diag *bytes.Buffer) int {
	if *installedTool == "" {
		return Run(args, strings.NewReader(seed), out, diag)
	}
	cmd := exec.Command(*installedTool, args...)
	cmd.Dir = filepath.Dir(filepath.Dir(filepath.Dir(*installedTool)))
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + cmd.Dir}
	cmd.Stdin = strings.NewReader(seed)
	cmd.Stdout = out
	cmd.Stderr = diag
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 2 {
			return 2
		}
		fmt.Fprint(diag, err)
		return 1
	}
	return 0
}

// inspectBindsTheCapture checks that the inspect command, given the repository, holds a copy of
// the request's bundle whose comparison context declares a project root the inventory does not
// have, and accepts the original. Without the repository nothing is bound.
func inspectBindsTheCapture(t *testing.T, dir, repo string, request intake.Request) {
	t.Helper()
	changed := request
	changed.Bundles = slices.Clone(request.Bundles)
	bundle := filepath.Join(dir, "changed-context")
	if err := os.CopyFS(bundle, os.DirFS(request.Bundles[0].Directory)); err != nil {
		t.Fatal(err)
	}
	object := func(raw []byte) map[string]any {
		var v map[string]any
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	file, manifestFile := filepath.Join(bundle, "raw", "comparison-context.json"), filepath.Join(bundle, "raw", "run.json")
	saved := object(get(t, file))
	saved["declared"].(map[string]any)["project_roots"] = []string{".", "elsewhere"}
	manifest := object(get(t, manifestFile))
	manifest["comparison_context"].(map[string]any)["sha256"] = pin(t, put(t, file, saved))
	put(t, manifestFile, manifest)
	for i := range changed.Bundles {
		changed.Bundles[i].Directory, changed.Bundles[i].ManifestSHA256 = bundle, pin(t, manifestFile)
	}
	for _, tc := range []struct {
		request intake.Request
		args    []string
		held    bool
	}{{request, []string{repo}, false}, {changed, []string{repo}, true}, {changed, nil, false}} {
		var out, diag bytes.Buffer
		args := append([]string{"inspect", put(t, filepath.Join(dir, "inspect-binding.json"), tc.request)}, tc.args...)
		var r intake.Result
		if code := Run(args, nil, &out, &diag); code != 0 {
			t.Fatalf("%v: exit %d: %s", args, code, diag.String())
		}
		if err := json.Unmarshal(out.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		held := slices.ContainsFunc(r.Reasons, func(reason string) bool { return strings.HasPrefix(reason, "comparison binding: ") })
		if held != tc.held || r.Qualified == tc.held {
			t.Fatalf("%v: qualified=%t reasons=%v, want held %t", args, r.Qualified, r.Reasons, tc.held)
		}
	}
}

func TestSignedAuditJourney(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "project")
	if err = os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	capture := frozenFixture(t, dir, repo)
	incompleteBefore := capture("1.0.0", true, "all")
	before := capture("1.0.0", true)
	after := capture("1.1.0", false)
	findings, err := qualify(repo, before, before.Revision)
	if err != nil || len(findings.Keys) != 1 {
		t.Fatal(err, findings.Reasons, findings.Keys)
	}
	inspectBindsTheCapture(t, dir, repo, before)
	id := findings.Keys[0]
	b, a, err := comparison.Discover(before.Bundles[0].Directory, after.Bundles[0].Directory)
	if err != nil {
		t.Fatal(err)
	}
	store := filepath.Join(dir, "artifacts")
	if err := os.Mkdir(store, 0700); err != nil {
		t.Fatal(err)
	}
	keep := func(v any) string {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		id, err := control.Retain(store, bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	sum := keep("synthetic environment")
	paths := []string{"package-lock.json", "package.json"}
	c := config{Artifacts: store, Feed: comparison.Context{FeedFixture: "fixture", FeedFixtureSHA256: pin(t, filepath.Join(dir, "feed"))}, Repository: repo, Environment: sum, Policy: keep("root dependency files only"), Approval: "all", ReviewLimit: 2, Keys: map[string]string{}, Paths: map[string][]string{id: paths}, Baseline: before}
	seeds := map[string]string{}
	for _, role := range []string{"lead", "owner", "reviewer", "verifier"} {
		f := filepath.Join(dir, role)
		public, err := keygen(f)
		if err != nil {
			t.Fatal(err)
		}
		seeds[role] = string(get(t, f))
		c.Keys[role] = public.(string)
	}
	run := filepath.Join(dir, "run")
	file := filepath.Join(dir, "input")
	t.Run("reject wrong frozen feed before journal creation", func(t *testing.T) {
		invalid := c
		invalid.Feed.FeedFixtureSHA256 = sum
		var out, diag bytes.Buffer
		badRun := run + "-bad"
		if journeyCommand([]string{"init", badRun, put(t, file, invalid)}, "", &out, &diag) == 0 {
			t.Fatal("created run despite wrong feed")
		}
		if _, err := os.Stat(badRun); !os.IsNotExist(err) {
			t.Fatal("journal created on feed mismatch")
		}
	})
	t.Run("reject one receipt for two scopes before journal creation", func(t *testing.T) {
		invalid := c
		invalid.Baseline = incompleteBefore
		var out, diag bytes.Buffer
		badRun := run + "-missing-receipt"
		if journeyCommand([]string{"init", badRun, put(t, file, invalid)}, "", &out, &diag) == 0 || out.Len() != 0 {
			t.Fatal("created run with one receipt for two detector passes")
		}
		if !strings.Contains(diag.String(), "frozen source receipts are missing") {
			t.Fatalf("unexpected incomplete receipt diagnostic: %s", diag.String())
		}
		if _, err := os.Stat(badRun); !os.IsNotExist(err) {
			t.Fatal("journal created with incomplete receipt coverage")
		}
	})
	var initial, diagnostic bytes.Buffer
	if journeyCommand([]string{"init", run, put(t, file, c)}, "", &initial, &diagnostic) != 0 {
		t.Fatal(diagnostic.String())
	}
	var lastDenial string
	var j control.Journal
	if err := json.Unmarshal(initial.Bytes(), &j); err != nil {
		t.Fatal(err)
	}
	head := j.Head
	advanceRun := func(role, cmd string, v any, denied bool) *control.State {
		t.Helper()
		var output, diag bytes.Buffer
		code := journeyCommand([]string{cmd, run, head, put(t, file, v)}, seeds[role], &output, &diag)
		if denied {
			lastDenial = diag.String()
			if code == 0 || output.Len() != 0 {
				t.Fatal("unexpected permission")
			}
			if _, err := control.Read(run, head); err != nil {
				t.Fatal("denial changed journal", err)
			}
			return nil
		}
		if code != 0 {
			t.Fatal(diag.String())
		}
		var next control.Journal
		if err := json.Unmarshal(output.Bytes(), &next); err != nil {
			t.Fatal(err)
		}
		head = next.Head
		return next.State
	}
	contract := control.Contract{Runner: keep("fixture runner"), Harness: keep("lookup assertions"), Cases: []control.Case{
		{API: "lookup", ID: "known", Kind: "success", Before: "found", After: "found"},
		{API: "lookup", ID: "unknown", Kind: "error", Before: "missing", After: "missing"},
	}}
	p := control.Plan{Spec: "Upgrade the direct dependency to 1.1.0 and retain lookup behavior.", Route: "minor", Paths: paths, Checks: contract, Trials: []control.Trial{{Base: before.Revision, Commit: after.Revision, Resolver: sum, Runtime: sum, Evidence: sum, Version: "1.1.0", Outcome: "pass", Option: "minimum"}}}
	trial := &p.Trials[0]
	trial.Evidence = ""
	trial.Evidence = keep(struct {
		control.Trial
		Exit int
		Log  string
	}{*trial, 0, keep("resolver observed leaf@1.1.0")})
	action := control.Action{Kind: "propose", IDs: findings.Keys, Plan: &p}
	s := advanceRun("lead", "act", action, false)
	action.Plan = nil
	action.Subject = s.Items[id].Subject
	action.Reason = "Exact trial reviewed"
	action.Kind = "dispatch"
	advanceRun("lead", "act", action, true)
	action.Kind = "review"
	advanceRun("reviewer", "act", action, false)
	action.Kind = "dispatch"
	advanceRun("lead", "act", action, false)
	action.Kind = "observe"
	advanceRun("verifier", "act", action, false)
	var currentHead, manifestPin string
	measure := func(sha string) control.Run {
		exit := 0
		run := control.Run{JournalHead: currentHead, Capture: manifestPin, Commit: sha, Harness: contract.Harness, Runner: contract.Runner, Setup: keep("setup passed"), Teardown: keep("teardown passed"), Exit: &exit, Executed: 2, Actual: map[string]string{"known": "found", "unknown": "missing"}, Control: map[string]string{"known": "missing", "unknown": "found"}}
		run.Log = keep(run)
		return run
	}
	e := evidence{Kind: "verify", IDs: findings.Keys, Subject: action.Subject, Environment: sum, Candidate: after, BeforeID: b, AfterID: a, Behavior: map[string]control.Pair{id: {Baseline: measure(before.Revision), Candidate: measure(after.Revision)}}}
	action.Kind = "verify"
	advanceRun("verifier", "act", action, true)
	e.Candidate.Tree = before.Tree
	advanceRun("verifier", "check", e, true)
	e.Candidate = after
	pair := e.Behavior[id]
	log := pair.Candidate.Log
	pair.Candidate.Log = pair.Baseline.Log
	e.Behavior[id] = pair
	advanceRun("verifier", "check", e, true)
	pair.Candidate.Log = log
	e.Behavior[id] = pair
	s = advanceRun("verifier", "check", e, false)
	if s.Complete || s.Items[id].Next != "verified" {
		t.Fatal("lost partial state")
	}
	e.Kind = "finish"
	e.Subject = ""
	advanceRun("verifier", "check", e, true)
	currentHead, manifestPin = head, after.Bundles[0].ManifestSHA256
	e.Behavior[id] = control.Pair{Baseline: measure(before.Revision), Candidate: measure(after.Revision)}
	advanceRun("verifier", "check", e, true)
	replayed := filepath.Join(dir, "replayed")
	var diagnosticReplay bytes.Buffer
	if code := audit.Run([]string{"ingest", "--raw", after.Bundles[0].Directory, "--out", replayed}, audit.Env{}, &diagnosticReplay, &diagnosticReplay); code != 0 {
		t.Fatal(code, diagnosticReplay.String())
	}
	e.Candidate, err = inventory(repo, after.Revision, replayed)
	if err != nil {
		t.Fatal(err)
	}
	_, e.AfterID, err = comparison.Discover(before.Bundles[0].Directory, replayed)
	if err != nil {
		t.Fatal(err)
	}
	manifestPin = e.Candidate.Bundles[0].ManifestSHA256
	e.Behavior[id] = control.Pair{Baseline: measure(before.Revision), Candidate: measure(after.Revision)}
	advanceRun("verifier", "check", e, true)
	if !strings.Contains(lastDenial, "fresh integrated capture required") {
		t.Fatalf("unexpected replay refusal: %s", lastDenial)
	}
	integrated := capture("1.1.0", false)
	_, e.AfterID, err = comparison.Discover(before.Bundles[0].Directory, integrated.Bundles[0].Directory)
	if err != nil {
		t.Fatal(err)
	}
	e.Candidate = integrated
	advanceRun("verifier", "check", e, true)
	manifestPin = integrated.Bundles[0].ManifestSHA256
	e.Behavior[id] = control.Pair{Baseline: measure(before.Revision), Candidate: measure(integrated.Revision)}

	s = advanceRun("verifier", "check", e, false)
	if !s.Complete || s.Final.Commit != after.Revision || !slices.Equal(s.Final.Cleared, findings.Keys) {
		t.Fatal("missing combined proof")
	}
}

// The fixture uses real public Audit capture and comparison, with an offline
// detector and synthetic frozen source. Nothing from a target runs in a test.
func frozenFixture(t *testing.T, dir, repo string) func(string, bool, ...string) intake.Request {
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("/usr/bin/git", args...)
		cmd.Dir = repo
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(string(out))
	}
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0700); err != nil {
		t.Fatal(err)
	}
	fixture := "../../audit/testdata"
	tool := put(t, filepath.Join(bin, "npm"), get(t, fixture+"/fake-tools/tool.sh"))
	put(t, filepath.Join(bin, "npm-cli.js"), []byte{})
	if err := os.Chmod(tool, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("FAKE_LOG", filepath.Join(dir, "argv"))
	t.Setenv("FAKE_REPORT_DIR", dir)
	git("init", "-q")
	git("config", "user.name", "Fixture")
	git("config", "user.email", "fixture@example.invalid")
	feed := pin(t, put(t, filepath.Join(dir, "feed"), []byte("frozen advisory source")))
	var base string
	return func(version string, affected bool, receiptScopes ...string) intake.Request {
		manifest := fmt.Sprintf(`{"name":"app","dependencies":{"leaf":%q}}`, version)
		lock := fmt.Sprintf(`{"name":"app","lockfileVersion":3,"packages":{"":%s,"node_modules/leaf":{"version":%q}}}`, manifest, version)
		put(t, filepath.Join(repo, "package.json"), []byte(manifest))
		put(t, filepath.Join(repo, "package-lock.json"), []byte(lock))
		git("add", ".")
		if git("status", "--porcelain") != "" {
			git("commit", "-qm", version)
		}
		rev := git("rev-parse", "HEAD")
		report := `{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"total":0}}}`
		t.Setenv("FAKE_AUDIT_CODE", "0")
		if affected {
			t.Setenv("FAKE_AUDIT_CODE", "1")
			report = `{"auditReportVersion":2,"vulnerabilities":{"leaf":{"name":"leaf","severity":"high","range":"<1.1.0","isDirect":true,"effects":[],"nodes":["node_modules/leaf"],"via":[{"source":1001,"name":"leaf","dependency":"leaf","title":"Synthetic advisory","url":"https://github.com/advisories/GHSA-aaaa-aaaa-aaaa","severity":"high","range":"<1.1.0"}],"fixAvailable":true}},"metadata":{"vulnerabilities":{"high":1,"total":1}}}`
		}
		var receipts []map[string]string
		for _, scope := range []string{"all", "prod"} {
			response := pin(t, put(t, filepath.Join(dir, scope+".json"), []byte(report)))
			if len(receiptScopes) != 0 && !slices.Contains(receiptScopes, scope) {
				continue
			}
			request := pin(t, put(t, filepath.Join(dir, scope+".request"), []byte(scope+" "+version)))
			receipts = append(receipts, map[string]string{"request_sha256": request, "response_sha256": response, "fixture_sha256": feed})
		}
		var ctx map[string]any
		if err := json.Unmarshal(get(t, fixture+"/compare/contexts/npm.json"), &ctx); err != nil {
			t.Fatal(err)
		}
		if base == "" {
			base = rev
		}
		ctx["baseline_revision"] = base
		ctx["evidence_origin"] = map[string]any{"class": "frozen_fixture", "feed_fixture": "fixture", "feed_fixture_sha256": feed, "feed_fixture_file": "feed", "receipts": receipts}
		decl := put(t, filepath.Join(dir, "ctx.json"), ctx)
		bundle, err := os.MkdirTemp(dir, "capture-"+version+"-")
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if code := audit.Run([]string{"run", "--target", repo, "--out", bundle, "--offline", "--no-input", "--no-cache", "--comparison-context", decl}, audit.Env{}, &out, &out); code != 0 {
			t.Fatalf("audit exit %d: %s", code, out.String())
		}
		r, err := inventory(repo, rev, bundle)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
}
