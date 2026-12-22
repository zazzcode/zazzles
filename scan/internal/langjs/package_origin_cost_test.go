package langjs

import (
	"fmt"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// originCostSteps builds a repository of n modules. Each imports helpers from
// a shared module through a barrel and calls them, and each has a function
// that runs a query on its parameter, so the search from that query follows the
// parameter to the calls of the function in every loaded module. It returns
// the resolveRefs steps of one store-origin search from each module's query.
func originCostSteps(t *testing.T, n int) int {
	t.Helper()
	root := t.TempDir()
	writeSource(t, root, "package.json", `{"type":"module","dependencies":{"mongodb":"7.0.0"}}`)
	writeSource(t, root, "db.js", "import { MongoClient } from 'mongodb'\nexport const db = new MongoClient('x').db()\n")
	const helpers = 6
	var lib, names strings.Builder
	for h := 0; h < helpers; h++ {
		fmt.Fprintf(&lib, "export function helper%d(x) { return x }\n", h)
		if h > 0 {
			names.WriteString(", ")
		}
		fmt.Fprintf(&names, "helper%d", h)
	}
	writeSource(t, root, "lib.js", lib.String())
	writeSource(t, root, "index.js", "export * from './lib.js'\n")
	allowed := map[string]bool{"db.js": true, "lib.js": true, "index.js": true}
	files := make([]string, n)
	for i := 0; i < n; i++ {
		var src strings.Builder
		fmt.Fprintf(&src, "import { db } from './db.js'\nimport { %s } from './index.js'\n", names.String())
		fmt.Fprintf(&src, "export function query%d(users, q) { return users.findOne(q) }\n", i)
		for h := 0; h < helpers; h++ {
			fmt.Fprintf(&src, "helper%d(%d)\n", h, i)
		}
		fmt.Fprintf(&src, "query%d(db.collection('c'), {})\n", i)
		files[i] = fmt.Sprintf("m%03d.js", i)
		writeSource(t, root, files[i], src.String())
		allowed[files[i]] = true
	}
	ps, err := newParsers()
	if err != nil {
		t.Fatal(err)
	}
	set := &moduleSet{root: root, parsers: ps, modules: map[string]*sourceModule{}, allowed: allowed, storeActive: true}
	defer set.close()
	modules := make([]*sourceModule, n)
	for i, f := range files {
		if modules[i], err = set.load(f); err != nil {
			t.Fatal(err)
		}
	}
	set.resolveSteps = 0
	for i, m := range modules {
		var call *sitter.Node
		walkCalls(m.tree.RootNode(), func(c *sitter.Node) {
			if f := c.ChildByFieldName("function"); f != nil && strings.HasSuffix(f.Utf8Text(m.src), ".findOne") {
				call = c
			}
		})
		if call == nil {
			t.Fatalf("module %d: no findOne call", i)
		}
		if pkg, _ := set.storeOrigin(m, call); pkg != "mongodb" {
			t.Fatalf("module %d: origin %q, want mongodb", i, pkg)
		}
	}
	return set.resolveSteps
}

// TestPackageOriginCostGrowsLinearly: the search from a parameter visits the
// calls of every loaded module, and each search starts again. The definitions
// a callee resolves to do not change during a scan, so resolving them must not
// be repeated per search: four times the modules may cost about four times the
// steps, not sixteen.
func TestPackageOriginCostGrowsLinearly(t *testing.T) {
	small, large := originCostSteps(t, 10), originCostSteps(t, 40)
	if small == 0 {
		t.Fatal("no resolve steps counted")
	}
	if ratio := float64(large) / float64(small); ratio > 6 {
		t.Errorf("resolve steps grow %.1fx for 4x modules (%d -> %d); want about linear", ratio, small, large)
	}
}

// TestFunctionTargetsFollowImports: the cached answer for a callee is found
// again when its module gains an import, as a rendered template module does,
// and an answer found while loading is off is not kept.
func TestFunctionTargetsFollowImports(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "lib.js", "export function helper(x) { return x }\n")
	writeSource(t, root, "app.js", "helper(1)\n")
	ps, err := newParsers()
	if err != nil {
		t.Fatal(err)
	}
	set := &moduleSet{root: root, parsers: ps, modules: map[string]*sourceModule{}, allowed: map[string]bool{"lib.js": true, "app.js": true}}
	defer set.close()
	m, err := set.load("app.js")
	if err != nil {
		t.Fatal(err)
	}
	callee := m.originIndex().calls["helper"][0].ChildByFieldName("function")
	if got := set.functionsOf(m, callee); len(got) != 0 {
		t.Fatalf("unimported name resolves to %d functions", len(got))
	}
	if len(m.importedCallees()) != 0 {
		t.Fatalf("imported callees before the import: %d", len(m.importedCallees()))
	}
	m.imports["helper"] = importBinding{module: "./lib.js", name: "helper"}
	set.summaryNoLoad = true
	if got := set.functionsOf(m, callee); len(got) != 0 {
		t.Fatalf("resolved into an unloaded module while loading is off: %d", len(got))
	}
	set.summaryNoLoad = false
	if got := set.functionsOf(m, callee); len(got) != 1 || got[0].m.file != "lib.js" {
		t.Fatalf("after the import: %d functions", len(got))
	}
	if c := m.importedCallees(); len(c) != 1 || c[0].local != "helper" {
		t.Fatalf("imported callees after the import: %v", c)
	}
}
