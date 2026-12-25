package langjs

import (
	"strings"
	"testing"
)

// guardCounts gives, for each route and record kind, how many conditions the
// scan recorded as a control of the operation.
func guardCounts(t *testing.T, name, source string) map[string]int {
	t.Helper()
	root := t.TempDir()
	writeSource(t, root, name, source)
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	routes := map[string]string{}
	for _, e := range r.Entries {
		routes[e.ID] = e.HTTPRoute().PathPattern
	}
	out := map[string]int{}
	for _, u := range r.Uses {
		if u.Completeness != nil {
			out[routes[u.EntryID]+" "+u.Kind] = len(u.Completeness.Evidence["guard"])
		}
	}
	return out
}

// A condition that looks the value up, `allowed.get(value)`, is a control of
// the operation like `allowed.has(value)`. A condition that only asks whether
// the value is there is none. Each operation kind is tried with each condition.
func TestLookupOfTheValueIsAControl(t *testing.T) {
	operations := map[string]string{
		"command_execution_candidate": "exec(value,()=>res.end());",
		"path_traversal_candidate":    "fs.readFile(value,(e,d)=>res.end(d));",
		"open_redirect_candidate":     "res.redirect(value);",
		"ssrf_candidate":              "fetch(value).then(()=>res.end());",
	}
	conditions := []struct {
		name, test string
		enclosing  bool
		guards     int
	}{
		// Weak: nothing limits the value.
		{"there", "!value", false, 0},
		{"other-read", "!value||!req.get('token')", false, 0},
		{"other-lookup", "!value||!known.get('fixed')", false, 0},
		{"default", "!known.get('fixed',value)", false, 0},
		// Safe: the value must be a key of the project's table.
		{"lookup", "!known.get(value)", false, 1},
		{"lookup-undefined", "known.get(value)===undefined", false, 1},
		{"lookup-then", "known.get(value)", true, 1},
		{"index", "!table[value]", false, 1},
		{"index-undefined", "table[value]===undefined", false, 1},
		{"member", "!known.has(value)", false, 1},
		// Unclear: any other read with the value as its key. The text does not
		// say what the receiver is, so the condition is kept for the model.
		{"request-lookup", "!req.get(value)", false, 1},
		{"unknown-receiver", "!client.get(value)", false, 1},
	}
	var b strings.Builder
	b.WriteString("const express=require('express');const fs=require('fs');const {exec}=require('child_process');const app=express();\nconst known=new Map([['uptime',1]]);const table={uptime:1};\n")
	for kind, operation := range operations {
		for _, c := range conditions {
			b.WriteString("app.get('/" + kind + "/" + c.name + "',(req,res)=>{const value=req.query.v;")
			if c.enclosing {
				b.WriteString("if(" + c.test + "){" + operation + "}});\n")
			} else {
				b.WriteString("if(" + c.test + "){return res.sendStatus(400);}" + operation + "});\n")
			}
		}
	}
	got := guardCounts(t, "server.js", b.String())
	for kind := range operations {
		for _, c := range conditions {
			key := "/" + kind + "/" + c.name + " " + kind
			n, ok := got[key]
			if kind == "path_traversal_candidate" {
				// Paths have their own reader. It keeps every call that takes the
				// value. It does not recognize an index test, `table[value]`, as a
				// control of a path (docs/scan/protection-forms.md, "Not
				// recognized"; TestProtectionCatalogBijection, "subscript membership").
				switch c.name {
				case "default":
					c.guards = 1
				case "index":
					c.guards = 0
				}
			}
			if !ok {
				t.Errorf("%s: no record", key)
			} else if n != c.guards {
				t.Errorf("%s: %d controls for `%s`, want %d", key, n, c.test, c.guards)
			}
		}
	}
}
