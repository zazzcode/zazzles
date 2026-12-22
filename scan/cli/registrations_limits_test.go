package cli

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// savedRowAt returns the saved row at a line of a file, or nil.
func savedRowAt(s *analysis.SharedCodeReport, file string, line int) *analysis.Registration {
	for i := range s.Registrations {
		if at := s.Registrations[i].Site.Span; at.File == file && at.StartLine == line {
			return &s.Registrations[i]
		}
	}
	return nil
}

// TestRegistrationBudgets is 06.4 for the narrowing and the budgets, on one generated
// Python project. Untied rows appear only for a definition that the project never calls,
// and none for a line inside a handler. A function entry handed to an object with no other
// entries gives an untied row; a function entry's line with no object gives none. The budgets cut after the narrowing: 64 lines of one definition (tied rows
// first), 64 untied rows of one file and 512 of the scan, in source order; every cut is
// counted on the row or the scan.
func TestRegistrationBudgets(t *testing.T) {
	files := map[string]string{}
	var handlers strings.Builder
	handlers.WriteString("import os\n")
	for i := range 606 {
		fmt.Fprintf(&handlers, "\n\ndef h%d(event):\n    return event\n", i)
	}
	handlers.WriteString("\n\ndef called(event):\n    return event\n")
	handlers.WriteString("\n\ndef risky(event):\n    os.system(event)\n")
	handlers.WriteString("\n\ndef loose(event):\n    os.system(event)\n")
	handlers.WriteString("\n\ndef guard(req):\n    return True\n")
	files["handlers.py"] = handlers.String()
	// a.py: 66 untied rows; b0.py to b8.py: 60 each; app.py: one (risky). In source order
	// a.py keeps 64, app.py 1, b0.py to b6.py 420 and b7.py 27: 512 in all, 95 cut. The row
	// of risky names an object whose only entry is its own function entry: it states no tie
	// (object_tie none) and counts as untied.
	untied := func(name string, from, n int) {
		var b strings.Builder
		b.WriteString("from hooks import Pipeline\n")
		for i := range n {
			fmt.Fprintf(&b, "from handlers import h%d\n", from+i)
		}
		b.WriteString("\nbus = Pipeline()\n")
		for i := range n {
			fmt.Fprintf(&b, "bus.on(h%d)\n", from+i)
		}
		files[name] = b.String()
	}
	untied("a.py", 0, 66)
	for f := range 9 {
		untied(fmt.Sprintf("b%d.py", f), 66+60*f, 60)
	}
	// app.py: one route, guard handed 70 times to its object (64 kept, the last counts 6);
	// a definition that the project calls, a line inside the handler, a function entry on
	// an object with no other entries, and one with no object.
	var app strings.Builder
	app.WriteString(`import os
from flask import Flask, request
from hooks import Pipeline, register
from handlers import called, risky, loose, guard, h599

app = Flask(__name__)
side = Pipeline()
other = Pipeline()
other.on(called)
called("x")
side.on(risky)
register(loose)
`)
	for range 70 {
		app.WriteString("app.before_request(guard)\n")
	}
	app.WriteString(`

@app.get("/a")
def a():
    other.on(h599)
    os.system(request.args["c"])
    return "a"
`)
	files["app.py"] = app.String()

	r, _ := registrationsOf(t, "py", files)
	r.BudgetRegistered() // the scan's budget, once after the languages are merged (parse.Assemble)
	s := analysis.SharedCode(r)
	perFile := map[string]int{}
	for _, row := range s.Registrations {
		if len(row.EntryIDs) == 0 && row.ObjectID != nil && strings.HasPrefix(row.Site.Span.File, "b") || row.Site.Span.File == "a.py" {
			perFile[row.Site.Span.File]++
		}
	}
	want := map[string]int{"a.py": 64, "b0.py": 60, "b1.py": 60, "b2.py": 60, "b3.py": 60, "b4.py": 60, "b5.py": 60, "b6.py": 60, "b7.py": 27}
	for file, n := range want {
		if perFile[file] != n {
			t.Errorf("%s: %d untied rows, want %d", file, perFile[file], n)
		}
	}
	if perFile["b8.py"] != 0 || s.UntiedLeftOut != 95 {
		t.Errorf("b8.py %d rows, untied_left_out %d, want 0 and 95", perFile["b8.py"], s.UntiedLeftOut)
	}
	guards := 0
	for _, row := range s.Registrations {
		if row.Site.Span.File != "app.py" || row.Definition == nil || row.Definition.Name == nil || *row.Definition.Name != "guard" {
			continue
		}
		guards++
		if row.LinesLeftOut > 0 && (row.LinesLeftOut != 6 || row.Site.Span.StartLine != 76 || !slices.Contains(row.Limits, parse.LimitLinesLeftOut)) {
			t.Errorf("guard: %d lines left out at line %d %v, want 6 at the last kept line 76", row.LinesLeftOut, row.Site.Span.StartLine, row.Limits)
		}
	}
	if guards != 64 {
		t.Errorf("%d rows of guard, want 64", guards)
	}
	for line, why := range map[int]string{9: "a definition that the project calls", 12: "a function entry's line with no object", 86: "a line inside a handler"} {
		if row := savedRowAt(s, "app.py", line); row != nil {
			t.Errorf("app.py:%d (%s) saved: %+v", line, why, *row)
		}
	}
	risky := savedRowAt(s, "app.py", 11)
	if risky == nil || len(savedTies(r, s, *risky)) != 0 {
		t.Fatalf("app.py:11: a function entry handed to an object with no other entries gives no untied row: %+v", risky)
	}
}

// TestRegistrationLimits is 06.4 for the closed list of limits: each limit that 06 sets is
// produced by one fixture, a row whose entry lies in a file of tests beside an unread test
// carries files_unread and a row of the application does not, and a value that names no
// definition is a count on its object, never a row. 06 does not set entries_left_out (no
// budget of entries for a row); it stays in the closed list that the readers accept
// (TestSharedCodeRegistrations).
func TestRegistrationLimits(t *testing.T) {
	var again strings.Builder
	for range 66 {
		again.WriteString("app.before_request(again)\n")
	}
	r, _ := registrationsOf(t, "py", map[string]string{
		"app.py": `import os
from flask import Flask, request
from auth import check, audit, again

app = Flask(__name__)
app.before_request(check)
if os.environ.get("X"):
    app.before_request(audit)
app.before_request(handlers[0])
app.before_request(*more)
` + again.String() + `

@app.get("/a")
def a():
    os.system(request.args["c"])
    return "a"
`,
		"auth.py": "def check(req):\n    return True\n\n\ndef audit(req):\n    return True\n\n\ndef again(req):\n    return True\n",
		"tests/test_server.py": `import os
from flask import Flask, request
from auth import check

tapp = Flask(__name__)
tapp.before_request(check)


@tapp.get("/t")
def t():
    os.system(request.args["c"])
    return "t"
`,
		"tests/test_other.py": "def test_one():\n    assert True\n",
	})
	py := analysis.SharedCode(r)
	rj, _ := registrationsOf(t, "js", map[string]string{
		"package.json": `{"name": "app"}`,
		"app.js": `const { exec } = require('child_process');
const { audit } = require('./auth');

this.app.post('/b', audit, (req, res) => { exec(req.query.c); res.send('b'); });
`,
		"auth.js": "function audit(req, res, next) { next(); }\nmodule.exports = { audit };\n",
	})
	js := analysis.SharedCode(rj)

	for _, tc := range []struct {
		s     *analysis.SharedCodeReport
		file  string
		line  int
		limit string
	}{
		{py, "app.py", 8, parse.LimitConditional},
		{py, "app.py", 74, parse.LimitLinesLeftOut},
		{py, "tests/test_server.py", 6, parse.LimitFilesUnread},
		{js, "app.js", 4, parse.LimitObjectUnresolved},
	} {
		row := savedRowAt(tc.s, tc.file, tc.line)
		if row == nil || !slices.Equal(row.Limits, []string{tc.limit}) {
			t.Errorf("%s:%d: %+v, want the one limit %s", tc.file, tc.line, row, tc.limit)
		}
	}
	if row := savedRowAt(py, "app.py", 74); row == nil || row.LinesLeftOut != 2 {
		t.Errorf("app.py:74: %+v, want 2 lines left out", row)
	}
	if row := savedRowAt(py, "app.py", 6); row == nil || len(row.Limits) != 0 {
		t.Errorf("app.py:6, a row of the application beside an unread test: %+v, want no limit", row)
	}
	object := slices.IndexFunc(py.Objects, func(o analysis.RegistrationObject) bool { return o.Span.File == "app.py" && o.Span.StartLine == 5 })
	// Two: handlers[0] and *more. __name__ in Flask(__name__), a name that the language
	// binds in every module, is no value of the project.
	if object < 0 || py.Objects[object].UnresolvedValues != 2 {
		t.Errorf("the object app: %+v, want 2 values that name no definition counted", py.Objects)
	}
	for _, s := range []*analysis.SharedCodeReport{py, js} {
		for _, row := range s.Registrations {
			if row.Definition == nil || slices.Contains(row.Limits, analysis.RegistrationLimitEntriesLeftOut) {
				t.Errorf("%s:%d: %v, a limit that 06 never sets", row.Site.Span.File, row.Site.Span.StartLine, row.Limits)
			}
		}
	}
}

// TestRegistrationObjectNotHandedToItself: a call on an object that passes the object
// itself, app.add_middleware(Trace, original_app=app) with Trace of a package, hands it to
// no other object, so the object has no handed_to row that names itself; a router handed
// to the application has one.
func TestRegistrationObjectNotHandedToItself(t *testing.T) {
	r, _ := registrationsOf(t, "py", map[string]string{
		"app.py": `import os
from fastapi import FastAPI, APIRouter, Request
from tracing.middleware import Trace
from auth import check

app = FastAPI()
orders = APIRouter()
app.add_middleware(Trace, original_app=app)
app.use(check)
orders.use(check)


@app.get("/health")
def health(request: Request):
    os.system(request.query_params["c"])
    return "h"


@orders.get("/orders")
def list_orders(request: Request):
    os.system(request.query_params["c"])
    return "o"


app.include_router(orders)
`,
		"auth.py": "def check(request):\n    return True\n",
	})
	s := analysis.SharedCode(r)
	handed := 0
	for _, o := range s.Objects {
		for _, h := range o.HandedTo {
			if h.ObjectID == o.ID {
				t.Errorf("object %v is handed to itself at line %d", o.Label, h.Span.StartLine)
			}
			handed++
		}
	}
	if len(s.Objects) != 2 || handed != 1 {
		t.Errorf("%d objects, %d handed_to rows, want app and orders, and the one of orders to app", len(s.Objects), handed)
	}
}

// TestRegistrationObjectsOnlyWithRows (06, lead decision 5): an object is saved only when a
// saved row names it. An application with routes and no registered function gives no
// object, and a line that hands an object to it is no handed_to row.
func TestRegistrationObjectsOnlyWithRows(t *testing.T) {
	r, _ := registrationsOf(t, "py", map[string]string{
		"app.py": `import os
from flask import Flask, Blueprint, request
from auth import check

app = Flask(__name__)
admin = Flask("admin")
pages = Blueprint("pages", __name__)
app.before_request(check)


@app.get("/a")
def a():
    os.system(request.args["c"])
    return "a"


@admin.get("/b")
def b():
    os.system(request.args["c"])
    return "b"


@pages.get("/p")
def p():
    os.system(request.args["c"])
    return "p"


admin.register_blueprint(pages)
`,
		"auth.py": "def check():\n    return True\n",
	})
	s := analysis.SharedCode(r)
	if len(s.Objects) != 1 || s.Objects[0].Label == nil || *s.Objects[0].Label != "app" || len(s.Objects[0].HandedTo) != 0 {
		t.Fatalf("objects %+v, want app alone", s.Objects)
	}
	for _, g := range s.Registrations {
		if g.ObjectID != nil && *g.ObjectID != s.Objects[0].ID {
			t.Errorf("row %s names an object that is not saved", g.ID)
		}
	}
}
