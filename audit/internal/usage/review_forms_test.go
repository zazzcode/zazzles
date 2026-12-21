package usage_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	. "github.com/zazzcode/zazzles/audit/internal/usage"
)

// status scans one in-memory tree for one dependency.
func status(files map[string]string, dep Dependency) DependencyResult {
	return Scan(tree(files), Request{Root: ".", Dependencies: []Dependency{dep}}).Dependencies[dep.Name]
}

func referencedBy(r DependencyResult, category string) bool {
	for _, s := range r.Surfaces {
		if slices.Contains(s.Categories, category) {
			return true
		}
	}
	return false
}

// TestUsageBlockCommentText is R2: /* in JSX or template text is not a comment.
func TestUsageBlockCommentText(t *testing.T) {
	dep := Dependency{Name: "zz-dep", BinsKnown: true}
	for _, tc := range []struct{ name, file, code string }{
		{"unterminated /* in JSX text", "src/A.jsx", "export const A = () => <p>Match files with /* globs</p>;\nexport const f = () => import(\"zz-dep\");\n"},
		{"/* in JSX text closed lines later", "src/A.jsx", "export const A = () => <p>Match /* globs</p>;\nconst m = require('zz-dep');\nexport const B = () => <p>and */ here</p>;\n"},
		{"/* right after a >", "src/A.tsx", "export const A = () => <p>/* globs</p>;\nconst m = require('zz-dep');\nconst B = () => <i>*/</i>;\n"},
		{"/* in a Vue template", "src/App.vue", "<template><p>glob /* here</p></template>\n<script>\nimport v from \"zz-dep\";\nexport default v;\n</script>\n"},
		{"/* in a Svelte template", "src/App.svelte", "<p>glob /* here</p>\n<script>\nimport v from 'zz-dep';\n</script>\n"},
		{"Astro frontmatter", "src/page.astro", "---\nimport v from 'zz-dep';\n---\n<p>/* text</p>\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if r := status(map[string]string{tc.file: tc.code}, dep); !referencedBy(r, CategoryImport) {
				t.Fatalf("%+v", r)
			}
		})
	}
	t.Run("a real block comment still hides a commented import", func(t *testing.T) {
		code := "function f() {}\n/*\nconst m = require('zz-dep');\n*/\nmodule.exports = f;\n"
		if r := status(map[string]string{"src/a.js": code}, dep); r.Status != StatusNotFound {
			t.Fatalf("%+v", r)
		}
	})
	t.Run("Vue template text is markup, not code", func(t *testing.T) {
		code := "<template><p>payload (blocked)</p></template>\n<script>\nexport default {};\n</script>\n"
		if r := status(map[string]string{"src/App.vue": code}, dep); r.Status != StatusNotFound {
			t.Fatalf("template text read as code: %+v", r)
		}
	})
}

// TestUsageShellAndBinMentions is R3 and R6: shell files anywhere are command lines, a bin
// named as a command word in a config, other or markup file is a mention, and a leading #!
// line is a command line.
func TestUsageShellAndBinMentions(t *testing.T) {
	ts := Dependency{Name: "typescript", Bins: []string{"tsc", "tsserver"}, HasBin: true, BinsKnown: true}
	for _, tc := range []struct {
		name     string
		files    map[string]string
		dep      Dependency
		category string
		guard    string
	}{
		{"husky hook with a shebang", map[string]string{".husky/pre-commit": "#!/bin/sh\ntsc --noEmit\n"}, ts, CategoryBin, ""},
		{"husky hook without a shebang", map[string]string{".husky/pre-push": "tsc --noEmit\n"}, ts, CategoryBin, ""},
		{"shell file outside scripts/", map[string]string{"docker/entrypoint.sh": "#!/bin/sh\nexec pm2-runtime start app.js\n"},
			Dependency{Name: "pm2", Bins: []string{"pm2", "pm2-runtime"}, HasBin: true, BinsKnown: true}, CategoryBin, ""},
		{"extensionless shell shebang", map[string]string{"tools/release": "#!/usr/bin/env bash\ntsc -p .\n"}, ts, CategoryBin, ""},
		{"bin in lint-staged.config.js", map[string]string{"lint-staged.config.js": "module.exports = { \"*.ts\": \"tsc --noEmit\" };\n"}, ts, "", GuardMentionOnly},
		{"bin in nodemon.json", map[string]string{"nodemon.json": "{\"exec\": \"babel-node src/index.js\"}\n"},
			Dependency{Name: "@babel/node", Bins: []string{"babel-node"}, HasBin: true, BinsKnown: true}, "", GuardMentionOnly},
		{"bin in an other file", map[string]string{"Taskfile": "build:\n  cmds: [\"tsc -b\"]\n"}, ts, "", GuardMentionOnly},
		{"bin in markup", map[string]string{"docs/index.html": "<pre>$ tsc --init</pre>\n"}, ts, "", GuardMentionOnly},
		{"shebang runner", map[string]string{"cli/cli.ts": "#!/usr/bin/env ts-node\nconsole.log(1)\n"}, Dependency{Name: "ts-node", BinsKnown: true}, CategoryArgument, ""},
		{"shebang -S with -r", map[string]string{"server.js": "#!/usr/bin/env -S node -r zz-reg/register\nconsole.log(1)\n"}, Dependency{Name: "zz-reg", BinsKnown: true}, CategoryArgument, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := status(tc.files, tc.dep)
			if r.Status == StatusNotFound || tc.category != "" && !referencedBy(r, tc.category) || tc.guard != "" && !slices.Contains(r.Guards, tc.guard) {
				t.Fatalf("%+v", r)
			}
		})
	}
	t.Run("a bin word in prose is not a command word", func(t *testing.T) {
		if r := status(map[string]string{"README.md": "We compile with the tsc compiler.\n"}, ts); r.Status != StatusNotFound {
			t.Fatalf("%+v", r)
		}
	})
}

// TestUsageLoadReferences is R4: a load function used as a value raises dynamic_load; a call,
// declaration, parameter, key, assignment target or import binding does not.
func TestUsageLoadReferences(t *testing.T) {
	dep := Dependency{Name: "zz-dep", BinsKnown: true}
	for _, tc := range []struct {
		name, code string
		dynamic    bool
	}{
		{"forEach(grunt.loadNpmTasks)", "Object.keys(pkg.dependencies).filter(function (n) { return n.indexOf('grunt-') === 0; }).forEach(grunt.loadNpmTasks);\n", true},
		{"map(require)", "module.exports = names.map(require);\n", true},
		{"require.resolve as a value", "const r = names.map(require.resolve);\n", true},
		{"stored load function", "const f = loader.loadPlugin;\nlist.forEach(f);\n", true},
		{"a call", "loadConfig('x.json');\n", false},
		{"function declaration and parameter", "function loadUser(loader, id) { return id; }\n", false},
		{"arrow parameter", "const f = (pluginName) => pluginName.length;\n", false},
		{"declaration", "const loaded = 1;\n", false},
		{"property key", "module.exports = { loadPath: 'x' };\n", false},
		{"assignment target", "exports.loadAll = function () {};\n", false},
		{"import binding", "import { loadX } from './x';\nloadX();\n", false},
		{"member being indexed", "const first = config.loaders[0];\n", false},
		{"method shorthand", "module.exports = { loadSync(file) { return file; } };\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := status(map[string]string{"src/a.js": tc.code}, dep)
			if got := slices.Contains(r.Guards, GuardDynamicLoad); got != tc.dynamic {
				t.Fatalf("dynamic_load %v, want %v: %+v", got, tc.dynamic, r)
			}
		})
	}
}

// TestUsageWebpackLoaderStrings is R7.
func TestUsageWebpackLoaderStrings(t *testing.T) {
	config := "module.exports = { module: { rules: [{ test: /\\.css$/, loader: \"style!css?modules\" }, { use: ['zz-x-loader?x=1'] }] } };\n"
	for _, name := range []string{"style-loader", "css-loader", "zz-x-loader"} {
		if r := status(map[string]string{"webpack.config.js": config}, Dependency{Name: name, BinsKnown: true}); !referencedBy(r, CategoryLoader) {
			t.Errorf("%s: %+v", name, r)
		}
	}
}

// TestUsageUndecodableText is R10: a NUL byte in a text-extension file is decoded as UTF-16
// when it carries a byte-order mark, and otherwise leaves a category unscanned; a binary
// extension stays ignored.
func TestUsageUndecodableText(t *testing.T) {
	dep := Dependency{Name: "zz-dep", BinsKnown: true}
	utf := []byte{0xFF, 0xFE}
	for _, u := range utf16.Encode([]rune("const m = require('zz-dep');\n")) {
		utf = append(utf, byte(u), byte(u>>8))
	}
	if r := status(map[string]string{"src/a.js": string(utf)}, dep); !referencedBy(r, CategoryImport) {
		t.Errorf("UTF-16: %+v", r)
	}
	if r := status(map[string]string{"src/a.js": "const m = 1;\x00\n"}, dep); r.Status != StatusInconclusive || !slices.Contains(r.Guards, GuardCategoryUnscanned) {
		t.Errorf("NUL in a .js file: %+v", r)
	}
	if r := status(map[string]string{"logo.png": "\x89PNG\x00zz-dep", "src/a.js": "1;\n"}, dep); r.Status != StatusNotFound {
		t.Errorf("binary extension: %+v", r)
	}
}

// TestUsagePnpmInstalledBins reads bin names through pnpm's node_modules/<name> symlink into
// node_modules/.pnpm.
func TestUsagePnpmInstalledBins(t *testing.T) {
	dir := t.TempDir()
	store := filepath.Join(dir, "node_modules", ".pnpm", "zz-tool@1.0.0", "node_modules", "zz-tool")
	if err := os.MkdirAll(store, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(store, "package.json"), `{"name":"zz-tool","bin":{"zzt":"cli.js","zz-tool":"cli.js"}}`)
	if err := os.Symlink(filepath.Join(".pnpm", "zz-tool@1.0.0", "node_modules", "zz-tool"), filepath.Join(dir, "node_modules", "zz-tool")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if bins, ok := InstalledBins(root.FS(), ".", "zz-tool"); !ok || !slices.Equal(bins, []string{"zz-tool", "zzt"}) {
		t.Fatalf("bins %v %v", bins, ok)
	}
	outside := t.TempDir()
	write(t, filepath.Join(outside, "package.json"), `{"bin":"x.js"}`)
	if err := os.Symlink(outside, filepath.Join(dir, "node_modules", "zz-out")); err != nil {
		t.Fatal(err)
	}
	if bins, ok := InstalledBins(root.FS(), ".", "zz-out"); ok {
		t.Fatalf("read a package.json out of the repository: %v", bins)
	}
}

// TestInstalledPackage reads an installed package's bin names and whether it has an install
// script (preinstall, install or postinstall), as npm records hasInstallScript. A scripts field
// that is not an object is counted as an install script; a bin field that cannot be read leaves
// the package unread, as InstalledBins does.
func TestInstalledPackage(t *testing.T) {
	files := map[string]string{}
	for name, manifest := range map[string]string{
		"zz-post":    `{"scripts":{"postinstall":"node build.js","test":"x"},"bin":"cli.js"}`,
		"zz-pre":     `{"scripts":{"preinstall":"x"}}`,
		"zz-install": `{"scripts":{"install":"node-gyp rebuild"}}`,
		"zz-none":    `{"scripts":{"test":"x","prepare":"x"}}`,
		"zz-empty":   `{"scripts":{"install":""}}`,
		"zz-odd":     `{"scripts":["install"]}`,
		"zz-badbin":  `{"scripts":{"install":"x"},"bin":7}`,
	} {
		files["node_modules/"+name+"/package.json"] = manifest
	}
	fsys := tree(files)
	for _, tc := range []struct {
		name       string
		ok, script bool
		bins       []string
	}{
		{"zz-post", true, true, []string{"zz-post"}},
		{"zz-pre", true, true, nil},
		{"zz-install", true, true, nil},
		{"zz-none", true, false, nil},
		{"zz-empty", true, false, nil},
		{"zz-odd", true, true, nil},
		{"zz-badbin", false, false, nil},
		{"zz-absent", false, false, nil},
	} {
		got, ok := InstalledPackage(fsys, ".", tc.name)
		if ok != tc.ok || got.InstallScript != tc.script || !slices.Equal(got.Bins, tc.bins) {
			t.Errorf("%s: %+v %v", tc.name, got, ok)
		}
		if bins, binsOK := InstalledBins(fsys, ".", tc.name); binsOK != ok || !slices.Equal(bins, got.Bins) {
			t.Errorf("%s: InstalledBins %v %v", tc.name, bins, binsOK)
		}
	}
}

// TestUsageMinifiedFiles: in a minified file (.min. in the name, or a line over 5,000 bytes)
// the name-based parts of dynamic_load (load- or plugin-named calls and value references) do
// not apply; module loader calls still do.
func TestUsageMinifiedFiles(t *testing.T) {
	dep := Dependency{Name: "zz-dep", BinsKnown: true}
	named := "x.load(y);\nlist.forEach(loadThing);\n"
	module := "const m = require(y);\n"
	long := strings.Repeat("a", 5001)
	notLong := strings.Repeat("a", 4999)
	for _, tc := range []struct {
		name, file, code string
		dynamic          bool
	}{
		{".min.js with load-named call and reference", "public/app.min.js", named, false},
		{"long-line .js with load-named call and reference", "public/app.js", "var s='" + long + "';\n" + named, false},
		{".min.js with require of a variable", "public/app.min.js", named + module, true},
		{"long-line .js with require of a variable", "public/app.js", "var s='" + long + "';\n" + module, true},
		{".min.js with createRequire of a variable", "public/app.min.js", "const r = createRequire(import.meta.url)(name);\n", true},
		{".min.js passing require as a value", "public/app.min.js", "names.map(require);\n", true},
		{"normal file with a load-named call", "public/app.js", "x.load(y);\n", true},
		{"a 4,999-byte line is not minified", "public/app.js", "var s='" + notLong[:4999-9] + "';\n" + named, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := status(map[string]string{tc.file: tc.code}, dep)
			if got := slices.Contains(r.Guards, GuardDynamicLoad); got != tc.dynamic {
				t.Fatalf("dynamic_load %v, want %v: %+v", got, tc.dynamic, r)
			}
			if !tc.dynamic && r.Status != StatusNotFound {
				t.Fatalf("want not-found: %+v", r)
			}
		})
	}
	if r := status(map[string]string{"public/app.min.js": "var a=require('zz-dep');\n"}, dep); r.Status != StatusReferenced {
		t.Fatalf("reference categories still apply in minified files: %+v", r)
	}
}
