package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
)

// A run asks npm for no address that a full document of the same run holds, and OSV for no advisory
// by its number that a package's list of the same run holds. The publishers' answers and the
// advisory details are those of a run whose documents and lists do not hold them.
func TestEachFactFetchedOnce(t *testing.T) {
	parallel(t)
	fakeTools(t, "pnpm")
	target := cloneFixture(t, t.TempDir(), "pnpm/vuln-nextjs")
	lists := map[string][]json.RawMessage{}
	for name, data := range fixtureServices(t).entries {
		var record struct {
			Affected []struct {
				Package struct{ Name, Ecosystem string }
			}
		}
		if !strings.HasPrefix(name, "osv/") || !strings.HasSuffix(name, ".json") || json.Unmarshal(data, &record) != nil {
			continue
		}
		var names []string
		for _, a := range record.Affected {
			if a.Package.Ecosystem == "npm" && !slices.Contains(names, a.Package.Name) {
				names = append(names, a.Package.Name)
				lists[a.Package.Name] = append(lists[a.Package.Name], data)
			}
		}
	}
	type result struct {
		documents, addresses, listed, byNumber map[string]bool
		saved                                  publisher.Saved
		findings                               model.Findings
		out                                    string
	}
	run := func(hold bool) result {
		r := result{map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, publisher.Saved{}, model.Findings{}, filepath.Join(t.TempDir(), "out")}
		stubs := newAuditStubs(t)
		env := stubs.env()
		env.fetchWorkers = 1
		reply := func(status int, body []byte) (*http.Response, error) {
			return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(body))}, nil
		}
		serve := adviceTransport(func(req *http.Request) (*http.Response, error) {
			stubs.mu.Lock()
			defer stubs.mu.Unlock()
			path := strings.TrimPrefix(req.URL.Path, "/")
			switch {
			case req.URL.Host == "api.github.com":
				return reply(200, []byte("[]"))
			case req.URL.Host == "registry.npmjs.org":
				name, latest := strings.CutSuffix(path, "/latest")
				release := map[string]any{"name": name, "version": "99.0.0", "repository": "github:npm/" + strings.NewReplacer("@", "", "/", "-").Replace(name)}
				if latest {
					r.addresses[name] = true
					data, _ := json.Marshal(release)
					return reply(200, data)
				}
				r.documents[name] = true
				document := map[string]any{"name": name, "versions": map[string]any{"99.0.0": release}}
				if hold {
					document["dist-tags"] = map[string]string{"latest": "99.0.0"}
				}
				data, _ := json.Marshal(document)
				return reply(200, data)
			case path == "v1/query":
				if !hold {
					return reply(500, nil)
				}
				var query struct{ Package struct{ Name string } }
				_ = json.NewDecoder(req.Body).Decode(&query)
				for _, record := range lists[query.Package.Name] {
					var v struct{ ID string }
					_ = json.Unmarshal(record, &v)
					r.listed[v.ID] = true
				}
				data, _ := json.Marshal(map[string]any{"vulns": lists[query.Package.Name]})
				return reply(200, data)
			case strings.HasPrefix(path, "v1/vulns/"):
				r.byNumber[strings.TrimPrefix(path, "v1/vulns/")] = true
			}
			return stubs.services.RoundTrip(req)
		})
		env.advisoryTransport, env.packageTransport = serve, serve
		expect(t, 0, env, "run", "--target", target, "--out", r.out, "--remediation-facts", "--package-freshness", "--publisher-advisories")
		var err error
		if r.saved, err = publisher.Load(get(t, filepath.Join(r.out, "raw", "publisher-advisories.json"))); err != nil {
			t.Fatal(err)
		}
		r.findings = findings(t, r.out)
		return r
	}
	both := func(a, b map[string]bool) (names []string) {
		for _, name := range slices.Sorted(maps.Keys(a)) {
			if b[name] {
				names = append(names, name)
			}
		}
		return names
	}
	twice, once := run(false), run(true)
	if len(both(twice.documents, twice.addresses)) == 0 || len(once.documents) == 0 || len(once.addresses) == 0 {
		t.Fatalf("%d documents, %d addresses", len(once.documents), len(once.addresses))
	}
	if names := both(once.documents, once.addresses); len(names) != 0 {
		t.Errorf("npm was asked twice for %v", names)
	}
	if len(once.listed) == 0 || len(both(twice.byNumber, once.listed)) == 0 {
		t.Fatalf("%d advisories in lists", len(once.listed))
	}
	if ids := both(once.byNumber, once.listed); len(ids) != 0 {
		t.Errorf("OSV was asked twice for %v", ids)
	}
	same := func(what string, a, b any) {
		t.Helper()
		x, _ := json.Marshal(a)
		y, _ := json.Marshal(b)
		if !bytes.Equal(x, y) {
			t.Errorf("%s differ", what)
		}
	}
	same("publishers' answers", twice.saved, once.saved)
	same("findings", twice.findings.Projects[0].Libraries, once.findings.Projects[0].Libraries)

	replay := testEnv()
	replay.advisoryTransport, replay.packageTransport = failingTransport(t), failingTransport(t)
	again := filepath.Join(t.TempDir(), "again")
	expect(t, 0, replay, "ingest", "--raw", filepath.Join(once.out, "raw"), "--out", again)
	for _, name := range []string{"findings.json", companionName} {
		if !bytes.Equal(get(t, filepath.Join(once.out, name)), get(t, filepath.Join(again, name))) {
			t.Errorf("the replay changed %s", name)
		}
	}
}

// The documents that are read before the publishers are asked are those of the affected copies, of
// the packages on their paths and of what they depend on, when public.
func TestEarlyDocuments(t *testing.T) {
	node := func(name string, public bool) facts.Node { return facts.Node{Name: name, Public: public} }
	graph := facts.Graph{
		Nodes: map[string]facts.Node{"top": node("top", true), "bad": node("bad", true), "child": node("child", true),
			"private": node("private", false), "other": node("other", true)},
		Edges: []facts.Edge{{From: "top", To: "bad"}, {From: "bad", To: "child"}, {From: "bad", To: "private"},
			{From: "bad"}, {From: "top", To: "other"}},
	}
	copies := facts.ProjectCopies{Ecosystem: "npm", Copies: []facts.Copy{
		{Name: "bad", Location: "bad", Public: true, Status: "affected", Paths: []facts.Route{{Locations: []string{"top", "bad"}}}},
		{Name: "top", Location: "top", Public: true, Status: "unaffected"},
	}}
	if got := candidatePackages(copies, graph); !slices.Equal(got, []string{"bad", "top"}) {
		t.Errorf("affected and on the paths: %v", got)
	}
	if got := broughtPackages(copies, graph); !slices.Equal(got, []string{"child"}) {
		t.Errorf("brought: %v", got)
	}
	copies.Ecosystem = "python"
	if got := append(candidatePackages(copies, graph), broughtPackages(copies, graph)...); len(got) != 0 {
		t.Errorf("another registry: %v", got)
	}
}
