package pnpm

import (
	"reflect"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

const copyGraphFixture = `lockfileVersion: '9.0'
importers:
  .:
    dependencies:
      leaf-alias: {specifier: 'npm:leaf@^1.0.0', version: 'leaf@1.0.0(peer@1.0.0)'}
      web: {specifier: 'workspace:*', version: 'link:packages/web'}
    devDependencies:
      tools: {specifier: '2.0.0', version: '2.0.0'}
  packages/web:
    dependencies:
      leaf: {specifier: '~1.0.0', version: '1.0.0(peer@2.0.0)'}
      root: {specifier: 'workspace:*', version: 'link:../..'}
      missing: {specifier: '^1.0.0', version: '1.0.0'}
      outside: {specifier: 'https://user:token@example.test/package.tgz', version: 'link:../../../elsewhere'}
packages:
  leaf@1.0.0:
    resolution: {tarball: 'https://registry.npmjs.org/leaf/-/leaf-1.0.0.tgz'}
    peerDependencies:
      peer: '>=1.0.0 <3.0.0'
  peer@1.0.0:
    resolution: {integrity: 'sha512-placeholder'}
  peer@2.0.0:
    resolution: {tarball: 'https://registry.example.test/peer/-/peer-2.0.0.tgz'}
snapshots:
  leaf@1.0.0(peer@1.0.0):
    dependencies:
      peer: 1.0.0
      base: 3.1.0
    optionalDependencies:
      addition: 4.0.0
  leaf@1.0.0(peer@2.0.0):
    dependencies:
      peer: 2.0.0
  tools@2.0.0: {}
  base@3.1.0: {}
  addition@4.0.0: {}
  peer@1.0.0: {}
  peer@2.0.0: {}
`

func TestPNPMCopyGraphKeepsVariantsAndSelectors(t *testing.T) {
	graph, err := CopyGraph([]byte(copyGraphFixture), []string{".", "packages/web"})
	if err != nil {
		t.Fatal(err)
	}
	for _, location := range []string{"leaf@1.0.0(peer@1.0.0)", "leaf@1.0.0(peer@2.0.0)"} {
		node, ok := graph.Nodes[location]
		if !ok || node.Location != location || node.Name != "leaf" || node.Version != "1.0.0" || !node.Public || node.Bundled != nil {
			t.Errorf("variant %q lost its own snapshot identity or evidence: %+v", location, node)
		}
	}
	if !graph.Nodes["peer@1.0.0"].Public || graph.Nodes["peer@2.0.0"].Public {
		t.Fatal("an integrity-only default-registry copy must be a registry copy and a private registry tarball must not")
	}
	for _, expected := range []facts.Edge{
		{Manifest: "package.json", Name: "leaf-alias", Range: "npm:leaf@^1.0.0", Kind: "prod", To: "leaf@1.0.0(peer@1.0.0)"},
		{Manifest: "packages/web/package.json", Name: "leaf", Range: "~1.0.0", Kind: "prod", To: "leaf@1.0.0(peer@2.0.0)"},
		{Manifest: "package.json", Name: "tools", Range: "2.0.0", Kind: "dev", To: "tools@2.0.0"},
		{From: "leaf@1.0.0(peer@1.0.0)", Name: "base", Kind: "prod", To: "base@3.1.0"},
		{From: "leaf@1.0.0(peer@1.0.0)", Name: "addition", Kind: "optional", To: "addition@4.0.0"},
		{From: "leaf@1.0.0(peer@2.0.0)", Name: "peer", Range: ">=1.0.0 <3.0.0", Kind: "peer", To: "peer@2.0.0"},
	} {
		if !slices.Contains(graph.Edges, expected) {
			t.Errorf("missing edge %+v", expected)
		}
	}
}

func TestPNPMCopyGraphWorkspaceLinksAndLimits(t *testing.T) {
	members := []string{".", "packages/web", "packages/missing", "../outside"}
	graph, err := CopyGraph([]byte(copyGraphFixture), members)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []facts.Edge{
		{Manifest: "package.json", Name: "web", Range: "workspace:*", Kind: "prod", To: "importer:packages/web"},
		{From: "importer:packages/web", Name: "root", Range: "workspace:*", Kind: "prod", To: "importer:."},
		{From: "importer:packages/web", Name: "leaf", Range: "~1.0.0", Kind: "prod", To: "leaf@1.0.0(peer@2.0.0)"},
		{Manifest: "packages/missing/package.json", Reason: "missing_importer"},
		{Reason: "unsupported_importer"},
		{Manifest: "packages/web/package.json", Name: "missing", Range: "^1.0.0", Kind: "prod", Reason: "missing_snapshot"},
		{Manifest: "packages/web/package.json", Name: "outside", Kind: "prod", Reason: "unsupported_workspace_link"},
	} {
		if !slices.Contains(graph.Edges, expected) {
			t.Errorf("missing edge %+v", expected)
		}
	}
	if graph.Nodes["importer:packages/web"].Version != "" {
		t.Fatal("workspace link was treated as a versioned registry copy")
	}
	reversed := []string{"../outside", "packages/missing", "packages/web", "."}
	again, err := CopyGraph([]byte(copyGraphFixture), reversed)
	if err != nil || !reflect.DeepEqual(graph, again) {
		t.Fatalf("graph changed with importer order: %v", err)
	}
	if _, err := CopyGraph([]byte("lockfileVersion: '6.0'\nimporters: {}\n"), []string{"."}); err == nil {
		t.Fatal("accepted unsupported lockfile format")
	}
}
