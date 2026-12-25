package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// serverKinds cannot happen in a browser, so the file is not asked.
var serverKinds = map[string]bool{"command_execution_candidate": true, "path_traversal_candidate": true, "sql_query_candidate": true, "nosql_query_candidate": true}

// counts reports a record of a dangerous call in code that does not run in a browser.
func (x *rootSearch) counts(m *sourceModule, fn *sitter.Node, u analysis.CandidateUse) bool {
	return dangerousKind(u) && len(u.Dependencies) > 0 && (serverKinds[u.Kind] || !x.browserCode(m, fn))
}

// browserCode reports code for the browser: a file that says so, or a function, or one
// around it, that only code for the browser uses, as the shared lib/api.ts wrappers of
// fetch that only 'use client' files call. A function that nothing in the project uses
// keeps the rule of its file; a known entry, such as a server action, is no browser code.
func (x *rootSearch) browserCode(m *sourceModule, fn *sitter.Node) bool {
	if x.inBrowser(m) {
		return true
	}
	for ; fn != nil; fn = functionAround(fn) {
		key := keyOf(m, fn)
		known, asked := x.browserFns[key]
		if !asked {
			x.browserFns[key] = false // a function that its own users reach again is not
			known = x.usedInBrowser(m, fn)
			x.browserFns[key] = known
		}
		if known {
			return true
		}
	}
	return false
}

// usedInBrowser reports a function each of whose uses stands in code for the browser.
func (x *rootSearch) usedInBrowser(m *sourceModule, fn *sitter.Node) bool {
	if _, known := x.entryOf(m, fn); known {
		return false
	}
	u := x.use(m, fn)
	if len(u.users) == 0 {
		return false
	}
	for _, at := range u.users {
		if at.n == nil && !x.inBrowser(at.m) || at.n != nil && !x.browserCode(at.m, at.n) {
			return false
		}
	}
	return true
}

// loadsModules reports a file with a call of require or import.
func loadsModules(m *sourceModule) bool {
	found := false
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		_, loads := moduleLoad(m, call)
		found = found || loads
	})
	return found
}

// inBrowser reports a file for the browser: one that says so with 'use client', or a plain
// script of the browser, which uses its window or document, loads no module, does not
// export to Node (module.exports or exports outside of its functions) and that no file of
// the project loads. A file that loads modules runs on the server too, also when it checks
// for a window (typeof window === 'undefined'), imports react or next/navigation, or hands
// a function to a headless browser (page.evaluate(() => document.title)); so does a helper
// that the server loads, also when it names window. A script
// that exports with export default and that no file loads, such as a service worker, stays
// code for the browser.
func (x *rootSearch) inBrowser(m *sourceModule) bool {
	known, asked := x.browser[m]
	if !asked {
		known = moduleDirective(m) == "use client"
		if !known && len(m.imports) == 0 && !loadsModules(m) {
			for _, name := range []string{"window", "document"} {
				for _, id := range m.identifiers(name) {
					known = known || len(x.set.nameDefs(m, id)) == 0
				}
			}
			known = known && !x.exportsToNode(m) && !x.loaded(m)
		}
		x.browser[m] = known
	}
	return known
}

// exportsToNode reports a file that names module or exports of Node outside of its
// functions: module.exports = f, exports.run = f. A library for the browser that checks for
// them in its wrapper function (typeof module === 'object') does not.
func (x *rootSearch) exportsToNode(m *sourceModule) bool {
	found := false
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if found || aFunction(n) {
			return
		}
		if n.Kind() == "identifier" {
			if name := n.Utf8Text(m.src); (name == "module" || name == "exports") && len(x.set.nameDefs(m, n)) == 0 {
				found = true
			}
			return
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(m.tree.RootNode())
	return found
}

// loaded reports a file that a file of the project loads, by import or require.
func (x *rootSearch) loaded(m *sourceModule) bool {
	if x.loadedFiles == nil {
		x.loadedFiles = map[*sourceModule]bool{}
		for _, at := range x.set.modules {
			for _, imp := range at.imports {
				if target := x.set.importModule(at, imp.module); target != nil && target != at {
					x.loadedFiles[target] = true
				}
			}
			walkCalls(at.tree.RootNode(), func(call *sitter.Node) {
				if path, loads := moduleLoad(at, call); loads {
					if target := x.set.importModule(at, path); target != nil && target != at {
						x.loadedFiles[target] = true
					}
				}
			})
		}
	}
	return x.loadedFiles[m]
}
