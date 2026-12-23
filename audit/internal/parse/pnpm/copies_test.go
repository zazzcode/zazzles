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

// A plain lockfile has only the standard sections, with or without overrides and with or without
// the document pnpm writes for its own pinned version, and the two default settings.
func TestPlainLock(t *testing.T) {
	const settings = "settings:\n  autoInstallPeers: true\n  excludeLinksFromLockfile: false\n"
	const rest = "importers:\n  .:\n    dependencies:\n      zz-a:\n        specifier: 1.0.0\n        version: 1.0.0\n" +
		"packages:\n  zz-a@1.0.0:\n    resolution: {integrity: sha512-zz}\nsnapshots:\n  zz-a@1.0.0: {}\n"
	const boot = "---\nlockfileVersion: '9.0'\nimporters:\n  .:\n    configDependencies: {}\n    packageManagerDependencies:\n      pnpm:\n        specifier: 12.23.0\n        version: 12.23.0\n" +
		"packages:\n  pnpm@12.23.0:\n    resolution: {integrity: sha512-zz}\nsnapshots:\n  pnpm@12.23.0: {}\n---\n"
	for name, tc := range map[string]struct {
		lock string
		want bool
	}{
		"standard":                 {"lockfileVersion: '9.0'\n" + settings + rest, true},
		"with overrides":           {"lockfileVersion: '9.0'\n" + settings + "overrides:\n  zz-b: 1.0.0\n" + rest, true},
		"with pnpm's own document": {boot + "lockfileVersion: '9.0'\n" + settings + rest, true},
		"hook checksum":            {"lockfileVersion: '9.0'\n" + settings + "pnpmfileChecksum: sha256-zz\n" + rest, false},
		"catalogs":                 {"lockfileVersion: '9.0'\n" + settings + "catalogs:\n  default:\n    zz-a:\n      specifier: 1.0.0\n      version: 1.0.0\n" + rest, false},
		"a setting changed":        {"lockfileVersion: '9.0'\nsettings:\n  autoInstallPeers: false\n  excludeLinksFromLockfile: false\n" + rest, false},
		"a third setting":          {"lockfileVersion: '9.0'\n" + settings + "  injectWorkspacePackages: true\n" + rest, false},
		"no settings":              {"lockfileVersion: '9.0'\n" + rest, false},
		"another importer section": {"lockfileVersion: '9.0'\n" + settings + "importers:\n  .:\n    dependenciesMeta:\n      zz-a:\n        injected: true\n", false},
		"another entry field":      {"lockfileVersion: '9.0'\n" + settings + "importers:\n  .:\n    dependencies:\n      zz-a:\n        specifier: 1.0.0\n        version: 1.0.0\n        other: x\n", false},
		"not YAML":                 {"\t{", false},
	} {
		if got := PlainLock([]byte(tc.lock)); got != tc.want {
			t.Errorf("%s: plain %v, want %v", name, got, tc.want)
		}
	}
}

// The peers of a lockfile are settled when pnpm has no other way to resolve one of them.
func TestLockPeers(t *testing.T) {
	const optional = "    peerDependenciesMeta:\n      zz-p:\n        optional: true\n"
	lock := func(peers, meta, snapshot, more string) string {
		return "lockfileVersion: '9.0'\nimporters:\n  .: {}\npackages:\n  zz-o@1.0.0:\n    resolution: {integrity: sha512-zz}\n" + peers + meta +
			more + "snapshots:\n" + snapshot
	}
	const p110 = "  zz-p@1.1.0:\n    resolution: {integrity: sha512-zz}\n"
	const p100 = "  zz-p@1.0.0:\n    resolution: {integrity: sha512-zz}\n"
	const resolved = "  zz-o@1.0.0(zz-p@1.1.0):\n    dependencies:\n      zz-p: 1.1.0\n"
	const peer = "    peerDependencies:\n      zz-p: ^1.0.0\n"
	for name, tc := range map[string]struct {
		lock    string
		settled bool
		missing []string
	}{
		"no peers":                      {lock("", "", "  zz-o@1.0.0: {}\n", ""), true, nil},
		"resolved in range":             {lock(peer, "", resolved, p110), true, nil},
		"resolved out of range":         {lock("    peerDependencies:\n      zz-p: ~1.0.0\n", "", resolved, p110), false, nil},
		"another version is locked too": {lock(peer, "", resolved, p110+p100), false, nil},
		"missing":                       {lock(peer, "", "  zz-o@1.0.0: {}\n", ""), false, nil},
		"optional and missing":          {lock(peer, optional, "  zz-o@1.0.0: {}\n", ""), true, []string{"zz-p"}},
		"optional, missing and locked":  {lock(peer, optional, "  zz-o@1.0.0: {}\n", p110), false, nil},
		"not YAML":                      {"\t{", false, nil},
	} {
		if settled, missing := LockPeers([]byte(tc.lock)); settled != tc.settled || !slices.Equal(missing, tc.missing) {
			t.Errorf("%s: settled %v missing %v, want %v %v", name, settled, missing, tc.settled, tc.missing)
		}
	}
}
