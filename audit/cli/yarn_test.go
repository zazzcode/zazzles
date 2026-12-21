package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// osvYarnHelp is OSV-Scanner's scan source help with every flag a Yarn project needs.
const osvYarnHelp = osvHelp + " --all-packages"

var yarnFixtures = []string{"v1-basic", "v1-npm-written", "v1-sources", "v1-resolutions", "v1-workspaces",
	"berry-basic", "berry-workspaces", "berry-resolutions"}

// yarnTarget copies a Yarn fixture into a fresh target without its captured OSV-Scanner output.
func yarnTarget(t *testing.T, fixture string) string {
	t.Helper()
	target := cloneFixture(t, t.TempDir(), filepath.Join("yarn", fixture))
	if err := os.Remove(filepath.Join(target, "all.json")); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(filepath.Join(target, "expected.json"))
	return target
}

// yarnScanner installs a fake OSV-Scanner that only scans a yarn.lock and answers with raw.
func yarnScanner(t *testing.T, raw []byte, exit int, onScan string) string {
	t.Helper()
	setenv(t, "PATH", t.TempDir())
	// The registry settings are read from the home directory too; keep the developer's out.
	home := t.TempDir()
	setenv(t, "HOME", home)
	setenv(t, "XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	return fakeAuditTool(t, fakeTool{tool: "osv-scanner", version: "2.7.1", help: osvYarnHelp, raw: raw, exit: exit,
		onScan: onScan, lock: "yarn.lock"})
}

func yarnProject(t *testing.T, f model.Findings) model.Project {
	t.Helper()
	i := slices.IndexFunc(f.Projects, func(p model.Project) bool { return p.Ecosystem == model.EcosystemYarn })
	if i < 0 {
		t.Fatalf("no Yarn project: %+v", f.Projects)
	}
	return f.Projects[i]
}

func projectLimits(f model.Findings, p model.Project) []string {
	var out []string
	for _, limit := range f.Limits {
		if rest, ok := strings.CutPrefix(limit, p.Dir+" ("+p.Ecosystem+"): "); ok {
			out = append(out, rest)
		}
	}
	return out
}

// AC5: with a fake OSV-Scanner each fixture is audited, the invocation is invariant 1's, the
// lockfile and one pass with scope all are saved for --scope all and --scope prod; a lockfile
// changed during the run, exit 127 and unparseable JSON fail; exit 128 is clean only for an
// empty lockfile.
func TestYarnRun(t *testing.T) {
	parallel(t)
	for _, name := range yarnFixtures {
		for _, scope := range []string{"all", "prod"} {
			t.Run(name+"/"+scope, func(t *testing.T) {
				target := yarnTarget(t, name)
				log := yarnScanner(t, fixture(t, filepath.Join("yarn", name), "all.json"), 1, "")
				out := filepath.Join(t.TempDir(), "out")
				want := 0
				if name == "v1-workspaces" {
					want = 3 // the member lockfile leaves the run incomplete (Audit 16)
				}
				expect(t, want, testEnv(), "run", "--target", target, "--out", out, "--scope", scope)
				f := findings(t, out)
				p := yarnProject(t, f)
				if p.Status != "audited" || p.Tool.Name != "osv-scanner" || p.Tool.Version != "2.7.1" || p.ScopeRule != "manifest roots and lockfile graph" ||
					p.Lockfile == nil || p.Lockfile.Path != "yarn.lock" || len(p.Libraries) == 0 {
					t.Fatalf("project %+v", p)
				}
				for _, l := range p.Libraries {
					if scope == "prod" && l.Scope != "prod" {
						t.Errorf("--scope prod kept %s %s", l.Name, l.Scope)
					}
				}
				m := runManifest(t, out)
				pr := m.Projects[0]
				if len(pr.Passes) != 1 || pr.Passes[0].Scope != "all" || pr.Lock == nil || pr.YarnDeclarations == nil ||
					!bytes.Equal(get(t, filepath.Join(out, pr.Lock.Path)), get(t, filepath.Join(target, "yarn.lock"))) {
					t.Fatalf("saved evidence %+v", pr)
				}
				canonical, err := filepath.EvalSymlinks(target)
				if err != nil {
					t.Fatal(err)
				}
				rows := strings.Split(strings.TrimSpace(string(get(t, log))), "\n")
				if len(rows) != 3 || rows[0] != canonical+"\t--version" || rows[1] != canonical+"\tscan source --help" ||
					!strings.HasPrefix(rows[2], canonical+"\tscan source --lockfile ") ||
					!strings.HasSuffix(rows[2], "/input/yarn.lock --format json --no-resolve --all-packages") {
					t.Fatalf("invocation %q", rows)
				}
				if !bytes.Equal(get(t, filepath.Join(filepath.Dir(log), "snapshot")), get(t, filepath.Join(target, "yarn.lock"))) {
					t.Fatal("OSV-Scanner did not read the lockfile snapshot")
				}
			})
		}
	}
}

func TestYarnRunFailures(t *testing.T) {
	parallel(t)
	raw := fixture(t, "yarn/v1-basic", "all.json")
	for _, tc := range []struct {
		name, lock, onScan string
		raw                []byte
		exit, code         int
		status, reason     string
	}{
		{"lockfile changed", "", `printf '\n' >> "$PWD/yarn.lock"`, raw, 1, 3, "failed", "lockfile changed during audit"},
		{"exit 127", "", "", raw, 127, 3, "failed", "osv-scanner exited with code 127"},
		{"unparseable JSON", "", "", []byte("{bad"), 1, 3, "failed", ""},
		{"exit 128 empty lockfile", "# yarn lockfile v1\n", "", []byte(""), 128, 0, "audited", ""},
		{"exit 128 with packages", "", "", []byte(""), 128, 3, "failed", "OSV-Scanner exited 128: no packages were extracted"},
		{"unreadable lockfile", "<<<<<<< HEAD\n", "", raw, 1, 3, "failed", "yarn.lock could not be read: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := yarnTarget(t, "v1-basic")
			if tc.lock != "" {
				put(t, filepath.Join(target, "yarn.lock"), []byte(tc.lock))
			}
			log := yarnScanner(t, tc.raw, tc.exit, tc.onScan)
			out := filepath.Join(t.TempDir(), "out")
			expect(t, tc.code, testEnv(), "run", "--target", target, "--out", out)
			p := yarnProject(t, findings(t, out))
			if p.Status != tc.status || !strings.Contains(p.Reason, tc.reason) || tc.status == "failed" && p.Reason == "" {
				t.Fatalf("project %s: %q", p.Status, p.Reason)
			}
			if tc.name == "unreadable lockfile" {
				if _, err := os.Stat(log); !os.IsNotExist(err) {
					t.Fatal("OSV-Scanner ran on a lockfile the reader rejects")
				}
			}
		})
	}
}

// AC10: a Yarn project and a Python lockfile project in one directory are each read by their
// own path, and both carry tool osv-scanner. Without --all-packages in OSV-Scanner's help the
// Python project is still audited and the Yarn project fails on its flag check.
func TestYarnBesidePython(t *testing.T) {
	parallel(t)
	for _, help := range []string{osvYarnHelp, osvHelp} {
		t.Run(fmt.Sprint(help == osvHelp), func(t *testing.T) {
			target := yarnTarget(t, "v1-basic")
			put(t, filepath.Join(target, "uv.lock"), fixture(t, "osv-scanner/uv", "uv.lock"))
			// One fake answers both: the Python lock gets the uv output, yarn.lock the Yarn one.
			setenv(t, "PATH", t.TempDir())
			abs, err := filepath.Abs(filepath.Join("..", "testdata", "yarn", "v1-basic", "all.json"))
			if err != nil {
				t.Fatal(err)
			}
			fakeAuditTool(t, fakeTool{tool: "osv-scanner", version: "2.7.1", help: help, raw: fixture(t, "osv-scanner/uv", "audit.json"), exit: 1,
				onScan: `if [ "${4##*/}" = yarn.lock ]; then /bin/cat ` + shellWord(abs) + `; exit 1; fi`})
			out := filepath.Join(t.TempDir(), "out")
			want := 0
			if help == osvHelp {
				want = 3
			}
			expect(t, want, testEnv(), "run", "--target", target, "--out", out)
			f := findings(t, out)
			var python, yarn model.Project
			for _, p := range f.Projects {
				switch p.Ecosystem {
				case "python":
					python = p
				case "yarn":
					yarn = p
				}
			}
			if python.Status != "audited" || python.Tool.Name != "osv-scanner" || len(python.PythonInputs) != 1 || python.Libraries[0].Name != "protobuf" {
				t.Fatalf("python %+v", python)
			}
			if help == osvHelp {
				if yarn.Status != "failed" || !strings.Contains(yarn.Reason, "osv-scanner audit flag support is unverified") {
					t.Fatalf("yarn without --all-packages: %+v", yarn)
				}
				return
			}
			if yarn.Status != "audited" || yarn.Tool.Name != "osv-scanner" || len(yarn.PythonInputs) != 0 ||
				slices.ContainsFunc(yarn.Libraries, func(l model.Library) bool { return l.Name == "protobuf" }) {
				t.Fatalf("yarn %+v", yarn)
			}
			if _, err := readBundle(filepath.Join(out, "raw")); err != nil {
				t.Fatalf("run manifest: %v", err)
			}
		})
	}
}

// AC10, preflight: `audit tools` checks OSV-Scanner for Yarn with the check a run uses, so an
// OSV-Scanner without --all-packages is reported for Yarn while the Python row is unchanged.
func TestYarnTools(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		help, yarn string
		code       int
	}{{osvHelp, "unverified", 3}, {osvYarnHelp, "supported", 0}} {
		t.Run(tc.yarn, func(t *testing.T) {
			fakeTools(t, "npm", "pnpm")
			pythonTool(t, "pip-audit", "2.10.1", "", nil, 0)
			pythonTool(t, "osv-scanner", "2.7.1", tc.help, nil, 0)
			installFakeComposer(t, "", "", "", composerFakePass{}, composerFakePass{})
			got := expect(t, tc.code, testEnv(), "tools")
			lines := strings.Split(got.stdout, "\n")
			python := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "osv-scanner\t") })
			yarn := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "osv-scanner (yarn)\t") })
			if python < 0 || yarn != python+1 || !strings.HasSuffix(lines[python], "\t2.7.1\ttested\taudit flags: supported") ||
				!strings.HasSuffix(lines[yarn], "\t2.7.1\ttested\taudit flags: "+tc.yarn) {
				t.Fatalf("rows %q", lines)
			}
			if failed := strings.Contains(got.stderr, "osv-scanner audit flag support is unverified for a Yarn project, which needs --all-packages"); failed != (tc.code == 3) {
				t.Fatalf("stderr %q", got.stderr)
			}
		})
	}
}

// The saved declarations hold no URL, path or git reference: v1-sources declares a git and a
// tarball URL; they are saved as digests and still resolve.
func TestYarnDeclarationsCanonical(t *testing.T) {
	parallel(t)
	target := yarnTarget(t, "v1-sources")
	yarnScanner(t, fixture(t, "yarn/v1-sources", "all.json"), 1, "")
	out := filepath.Join(t.TempDir(), "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
	m := runManifest(t, out)
	data := get(t, filepath.Join(out, m.Projects[0].YarnDeclarations.Path))
	d, err := yarnlock.ReadDeclarations(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"://", "git+", "github", ".tgz", "#"} {
		if bytes.Contains(data, []byte(forbidden)) {
			t.Errorf("declarations hold %q: %s", forbidden, data)
		}
	}
	if !bytes.Contains(data, []byte(yarnlock.DigestPrefix)) || len(d.Members) != 1 || !d.RegistryPublic {
		t.Errorf("declarations %s", data)
	}
	var generic map[string]any
	if json.Unmarshal(data, &generic) != nil {
		t.Fatal("not JSON")
	}

	// A dependency key or a member name that is no package name may be a URL or a path with a
	// secret in it: the key is not saved and is counted in a limit, the name is left out.
	target = yarnTarget(t, "v1-sources")
	manifest := strings.Replace(string(get(t, filepath.Join(target, "package.json"))), `"dependencies": {`,
		`"dependencies": {`+"\n    \"https://u:TOKEN@host.example/n.tgz\": \"1.0.0\",\n    \"/Users/x/TOKEN\": \"1.0.0\",", 1)
	manifest = strings.Replace(manifest, `"name": "v1-sources"`, `"name": "/Users/x/TOKEN"`, 1)
	put(t, filepath.Join(target, "package.json"), []byte(manifest))
	out = filepath.Join(t.TempDir(), "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
	data = get(t, filepath.Join(out, runManifest(t, out).Projects[0].YarnDeclarations.Path))
	if d, err = yarnlock.ReadDeclarations(data); err != nil || d.Members[0].Name != "" || bytes.Contains(data, []byte("TOKEN")) {
		t.Fatalf("declarations %s (%v)", data, err)
	}
	f := findings(t, out)
	if p := yarnProject(t, f); p.Status != "audited" || !slices.Contains(projectLimits(f, p), "2 package.json dependency names are not package names; they are not read") {
		t.Fatalf("project %s limits %q", p.Status, projectLimits(f, p))
	}
	for _, file := range []string{"findings.json", "report.html", "summary.md", "raw/run.json"} {
		if bytes.Contains(get(t, filepath.Join(out, file)), []byte("TOKEN")) {
			t.Errorf("%s holds the raw name", file)
		}
	}
	// A saved file that holds such a key or name is refused, so tampering cannot add one back.
	for _, tampered := range []yarnlock.Declarations{
		{Members: []yarnlock.Member{{Dir: ".", Dependencies: map[string]string{"https://u:TOKEN@host.example/n.tgz": "1.0.0"}}}},
		{Members: []yarnlock.Member{{Dir: ".", Peers: map[string]string{"/abs/path": "1.0.0"}}}},
		{Members: []yarnlock.Member{{Dir: ".", Name: "/Users/x/TOKEN"}}},
		{Members: []yarnlock.Member{{Dir: "."}}, Resolutions: map[string]string{"/abs/path": "1.0.0"}},
	} {
		if _, err := tampered.Encode(); err == nil {
			t.Errorf("encoded %+v", tampered)
		}
		raw, err := json.Marshal(tampered)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := yarnlock.ReadDeclarations(append(raw, '\n')); err == nil {
			t.Errorf("read %s", raw)
		}
	}
}

// AC11: members are listed, a member's dependency on another member is a member link, a
// member's development root does not make a copy development when another member needs it in
// production, and a member lockfile gives the Audit 16 limit.
func TestYarnWorkspaces(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name    string
		members []string
		code    int
	}{
		{"v1-workspaces", []string{".", "packages/a", "packages/b"}, 3},
		{"berry-workspaces", []string{".", "packages/a", "packages/a/sub", "packages/b"}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := yarnTarget(t, tc.name)
			yarnScanner(t, fixture(t, filepath.Join("yarn", tc.name), "all.json"), 1, "")
			out := filepath.Join(t.TempDir(), "out")
			expect(t, tc.code, testEnv(), "run", "--target", target, "--out", out)
			f := findings(t, out)
			p := yarnProject(t, f)
			if p.Status != "audited" || !slices.Equal(p.Workspaces, tc.members) {
				t.Fatalf("project %s %q", p.Status, p.Workspaces)
			}
			byName := map[string]model.Library{}
			for _, l := range p.Libraries {
				byName[l.Name] = l
			}
			if slices.ContainsFunc(p.Libraries, func(l model.Library) bool { return strings.HasPrefix(l.Name, "@ws/") }) {
				t.Errorf("a member is reported as a library: %+v", p.Libraries)
			}
			lodash := byName["lodash"]
			if !slices.ContainsFunc(lodash.Paths, func(path model.Path) bool {
				return path.Workspace == "packages/a" && slices.Equal(path.Chain, []string{"@ws/b", "lodash"})
			}) {
				t.Errorf("member link missing: %+v", lodash.Paths)
			}
			// minimist is a development root of the root and of packages/b, production in packages/a.
			if minimist := byName["minimist"]; minimist.Scope != "prod" || len(minimist.Paths) < 3 {
				t.Errorf("shared copy %+v", minimist)
			}
			limits := projectLimits(f, p)
			memberLock := slices.Contains(limits, "workspace member packages/b keeps its own lockfile packages/b/yarn.lock; it is not audited")
			if memberLock != (tc.name == "v1-workspaces") {
				t.Errorf("member lockfile limit %v: %q", memberLock, limits)
			}
			if resolutions := slices.Contains(limits, yarnMemberLimit); resolutions != (tc.name == "v1-workspaces") {
				t.Errorf("member resolutions limit %v: %q", resolutions, limits)
			}
		})
	}
}

// A Yarn member lockfile gets what an npm or pnpm one gets: its size and digest, and the
// member's declarations it does not lock.
func TestYarnMemberLockDrift(t *testing.T) {
	parallel(t)
	target := yarnTarget(t, "v1-workspaces")
	member := filepath.Join(target, "packages", "b", "package.json")
	put(t, member, []byte(strings.Replace(string(get(t, member)), `"dependencies": {`, `"dependencies": {`+"\n    \"is-number\": \"^7.0.0\",", 1)))
	yarnScanner(t, fixture(t, "yarn/v1-workspaces", "all.json"), 1, "")
	out := filepath.Join(t.TempDir(), "out")
	expect(t, 3, testEnv(), "run", "--target", target, "--out", out)
	locks := runManifest(t, out).ExcludedLocks
	if len(locks) != 1 || locks[0].Path != "packages/b/yarn.lock" || locks[0].SHA256 == "" ||
		!slices.Equal(locks[0].DeclaredNotLocked, []string{"is-number"}) {
		t.Fatalf("excluded locks %+v", locks)
	}
}

// AC25: a pin of one Yarn major beside the other major's lockfile is stated and the project stays
// audited. A pin whose major cannot be read is stated without its text.
func TestYarnPackageManager(t *testing.T) {
	parallel(t)
	for _, tc := range []struct{ fixture, pin, limit string }{
		{"berry-basic", "yarn@1.22.22", "packageManager names Yarn 1 and yarn.lock is in the Berry format"},
		{"v1-basic", "yarn@4.19.0", "packageManager names Yarn 4 and yarn.lock is in the v1 format"},
		{"v1-basic", "yarn@1.22.22", ""},
		{"v1-basic", "yarn@^4", yarnPinUnknownLimit},
		{"berry-basic", "yarn@berry", yarnPinUnknownLimit},
		{"berry-basic", "yarn@", yarnPinUnknownLimit},
	} {
		t.Run(tc.fixture+"/"+tc.pin, func(t *testing.T) {
			target := yarnTarget(t, tc.fixture)
			var manifest map[string]any
			if err := json.Unmarshal(get(t, filepath.Join(target, "package.json")), &manifest); err != nil {
				t.Fatal(err)
			}
			manifest["packageManager"] = tc.pin
			data, err := json.Marshal(manifest)
			if err != nil {
				t.Fatal(err)
			}
			put(t, filepath.Join(target, "package.json"), data)
			yarnScanner(t, fixture(t, filepath.Join("yarn", tc.fixture), "all.json"), 1, "")
			out := filepath.Join(t.TempDir(), "out")
			expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
			f := findings(t, out)
			p := yarnProject(t, f)
			limits := projectLimits(f, p)
			stated := slices.ContainsFunc(limits, func(l string) bool { return strings.HasPrefix(l, "packageManager ") })
			if p.Status != "audited" || stated != (tc.limit != "") || tc.limit != "" && !slices.Contains(limits, tc.limit) {
				t.Fatalf("project %s limits %q", p.Status, limits)
			}
		})
	}
}

// AC25: an osv-scanner.toml beside yarn.lock is copied beside the lockfile copy and named in
// limits; when the output omits a package the failure says the file may exclude it.
func TestYarnScannerConfig(t *testing.T) {
	parallel(t)
	raw := fixture(t, "yarn/v1-basic", "all.json")
	var output map[string]any
	if err := json.Unmarshal(raw, &output); err != nil {
		t.Fatal(err)
	}
	// Drop one package row: OSV-Scanner did not examine it.
	result := output["results"].([]any)[0].(map[string]any)
	packages := result["packages"].([]any)
	i := slices.IndexFunc(packages, func(row any) bool {
		p := row.(map[string]any)["package"].(map[string]any)
		return p["name"] == "wrappy"
	})
	if i < 0 {
		t.Fatal("fixture lacks wrappy")
	}
	result["packages"] = slices.Delete(packages, i, i+1)
	omitted, err := json.Marshal(output)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		raw    []byte
		status string
	}{{"complete", raw, "audited"}, {"omits a package", omitted, "failed"}} {
		t.Run(tc.name, func(t *testing.T) {
			target := yarnTarget(t, "v1-basic")
			put(t, filepath.Join(target, "osv-scanner.toml"), []byte("[[IgnoredVulns]]\nid = \"GHSA-0000-0000-0000\"\n"))
			setenv(t, "PATH", t.TempDir())
			log := fakeAuditTool(t, fakeTool{tool: "osv-scanner", version: "2.7.1", help: osvYarnHelp, raw: tc.raw, exit: 1,
				lock: "yarn.lock", requireConfig: true})
			out := filepath.Join(t.TempDir(), "out")
			code := 0
			if tc.status == "failed" {
				code = 3
			}
			expect(t, code, testEnv(), "run", "--target", target, "--out", out)
			f := findings(t, out)
			p := yarnProject(t, f)
			if p.Status != tc.status || !slices.Contains(projectLimits(f, p), yarnConfigLimit) {
				t.Fatalf("project %s %q limits %q", p.Status, p.Reason, projectLimits(f, p))
			}
			if tc.status == "failed" && (!strings.HasPrefix(p.Reason, "OSV-Scanner did not examine 1 locked packages") ||
				!strings.HasSuffix(p.Reason, "; osv-scanner.toml may exclude them") || len(p.Libraries) == 0) {
				t.Fatalf("reason %q", p.Reason)
			}
			if got := strings.TrimSpace(string(get(t, filepath.Join(filepath.Dir(log), "config")))); got != "config" {
				t.Fatalf("osv-scanner.toml was not beside the lockfile copy: %q", got)
			}
		})
	}
	// Without the file the same omission fails without the suffix.
	target := yarnTarget(t, "v1-basic")
	yarnScanner(t, omitted, 1, "")
	out := filepath.Join(t.TempDir(), "out")
	expect(t, 3, testEnv(), "run", "--target", target, "--out", out)
	if p := yarnProject(t, findings(t, out)); p.Status != "failed" || strings.Contains(p.Reason, "osv-scanner.toml") {
		t.Fatalf("project %s %q", p.Status, p.Reason)
	}
}

// AC18: the saved registry_public follows the project's Yarn settings and the declarations hold
// no registry URL. The settings themselves are covered by freshness.TestYarnRegistry.
func TestYarnRegistrySaved(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		rc     string
		public bool
	}{
		{"", true},
		{"npmRegistryServer: \"https://npm.example.test\"\n", false},
		{"npmScopes:\n  acme:\n    npmRegistryServer: \"https://npm.example.test\"\n", false},
	} {
		target := yarnTarget(t, "berry-basic")
		if tc.rc != "" {
			put(t, filepath.Join(target, ".yarnrc.yml"), []byte(tc.rc))
		}
		yarnScanner(t, fixture(t, "yarn/berry-basic", "all.json"), 1, "")
		out := filepath.Join(t.TempDir(), "out")
		expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
		data := get(t, filepath.Join(out, runManifest(t, out).Projects[0].YarnDeclarations.Path))
		d, err := yarnlock.ReadDeclarations(data)
		if err != nil || d.RegistryPublic != tc.public || bytes.Contains(data, []byte("example")) || bytes.Contains(data, []byte("://")) {
			t.Fatalf("%q: registry_public %v, declarations %s (%v)", tc.rc, d.RegistryPublic, data, err)
		}
	}
}

// D-8: a defaultProtocol other than npm: is stated. Yarn reads it from .yarnrc.yml in the home
// directory, the project's ancestors and the project, nearest winning, and from
// YARN_DEFAULT_PROTOCOL above them all. An unreadable .yarnrc.yml is stated as unknown, not as a
// change, and the lookup through npm: is still not tried. The project stays audited.
func TestYarnDefaultProtocol(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, home, ancestor, project, env string
		changed, unknown                   bool
	}{
		{name: "npm", project: "defaultProtocol: \"npm:\"\n"},
		{name: "patch", project: "defaultProtocol: \"patch:\"\n", changed: true},
		{name: "unreadable", project: "defaultProtocol: [\n", unknown: true},
		{name: "home", home: "defaultProtocol: \"patch:\"\n", changed: true},
		{name: "ancestor", ancestor: "defaultProtocol: \"patch:\"\n", changed: true},
		{name: "project nearer than home", home: "defaultProtocol: \"patch:\"\n", project: "defaultProtocol: \"npm:\"\n"},
		{name: "environment", project: "defaultProtocol: \"npm:\"\n", env: "patch:", changed: true},
		{name: "environment npm", project: "defaultProtocol: \"patch:\"\n", env: "npm:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := yarnTarget(t, "berry-basic")
			yarnScanner(t, fixture(t, "yarn/berry-basic", "all.json"), 1, "")
			for dir, content := range map[string]string{getenv(t, "HOME"): tc.home, filepath.Dir(target): tc.ancestor, target: tc.project} {
				if content != "" {
					put(t, filepath.Join(dir, ".yarnrc.yml"), []byte(content))
				}
			}
			if tc.env != "" {
				setenv(t, "YARN_DEFAULT_PROTOCOL", tc.env)
			}
			out := filepath.Join(t.TempDir(), "out")
			expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
			f := findings(t, out)
			p := yarnProject(t, f)
			limits := projectLimits(f, p)
			d, err := yarnlock.ReadDeclarations(get(t, filepath.Join(out, runManifest(t, out).Projects[0].YarnDeclarations.Path)))
			if err != nil {
				t.Fatal(err)
			}
			if p.Status != "audited" || slices.Contains(limits, yarnProtocolLimit) != tc.changed ||
				slices.Contains(limits, yarnProtocolUnknownLimit) != tc.unknown || d.DefaultProtocolChanged != (tc.changed || tc.unknown) {
				t.Errorf("%s limits %q, saved %v", p.Status, limits, d.DefaultProtocolChanged)
			}
		})
	}
}
