package digest

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// zz-wrap is an alias of zz-real. An unrelated package is named zz-wrap in the registry. The facts of the
// target are those of zz-real, whatever package manager wrote the lockfile.
func TestAliasTargetReadsThePackageItInstalls(t *testing.T) {
	const manifest = `{"name":"zz-app","dependencies":{"zz-wrap":"npm:zz-real@1.0.0"}}`
	yarnGraph := func(lock string) (facts.Graph, error) {
		member, err := yarnlock.ReadMember(".", []byte(manifest), func(string) bool { return true })
		if err != nil {
			t.Fatal(err)
		}
		declared, err := yarnlock.Declarations{Members: []yarnlock.Member{member}, RegistryPublic: true}.Encode()
		if err != nil {
			t.Fatal(err)
		}
		return yarn.CopyGraph([]byte(lock), declared)
	}
	for _, tc := range []struct {
		name, ecosystem string
		graph           func() (facts.Graph, error)
	}{
		{"npm", "npm", func() (facts.Graph, error) {
			return npm.CopyGraph([]byte(`{"lockfileVersion":3,"packages":{"":{"name":"zz-app","dependencies":{"zz-wrap":"npm:zz-real@1.0.0"}},
				"node_modules/zz-wrap":{"name":"zz-real","version":"1.0.0","resolved":"https://registry.npmjs.org/zz-real/-/zz-real-1.0.0.tgz"}}}`), []string{"."})
		}},
		{"pnpm", "pnpm", func() (facts.Graph, error) {
			return pnpm.CopyGraph([]byte("lockfileVersion: '9.0'\nimporters:\n  .:\n    dependencies:\n      zz-wrap: {specifier: 'npm:zz-real@1.0.0', version: 'zz-real@1.0.0'}\n"+
				"packages:\n  zz-real@1.0.0: {resolution: {integrity: sha512-AA==}}\nsnapshots:\n  zz-real@1.0.0: {}\n"), []string{"."})
		}},
		{"Yarn 1", "yarn", func() (facts.Graph, error) {
			return yarnGraph("# yarn lockfile v1\n\n\n\"zz-wrap@npm:zz-real@1.0.0\":\n  version \"1.0.0\"\n  resolved \"https://registry.yarnpkg.com/zz-real/-/zz-real-1.0.0.tgz#0123456789012345678901234567890123456789\"\n")
		}},
		{"Yarn 4", "yarn", func() (facts.Graph, error) {
			return yarnGraph("__metadata:\n  version: 8\n  cacheKey: 10c0\n\n\"zz-app@workspace:.\":\n  version: 0.0.0-use.local\n  resolution: \"zz-app@workspace:.\"\n  dependencies:\n    zz-wrap: \"npm:zz-real@1.0.0\"\n  languageName: unknown\n  linkType: soft\n\n" +
				"\"zz-wrap@npm:zz-real@1.0.0\":\n  version: 1.0.0\n  resolution: \"zz-real@npm:1.0.0\"\n  languageName: node\n  linkType: hard\n")
		}},
	} {
		graph, err := tc.graph()
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		at := slices.IndexFunc(graph.Edges, func(e facts.Edge) bool { return e.From == "" && e.Name == "zz-wrap" })
		if at < 0 || graph.Nodes[graph.Edges[at].To].Name != "zz-real" {
			t.Fatalf("%s: %+v", tc.name, graph)
		}
		edge := graph.Edges[at]
		for _, evidence := range []bool{false, true} {
			f := newFixture(t)
			f.project.Ecosystem, f.copies.Ecosystem, f.cand.Ecosystem = tc.ecosystem, tc.ecosystem, tc.ecosystem
			f.graph, f.declared["package.json|zz-wrap|prod"] = graph, edge
			f.runtime("22.0.0", "24.x")
			f.affected(edge.To, "zz-real", "1.0.0", "prod", "high", "zz-wrap")
			rec := f.rec("rec-1", "zz-wrap", "candidate-found", edge.To)
			f.action("direct-upgrade", "zz-real", edge.To, "1.0.0", "1.1.0", "minor", "rec-1")
			f.cover(edge.To)
			needs, none := map[string]string{"node": ">=24"}, map[string]string{}
			f.packages["zz-wrap"] = PackageFacts{Repository: "https://github.com/zz/wrap", Releases: map[string]ReleaseFacts{"1.1.0": {Engines: none, Published: "2020-01-01T00:00:00Z"}}}
			f.packages["zz-real"] = PackageFacts{Repository: "https://github.com/zz/real", Releases: map[string]ReleaseFacts{"1.1.0": {Engines: needs, Published: "2026-01-01T00:00:00Z"}}}
			if evidence {
				rec.ReleaseEvidence = []facts.RecommendationRelease{{Package: "zz-real", Version: "1.1.0", Engines: needs}}
				f.packages["zz-real"].Releases["1.1.0"] = ReleaseFacts{Published: "2026-01-01T00:00:00Z"}
			}
			in := f.input()
			in.Findings.Remediation.Projects[0].Ecosystem = tc.ecosystem
			row := byID(built(t, in).Records)["dep:package.json:zz-wrap"]
			if row.Target == nil || row.Target.RuntimeStatus != runtimeNeeds || row.Target.Published != "2026-01-01T00:00:00Z" ||
				row.CodeChange == nil || len(row.CodeChange.Pointers) == 0 || row.CodeChange.Pointers[0].URL != "https://github.com/zz/real" {
				t.Errorf("%s, evidence %t: target %+v, code change %+v", tc.name, evidence, row.Target, row.CodeChange)
			}
		}
	}
}

// A dependency on a folder of the project installs no release, so no package with the folder's name answers.
func TestFolderIsNoPackageOfThatName(t *testing.T) {
	b := &projectBuilder{graph: &facts.Graph{Nodes: map[string]facts.Node{"libs/zz-kind": {Name: "zz-kind", Origin: facts.OriginSource}}}}
	if got := b.packageOf(&subject{name: "@zz/own", location: "libs/zz-kind"}); got != "@zz/own" {
		t.Errorf("the folder is read as %s", got)
	}
}
