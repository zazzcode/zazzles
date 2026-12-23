package langpy

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The handler of a route that is known only by its form carries its name, and a method the
// name of its class (review 2 of pull request 315): the question about who calls it shows
// the name, and get alone says little.
func TestFormRouteHandlerNames(t *testing.T) {
	r := pythonReport(t, map[string]string{"m.py": "import os\n" +
		"class PingHandler:\n    def get(self, req, h):\n        os.system('ping ' + h)\n" +
		"def show(req, d):\n    os.system('ls ' + d)\n" +
		"routes = [('/ping', PingHandler), ('/show', show), ('/lam', lambda req, h: os.system(h))]\n"})
	callables := map[string]string{}
	for _, c := range r.Callables {
		callables[c.ID] = c.Name
	}
	got := map[string]string{}
	for _, b := range r.DispatchBindings {
		for _, e := range r.Entries {
			if e.ID == b.EntryID && analysis.FormRoute(&e) {
				got[e.Name] = callables[b.CallableID]
			}
		}
	}
	want := map[string]string{"GET /ping": "PingHandler.get", "ALL /show": "show", "ALL /lam": ""}
	if !maps.Equal(got, want) {
		t.Errorf("handlers %q, want %q", got, want)
	}
}

// A handler of a route that is known only by its form has the record of that route, and no
// second record as a function: Litestar handlers and a link to a route each give one
// record, a handler with two methods one for each route, and no other function loses its record to the limit of
// recordsPerCall (review 3 of pull request 315). The record of the route does not show the
// other lines that hand the handler over, as channel.basic_consume('jobs', process): a
// known limit, issue 328.
func TestFormRouteHandlerHasOneRecord(t *testing.T) {
	const process = "import os\nfrom concurrent.futures import ThreadPoolExecutor\npool = ThreadPoolExecutor()\n" +
		"def process(path):\n    os.system('gzip ' + path)\n"
	const show = "import os\nfrom someweb import App, url_for\napp = App()\n" +
		"def show(request):\n    return os.popen('ls ' + request.query['d']).read()\n"
	const litestar = "import os, subprocess\nfrom litestar import Litestar, Router, get, post, delete\n" +
		"@get('/files')\nasync def list_files(d: str) -> str:\n    return os.popen('ls ' + d).read()\n" +
		"@get('/files/{name:str}')\nasync def read_file(name: str) -> str:\n    return open('/srv/' + name).read()\n" +
		"@post('/convert')\nasync def convert(data: dict) -> str:\n    return subprocess.check_output('convert ' + data['src'], shell=True).decode()\n" +
		"@delete('/files/{name:str}')\nasync def remove(name: str) -> None:\n    os.system('rm /srv/' + name)\n" +
		"@get('/ping')\nasync def ping(host: str) -> str:\n    return os.popen('ping -c1 ' + host).read()\n" +
		"api = Router(path='/api', route_handlers=[list_files, read_file, convert, remove])\napp = Litestar(route_handlers=[api, ping])\n"
	const helpers = "import os\nfrom concurrent.futures import ThreadPoolExecutor\npool = ThreadPoolExecutor()\n" +
		"def run(cmd):\n    os.system(cmd)\ndef process(path):\n    run('gzip ' + path)\n" +
		"def a(x): run(x)\ndef b(x): run(x)\ndef c(x): run(x)\ndef d(x): run(x)\n"
	for name, tt := range map[string]struct {
		source string
		want   []string
	}{
		"and a consumer": {process + "def start(channel):\n    pool.submit(process, '/data/in.csv')\n    channel.basic_consume('jobs', process)\n", []string{"route ALL /data/in.csv 5"}},
		"and a task":     {process + "def start(celery):\n    pool.submit(process, '/data/in.csv')\n    celery.send_task('m.process', args=[celery.request_path])\n", []string{"route ALL /data/in.csv 5"}},
		"two methods":    {show + "app.get('/show', show)\napp.post('/show', show)\n", []string{"route GET /show 5", "route POST /show 5"}},
		"a link to it":   {show + "def index(request):\n    return '<a href=\"%s\">x</a>' % url_for(show)\napp.get('/show', show)\napp.get('/', index)\n", []string{"route GET /show 5"}},
		"Litestar": {litestar, []string{"route DELETE /files/{name:str} 13", "route DELETE /files/{name:str} 14", "route GET /files 5",
			"route GET /files/{name:str} 7", "route GET /files/{name:str} 8", "route GET /ping 17", "route POST /convert 11"}},
		"beside four roots": {helpers + "def start(channel):\n    pool.submit(process, '/data/in.csv')\n    channel.basic_consume('jobs', process)\n",
			[]string{"function a 5", "function b 5", "function c 5", "function d 5", "route ALL /data/in.csv 5"}},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": tt.source})
			if got := formRecords(r); !slices.Equal(got, tt.want) {
				t.Fatalf("records %q, want %q", got, tt.want)
			}
		})
	}
}

// formRecords names the records of function entries and of routes known by their form,
// with the line of the dangerous call.
func formRecords(r *analysis.AnalysisReport) []string {
	entries := map[string]analysis.EntryPoint{}
	for _, e := range r.Entries {
		entries[e.ID] = e
	}
	out := []string{}
	for _, u := range r.Uses {
		e := entries[u.EntryID]
		switch {
		case e.Function != nil:
			out = append(out, fmt.Sprintf("function %s %d", e.Function.Name, u.Sink.Span.StartLine))
		case analysis.FormRoute(&e):
			out = append(out, fmt.Sprintf("route %s %d", e.Name, u.Sink.Span.StartLine))
		}
	}
	slices.Sort(out)
	return out
}
