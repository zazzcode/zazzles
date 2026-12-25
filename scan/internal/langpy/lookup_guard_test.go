package langpy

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
// the operation like `value in allowed`. A condition that only asks whether
// the value is there is none. Each operation kind is tried with each condition.
func TestPythonLookupOfTheValueIsAControl(t *testing.T) {
	operations := map[string]string{
		"command_execution_candidate": "subprocess.run(value, shell=True)",
		"path_traversal_candidate":    "return open(value).read()",
		"open_redirect_candidate":     "return redirect(value)",
		"ssrf_candidate":              "return urllib.request.urlopen(value).read()",
		"code_execution_candidate":    "return str(eval(value))",
	}
	conditions := []struct {
		name, test string
		enclosing  bool
		guards     int
	}{
		// Weak: nothing limits the value.
		{"there", "not value", false, 0},
		{"other-read", `not value or not request.args.get("token")`, false, 0},
		{"other-lookup", `not value or not known.get("fixed")`, false, 0},
		{"default", `not known.get("fixed", value)`, false, 0},
		// Safe: the value must be a key of the project's table.
		{"lookup", "not known.get(value)", false, 1},
		{"lookup-none", "known.get(value) is None", false, 1},
		{"lookup-default", "not known.get(value, False)", false, 1},
		{"lookup-then", "known.get(value)", true, 1},
		{"lookup-pair", "not known.get((\"a\", value))", false, 1},
		{"index", "not known[value]", false, 1},
		{"member", "value not in known", false, 1},
		// Unclear: any other read with the value as its key. The text does not
		// say what the receiver is, so the condition is kept for the model.
		{"request-lookup", "not request.args.get(value)", false, 1},
		{"unknown-receiver", "not client.get(value)", false, 1},
	}
	var b strings.Builder
	b.WriteString("import subprocess\nimport urllib.request\nfrom flask import Flask, abort, redirect, request\napp = Flask(__name__)\nknown = {\"uptime\": 1}\n")
	for kind, operation := range operations {
		for _, c := range conditions {
			b.WriteString("\n@app.route(\"/" + kind + "/" + c.name + "\")\ndef " + strings.ReplaceAll(kind+"_"+c.name, "-", "_") + "():\n    value = request.args.get(\"v\", \"\")\n")
			if c.enclosing {
				b.WriteString("    if " + c.test + ":\n        " + operation + "\n    return \"no\"\n")
			} else {
				b.WriteString("    if " + c.test + ":\n        abort(400)\n    " + operation + "\n    return \"ok\"\n")
			}
		}
	}
	got := guardCounts(t, "app.py", b.String())
	for kind := range operations {
		for _, c := range conditions {
			key := "/" + kind + "/" + c.name + " " + kind
			n, ok := got[key]
			if !ok {
				t.Errorf("%s: no record", key)
			} else if n != c.guards {
				t.Errorf("%s: %d controls for `%s`, want %d", key, n, c.test, c.guards)
			}
		}
	}
}
