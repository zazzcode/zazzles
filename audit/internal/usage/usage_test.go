package usage_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/zazzcode/zazzles/audit/internal/run"
	. "github.com/zazzcode/zazzles/audit/internal/usage"
)

// tree builds an in-memory repository from path and content pairs.
func tree(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for name, content := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(content), Mode: 0o644}
	}
	return fsys
}

func named(names ...string) []Dependency {
	var out []Dependency
	for _, n := range names {
		out = append(out, Dependency{Name: n, BinsKnown: true})
	}
	return out
}

func scanTree(files map[string]string, deps ...Dependency) Result {
	return Scan(tree(files), Request{Root: ".", SkipDir: run.SkippedDir, Dependencies: deps})
}

func TestUsageCategories(t *testing.T) {
	deps := named("zz-required", "zz-subpath", "zz-typed", "zz-dynamic-import", "zz-joined", "zz-front", "zz-sass", "zz-plain",
		"zz-loaded", "zz-setup", "zz-babel-thing", "zz-register", "zz-runner", "zz-configured", "zz-topkey")
	deps = append(deps, Dependency{Name: "zz-lint", Bins: []string{"zz-lint-bin"}, HasBin: true, BinsKnown: true})
	res := Scan(os.DirFS(filepath.Join("..", "..", "testdata", "usage", "categories")),
		Request{Root: ".", SkipDir: run.SkippedDir, Dependencies: deps})
	if !res.Complete || len(res.Categories) != 7 {
		t.Fatalf("scan complete %v, categories %v", res.Complete, res.Categories)
	}
	for _, tc := range []struct{ dep, surface, category, where string }{
		{"zz-required", SurfaceCode, CategoryImport, "src/index.js:1"},
		{"zz-subpath", SurfaceCode, CategoryImport, "src/index.js:2"},
		{"zz-dynamic-import", SurfaceCode, CategoryImport, "src/index.js:3"},
		{"zz-typed", SurfaceCode, CategoryImport, "src/types.ts:1"},
		{"zz-loaded", SurfaceConfig, CategoryLoader, "Gruntfile.js:2"},
		{"zz-setup", SurfaceConfig, CategoryLoader, "jest.config.js:2"},
		{"zz-babel-thing", SurfaceConfig, CategoryLoader, "package.json:12"},
		{"zz-lint", SurfaceScripts, CategoryBin, "package.json:5"},
		{"zz-register", SurfaceScripts, CategoryArgument, "package.json:6"},
		{"zz-runner", SurfaceCI, CategoryBin, ".github/workflows/ci.yml:7"},
		{"zz-joined", SurfaceCode, CategoryPath, "src/paths.js:2"},
		{"zz-front", SurfaceMarkup, CategoryPath, "views/index.html:3"},
		{"zz-sass", SurfaceMarkup, CategoryPath, "styles/main.scss:1"},
		{"zz-configured", SurfaceConfig, CategoryConfigKey, "package.json:8"},
		{"zz-topkey", SurfaceConfig, CategoryConfigKey, ".zzrc.yml:1"},
	} {
		t.Run(tc.dep, func(t *testing.T) {
			r := res.Dependencies[tc.dep]
			s, ok := r.Surfaces[tc.surface]
			if r.Status != StatusReferenced || !ok || !slices.Contains(s.Categories, tc.category) || !slices.Contains(s.Where, tc.where) {
				t.Fatalf("got %+v, want %s on %s at %s", r, tc.category, tc.surface, tc.where)
			}
			if len(r.Surfaces) != 1 {
				t.Errorf("matched on more surfaces than %s: %+v", tc.surface, r.Surfaces)
			}
		})
	}
	if r := res.Dependencies["zz-plain"]; r.Status != StatusNotFound {
		t.Errorf("a longer name containing zz-plain matched: %+v", r)
	}
}

func TestUsageIgnoresComments(t *testing.T) {
	for _, tc := range []struct {
		name, file, content string
		referenced          bool
	}{
		{"line comment", "src/a.js", "// const x = require('zz-dep');\nmodule.exports = 1;\n", false},
		{"block comment", "src/a.js", "/* import x from 'zz-dep';\n   require('zz-dep') */\nmodule.exports = 1;\n", false},
		{"trailing line comment", "src/a.js", "const y = 2; // require('zz-dep')\n", false},
		{"html comment", "views/a.html", "<!-- <script src=\"/node_modules/zz-dep/x.js\"></script> -->\n<p>hi</p>\n", false},
		{"yaml comment", ".github/workflows/ci.yml", "steps:\n  # - run: npx zz-dep\n  - run: echo ok\n", false},
		{"shell comment", "scripts/build.sh", "#!/bin/sh\n# zz-dep --build\necho done\n", false},
		{"template literal specifier", "src/a.js", "const m = require(`zz-dep`);\n", true},
		{"string holding comment markers", "src/a.js", "const u = \"http://example.com/*\"; const m = require(\"zz-dep\");\n", true},
		{"regex holding comment markers", "src/a.js", "const r = /\\/\\*/; const m = require('zz-dep');\n", true},
		{"comment marker in a string before code", "src/a.js", "const s = '//'; import m from 'zz-dep';\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := scanTree(map[string]string{tc.file: tc.content}, named("zz-dep")...)
			r := res.Dependencies["zz-dep"]
			if (r.Status == StatusReferenced) != tc.referenced {
				t.Fatalf("referenced %v, want %v: %+v", r.Status == StatusReferenced, tc.referenced, r)
			}
			if !tc.referenced && slices.Contains(r.Guards, GuardMentionOnly) && tc.file == "src/a.js" {
				t.Errorf("a code comment counted as a mention: %+v", r)
			}
		})
	}
}

func TestUsageGuards(t *testing.T) {
	plain := map[string]string{"src/index.js": "module.exports = 1;\n"}
	with := func(extra map[string]string) map[string]string {
		out := map[string]string{"src/index.js": "module.exports = 1;\n"}
		for k, v := range extra {
			out[k] = v
		}
		return out
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		dep   Dependency
		req   func(*Request)
		guard string
	}{
		{"scan incomplete", plain, Dependency{Name: "zz-dep", BinsKnown: true}, func(r *Request) { r.Limits.Files = 0; r.Limits.TotalBytes = 1 }, GuardScanIncomplete},
		{"mention only", with(map[string]string{"README.md": "Install zz-dep first.\n"}), Dependency{Name: "zz-dep", BinsKnown: true}, nil, GuardMentionOnly},
		{"bin unknown", plain, Dependency{Name: "zz-dep", HasBin: true}, nil, GuardBinUnknown},
		{"dynamic load", with(map[string]string{"src/load.js": "const name = 'x';\nrequire(name);\n"}), Dependency{Name: "zz-dep", BinsKnown: true}, nil, GuardDynamicLoad},
		{"peer provider", plain, Dependency{Name: "zz-dep", BinsKnown: true, Peer: true}, nil, GuardPeerProvider},
		{"convention loaded", plain, Dependency{Name: "grunt-zz-task", BinsKnown: true}, func(r *Request) { r.Declared = []string{"load-grunt-tasks"} }, GuardConventionLoaded},
		{"types package", plain, Dependency{Name: "@types/zz-dep", BinsKnown: true}, nil, GuardTypesPackage},
		{"install script", plain, Dependency{Name: "zz-dep", BinsKnown: true, InstallScript: true}, nil, GuardInstallScript},
		{"workspace sibling", with(map[string]string{"packages/zz-dep/package.json": `{"name":"zz-dep"}`}), Dependency{Name: "zz-dep", BinsKnown: true}, nil, GuardWorkspaceSibling},
		{"opaque declaration", with(map[string]string{"package.json": `{"dependencies":{"zz-dep":"git+https://example.invalid/zz-dep.git"}}`}), Dependency{Name: "zz-dep", BinsKnown: true}, nil, GuardOpaqueDeclaration},
		{"category unscanned", with(map[string]string{"package.json": `{"scripts": {`}), Dependency{Name: "zz-dep", BinsKnown: true}, nil, GuardCategoryUnscanned},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := Request{Root: ".", SkipDir: run.SkippedDir, Dependencies: []Dependency{tc.dep}}
			if tc.req != nil {
				tc.req(&req)
			}
			res := Scan(tree(tc.files), req)
			r := res.Dependencies[tc.dep.Name]
			if r.Status != StatusInconclusive || !slices.Contains(r.Guards, tc.guard) {
				t.Fatalf("got %+v, want inconclusive with %s", r, tc.guard)
			}
			if tc.guard == GuardMentionOnly && !slices.Equal(r.Mentions, []string{"README.md:1"}) {
				t.Errorf("mentions %v", r.Mentions)
			}
		})
	}
	t.Run("no guard", func(t *testing.T) {
		res := scanTree(plain, named("zz-dep")...)
		if r := res.Dependencies["zz-dep"]; r.Status != StatusNotFound || len(r.Guards) > 0 || !res.Complete || len(res.Categories) != 7 {
			t.Fatalf("got %+v complete %v categories %v", r, res.Complete, res.Categories)
		}
	})
	t.Run("count and files", func(t *testing.T) {
		res := scanTree(map[string]string{
			"src/a.js": "const x = require('zz-dep');\nconst y = require('zz-dep/sub');\n",
			"src/b.js": "import z from 'zz-dep';\n",
		}, named("zz-dep")...)
		s := res.Dependencies["zz-dep"].Surfaces[SurfaceCode]
		if s.Count != 3 || s.Files != 2 || s.Files > s.Count || !slices.Equal(s.Where, []string{"src/a.js:1", "src/a.js:2", "src/b.js:1"}) {
			t.Fatalf("surface %+v", s)
		}
	})
}
