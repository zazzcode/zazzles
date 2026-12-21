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

	"github.com/zazzcode/zazzles/agent/internal/comparison"
	"github.com/zazzcode/zazzles/agent/internal/control"
	"github.com/zazzcode/zazzles/agent/internal/intake"
	audit "github.com/zazzcode/zazzles/audit/cli"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// yarnJourneyDir is the Yarn harness's journey fixture and records (Audit 22 D-3, D-4).
const yarnJourneyDir = "../../audit/testdata/yarn-commands"

// yarnJourneyRecord is the part of a confirmation record the journey reads.
type yarnJourneyRecord struct {
	Line          int    `json:"line"`
	Case          string `json:"case"`
	Result        string `json:"result"`
	Target        string `json:"target"`
	ManifestDelta []struct {
		File, Name, From, To string
	} `json:"manifest_delta"`
}

func yarnJourneyCase(t *testing.T, line int, name string) yarnJourneyRecord {
	t.Helper()
	var doc struct {
		Records []yarnJourneyRecord `json:"records"`
	}
	if err := json.Unmarshal(get(t, filepath.Join(yarnJourneyDir, "confirmations.json")), &doc); err != nil {
		t.Fatal(err)
	}
	for _, r := range doc.Records {
		if r.Line == line && r.Case == name && r.Result == "confirmed" {
			return r
		}
	}
	t.Fatalf("no confirmed record of %s on Yarn %d", name, line)
	return yarnJourneyRecord{}
}

// yarnJourneyOSV is a fake OSV-Scanner answer for a lockfile: every locked registry copy, and one
// invented advisory on the flagged package when its locked version is below fixed.
func yarnJourneyOSV(t *testing.T, lock []byte, flagged, fixed string) []byte {
	t.Helper()
	l, err := yarnlock.Read(lock)
	if err != nil {
		t.Fatal(err)
	}
	var packages []string
	for _, e := range l.Entries {
		if e.Kind != yarnlock.Registry {
			continue
		}
		p := fmt.Sprintf(`{"package":{"name":%q,"version":%q,"ecosystem":"npm","purl":"pkg:npm/%s@%s"}`, e.Name, e.Version, e.Name, e.Version)
		if e.Name == flagged && e.Version == "1.0.0" {
			const id = "GHSA-zzzz-zzzz-0001"
			p += fmt.Sprintf(`,"groups":[{"ids":[%q],"aliases":[%q],"max_severity":"7.5"}],"vulnerabilities":[{"id":%q,"summary":"invented",`+
				`"affected":[{"package":{"ecosystem":"npm","name":%q,"purl":"pkg:npm/%s"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":%q}]}]}]}]`,
				id, id, id, flagged, flagged, fixed)
		}
		packages = append(packages, p+"}")
	}
	return []byte(`{"results":[{"source":{"path":"yarn.lock","type":"lockfile"},"packages":[` + strings.Join(packages, ",") + `]}]}`)
}

// yarnJourneyFixture commits the journey project in repo and captures it with Audit offline, a
// fake OSV-Scanner and a frozen source, as frozenFixture does for npm. commit writes the files
// and commits them; capture captures HEAD with the given OSV-Scanner answer and exit.
func yarnJourneyFixture(t *testing.T, dir, repo string) (commit func(map[string][]byte) string, capture func(osv []byte, exit int) intake.Request) {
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
	// Audit starts the scanner with its own environment, so each capture writes the answer into it.
	scanner := func(output string, exit int) {
		put(t, filepath.Join(bin, "osv-scanner"), fmt.Appendf(nil, `#!/bin/sh
case "$*" in
  '--version') printf 'osv-scanner version: 2.7.1\n' ;;
  'scan source --help') printf -- '--lockfile --format --no-resolve --all-packages\n' ;;
  'scan source --lockfile '*'/yarn.lock --format json --no-resolve --all-packages')
    /bin/cat %q
    exit %d ;;
  *) exit 98 ;;
esac
`, output, exit))
		if err := os.Chmod(filepath.Join(bin, "osv-scanner"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	git("init", "-q")
	git("config", "user.name", "Fixture")
	git("config", "user.email", "fixture@example.invalid")
	feed := pin(t, put(t, filepath.Join(dir, "feed"), []byte("frozen advisory source")))
	var base string
	captures := 0
	commit = func(files map[string][]byte) string {
		for name, data := range files {
			put(t, filepath.Join(repo, name), data)
		}
		git("add", ".")
		if git("status", "--porcelain") != "" {
			git("commit", "-qm", "journey")
		}
		return git("rev-parse", "HEAD")
	}
	capture = func(osv []byte, exit int) intake.Request {
		captures++
		rev := git("rev-parse", "HEAD")
		if base == "" {
			base = rev
		}
		output := put(t, filepath.Join(dir, fmt.Sprintf("osv-%d.json", captures)), osv)
		scanner(output, exit)
		request := pin(t, put(t, filepath.Join(dir, fmt.Sprintf("osv-%d.request", captures)), []byte(rev)))
		receipts := []map[string]string{{"request_sha256": request, "response_sha256": pin(t, output), "fixture_sha256": feed}}
		ctx := map[string]any{
			"schema": "zazzles.audit.comparison-context/v1", "kind": "declaration", "lineage": "yarn-journey",
			"baseline_revision": base, "project_roots": []string{"."},
			"resolver": map[string]string{"executable": "osv-scanner", "version": "2.7.1"},
			"runtime":  []map[string]string{{"runtime": "node 24", "platform": "linux-x64"}},
			"evidence_origin": map[string]any{"class": "frozen_fixture", "feed_fixture": "fixture", "feed_fixture_sha256": feed,
				"feed_fixture_file": "feed", "receipts": receipts},
		}
		decl := put(t, filepath.Join(dir, "ctx.json"), ctx)
		bundle, err := os.MkdirTemp(dir, "capture-")
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		args := []string{"run", "--target", repo, "--out", bundle, "--offline", "--no-input", "--no-cache", "--remediation-facts", "--comparison-context", decl}
		if code := audit.Run(args, audit.Env{}, &out, &out); code != 0 && code != 2 {
			t.Fatalf("audit exit %d: %s", code, out.String())
		}
		r, err := inventory(repo, rev, bundle)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	return commit, capture
}

// yarnAdmitted fails unless intake admits the journey project: its evidence carries no Yarn
// hold reason, read through the CLI's inspect with the repository; without it, the project is
// held with yarn_line_unconfirmed (Audit 22 D-11).
func yarnAdmitted(t *testing.T, repo, file string, request intake.Request) {
	t.Helper()
	for _, args := range [][]string{{"inspect", "--require-recommendations", put(t, file, request), repo}, {"inspect", put(t, file, request)}} {
		var out, diag bytes.Buffer
		code := Run(args, nil, &out, &diag)
		var r intake.Result
		if err := json.Unmarshal(out.Bytes(), &r); err != nil {
			t.Fatalf("%v: exit %d: %v: %s", args, code, err, diag.String())
		}
		// --require-recommendations exits 0 exactly when recommendations are available. The
		// recorded journey evidence is partial (offline, no package metadata), so the admitted
		// call exits 2 too, for the assessment's own reasons only, which the loop below checks.
		if want := map[bool]int{true: 0, false: 2}[r.RecommendationsAvailable]; len(args) == 4 && code != want || code != 0 && code != 2 {
			t.Fatalf("%v: exit %d, want %d: %s", args, code, want, diag.String())
		}
		for _, c := range r.Coverage {
			evidence := c.RecommendationEvidence
			held := slices.ContainsFunc(evidence.Reasons, func(reason string) bool { return strings.HasPrefix(reason, "yarn_") })
			if !c.Qualified || c.ProjectID != "yarn:." || held != (len(args) == 2) ||
				held && !slices.Equal(evidence.Reasons[:2], []string{"yarn_commands_unverified", "yarn_line_unconfirmed"}) {
				t.Errorf("%v: %s coverage %+v", args[:len(args)-1], c.Scope, c)
			}
		}
	}
}

// AC15 of Audit 22 (#397): on the journey fixture of each line, a refresh of zz-child (Yarn 4's
// command; Yarn 1's entry-delete procedure) and an install of zz-tool from ~1.0.0 to ^1.1.0 each
// run the whole signed journey. The baseline has one affected copy; inspect admits the project;
// a plan whose paths are yarn.lock (and package.json for the install) is proposed, reviewed,
// dispatched and observed; the trial commit holds the after lockfile the harness recorded; verify
// accepts the fresh capture; finish succeeds with the original keys cleared.
func TestSignedYarnJourney(t *testing.T) {
	for _, tc := range []struct {
		name, record, flagged, route string
		line                         int
		paths                        []string
	}{
		{"Yarn 4 refresh", "journey-refresh", "zz-child", "refresh", 4, []string{"yarn.lock"}},
		{"Yarn 1 refresh by the procedure", "journey-refresh-entry-delete", "zz-child", "refresh", 1, []string{"yarn.lock"}},
		{"Yarn 1 install", "journey-install", "zz-tool", "minor", 1, []string{"package.json", "yarn.lock"}},
		{"Yarn 4 install", "journey-install", "zz-tool", "minor", 4, []string{"package.json", "yarn.lock"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			record := yarnJourneyCase(t, tc.line, tc.record)
			fixed := map[string]string{"zz-child": "1.0.1", "zz-tool": "1.1.0"}[tc.flagged]
			lines := filepath.Join(yarnJourneyDir, "journey", fmt.Sprint(tc.line))
			manifest := get(t, filepath.Join(yarnJourneyDir, "journey", "package.json"))
			beforeLock, afterLock := get(t, filepath.Join(lines, "yarn.lock")), get(t, filepath.Join(lines, tc.record, "yarn.lock"))
			afterManifest := manifest
			for _, d := range record.ManifestDelta {
				from, to := fmt.Sprintf("%q: %q", d.Name, d.From), fmt.Sprintf("%q: %q", d.Name, d.To)
				if d.File != "package.json" || bytes.Count(afterManifest, []byte(from)) != 1 {
					t.Fatalf("manifest delta %+v does not apply", d)
				}
				afterManifest = bytes.Replace(afterManifest, []byte(from), []byte(to), 1)
			}
			dir, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			repo := filepath.Join(dir, "project")
			if err := os.Mkdir(repo, 0700); err != nil {
				t.Fatal(err)
			}
			commit, capture := yarnJourneyFixture(t, dir, repo)
			commit(map[string][]byte{"package.json": manifest, "yarn.lock": beforeLock})
			before := capture(yarnJourneyOSV(t, beforeLock, tc.flagged, fixed), 1)
			if digest := string(get(t, filepath.Join(before.Bundles[0].Directory, "digest.md"))); !strings.Contains(digest, fmt.Sprintf(" Commands: Yarn %d.", tc.line)) {
				t.Fatalf("digest.md does not name Yarn %d", tc.line)
			}
			yarnAdmitted(t, repo, filepath.Join(dir, "request.json"), before)
			findings, err := qualify(repo, before, before.Revision)
			if err != nil || len(findings.Keys) != 1 {
				t.Fatal(err, findings.Reasons, findings.Keys)
			}
			id := findings.Keys[0]
			if a := findings.Associations[0]; a.Name != tc.flagged || a.Version != "1.0.0" {
				t.Fatalf("association %+v", a)
			}
			afterRevision := commit(map[string][]byte{"package.json": afterManifest, "yarn.lock": afterLock})
			committed := exec.Command("/usr/bin/git", "show", afterRevision+":yarn.lock")
			committed.Dir = repo
			if data, err := committed.Output(); err != nil || !bytes.Equal(data, afterLock) {
				t.Fatalf("the trial commit does not hold the recorded after lockfile: %v", err)
			}
			after := capture(yarnJourneyOSV(t, afterLock, tc.flagged, fixed), 0)
			yarnJourney(t, dir, repo, tc.route, tc.paths, record.Target, id, findings.Keys, before, after, func() intake.Request {
				return capture(yarnJourneyOSV(t, afterLock, tc.flagged, fixed), 0)
			})
		})
	}
}

// yarnJourneyStore makes the private artifact store and a function that retains a value in it.
func yarnJourneyStore(t *testing.T, dir string) (string, func(any) string) {
	t.Helper()
	store := filepath.Join(dir, "artifacts")
	if err := os.Mkdir(store, 0700); err != nil {
		t.Fatal(err)
	}
	return store, func(v any) string {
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
}

// yarnJourney runs the signed journey of one plan from init to finish, as TestSignedAuditJourney
// does for npm, and checks that finish clears the original keys at the trial commit.
func yarnJourney(t *testing.T, dir, repo, route string, paths []string, version, id string, keys []string, before, after intake.Request, integrate func() intake.Request) {
	t.Helper()
	store, keep := yarnJourneyStore(t, dir)
	if version == "" {
		version = "1.0.1"
	}
	sum := keep("synthetic environment")
	c := config{Artifacts: store, Feed: comparison.Context{FeedFixture: "fixture", FeedFixtureSHA256: pin(t, filepath.Join(dir, "feed"))}, Repository: repo, Environment: sum,
		Policy: keep("root dependency files only"), Approval: "all", ReviewLimit: 2, Keys: map[string]string{}, Paths: map[string][]string{id: paths}, Baseline: before}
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
	run, file := filepath.Join(dir, "run"), filepath.Join(dir, "input")
	var initial, diagnostic bytes.Buffer
	if journeyCommand([]string{"init", run, put(t, file, c)}, "", &initial, &diagnostic) != 0 {
		t.Fatal(diagnostic.String())
	}
	var j control.Journal
	if err := json.Unmarshal(initial.Bytes(), &j); err != nil {
		t.Fatal(err)
	}
	head := j.Head
	advance := func(role, cmd string, v any) *control.State {
		t.Helper()
		var output, diag bytes.Buffer
		if journeyCommand([]string{cmd, run, head, put(t, file, v)}, seeds[role], &output, &diag) != 0 {
			t.Fatalf("%s %s: %s", role, cmd, diag.String())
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
	p := control.Plan{Spec: "Apply the confirmed Yarn change and retain lookup behavior.", Route: route, Paths: paths, Checks: contract,
		Trials: []control.Trial{{Base: before.Revision, Commit: after.Revision, Resolver: sum, Runtime: sum, Version: version, Outcome: "pass", Option: "minimum"}}}
	p.Trials[0].Evidence = keep(struct {
		control.Trial
		Exit int
		Log  string
	}{p.Trials[0], 0, keep("the recorded lockfile of the Yarn harness")})
	action := control.Action{Kind: "propose", IDs: keys, Plan: &p}
	s := advance("lead", "act", action)
	action.Plan, action.Subject, action.Reason = nil, s.Items[id].Subject, "Exact trial reviewed"
	for _, step := range []struct{ role, kind string }{{"reviewer", "review"}, {"lead", "dispatch"}, {"verifier", "observe"}} {
		action.Kind = step.kind
		advance(step.role, "act", action)
	}
	measure := func(sha, journalHead, capture string) control.Run {
		exit := 0
		r := control.Run{JournalHead: journalHead, Capture: capture, Commit: sha, Harness: contract.Harness, Runner: contract.Runner, Setup: keep("setup passed"),
			Teardown: keep("teardown passed"), Exit: &exit, Executed: 2, Actual: map[string]string{"known": "found", "unknown": "missing"},
			Control: map[string]string{"known": "missing", "unknown": "found"}}
		r.Log = keep(r)
		return r
	}
	b, a, err := comparison.Discover(before.Bundles[0].Directory, after.Bundles[0].Directory)
	if err != nil {
		t.Fatal(err)
	}
	e := evidence{Kind: "verify", IDs: keys, Subject: action.Subject, Environment: sum, Candidate: after, BeforeID: b, AfterID: a,
		Behavior: map[string]control.Pair{id: {Baseline: measure(before.Revision, "", ""), Candidate: measure(after.Revision, "", "")}}}
	if s = advance("verifier", "check", e); s.Complete || s.Items[id].Next != "verified" {
		t.Fatalf("verify left %+v", s.Items[id])
	}
	integrated := integrate()
	if _, e.AfterID, err = comparison.Discover(before.Bundles[0].Directory, integrated.Bundles[0].Directory); err != nil {
		t.Fatal(err)
	}
	pinned := integrated.Bundles[0].ManifestSHA256
	e.Kind, e.Subject, e.Candidate = "finish", "", integrated
	e.Behavior[id] = control.Pair{Baseline: measure(before.Revision, head, pinned), Candidate: measure(after.Revision, head, pinned)}
	s = advance("verifier", "check", e)
	if !s.Complete || s.Final.Commit != after.Revision || !slices.Equal(s.Final.Cleared, keys) {
		t.Fatalf("finish: complete %t, final %+v", s.Complete, s.Final)
	}
}
