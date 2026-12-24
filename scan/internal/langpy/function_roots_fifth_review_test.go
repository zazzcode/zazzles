package langpy

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// functionEntryNamed returns the entry of the function with this name.
func functionEntryNamed(t *testing.T, r *analysis.AnalysisReport, name string) analysis.EntryPoint {
	t.Helper()
	for _, e := range r.Entries {
		if e.Function != nil && e.Function.Name == name {
			return e
		}
	}
	t.Fatalf("no entry of the function %s: %+v", name, entryRecords(t, r))
	return analysis.EntryPoint{}
}

func evidenceTexts(items []analysis.Evidence) []string {
	out := []string{}
	for _, e := range items {
		out = append(out, e.Text)
	}
	return out
}

// Code outside of any function is read by nobody. A function that it calls is a root, also
// when the call passes fixed values: the code around the call can change them, and a stub
// often calls a handler that a platform calls when the program runs. The model sees the call
// and decides who sets the values (review 1 of pull request 309). A decorator without
// arguments gets a function and no data.
func TestFunctionsThatCodeOutsideOfFunctionsCalls(t *testing.T) {
	for name, tt := range map[string]struct {
		source string
		want   []string
		call   string // the call that the entry of the first record shows
	}{
		"handler with a local stub": {"def lambda_handler(event, context):\n    os.system('ls ' + event['d'])\nif __name__ == '__main__':\n    print(lambda_handler({'d': '.'}, None))\n",
			[]string{"function lambda_handler 3"}, "lambda_handler({'d': '.'}, None)"},
		"worker that main starts": {"import json, pika\ndef process(body):\n    job = json.loads(body)\n    os.system('convert ' + job['path'])\ndef main():\n    ch = pika.BlockingConnection().channel()\n    for method, props, body in ch.consume('jobs'):\n        process(body)\nif __name__ == '__main__':\n    main()\n",
			[]string{"function process 5"}, "process(body)"},
		"asyncio.run of main": {"import asyncio, aiohttp\nasync def handle(update):\n    os.system('say ' + update['text'])\nasync def main():\n    async with aiohttp.ClientSession() as s:\n        r = await s.get('https://api/updates')\n        for u in await r.json():\n            await handle(u)\nasyncio.run(main())\n",
			[]string{"function handle 4"}, "handle(u)"},
		"a value that is not fixed":   {"import sys\ndef run(a):\n    os.system(a)\nrun(sys.argv[1])\n", []string{"function run 4"}, "run(sys.argv[1])"},
		"fixed values under __main__": {"def run(a):\n    os.system(a)\nif __name__ == '__main__':\n    run('b')\n", []string{"function run 3"}, "run('b')"},

		"helper of a script with a fixed text": {"def build(target):\n    os.system('make ' + target)\nbuild('all')\nbuild(target='x')\n", []string{"function build 3"}, "build('all')"},
		"a constant of the module":             {"TARGET = 'all'\ndef build(target):\n    os.system('make ' + target)\nbuild(TARGET)\n", []string{"function build 4"}, "build(TARGET)"},
		"a constant that is changed":           {"import sys\nCMD = 'ls '\nCMD += input()\ndef run(c):\n    os.system(c)\nrun(CMD)\n", []string{"function run 6"}, "run(CMD)"},
		"a constant that a function changes":   {"CMD = 'ls'\ndef setup():\n    global CMD\n    CMD = input()\ndef run(c):\n    os.system(c)\nsetup()\nrun(CMD)\n", []string{"function run 7"}, "run(CMD)"},
		"a list that gets an argument":         {"import sys\nARGS = ['ls']\nARGS.append(sys.argv[1])\ndef run(c):\n    os.system(' '.join(c))\nrun(ARGS)\n", []string{"function run 6"}, "run(ARGS)"},
		"a value of if and else":               {"import sys\ndef run(c):\n    os.system(c)\nif len(sys.argv) > 1:\n    CMD = sys.argv[1]\nelse:\n    CMD = 'ls'\nrun(CMD)\n", []string{"function run 4"}, "run(CMD)"},

		// Review 2 of pull request 315: a decorator with arguments calls its function with them,
		// and code outside of functions that hands a function to the language calls it too.
		"a decorator with an argument": {"import sys\ndef _register(name):\n    os.system('touch /tmp/' + name)\n    def deco(f):\n        return f\n    return deco\n@_register(sys.argv[1])\ndef job():\n    pass\n",
			[]string{"function _register 4"}, "_register(sys.argv[1])"},
		"a thread that a script starts": {"import sys, threading\ndef _serve(cmd):\n    os.system(cmd)\nthreading.Thread(target=_serve, args=(sys.argv[1],)).start()\n",
			[]string{"function _serve 4"}, "threading.Thread(target=_serve, args=(sys.argv[1],))"},
		"map of a script": {"import sys\ndef _go(a):\n    os.system(a)\nlist(map(_go, sys.stdin))\n", []string{"function _go 4"}, "map(_go, sys.stdin)"},
		"a thread for each connection under __main__": {"import socket, threading\ndef _handle(conn):\n    os.system(conn.recv(100).decode())\nif __name__ == '__main__':\n    s = socket.socket(); s.bind(('', 9000)); s.listen()\n    while True:\n        c, _ = s.accept()\n        threading.Thread(target=_handle, args=(c,)).start()\n",
			[]string{"function _handle 4"}, "threading.Thread(target=_handle, args=(c,))"},
		"a function that is called at exit": {"import atexit\ndef _clean(d='/tmp/x'):\n    os.system('rm -r ' + d)\natexit.register(_clean)\n", []string{"function _clean 4"}, "atexit.register(_clean)"},

		"main of a script that fixes the value": {"def build(target):\n    os.system('make ' + target)\ndef main():\n    build('all')\nif __name__ == '__main__':\n    main()\n", []string{}, ""},
		"a decorator outside of functions":      {"def deco(f):\n    return f\n@deco\ndef run():\n    os.system('ls')\n", []string{}, ""},
		"a call in a function that is not used": {"def run(a):\n    os.system(a)\ndef _never():\n    run('b')\n", []string{}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": "import os\n" + tt.source})
			got := entryRecords(t, r)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("records %q, want %q", got, tt.want)
			}
			if tt.call != "" {
				e := functionEntryNamed(t, r, strings.Fields(tt.want[0])[1])
				if !slices.Contains(evidenceTexts(e.Function.ProjectCalls), tt.call) {
					t.Errorf("the model does not see %q: %q", tt.call, evidenceTexts(e.Function.ProjectCalls))
				}
			}
		})
	}
}

// A method of a class with a route that the project calls itself is read on its own: its
// parameters are set by its callers, not by the request. The route is shown to the model.
// What the request brings in such a method stays with the route.
func TestMethodsOfAClassWithARoute(t *testing.T) {
	for name, tt := range map[string]struct {
		files   map[string]string
		want    []string
		method  string
		mention string
	}{
		"Django view": {map[string]string{
			"urls.py":  "from django.urls import path\nfrom views import Export\nurlpatterns = [path('export/', Export.as_view())]\n",
			"views.py": "import os\nfrom django.views import View\nfrom django.http import HttpResponse\nclass Export(View):\n    def get(self, request):\n        self._export('csv')\n        return HttpResponse('ok')\n    def _export(self, fmt):\n        os.system('dump --format ' + fmt)\n"},
			[]string{"GET /export/", "function Export._export 9"}, "Export._export", "path('export/', Export.as_view())"},
		"Tornado handler and its base": {map[string]string{
			"app.py": "import os\nimport tornado.web\nclass Base(tornado.web.RequestHandler):\n    def run_tool(self, name):\n        os.system('/opt/tools/' + name)\nclass Status(Base):\n    def get(self):\n        self.run_tool('status')\napp = tornado.web.Application([(r'/status', Status)])\n"},
			[]string{"GET /status", "function Base.run_tool 5"}, "Base.run_tool", "(r'/status', Status)"},
		"Flask MethodView": {map[string]string{
			"app.py": "import os\nfrom flask import Flask\nfrom flask.views import MethodView\napp = Flask(__name__)\nclass Api(MethodView):\n    def get(self):\n        return self._run('uptime')\n    def _run(self, cmd):\n        return os.popen(cmd).read()\napp.add_url_rule('/api', view_func=Api.as_view('api'))\n"},
			[]string{"GET /api", "function Api._run 9"}, "Api._run", "app.add_url_rule('/api', view_func=Api.as_view('api'))"},
		"a method that reads the request itself": {map[string]string{
			"urls.py":  "from django.urls import path\nfrom views import Page\nurlpatterns = [path('page/', Page.as_view())]\n",
			"views.py": "import os\nfrom django.views.generic import TemplateView\nclass Page(TemplateView):\n    def post(self, request):\n        return self.render_to_response(self.get_context_data())\n    def get_context_data(self, **kwargs):\n        os.system('ls ' + self.request.POST.get('d', ''))\n        return {}\n"},
			[]string{"POST /page/", "POST /page/ 7"}, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, tt.files)
			if got := entryRecords(t, r); !slices.Equal(got, tt.want) {
				t.Fatalf("records %q, want %q", got, tt.want)
			}
			if tt.method == "" {
				return
			}
			e := functionEntryNamed(t, r, tt.method)
			if len(e.Function.Mentions) == 0 || e.Function.Mentions[0].Text != tt.mention || e.Function.Mentions[0].Kind != analysis.FunctionMentionKind {
				t.Errorf("the route is not shown with the method: %+v", e.Function.Mentions)
			}
		})
	}
}

// A record covers that of a root only when it carries each value of it: run(x) reads the
// request itself, and a route calls run('ls '), but the callers of register(run) set x.
func TestARecordCoversOnlyTheValuesThatItCarries(t *testing.T) {
	const run = "import os, shlex\nfrom flask import Flask, request\nfrom sched import register\napp = Flask(__name__)\ndef run(x):\n    os.system(x + shlex.quote(request.args['d']))\n@app.route('/a')\ndef a():\n    run('ls ')\n    return ''\n"
	for name, tt := range map[string]struct {
		source string
		want   []string
	}{
		"handed over in a function":   {run + "def boot():\n    register(run)\n", []string{"GET /a 6", "function run 6"}},
		"handed over outside of them": {run + "register(run)\n", []string{"GET /a 6", "function run 6"}},
		"no other way":                {run, []string{"GET /a 6"}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := entryRecords(t, pythonReport(t, map[string]string{"app.py": tt.source})); !slices.Equal(got, tt.want) {
				t.Errorf("records %q, want %q", got, tt.want)
			}
		})
	}
}

// A method that is a root because a call that is not resolved can name it shows that call
// to the model, as a mention.
func TestUnresolvedCallsAreShownWithTheMethod(t *testing.T) {
	r := pythonReport(t, map[string]string{"m.py": "import os\nfrom kit import registry\nclass Svc:\n    def run(self, c):\n        os.system(c)\ndef task(c):\n    registry.get('svc').run(c)\ndef other(c):\n    get_service().run(c)\n"})
	e := functionEntryNamed(t, r, "Svc.run")
	if got := evidenceTexts(e.Function.Mentions); !slices.Equal(got, []string{"registry.get('svc').run(c)", "get_service().run(c)"}) {
		t.Errorf("mentions %q", got)
	}
	var b strings.Builder
	b.WriteString("import os\nclass Svc:\n    def go(self, c):\n        os.system(c)\n")
	for range 12 {
		b.WriteString("def f(o, c):\n    o.go(c)\n")
	}
	if e := functionEntryNamed(t, pythonReport(t, map[string]string{"m.py": b.String()}), "Svc.go"); len(e.Function.Mentions) != 8 {
		t.Errorf("%d mentions, want 8", len(e.Function.Mentions))
	}
}

// A text that is a statement by itself, as the description of a function, holds no database
// statement, whatever its words.
func TestADocstringHoldsNoStatement(t *testing.T) {
	s, err := newPythonSet(pythonFixture(t, map[string]string{
		"a.py": "def f(a):\n    \"\"\"Set the value, with the call of g.\"\"\"\n    return a\ndef g(a):\n    'select ' 'the first'\n    return a\n",
		"b.py": "def h(a):\n    q = 'select * from t where a = ' + a\n    return q\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	holds, _, _ := s.dangerousFunctions()
	var files []string
	for key := range holds {
		files = append(files, key[:strings.IndexByte(key, ':')])
	}
	if !slices.Equal(files, []string{"b.py"}) {
		t.Errorf("functions with a statement in %q, want b.py only", files)
	}
}
