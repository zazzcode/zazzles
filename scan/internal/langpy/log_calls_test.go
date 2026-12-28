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
	withoutFunctionEntries(r)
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
			// Which branch of a function that calls itself runs is not known, so its send is read.
			if (len(logs) != 0) != (name == "recursion") || !hasWorkLimit(gaps) {
				t.Errorf("%d log records, gaps %v, want no record, but for the recursion, and a gap", len(logs), gaps)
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
		"bound length":    {sent + "slog.bind(size=len(url)).info('sent')", analysis.ConfiguredUnknownContent},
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

const unknownContentHead = `import os, heapq, json, logging, requests, structlog
from flask import Flask, request
from settings import IMPORTED
STARRED = ""
from local import *
REPLACED = ""
try:
    from conf import REPLACED
except ImportError:
    pass
app = Flask(__name__)
log = logging.getLogger(__name__)
slog = structlog.get_logger()
HOOK = os.environ["HOOK"]
VERSION = "1.2"
LIMIT = -5
TOKEN = ""
TABLE = {"a": os.environ["HOOK"]}
blog = structlog.get_logger().bind(hook=HOOK)
clog = structlog.get_logger(hook=HOOK)
WEEK = 60 * 60 * 24 * 7
def fill(x):
    x.append(HOOK)
class S:
    url = os.environ["HOOK"]
def init():
    global TOKEN
    TOKEN = os.environ["HOOK"]
def stored():
    return HOOK
def fixed():
    return "x"
def chosen(x):
    return HOOK
def variadic(*x):
    return HOOK
def note(v):
    log.info("%s", v)
def optional(a, b=HOOK):
    log.info("%s %s", a, b)
def pair(a, b):
    log.info("%s %s", a, b)
@app.post('/')
def entry():
    key = os.environ['API_KEY']
    requests.get('https://h.io', headers={'Authorization': key})
    `

// A log call of a derived fact that also writes a value that is not known is never
// recorded as a log of derived facts only, and the record says why.
func TestPythonLogOfAnUnknownValueBesideAFact(t *testing.T) {
	caught := func(log string) string {
		return "try:\n    requests.post(HOOK)\nexcept Exception as e:\n    " + log
	}
	for _, tt := range []struct {
		name, body string
		onlyFact   bool
	}{
		{"name of the module", "log.info('%s %s', HOOK, len(key))", false},
		{"name that a function sets again", "log.info('%s %s', TOKEN, len(key))", false},
		{"imported name", "log.info('%s %s', IMPORTED, len(key))", false},
		{"table entry", "log.info('%s %s', TABLE['a'], len(key))", false},
		{"table entry with get", "log.info('%s %s', TABLE.get('a'), len(key))", false},
		{"attribute", "log.info('%s %s', S.url, len(key))", false},
		{"exception", caught("log.info('%s %s', e, len(key))"), false},
		{"exception with a name that had a value", "e = 1\n" + caught("log.info('%s %s', e, len(key))"), false},
		{"traceback of exception", caught("log.exception('length %s', len(key))"), false},
		{"traceback of exc_info", caught("log.error('length %s', len(key), exc_info=True)"), false},
		{"result of an unknown call", "log.info('%s %s', foreign(), len(key))", false},
		{"unknown call with a constant", "log.info('%s %s', foreign('x'), len(key))", false},
		{"result of a project function", "log.info('%s %s', stored(), len(key))", false},
		{"result of a project function after the limit", strings.Repeat("fixed()\n", 24) + "log.info('%s %s', chosen('x'), len(key))", false},
		{"result of a project function with any number of arguments", "log.info('%s %s', variadic('x'), len(key))", false},
		{"response", "r = requests.get('https://h.io')\nlog.info('%s %s', r.text, len(key))", false},
		{"local variable", "x = HOOK\nlog.info('%s %s', x, len(key))", false},
		{"one branch", "x = 'a'\nif request.args.get('x'):\n    x = HOOK\nlog.info('%s %s', x, len(key))", false},
		{"loop variable with a name that had a value", "x = 'a'\nfor x in [HOOK]:\n    log.info('%s %s', x, len(key))", false},
		{"list that gets the value", "x = []\nx.append(HOOK)\nlog.info('%s %s', x, len(key))", false},
		{"dictionary that gets the value", "x = {'a': 'b'}\nx['a'] = HOOK\nlog.info('%s %s', x['a'], len(key))", false},
		{"dictionary key", "log.info('%s %s', {HOOK: 1}, len(key))", false},
		{"unpacked dictionary", "log.info('%s %s', {**TABLE}, len(key))", false},
		{"f-string", "log.info(f'{HOOK} {len(key)}')", false},
		{"format", "log.info('{} {}'.format(HOOK, len(key)))", false},
		{"percent", "log.info('%s %s' % (HOOK, len(key)))", false},
		{"json", "log.info('%s %s', json.dumps(HOOK), len(key))", false},
		{"number of the value", "log.info('%s %s', int(HOOK), len(key))", false},
		{"message by name", "log.info(msg=f'{HOOK} {len(key)}')", false},
		{"print", "print(HOOK, len(key))", false},
		{"field of a package logger", "slog.info('x', hook=HOOK, n=len(key))", false},
		{"value that a package logger got", "slog.bind(hook=HOOK).info('x', n=len(key))", false},
		{"value that a package logger got before another", "slog.bind(hook=HOOK).bind(a=1).info('x', n=len(key))", false},
		{"value that a logger of the module got", "blog.info('x', n=len(key))", false},
		{"two runs of one log line", "note(len(key))\nnote(HOOK)", false},
		{"default value", "optional(len(key))", false},
		{"unpacked arguments", "pair(*[len(key), HOOK])", false},
		{"configured value stored in a dictionary", "x = {'a': 'b'}\nx['hook'] = os.environ['HOOK']\nlog.info('%s %s', x, len(key))", false},
		{"configured value stored deep in a dictionary", "x = {'a': {}}\nx['a']['hook'] = os.environ['HOOK']\nlog.info('%s %s', x, len(key))", false},
		{"configured value added to an entry", "x = {}\nx['a'] = '1'\nx['a'] += os.environ['HOOK']\nlog.info('%s %s', x, len(key))", false},
		{"configured value stored in a branch", "x = {}\nif request.args.get('q'):\n    x['hook'] = os.environ['HOOK']\nlog.info('%s %s', x, len(key))", false},
		{"configured value stored in a loop", "x = {}\nfor i in range(3):\n    x['hook'] = os.environ['HOOK']\nlog.info('%s %s', x, len(key))", false},
		{"configured value with update", "x = {}\nx.update({'hook': os.environ['HOOK']})\nlog.info('%s %s', x, len(key))", false},
		{"configured value with a named argument of update", "x = {}\nx.update(hook=os.environ['HOOK'])\nlog.info('%s %s', x, len(key))", false},
		{"configured value with setdefault", "x = {}\nx.setdefault('hook', os.environ['HOOK'])\nlog.info('%s %s', x, len(key))", false},
		{"header that gets the key", "x = {'a': 'b'}\nx['Authorization'] = key\nlog.info('%s %s', x, len(key))", false},
		{"whole request body that gets a value", "x = request.json\nx['hook'] = HOOK\nlog.info('%s %s', x, len(key))", false},
		{"setattr", "x = {}\nsetattr(x, 'hook', HOOK)\nlog.info('%s %s', x, len(key))", false},
		{"function of a library that fills a list", "x = []\nheapq.heappush(x, HOOK)\nlog.info('%s %s', x, len(key))", false},
		{"project function that fills a list", "x = []\nfill(x)\nlog.info('%s %s', x, len(key))", false},
		{"second name of a list", "x = []\ny = x\ny.append(HOOK)\nlog.info('%s %s', x, len(key))", false},
		{"later round of a loop", "x = 'a'\nfor i in range(3):\n    log.info('%s %s', x, len(key))\n    x = HOOK", false},
		{"inner function that sets the name", "x = 'a'\ndef inner():\n    nonlocal x\n    x = HOOK\ninner()\nlog.info('%s %s', x, len(key))", false},
		{"walrus", "x = 'a'\nwhile (x := foreign()):\n    log.info('%s %s', x, len(key))", false},
		{"list target", "x = 'a'\n[x, y] = foreign()\nlog.info('%s %s', x, len(key))", false},
		{"star target", "x = 'a'\n*x, y = foreign()\nlog.info('%s %s', x, len(key))", false},
		{"nested target", "x = 'a'\n(y, (x, z)) = foreign()\nlog.info('%s %s', x, len(key))", false},
		{"tuple of with", "x = 'a'\nwith foreign() as (x, y):\n    log.info('%s %s', x, len(key))", false},
		{"match capture", "x = 'a'\nmatch foreign():\n    case {'a': x}:\n        log.info('%s %s', x, len(key))", false},
		{"one case of match", "x = 'a'\nmatch foreign():\n    case 1:\n        x = HOOK\n    case _:\n        x = 'b'\nlog.info('%s %s', x, len(key))", false},
		{"import in the function", "x = 'a'\nfrom conf import x\nlog.info('%s %s', x, len(key))", false},
		{"comprehension", "x = 'a'\n[log.info('%s %s', x, len(key)) for x in foreign()]", false},
		{"parameter of a lambda", "x = 'a'\nforeign(lambda x: log.info('%s %s', x, len(key)))", false},
		{"constant before an import with a star", "log.info('%s %s', STARRED, len(key))", false},
		{"constant that globals can replace", "globals()['VERSION'] = HOOK\nlog.info('%s %s', VERSION, len(key))", false},
		{"constant that an import can replace", "log.info('%s %s', REPLACED, len(key))", false},
		{"the request", "log.info('%s %s', request, len(key))", false},
		{"attribute of the request", "log.info('%s %s', request.user.token, len(key))", false},
		{"password of the request", "log.info('%s %s', request.authorization.password, len(key))", false},
		{"environment of the request", "log.info('%s %s', request.environ, len(key))", false},
		{"address of the request", "log.info('%s %s', request.url, len(key))", false},
		{"request field without a record", "log.info('%s %s', request.json['id'], len(key))", false},
		{"request field with an unknown name", "log.info('%s %s', request.json[foreign()], len(key))", false},
		{"value that a logger of the module is made with", "clog.info('x', n=len(key))", false},
		{"separator of print", "print('a', len(key), sep=HOOK)", false},
		{"args by name", "log.info(msg='%s ' + str(len(key)), args=HOOK)", false},

		{"length alone", "log.info('%s', len(key))", true},
		{"module logging", "logging.info('%s', len(key))", true},
		{"package logger", "structlog.get_logger(__name__).info('x', n=len(key))", false},
		{"value of a fact that a package logger got", "slog.bind(n=len(key)).info('x')", false},
		{"literal", "log.info('%s %s', 'a', len(key))", true},
		{"f-string with known parts", "log.info(f'a {VERSION} {len(key)}')", true},
		{"format with known parts", "log.info('{} {}'.format('a', len(key)))", true},
		{"constant of the module", "log.info('%s %s', VERSION, len(key))", true},
		{"number of the module", "log.info('%s %s', LIMIT, len(key))", true},
		{"local number", "n = 5\nlog.info('%s %s', n, len(key))", true},
		{"length of an unknown value", "log.info('%s %s', len(HOOK), len(key))", true},
		{"boolean of an unknown value", "log.info('%s %s', bool(HOOK), len(key))", true},
		{"comparison of an unknown value", "log.info('%s %s %s', HOOK == 'a', not HOOK, len(key))", true},
		{"choice by an unknown value", "log.info('%s %s', 'a' if HOOK else 'b', len(key))", true},
		{"dictionary and json", "log.info(json.dumps({'n': len(key), 'v': VERSION}))", true},
		{"level", "log.log(HOOK, '%s', len(key))", true},
		{"options of the call", "log.info('%s', len(key), exc_info=False, stack_info=HOOK, stacklevel=HOOK)", true},
		{"counter of range", "for i in range(3):\n    log.info('%s %s', i, len(key))", true},
		{"constant of numbers", "log.info('%s %s', WEEK, len(key))", true},
		{"text that a function gets", "x = 'a'\nforeign(x)\nlog.info('%s %s', x, len(key))", true},

		{"entries of a list that get the key", "x = request.json\nfor m in x['messages']:\n    m['auth'] = key\nlog.info('%s %s', x, len(key))", false},
		{"list in a dictionary that gets the key", "x = {}\nx.setdefault('a', []).append(key)\nlog.info('%s %s', x, len(key))", false},
		{"two names of one list", "x = y = []\ny.append(key)\nlog.info('%s %s', x, len(key))", false},
		{"method of an own object that stores the key", "x = {}\nforeign.find(x)\nlog.info('%s %s', x, len(key))", false},
		{"name that for else sets", "x = 'a'\nfor i in range(3):\n    pass\nelse:\n    x = HOOK\nlog.info('%s %s', x, len(key))", false},
		{"target of with in parentheses", "with foreign() as (x):\n    log.info('%s %s', x, len(key))", false},
		{"name of an inner function", "def inner():\n    HIDDEN = 'a'\nlog.info('%s %s', HIDDEN, len(key))", false},
		{"name of an inner class", "class C:\n    HIDDEN = 'a'\nlog.info('%s %s', HIDDEN, len(key))", false},
		{"list of a constant", "x = ['a']\nlog.info('%s %s', x, len(key))", false},
		{"own function with the name of a builtin", "len = foreign\nlog.info('%s %s', len(HOOK), bool(key))", false},
		{"attribute of an object that is made with a length", "x = foreign(len(key))\nlog.info('%s %s', x.token, len(key))", false},
		{"entry of an object that is made with a comparison", "x = foreign(strict=key is not None)\nlog.info('%s %s', x['token'], len(key))", false},
		{"entry of a list with a length", "x = [HOOK, len(key)]\nlog.info('%s %s', x[0], len(key))", false},
		{"logger of the application", "app.logger.info('%s', len(key))", false},
		{"logger that a package offers by name", "from loguru import logger\nlogger.info('%s', len(key))", false},
		{"imported function with the name of a builtin", "from ext import ident as len\nlog.info('%s', len(key))", false},
		{"loop variable with the name of a builtin", "for str in [foreign]:\n    log.info('%s %s', str('a'), len(key))", false},
		{"traceback of an imported function", "from logging import exception\n" + caught("exception('length %s', len(key))"), false},
		{"name of the logger", "logging.getLogger(HOOK).info('%s', len(key))", false},
		{"field of the standard logger", "log.info('%s', len(key), extra={'hook': HOOK})", false},
		{"traceback that a package logger is told to write", "slog.opt(exception=True).info('x', n=len(key))", false},

		{"local length", "n = len(key)\nlog.info('%s %s', n, f'{n} of {2 * n}')", true},
		{"logger with a second binding", "global slog\nslog.info('sent', n=len(key))\nslog = structlog.get_logger().bind(hook=HOOK)", false},
		{"module with a second binding", "for logging in [foreign]:\n    logging.info('%s', len(key))", false},
		{"builtin that is set by its name", "globals()['len'] = foreign\nlogging.info('%s', len(key))", false},
		{"builtin that is also an annotation", "def w(n: str, b: list[str]) -> str:\n    return n\nlog.info('%s', str(len(key)))", true},
		{"print that a loop binds", "for print in [foreign]:\n    print(len(key))", false},
		{"import under another name", "import logging as lg\nlg.info('%s', len(key))", true},
		{"print of another module", "global print\nfrom ext import print\nprint(len(key))", false},
		{"print of another module in the function", "from ext import print\nprint(len(key))", false},
		{"print with a second binding", "global print\nprint(len(key))\nprint = foreign", false},
		{"imported function with a second binding", "from json import dumps\nfor dumps in [foreign]:\n    log.info('%s %s', dumps(5), len(key))", false},
		{"function of the module logging", "from logging import info\ninfo('%s', len(key))", true},
		{"two imports of one module", "import logging\nimport logging.handlers\nlogging.info('%s', len(key))", true},
		{"host of an address", "from urllib.parse import urlparse\nlog.info('%s %s', urlparse(os.environ['HOOK']).hostname, len(key))", true},
		{"constant that is also a default value", "def w(n=LIMIT):\n    return n\nlog.info('%s %s', LIMIT, len(key))", true},
		{"known name of the logger", "logging.getLogger('shop.' + __name__).getChild('jobs').info('%s', len(key))", true},
		{"known fields of the standard logger", "log.info('%s', len(key), extra={'n': len(key)})", true},
		{"counter of a retry loop", "for attempt in range(1, 4):\n    foreign(2 ** attempt)\n    log.info('%s %s', attempt, len(key))", true},

		// Harmless, but the line does not show it. These lines stay in Review.
		{"project function with a constant result", "log.info('%s %s', fixed(), len(key))", false},
		{"counter of enumerate", "for i, v in enumerate(foreign()):\n    log.info('%s %s', i, len(key))", false},
		{"counter of while", "i = 0\nwhile i < 3:\n    log.info('%s %s', i, len(key))\n    i += 1", false},
		{"smallest of numbers", "log.info('%s', min(len(key), 5))", false},
		{"method of known text", "log.info('%s %s', 'a'.rjust(3), len(key))", false},
		{"dictionary that gets known values", "x = {}\nx['a'] = len(key)\nx.update(v=VERSION)\nlog.info('%s %s', x, len(key))", false},
		{"dictionary that changes after the line", "x = {'a': 'b'}\nlog.info('%s %s', x, len(key))\nx['a'] = HOOK\nforeign(x)", false},
		{"dictionary that a request sends", "x = {'a': 'b'}\nrequests.post('https://h.io', json=x)\nlog.info('%s %s', x, len(key))", false},
		{"facts of the request", "log.info('%s %s %s %s', request.method, request.path, request.remote_addr, len(key))", false},
		{"request field", "log.info('%s %s', request.form['email'], len(key))", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r, err := Analyze(pythonFixture(t, map[string]string{"main.py": unknownContentHead + strings.ReplaceAll(tt.body, "\n", "\n    ") + "\n    return 'x'\n"}), "")
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, u := range r.Uses {
				if !analysis.ConfiguredLog(u) {
					continue
				}
				found++
				if fact := !hasSlot(u, analysis.ConfiguredContent, analysis.ConfiguredUnknownContent); fact != tt.onlyFact {
					t.Errorf("only a derived fact = %v, want %v", fact, tt.onlyFact)
				}
				if noted := slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return strings.Contains(g.Detail, "a value that is not known") }); noted == tt.onlyFact {
					t.Errorf("gap of the value that is not known = %v, want %v", noted, !tt.onlyFact)
				}
			}
			if found != 1 {
				t.Errorf("%d log records of the key, want 1", found)
			}
		})
	}
}
