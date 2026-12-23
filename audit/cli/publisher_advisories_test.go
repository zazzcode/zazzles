package cli

import (
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/publisher"
)

// publishers answers registry address lookups and GitHub advisory requests, and records them.
type publishers struct {
	mu       sync.Mutex
	requests []*http.Request
	// advisories holds the recorded answer of a repository; any other has no advisory.
	advisories map[string][]byte
}

func (p *publishers) RoundTrip(req *http.Request) (*http.Response, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.requests = append(p.requests, req)
	reply := func(status int, body string) (*http.Response, error) {
		return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}, nil
	}
	path := strings.Trim(req.URL.Path, "/")
	switch req.URL.Host {
	case "api.github.com":
		name := strings.TrimSuffix(strings.TrimPrefix(path, "repos/"), "/security-advisories")
		if body, ok := p.advisories[name]; ok {
			return reply(200, string(body))
		}
		return reply(200, "[]")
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
	return slices.ContainsFunc(p.requests, func(req *http.Request) bool { return strings.Contains(req.URL.Path, name) })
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

	if strings.Contains(got.stdout+got.stderr, token) {
		t.Error("the output holds the token")
	}
	for _, dir := range []string{out, cache} {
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
