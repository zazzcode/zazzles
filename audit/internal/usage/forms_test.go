package usage_test

import (
	"slices"
	"testing"
	"testing/fstest"

	. "github.com/zazzcode/zazzles/audit/internal/usage"
)

// TestUsageNoFalseNotFound holds one row per false-negative form of the review: each is
// referenced or inconclusive, never not-found.
func TestUsageNoFalseNotFound(t *testing.T) {
	plain := Dependency{Name: "zz-dep", BinsKnown: true}
	for _, tc := range []struct {
		name     string
		files    map[string]string
		dep      Dependency
		root     string
		declared []string
		category string // the category that must match, or ""
		guard    string // the guard that must apply, or ""
	}{
		{name: "pnpm tool with hasBin and no readable bin names", files: map[string]string{"src/index.js": "module.exports = 1;\n"},
			dep: Dependency{Name: "zz-dep", HasBin: true}, guard: GuardBinUnknown},
		{name: "--require in a script", files: map[string]string{"package.json": `{"scripts":{"test":"mocha --require zz-dep"}}`}, dep: plain, category: CategoryArgument},
		{name: "-r in a script", files: map[string]string{"package.json": `{"scripts":{"start":"node -r zz-dep/register app.js"}}`}, dep: plain, category: CategoryArgument},
		{name: "--reporter in a script", files: map[string]string{"package.json": `{"scripts":{"test":"mocha --reporter=zz-dep"}}`}, dep: plain, category: CategoryArgument},
		{name: "--preset in a script", files: map[string]string{"package.json": `{"scripts":{"build":"tool --preset 'zz-dep'"}}`}, dep: plain, category: CategoryArgument},
		{name: "script src under node_modules", files: map[string]string{"views/layout.ejs": "<script src=\"node_modules/zz-dep/dist/x.js\"></script>\n"}, dep: plain, category: CategoryPath},
		{name: "stylesheet import under node_modules", files: map[string]string{"public/site.css": "@import \"node_modules/zz-dep/theme.css\";\n"}, dep: plain, category: CategoryPath},
		{name: "name in an unlisted JSON config", files: map[string]string{"settings/tooling.json": `{"engine": "zz-dep"}`}, dep: plain},
		{name: "name in a conf.js", files: map[string]string{"karma.conf.js": "module.exports = function (config) {\n  config.set({ frameworks: ['zz-dep'] });\n};\n"}, dep: plain},
		{name: "path.join with node_modules", files: map[string]string{"src/assets.js": "const p = path.join(__dirname, \"node_modules\", \"zz-dep\");\n"}, dep: plain, category: CategoryPath},
		{name: "Gruntfile loading a computed list (development dependency)", files: map[string]string{
			"package.json": `{"devDependencies":{"zz-dep":"^1.0.0"}}`,
			"Gruntfile.js": "module.exports = function (grunt) {\n  ['zz-a', 'zz-b'].forEach(function (task) { grunt.loadNpmTasks(task); });\n};\n"},
			dep: plain, guard: GuardDynamicLoad},
		{name: "grunt plugin loaded by convention", files: map[string]string{"Gruntfile.js": "module.exports = function (grunt) { require('load-grunt-tasks')(grunt); };\n"},
			dep: Dependency{Name: "grunt-zz-task", BinsKnown: true}, declared: []string{"load-grunt-tasks"}, guard: GuardConventionLoaded},
		{name: "sharp under next", files: map[string]string{"pages/index.js": "export default function Home() { return null; }\n"},
			dep: Dependency{Name: "sharp", BinsKnown: true}, declared: []string{"next"}, guard: GuardConventionLoaded},
		{name: "terser under vite", files: map[string]string{"src/main.js": "console.log(1);\n"},
			dep: Dependency{Name: "terser", BinsKnown: true}, declared: []string{"vite"}, guard: GuardConventionLoaded},
		{name: "tool used only from a repository-root workflow", root: "app", files: map[string]string{
			"app/package.json": `{"name":"app","devDependencies":{"zz-dep":"^1.0.0"}}`, "app/src/index.js": "module.exports = 1;\n",
			".github/workflows/ci.yml": "jobs:\n  lint:\n    steps:\n      - run: cd app && zz-dep-cli check\n"},
			dep: Dependency{Name: "zz-dep", Bins: []string{"zz-dep-cli"}, HasBin: true, BinsKnown: true}, category: CategoryBin},
		{name: "declared in one member, imported from a sibling", files: map[string]string{
			"packages/a/package.json": `{"name":"a","dependencies":{"zz-dep":"^1.0.0"}}`,
			"packages/b/index.js":     "import dep from 'zz-dep';\n"}, dep: plain, category: CategoryImport},
		{name: "tool named only in a code string literal", files: map[string]string{"src/gen.js": "execSync(\"zz-dep generate\");\n"},
			dep: plain, guard: GuardMentionOnly},
		{name: "bin named only in a code string literal", files: map[string]string{"src/gen.js": "execSync('zz-gen run');\n"},
			dep: Dependency{Name: "zz-dep", Bins: []string{"zz-gen"}, HasBin: true, BinsKnown: true}, guard: GuardMentionOnly},
		{name: "setupFilesAfterEnv in a Jest configuration", files: map[string]string{"jest.config.js": "module.exports = {\n  setupFilesAfterEnv: ['zz-dep'],\n};\n"},
			dep: plain, category: CategoryLoader},
		{name: "preset in a Jest configuration", files: map[string]string{"jest.config.ts": "export default {\n  preset: 'zz-dep',\n};\n"},
			dep: plain, category: CategoryLoader},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := tc.root
			if root == "" {
				root = "."
			}
			res := Scan(tree(tc.files), Request{Root: root, Dependencies: []Dependency{tc.dep}, Declared: tc.declared})
			r := res.Dependencies[tc.dep.Name]
			if r.Status == StatusNotFound || r.Status == "" {
				t.Fatalf("not-found: %+v", r)
			}
			if tc.category != "" {
				found := false
				for _, s := range r.Surfaces {
					found = found || slices.Contains(s.Categories, tc.category)
				}
				if r.Status != StatusReferenced || !found {
					t.Fatalf("want %s: %+v", tc.category, r)
				}
			}
			if tc.guard != "" && !slices.Contains(r.Guards, tc.guard) {
				t.Fatalf("want guard %s: %+v", tc.guard, r)
			}
			if tc.guard == GuardMentionOnly && !slices.Equal(r.Mentions, []string{"src/gen.js:1"}) {
				t.Errorf("mentions %v", r.Mentions)
			}
		})
	}
	if bins, ok := InstalledBins(fstest.MapFS{}, ".", "zz-dep"); ok || bins != nil {
		t.Errorf("bins of an uninstalled package read: %v", bins)
	}
}

// TestUsageDynamicLoadAnchoredPaths: a non-literal argument anchored to a file location cannot
// resolve a bare package name and does not raise dynamic_load; every other non-literal
// argument still does.
func TestUsageDynamicLoadAnchoredPaths(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		dynamic    bool
	}{
		{"__dirname concatenation", "const m = require(__dirname + '/lib/' + name);\n", false},
		{"__filename followed by an expression", "const m = require(__filename.replace('.js', '.json'));\n", true},
		{"import.meta.dirname", "const m = await import(import.meta.dirname + '/plugins/' + name);\n", false},
		{"import.meta.url", "const m = await import(import.meta.url + '/../x.js');\n", false},
		{"path.join from __dirname", "const path = require('path');\nconst m = require(path.join(__dirname, 'routes', name));\n", false},
		{"path.resolve from a __dirname concatenation", "const m = require(path.resolve(__dirname + \"/../config/env/\" + env.toLowerCase() + \".js\"));\n", false},
		{"join from __dirname with no named directory", "const m = require(join(__dirname, name));\n", true},
		{"resolve from __dirname with no named directory", "const m = require(resolve(__dirname, name));\n", true},
		{"new URL from import.meta.url then an expression", "const m = await import(new URL(import.meta.url).href + name);\n", true},
		{"fileURLToPath of import.meta.url then an expression", "const m = await import(fileURLToPath(import.meta.url) + name);\n", true},
		{"path.join from __dirname through a named directory", "const m = require(path.join(__dirname, \"config\", name));\n", false},
		{"__dirname with only literals after it", "const m = require(__dirname + \"/x.js\");\n", false},
		{"__dirname and a bare slash", "const m = require(__dirname + \"/\" + x);\n", true},
		{"node_modules split across literals", "const m = require(__dirname + \"/node_\" + \"modules/\" + n);\n", true},
		{"path.join through a variable directory", "const m = require(path.join(__dirname, dir, name));\n", true},
		{"template with an unnamed first segment", "const m = require(`./${base}/${n}`);\n", true},
		{"./ literal concatenation", "const m = require('./handlers/' + name);\n", false},
		{"../ template literal", "const m = require(`../plugins/${name}`);\n", false},
		{"/ literal concatenation", "const m = require(\"/opt/app/\" + name);\n", false},
		{"loading call with an anchored path", "const c = loadConfig(path.join(__dirname, 'config.json'));\n", false},
		{"bare identifier", "const m = require(name);\n", true},
		{"path.join from a variable root", "const m = require(path.join(root, name));\n", true},
		{"path.join under node_modules", "const m = require(path.join(__dirname, \"node_modules\", name));\n", true},
		{"dynamic import of a variable", "const m = await import(x);\n", true},
		{"loading call with a list", "loadPlugins(list);\n", true},
		{"member expression", "const m = require(config.module);\n", true},
		{"call result", "const m = require(pick(name));\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := scanTree(map[string]string{"src/load.js": tc.code}, named("zz-dep")...)
			r := res.Dependencies["zz-dep"]
			if got := slices.Contains(r.Guards, GuardDynamicLoad); got != tc.dynamic {
				t.Fatalf("dynamic_load %v, want %v: %+v", got, tc.dynamic, r)
			}
			if !tc.dynamic && r.Status != StatusNotFound {
				t.Fatalf("want not-found: %+v", r)
			}
		})
	}
	gruntfile := "module.exports = function (grunt) {\n  ['zz-a', 'zz-b'].forEach(function (task) { grunt.loadNpmTasks(task); });\n};\n"
	if r := scanTree(map[string]string{"Gruntfile.js": gruntfile}, named("zz-dep")...).Dependencies["zz-dep"]; !slices.Contains(r.Guards, GuardDynamicLoad) {
		t.Fatalf("Gruntfile computed list: %+v", r)
	}
}
