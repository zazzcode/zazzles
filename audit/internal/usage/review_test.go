package usage_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	. "github.com/zazzcode/zazzles/audit/internal/usage"
)

// TestUsageReviewTrees scans each tree of the PR 91 review (audit/testdata/usage/review):
// every one was a false not-found, so no declared dependency may be not-found, and where the
// review named a category or guard, that is what must hold it.
func TestUsageReviewTrees(t *testing.T) {
	base := filepath.Join("..", "..", "testdata", "usage", "review")
	// t15 declares two names it references nowhere; they are genuinely unused.
	unused := map[string][]string{"t15": {"zz-alias2", "zz-css"}}
	for _, tc := range []struct {
		tree, finding, dep, category, guard string
	}{
		{"t01", "R6 shebang runner", "ts-node", CategoryArgument, ""},
		{"t02", "R6 shebang -r", "zz-reg", CategoryArgument, ""},
		{"t03", "R3 husky hook", "typescript", CategoryBin, ""},
		{"t04", "R3 shell entrypoint", "pm2", CategoryBin, ""},
		{"t05", "R3 bin in a config file", "typescript", "", GuardMentionOnly},
		{"t06", "R3 bin in nodemon.json", "@babel/node", "", GuardMentionOnly},
		{"t07", "R1 build directory", "zz-ora", CategoryImport, ""},
		{"t08", "R4 loadNpmTasks by reference", "grunt-contrib-zz", "", GuardDynamicLoad},
		{"t09", "R4 require by reference", "zzp-one", "", GuardDynamicLoad},
		{"t10", "R2 /* in JSX text", "zz-lazy", CategoryImport, ""},
		{"t11", "R7 webpack loader string", "style-loader", CategoryLoader, ""},
		{"t11", "R7 webpack loader string", "css-loader", CategoryLoader, ""},
		{"t13", "R5 symlink out of the scan root", "zz-sym", "", GuardScanIncomplete},
		{"t14", "scss @use", "zz-sass", "", ""},
		{"t15", "forms sweep", "", "", ""},
		{"t16", "R2 /* in a Vue template", "zz-vue", CategoryImport, ""},
		{"t17", "quoted # on a ci line", "zz-tool", CategoryArgument, ""},
		{"t20", "R9 split node_modules literal", "zz-dyn1", "", GuardDynamicLoad},
		{"t21", "R9 node_modules held in a variable", "zz-dyn2", "", GuardDynamicLoad},
		{"t22", "R9 template with an unnamed first segment", "zz-dyn3", "", GuardDynamicLoad},
	} {
		t.Run(tc.tree+" "+tc.finding+" "+tc.dep, func(t *testing.T) {
			source := filepath.Join(base, tc.tree)
			root := "."
			if tc.tree == "t13" {
				dir := filepath.Join(t.TempDir(), "t13")
				if err := os.CopyFS(dir, os.DirFS(source)); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink("../shared", filepath.Join(dir, "app", "shared")); err != nil {
					t.Skip("symlinks unavailable:", err)
				}
				source, root = dir, "app"
			}
			lockData, err := os.ReadFile(filepath.Join(source, root, "package-lock.json"))
			if err != nil {
				t.Fatal(err)
			}
			lock, err := npm.UsageFacts(lockData, []string{"."})
			if err != nil {
				t.Fatal(err)
			}
			var deps []Dependency
			for _, name := range lock.Declared() {
				deps = append(deps, lock.Dependencies[name])
			}
			fsys, err := os.OpenRoot(source)
			if err != nil {
				t.Fatal(err)
			}
			defer fsys.Close()
			res := Scan(fsys.FS(), Request{Root: root, Dependencies: deps, Declared: lock.Declared()})
			for name, r := range res.Dependencies {
				if r.Status == StatusNotFound && !slices.Contains(unused[tc.tree], name) {
					t.Errorf("%s is not-found", name)
				}
			}
			if tc.dep == "" {
				return
			}
			r := res.Dependencies[tc.dep]
			if tc.category != "" {
				found := false
				for _, s := range r.Surfaces {
					found = found || slices.Contains(s.Categories, tc.category)
				}
				if !found {
					t.Errorf("%s: want %s, got %+v", tc.dep, tc.category, r)
				}
			}
			if tc.guard != "" && !slices.Contains(r.Guards, tc.guard) {
				t.Errorf("%s: want guard %s, got %+v", tc.dep, tc.guard, r)
			}
		})
	}
}
