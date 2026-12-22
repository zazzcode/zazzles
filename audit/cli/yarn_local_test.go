package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// vulnerableRows marks rows of a captured OSV-Scanner output vulnerable, by name.
func vulnerableRows(t *testing.T, raw []byte, names ...string) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, p := range doc["results"].([]any)[0].(map[string]any)["packages"].([]any) {
		row := p.(map[string]any)
		if name := row["package"].(map[string]any)["name"].(string); slices.Contains(names, name) {
			id := "GHSA-zzzz-" + name[3:] + "-0000"
			row["vulnerabilities"] = []any{map[string]any{"id": id, "summary": "test", "affected": []any{}}}
			row["groups"] = []any{map[string]any{"ids": []any{id}, "aliases": []any{id}, "max_severity": "5.0"}}
		}
	}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// AC8 (Audit 23): a run of each local fixture follows its file:, portal: and link: packages,
// keeps git, URL and unread entries as gaps with their limits, finds the copy a local package
// brings in affected for its member, makes the local declaration opaque, lists git and URL
// packages in the SBOM, and replays.
func TestYarnLocalRun(t *testing.T) {
	parallel(t)
	for _, tc := range []struct{ name, unread string }{{"v1-local", "2"}, {"berry-local", "4"}} {
		t.Run(tc.name, func(t *testing.T) {
			target := yarnTarget(t, tc.name)
			yarnScanner(t, vulnerableRows(t, fixture(t, filepath.Join("yarn", tc.name), "all.json"), "zz-mid"), 1, "")
			root := t.TempDir()
			out, replay := filepath.Join(root, "out"), filepath.Join(root, "replay")
			expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--remediation-facts", "--offline", "--no-cache")
			f := findings(t, out)
			p := yarnProject(t, f)
			if p.Status != "audited" || len(p.Libraries) != 1 || p.Libraries[0].Name != "zz-mid" || p.Libraries[0].Scope != "prod" ||
				len(p.Libraries[0].Paths) != 1 || strings.Join(p.Libraries[0].Paths[0].Chain, ">") != "zz-file-dir>zz-mid" {
				t.Fatalf("project %+v", p)
			}
			limits := projectLimits(f, p)
			for _, want := range []string{
				tc.unread + " locked packages are not read (exec:, a file: tarball, a local path Audit does not follow, another protocol or a patch without its base); they are not in the inventory",
				"2 locked packages come from git or a URL; their own dependencies are not followed",
				"2 locked packages are reached from no declared root, likely installed peers; their scope is not known and they are reported as production",
			} {
				if !slices.Contains(limits, want) {
					t.Errorf("limits %q lack %q", limits, want)
				}
			}
			var c copyCompanion
			if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &c); err != nil {
				t.Fatal(err)
			}
			a := c.Projects[0]
			if a.Status != "partial" || !slices.Equal(a.Reasons, []string{"unsupported_resolution"}) {
				t.Fatalf("assessment %s %q", a.Status, a.Reasons)
			}
			i := slices.IndexFunc(a.Copies, func(c facts.Copy) bool { return c.Location == "zz-mid@1.1.0" })
			if i < 0 || a.Copies[i].Status != "affected" || len(a.Copies[i].Members) == 0 {
				t.Fatalf("copies %+v", a.Copies)
			}
			// AC9: the declaration of a local package is opaque, so no install or remove command
			// is written for it.
			rows := strings.Split(string(get(t, filepath.Join(out, "dependencies.jsonl"))), "\n")
			if j := slices.IndexFunc(rows, func(r string) bool { return strings.Contains(r, `"id":"dep:package.json:zz-file-dir"`) }); j < 0 ||
				!strings.Contains(rows[j], `"opaque":{"source":"path"}`) {
				t.Errorf("no opaque row for zz-file-dir")
			}
			sbom := get(t, filepath.Join(out, "sbom.cdx.json"))
			if !bytes.Contains(sbom, []byte(`"zazzles:origin","value":"git"`)) || !bytes.Contains(sbom, []byte(`"zazzles:origin","value":"url"`)) ||
				bytes.Contains(sbom, []byte("example.test")) {
				t.Errorf("sbom %s", sbom)
			}
			if err := os.RemoveAll(target); err != nil {
				t.Fatal(err)
			}
			expect(t, 0, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
			for _, file := range []string{"findings.json", "sbom.cdx.json"} {
				if !bytes.Equal(withoutReplayMarker(get(t, filepath.Join(out, file))), withoutReplayMarker(get(t, filepath.Join(replay, file)))) {
					t.Errorf("replay changed %s", file)
				}
			}
		})
	}
}

// Audit 23 review r1: Yarn 1 writes a GitHub https dependency as "https://github.com/<o>/<r>#<commit>".
// It is a git package, so a vulnerable GIT row OSV-Scanner reports by that commit matches it,
// and the walk places it: production, direct, its own path.
func TestYarnGitHubCommitRun(t *testing.T) {
	parallel(t)
	const commit = "0123456789abcdef0123456789abcdef01234567"
	target := yarnTarget(t, "v1-local")
	for file, pairs := range map[string][][2]string{
		"yarn.lock": {{"git+https://git.example.test/owner/zz-git.git#v1.0.0", "https://github.com/owner/zz-git"},
			{"git+https://git.example.test/owner/zz-git.git#" + commit, "https://github.com/owner/zz-git#" + commit}},
		"package.json": {{"git+https://git.example.test/owner/zz-git.git#v1.0.0", "https://github.com/owner/zz-git"}},
	} {
		data := string(get(t, filepath.Join(target, file)))
		for _, pair := range pairs {
			if !strings.Contains(data, pair[0]) {
				t.Fatalf("%s lacks %q", file, pair[0])
			}
			data = strings.ReplaceAll(data, pair[0], pair[1])
		}
		if err := os.WriteFile(filepath.Join(target, file), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	raw := strings.Replace(string(fixture(t, filepath.Join("yarn", "v1-local"), "all.json")), "https://git.example.test/owner/zz-git", "https://github.com/owner/zz-git", 1)
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatal(err)
	}
	for _, p := range doc["results"].([]any)[0].(map[string]any)["packages"].([]any) {
		if row := p.(map[string]any); row["package"].(map[string]any)["commit"] == commit {
			row["vulnerabilities"] = []any{map[string]any{"id": "GHSA-zzzz-git0-0000", "summary": "test", "affected": []any{}}}
			row["groups"] = []any{map[string]any{"ids": []any{"GHSA-zzzz-git0-0000"}, "aliases": []any{"GHSA-zzzz-git0-0000"}, "max_severity": "5.0"}}
		}
	}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	yarnScanner(t, data, 1, "")
	out := filepath.Join(t.TempDir(), "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--offline", "--no-cache")
	f := findings(t, out)
	p := yarnProject(t, f)
	if p.Status != "audited" || len(p.Libraries) != 1 || p.Libraries[0].Name != "zz-git" || p.Libraries[0].Version != "1.0.0" ||
		p.Libraries[0].Scope != "prod" || !p.Libraries[0].Direct || len(p.Libraries[0].Paths) != 1 ||
		strings.Join(p.Libraries[0].Paths[0].Chain, ">") != "zz-git" {
		t.Fatalf("project %+v", p)
	}
	if limits := projectLimits(f, p); slices.ContainsFunc(limits, func(l string) bool { return strings.Contains(l, "not registry copies") }) {
		t.Errorf("limits %q", limits)
	}
	if sbom := get(t, filepath.Join(out, "sbom.cdx.json")); !bytes.Contains(sbom, []byte(`"zazzles:commit","value":"`+commit+`"`)) ||
		bytes.Contains(sbom, []byte("github.com/owner")) {
		t.Errorf("sbom %s", sbom)
	}
}

// AC7 (Audit 23): the yarn.lock reader, the Yarn parser and the SBOM writer cannot make a request
// or start a process, so listing a git or URL package fetches nothing; the reader and the parser
// do not open files either.
func TestYarnSourcesNoNetwork(t *testing.T) {
	parallel(t)
	cmd := exec.Command("go", "list", "-deps", "./internal/yarnlock", "./audit/internal/parse/yarn", "./audit/internal/sbom")
	cmd.Dir = "../.."
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list -deps: %s: %v", data, err)
	}
	for _, line := range strings.Fields(string(data)) {
		if line == "net" || strings.HasPrefix(line, "net/http") || line == "os/exec" || line == "crypto/tls" {
			t.Errorf("forbidden dependency %s", line)
		}
	}
	cmd = exec.Command("go", "list", "-f", "{{.ImportPath}} {{join .Imports \" \"}}", "./internal/yarnlock", "./audit/internal/parse/yarn")
	cmd.Dir = "../.."
	if data, err = cmd.CombinedOutput(); err != nil {
		t.Fatalf("go list -f: %s: %v", data, err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		pkg, imports, _ := strings.Cut(line, " ")
		for _, imp := range strings.Fields(imports) {
			if imp == "os" || imp == "io/fs" || imp == "path/filepath" {
				t.Errorf("%s imports %s", pkg, imp)
			}
		}
	}
}

// #436 (Audit 23 D-3): in a Yarn 1 workspace whose members both declare file:../shared, a run
// reads the shared package and its own file:../util as part of the root's project, keeps the path
// that leaves the project a gap, scopes what they bring in through both members, and replays byte
// for byte with the target removed.
func TestYarnV1ParentPathRun(t *testing.T) {
	parallel(t)
	target := yarnTarget(t, "v1-parent-path")
	yarnScanner(t, vulnerableRows(t, fixture(t, filepath.Join("yarn", "v1-parent-path"), "all.json"), "zz-reg-shared", "zz-reg-util"), 1, "")
	root := t.TempDir()
	out, replay := filepath.Join(root, "out"), filepath.Join(root, "replay")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--remediation-facts", "--offline", "--no-cache")
	f := findings(t, out)
	if len(f.Projects) != 1 {
		t.Fatalf("projects %+v", f.Projects)
	}
	p := yarnProject(t, f)
	want := map[string][]string{
		"zz-reg-shared": {"packages/a:zz-shared>zz-reg-shared", "packages/b:zz-shared>zz-reg-shared"},
		"zz-reg-util":   {"packages/a:zz-shared>zz-util>zz-reg-util", "packages/b:zz-shared>zz-util>zz-reg-util"},
	}
	if p.Dir != "." || p.Status != "audited" || len(p.Libraries) != len(want) {
		t.Fatalf("project %+v", p)
	}
	for _, l := range p.Libraries {
		var got []string
		for _, path := range l.Paths {
			got = append(got, path.Workspace+":"+strings.Join(path.Chain, ">"))
		}
		if l.Scope != "prod" || !slices.Equal(got, want[l.Name]) {
			t.Errorf("%s: %s %q, want prod %q", l.Name, l.Scope, got, want[l.Name])
		}
	}
	unread := "1 locked packages are not read (exec:, a file: tarball, a local path Audit does not follow, another protocol or a patch without its base); they are not in the inventory"
	if limits := projectLimits(f, p); !slices.Contains(limits, unread) {
		t.Errorf("limits %q", limits)
	}
	var c copyCompanion
	if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &c); err != nil {
		t.Fatal(err)
	}
	a := c.Projects[0]
	if a.Status != "partial" || !slices.Equal(a.Reasons, []string{"unsupported_resolution"}) {
		t.Fatalf("assessment %s %q", a.Status, a.Reasons)
	}
	for _, location := range []string{"zz-reg-shared@1.0.0", "zz-reg-util@1.0.0"} {
		i := slices.IndexFunc(a.Copies, func(c facts.Copy) bool { return c.Location == location })
		var members []string
		if i >= 0 {
			for _, m := range a.Copies[i].Members {
				members = append(members, m.Dir+":"+m.Scope)
			}
		}
		if i < 0 || a.Copies[i].Status != "affected" || !slices.Equal(members, []string{"packages/a:prod", "packages/b:dev"}) {
			t.Errorf("%s: copy %+v", location, a.Copies)
		}
	}
	if err := os.RemoveAll(target); err != nil {
		t.Fatal(err)
	}
	expect(t, 0, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	for _, file := range []string{"findings.json", "report.html", "summary.md", "sbom.cdx.json", companionName, "raw/run.json"} {
		before, after := get(t, filepath.Join(out, file)), get(t, filepath.Join(replay, file))
		if file == "raw/run.json" {
			before, after = withoutRunRecord(t, before), withoutRunRecord(t, after)
		}
		if !bytes.Equal(withoutReplayMarker(before), withoutReplayMarker(after)) {
			t.Errorf("replay changed %s", file)
		}
	}
}
