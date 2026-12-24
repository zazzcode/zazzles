package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

// publishers answers registry address lookups and GitHub advisory requests, and records them.
type publishers struct {
	mu       sync.Mutex
	requests []*http.Request
	// advisories holds the recorded answer of a repository; any other has no advisory.
	advisories map[string][]byte
	// osv is OSV's answer for an advisory ID, 404 when nil; down makes GitHub fail.
	osv  func(id string) (int, []byte)
	down bool
	// refused makes GitHub refuse the token.
	refused bool
	// releases are the published versions of a package, for a run that evaluates targets.
	releases map[string][]string
}

// published answers a registry's document of a package with releases.
func (p *publishers) published(host, path string) []byte {
	name := strings.TrimSuffix(strings.TrimPrefix(path, "p2/"), ".json")
	if host == "pypi.org" {
		name = strings.Split(path, "/")[1]
	}
	versions, ok := p.releases[name]
	if !ok {
		return nil
	}
	npm, files, packagist, document := map[string]any{}, map[string]any{}, []any{}, map[string]any{}
	for _, v := range versions {
		npm[v] = map[string]any{"name": name, "version": v, "dist": map[string]string{"tarball": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + v + ".tgz"}}
		files[v] = []any{map[string]any{"filename": name + "-" + v + "-py3-none-any.whl", "requires_python": "", "yanked": false, "digests": map[string]string{"sha256": strings.Repeat("a", 64)}}}
		packagist = append([]any{map[string]any{"name": name, "version": v, "require": map[string]string{}}}, packagist...)
	}
	switch host {
	case "registry.npmjs.org":
		document = map[string]any{"name": name, "versions": npm}
	case "pypi.org":
		info := map[string]any{"name": name, "requires_dist": []string{}, "project_urls": map[string]string{"Source": "https://github.com/pypi/" + name}}
		document = map[string]any{"info": info, "releases": files}
		if parts := strings.Split(path, "/"); len(parts) == 4 {
			info["version"] = parts[2]
			document = map[string]any{"info": info, "urls": files[parts[2]]}
		}
	default:
		document = map[string]any{"minified": "composer/2.0", "packages": map[string]any{name: packagist}}
	}
	data, _ := json.Marshal(document)
	return data
}

func (p *publishers) RoundTrip(req *http.Request) (*http.Response, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.requests = append(p.requests, req)
	reply := func(status int, body string) (*http.Response, error) {
		return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}, nil
	}
	path := strings.Trim(req.URL.Path, "/")
	if body := p.published(req.URL.Host, path); body != nil {
		return reply(200, string(body))
	}
	switch req.URL.Host {
	case "api.github.com":
		if p.refused {
			// An answer can repeat what was sent; it must not reach any file.
			return reply(401, req.Header.Get("Authorization"))
		}
		if p.down {
			return reply(400, "")
		}
		name := strings.TrimSuffix(strings.TrimPrefix(path, "repos/"), "/security-advisories")
		if body, ok := p.advisories[name]; ok {
			return reply(200, string(body))
		}
		return reply(200, "[]")
	case "api.osv.dev":
		if p.osv != nil {
			status, body := p.osv(strings.TrimPrefix(path, "v1/vulns/"))
			return reply(status, string(body))
		}
	case "registry.npmjs.org":
		name := strings.TrimSuffix(path, "/latest")
		repository := "npm/" + strings.NewReplacer("@", "", "/", "-").Replace(name)
		return reply(200, fmt.Sprintf(`{"name":%q,"repository":{"type":"git","url":"git+https://github.com/%s.git"}}`, name, repository))
	case "pypi.org":
		name := strings.Split(path, "/")[1]
		return reply(200, fmt.Sprintf(`{"info":{"name":%q,"project_urls":{"Homepage":"https://example.com","Source":"https://github.com/pypi/%s"}},"releases":{}}`, name, name))
	}
	return reply(404, "")
}

func (p *publishers) env() Env {
	env := testEnv()
	env.advisoryTransport, env.packageTransport = p, p
	env.publicPyPIDefaults = func(string) bool { return true }
	return env
}

func (p *publishers) asked(name string) bool {
	return slices.ContainsFunc(p.requests, func(req *http.Request) bool { return strings.Contains(req.URL.String(), name) })
}

// checkPublishers ingests a fixture with --publisher-advisories and returns the saved check.
func checkPublishers(t *testing.T, env Env, fixture string, args ...string) (publisher.Saved, string, cliResult) {
	t.Helper()
	dir := t.TempDir()
	target, out := cloneFixture(t, dir, fixture), filepath.Join(dir, "out")
	for i, arg := range args {
		if strings.HasSuffix(arg, ".json") {
			args[i] = filepath.Join(target, arg)
		}
	}
	if strings.HasPrefix(fixture, "composer/") {
		put(t, filepath.Join(dir, "empty.json"), []byte(`{"advisories":[],"abandoned":[]}`))
		args = []string{"--composer-all", filepath.Join(dir, "empty.json"), "--composer-prod", filepath.Join(dir, "empty.json")}
	}
	got := invoke(ownEnv(t, env), append([]string{"ingest", "--target", target, "--out", out, "--sources", "osv", "--publisher-advisories"}, args...)...)
	saved, err := publisher.Load(get(t, filepath.Join(out, "raw", "publisher-advisories.json")))
	if err != nil {
		t.Fatalf("%v\n%s", err, got.stderr)
	}
	return saved, out, got
}

func TestPublisherMap(t *testing.T) {
	parallel(t)
	p := &publishers{advisories: map[string][]byte{"symfony/symfony": get(t, "../testdata/publisher/symfony.json")}}
	saved, out, got := checkPublishers(t, p.env(), "composer/vuln-symfony")
	byName := map[string]publisher.Package{}
	for _, pkg := range saved.Packages {
		byName[pkg.Name] = pkg
	}
	want := []string{"symfony/http-foundation", "symfony/symfony"}
	if pkg := byName["symfony/http-foundation"]; pkg.State != publisher.Checked || !slices.Equal(pkg.Repositories, want) {
		t.Errorf("symfony/http-foundation: %+v", pkg)
	}
	if pkg := byName["doctrine/dbal"]; !slices.Equal(pkg.Repositories, []string{"doctrine/dbal"}) {
		t.Errorf("doctrine/dbal: %+v", pkg)
	}
	if len(saved.Packages) != 131 || !strings.Contains(got.stderr, "Publisher advisories: done, 131 of 131 public packages checked.") {
		t.Errorf("%d packages; %s", len(saved.Packages), got.stderr)
	}
	i := slices.IndexFunc(saved.Repositories, func(r publisher.Repository) bool { return r.Name == "symfony/symfony" })
	if len(saved.Repositories[i].Advisories) != 10 {
		t.Errorf("%d advisories of symfony/symfony", len(saved.Repositories[i].Advisories))
	}

	// The saved answers replay offline with the same bytes, and a changed file is refused.
	replay := testEnv()
	replay.advisoryTransport, replay.packageTransport = failingTransport(t), failingTransport(t)
	again := filepath.Join(t.TempDir(), "again")
	expect(t, got.code, replay, "ingest", "--raw", out, "--out", again)
	const file = "raw/publisher-advisories.json"
	if string(get(t, filepath.Join(out, file))) != string(get(t, filepath.Join(again, file))) {
		t.Error("the replay changed the saved answers")
	}
	expect(t, got.code, replay, "enrich", "--out", again, "--offline")
	if string(get(t, filepath.Join(out, file))) != string(get(t, filepath.Join(again, file))) || runManifest(t, again).PublisherAdvisories == nil {
		t.Error("enrich did not keep the saved answers")
	}
	put(t, filepath.Join(out, file), []byte(strings.Replace(string(get(t, filepath.Join(out, file))), "5.4.59", "5.4.58", 1)))
	if changed := expect(t, 3, replay, "ingest", "--raw", out, "--out", filepath.Join(t.TempDir(), "changed")); !strings.Contains(changed.stderr, "digest mismatch") {
		t.Errorf("changed answers: %s", changed.stderr)
	}
	for _, args := range [][]string{{"ingest", "--raw", again, "--out", out + "2"}, {"enrich", "--out", again}} {
		expect(t, 2, replay, append(args, "--publisher-advisories")...)
	}
}

// Every locked entry is looked up, listed as not public, or leaves a gap.
func TestPublisherInventory(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		fixture   string
		args      []string
		packages  int
		notPublic []string
		gap       string
	}{
		{"npm/mixed", []string{"--npm-all", "all.json", "--npm-prod", "prod.json"}, 57, nil, ""},
		{"pnpm/workspace-services", []string{"--pnpm-all", "all.json", "--pnpm-prod", "prod.json"}, 3, nil, ""},
		{"osv-scanner/uv", []string{"--osv-python", "audit.json"}, 2, nil, ""},
		// A lock version Audit does not know may hold more than what is listed.
		{"osv-scanner/poetry", []string{"--osv-python", "audit.json"}, 2, nil, publisher.InventoryPartial},
		{"yarn/v1-basic", []string{"--osv-yarn", "all.json"}, 14, nil, ""},
		{"yarn/berry-basic", []string{"--osv-yarn", "all.json"}, 21, []string{"is-number"}, ""},
		{"yarn/berry-local", []string{"--osv-yarn", "all.json"}, 8, nil, publisher.InventoryPartial},
		{"yarn/v1-sources", []string{"--osv-yarn", "all.json"}, 12, []string{"inherits", "is-number"}, publisher.InventoryPartial},
		{"npm/mixed", []string{"--npm-all", "all.json", "--npm-prod", "all.json"}, 0, nil, publisher.ProjectNotAudited},
	} {
		saved, _, got := checkPublishers(t, (&publishers{}).env(), tc.fixture, tc.args...)
		var private []string
		for _, p := range saved.NotPublic {
			private = append(private, p.Name)
		}
		gap := ""
		if len(saved.Gaps) > 0 {
			gap = saved.Gaps[0].Reason
		}
		if len(saved.Packages) != tc.packages || !slices.Equal(private, tc.notPublic) || gap != tc.gap {
			t.Errorf("%s: %d packages, not public %v, gap %q\n%s", tc.fixture, len(saved.Packages), private, gap, got.stderr)
		}
		for _, p := range saved.Packages {
			if p.State != publisher.Checked {
				t.Errorf("%s: %+v", tc.fixture, p)
			}
		}
	}
}

func TestPublisherPrivacy(t *testing.T) {
	parallel(t)
	const token = "made_up_token"
	setenv(t, publisher.TokenVar, token)
	cache := filepath.Join(t.TempDir(), "cache")

	// inherits comes from git and is-number from another registry.
	p := &publishers{}
	_, out, got := checkPublishers(t, p.env(), "yarn/v1-sources", "--osv-yarn", "all.json", "--cache-dir", cache)
	if p.asked("inherits") || p.asked("is-number") || !p.asked("minimist") {
		t.Error("a package that is not public was asked for, or a public one was not")
	}
	for _, req := range p.requests {
		if sent := strings.Contains(fmt.Sprint(req.Header), token); sent != (req.URL.Host == "api.github.com") || strings.Contains(req.URL.String(), token) {
			t.Errorf("%s: token sent %v", req.URL.Host, sent)
		}
	}

	// With a private registry in the project's own settings nothing is public.
	private := &publishers{}
	target := cloneFixture(t, t.TempDir(), "yarn/v1-basic")
	put(t, filepath.Join(target, ".npmrc"), []byte("registry=https://npm.example.com/\n"))
	privateOut := filepath.Join(t.TempDir(), "out")
	invoke(ownEnv(t, private.env()), "ingest", "--target", target, "--out", privateOut, "--sources", "osv", "--publisher-advisories",
		"--osv-yarn", filepath.Join(target, "all.json"))
	if slices.ContainsFunc(private.requests, func(req *http.Request) bool { return req.URL.Host != "api.osv.dev" }) {
		t.Errorf("%d requests for a project with a private registry", len(private.requests))
	}
	if saved, err := publisher.Load(get(t, filepath.Join(privateOut, "raw", "publisher-advisories.json"))); err != nil || len(saved.Packages) != 0 || len(saved.NotPublic) == 0 {
		t.Errorf("%v, %d packages", err, len(saved.Packages))
	}

	// GitHub refuses the token: the message, the digest, the summary and the report say so, and none
	// of them holds it.
	refusing := &publishers{refused: true}
	_, refusedOut, refused := checkPublishers(t, refusing.env(), "yarn/v1-sources", "--osv-yarn", "all.json")
	const plain = "GitHub refused the token in ZAZZLES_AUDIT_GITHUB_TOKEN (HTTP 401), so "
	const todo = "not checked. Renew the token or unset the variable, then run Audit again."
	if !strings.Contains(refused.stderr, plain) || !strings.Contains(refused.stderr, todo) {
		t.Errorf("notice: %s", refused.stderr)
	}
	for _, name := range []string{"report.html", digestName, "summary.md"} {
		text := string(get(t, filepath.Join(refusedOut, name)))
		for _, want := range []string{"GitHub refused the token", "Renew the token or unset the variable", "This check stopped early."} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: no %q", name, want)
			}
		}
	}

	if strings.Contains(got.stdout+got.stderr+refused.stdout+refused.stderr, token) {
		t.Error("the output holds the token")
	}
	for _, dir := range []string{out, refusedOut, cache} {
		files := 0
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			files++
			data, err := os.ReadFile(path)
			if strings.Contains(string(data), token) {
				t.Errorf("%s holds the token", d.Name())
			}
			return err
		})
		if err != nil || files == 0 {
			t.Fatalf("%v, %d files", err, files)
		}
	}
}

// checkInputs ingests a project written for the test.
func checkInputs(t *testing.T, env Env, files map[string]string, args ...string) (publisher.Saved, string) {
	t.Helper()
	dir := t.TempDir()
	target, out := filepath.Join(dir, "app"), filepath.Join(dir, "out")
	for name, content := range files {
		put(t, filepath.Join(target, name), []byte(content))
	}
	args = slices.Clone(args)
	for i := 1; i < len(args); i += 2 {
		selector, file, _ := strings.Cut(args[i], "=")
		args[i] = selector + "=" + filepath.Join(target, file)
	}
	got := invoke(ownEnv(t, env), append([]string{"ingest", "--target", target, "--out", out, "--sources", "osv", "--publisher-advisories"}, args...)...)
	if status := findings(t, out).Projects[0]; status.Status != "audited" && !partlyAudited(status) {
		t.Fatalf("%s: %s\n%s", status.Status, status.Reason, got.stderr)
	}
	saved, err := publisher.Load(get(t, filepath.Join(out, "raw", "publisher-advisories.json")))
	if err != nil {
		t.Fatalf("%v\n%s", err, got.stderr)
	}
	return saved, out
}

// A flat Python input can hold pins the copy graph leaves out: with extras, or with a marker that
// needs an unknown interpreter. They are looked up. An entry that is no registry package leaves a
// gap, also in an npm lockfile. So does a scope or a group of packages that is not read.
func TestPublisherUnlistedEntries(t *testing.T) {
	parallel(t)
	const clean = `{"dependencies":[],"fixes":[]}`
	npm := func(lib string) map[string]string {
		return map[string]string{"package.json": `{"name":"app"}`,
			"a.json": `{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"info":0,"low":0,"moderate":0,"high":0,"critical":0,"total":0}}}`,
			"package-lock.json": `{"lockfileVersion":3,"packages":{"":{"dependencies":{"ms":"^2","lib":"file:` + lib + `"}},
				"node_modules/lib":{"resolved":"` + lib + `","link":true},"` + lib + `":{"version":"1.0.0"},
				"node_modules/ms":{"version":"2.1.3","resolved":"https://registry.npmjs.org/ms/-/ms-2.1.3.tgz"}}}`}
	}
	optional := npm("../lib")
	optional["package-lock.json"] = strings.Replace(optional["package-lock.json"], `,"lib":"file:../lib"}`, `},"optionalDependencies":{"lib":"file:../lib"}`, 1)
	uv := func(entries string) map[string]string {
		return map[string]string{"a.json": `{"results":[]}`, "uv.lock": "version = 1\n" + entries + `
			[[package]]
			name = "idna"
			version = "3.7"
			source = { registry = "https://pypi.org/simple" }
			[[package]]
			name = "app"
			version = "0.1.0"
			source = { virtual = "." }`}
	}
	const vendored = `
			[manifest]
			members = ["app", "lib"]
			[[package]]
			name = "lib"
			version = "1.0.0"
			source = { editable = "lib" }
			[[package]]
			name = "six"
			source = { editable = "vendor/six" }`
	const pdm = `
			[metadata]
			groups = ["default", "socks"]
			lock_version = "4.5.0"
			[[metadata.targets]]
			requires_python = ">=3.9"
			[[package]]
			name = "idna"
			version = "3.7"
			groups = ["default"]
			[[package]]
			name = "pysocks"
			version = "1.7.1"
			groups = ["socks"]`
	for _, tc := range []struct {
		name      string
		files     map[string]string
		args      []string
		want      string
		gap       bool
		notPublic int
	}{
		{"requirements", map[string]string{"requirements.txt": "idna==3.7\nuvicorn[standard]==0.30.0\ncolorama==0.4.6 ; sys_platform == 'win32'\n", "a.json": clean},
			[]string{"--pip-all", ".=a.json"}, "colorama idna uvicorn", false, 0},
		{"empty input", map[string]string{"requirements-dev.txt": "# none\n", "requirements.txt": "idna==3.7\n", "a.json": clean},
			[]string{"--pip-all", ".::requirements-dev.txt=a.json", "--pip-all", ".::requirements.txt=a.json"}, "idna", false, 0},
		{"lines that were not audited", map[string]string{"requirements.txt": "idna==3.7\nown @ git+https://git.example.com/own.git\nsix>=1.16\n", "a.json": clean},
			[]string{"--pip-all", ".=a.json"}, "idna", true, 0},
		{"space in a pin", map[string]string{"requirements.txt": "idna==3.7\nsix== 1.16.0\n", "a.json": clean},
			[]string{"--pip-all", ".=a.json"}, "idna", true, 0},
		{"unreadable marker", map[string]string{"requirements.txt": "idna==3.7\nsix==1.16.0 ; a:b\n", "a.json": clean},
			[]string{"--pip-all", ".=a.json"}, "idna", true, 0},
		{"Pipfile.lock", map[string]string{"a.json": `{"results":[]}`, "Pipfile.lock": `{"_meta":{"pipfile-spec":6,"sources":[{"name":"pypi","url":"https://pypi.org/simple","verify_ssl":true}]},
			"default":{"idna":{"version":"==3.7","index":"pypi","markers":"python_version >= '3.5'"},"requests":{"version":"==2.32.0","extras":["socks"]}},"develop":{}}`},
			[]string{"--osv-python", ".=a.json"}, "idna requests", false, 0},
		{"Pipfile.lock with git", map[string]string{"a.json": `{"results":[]}`, "Pipfile.lock": `{"_meta":{"pipfile-spec":6,"sources":[{"name":"pypi","url":"https://pypi.org/simple","verify_ssl":true}]},
			"default":{"idna":{"version":"==3.7"},"own":{"git":"https://git.example.com/own.git","ref":"abc"}},"develop":{}}`},
			[]string{"--osv-python", ".=a.json"}, "idna", true, 0},
		{"Pipfile.lock with another group", map[string]string{"a.json": `{"results":[]}`, "Pipfile.lock": `{"_meta":{"pipfile-spec":6,"sources":[{"name":"pypi","url":"https://pypi.org/simple","verify_ssl":true}]},
			"default":{"idna":{"version":"==3.7"}},"develop":{},"docs":{"sphinx":{"version":"==8.0.0"}}}`},
			[]string{"--osv-python", ".=a.json"}, "idna", true, 0},
		{"include that was not read", map[string]string{"requirements.txt": "own==1.0.0\n-r ../shared.txt\n", "a.json": clean},
			[]string{"--pip-all", ".=a.json"}, "", true, 1},
		{"pin of a package from git", map[string]string{"requirements.txt": "idna==3.7\nOwn==1.0.0\nown @ git+https://git.example.com/own.git\n", "a.json": clean},
			[]string{"--pip-all", ".=a.json"}, "idna", true, 1},
		{"included file beside an include that was not read", map[string]string{"requirements.txt": "-r base.txt\n-r ../shared.txt\n", "base.txt": "own==1.0.0\n", "a.json": clean},
			[]string{"--pip-all", ".::requirements.txt=a.json", "--pip-all", ".::base.txt=a.json"}, "", true, 1},
		{"included file of a file with another index", map[string]string{"requirements.txt": "--extra-index-url https://pypi.example.com/simple\n-r base.txt\n", "base.txt": "own==1.0.0\n", "a.json": clean},
			[]string{"--pip-all", ".::requirements.txt=a.json", "--pip-all", ".::base.txt=a.json"}, "", false, 1},
		{"pin in one file and git in another", map[string]string{"requirements-dev.txt": "idna==3.7\nown @ git+https://git.example.com/own.git\n", "requirements.txt": "own==1.0.0\n", "a.json": clean},
			[]string{"--pip-all", ".::requirements-dev.txt=a.json", "--pip-all", ".::requirements.txt=a.json"}, "idna", true, 1},
		{"compiled file without the index of its source", map[string]string{"requirements.in": "--extra-index-url https://pypi.example.com/simple\nsix==1.16.0\nOwn>=1\n", "requirements.txt": "own==1.0.0\nown-core==1.0.0\n", "a.json": clean},
			[]string{"--pip-all", ".::requirements.in=a.json", "--pip-all", ".::requirements.txt=a.json"}, "", true, 3},
		{"pin in one file and a range in another", map[string]string{"requirements.in": "six==1.16.0\nidna>=3\n", "requirements.txt": "idna==3.7\n", "a.json": clean},
			[]string{"--pip-all", ".::requirements.in=a.json", "--pip-all", ".::requirements.txt=a.json"}, "idna six", true, 0},
		{"another index", map[string]string{"requirements.txt": "--extra-index-url https://pypi.example.com/simple\nown==1.0.0\n", "a.json": clean},
			[]string{"--pip-all", ".=a.json"}, "", false, 1},
		{"another index in pyproject.toml", map[string]string{"requirements.txt": "own==1.0.0\n", "a.json": clean,
			"pyproject.toml": "[[tool.uv.index]]\nurl = \"https://pypi.example.com/simple\"\n"}, []string{"--pip-all", ".=a.json"}, "", false, 1},
		{"Pipfile.lock with another index", map[string]string{"a.json": `{"results":[]}`, "Pipfile.lock": `{"_meta":{"pipfile-spec":6,"sources":[{"name":"pypi","url":"https://pypi.org/simple","verify_ssl":true},
			{"name":"own","url":"https://pypi.example.com/simple","verify_ssl":true}]},"default":{"own":{"version":"==1.0.0","index":"own"},"idna":{"version":"==3.7","index":"pypi"},"open":{"version":"==1.0.0"}},"develop":{}}`},
			[]string{"--osv-python", ".=a.json"}, "idna", false, 2},
		{"uv", uv(""), []string{"--osv-python", ".=a.json"}, "idna", false, 0},
		{"uv vendored", uv(vendored + "\nversion = \"1.16.0\""), []string{"--osv-python", ".=a.json"}, "idna", false, 1},
		{"uv vendored without version", uv(vendored), []string{"--osv-python", ".=a.json"}, "idna", true, 0},
		{"uv dev scope", uv(""), []string{"--osv-python", ".=a.json", "--scope=dev"}, "", true, 0},
		{"optional group in prod scope", map[string]string{"a.json": `{"results":[]}`, "pdm.lock": pdm},
			[]string{"--osv-python", ".=a.json", "--scope=prod"}, "idna pysocks", false, 0},
		{"marker that excludes", map[string]string{"a.json": `{"results":[]}`, "Pipfile.lock": `{"_meta":{"pipfile-spec":6,"requires":{"python_full_version":"3.12.1"},
			"sources":[{"name":"pypi","url":"https://pypi.org/simple","verify_ssl":true}]},"default":{"idna":{"version":"==3.7"},"tomli":{"version":"==2.0.1","markers":"python_version < '3.11'"}},"develop":{}}`},
			[]string{"--osv-python", ".=a.json"}, "idna tomli", false, 0},
		{"marker that excludes in pdm.lock", map[string]string{"a.json": `{"results":[]}`, "pdm.lock": strings.Replace(pdm, `">=3.9"`, `"==3.12.1"`, 1) + `
			[[package]]
			name = "tomli"
			version = "2.0.1"
			groups = ["default"]
			marker = "python_version < '3.11'"`}, []string{"--osv-python", ".=a.json"}, "idna pysocks tomli", false, 0},
		{"pdm.lock with git", map[string]string{"a.json": `{"results":[]}`, "pdm.lock": pdm + `
			[[package]]
			name = "own"
			version = "1.0.0"
			git = "https://git.example.com/own.git"
			revision = "abc"
			groups = ["default"]`}, []string{"--osv-python", ".=a.json"}, "idna pysocks", false, 1},
		{"pdm.lock in dev scope without groups", map[string]string{"a.json": `{"results":[]}`, "pdm.lock": pdm + `
			[[package]]
			name = "six"
			version = "1.16.0"`}, []string{"--osv-python", ".=a.json", "--scope=dev"}, "pysocks", true, 0},
		{"older index setting in pyproject.toml", map[string]string{"requirements.txt": "own==1.0.0\n", "a.json": clean,
			"pyproject.toml": "[tool.uv.pip]\nextra-index-url = [\"https://pypi.example.com/simple\"]\n"}, []string{"--pip-all", ".=a.json"}, "", false, 1},
		{"pip-tools index with underscores", map[string]string{"requirements.txt": "own==1.0.0\n", "a.json": clean,
			"pyproject.toml": "[tool.pip-tools]\nextra_index_url = [\"https://pypi.example.com/simple\"]\n"}, []string{"--pip-all", ".=a.json"}, "", false, 1},
		{"pip-tools index in pip arguments", map[string]string{"requirements.txt": "own==1.0.0\n", "a.json": clean,
			"pyproject.toml": "[tool.pip-tools.compile]\npip-args = \"--extra-index-url https://pypi.example.com/simple\"\n"}, []string{"--pip-all", ".=a.json"}, "", false, 1},
		{"npm optional link outside", optional, []string{"--npm-all", ".=a.json", "--npm-prod", ".=a.json"}, "ms", true, 0},
		{"npm link", npm("lib"), []string{"--npm-all", ".=a.json", "--npm-prod", ".=a.json"}, "ms", true, 0},
		{"npm link outside", npm("../lib"), []string{"--npm-all", ".=a.json", "--npm-prod", ".=a.json"}, "ms", true, 0},
	} {
		saved, _ := checkInputs(t, (&publishers{}).env(), tc.files, tc.args...)
		var names []string
		for _, p := range saved.Packages {
			names = append(names, p.Name)
		}
		if got := strings.Join(names, " "); got != tc.want || (len(saved.Gaps) > 0) != tc.gap || len(saved.NotPublic) != tc.notPublic {
			t.Errorf("%s: %s, not public %v, gaps %v", tc.name, got, saved.NotPublic, saved.Gaps)
		}
	}
}

// lockNames matches the name of each entry in the text of a lockfile, apart from Audit's readers.
var lockNames = map[string]*regexp.Regexp{
	"npm":              regexp.MustCompile(`(?m)^\s*"(?:[^"]*/)?node_modules/((?:@[^"/]+/)?[^"/]+)": ?\{`),
	"pnpm":             regexp.MustCompile(`(?m)^  '?(@?[^@\s:']+)@[^\s:]+:`),
	"yarn":             regexp.MustCompile(`(?m)^"?(@?[^@\s"#]+)@.*:\n  version "|^  resolution: "(@?[^@"]+)@(?:npm|patch|file|link|portal|https?|git)\b`),
	"php":              regexp.MustCompile(`(?m)^ {12}"name": "([^"]+/[^"]+)"`),
	"Pipfile.lock":     regexp.MustCompile(`(?:[{,]|^ {8})\s*"([^"]+)": ?\{[^{}]*"version": ?"==`),
	"requirements.txt": regexp.MustCompile(`(?m)^([\w.-]+)(?:\[[^\]]*\])?==`),
	"TOML":             regexp.MustCompile(`(?m)^\[\[packages?\]\]\nname = "([^"]+)"`),
}

// Each entry of every lockfile under testdata is listed, or the project has a gap. Nothing is left
// out of both the prod and the dev scope without one.
func TestPublisherLockedEntries(t *testing.T) {
	parallel(t)
	// The projects themselves, a workspace member, a package of pnpm's own document, and aliases of
	// packages that are listed.
	other := []string{"uv-lockfiles", "zz-app", "zazzles-fixture-unbound", "legacy-app", "zz-boot", "legacy-qs", "my-ms", "@my/ms-types"}
	seen := map[string]int{}
	err := filepath.WalkDir("../testdata", func(file string, d fs.DirEntry, err error) error {
		name := filepath.Base(file)
		if err != nil || !run.PythonLock(name) && !slices.Contains([]string{"package-lock.json", "pnpm-lock.yaml", "yarn.lock", "composer.lock", "requirements.txt"}, name) {
			return err
		}
		target := t.TempDir()
		if err := os.CopyFS(target, os.DirFS(filepath.Dir(file))); err != nil {
			return err
		}
		installed := func(scope string) (map[string]bool, string, bool) {
			env := (&publishers{}).env()
			b := newBundle(target, commonFlags{scope: scope}, run.Detect(target, ""), env.Now(), "external")
			i := slices.IndexFunc(b.Manifest.Projects, func(p projectRun) bool { return p.Project.Dir == "." && p.Project.Status == "" })
			if i < 0 || b.ingestProject(i, target, map[string]string{}, map[string]string{}) != nil {
				return nil, "", false
			}
			b.captureRecommendationInputs(target, enrichmentFlags{publisher: true}, env)
			packages, complete := b.installedPackages(i, scope)
			names := map[string]bool{}
			for _, p := range packages {
				names[p.Name] = true
			}
			return names, b.Manifest.Projects[i].Project.Ecosystem, complete
		}
		all, ecosystem, complete := installed("all")
		prod, _, prodComplete := installed("prod")
		dev, _, devComplete := installed("dev")
		pattern := lockNames[ecosystem]
		if ecosystem == "python" {
			if pattern = lockNames[name]; pattern == nil {
				pattern = lockNames["TOML"]
			}
		}
		if ecosystem == "" {
			return nil
		}
		for _, m := range pattern.FindAllStringSubmatch(string(get(t, file)), -1) {
			seen[name]++
			entry := strings.Join(m[1:], "")
			if ecosystem == "python" {
				entry = model.PythonPackage(entry)
			}
			if !slices.Contains(other, entry) && (complete && !all[entry] || prodComplete && devComplete && !prod[entry] && !dev[entry]) {
				t.Errorf("%s: %s is neither listed nor a gap", file, entry)
			}
		}
		return nil
	})
	if err != nil || len(seen) != 10 {
		t.Errorf("%v, entries read: %v", err, seen)
	}
}

// The time of the lookups counts as advisories, not also as the native audit.
func TestPublisherTiming(t *testing.T) {
	parallel(t)
	var ms atomic.Int64
	p := &publishers{}
	env := p.env()
	start := env.Now()
	env.Now = func() time.Time { return start.Add(time.Duration(ms.Load()) * time.Millisecond) }
	env.advisoryTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		ms.Add(10)
		return p.RoundTrip(req)
	})
	_, out, _ := checkPublishers(t, env, "osv-scanner/uv", "--osv-python", "audit.json")
	for _, phase := range runManifest(t, out).Timings.Phases {
		if phase.Name == "native_audit" && phase.MS != 0 || phase.Name == "advisories" && phase.MS == 0 {
			t.Errorf("%s took %d ms", phase.Name, phase.MS)
		}
	}
}
