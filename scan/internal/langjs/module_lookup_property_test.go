package langjs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/report"
)

// statusDistance orders offline statuses by their distance from Protected; a
// higher number is further from it.
var statusDistance = map[string]int{
	"protected_for_claim": 0, "not_applicable": 0, "needs_evidence": 1, "needs_review": 2,
	"supported_potential": 3, "poor_practice": 3, "confirmed_vulnerability": 4,
}

type lookupCase struct {
	name  string
	files map[string]string
}

// lookupCallers reach the helper greet of store.js in every way a caller can.
const lookupCallers = "const express = require('express');\nconst store = require('./store');\nconst { greet } = require('./store');\n" +
	"import * as ns from './store.js';\nimport def from './store.js';\nconst app = express();\n" +
	"app.get('/m', async (req, res) => {\n  const r = await store.greet(req.query.m);\n  res.send('<p>' + READ + '</p>');\n});\n" +
	"app.get('/d', async (req, res) => {\n  const r = await greet(req.query.d);\n  res.json({ out: READ });\n});\n" +
	"app.get('/n', async (req, res) => {\n  const r = await ns.greet(req.query.n);\n  res.send('<p>' + READ + '</p>');\n});\n" +
	"app.get('/f', async (req, res) => {\n  const r = await def.greet(req.query.f);\n  res.send('<p>' + READ + '</p>');\n});\napp.listen(3000);\n"

// lookupCases are helper bodies of every shape and source, and holder objects
// of every member form, each exported from store.js and called in every way.
func lookupCases() []lookupCase {
	var cases []lookupCase
	add := func(name, store, read string) {
		cases = append(cases, lookupCase{name, map[string]string{
			"store.js": unmodeledPrelude + store,
			"app.js":   strings.ReplaceAll(lookupCallers, "READ", read),
		}})
	}
	for _, src := range unmodeledSources {
		for _, shape := range resultShapes {
			b := strings.Replace(shape.body, "greet(name) { ", "greet(name) { "+src.setup, 1)
			add(src.name+"/"+shape.name, strings.ReplaceAll(b, "SRC", src.expr)+"\nmodule.exports = { greet };\n", shape.read)
		}
	}
	query := "pool.query(" + unmodeledSQL + ")"
	for _, extra := range []struct{ name, store, read string }{
		{"lookup by comparison", "function greet(name) { return users.find((u) => u.name === name); }\nmodule.exports = { greet };\n", "r"},
		{"constant", "function greet(name) { return 'hello'; }\nmodule.exports = { greet };\n", "r"},
		{"concatenated query", "function greet(name) { return pool.query(\"SELECT '\" + name + \"'\"); }\nmodule.exports = { greet };\n", "r.rows[0]"},
		{"holder with an inline arrow", "const store = { greet: async (name) => " + query + " };\nmodule.exports = store;\n", "r.rows[0].n"},
		{"holder with a function", "const store = { greet: async function (name) { return " + query + "; } };\nmodule.exports = store;\n", "r.rows[0].n"},
		{"holder with a method", "const store = { async greet(name) { return " + query + "; } };\nmodule.exports = store;\n", "r.rows[0].n"},
		{"holder with a shorthand", "async function greet(name) { return " + query + "; }\nconst store = { greet };\nmodule.exports = store;\n", "r.rows[0].n"},
	} {
		add(extra.name, extra.store, extra.read)
	}
	return cases
}

// lookupSignatures scans a case and lists each record as route, kind, sink,
// dependency sources and offline status, sorted.
func lookupSignatures(t *testing.T, files map[string]string, off bool) []string {
	t.Helper()
	newModuleSetHook = func(s *moduleSet) { s.lookupOff = off }
	defer func() { newModuleSetHook = nil }()
	r := analyzeMemberFiles(t, files)
	report.Enrich(r)
	status := map[string]string{}
	for _, f := range r.Findings {
		status[f.UseID] = f.Status
	}
	names := map[string]string{}
	for _, e := range r.Entries {
		names[e.ID] = e.Name
	}
	var out []string
	for _, u := range r.Uses {
		var deps []string
		for _, d := range u.Dependencies {
			deps = append(deps, fmt.Sprintf("%s@%s:%d", d.Source.Text, d.Source.Span.File, d.Source.Span.StartByte))
		}
		sort.Strings(deps)
		deps = slices.Compact(deps)
		out = append(out, fmt.Sprintf("%s|%s|%s:%d-%d|%s|%s", names[u.EntryID], u.Kind, u.Sink.Span.File, u.Sink.Span.StartByte, u.Sink.Span.EndByte, strings.Join(deps, ","), status[u.ID]))
	}
	sort.Strings(out)
	return out
}

var caseDirName = regexp.MustCompile(`[^a-z0-9]+`)

// TestWriteLookupCases writes every case into the directory named by
// ZAZZLES_LOOKUP_CASES, so the stage build can scan them for the golden file.
func TestWriteLookupCases(t *testing.T) {
	dir := os.Getenv("ZAZZLES_LOOKUP_CASES")
	if dir == "" {
		t.Skip("set ZAZZLES_LOOKUP_CASES to write the cases")
	}
	for _, c := range lookupCases() {
		root := filepath.Join(dir, caseDirName.ReplaceAllString(strings.ToLower(c.name), "_"))
		writeSource(t, root, "package.json", memberPackage)
		for f, src := range c.files {
			writeSource(t, root, f, src)
		}
	}
}

// TestModuleLookupOffEqualsStage checks the switch: with the shared module
// lookup off, every case gives exactly the records the stage build gives
// (testdata/module_lookup_stage.json, written from the stage binary over the
// cases TestWriteLookupCases writes).
func TestModuleLookupOffEqualsStage(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "module_lookup_stage.json"))
	if err != nil {
		t.Fatal(err)
	}
	var stage map[string][]string
	if err := json.Unmarshal(data, &stage); err != nil {
		t.Fatal(err)
	}
	cases := lookupCases()
	if len(stage) != len(cases) {
		t.Fatalf("golden file has %d cases, want %d", len(stage), len(cases))
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := stage[caseDirName.ReplaceAllString(strings.ToLower(c.name), "_")]
			if got := lookupSignatures(t, c.files, true); strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Fatalf("records with the lookup off differ from stage\n got: %q\nwant: %q", got, want)
			}
		})
	}
}

// TestModuleLookupOnlyAdds is the property of the shared module lookup: for
// every case, each record of the scan with the lookup switched off is still
// there with it on, with the same or more dependency sources and a status no
// closer to Protected. Only validation records of fields that now reach an
// operation may fold into it.
func TestModuleLookupOnlyAdds(t *testing.T) {
	parse := func(sig string) (key string, deps []string, status string) {
		p := strings.Split(sig, "|")
		if p[3] != "" {
			deps = strings.Split(p[3], ",")
		}
		return strings.Join(p[:3], "|"), deps, p[4]
	}
	for _, c := range lookupCases() {
		t.Run(c.name, func(t *testing.T) {
			after := map[string][]string{}
			for _, sig := range lookupSignatures(t, c.files, false) {
				k, _, _ := parse(sig)
				after[k] = append(after[k], sig)
			}
			used := map[string]int{}
			for _, sig := range lookupSignatures(t, c.files, true) {
				k, deps, status := parse(sig)
				if used[k] >= len(after[k]) {
					if strings.Contains(k, "|input_validation_candidate|") {
						continue
					}
					t.Fatalf("record lost: %s", sig)
				}
				_, newDeps, newStatus := parse(after[k][used[k]])
				used[k]++
				for _, d := range deps {
					if !strings.Contains(","+strings.Join(newDeps, ",")+",", ","+d+",") {
						t.Fatalf("%s lost dependency %s", k, d)
					}
				}
				if statusDistance[newStatus] < statusDistance[status] {
					t.Fatalf("%s status %s -> %s", k, status, newStatus)
				}
			}
		})
	}
}

// TestModuleLookupNestedResultTime covers the reviewer's stress input: a
// helper returns eight fields on eight shared levels. The lookup adds no walk
// over members, so the scan stays fast.
func TestModuleLookupNestedResultTime(t *testing.T) {
	var b strings.Builder
	b.WriteString("function greet(name) {\n  const l0 = { ")
	for f := 0; f < 8; f++ {
		fmt.Fprintf(&b, "f%d: pool.query(%s), ", f, unmodeledSQL)
	}
	b.WriteString("};\n")
	for l := 1; l < 8; l++ {
		fmt.Fprintf(&b, "  const l%d = { ", l)
		for f := 0; f < 8; f++ {
			fmt.Fprintf(&b, "f%d: l%d, ", f, l-1)
		}
		b.WriteString("};\n")
	}
	b.WriteString("  return l7;\n}\n")
	start := time.Now()
	r := analyzeMemberFiles(t, map[string]string{
		"store.js": unmodeledPrelude + b.String() + "module.exports = { greet };\n",
		"app.js": "const express = require('express');\nconst store = require('./store');\nconst app = express();\n" +
			"app.get('/m', async (req, res) => {\n  const r = await store.greet(req.query.name);\n  res.send('<p>' + r.f0.f1.f2 + '</p>');\n});\napp.listen(3000);\n",
	})
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("scan took %s", d)
	}
	var found bool
	for _, u := range r.Uses {
		for _, d := range u.Dependencies {
			found = found || u.Kind == "xss_candidate" && d.Source.Text == "req.query.name"
		}
	}
	if !found {
		t.Fatal("page output record lacks the request value")
	}
}
