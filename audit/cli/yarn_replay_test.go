package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// AC9: the declarations file is canonical and holds no URL, path or git reference, and
// `audit ingest --raw` reproduces the bundle byte for byte with the target removed.
func TestYarnReplay(t *testing.T) {
	for _, name := range []string{"v1-sources", "berry-basic", "v1-workspaces", "berry-resolutions"} {
		t.Run(name, func(t *testing.T) {
			target := yarnTarget(t, name)
			if name == "v1-sources" {
				// A path declaration beside the fixture's git and tarball URLs.
				manifest := strings.Replace(string(get(t, filepath.Join(target, "package.json"))), `"dependencies": {`,
					`"dependencies": {`+"\n    \"local-lib\": \"file:../vendor/local-lib\",", 1)
				put(t, filepath.Join(target, "package.json"), []byte(manifest))
			}
			yarnScanner(t, fixture(t, filepath.Join("yarn", name), "all.json"), 1, "")
			root := t.TempDir()
			out, replay := filepath.Join(root, "out"), filepath.Join(root, "replay")
			code := 0
			if name == "v1-workspaces" {
				code = 3
			}
			expect(t, code, testEnv(), "run", "--target", target, "--out", out)
			m := runManifest(t, out)
			data := get(t, filepath.Join(out, m.Projects[0].YarnDeclarations.Path))
			for _, forbidden := range []string{"://", "git+", "file:", "vendor", ".tgz", "registry"} {
				if bytes.Contains(data, []byte(forbidden)) && !(forbidden == "registry" && bytes.Contains(data, []byte(`"registry_public"`)) &&
					bytes.Count(data, []byte("registry")) == 1) {
					t.Errorf("declarations hold %q: %s", forbidden, data)
				}
			}
			if err := os.RemoveAll(target); err != nil {
				t.Fatal(err)
			}
			expect(t, code, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
			for _, file := range []string{"findings.json", "report.html", "summary.md", "sbom.cdx.json", "raw/run.json"} {
				before, after := get(t, filepath.Join(out, file)), get(t, filepath.Join(replay, file))
				if file == "raw/run.json" {
					before, after = withoutRunRecord(t, before), withoutRunRecord(t, after)
				}
				if !bytes.Equal(withoutReplayMarker(before), withoutReplayMarker(after)) {
					t.Fatalf("replay changed %s", file)
				}
			}
			// A tampered declarations file is refused, not replayed.
			put(t, filepath.Join(out, m.Projects[0].YarnDeclarations.Path), append(data, ' '))
			expect(t, 3, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(root, "tamper"))
		})
	}
}

// AC9: `audit ingest --osv-yarn dir=file` builds the findings a run builds from the same output.
func TestYarnIngest(t *testing.T) {
	target := yarnTarget(t, "v1-basic")
	raw := fixture(t, "yarn/v1-basic", "all.json")
	yarnScanner(t, raw, 1, "")
	root := t.TempDir()
	saved := filepath.Join(root, "all.json")
	put(t, saved, raw)
	ran, ingested := filepath.Join(root, "run"), filepath.Join(root, "ingest")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", ran)
	expect(t, 0, testEnv(), "ingest", "--target", target, "--out", ingested, "--osv-yarn", ".="+saved, "--tool-version", "osv-scanner=2.7.1")
	a, b := yarnProject(t, findings(t, ran)), yarnProject(t, findings(t, ingested))
	a.Inputs, b.Inputs = nil, nil
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("ingest differs from run:\n%+v\n%+v", a, b)
	}
	for _, args := range [][]string{
		{"--osv-yarn", ".::yarn.lock=" + saved},
		{"--osv-python", ".=" + saved},
		{"--osv-yarn", "missing=" + saved},
	} {
		expect(t, 2, testEnv(), append([]string{"ingest", "--target", target, "--out", filepath.Join(root, "bad")}, args...)...)
	}
	// Replay of the ingested bundle reads only the saved files.
	if err := os.RemoveAll(target); err != nil {
		t.Fatal(err)
	}
	expect(t, 0, testEnv(), "ingest", "--raw", ingested, "--out", filepath.Join(root, "replay"))
	if !bytes.Equal(get(t, filepath.Join(ingested, "findings.json")), get(t, filepath.Join(root, "replay", "findings.json"))) {
		t.Fatal("ingested bundle changed on replay")
	}
}

// AC30: a declaration the lockfile lacks is in manifest_drift with the limit, the project stays
// audited, and the stale entry no remaining root reaches is production with the unreached
// limit. v1 and Berry.
func TestYarnDrift(t *testing.T) {
	for _, name := range []string{"v1-resolutions", "berry-resolutions"} {
		t.Run(name, func(t *testing.T) {
			target := yarnTarget(t, name)
			yarnScanner(t, fixture(t, filepath.Join("yarn", name), "all.json"), 1, "")
			out := filepath.Join(t.TempDir(), "out")
			expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
			f := findings(t, out)
			p := yarnProject(t, f)
			limits := projectLimits(f, p)
			if p.Status != "audited" || !slices.Contains(limits, "1 package.json declarations are not in yarn.lock") ||
				!slices.ContainsFunc(limits, func(l string) bool {
					return strings.HasSuffix(l, "locked packages are reached from no declared root, likely installed peers; their scope is not known and they are reported as production")
				}) {
				t.Fatalf("project %s limits %q", p.Status, limits)
			}
			drift := runManifest(t, out).Projects[0].ManifestDrift
			if len(drift) != 1 || drift[0] != (manifestDrift{Manifest: "package.json", Name: "is-number", Range: "^7.0.0"}) {
				t.Fatalf("manifest_drift %+v", drift)
			}
			i := slices.IndexFunc(p.Libraries, func(l model.Library) bool { return l.Name == "node-fetch" })
			if i < 0 || p.Libraries[i].Scope != "prod" || p.Libraries[i].Direct || len(p.Libraries[i].Paths) != 0 {
				t.Fatalf("stale entry %+v", p.Libraries)
			}
			encoded, _ := json.Marshal(drift)
			if strings.Contains(string(encoded), "file:") {
				t.Fatal(string(encoded))
			}
		})
	}
}

// AC23: `audit run --remediation-facts` writes every bundle file, each validates, and the
// rendered pages say what is not computed for a Yarn project in Yarn's words. The affected-copy
// unit definition names the ecosystems that have copies for the whole bundle, not the project.
func TestYarnBundleRenders(t *testing.T) {
	unit := "remediation.json copies with status affected (npm, pnpm)"
	word := regexp.MustCompile(`(?i)(^|[^\w-])p?npm([^\w-]|$)`)
	for _, name := range []string{"v1-basic", "berry-basic"} {
		t.Run(name, func(t *testing.T) {
			target := yarnTarget(t, name)
			yarnScanner(t, fixture(t, filepath.Join("yarn", name), "all.json"), 1, "")
			out := filepath.Join(t.TempDir(), "out")
			expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--remediation-facts", "--offline", "--no-cache")
			for _, file := range []string{"findings.json", "remediation.json", "report.html", "summary.md", "digest.md",
				"dependencies.jsonl", "evidence.json", "sbom.cdx.json", "raw/run.json", "raw/remediation-inputs.json.gz"} {
				if _, err := os.Stat(filepath.Join(out, file)); err != nil {
					t.Errorf("bundle lacks %s", file)
				}
			}
			if mode, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil || mode != schema.Current {
				t.Fatalf("bundle does not validate: %s %v", mode, err)
			}
			f := findings(t, out)
			p := yarnProject(t, f)
			if f.Remediation == nil || len(f.Remediation.Projects) != 1 || f.Remediation.Projects[0].Copies != "unsupported" ||
				!slices.Equal(f.Remediation.Projects[0].Reasons, []string{"ecosystem"}) {
				t.Fatalf("remediation %+v", f.Remediation)
			}
			limits := projectLimits(f, p)
			for _, want := range []string{yarnRuntimeLimit, yarnDriversLimit} {
				if !slices.Contains(limits, want) {
					t.Errorf("limits %q lack %q", limits, want)
				}
			}
			for _, file := range []string{"report.html", "summary.md", "digest.md"} {
				text := string(get(t, filepath.Join(out, file)))
				if !strings.Contains(text, "unsupported: ecosystem") || !strings.Contains(text, "runtime lifecycle is not evaluated for Yarn projects yet") ||
					!strings.Contains(text, "database drivers are not inventoried for Yarn projects yet") {
					t.Errorf("%s does not state what is not computed", file)
				}
				if file == "summary.md" && !strings.Contains(text, "candidate coverage unsupported (ecosystem)") {
					t.Errorf("summary.md lacks the candidate coverage statement")
				}
				if m := word.FindString(strings.ReplaceAll(text, unit, "")); m != "" {
					t.Errorf("%s names another package manager: %q", file, m)
				}
			}
		})
	}
}
