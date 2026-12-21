package yarn

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

const fixtures = "../../../testdata/yarn"

const unreachedLimit = "2 locked packages are reached from no declared root, likely installed peers; their scope is not known and they are reported as production"

func load(t *testing.T, parts ...string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(append([]string{fixtures}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func plain(r string) bool { return !strings.ContainsAny(r, ":/") || strings.HasPrefix(r, "npm:") }

// declarations builds the canonical declarations of a one-member fixture.
func declarations(t *testing.T, fixture string, public bool) []byte {
	t.Helper()
	m, err := yarnlock.ReadMember(".", load(t, fixture, "package.json"), plain)
	if err != nil {
		t.Fatal(err)
	}
	data, err := yarnlock.Declarations{Members: []yarnlock.Member{m}, RegistryPublic: public}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// output edits a captured OSV-Scanner output: drop removes rows by "name@version", vulnerable
// adds one advisory to rows by "name@version" ("*" for every row), and extra appends clean rows.
func output(t *testing.T, raw []byte, drop, vulnerable []string, extra ...map[string]any) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	result := doc["results"].([]any)[0].(map[string]any)
	var kept []any
	for n, p := range result["packages"].([]any) {
		row := p.(map[string]any)
		pkg := row["package"].(map[string]any)
		key := pkg["name"].(string) + "@" + pkg["version"].(string)
		if slices.Contains(drop, key) {
			continue
		}
		if _, has := row["vulnerabilities"]; !has && (slices.Contains(vulnerable, key) || slices.Contains(vulnerable, "*")) {
			id := "GHSA-test-0000-" + strings.Repeat("x", n%3+1)
			row["vulnerabilities"] = []any{map[string]any{"id": id, "summary": "test", "affected": []any{}}}
			row["groups"] = []any{map[string]any{"ids": []any{id}, "aliases": []any{id}, "max_severity": "5.0"}}
		}
		kept = append(kept, row)
	}
	for _, e := range extra {
		kept = append(kept, map[string]any{"package": e})
	}
	result["packages"] = kept
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

type expectation struct {
	Unreached int `json:"unreached"`
	Copies    map[string]struct {
		Scope  string   `json:"scope"`
		Direct bool     `json:"direct"`
		Public bool     `json:"public"`
		Paths  []string `json:"paths"`
	} `json:"copies"`
}

func paths(l model.Library) []string {
	out := []string{}
	for _, p := range l.Paths {
		out = append(out, p.Workspace+">"+strings.Join(p.Chain, ">"))
	}
	return out
}

func TestYarnScope(t *testing.T) {
	for _, test := range []struct{ fixture, lock, expected string }{
		{"v1-basic", "yarn.lock", "v1-basic"},
		{"v1-npm-written", "yarn.lock", "v1-basic"},
		{"berry-basic", "yarn.lock", "berry-basic"},
		{"berry-basic", "yarn-metadata-8.lock", "berry-basic"},
		{"berry-basic", "yarn-metadata-6.lock", "berry-basic"},
	} {
		t.Run(test.fixture+"/"+test.lock, func(t *testing.T) {
			var want expectation
			if err := json.Unmarshal(load(t, test.expected, "expected.json"), &want); err != nil {
				t.Fatal(err)
			}
			lock, decl := load(t, test.fixture, test.lock), declarations(t, test.fixture, true)
			raw := output(t, load(t, test.fixture, "all.json"), nil, []string{"*"})
			libraries, limits, err := Libraries(raw, lock, decl, "all")
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(limits, unreachedLimit) {
				t.Fatalf("limits %q lack %q", limits, unreachedLimit)
			}
			if len(libraries) != len(want.Copies) {
				t.Fatalf("%d records for %d copies", len(libraries), len(want.Copies))
			}
			for _, l := range libraries {
				w, ok := want.Copies[l.Name+"@"+l.Version]
				if !ok {
					t.Fatalf("unexpected record %s@%s", l.Name, l.Version)
				}
				if l.Scope != w.Scope || l.Direct != w.Direct || !slices.Equal(paths(l), w.Paths) || l.PathCount != len(w.Paths) || l.DirectnessUnknown {
					t.Errorf("%s@%s: scope %s direct %v paths %q (%d); want %s %v %q", l.Name, l.Version, l.Scope, l.Direct, paths(l), l.PathCount, w.Scope, w.Direct, w.Paths)
				}
			}

			// --scope prod omits development records; paths and directness use production roots.
			prod, _, err := Libraries(raw, lock, decl, "prod")
			if err != nil {
				t.Fatal(err)
			}
			for _, l := range prod {
				if l.Scope != "prod" {
					t.Fatalf("prod scope keeps %s@%s (%s)", l.Name, l.Version, l.Scope)
				}
				if l.Name == "ms" && l.Version == "2.1.2" && (l.Direct || !slices.Equal(paths(l), []string{".>debug>ms"})) {
					t.Fatalf("ms@2.1.2 in prod scope: direct %v paths %q", l.Direct, paths(l))
				}
			}
			if len(prod) != len(libraries)-2 {
				t.Fatalf("prod scope has %d records, want %d", len(prod), len(libraries)-2)
			}

			inventory, err := Inventory(lock, decl, "all")
			if err != nil || len(inventory) != len(want.Copies) {
				t.Fatalf("inventory: %v, %d rows", err, len(inventory))
			}
			for _, p := range inventory {
				w := want.Copies[p.Name+"@"+p.Version]
				if p.Scope != w.Scope || p.Direct != w.Direct || p.Public != w.Public {
					t.Errorf("inventory %s@%s: scope %s direct %v public %v; want %s %v %v", p.Name, p.Version, p.Scope, p.Direct, p.Public, w.Scope, w.Direct, w.Public)
				}
			}
			private, _ := Inventory(lock, declarations(t, test.fixture, false), "all")
			if slices.ContainsFunc(private, func(p model.LockedPackage) bool { return p.Public }) {
				t.Fatal("a copy is public when registry_public is false")
			}
		})
	}
}

func TestYarnCrossCheck(t *testing.T) {
	lock, decl, raw := load(t, "v1-sources", "yarn.lock"), declarations(t, "v1-sources", true), load(t, "v1-sources", "all.json")
	if _, _, err := Libraries(raw, lock, decl, "all"); err != nil {
		t.Fatalf("complete output: %v", err)
	}
	for _, missing := range []string{"debug@4.3.4", "is-number@7.0.0", "inherits@2.0.3"} {
		libraries, _, err := Libraries(output(t, raw, []string{missing}, nil), lock, decl, "all")
		var notExamined NotExamined
		if !errors.As(err, &notExamined) || notExamined.Count != 1 || err.Error() != "OSV-Scanner did not examine 1 locked packages" {
			t.Fatalf("without %s: %v", missing, err)
		}
		if len(libraries) != 2 {
			t.Fatalf("without %s: the records found are kept, got %d", missing, len(libraries))
		}
	}
	// Rows the reader classes otherwise are not compared: missing or extra, they pass.
	noOther := output(t, raw, []string{"https://example.com/owner/gitdep@1.0.0", "tarball-dep@1.0.0"}, nil,
		map[string]any{"name": "v1-sources", "version": "1.0.0", "ecosystem": "npm"},
		map[string]any{"name": "linked", "version": "0.0.0", "ecosystem": "npm"})
	if _, _, err := Libraries(noOther, lock, decl, "all"); err != nil {
		t.Fatalf("other rows: %v", err)
	}
	berryRaw := output(t, load(t, "berry-basic", "all.json"), nil, nil, map[string]any{"name": "berry-basic", "version": "0.0.0-use.local", "ecosystem": "npm"})
	if _, _, err := Libraries(berryRaw, load(t, "berry-basic", "yarn.lock"), declarations(t, "berry-basic", true), "all"); err != nil {
		t.Fatalf("workspace row: %v", err)
	}
	// The private copy in Berry (an archive URL) is a registry copy too.
	_, _, err := Libraries(output(t, load(t, "berry-basic", "all.json"), []string{"is-number@7.0.0"}, nil), load(t, "berry-basic", "yarn.lock"), declarations(t, "berry-basic", true), "all")
	if !errors.As(err, new(NotExamined)) {
		t.Fatalf("berry private copy: %v", err)
	}
}

func TestYarnOtherVulnerable(t *testing.T) {
	lock, decl, raw := load(t, "v1-sources", "yarn.lock"), declarations(t, "v1-sources", true), load(t, "v1-sources", "all.json")
	libraries, limits, err := Libraries(output(t, raw, nil, []string{"https://example.com/owner/gitdep@1.0.0", "tarball-dep@1.0.0"}), lock, decl, "all")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(limits, "2 vulnerable packages are not registry copies; their scope and paths are not known") {
		t.Fatalf("limits %q", limits)
	}
	found := 0
	for _, l := range libraries {
		if l.Name != "gitdep" && l.Name != "tarball-dep" {
			continue
		}
		found++
		if l.Version != "1.0.0" || l.Scope != "prod" || len(l.Paths) != 0 || l.Paths == nil || l.Direct || !l.DirectnessUnknown {
			t.Fatalf("other record %+v", l)
		}
	}
	if found != 2 {
		t.Fatalf("records %+v", libraries)
	}
	// A vulnerable row that the lockfile does not lock at all is an error, not a record.
	stray := output(t, raw, nil, []string{"stray@1.0.0"}, map[string]any{"name": "stray", "version": "1.0.0", "ecosystem": "npm"})
	stray = output(t, stray, nil, []string{"stray@1.0.0"})
	if _, _, err := Libraries(stray, lock, decl, "all"); err == nil {
		t.Fatal("a vulnerable package yarn.lock does not lock is accepted")
	}
}

func TestYarnReadFailure(t *testing.T) {
	decl := declarations(t, "v1-basic", true)
	_, _, err := Libraries(load(t, "v1-basic", "all.json"), []byte("# yarn lockfile v1\n\nleft@1:\n   version \"1\"\n"), decl, "all")
	if err == nil || !strings.HasPrefix(err.Error(), "yarn.lock could not be read: ") {
		t.Fatalf("error %v", err)
	}
	if _, err := Inventory([]byte("not a lockfile"), decl, "all"); err == nil {
		t.Fatal("inventory of an unreadable lockfile")
	}
	if _, _, err := Libraries(load(t, "v1-basic", "all.json"), load(t, "v1-basic", "yarn.lock"), []byte("{}"), "all"); err == nil {
		t.Fatal("invalid declarations are accepted")
	}
}
