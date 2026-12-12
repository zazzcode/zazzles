package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	audit "github.com/zazzcode/zazzles/audit/cli"
)

func TestReadOnlyPythonCoverage(t *testing.T) {
	root := t.TempDir()
	repo, bin := filepath.Join(root, "repo"), filepath.Join(root, "bin")
	for _, dir := range []string{filepath.Join(repo, "requirements"), filepath.Join(repo, "locked"), filepath.Join(repo, "pins"), filepath.Join(repo, "independent"), bin} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", root)
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	git := func(t *testing.T, args ...string) string {
		t.Helper()
		cmd := exec.Command("/usr/bin/git", args...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(t, "init", "-q")
	git(t, "config", "user.name", "Coverage Fixture")
	git(t, "config", "user.email", "coverage@example.invalid")
	pinned := put(t, filepath.Join(repo, "requirements.txt"), []byte("# Keep raw bytes distinct from the detector input.\n-r requirements/common.in\n-c pins/constraints.txt\n-r independent/requirements.txt\n"))
	secondRoot := put(t, filepath.Join(repo, "requirements-prod.txt"), []byte("-r requirements/common.in\n-c pins/constraints.txt\n"))
	constraint := put(t, filepath.Join(repo, "pins", "constraints.txt"), []byte("# Shared constraint\nsample==1.0\n"))
	put(t, filepath.Join(repo, "pins", ".python-version"), []byte("3.12\n"))
	independent := put(t, filepath.Join(repo, "independent", "requirements.txt"), []byte("# Independent root also included by the parent\nsample==1.0\n"))
	sibling := put(t, filepath.Join(repo, "independent", "requirements-prod.txt"), []byte("sample==1.0\n"))
	put(t, filepath.Join(repo, "independent", "requirements-dev.txt"), []byte("sample==1.0\n"))
	common := put(t, filepath.Join(repo, "requirements", "common.in"), []byte("# Shared requirement\nsample==1.0\n"))
	put(t, filepath.Join(repo, "requirements", "dev.in"), []byte("dev-package>=2\n"))
	put(t, filepath.Join(repo, "requirements-test.txt"), []byte("test-package==2\n"))
	put(t, filepath.Join(repo, "pyproject.toml"), []byte("[tool.ruff]\nline-length = 100\n"))
	lock := put(t, filepath.Join(repo, "locked", "uv.lock"), []byte(`version = 1

[[package]]
name = "locked-dev-package"
version = "2.0"
`))
	put(t, filepath.Join(repo, "locked", "requirements.txt"), []byte("sample==1.0\n"))
	put(t, filepath.Join(repo, "locked", "pyproject.toml"), []byte("[dependency-groups]\ndev = [\"locked-dev-package\"]\n"))
	scannerConfig := put(t, filepath.Join(repo, "locked", "osv-scanner.toml"), []byte("# committed scanner settings\n"))
	git(t, "add", ".")
	git(t, "commit", "-qm", "Python inputs")
	revision := git(t, "rev-parse", "HEAD")
	pinSHA256 := pin(t, pinned)

	stub := put(t, filepath.Join(bin, "pip-audit"), []byte(`#!/bin/sh
case "$1" in
  --version) printf 'pip-audit 2.10.1\n' ;;
  --help) printf '%s\n' '--requirement --no-deps --disable-pip --format --progress-spinner' ;;
  --requirement)
    case "$PWD" in
      */independent) if [ -f ../fail-independent ]; then exit 42; fi ;;
    esac
    IFS= read -r package < "$2"
    if [ "$package" = "test-package==2" ]; then exit 42; fi
    if [ "$package" = "generated==9.0" ]; then
      printf '%s\n' '{"dependencies":[{"name":"generated","version":"9.0","vulns":[{"id":"PYSEC-2000-2","fix_versions":[]}]}],"fixes":[]}'
      exit 1
    fi
    printf '%s\n' '{"dependencies":[{"name":"sample","version":"1.0","vulns":[{"id":"PYSEC-2000-1","fix_versions":[]}]}],"fixes":[]}'
    exit 1 ;;
  *) exit 79 ;;
esac
`))
	osv := put(t, filepath.Join(bin, "osv-scanner"), []byte(`#!/bin/sh
case "$*" in
  --version) printf 'osv-scanner version: 2.3.3\n' ;;
  'scan source --help') printf '%s\n' '--lockfile --format --no-resolve' ;;
  'scan source --lockfile '*) printf '%s\n' '{"results":[]}' ;;
  *) exit 79 ;;
esac
`))
	for _, tool := range []string{stub, osv} {
		if err := os.Chmod(tool, 0700); err != nil {
			t.Fatal(err)
		}
	}
	capture := func(t *testing.T, scope string, expectedCode int, options ...string) string {
		t.Helper()
		bundle := t.TempDir()
		var out bytes.Buffer
		args := []string{"run", "--target", repo, "--out", bundle, "--scope", scope, "--offline", "--no-input", "--no-cache"}
		if code := audit.Run(append(args, options...), audit.Env{}, &out, &out); code != expectedCode {
			t.Fatalf("Audit scope %s exited %d, want %d: %s", scope, code, expectedCode, out.String())
		}
		return bundle
	}
	type input struct {
		Path      string   `json:"path"`
		ProjectID string   `json:"project_id"`
		SHA256    string   `json:"sha256"`
		Status    string   `json:"status"`
		Reasons   []string `json:"reasons"`
	}
	type build struct {
		AuditVersion string `json:"audit_version"`
		VCSRevision  string `json:"vcs_revision,omitempty"`
		VCSModified  *bool  `json:"vcs_modified,omitempty"`
	}
	type rawSource struct {
		Path   string `json:"path"`
		SHA256 string `json:"sha256"`
	}
	type pass struct {
		Source         string          `json:"source"`
		SnapshotSHA256 string          `json:"snapshot_sha256"`
		SourcesBound   bool            `json:"sources_bound"`
		RawSources     json.RawMessage `json:"raw_sources"`
	}
	type diagnostic struct {
		AuditBuild *build  `json:"audit_build"`
		Revision   string  `json:"revision"`
		Tree       string  `json:"tree"`
		Scope      string  `json:"scope"`
		Manifest   string  `json:"manifest_sha256"`
		Findings   string  `json:"findings_sha256"`
		Qualified  *bool   `json:"qualified"`
		Complete   *bool   `json:"complete"`
		Inputs     []input `json:"inputs"`
		Projects   []struct {
			Passes []pass `json:"passes"`
		} `json:"projects"`
	}
	passFor := func(t *testing.T, doc diagnostic, source string) pass {
		t.Helper()
		for _, project := range doc.Projects {
			for _, p := range project.Passes {
				if p.Source == source {
					return p
				}
			}
		}
		t.Fatalf("coverage is missing the pass for %s", source)
		return pass{}
	}
	checkSources := func(t *testing.T, p pass, want ...rawSource) {
		t.Helper()
		if len(want) == 0 {
			if p.RawSources != nil {
				t.Errorf("%s: raw_sources must be omitted, got %s", p.Source, p.RawSources)
			}
			return
		}
		var got []rawSource
		if p.RawSources != nil {
			if err := json.Unmarshal(p.RawSources, &got); err != nil {
				t.Fatal(err)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: raw_sources = %v, want %v", p.Source, got, want)
		}
	}
	check := func(t *testing.T, rev, bundle string, expectedCode int) (diagnostic, string) {
		t.Helper()
		var out, diag bytes.Buffer
		if code := journeyCommand([]string{"coverage", repo, rev, bundle}, "", &out, &diag); code != expectedCode {
			t.Fatalf("coverage exited %d, want %d: %s%s", code, expectedCode, out.String(), diag.String())
		}
		var doc diagnostic
		if expectedCode == 0 {
			if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
				t.Fatal(err)
			}
		} else if out.Len() != 0 {
			t.Fatalf("rejected coverage emitted JSON: %s", out.String())
		}
		return doc, out.String() + diag.String()
	}
	checkStrict := func(t *testing.T, rev, bundle, expectedJSON string) {
		t.Helper()
		var strict, log bytes.Buffer
		if code := journeyCommand([]string{"coverage", "--require-recommendations", repo, rev, bundle}, "", &strict, &log); code != 2 || strict.String() != expectedJSON {
			t.Fatalf("expected held evidence with unchanged JSON, got exit %d: %s", code, log.String())
		}
	}
	all, prod := capture(t, "all", 3), capture(t, "prod", 0)
	for _, tc := range []struct{ scope, bundle, argument string }{
		{"all", all, all},
		{"prod", prod, filepath.Join(prod, "raw")},
	} {
		t.Run(tc.scope, func(t *testing.T) {
			doc, output := check(t, revision, tc.argument, 0)
			checkStrict(t, revision, tc.argument, output)
			included := rawSource{"requirements/common.in", pin(t, common)}
			constrained := rawSource{"pins/constraints.txt", pin(t, constraint)}
			shared := rawSource{"independent/requirements.txt", pin(t, independent)}
			checkSources(t, passFor(t, doc, "requirements.txt"), rawSource{"requirements.txt", pinSHA256}, included, constrained, shared)
			checkSources(t, passFor(t, doc, "requirements-prod.txt"), rawSource{"requirements-prod.txt", pin(t, secondRoot)}, included, constrained)
			checkSources(t, passFor(t, doc, shared.Path), shared)
			lockPass := passFor(t, doc, "locked/uv.lock")
			lockSHA256 := pin(t, lock)
			checkSources(t, lockPass, rawSource{"locked/osv-scanner.toml", pin(t, scannerConfig)}, rawSource{lockPass.Source, lockSHA256})
			if lockPass.SnapshotSHA256 != lockSHA256 || !lockPass.SourcesBound {
				t.Errorf("OSV lock snapshot was not bound to the raw lock bytes: %+v", lockPass)
			}
			if !strings.Contains(output, `"recommendation_evidence":{"status":"missing"`) || !strings.Contains(output, `"recommendations_available":false`) {
				t.Fatal("recommendation gap absent from installed coverage")
			}
			if doc.Qualified == nil || *doc.Qualified || doc.Complete == nil || *doc.Complete ||
				doc.Revision != revision || doc.Tree != git(t, "rev-parse", "HEAD^{tree}") || doc.Scope != tc.scope ||
				doc.Manifest != pin(t, filepath.Join(tc.bundle, "raw", "run.json")) || doc.Findings != pin(t, filepath.Join(tc.bundle, "findings.json")) ||
				!strings.Contains(output, "PYSEC-2000-1") || !strings.Contains(output, "installed") {
				t.Fatalf("diagnosis lacks identity, explicit holds or a positive finding: %s", output)
			}
			byPath := make(map[string]input)
			for _, entry := range doc.Inputs {
				byPath[entry.Path] = entry
			}
			if got := byPath["requirements.txt"]; got.SHA256 != pinSHA256 || got.Status != "bound" {
				t.Fatalf("committed source bytes were not bound: %+v", got)
			}
			if got := byPath["requirements/common.in"]; got.SHA256 == "" || got.Status != "bound" {
				t.Fatalf("included requirements were not bound: %+v", got)
			}
			if got := byPath["pins/constraints.txt"]; got.SHA256 != pin(t, constraint) || got.Status != "bound" || got.ProjectID != "python:." || strings.Contains(output, "python:pins") {
				t.Fatalf("nested constraint was mistaken for an independent project: %+v", got)
			}
			if got := byPath["pyproject.toml"]; got.SHA256 == "" || got.Status != "held" {
				t.Fatalf("unbound Python metadata disappeared: %+v", got)
			}
			if got := byPath["requirements/dev.in"]; got.SHA256 == "" || got.Status != "held" || len(got.Reasons) == 0 {
				t.Fatalf("unverified development input disappeared: %+v", got)
			}
			if got := byPath["locked/uv.lock"]; got.SHA256 != pin(t, lock) || got.Status != "bound" {
				t.Fatalf("committed TOML lock was not bound: %+v", got)
			}
			if got := byPath["locked/requirements.txt"]; got.Status != "held" || !strings.Contains(output, "without identifying the deployed groups") {
				t.Fatalf("lock precedence or deployed group hold disappeared: %s", output)
			}
			if tc.scope == "all" {
				checkSources(t, passFor(t, doc, "requirements/dev.in"))
				failed := passFor(t, doc, "requirements-test.txt")
				checkSources(t, failed, rawSource{failed.Source, pin(t, filepath.Join(repo, failed.Source))})
				if !strings.Contains(output, "requirements not pinned") || !strings.Contains(output, "code 42") {
					t.Fatalf("detector and unpinned-input failures disappeared: %s", output)
				}
			}
		})
	}
	t.Run("recommendation recovery checks all expected sources", func(t *testing.T) {
		if err := os.Rename(sibling, sibling+".absent"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Rename(sibling+".absent", sibling); err != nil {
				t.Error(err)
			}
		})
		for _, tc := range []struct{ bundle, independent string }{
			{prod, "enrich_copy"}, // development inputs omitted by design
			{capture(t, "all", 3), "recapture"},
			{capture(t, "prod", 0), "recapture"},
		} {
			var out, log bytes.Buffer
			if code := journeyCommand([]string{"coverage", "--require-recommendations", repo, revision, tc.bundle}, "", &out, &log); code != 2 {
				t.Fatalf("expected a recommendation hold, got %d: %s", code, log.String())
			}
			var got struct {
				Projects []struct {
					ID       string
					Evidence struct{ Recovery string } `json:"recommendation_evidence"`
				}
			}
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			recovery := map[string]string{}
			for _, project := range got.Projects {
				recovery[project.ID] = project.Evidence.Recovery
			}
			if recovery["python:independent"] != tc.independent || recovery["python:locked"] != "recapture" {
				t.Errorf("want independent %s and recapture for missing pyproject declarations, got %v", tc.independent, recovery)
			}
		}
	})
	t.Run("stale recommendation declarations", func(t *testing.T) {
		file := filepath.Join(repo, "locked", "pyproject.toml")
		original := get(t, file)
		t.Cleanup(func() { put(t, file, original) })
		put(t, file, []byte("[project]\nrequires-python = '>=3.13'\n"))
		bundle := capture(t, "prod", 0, "--remediation-facts")
		var out, log bytes.Buffer
		if code := journeyCommand([]string{"coverage", "--require-recommendations", repo, revision, bundle}, "", &out, &log); code != 2 {
			t.Fatalf("expected an evidence hold, got %d: %s", code, log.String())
		}
		if !strings.Contains(out.String(), "sanitized Python declarations cannot be bound") {
			t.Fatalf("unverified Python declarations lack an explicit hold: %s", out.String())
		}
	})
	t.Run("recorded Audit build", func(t *testing.T) {
		clean, dirty := false, true
		for _, tc := range []struct {
			name string
			want *build
		}{
			{"clean dev build", &build{"dev", strings.Repeat("a", 40), &clean}},
			{"different dev build", &build{"dev", strings.Repeat("b", 40), &dirty}},
			{"unknown VCS state", &build{AuditVersion: "dev"}},
			{"legacy capture without build", nil},
		} {
			t.Run(tc.name, func(t *testing.T) {
				bundle := capture(t, "prod", 0)
				for _, file := range []string{filepath.Join(bundle, "raw", "run.json"), filepath.Join(bundle, "findings.json")} {
					var doc, run map[string]json.RawMessage
					if err := json.Unmarshal(get(t, file), &doc); err != nil {
						t.Fatal(err)
					}
					if tc.want == nil {
						delete(doc, "run")
					} else {
						if err := json.Unmarshal(doc["run"], &run); err != nil {
							t.Fatal(err)
						}
						encoded, err := json.Marshal(tc.want)
						if err != nil {
							t.Fatal(err)
						}
						run["build"] = encoded
						doc["run"], err = json.Marshal(run)
						if err != nil {
							t.Fatal(err)
						}
					}
					put(t, file, doc)
				}
				got, output := check(t, revision, bundle, 0)
				if !strings.Contains(output, "Audit executable identity is unverified") ||
					got.Qualified == nil || *got.Qualified || got.Complete == nil || *got.Complete {
					t.Errorf("recorded metadata lost the executable or qualification hold: %s", output)
				}
				b := got.AuditBuild
				if tc.want == nil {
					if b != nil || !strings.Contains(output, `"audit_build":null`) {
						t.Fatalf("legacy capture reported a build: %s", output)
					}
					return
				}
				if b == nil || b.AuditVersion != tc.want.AuditVersion || b.VCSRevision != tc.want.VCSRevision ||
					(b.VCSModified == nil) != (tc.want.VCSModified == nil) ||
					(b.VCSModified != nil && *b.VCSModified != *tc.want.VCSModified) {
					t.Fatalf("recorded build differs from the bundle: %s", output)
				}
				if tc.want.VCSModified == nil && !strings.Contains(output, `"vcs_modified":null`) {
					t.Fatalf("unknown modification state was not explicit: %s", output)
				}
			})
		}
	})
	t.Run("untracked observed pin stays held", func(t *testing.T) {
		const source = "requirements/generated.txt"
		generated := put(t, filepath.Join(repo, source), []byte("# Generated requirements\ngenerated==9.0\n"))
		t.Cleanup(func() {
			if err := os.Remove(generated); err != nil {
				t.Error(err)
			}
		})
		bundle := capture(t, "all", 3)
		originalSHA256 := pin(t, generated)
		doc, output := check(t, revision, bundle, 0)
		observed := passFor(t, doc, source)
		checkSources(t, observed, rawSource{source, originalSHA256})
		normalizedSHA256 := fmt.Sprintf("%x", sha256.Sum256([]byte("generated==9.0\n")))
		if observed.SourcesBound || observed.SnapshotSHA256 != normalizedSHA256 || observed.SnapshotSHA256 == originalSHA256 {
			t.Fatalf("expected a distinct normalized input and an unbound raw source: %+v", observed)
		}
		put(t, generated, []byte("generated==10.0\n"))
		if _, replayed := check(t, revision, bundle, 0); replayed != output {
			t.Fatal("changing the working file changed the saved coverage report")
		}
		checkStrict(t, revision, bundle, output)
		rawFile := coverageRawSourceFile(t, bundle, source)
		t.Run("altered raw source", func(t *testing.T) {
			put(t, rawFile, []byte("generated==8.0\n"))
			if _, rejected := check(t, revision, bundle, 1); !strings.Contains(rejected, "SHA-256 pin mismatch") {
				t.Fatalf("expected a raw evidence digest error, got %s", rejected)
			}
		})
		t.Run("missing raw source", func(t *testing.T) {
			if err := os.Remove(rawFile); err != nil {
				t.Fatal(err)
			}
			if _, rejected := check(t, revision, bundle, 1); !strings.Contains(rejected, "evidence file cannot be opened") {
				t.Fatalf("expected a missing raw evidence error, got %s", rejected)
			}
		})
		if doc.Revision != revision || doc.Qualified == nil || *doc.Qualified || doc.Complete == nil || *doc.Complete ||
			!strings.Contains(output, "PYSEC-2000-2") {
			t.Fatalf("untracked input lost the positive observation or qualification hold: %s", output)
		}
		for _, entry := range doc.Inputs {
			if entry.Path == source && entry.Status == "held" && entry.SHA256 == "" &&
				strings.Contains(strings.Join(entry.Reasons, " "), "matching revision labels cannot bind any observed bytes") {
				return
			}
		}
		t.Fatalf("untracked input lacks an explicit raw evidence hold: %s", output)
	})
	t.Run("included file also owns an independent failed project", func(t *testing.T) {
		marker := put(t, filepath.Join(repo, "fail-independent"), []byte{})
		t.Cleanup(func() {
			if err := os.Remove(marker); err != nil {
				t.Error(err)
			}
		})
		doc, output := check(t, revision, capture(t, "prod", 3), 0)
		for _, entry := range doc.Inputs {
			if entry.Path == "independent/requirements.txt" && entry.ProjectID == "python:independent" &&
				entry.Status == "held" && strings.Contains(strings.Join(entry.Reasons, " "), "code 42") {
				return
			}
		}
		t.Fatalf("a successful parent include hid the independent failure: %s", output)
	})
	t.Run("wrong revision", func(t *testing.T) {
		git(t, "commit", "--allow-empty", "-qm", "another revision")
		_, output := check(t, git(t, "rev-parse", "HEAD"), all, 1)
		if !strings.Contains(output, "revision") {
			t.Fatal(output)
		}
	})
	t.Run("tracked source differs", func(t *testing.T) {
		put(t, pinned, []byte("# Changed tracked file\nsample==1.0\n"))
		changedSHA256 := pin(t, pinned)
		bundle := capture(t, "prod", 0)
		doc, output := check(t, git(t, "rev-parse", "HEAD"), bundle, 0)
		observed := passFor(t, doc, "requirements.txt")
		checkSources(t, observed, rawSource{observed.Source, changedSHA256})
		if observed.SourcesBound || changedSHA256 == pinSHA256 || observed.SnapshotSHA256 == "" || observed.SnapshotSHA256 == changedSHA256 {
			t.Fatalf("expected the observed SHA-256 to differ from both the Git and normalized SHA-256: %+v", observed)
		}
		if !strings.Contains(output, "SHA-256 differs") || !strings.Contains(output, "PYSEC-2000-1") {
			t.Fatalf("must retain mismatched source hold and report positive observations: %s", output)
		}
		for _, entry := range doc.Inputs {
			if entry.Path == "requirements.txt" && entry.Status == "held" && entry.SHA256 == pinSHA256 {
				return
			}
		}
		t.Fatalf("mismatched source falsely bound: %s", output)
	})
	t.Run("omitted committed scanner config", func(t *testing.T) {
		if err := os.Remove(scannerConfig); err != nil {
			t.Fatal(err)
		}
		rev := git(t, "rev-parse", "HEAD")
		doc, output := check(t, rev, capture(t, "prod", 0), 0)
		observed := passFor(t, doc, "locked/uv.lock")
		checkSources(t, observed, rawSource{observed.Source, pin(t, lock)})
		if observed.SourcesBound {
			t.Fatal("omitted OSV-Scanner configuration was treated as bound")
		}
		for _, entry := range doc.Inputs {
			if entry.Path == "locked/uv.lock" && entry.Status == "held" {
				return
			}
		}
		t.Fatalf("lock was bound despite missing scanner config: %s", output)
	})
	t.Run("tampered detector output", func(t *testing.T) {
		put(t, filepath.Join(prod, "raw", "projects", "1", "python", "1", "stdout.json"), []byte("{}"))
		_, output := check(t, revision, prod, 1)
		if !strings.Contains(output, "SHA-256") {
			t.Fatal(output)
		}
	})
}
