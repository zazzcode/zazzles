package langpy

import (
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// pathProtections lists "input: protection" for every source-to-operand path
// of the records, where input is the request key that the path starts from.
func pathProtections(uses []analysis.CandidateUse, paths func(analysis.CandidateUse) []analysis.CommandPath) []string {
	var out []string
	for _, u := range uses {
		for _, p := range paths(u) {
			d, input := u.Dependencies[p.Dependency], "?"
			for _, key := range []string{"first", "second"} {
				if slices.ContainsFunc(d.Transfers, func(e analysis.Evidence) bool { return strings.Contains(e.Text, "'"+key+"'") }) {
					input = key
				}
			}
			out = append(out, input+": "+p.Protection)
		}
	}
	sort.Strings(out)
	return out
}

const guardScopePrelude = `
import os
import pickle
from flask import Flask, abort, request
app = Flask(__name__)
ALLOWED = {"uptime", "date"}

def run(cmd):
    os.system(cmd)

def launch(line):
    os.system(line)

def listed(cmd):
    if cmd not in ALLOWED:
        return "no"
    run(cmd)
    return "yes"

def check(cmd):
    if cmd not in ALLOWED:
        raise ValueError("no")

def tidy(cmd):
    return cmd.strip()

def trimmed(value):
    clean = value.strip()
    os.system(clean)

def load(blob):
    return pickle.loads(blob)
`

// A check counts for a value only when it stands where that value has the name
// the check tests. Each route that another function's name made look checked is raw.
func TestPythonCheckOfAnotherValueIsNoGuard(t *testing.T) {
	routes := analyzeCommandUses(t, "app.py", guardScopePrelude+`
@app.route("/returned-other")
def returned_other():
    first = request.args['first']
    second = request.args['second']
    listed(first)
    run(second)
    return "x"

@app.route("/returned-same")
def returned_same():
    first = request.args['first']
    listed(first)
    run(first)
    return "x"

@app.route("/raised-other")
def raised_other():
    first = request.args['first']
    second = request.args['second']
    check(first)
    run(second)
    return "x"

@app.route("/local-name")
def local_name():
    first = request.args['first']
    second = request.args['second']
    cmd = first
    if cmd not in ALLOWED:
        return "no"
    run(second)
    return "x"

@app.route("/local-name-other-helper")
def local_name_other_helper():
    line = request.args['first']
    second = request.args['second']
    if line not in ALLOWED:
        return "no"
    launch(second)
    return "x"

@app.route("/passed-through")
def passed_through():
    first = request.args['first']
    second = request.args['second']
    cmd = first
    if cmd not in ALLOWED:
        return "no"
    os.system(tidy(second))
    return "x"

@app.route("/abort")
def with_abort():
    first = request.args['first']
    second = request.args['second']
    cmd = first
    if cmd not in ALLOWED:
        abort(403)
    os.system(tidy(second))
    return "x"

@app.route("/derived-elsewhere")
def derived_elsewhere():
    first = request.args['first']
    second = request.args['second']
    clean = first.strip()
    if clean not in ALLOWED:
        abort(403)
    trimmed(second)
    return "x"
`)
	for route, want := range map[string][]string{
		"/returned-other":          {"first: guarded", "second: raw"},
		"/returned-same":           {"first: guarded", "first: raw"},
		"/raised-other":            {"second: raw"},
		"/local-name":              {"second: raw"},
		"/local-name-other-helper": {"second: raw"},
		"/passed-through":          {"second: raw"},
		"/abort":                   {"second: raw"},
		"/derived-elsewhere":       {"second: raw"},
	} {
		if got := pathProtections(routes[route], func(u analysis.CandidateUse) []analysis.CommandPath { return u.Command.Paths }); !slices.Equal(got, want) {
			t.Errorf("%s: paths %q, want %q", route, got, want)
		}
	}
}

// The checks that did see the value stay: in the function of the operation, in
// its caller, around a nested function, and on a value derived beside the check.
func TestPythonCheckOfTheSameValueStaysAGuard(t *testing.T) {
	routes := analyzeCommandUses(t, "app.py", guardScopePrelude+`
@app.route("/in-helper")
def in_helper():
    listed(request.args['first'])
    return "x"

@app.route("/in-caller")
def in_caller():
    first = request.args['first']
    if first not in ALLOWED:
        return "no"
    run(first)
    return "x"

@app.route("/in-caller-abort")
def in_caller_abort():
    first = request.args['first']
    if first not in ALLOWED:
        abort(403)
    launch(first)
    return "x"

@app.route("/nested")
def nested():
    first = request.args['first']
    def go():
        if first not in ALLOWED:
            return "no"
        os.system(first)
        return "x"
    return go()

@app.route("/derived-here")
def derived_here():
    first = request.args['first']
    clean = first.strip()
    if clean not in ALLOWED:
        abort(403)
    run(first)
    return "x"

@app.route("/both")
def both():
    first = request.args['first']
    second = request.args['second']
    if first not in ALLOWED:
        return "no"
    run(first)
    run(second)
    return "x"
`)
	for route, want := range map[string][]string{
		"/in-helper":       {"first: guarded"},
		"/in-caller":       {"first: guarded"},
		"/in-caller-abort": {"first: guarded"},
		"/nested":          {"first: guarded"},
		"/derived-here":    {"first: guarded"},
		"/both":            {"first: guarded", "second: raw"},
	} {
		if got := pathProtections(routes[route], func(u analysis.CandidateUse) []analysis.CommandPath { return u.Command.Paths }); !slices.Equal(got, want) {
			t.Errorf("%s: paths %q, want %q", route, got, want)
		}
	}
}

// The rule is the same for another family that has source-to-operand paths.
func TestPythonCheckScopeHoldsForDeserialization(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "app.py", guardScopePrelude+`
@app.route("/other")
def other():
    first = request.args['first']
    second = request.args['second']
    blob = first
    if blob not in ALLOWED:
        return "no"
    load(second)
    return "x"

@app.route("/same")
def same():
    first = request.args['first']
    if first not in ALLOWED:
        return "no"
    load(first)
    return "x"
`)
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]string{}
	for _, e := range r.Entries {
		paths[e.ID] = e.HTTPRoute().PathPattern
	}
	got, controls := map[string][]string{}, map[string]int{}
	for _, u := range r.Uses {
		if u.Kind == analysis.DeserializationKind && paths[u.EntryID] != "" {
			route := paths[u.EntryID]
			got[route] = append(got[route], pathProtections([]analysis.CandidateUse{u}, func(u analysis.CandidateUse) []analysis.CommandPath { return u.Deserialization.Paths })...)
			controls[route] += len(u.Deserialization.Controls)
		}
	}
	for route, want := range map[string][]string{"/other": {"second: raw"}, "/same": {"first: guarded"}} {
		if !slices.Equal(got[route], want) {
			t.Errorf("%s: paths %q, want %q", route, got[route], want)
		}
	}
	// A record lists a control only when the check counts for a path.
	if controls["/other"] != 0 || controls["/same"] != 1 {
		t.Errorf("controls %v, want none for /other and one for /same", controls)
	}
}
