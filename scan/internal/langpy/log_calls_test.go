package langpy

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const logCallsHead = `import os, json, logging, requests, structlog, loguru, kvasir
from loguru import logger
from kvasir.tools import audit
from django.contrib import messages
import streamlit as st
from flask import Flask, request, current_app
app = Flask(__name__)
log = logging.getLogger(__name__)
slog = structlog.get_logger()
tagged = kvasir.make_logger("shop").bind(service="shop")
weblog = app.logger
class Own:
    def __init__(self, inner=None):
        pass
    def info(self, *a, **k):
        pass
own = Own()
class Client:
    def send(self, u):
        requests.post(u)
def keep(x):
    return x
def plain(u):
    requests.post(u)
def s1(u):
    s2(u)
def s2(u):
    s3(u)
def s3(u):
    s4(u)
def s4(u):
    requests.post(u)
def again(u, n):
    if n:
        return again(u, n - 1)
    requests.post(u)
def many(*u):
    requests.post(u[0])
def note(a, b):
    logging.info("%s %s", a, b)
def write(target, x):
    target.info(x)
`

// logCalls reads one handler and returns its log records and the gaps of the entry.
func logCalls(t *testing.T, body string, files map[string]string) ([]analysis.CandidateUse, []analysis.Gap) {
	t.Helper()
	all := map[string]string{"main.py": logCallsHead + "@app.post('/')\ndef entry():\n    " + strings.ReplaceAll(body, "\n", "\n    ") + "\n    return 'x'\n"}
	for name, text := range files {
		all[name] = text
	}
	r, err := Analyze(pythonFixture(t, all), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Entries) != 1 {
		t.Fatalf("%d entries, want 1", len(r.Entries))
	}
	var logs []analysis.CandidateUse
	for _, u := range r.Uses {
		if u.Kind == "log_sink_candidate" {
			logs = append(logs, u)
		}
	}
	return logs, r.Entries[0].Gaps
}

func hasSlot(u analysis.CandidateUse, slots ...string) bool {
	return slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return slices.Contains(slots, d.SinkSlot) })
}

func hasWorkLimit(gaps []analysis.Gap) bool {
	return slices.ContainsFunc(gaps, func(g analysis.Gap) bool { return g.Kind == "work_limit" })
}

// A log call that writes a configured value whose use is not known is never
// recorded as a log of derived facts only.
func TestPythonLogOfAValueWithoutAKnownUse(t *testing.T) {
	url := "url = os.environ['HOOK_URL']\nkey = os.environ['API_KEY']\nrequests.get('https://h.io', headers={'Authorization': key})\n"
	both := "\nlogging.info('%s, key length %s', url, len(key))"
	for _, tt := range []struct {
		name, body string
		onlyFact   bool // the record says that only a derived fact is logged
		unfollowed bool // the entry says that a project function is not followed
	}{
		{"method", url + "Client().send(url)" + both, false, false},
		{"loop", url + "for u in [url]:\n    requests.post(u)" + both, false, false},
		{"map", url + "list(map(plain, [url]))" + both, false, false},
		{"session object", url + "requests.Session().post(url)" + both, false, false},
		{"no send at all", url + both[1:], false, false},
		{"unknown call before the log", url + "logging.info('%s %s', json.dumps(url), len(key))", false, false},
		{"two calls of one log line", url + "note(len(key), 1)\nnote(url, 1)", false, false},
		{"other branch", url + "if request.args.get('a'):\n    requests.post(url)\nelse:\n    logging.info('%s, key length %s', url, len(key))", false, false},
		{"deep helper", url + "s1(url)" + both, false, true},
		{"deep helper, named argument", url + "s1(u=url)" + both, false, true},
		{"24 helper calls", url + strings.Repeat("keep(0)\n", 24) + "plain(url)" + both, false, true},
		{"recursion", url + "again(url, 2)" + both, false, true},
		{"any number of arguments", url + "many(url)" + both, false, true},
		{"result of a call after the limit", url + strings.Repeat("keep(0)\n", 24) + "other = keep(url)\nlogging.info('%s, key length %s', other, len(key))", false, false},

		{"length alone", url + "Client().send(url)\nlogging.info('key length %s', len(key))", true, false},
		{"two lengths", url + "logging.info('%s %s', len(url), len(key))", true, false},
		{"value in a log call of its own", url + "Client().send(url)\nlogging.info(url)\nlogging.info(len(key))", true, false},
		{"deep helper gets only a length", url + "s1(len(url))\nlogging.info(len(key))", true, false},
		{"deep helper gets no configured value", url + "s1('https://h.io')\nlogging.info(len(key))", true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			logs, gaps := logCalls(t, tt.body, nil)
			if len(logs) == 0 {
				t.Fatal("no log record")
			}
			for _, u := range logs {
				fact := !hasSlot(u, analysis.ConfiguredContent, analysis.ConfiguredUnknownContent, analysis.ConfiguredURLMetadata)
				if fact != tt.onlyFact {
					t.Errorf("only a derived fact = %v, want %v", fact, tt.onlyFact)
				}
			}
			if hasWorkLimit(gaps) != tt.unfollowed {
				t.Errorf("gap of a function that is not followed = %v, want %v", !tt.unfollowed, tt.unfollowed)
			}
		})
	}
}

// A configured value that goes into a project function that is not followed
// leaves a gap, also when its log call has no record. An entry that logs no
// configured value gets none.
func TestPythonUnfollowedConfiguredValueLeavesAGap(t *testing.T) {
	for name, call := range map[string]string{
		"deep helper":             "s1(url)",
		"24 helper calls":         strings.Repeat("keep(0)\n", 24) + "plain(url)",
		"recursion":               "again(url, 2)",
		"any number of arguments": "many(url)",
		"named argument":          "many(u=url)",
	} {
		t.Run(name, func(t *testing.T) {
			logs, gaps := logCalls(t, "url = os.environ['HOOK_URL']\n"+call+"\nlogging.info(url)", nil)
			if len(logs) != 0 || !hasWorkLimit(gaps) {
				t.Errorf("%d log records, gaps %v, want no record and a gap", len(logs), gaps)
			}
			if _, gaps := logCalls(t, "url = os.environ['HOOK_URL']\n"+call+"\nlogging.info('sent')", nil); hasWorkLimit(gaps) {
				t.Error("no configured value is logged, but the entry has the gap")
			}
		})
	}
}

// Loggers that a package offers are found by where they come from, also when the
// package is not known. Other objects with a method of that name are not.
func TestPythonPackageLoggers(t *testing.T) {
	const email = "request.form['email']"
	ownLogger := map[string]string{"logger.py": "def info(x):\n    pass\nlogger = None\n"}
	for _, tt := range []struct {
		name, body string
		files      map[string]string
		logs       int
	}{
		{"web application", "app.logger.info(" + email + ")", nil, 1},
		{"current application", "current_app.logger.warning('%s', " + email + ")", nil, 1},
		{"in a variable", "l = current_app.logger\nl.info(" + email + ")", nil, 1},
		{"module name for it", "weblog.info(" + email + ")", nil, 1},
		{"function of a package", "slog.info(" + email + ")", nil, 1},
		{"function of a package, in the handler", "structlog.get_logger().info(" + email + ")", nil, 1},
		{"imported logger", "logger.info('{}', " + email + ")", nil, 1},
		{"logger of a module", "loguru.logger.success(" + email + ")", nil, 1},
		{"unknown package", "tagged.notice(" + email + ")", nil, 1},
		{"standard logger made in the handler", "from logging import getLogger\nl = getLogger('x')\nl.info(" + email + ")", nil, 1},
		{"passed to a function", "write(slog, " + email + ")", nil, 1},
		{"named argument", "slog.info('signup', email=" + email + ")", nil, 1},
		{"named arguments from a mapping", "slog.info('signup', **request.form)", nil, 1},
		{"bound value", "slog.bind(email=" + email + ").info('signup')", nil, 1},
		{"bound value in a variable", "l = slog.new(email=" + email + ")\nl = l.bind(step=1)\nl.info('signup')", nil, 1},
		{"bound in one branch", "l = slog\nif request.args.get('a'):\n    l = l.bind(email=" + email + ")\nl.info('signup')", nil, 1},
		{"child of a standard logger", "log.getChild(" + email + ").info('signup')", nil, 1},

		{"bound, never written", "slog.bind(email=" + email + ")", nil, 0},
		{"option of the call", "slog.info('signup', exc_info=" + email + ")", nil, 0},
		{"own class", "own.info(" + email + ")", nil, 0},
		{"own class around a logger", "Own(slog).info(" + email + ")", nil, 0},
		{"unknown name of a package", "audit.info(" + email + ")", nil, 0},
		{"messages for the user", "messages.error(request, " + email + ")\nst.error(" + email + ")", nil, 0},
		{"own module", "import logger as l\nl.info(" + email + ")", ownLogger, 0},
		{"name of an own module", "from logger import logger as l\nl.info(" + email + ")", ownLogger, 0},
		{"parameter with the name", "write(own, " + email + ")", nil, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if logs, _ := logCalls(t, tt.body, tt.files); len(logs) != tt.logs {
				t.Errorf("%d log records, want %d", len(logs), tt.logs)
			}
		})
	}
}

// A file beside the program wins over an installed package of the same name.
func TestPythonOwnModuleInAFolderIsNoPackage(t *testing.T) {
	for name, want := range map[string]int{"service/tools.py": 0, "other/tools.py": 1} {
		r, err := Analyze(pythonFixture(t, map[string]string{
			"service/main.py": "from flask import Flask, request\nfrom tools import logger\napp = Flask(__name__)\n@app.post('/')\ndef entry():\n    logger.info(request.form['email'])\n    return 'x'\n",
			name:              "class Note:\n    def info(self, x):\n        pass\nlogger = Note()\n",
		}), "")
		if err != nil {
			t.Fatal(err)
		}
		got := 0
		for _, u := range r.Uses {
			if u.Kind == "log_sink_candidate" {
				got++
			}
		}
		if got != want {
			t.Errorf("%s: %d log records, want %d", name, got, want)
		}
	}
}

// The logger of a web application counts in each module that imports the application.
func TestPythonLoggerOfAnImportedApplication(t *testing.T) {
	for made, want := range map[string]int{"from flask import Flask\nsite = Flask(__name__)\n": 1, "class Site:\n    logger = None\nsite = Site()\n": 0} {
		r, err := Analyze(pythonFixture(t, map[string]string{"setup.py": made,
			"main.py": "from flask import Blueprint, request\nfrom setup import site\nbp = Blueprint('bp', __name__)\n@bp.post('/')\ndef entry():\n    site.logger.info(request.form['email'])\n    return 'x'\n"}), "")
		if err != nil {
			t.Fatal(err)
		}
		got := 0
		for _, u := range r.Uses {
			if u.Kind == "log_sink_candidate" {
				got++
			}
		}
		if got != want {
			t.Errorf("%d log records, want %d with\n%s", got, want, made)
		}
	}
}

// Configured values in the fields of a package logger count like its message.
func TestPythonPackageLoggerWritesConfiguredValues(t *testing.T) {
	sent := "url = os.environ['HOOK_URL']\nrequests.post(url)\n"
	for name, tt := range map[string]struct{ body, slot string }{
		"named argument":  {sent + "slog.info('sent', url=url)", analysis.ConfiguredContent},
		"bound value":     {sent + "slog.bind(url=url).info('sent')", analysis.ConfiguredContent},
		"bound length":    {sent + "slog.bind(size=len(url)).info('sent')", analysis.ConfiguredNonContent},
		"option":          {sent + "slog.info('sent', exc_info=url)", ""},
		"standard option": {sent + "log.info('sent', extra={'url': url})", ""},
	} {
		t.Run(name, func(t *testing.T) {
			logs, _ := logCalls(t, tt.body, nil)
			if tt.slot == "" && len(logs) != 0 || tt.slot != "" && (len(logs) != 1 || !hasSlot(logs[0], tt.slot)) {
				t.Errorf("log records = %v, want slot %q", logs, tt.slot)
			}
		})
	}
}

// The whole body or query of a request in a log is recorded. One field of it is not
// the whole, also when its name is not known.
func TestPythonLogOfAWholeRequestPart(t *testing.T) {
	const whole, unknown, fact = "log_request_container", "log_transform_unresolved", "log_non_content_only"
	for body, want := range map[string]string{
		"log.info(request.json)":                                   whole,
		"log.info('body %s', request.form)":                        whole,
		"log.info(f'{request.data}')":                              whole,
		"v = request.values\nlog.info(v)":                          whole,
		"log.info('q ' + str(request.args))":                       whole,
		"log.info(request.get_json())":                             whole,
		"slog.info('in', body=request.json)":                       whole,
		"log.info(request.headers)":                                whole,
		"log.info(request.form.to_dict())":                         unknown,
		"log.info(json.dumps(request.json))":                       unknown,
		"log.info(len(request.json))":                              fact,
		"log.info(request.json['id'])":                             "",
		"log.info(request.json.get('id'))":                         "",
		"k = request.args.get('k')\nlog.info(request.json[k])":     "",
		"k = request.args.get('k')\nlog.info(request.form.get(k))": "",
		"log.info(request.files)":                                  "",
	} {
		t.Run(body, func(t *testing.T) {
			logs, _ := logCalls(t, body, nil)
			if want == "" {
				if len(logs) != 0 {
					t.Errorf("gaps = %v, want no record", logs[0].Gaps)
				}
				return
			}
			if len(logs) != 1 {
				t.Fatalf("%d log records, want 1", len(logs))
			}
			for _, kind := range []string{whole, unknown, fact} {
				if got := slices.ContainsFunc(logs[0].Gaps, func(g analysis.Gap) bool { return g.Kind == kind }); got != (kind == want) {
					t.Errorf("%s = %v", kind, got)
				}
			}
		})
	}
	r, err := Analyze(pythonFixture(t, map[string]string{"urls.py": "import logging\nfrom django.urls import path\ndef view(request):\n    logging.info(request.POST)\n    logging.info(request.GET)\n    logging.info(request.FILES)\nurlpatterns = [path('v/', view)]\n"}), "")
	if err != nil {
		t.Fatal(err)
	}
	lines := map[int]bool{}
	for _, u := range r.Uses {
		if u.Kind == "log_sink_candidate" {
			lines[u.Sink.Span.StartLine] = true
		}
	}
	if len(lines) != 2 || !lines[4] || !lines[5] {
		t.Errorf("recorded lines = %v, want 4 and 5", lines)
	}
}
