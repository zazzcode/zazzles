package langjs

import (
	"fmt"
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

type lookupRecord struct {
	deps   map[string]bool
	status string
}

// lookupRecords indexes a scan's records by route, kind and sink, with their
// dependency sources and offline status.
func lookupRecords(t *testing.T, files map[string]string, off bool) map[string][]lookupRecord {
	t.Helper()
	moduleLookupOff = off
	defer func() { moduleLookupOff = false }()
	r := analyzeMemberFiles(t, files)
	report.Enrich(r)
	status := map[string]string{}
	for _, f := range r.Findings {
		status[f.UseID] = f.Status
	}
	routes := map[string]string{}
	for _, e := range r.Entries {
		routes[e.ID] = e.HTTPRoute().Method + " " + e.HTTPRoute().PathPattern
	}
	out := map[string][]lookupRecord{}
	for _, u := range r.Uses {
		k := fmt.Sprintf("%s|%s|%s:%d-%d", routes[u.EntryID], u.Kind, u.Sink.Span.File, u.Sink.Span.StartByte, u.Sink.Span.EndByte)
		deps := map[string]bool{}
		for _, d := range u.Dependencies {
			deps[fmt.Sprintf("%s@%s:%d", d.Source.Text, d.Source.Span.File, d.Source.Span.StartByte)] = true
		}
		out[k] = append(out[k], lookupRecord{deps, status[u.ID]})
	}
	return out
}

// TestModuleLookupOnlyAdds is the property of the shared module lookup: for
// helper bodies of every shape, each record of the scan with the lookup
// switched off is still there with the lookup on, with the same or more
// dependency sources and a status no closer to Protected. Only validation
// records of fields that now reach an operation may fold into it.
func TestModuleLookupOnlyAdds(t *testing.T) {
	type body struct{ name, helper, read string }
	var bodies []body
	for _, src := range unmodeledSources {
		for _, shape := range resultShapes {
			b := strings.Replace(shape.body, "greet(name) { ", "greet(name) { "+src.setup, 1)
			bodies = append(bodies, body{src.name + "/" + shape.name, strings.ReplaceAll(b, "SRC", src.expr), shape.read})
		}
	}
	bodies = append(bodies,
		body{"lookup by comparison", "function greet(name) { return users.find((u) => u.name === name); }", "r"},
		body{"constant", "function greet(name) { return 'hello'; }", "r"},
		body{"concatenated query", "function greet(name) { return pool.query(\"SELECT '\" + name + \"'\"); }", "r.rows[0]"},
		body{"method", "const api = { greet(name) { return pool.query(" + unmodeledSQL + "); } };\nconst greet = api.greet;", "r"},
	)
	for _, b := range bodies {
		t.Run(b.name, func(t *testing.T) {
			files := map[string]string{
				"store.js": unmodeledPrelude + b.helper + "\nmodule.exports = { greet };\n",
				"app.js": "const express = require('express');\nconst store = require('./store');\nconst { greet } = require('./store');\nconst app = express();\n" +
					"app.get('/m', async (req, res) => {\n  const r = await store.greet(req.query.name);\n  res.send('<p>' + " + b.read + " + '</p>');\n});\n" +
					"app.get('/d', async (req, res) => {\n  const r = await greet(req.query.id);\n  res.json({ out: " + b.read + " });\n});\napp.listen(3000);\n",
			}
			before, after := lookupRecords(t, files, true), lookupRecords(t, files, false)
			for k, olds := range before {
				news := after[k]
				if len(news) < len(olds) {
					if strings.Contains(k, "|input_validation_candidate|") {
						continue
					}
					t.Fatalf("record lost: %s", k)
				}
				for i, o := range olds {
					n := news[i]
					for d := range o.deps {
						if !n.deps[d] {
							t.Fatalf("%s lost dependency %s", k, d)
						}
					}
					if statusDistance[n.status] < statusDistance[o.status] {
						t.Fatalf("%s status %s -> %s", k, o.status, n.status)
					}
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
