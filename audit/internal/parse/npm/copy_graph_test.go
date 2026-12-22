package npm

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

func TestCopyGraphLockfileV1(t *testing.T) {
	_, err := CopyGraph(fixture(t, "mixed", "package-lock-v1.json"), nil)
	if !errors.Is(err, ErrCopyLockVersion) {
		t.Fatalf("v1 graph error = %v, want unsupported lockfile version", err)
	}
}

func TestCopyGraphLocations(t *testing.T) {
	lock := []byte(`{"lockfileVersion":3,"packages":{
		"": {"dependencies":{"workspace":"file:packages/workspace","owner":"^1.0.0","alias":"npm:actual@^1.0.0","parent":"^1.0.0","missing":"~1.1.0"}},
		"packages/workspace":{"name":"workspace","version":"1.0.0","dependencies":{"actual":"1.0.0"}},
		"node_modules/workspace":{"link":true,"resolved":"packages/workspace"},
		"node_modules/owner":{"version":"1.0.0","dependencies":{"child":"1.0.0"}},
		"node_modules/owner/node_modules/child":{"version":"1.0.0","inBundle":true,"dependencies":{"leaf":"1.0.0"}},
		"node_modules/owner/node_modules/child/node_modules/leaf":{"version":"1.0.0","inBundle":true},
		"node_modules/owner/node_modules/independent":{"version":"1.0.0","inBundle":false},
		"node_modules/orphan-bundle":{"version":"1.0.0","inBundle":true},
		"node_modules/alias":{"name":"actual","version":"1.0.0","resolved":"https://registry.npmjs.org/actual/-/actual-1.0.0.tgz"},
		"node_modules/actual":{"version":"1.0.0","resolved":"https://private.invalid/actual/-/actual-1.0.0.tgz"},
		"node_modules/parent":{"version":"1.0.0","dependencies":{"optional":"^1.0.0"},"optionalDependencies":{"optional":"~2.0.0"},"peerDependencies":{"peer":"^1.0.0"}},
		"node_modules/optional":{"version":"2.0.0","devOptional":true},
		"node_modules/parent/node_modules/peer":{"version":"1.0.0"},
		"node_modules/peer":{"version":"1.0.0"}
	}}`)
	graph, err := CopyGraph(lock, []string{".", "packages/workspace"})
	if err != nil {
		t.Fatal(err)
	}
	if _, duplicate := graph.Nodes["node_modules/workspace"]; duplicate || graph.Nodes["packages/workspace"].Name != "workspace" {
		t.Fatalf("workspace link was not joined to its canonical target: %+v", graph.Nodes)
	}
	for _, tc := range []struct {
		location string
		owner    string
		bundled  bool
	}{
		{"node_modules/owner/node_modules/child", "node_modules/owner", true},
		{"node_modules/owner/node_modules/child/node_modules/leaf", "node_modules/owner", true},
		{"node_modules/owner/node_modules/independent", "", false},
		{"node_modules/orphan-bundle", "", true},
		{"node_modules/owner", "", false},
	} {
		node := graph.Nodes[tc.location]
		if node.Bundled == nil || *node.Bundled != tc.bundled || node.BundleOwner != tc.owner {
			t.Errorf("bundle at %s = %+v", tc.location, node)
		}
	}
	if alias, actual := graph.Nodes["node_modules/alias"], graph.Nodes["node_modules/actual"]; alias.Name != actual.Name || !alias.Public || actual.Public {
		t.Fatalf("identity or provenance collapsed across copies: alias=%+v actual=%+v", alias, actual)
	}
	if got := graph.Nodes["node_modules/optional"].Scope; got != "prod" {
		t.Fatalf("devOptional copy has scope %q", got)
	}
	wanted := []facts.Edge{
		{To: "packages/workspace", Manifest: "package.json", Name: "workspace", Kind: "prod", Reason: "unavailable_range"},
		{To: "node_modules/actual", Manifest: "packages/workspace/package.json", Name: "actual", Range: "1.0.0", Kind: "prod"},
		{From: "node_modules/owner", To: "node_modules/owner/node_modules/child", Name: "child", Range: "1.0.0", Kind: "prod"},
		{From: "node_modules/parent", To: "node_modules/optional", Name: "optional", Range: "~2.0.0", Kind: "optional"},
		{From: "node_modules/parent", To: "node_modules/peer", Name: "peer", Range: "^1.0.0", Kind: "peer"},
		{Manifest: "package.json", Name: "missing", Range: "~1.1.0", Kind: "prod", Reason: "unresolved_dependency"},
	}
	for _, edge := range wanted {
		if !slices.Contains(graph.Edges, edge) {
			t.Errorf("missing edge %+v in %+v", edge, graph.Edges)
		}
	}
	if slices.ContainsFunc(graph.Edges, func(e facts.Edge) bool {
		return e.From == "node_modules/parent" && e.Name == "optional" && e.Kind == "prod"
	}) {
		t.Errorf("optional override emitted two effective declarations: %+v", graph.Edges)
	}
}

func TestExactCopyAdvisories(t *testing.T) {
	graph, err := CopyGraph(fixture(t, "paths", "package-lock.json"), nil)
	if err != nil {
		t.Fatal(err)
	}
	raw := fixture(t, "paths", "all.json")
	want := map[string][]string{
		"node_modules/example":                       {"npm-advisory:1"},
		"node_modules/parent-7/node_modules/example": {"npm-advisory:2"},
	}
	if got := ExactCopyAdvisories(raw, graph); !reflect.DeepEqual(got, want) {
		t.Fatalf("exact evidence = %+v, want %+v", got, want)
	}
	for _, tc := range []struct {
		name string
		old  string
		new  string
	}{
		{"unparseable range", `"<2.0.0"`, `"unsupported"`},
		{"mismatched advisory name", `"name": "example",
          "title": "Affected version 1"`, `"name": "other",
          "title": "Affected version 1"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := strings.Replace(string(raw), tc.old, tc.new, 1)
			if changed == string(raw) {
				t.Fatal("test mutation did not change raw evidence")
			}
			want := map[string][]string{"node_modules/parent-7/node_modules/example": {"npm-advisory:2"}}
			if got := ExactCopyAdvisories([]byte(changed), graph); !reflect.DeepEqual(got, want) {
				t.Errorf("exact evidence = %+v, want %+v", got, want)
			}
		})
	}
	if got := ExactCopyAdvisories([]byte(strings.Replace(string(raw), `"high": 1`, `"high": -1`, 1)), graph); len(got) != 0 {
		t.Fatalf("invalid audit pass contributed exact evidence: %+v", got)
	}
}

func TestExactCopyAdvisoriesUsesCanonicalPackageName(t *testing.T) {
	lock := []byte(`{"lockfileVersion":2, "packages": {
		"": {"dependencies":{"alias":"npm:example@1.0.0"}},
		"node_modules/alias":{"name":"example","version":"1.0.0"}
	}}`)
	graph, err := CopyGraph(lock, nil)
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"auditReportVersion":2,"vulnerabilities":{"example":{
		"name":"example","severity":"high","isDirect":true,"range":"<2.0.0",
		"nodes":["node_modules/alias"],"fixAvailable":true,
		"via":[{"source":1,"name":"example","title":"Example","severity":"high","range":"<2.0.0"}]
	}}, "metadata":{"vulnerabilities":{"high":1}}}`)
	if got := ExactCopyAdvisories(raw, graph); !slices.Equal(got["node_modules/alias"], []string{"npm-advisory:1"}) {
		t.Fatalf("exact advisory did not match the package installed under the alias: %+v", got)
	}
	aliasOnly := []byte(strings.ReplaceAll(string(raw), `"example"`, `"alias"`))
	if got := ExactCopyAdvisories(aliasOnly, graph); len(got) != 0 {
		t.Fatalf("an advisory naming just the alias joined to a different package: %+v", got)
	}
	for _, tc := range []struct {
		name string
		raw  string
		want []string
	}{
		{
			name: "sole original via with unsupported range",
			raw:  strings.ReplaceAll(string(raw), `"<2.0.0"`, `"unsupported"`),
			want: []string{"npm-advisory:1"},
		},
		{
			name: "sole original via with excluding range",
			raw:  strings.ReplaceAll(string(raw), `"<2.0.0"`, `">2.0.0"`),
		},
		{
			name: "unsupported range alongside meta-vulnerability",
			raw: strings.ReplaceAll(strings.ReplaceAll(string(raw), `"<2.0.0"`, `"unsupported"`),
				`"via":[{`, `"via":["transitive",{`),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ExactCopyAdvisories([]byte(tc.raw), graph)
			if !slices.Equal(got["node_modules/alias"], tc.want) {
				t.Fatalf("exact advisories = %+v, want %v", got, tc.want)
			}
		})
	}
}

// npm does not install a peer the declaring package marks optional, so its absence is excluded,
// not a gap; an absent required peer or dependency is still a gap.
func TestCopyGraphOptionalPeers(t *testing.T) {
	const (
		excluded   = "optional_peer_absent|npm-optional-peer|"
		unresolved = "unresolved_dependency||"
	)
	for _, tc := range []struct {
		name, lock, from string
		want             map[string]string
		gaps             []string
	}{
		{"absent optional, required and dependency edges", `{"lockfileVersion":3,"packages":{
			"": {"dependencies":{"host":"^1.0.0"}},
			"node_modules/host":{"version":"1.0.0","dependencies":{"gone":"^1.0.0"},
				"peerDependencies":{"maybe":"^1.0.0","needed":"^1.0.0","present":"^1.0.0"},
				"peerDependenciesMeta":{"maybe":{"optional":true},"present":{"optional":true}}},
			"node_modules/present":{"version":"1.0.0"}}}`, "node_modules/host",
			map[string]string{"maybe": excluded, "needed": unresolved, "gone": unresolved, "present": "||node_modules/present"},
			[]string{"unresolved_dependency"}},
		// A peer also declared as a dependency is a dependency gap; a nested host resolves its
		// optional peer from its parent and an absent one is still excluded.
		{"nested host and a peer also declared as a dependency", `{"lockfileVersion":3,"packages":{
			"": {"dependencies":{"outer":"^1.0.0"}},
			"node_modules/outer":{"version":"1.0.0","dependencies":{"host":"^1.0.0"}},
			"node_modules/outer/node_modules/host":{"version":"1.0.0","dependencies":{"both":"^1.0.0"},
				"peerDependencies":{"both":"^1.0.0","maybe":"^1.0.0"},
				"peerDependenciesMeta":{"both":{"optional":true},"maybe":{"optional":true}}}}}`,
			"node_modules/outer/node_modules/host",
			map[string]string{"both": unresolved, "maybe": excluded},
			[]string{"unresolved_dependency"}},
		{"only an absent optional peer", `{"lockfileVersion":3,"packages":{
			"": {"dependencies":{"host":"^1.0.0"}},
			"node_modules/host":{"version":"1.0.0","peerDependencies":{"maybe":"^1.0.0"},"peerDependenciesMeta":{"maybe":{"optional":true}}}}}`,
			"node_modules/host", map[string]string{"maybe": excluded}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph, err := CopyGraph([]byte(tc.lock), []string{"."})
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]string{}
			for _, e := range graph.Edges {
				if e.From == tc.from {
					got[e.Name] = e.Reason + "|" + e.ExcludedBy + "|" + e.To
				}
			}
			for name, want := range tc.want {
				if edge, ok := got[name]; !ok {
					t.Errorf("edge %s is missing", name)
				} else if edge != want {
					t.Errorf("edge %s = %q, want %q", name, edge, want)
				}
			}
			if gaps := facts.Locate(graph, ".", "npm", nil).Gaps; !slices.Equal(gaps, tc.gaps) {
				t.Errorf("gaps %v, want %v", gaps, tc.gaps)
			}
		})
	}
}

// The skipped-edge count describes the lockfile: each missing edge once, optional peers left out.
func TestNPMSkippedEdges(t *testing.T) {
	for _, tc := range []struct {
		name, lock string
		want       int
	}{
		{"a missing edge reached from two roots counts once", `{"lockfileVersion":3,"packages":{
			"": {"dependencies":{"a":"1.0.0","b":"1.0.0"}},
			"node_modules/a":{"version":"1.0.0","dependencies":{"gone":"1.0.0"}},
			"node_modules/b":{"version":"1.0.0","dependencies":{"a":"1.0.0"}}}}`, 1},
		{"a required absent peer counts beside an optional one", `{"lockfileVersion":3,"packages":{
			"": {"dependencies":{"a":"1.0.0"}},
			"node_modules/a":{"version":"1.0.0","peerDependencies":{"maybe":"1.0.0","needed":"1.0.0"},"peerDependenciesMeta":{"maybe":{"optional":true}}}}}`, 1},
		{"only absent optional peers", `{"lockfileVersion":3,"packages":{
			"": {"dependencies":{"a":"1.0.0"}},
			"node_modules/a":{"version":"1.0.0","peerDependencies":{"maybe":"1.0.0"},"peerDependenciesMeta":{"maybe":{"optional":true}}}}}`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lock, err := readLockfile([]byte(tc.lock))
			if err != nil {
				t.Fatal(err)
			}
			if _, missing, _ := findPaths(lock, []string{"."}, map[string]bool{}, false); missing != tc.want {
				t.Errorf("missing %d, want %d", missing, tc.want)
			}
		})
	}
}

// LocalDirectories lists the linked directories with a package entry of their own, members
// included; a link out of the project, into node_modules or to no entry, and a v1 or unreadable
// lockfile list none.
func TestLocalDirectories(t *testing.T) {
	lock := `{"lockfileVersion":3,"packages":{
		"":{"name":"zz-root"},
		"node_modules/zz-member":{"resolved":"packages/zz-member","link":true},
		"packages/zz-member":{"name":"zz-member","version":"1.0.0"},
		"node_modules/zz-tool":{"resolved":"tools/zz-tool","link":true},
		"tools/zz-tool":{"name":"zz-tool","version":"1.0.0","dependencies":{"zz-leaf":"^1.0.0"}},
		"node_modules/zz-outside":{"resolved":"../zz-outside","link":true},
		"../zz-outside":{"name":"zz-outside","version":"1.0.0"},
		"node_modules/zz-missing":{"resolved":"tools/zz-missing","link":true},
		"node_modules/zz-nested":{"resolved":"node_modules/zz-leaf","link":true},
		"node_modules/zz-leaf":{"version":"1.0.0"}}}`
	if got, want := LocalDirectories([]byte(lock)), []string{"packages/zz-member", "tools/zz-tool"}; !slices.Equal(got, want) {
		t.Errorf("local directories %v, want %v", got, want)
	}
	for _, data := range []string{`{"lockfileVersion":1,"dependencies":{}}`, `{}`, `not json`} {
		if got := LocalDirectories([]byte(data)); got != nil {
			t.Errorf("%s: %v", data, got)
		}
	}
}
