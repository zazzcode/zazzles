package langpy

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// returnedHTML lists the HTML records of functions: the name of the entry and the line.
func returnedHTML(t *testing.T, files map[string]string) []string {
	t.Helper()
	r := pythonReport(t, files)
	names := map[string]string{}
	for _, e := range r.Entries {
		if e.Function != nil {
			names[e.ID] = e.Function.Name
		}
	}
	out := []string{}
	for _, u := range r.Uses {
		if u.Kind == "xss_candidate" && names[u.EntryID] != "" {
			out = append(out, fmt.Sprintf("%s %d", names[u.EntryID], u.Sink.Span.StartLine))
			if u.XSS.Protection == "encoded" || u.XSS.Protection == "sanitized" {
				t.Errorf("%s: %s", out[len(out)-1], u.XSS.Protection)
			}
		}
	}
	return out
}

// A function that the project does not call and that returns markup with a value read from a
// request has a record. Each pair of a middleware and a helper differs in one thing.
func TestReturnedHTMLOfAFunction(t *testing.T) {
	flask := "from flask import request, make_response, Response, jsonify, session\n"
	for _, tc := range []struct {
		name, code string
		want       []string
	}{
		{"hook", flask + "def deny():\n    return '<b>' + request.args['x'] + '</b>'\napp.before_request(deny)\n", []string{"deny 3"}},
		{"f-string", flask + "def deny():\n    return f\"<b>{request.form.get('x')}</b>\"\n", []string{"deny 3"}},
		{"variable", flask + "def deny():\n    h = '<b>' + request.args['x']\n    return h\n", []string{"deny 4"}},
		{"with a status", flask + "def deny():\n    return '<b>' + request.args['x'] + '</b>', 403\n", []string{"deny 3"}},
		{"helper of the project", flask + "def page(x):\n    return '<b>' + x\ndef deny():\n    return page(request.args['x'])\n", []string{"deny 5"}},
		{"response by its name", flask + "def deny():\n    return make_response('<b>' + request.args['x'])\n", []string{"deny 3"}},
		{"path of the request", flask + "def missing(e):\n    return '<b>' + request.path\n", []string{"missing 3"}},
		{"another name of the request", "from acme import request as rq\ndef deny():\n    return '<b>' + rq.args['x']\n", []string{"deny 3"}},
		{"parameter named request", "def deny(request):\n    return '<b>' + request.query['x']\n", []string{"deny 2"}},
		{"parameter with a type", "def deny(r: web.Request, call):\n    return '<b>' + r.query['x']\n", []string{"deny 2"}},
		{"request of an event", "def deny(event):\n    return '<b>' + event.request.args['x']\n", []string{"deny 2"}},
		{"request of an event in a variable", "def deny(event):\n    r = event.request\n    return '<b>' + r.args['x']\n", []string{"deny 3"}},
		{"class", "class Deny:\n    def __call__(self, request):\n        return Answer('<b>' + request.GET['x'])\n", []string{"Deny.__call__ 3"}},
		{"class with a response", "from acme import Response\nclass Deny:\n    def __call__(self, request):\n        return Response('<b>' + request.GET['x'])\n", []string{"Deny.__call__ 4"}},
		{"beside a dangerous call", flask + "import os\ndef deny():\n    os.system(request.args['c'])\n    return '<b>' + request.args['x']\n", []string{"deny 5"}},
		{"called and handed over", flask + "def deny():\n    return '<b>' + request.args['x']\napp.before_request(deny)\nx = deny()\n", []string{"deny 3"}},

		{"NO: helper with a parameter", "def badge(name):\n    return '<b>' + name + '</b>'\n", nil},
		{"NO: helper beside a request", flask + "def badge(name):\n    log(request.path)\n    return '<b>' + name + '</b>'\n", nil},
		{"NO: request in a text", "def badge(name):\n    return '<b> request.args: ' + name\n", nil},
		{"NO: parameter named request by itself", "def badge(request):\n    return '<b>' + request\n", nil},
		{"NO: field of an object", "class Card:\n    def html(self):\n        request = 1\n        return '<b>' + self.title\n", nil},
		{"NO: field of a parameter", "def badge(item):\n    request = 1\n    return '<b>' + item.name\n", nil},
		{"NO: markup without a request value", flask + "def deny():\n    x = request.args['x']\n    return '<b>no</b>'\n", nil},
		{"NO: no markup", flask + "def deny():\n    return 'no ' + request.args['x']\n", nil},
		{"NO: JSON", flask + "def deny():\n    return jsonify({'h': '<b>' + request.args['x']})\n", nil},
		{"NO: other content", flask + "def deny():\n    return Response('<b>' + request.args['x'], mimetype='application/json')\n", nil},
		{"NO: session", flask + "def deny():\n    return '<b>' + session['x'] + str(request)\n", nil},
		{"NO: escaped", "from markupsafe import escape\n" + flask + "def deny():\n    return '<b>' + str(escape(request.args['x']))\n", nil},
		{"NO: escaped beside a parameter", "from markupsafe import escape\n" + flask + "def deny(name):\n    return '<b>' + name + escape(request.args['x'])\n", nil},
		{"NO: number", flask + "def deny():\n    return '<b>' + str(int(request.args['x']))\n", nil},
		{"NO: only the project calls it", flask + "def deny():\n    return '<b>' + request.args['x']\ndef a():\n    log(deny())\n", nil},
	} {
		if got := returnedHTML(t, map[string]string{"a.py": tc.code}); len(got) != len(tc.want) || len(got) > 0 && !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
	if got := returnedHTML(t, map[string]string{"test_a.py": flask + "def deny():\n    return '<b>' + request.args['x']\n"}); len(got) != 0 {
		t.Errorf("a test: %v", got)
	}
}

// A returned text says that its use was not read. A route has one record for the operation,
// and a function that the route calls gets no second one.
func TestReturnedHTMLSaysWhatIsNotKnown(t *testing.T) {
	r := pythonReport(t, map[string]string{"a.py": "from flask import request\ndef deny():\n    return '<b>' + request.args['x']\n"})
	if len(r.Uses) != 1 || !analysis.ReturnsUnreadText(r.Uses[0]) || !gapKind(r.Uses[0].Gaps, analysis.FunctionOriginGap) {
		t.Fatalf("%+v", r.Uses)
	}
	r = pythonReport(t, map[string]string{"a.py": "from flask import Flask, request\napp = Flask(__name__)\ndef deny():\n    return '<b>' + request.args['x']\napp.before_request(deny)\n@app.route('/a')\ndef a():\n    return deny()\n"})
	n := 0
	for _, u := range r.Uses {
		if u.Kind == "xss_candidate" {
			n++
			if analysis.ReturnsUnreadText(u) {
				t.Error("the record of a route says that its text was not followed")
			}
		}
	}
	if n != 1 {
		t.Errorf("%d records, want the one of the route", n)
	}
}

// A method of a class with a route is read as a function: what it returns is no answer of
// that route, and a helper for markup stays without a record.
func TestReturnedHTMLOfAMethodBesideARoute(t *testing.T) {
	r := pythonReport(t, map[string]string{"a.py": `from flask import Flask, request
from flask.views import MethodView
app = Flask(__name__)
class V(MethodView):
    def get(self):
        return 'ok'
    def deny(self):
        return '<b>' + request.args['x']
    def badge(self, name):
        log(request.path)
        return '<b>' + name
app.add_url_rule('/a', view_func=V.as_view('v'))
`})
	var lines []int
	for _, u := range r.Uses {
		if u.Kind == "xss_candidate" {
			lines = append(lines, u.Sink.Span.StartLine)
			if !analysis.ReturnsUnreadText(u) {
				t.Error("the record stands under the route")
			}
		}
	}
	if !reflect.DeepEqual(lines, []int{8}) {
		t.Errorf("records at %v, want 8", lines)
	}
}

// Thousands of functions that return markup take no place of a function with a dangerous
// call, and helpers for markup are not started at all.
func TestReturnedHTMLAtTheLimit(t *testing.T) {
	var code, helpers strings.Builder
	code.WriteString("import os\nfrom flask import request\n")
	for i := range 2 * analysis.MaxFunctionEntries {
		fmt.Fprintf(&code, "def a%d():\n    return '<b>' + request.args['x']\n", i)
		fmt.Fprintf(&helpers, "def h%d(name):\n    return '<b>' + name\n", i)
	}
	code.WriteString("def z(x):\n    os.system(x)\n")
	r := pythonReport(t, map[string]string{"a.py": code.String()})
	if len(r.Entries) != analysis.MaxFunctionEntries || !gapKind(r.Gaps, "work_limit") {
		t.Errorf("%d entries, %+v", len(r.Entries), r.Gaps)
	}
	if !strings.Contains(strings.Join(entryRecords(t, r), "\n"), "function z ") {
		t.Error("the dangerous call lost its place")
	}
	if r := pythonReport(t, map[string]string{"a.py": helpers.String() + "def r(request):\n    pass\n"}); len(r.Entries) != 0 || len(r.Gaps) != 0 {
		t.Errorf("helpers: %d entries, %+v", len(r.Entries), r.Gaps)
	}
}
