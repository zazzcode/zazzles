package langjs

import (
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// commandPathProtections lists "input: protection" for every source-to-operand
// path of the records, where input is the request key that the path starts from.
func commandPathProtections(uses []analysis.CandidateUse) []string {
	var out []string
	for _, u := range uses {
		for _, p := range u.Command.Paths {
			input := "?"
			for _, key := range []string{"first", "second"} {
				if strings.HasSuffix(u.Dependencies[p.Dependency].Source.Text, "."+key) {
					input = key
				}
			}
			out = append(out, input+": "+p.Protection)
		}
	}
	sort.Strings(out)
	return out
}

const guardScopeSource = jsCommandPrelude + `
function tidy(value) { const cmd = value; return cmd.trim(); }
function trimmed(value) { const clean = value.trim(); exec(clean); }
function run(line) { exec(line); }
function again(req) { const line = req.query.first; exec(line); }
const strip = function (value) { const cmd = value; return cmd.trim(); };

app.get('/local-in-helper', (req, res) => {
  const cmd = req.query.first;
  if (!ALLOWED.has(cmd)) { return res.send('no'); }
  const line = tidy(req.query.second);
  exec(line);
  res.send('x');
});
app.get('/local-in-function-value', (req, res) => {
  const cmd = req.query.first;
  if (!ALLOWED.has(cmd)) { return res.send('no'); }
  const line = strip(req.query.second);
  exec(line);
  res.send('x');
});
app.get('/derived-elsewhere', (req, res) => {
  const clean = req.query.first.trim();
  if (!ALLOWED.has(clean)) { return res.send('no'); }
  trimmed(req.query.second);
  res.send('x');
});

app.get('/direct', (req, res) => {
  const first = req.query.first;
  if (!ALLOWED.has(first)) { return res.send('no'); }
  exec(first);
  exec(req.query.second);
  res.send('x');
});
app.get('/in-caller', (req, res) => {
  const first = req.query.first;
  if (!ALLOWED.has(first)) { return res.send('no'); }
  run(first);
  res.send('x');
});
app.get('/closure', (req, res) => {
  const first = req.query.first;
  setTimeout(() => {
    if (!ALLOWED.has(first)) { return; }
    exec(first);
  }, 1);
  res.send('x');
});
app.get('/read-again', (req, res) => {
  if (ALLOWED.has(req.query.first)) { again(req); }
  res.send('x');
});
app.get('/read-another', (req, res) => {
  if (ALLOWED.has(req.query.second)) { again(req); }
  res.send('x');
});
app.get('/derived-here', (req, res) => {
  const first = req.query.first;
  const clean = first.trim();
  if (!ALLOWED.has(clean)) { return res.send('no'); }
  run(first);
  res.send('x');
});
`

// A check counts for a value only when it stands where that value has the name
// the check tests, in JavaScript and in TypeScript. The checks that did see the
// value stay. A request input is no variable of one function: a check of it in
// the caller stays when the called function reads the same input again.
func TestCheckOfAnotherValueIsNoGuard(t *testing.T) {
	for _, name := range []string{"app.js", "app.ts"} {
		routes := analyzeCommandUses(t, name, guardScopeSource)
		for route, want := range map[string][]string{
			"/local-in-helper":         {"second: raw"},
			"/local-in-function-value": {"second: raw"},
			"/derived-elsewhere":       {"second: raw"},
			"/direct":                  {"first: guarded", "second: raw"},
			"/in-caller":               {"first: guarded"},
			"/closure":                 {"first: guarded"},
			"/derived-here":            {"first: guarded"},
			"/read-again":              {"first: guarded"},
			"/read-another":            {"first: raw"},
		} {
			if got := commandPathProtections(routes[route]); !slices.Equal(got, want) {
				t.Errorf("%s %s: paths %q, want %q", name, route, got, want)
			}
		}
	}
}

// The rule is the same for another family, and a record lists a control only
// when the check counts for a path.
func TestCheckScopeHoldsForDeserialization(t *testing.T) {
	const reject = `if (crypto.createHash('md5').update(x).digest('hex') !== req.headers.digest) return res.sendStatus(403);`
	root := t.TempDir()
	writeSource(t, root, "app.js", `const express = require('express');
const serialize = require('node-serialize');
const crypto = require('node:crypto');
const app = express();
function tidy(value) { const x = value; return x.trim(); }
app.post('/other', (req, res) => {
  const x = req.body.first;
  `+reject+`
  return res.json(serialize.unserialize(tidy(req.body.second)));
});
app.post('/same', (req, res) => {
  const x = req.body.first;
  `+reject+`
  return res.json(serialize.unserialize(x));
});
`)
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	routes := map[string]string{}
	for _, e := range r.Entries {
		routes[e.ID] = e.HTTPRoute().PathPattern
	}
	want := map[string]string{"/other": "raw, 0 controls", "/same": "guarded, 1 controls"}
	for _, u := range r.Uses {
		if u.Kind != analysis.DeserializationKind {
			continue
		}
		f := u.Deserialization
		if got := f.Paths[0].Protection + ", " + strconv.Itoa(len(f.Controls)) + " controls"; len(f.Paths) != 1 || got != want[routes[u.EntryID]] {
			t.Errorf("%s: %s, want %s", routes[u.EntryID], got, want[routes[u.EntryID]])
		}
		delete(want, routes[u.EntryID])
	}
	if len(want) > 0 {
		t.Errorf("no record for %v", want)
	}
}
