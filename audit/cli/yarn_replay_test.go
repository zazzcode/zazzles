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
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// AC9: the declarations file is canonical and holds no URL, path or git reference, and
// `audit ingest --raw` reproduces the bundle byte for byte with the target removed.
func TestYarnReplay(t *testing.T) {
	parallel(t)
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

// A declarations file whose members are not the project's saved workspaces is refused on
// replay, as other tampering is, even when its digest was rewritten to match.
func TestYarnReplayMembers(t *testing.T) {
	parallel(t)
	target := yarnTarget(t, "berry-workspaces")
	yarnScanner(t, fixture(t, "yarn/berry-workspaces", "all.json"), 1, "")
	root := t.TempDir()
	out := filepath.Join(root, "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
	m := runManifest(t, out)
	input := m.Projects[0].YarnDeclarations
	d, err := yarnlock.ReadDeclarations(get(t, filepath.Join(out, input.Path)))
	if err != nil || len(d.Members) != 4 {
		t.Fatalf("declarations %+v %v", d, err)
	}
	d.Members = slices.DeleteFunc(d.Members, func(member yarnlock.Member) bool { return member.Dir == "packages/a/sub" })
	data, err := d.Encode()
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(out, input.Path), data)
	input.SHA256 = digest(data)
	writeManifest(t, out, m)
	replay := filepath.Join(root, "replay")
	result := expect(t, 3, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if _, err := os.Stat(filepath.Join(replay, "findings.json")); err == nil || !strings.Contains(result.stderr, "does not match its evidence") {
		t.Fatal("a bundle was replayed from declarations that do not match the workspaces")
	}
}

// The ingest validation keys a Yarn project's lockfile name by ecosystem (D-3) and shares the
// lockfile, workspace and pass checks with npm and pnpm; only the declarations input is Yarn's.
func TestYarnManifestValidation(t *testing.T) {
	parallel(t)
	for _, scope := range []string{"all", "prod"} {
		target := yarnTarget(t, "berry-workspaces")
		yarnScanner(t, fixture(t, "yarn/berry-workspaces", "all.json"), 1, "")
		out := filepath.Join(t.TempDir(), "out")
		expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--scope", scope)
		m := runManifest(t, out)
		if !validDeclaration(0, m.Projects[0], m) {
			t.Fatalf("--scope %s: the saved entry is invalid", scope)
		}
		for name, change := range map[string]func(e *projectRun){
			"package-lock.json path": func(e *projectRun) { e.Project.Lockfile.Path = "package-lock.json" },
			"lock evidence name": func(e *projectRun) {
				lock := *e.Lock
				lock.Path = evidencePath(0, "package-lock.json")
				e.Lock = &lock
			},
			"lock digest":     func(e *projectRun) { e.Project.Lockfile.SHA256 = strings.Repeat("0", 64) },
			"tool npm":        func(e *projectRun) { e.Project.Tool.Name = "npm" },
			"pass scope prod": func(e *projectRun) { e.Passes[0].Scope = "prod" },
			"second pass": func(e *projectRun) {
				e.Passes = append(e.Passes, e.Passes[0])
				e.Project.Inputs = append(e.Project.Inputs, e.Project.Inputs[0])
			},
			"no declarations": func(e *projectRun) { e.YarnDeclarations = nil },
			"workspace":       func(e *projectRun) { e.Project.Workspaces = append(e.Project.Workspaces, "../out") },
		} {
			entry := m.Projects[0]
			lockfile := *entry.Project.Lockfile
			entry.Project.Lockfile = &lockfile
			entry.Passes = slices.Clone(entry.Passes)
			entry.Project.Inputs = slices.Clone(entry.Project.Inputs)
			entry.Project.Workspaces = slices.Clone(entry.Project.Workspaces)
			change(&entry)
			if validDeclaration(0, entry, m) {
				t.Errorf("--scope %s, %s: accepted", scope, name)
			}
		}
	}
}

// --package-freshness evaluates a Yarn project as an npm one: its maintenance entry lists the
// Node runtime evidence with no "not evaluated" notice or limit, and replay rebuilds it. Without
// the flag there is no maintenance entry.
func TestYarnPackageFreshness(t *testing.T) {
	parallel(t)
	for _, requested := range []bool{true, false} {
		target := yarnTarget(t, "berry-basic")
		yarnScanner(t, fixture(t, "yarn/berry-basic", "all.json"), 1, "")
		root := t.TempDir()
		out := filepath.Join(root, "out")
		args := []string{"run", "--target", target, "--out", out, "--offline", "--no-cache"}
		if requested {
			args = append(args, "--package-freshness")
		}
		expect(t, 0, testEnv(), args...)
		f := findings(t, out)
		p := yarnProject(t, f)
		html := string(get(t, filepath.Join(out, "report.html")))
		maintenance := html[strings.Index(html, `id="maintenance"`):]
		maintenance = maintenance[:strings.Index(maintenance, "</section>\n<section")]
		stated := slices.ContainsFunc(projectLimits(f, p), func(l string) bool { return strings.Contains(l, "freshness") })
		if stated || (p.Maintenance != nil) != requested || strings.Contains(maintenance, "not evaluated for Yarn") ||
			requested && (p.Maintenance.Notice != "" || p.Maintenance.Packages == nil) {
			t.Fatalf("requested %v: limits %q, maintenance %+v\n%s", requested, projectLimits(f, p), p.Maintenance, maintenance)
		}
		replay := filepath.Join(root, "replay")
		expect(t, 0, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
		if !bytes.Equal(get(t, filepath.Join(out, "findings.json")), get(t, filepath.Join(replay, "findings.json"))) {
			t.Fatalf("requested %v: replay changed findings.json", requested)
		}
	}
}

// AC9: `audit ingest --osv-yarn dir=file` builds the findings a run builds from the same output.
func TestYarnIngest(t *testing.T) {
	parallel(t)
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
	parallel(t)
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

// A v1 member's file: declaration is matched after Yarn 1 rewrites it from the member's
// directory, as a saved digest: a member's file:../shared is keyed file:packages/shared and is no
// drift, while a member's file:./libs/x names no key when only the root's file:./libs/x exists,
// also for a member whose package name was not kept (Audit 23 D-3).
func TestYarnDriftV1Local(t *testing.T) {
	lock, err := yarnlock.Read([]byte("# yarn lockfile v1\n\n\n\"zz-shared@file:packages/shared\":\n  version \"1.0.0\"\n\n\"zz-x@file:./libs/x\":\n  version \"1.0.0\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	root := yarnlock.Member{Dir: ".", Name: "zz-root", Dependencies: map[string]string{"zz-x": yarnlock.RangeDigest("zz-x", "file:./libs/x")}}
	member := func(name, dep, rng string) yarnlock.Member {
		return yarnlock.Member{Dir: "packages/a", Name: name, Dependencies: map[string]string{dep: yarnlock.RangeDigest(dep, rng)}}
	}
	drift := manifestDrift{Manifest: "packages/a/package.json", Name: "zz-x"}
	for _, test := range []struct {
		label  string
		member yarnlock.Member
		want   []manifestDrift
	}{
		{"parent path", member("zz-a", "zz-shared", "file:../shared"), nil},
		{"root's key of the same text", member("zz-a", "zz-x", "file:./libs/x"), []manifestDrift{drift}},
		{"unnamed member", member("", "zz-x", "file:./libs/x"), []manifestDrift{drift}},
	} {
		if got := yarnDrift(lock, yarnlock.Declarations{Members: []yarnlock.Member{root, test.member}}); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: drift %+v, want %+v", test.label, got, test.want)
		}
	}
}

// yarnResolutionSet is the recorded Yarn override command, as text or escaped in HTML.
var yarnResolutionSet = regexp.MustCompile(`npm pkg set (?:'|&#39;|&#x27;)resolutions\[`)

// AC23: `audit run --remediation-facts` writes every bundle file, each validates, and the
// rendered pages say what is not computed for a Yarn project in Yarn's words. The affected-copy
// unit definition names the ecosystems that have copies for the whole bundle, not the project;
// a bundle with a Yarn project names Yarn too.
func TestYarnBundleRenders(t *testing.T) {
	parallel(t)
	unit := "remediation.json copies with status affected (npm, pnpm, yarn)"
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
			// AC14, AC17: copies are computed and candidates are evaluated; AC19: the limits that
			// said runtime lifecycle and drivers were not evaluated are gone.
			if f.Remediation == nil || len(f.Remediation.Projects) != 1 || f.Remediation.Projects[0].Copies != "computed" ||
				len(f.Remediation.Projects[0].Reasons) != 0 || f.Remediation.Projects[0].Candidates == "unsupported" {
				t.Fatalf("remediation %+v", f.Remediation)
			}
			for _, limit := range projectLimits(f, p) {
				if strings.Contains(limit, "for Yarn projects yet") {
					t.Errorf("limit %q remains", limit)
				}
			}
			for _, file := range []string{"report.html", "summary.md", "digest.md"} {
				text := string(get(t, filepath.Join(out, file)))
				if strings.Contains(text, "for Yarn projects yet") || strings.Contains(text, "unsupported (ecosystem)") {
					t.Errorf("%s states a slice 2 or 3 stand-in", file)
				}
				// The release source is the npm registry, which Yarn reads too (slice 4). A Yarn
				// override writes its resolutions keys with `npm pkg set`, the recorded command
				// (Audit 22, D-6): Yarn has no command that writes a package.json field.
				allowed := strings.NewReplacer(unit, "", "npm registry", "").Replace(text)
				if m := word.FindString(yarnResolutionSet.ReplaceAllString(allowed, "")); m != "" {
					t.Errorf("%s names another package manager: %q", file, m)
				}
			}
			// minimist 0.0.8 and 1.2.5 share one advisory whose patched lower bound differs per
			// locked version (D-6): each version gets its own statement.
			html := string(get(t, filepath.Join(out, "report.html")))
			for _, want := range []string{
				"Audit tool (<code>minimist 0.0.8</code>): affected <code>&lt;0.2.4 || &gt;=1.0.0 &lt;1.2.6</code>; patched <code>&gt;=0.2.4</code>",
				"Audit tool (<code>minimist 1.2.5</code>): affected <code>&lt;0.2.4 || &gt;=1.0.0 &lt;1.2.6</code>; patched <code>&gt;=1.2.6</code>",
			} {
				if !strings.Contains(html, want) {
					t.Errorf("report.html lacks %q", want)
				}
			}
		})
	}
}
