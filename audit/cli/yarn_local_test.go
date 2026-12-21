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
				"2 locked packages come from git or a URL; they are in the SBOM but not audited as registry releases",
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

// AC7 (Audit 23): the yarn.lock reader, the Yarn parser and the SBOM writer cannot make a request
// or start a process, so listing a git or URL package fetches nothing.
func TestYarnSourcesNoNetwork(t *testing.T) {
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
}
