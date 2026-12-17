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

// The record of a route that is known only by its form shows its registration only. When
// the project also hands the handler over elsewhere, the function keeps its own record,
// which shows each of these lines: pool.submit(process, '/data/in.csv') has the form of a
// route, and channel.basic_consume('jobs', process) hands process to a queue (review 2 of
// pull request 315). A handler that only the registration hands over, or that a login check
// marks, has the record of the route alone.
func TestFormRoutesDoNotHideOtherUses(t *testing.T) {
	const process = "import os\nfrom concurrent.futures import ThreadPoolExecutor\nfrom kit import login_required\npool = ThreadPoolExecutor()\n" +
		"def process(path):\n    os.system('gzip ' + path)\n"
	for name, tt := range map[string]struct {
		source string
		want   []string
		lines  []string // what the function's own record shows as handed over
	}{
		"and a consumer": {process + "def start(channel):\n    pool.submit(process, '/data/in.csv')\n    channel.basic_consume('jobs', process)\n",
			[]string{"function process 6", "route ALL /data/in.csv 6"}, []string{"pool.submit(process, '/data/in.csv')", "channel.basic_consume('jobs', process)"}},
		"and a call with data outside of functions": {"import sys\n" + process + "pool.submit(process, '/data/in.csv')\nprocess(sys.argv[1])\n",
			[]string{"function process 7", "route ALL /data/in.csv 7"}, []string{"pool.submit(process, '/data/in.csv')"}},
		"only the registration": {process + "def start():\n    pool.submit(process, '/data/in.csv')\n", []string{"route ALL /data/in.csv 6"}, nil},
		"and a login check":     {"import os\nfrom kit import login_required, web\n@login_required\n@web.get('/run')\ndef run(req, d):\n    os.system('ls ' + d)\n", []string{"route GET /run 6"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": tt.source})
			if got := formRecords(r); !slices.Equal(got, tt.want) {
				t.Fatalf("records %q, want %q", got, tt.want)
			}
			if tt.lines != nil {
				handed := evidenceTexts(functionEntryNamed(t, r, "process").Function.HandedOver)
				for _, line := range tt.lines {
					if !slices.Contains(handed, line) {
						t.Errorf("the model does not see %q: %q", line, handed)
					}
				}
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
