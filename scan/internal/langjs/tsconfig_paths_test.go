package langjs

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// TestJSSpecifierNamesTypeScriptFile: a TypeScript project written for ESM
// imports its own TypeScript files with the JavaScript extension the compiled
// output will have ("./db.js" names db.ts). The handler and the sink across the
// files must resolve exactly as they do for the extensionless "./db".
func TestJSSpecifierNamesTypeScriptFile(t *testing.T) {
	uses := func(spec string) []string {
		t.Helper()
		root := t.TempDir()
		writeSource(t, root, "db.ts", `export function runQuery(q: string) { db.query('SELECT * FROM t WHERE x = ' + q) }`)
		writeSource(t, root, "handler.ts", `import { runQuery } from '`+spec+`';
export function handler(req, res) { runQuery(req.query.q) }`)
		writeSource(t, root, "server.ts", `import express from 'express';
import { handler } from '`+strings.Replace(spec, "db", "handler", 1)+`';
const app = express();
app.get('/x', handler);`)
		report, err := Analyze(root, "server.ts")
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, u := range report.Uses {
			out = append(out, u.Kind+" "+u.Sink.Span.File+" "+u.Sink.Text)
		}
		return out
	}
	want := uses("./db")
	if len(want) == 0 || !strings.Contains(strings.Join(want, "\n"), "db.ts db.query(") {
		t.Fatalf("the extensionless baseline must reach the sink in db.ts: %q", want)
	}
	if got := uses("./db.js"); !reflect.DeepEqual(got, want) {
		t.Fatalf("./db.js must name db.ts as ./db does:\n got %q\nwant %q", got, want)
	}
}

// TestModuleCandidatesJSExtension pins the extension substitution for
// relative and alias specifiers, and that an existing JavaScript file keeps
// its place ahead of the TypeScript one.
func TestModuleCandidatesJSExtension(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "tsconfig.json", `{"compilerOptions": {"baseUrl": ".", "paths": {"@/*": ["src/*"]}}}`)
	set := &moduleSet{root: root, modules: map[string]*sourceModule{}, allowed: map[string]bool{}}
	m := &sourceModule{file: "src/a.ts"}
	for _, c := range []struct {
		spec string
		want []string // present, in this relative order
	}{
		{"./b.js", []string{"src/b.js", "src/b.ts", "src/b.tsx"}},
		{"./b.jsx", []string{"src/b.jsx", "src/b.tsx", "src/b.ts"}},
		{"./b.mjs", []string{"src/b.mjs", "src/b.mts"}},
		{"./b.cjs", []string{"src/b.cjs", "src/b.cts"}},
		{"../lib/b.js", []string{"lib/b.js", "lib/b.ts"}},
		{"@/b.js", []string{"src/b.js", "src/b.ts", "src/b.tsx"}},
		{"lib/b.mjs", []string{"lib/b.mjs", "lib/b.mts"}},
	} {
		got := set.moduleCandidates(m, c.spec)
		last := -1
		for _, w := range c.want {
			i := slices.Index(got, w)
			if i < 0 || i < last {
				t.Fatalf("%s: want %v in this order within %v", c.spec, c.want, got)
			}
			last = i
		}
	}
	// Only a JavaScript extension is substituted.
	for _, spec := range []string{"./b", "./b.json", "./b.ts", "./b.service"} {
		named := spec == "./b" || spec == "./b.ts" // these name b.ts themselves
		for _, p := range set.moduleCandidates(m, spec) {
			if p == "src/b.mts" || p == "src/b.cts" || (!named && (p == "src/b.ts" || p == "src/b.tsx")) {
				t.Fatalf("%s must not name %s: %v", spec, p, set.moduleCandidates(m, spec))
			}
		}
	}
}
