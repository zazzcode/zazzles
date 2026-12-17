package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// withoutFunctionEntries leaves the routes in a report, for tests that are about them.
func withoutFunctionEntries(r *analysis.AnalysisReport) {
	function := map[string]bool{}
	r.Entries = slices.DeleteFunc(r.Entries, func(e analysis.EntryPoint) bool {
		function[e.ID] = e.Function != nil
		return function[e.ID]
	})
	r.Uses = slices.DeleteFunc(r.Uses, func(u analysis.CandidateUse) bool { return function[u.EntryID] })
}

func pythonReport(t *testing.T, files map[string]string) *analysis.AnalysisReport {
	t.Helper()
	r, err := Analyze(pythonFixture(t, files), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range r.Gaps {
		if g.Kind == "python_analysis_failed" {
			t.Fatalf("the analysis failed: %s", g.Detail)
		}
	}
	for _, u := range r.Uses { // without components the model is not asked
		if u.APIModel == nil {
			continue
		}
		if _, err := analysispacks.Select(u); err != nil {
			t.Errorf("%s with %s: %v", u.Kind, u.APIModel.ID, err)
		}
	}
	return r
}

// entryRecords lists each entry with the lines of its records: "GET /a 4 9". Each record
// of an entry whose surroundings were not read must say so: only then is it never Protected.
func entryRecords(t *testing.T, r *analysis.AnalysisReport) []string {
	t.Helper()
	out := []string{}
	for _, e := range r.Entries {
		name, gap := e.Name, "framework_unknown"
		if e.Function != nil {
			name, gap = "function "+e.Function.Name, analysis.FunctionOriginGap
		}
		around := gapKind(e.Gaps, gap)
		for _, u := range r.Uses {
			if u.EntryID != e.ID || u.Kind == "input_validation_candidate" {
				continue
			}
			name += fmt.Sprintf(" %d", u.Sink.Span.StartLine)
			if around && !gapKind(u.Gaps, gap) {
				t.Errorf("%s: the record at line %d does not say that the code around the handler was not read", e.Name, u.Sink.Span.StartLine)
			}
		}
		if e.Function != nil && !around {
			t.Errorf("%s: no gap %s", e.Name, gap)
		}
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

func TestFunctionsThatTheProjectDoesNotCall(t *testing.T) {
	const run = "    os.system('ls ' + a)\n"
	for name, tt := range map[string]struct {
		source string
		want   []string
	}{
		"no caller":                      {"def job(a):\n" + run, []string{"function job 3"}},
		"decorated":                      {"from kit import work\n@work.task\ndef job(a):\n" + run, []string{"function job 5"}},
		"private, but decorated":         {"from kit import work\n@work.task\ndef _job(a):\n" + run, []string{"function _job 5"}},
		"private, but handed over":       {"import kit\ndef _job(a):\n" + run + "kit.listen('jobs', _job)\n", []string{"function _job 4"}},
		"inner function, handed over":    {"import kit\ndef start():\n    def job(a):\n        os.system(a)\n    kit.listen(job)\n", []string{"function job 5"}},
		"lambda, handed over":            {"import kit\nkit.listen(lambda a: os.system(a))\n", []string{"function (no name) 3"}},
		"called and decorated":           {"from kit import work\n@work.task\ndef job(a):\n" + run + "job('b')\n", []string{"function job 5"}},
		"method of a class of a package": {"import kit\nclass Jobs(kit.Base):\n    def run_one(self, a):\n        os.system(a)\n", []string{"function Jobs.run_one 5"}},
		"helper of a function":           {"def job(a):\n    _do(a)\ndef _do(a):\n" + run, []string{"function job 5"}},
		"helper method":                  {"import kit\nclass Jobs(kit.Base):\n    def one(self, a):\n        self._do(a)\n    def _do(self, a):\n        os.system(a)\n", []string{"function Jobs._do 7", "function Jobs.one 7"}},
		"a record for each way to it":    {"def job(a):\n    _do(a)\ndef other(a):\n    _do(a)\ndef _do(a):\n" + run, []string{"function job 7", "function other 7"}},
		"and the one on the way":         {"import kit\ndef far(a):\n    near(a)\n@kit.task\ndef near(a):\n" + run, []string{"function far 7", "function near 7"}},

		"calls itself":                                  {"def walk(a):\n" + run + "    walk(a + '/b')\n", []string{"function walk 3"}},
		"two that call each other":                      {"def one(a):\n    two(a)\ndef two(a):\n" + run + "    one(a)\n", []string{"function one 5", "function two 5"}},
		"two private ones that call each other":         {"def _one(a):\n    _two(a)\ndef _two(a):\n" + run + "    _one(a)\n", []string{"function _one 5", "function _two 5"}},
		"private method of an object that is not known": {"import kit\nclass Job:\n    def _run(self, a):\n        os.system(a)\nkit.listen(kit.make(Job)._run)\n", []string{"function Job._run 5"}},

		// Code outside of functions is not read: the model decides who sets the values.
		"ring that is started with a constant":  {"def one(a):\n    two(a)\ndef two(a):\n" + run + "    one(a)\none('b')\n", []string{"function one 5"}},
		"calls itself, started with a constant": {"def walk(a):\n" + run + "    walk(a + '/b')\nwalk('/c')\n", []string{"function walk 3"}},
		"called with a constant":                {"def job(a):\n" + run + "job('b')\n", []string{"function job 3"}},
		"callback of the language":              {"def job(a):\n    return os.popen(a).read()\nprint(sorted(['b'], key=job))\n", []string{"function job 3"}},

		"private":                   {"def _job(a):\n" + run, []string{}},
		"inner function, not used":  {"def start():\n    def job(a):\n        os.system(a)\n", []string{}},
		"decorator of the language": {"import functools\n@functools.lru_cache\ndef _job(a):\n" + run, []string{}},
		"nothing from outside":      {"def job():\n    os.system('ls')\n", []string{}},
		"a log call only":           {"import logging\ndef job(a):\n    logging.info(a)\n", []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"main.py": "import os\n" + tt.source})
			if got := entryRecords(t, r); !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFunctionsOfTestFilesAreNotRead(t *testing.T) {
	const job = "import os\ndef job(a):\n    os.system(a)\n"
	r := pythonReport(t, map[string]string{"tests/jobs.py": job, "test_jobs.py": job, "jobs_test.py": job, "conftest.py": job})
	if len(r.Entries) != 0 {
		t.Errorf("entries %q, want none", entryRecords(t, r))
	}
}

// A function that also leads to the dangerous call of a route gets its own record: who
// sets its values is another question than for the route.
func TestADangerousCallOfARouteAndOfAFunction(t *testing.T) {
	r := pythonReport(t, map[string]string{"main.py": `import os
import kit
from flask import Flask, request
app = Flask(__name__)
@app.get('/a')
def page():
    return do_it(request.args['q'])
@kit.task
def job(q):
    return do_it(q)
def do_it(q):
    os.system(q)
`})
	if got, want := entryRecords(t, r), []string{"GET /a 12", "function job 12"}; !slices.Equal(got, want) {
		t.Errorf("entries %q, want %q", got, want)
	}
}

// functionRoots looks for the names of the operations first. One that is missing in
// dangerousNames is not found here.
func TestEachDangerousCallOfAFunction(t *testing.T) {
	for call, kind := range map[string]string{
		"import os\nos.popen(a)":                                                           "command_execution",
		"import subprocess\nsubprocess.check_output(a, shell=True)":                        "command_execution",
		"from subprocess import run as r\nr(a, shell=True)":                                "command_execution",
		"import subprocess\nsubprocess.getoutput(a)":                                       "command_execution",
		"import asyncio\nasyncio.create_subprocess_shell(a)":                               "command_execution",
		"import asyncio\nasyncio.create_subprocess_exec('ls', a)":                          "command_execution",
		"import os\nos.execl('/bin/sh', 'sh', '-c', a)":                                    "command_execution",
		"import os\nos.spawnve(os.P_WAIT, a, ['x'], {})":                                   "command_execution",
		"import pty\npty.spawn(['ls', a])":                                                 "command_execution",
		"import os\nos.listdir(a)":                                                         "path_traversal",
		"import shutil\nshutil.rmtree(a)":                                                  "path_traversal",
		"import os\nos.rename('b', a)":                                                     "path_traversal",
		"import requests\nrequests.Session().get(a)":                                       "ssrf",
		"import http.client\nhttp.client.HTTPConnection(a)":                                "ssrf",
		"import smtplib\nsmtplib.SMTP(a)":                                                  "ssrf",
		"import socket\nsocket.create_connection((a, 25))":                                 "ssrf",
		"from xmlrpc.client import ServerProxy\nServerProxy(a)":                            "ssrf",
		"import urllib.robotparser\nurllib.robotparser.RobotFileParser(a).read()":          "ssrf",
		"import kit\nkit.redirect(a)":                                                      "open_redirect",
		"eval(a)":                                                                          "code_execution",
		"exec(a)":                                                                          "code_execution",
		"open(a)":                                                                          "path_traversal",
		"import os\nos.remove(a)":                                                          "path_traversal",
		"import shutil\nshutil.copyfile(a, '/b')":                                          "path_traversal",
		"import pathlib\npathlib.Path(a).read_text()":                                      "path_traversal",
		"import gzip\ngzip.open(a)":                                                        "path_traversal",
		"import flask\nflask.send_file(a)":                                                 "path_traversal",
		"import pickle\npickle.loads(a)":                                                   "deserialization",
		"import yaml\nyaml.load(a, Loader=yaml.Loader)":                                    "deserialization",
		"import jsonpickle\njsonpickle.decode(a)":                                          "deserialization",
		"import requests\nrequests.get(a)":                                                 "ssrf",
		"import httpx\nhttpx.post(a)":                                                      "ssrf",
		"from urllib.request import urlopen\nurlopen(a)":                                   "ssrf",
		"import sqlite3\nsqlite3.connect('b').execute('select * from t where n=' + a)":     "sql_query",
		"import sqlite3\nc = sqlite3.connect('b').cursor()\nc.execute(a)":                  "sql_query",
		"import store\nstore.rows('select * from t where n=' + a)":                         "sql_query",
		"import jinja2\njinja2.Template(a)":                                                "template_injection",
		"import jinja2\njinja2.Environment().from_string(a)":                               "template_injection",
		"from flask import redirect\nreturn redirect(a)":                                   "open_redirect",
		"from django.http import HttpResponse\nreturn HttpResponse('<b>' + a + '</b>')":    "xss",
		"from fastapi.responses import HTMLResponse\nreturn HTMLResponse('<b>%s</b>' % a)": "xss",
	} {
		t.Run(call, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"main.py": "def job(a):\n    " + strings.ReplaceAll(call, "\n", "\n    ") + "\n"})
			if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Kind == kind+"_candidate" }) {
				t.Errorf("no record %s: %q", kind, entryRecords(t, r))
			}
		})
	}
}

// The model needs the package behind a mark to know who calls the function.
func TestAFunctionEntryNamesThePackageThatCallsIt(t *testing.T) {
	for name, tt := range map[string]struct{ source, line string }{
		"mark":                         {"from kit import task\n@task\ndef job(a):\n    os.system(a)\n", "from kit import task"},
		"mark of an object":            {"from kit import Server\nserver = Server('b')\n@server.tool()\ndef job(a):\n    os.system(a)\n", "from kit import Server"},
		"receiving call":               {"import kit\nlink = kit.connect('b')\nchannel = link.channel()\ndef job(a):\n    os.system(a)\nchannel.listen(job)\n", "import kit"},
		"base class":                   {"import kit\nclass Jobs(kit.Base):\n    def one(self, a):\n        os.system(a)\n", "import kit"},
		"base class in another import": {"from kit.base import Base\nclass Jobs(Base):\n    def one(self, a):\n        os.system(a)\n", "from kit.base import Base"},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"main.py": "import os\n" + tt.source})
			if len(r.Entries) != 1 || r.Entries[0].Function == nil {
				t.Fatalf("entries %q", entryRecords(t, r))
			}
			count := 0
			for _, e := range r.Entries[0].Function.HandedOver {
				if e.Text == tt.line {
					count++
				}
			}
			if count != 1 {
				t.Errorf("%q is there %d times: %+v", tt.line, count, r.Entries[0].Function.HandedOver)
			}
		})
	}
}

func TestMoreFunctionsThanAreRead(t *testing.T) {
	var b strings.Builder
	b.WriteString("import os\n")
	for i := range analysis.MaxFunctionEntries + 3 {
		fmt.Fprintf(&b, "def job%d(a):\n    os.system(a)\n", i)
	}
	r := pythonReport(t, map[string]string{"main.py": b.String()})
	if len(r.Entries) != analysis.MaxFunctionEntries {
		t.Errorf("%d entries", len(r.Entries))
	}
	if !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return g.Kind == "work_limit" && strings.HasPrefix(g.Detail, "3 functions") }) {
		t.Errorf("the number of functions that are not read is missing: %+v", r.Gaps)
	}
}

// A job, a command or a tool keeps the values of its constructor. They come from whoever
// makes the object.
func TestFieldsThatTheConstructorTakes(t *testing.T) {
	const job = "import os\nimport kit\nclass Job:\n    def __init__(self, name, host='b'):\n        self.host = host\n        self.name = name\n    def run(self):\n        os.system(self.host)\n"
	const found = "function Job.run 8"
	for name, tt := range map[string]struct {
		source string
		want   []string
	}{
		"nobody makes one":          {job, []string{found}},
		"made with a value":         {job + "def main(args):\n    Job('a', args.host).run()\n", []string{found}},
		"made with a named value":   {job + "def main(args):\n    Job('a', host=args.host).run()\n", []string{found}},
		"made with a list":          {job + "def main(args):\n    Job(*args).run()\n", []string{found}},
		"made by a subclass":        {job + "class Other(Job):\n    pass\ndef main(args):\n    Other('a', args.host).run()\n", []string{found}},
		"used in a helper method":   {job + "    def _do(self):\n        os.system(self.host + 'a')\n    def go(self):\n        self._do()\n", []string{"function Job.go 10", found}},
		"annotated":                 {strings.Replace(job, "self.host = host", "self.host: str = host", 1), []string{found}},
		"made with constants":       {job + "Job('a', 'b').run()\nJob('c').run()\n", []string{}},
		"another parameter is open": {job + "def main(args):\n    Job(args.name, 'b').run()\n", []string{}},
		"changed afterwards":        {job + "    def clean(self):\n        self.host = 'b'\n", []string{}},
		"not a parameter":           {strings.Replace(job, "self.host = host", "self.host = kit.host()", 1), []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"main.py": tt.source})
			if got := entryRecords(t, r); !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
		})
	}
}
