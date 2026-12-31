package intake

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

	audit "github.com/zazzcode/zazzles/audit/cli"
	"github.com/zazzcode/zazzles/internal/testprogram"
)

func TestInspectSavedPair(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "fixture")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	fixtureGit(t, repo, "init", "-q")
	before := fixtureRequest(t, base, repo, "1.0.0", true, false)
	after := fixtureRequest(t, base, repo, "1.1.0", false, false)
	first, err := Inspect(before)
	if err != nil || !first.Qualified || len(first.Keys) != 2 {
		t.Fatalf("before: qualified=%t, keys=%v, reasons=%v, error=%v", first.Qualified, first.Keys, first.Reasons, err)
	}
	if !strings.HasPrefix(first.Keys[0], "copy|npm:.|c-") || !strings.HasSuffix(first.Keys[0], "|GHSA-2345-2345-2345") {
		t.Fatalf("copy/advisory key = %q", first.Keys[0])
	}
	if len(first.Coverage) != 4 || !slices.ContainsFunc(first.Coverage, func(c Coverage) bool {
		return c.ProjectID == "npm:." && c.Scope == "production" && c.Qualified
	}) {
		t.Fatalf("combined coverage %+v", first.Coverage)
	}
	last, err := Inspect(after)
	if err != nil || !last.Qualified || len(last.Keys) != 0 {
		t.Fatalf("after: qualified=%t, keys=%v, reasons=%v, error=%v", last.Qualified, last.Keys, last.Reasons, err)
	}
	for _, tc := range []struct {
		name string
		edit func(*Request)
		want string
	}{
		{"missing production", func(r *Request) { r.Bundles = r.Bundles[:1] }, "missing production"},
		{"duplicate production", func(r *Request) { r.Bundles = append(r.Bundles, r.Bundles[1]) }, "duplicate production"},
		{"wrong lock keeps peer", func(r *Request) { r.Projects[0].ExpectedLockSHA256 = strings.Repeat("0", 64) }, "lock"},
		{"missing project", func(r *Request) {
			r.Projects[0] = Project{ID: "npm:missing", Dir: "missing", Ecosystem: "npm", Members: []string{"."}, ExpectedLockSHA256: r.Projects[0].ExpectedLockSHA256}
		}, "project missing"},
		{"unexpected member", func(r *Request) { r.Projects[0].Members = append(slices.Clone(r.Projects[0].Members), "ghost") }, "members"},
		{"wrong revision", func(r *Request) { r.Revision = strings.Repeat("0", len(r.Revision)) }, "revision"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := before
			request.Projects = slices.Clone(before.Projects)
			request.Bundles = slices.Clone(before.Bundles)
			tc.edit(&request)
			got, err := Inspect(request)
			if err != nil || got.Qualified || !strings.Contains(strings.Join(got.Reasons, "\n"), tc.want) {
				t.Fatalf("result: %+v, error=%v; missing reason %q", got, err, tc.want)
			}
			if tc.name == "wrong lock keeps peer" && !slices.ContainsFunc(got.Coverage, func(c Coverage) bool {
				return c.ProjectID == "npm:apps/peer" && c.Scope == "all" && c.Qualified
			}) {
				t.Fatalf("independent peer lost: %+v", got.Coverage)
			}
		})
	}
	t.Run("different combined production capture", func(t *testing.T) {
		mirror := t.TempDir()
		if err := os.CopyFS(mirror, os.DirFS(before.Bundles[0].Directory)); err != nil {
			t.Fatal(err)
		}
		request := before
		request.Bundles = slices.Clone(before.Bundles)
		request.Bundles[1].Directory = mirror
		matched, err := Inspect(request)
		if err != nil || !matched.Qualified {
			t.Fatalf("identical pins at a second path did not qualify: %v, %v", matched.Reasons, err)
		}
		name := filepath.Join(mirror, manifestPath)
		edited := append(fixtureFile(t, name), '\n')
		if err := os.WriteFile(name, edited, 0600); err != nil {
			t.Fatal(err)
		}
		request.Bundles[1].ManifestSHA256 = digest(edited)
		mismatched, err := Inspect(request)
		if err != nil || mismatched.Qualified || !strings.Contains(strings.Join(mismatched.Reasons, " "), "combined production capture differs") {
			t.Fatalf("different combined manifest pins qualified: %t, %v, %v", mismatched.Qualified, mismatched.Reasons, err)
		}
	})
	t.Run("unknown manifest schema", func(t *testing.T) {
		name := filepath.Join(after.Bundles[0].Directory, manifestPath)
		original := fixtureFile(t, name)
		edited := bytes.Replace(original, []byte("zazzles.audit.run/v1"), []byte("zazzles.audit.run/v9"), 1)
		if bytes.Equal(original, edited) {
			t.Fatal("fixture lacks manifest schema")
		}
		if err := os.WriteFile(name, edited, 0600); err != nil {
			t.Fatal(err)
		}
		request := after
		request.Bundles = slices.Clone(after.Bundles)
		for i := range request.Bundles {
			request.Bundles[i].ManifestSHA256 = digest(edited)
		}
		got, err := Inspect(request)
		if err != nil || got.Qualified || !strings.Contains(strings.Join(got.Reasons, " "), "unsupported Audit run manifest schema") {
			t.Fatalf("qualified=%t, reasons=%v, error=%v", got.Qualified, got.Reasons, err)
		}
	})

}

func TestFailedNativeReportPreservesPeer(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "fixture")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	fixtureGit(t, repo, "init", "-q")
	request := fixtureRequest(t, base, repo, "1.0.0", true, true)
	got, err := Inspect(request)
	if err != nil || got.Qualified || len(got.Keys) != 1 {
		t.Fatalf("qualified=%t, keys=%v, reasons=%v, error=%v", got.Qualified, got.Keys, got.Reasons, err)
	}
	if len(got.Coverage) != 4 || !slices.ContainsFunc(got.Coverage, func(c Coverage) bool {
		return c.ProjectID == "npm:apps/peer" && c.Scope == "production" && !c.Qualified &&
			strings.Contains(strings.Join(c.Reasons, " "), "code 12")
	}) || !slices.ContainsFunc(got.Coverage, func(c Coverage) bool {
		return c.ProjectID == "npm:." && c.Scope == "production" && c.Qualified
	}) {
		t.Fatalf("unexpected coverage: %+v", got.Coverage)
	}
	if fixtureGit(t, repo, "rev-parse", "HEAD") != request.Revision || fixtureGit(t, repo, "status", "--porcelain") != "" {
		t.Fatal("inspection modified the fixture checkout")
	}
}

func fixtureRequest(t *testing.T, base, repo, version string, affected, failPeer bool) Request {
	t.Helper()
	for _, project := range []struct{ path, name string }{{".", "fixture"}, {"apps/peer", "peer"}} {
		dir := filepath.Join(repo, project.path)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		manifest := fmt.Sprintf(`{"name":%q,"version":"1.0.0","dependencies":{"fixture-leaf":%q}}`, project.name, version)
		lock := fmt.Sprintf(`{"name":%q,"lockfileVersion":3,"packages":{"":%s,"node_modules/fixture-leaf":{"name":"fixture-leaf","version":%q,"resolved":"https://registry.npmjs.org/fixture-leaf/-/fixture-leaf-%s.tgz"}}}`, project.name, manifest, version, version)
		for name, contents := range map[string]string{"package.json": manifest, "package-lock.json": lock} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	fixtureGit(t, repo, "add", "package.json", "package-lock.json", "apps")
	fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", version)
	revision := fixtureGit(t, repo, "rev-parse", "HEAD")
	tree, projects, err := Inventory(repo, revision)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(base, "saved-"+version)
	report := `{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"total":0}}}`
	if affected {
		report = `{"auditReportVersion":2,"vulnerabilities":{"fixture-leaf":{"name":"fixture-leaf","isDirect":true,"severity":"high","range":"<1.1.0","nodes":["node_modules/fixture-leaf"],"fixAvailable":true,"via":[{"source":101,"name":"fixture-leaf","title":"Synthetic test advisory","url":"https://github.com/advisories/GHSA-2345-2345-2345","severity":"high","range":"<1.1.0"}]}},"metadata":{"vulnerabilities":{"high":1,"total":1}}}`
	}
	exit := 0
	if affected {
		exit = 1
	}
	failure := ""
	if failPeer {
		failure = `case "$PWD:$*" in */apps/peer:audit\ --json*) printf '{}\n'; exit 12 ;; esac`
	}
	fakeNPM(t, report, exit, failure)
	wantExit := 0
	if failPeer {
		wantExit = 3
	}
	all := auditCapture(t, repo, out, wantExit)
	prod := all
	prod.Scope = "production"
	return Request{Revision: revision, Tree: tree, Projects: projects, Bundles: []Bundle{all, prod}}
}

// fakeNPM puts on PATH an npm that answers both audit passes with report and exit, after the
// shell case failure.
func fakeNPM(t *testing.T, report string, exit int, failure string) {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "bin")
	if err := os.Mkdir(bin, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "npm-cli.js"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	script := fmt.Sprintf(`#!/bin/sh
%s
case "$*" in
  '--version') printf '11.7.0\n' ;;
  'audit --help') printf 'usage: audit --json --include --omit\n' ;;
  'audit --json --include=dev'|'audit --json --omit=dev')
    printf '%%s\n' '%s'
    exit %d ;;
  *) exit 98 ;;
esac
`, failure, report, exit)
	testprogram.Write(t, filepath.Join(bin, "npm"), []byte(script))
	t.Setenv("PATH", bin)
}

// auditCapture runs Audit offline on repo into out and returns the all-scope bundle pins.
func auditCapture(t *testing.T, repo, out string, wantExit int, extra ...string) Bundle {
	t.Helper()
	var stdout, stderr bytes.Buffer
	args := append([]string{"run", "--target", repo, "--out", out, "--no-cache", "--offline", "--usage-scan=off"}, extra...)
	env := audit.Env{Now: func() time.Time { return time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC) }}
	if code := audit.Run(args, env, &stdout, &stderr); code != wantExit {
		t.Fatalf("Audit run exited %d: %s\n%s", code, stdout.String(), stderr.String())
	}
	manifest := fixtureFile(t, filepath.Join(out, "raw", "run.json"))
	findings := fixtureFile(t, filepath.Join(out, "findings.json"))
	return Bundle{Scope: "all", Directory: out, ManifestSHA256: digest(manifest), FindingsSHA256: digest(findings)}
}

func TestAuditCaptureUsesFixedClock(t *testing.T) {
	request := eolNodeRequest(t, "")
	var saved findings
	file := filepath.Join(request.Bundles[0].Directory, findingsPath)
	if err := json.Unmarshal(fixtureFile(t, file), &saved); err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	if !saved.GeneratedAt.Equal(want) {
		t.Fatalf("findings.generated_at = %s, want fixture time %s", saved.GeneratedAt, want)
	}
}

func fixtureGit(t *testing.T, repo string, args ...string) string {
	t.Helper()
	cmd := exec.Command("/usr/bin/git", args...)
	cmd.Dir = repo
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(output))
}

func fixtureFile(t *testing.T, file string) []byte {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestProductionReportCannotIntroduceAssociationOutsideAllScope(t *testing.T) {
	const projectID, key = "npm:.", "copy|npm:.|c-aaaa|GHSA-2345-2345-2345"
	revision := strings.Repeat("1", 40)
	sum := strings.Repeat("2", 64)
	project := Project{ID: projectID, Dir: ".", Ecosystem: "npm", Members: []string{"."}, ExpectedLockSHA256: sum}
	input := evidence{Scope: "prod", Path: "raw/projects/1/npm-prod.json", SHA256: sum}
	lock := evidence{Scope: "lockfile", Path: "raw/projects/1/package-lock.json", SHA256: sum}
	report := &projectReport{
		Dir: ".", Ecosystem: "npm", Workspaces: []string{"."}, Status: "audited",
		Lockfile: &evidence{Path: "package-lock.json", SHA256: sum}, Inputs: []evidence{input},
		Libraries: []json.RawMessage{json.RawMessage(`{"name":"leaf","version":"1","advisories":[{"id":"GHSA-2345-2345-2345","ids":["GHSA-2345-2345-2345"]}]}`)},
	}
	report.Tool.Name, report.Tool.Version = "npm", "12.2.0"
	ok := 0
	saved := &capture{
		manifest: manifest{Revision: revision, Scope: "prod"},
		findings: findings{Revision: revision, Scope: "prod"},
		projects: map[string]*projectRun{projectID: {Project: *report, Outcome: "audited", Lock: &lock, Passes: []detector{{Scope: "prod", Exit: &ok, Input: input}}}},
		reports:  map[string]*projectReport{projectID: report},
		copies: map[string]*projectCopies{projectID: {Status: "computed", Complete: true,
			Copies: []auditCopy{{ID: "c-aaaa", Name: "leaf", Version: "1", Location: "node_modules/leaf", Status: "affected", AdvisoryIDs: []string{"GHSA-2345-2345-2345"}}}}},
	}
	projects := map[string]Project{projectID: project}
	var missing Result
	missing.addScope(revision, "production", projects, saved, nil)
	if len(missing.Coverage) != 1 || missing.Coverage[0].Qualified || !strings.Contains(strings.Join(missing.Reasons, " "), key) {
		t.Fatalf("production-only key was discarded: %+v", missing)
	}
	good := Result{Associations: []Association{{Key: key}}}
	good.addScope(revision, "production", projects, saved, nil)
	if len(good.Coverage) != 1 || !good.Coverage[0].Qualified {
		t.Fatalf("production subset was held: %+v", good)
	}
}
