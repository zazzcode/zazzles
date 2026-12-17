package langpy

import (
	"slices"
	"testing"
)

// The second review of pull request 279. Each case gave no record, or one record too few,
// before its rule.
func TestFunctionsThatTheSecondReviewFound(t *testing.T) {
	const (
		flask = "from flask import Flask, request\napp = Flask(__name__)\n"
		task  = "from kit import q\n@q.task\n"
		popen = "def _g(a):\n    return os.popen(a).read()\n"
		svc   = "class Service:\n    def perform(self, cmd):\n        os.system(cmd)\n    def warm(self):\n        self.perform('true')\n"
	)
	for name, tt := range map[string]struct {
		source string
		want   []string
	}{
		// A call counts as followed only when the flow gave its arguments a value, not by the
		// form of the code around it. os.popen(a).read() starts where os.popen(a) does. A
		// generator given to a call is its one argument, so the flow reaches the call in it.
		"generator in join":      {task + "def job(a):\n    return ''.join(_g(x) for x in a)\n" + popen, []string{"function job 7"}},
		"generator in list":      {task + "def job(a):\n    return list(_g(x) for x in a)\n" + popen, []string{"function job 7"}},
		"generator in any":       {task + "def job(a):\n    return any(_g(x) for x in a)\n" + popen, []string{"function job 7"}},
		"set comprehension":      {task + "def job(a):\n    return {_g(x) for x in a}\n" + popen, []string{"function job 7"}},
		"generator of a route":   {flask + "def do_it(c):\n    os.system(c)\n@app.route('/a')\ndef a():\n    any(do_it(c) for c in request.args.getlist('c'))\n    return ''\n", []string{"GET /a 5"}},
		"helper without a value": {task + "def job(a):\n    _g(unknown_name)\n" + popen, []string{"function _g 7"}},

		// A method that an object which is not resolved names is handed over, public or
		// private, although the class calls it with a constant itself.
		"method of a returned object": {flask + svc + "def get_service():\n    return Service()\n@app.route('/a')\ndef a():\n    get_service().perform(request.args['c'])\n    return ''\n", []string{"GET /a", "function Service.perform 6"}},
		"method of a parameter":       {svc + task + "def job(svc, c):\n    svc.perform(c)\n", []string{"function Service.perform 4"}},
		"method of a registry":        {"from kit import registry\n" + svc + task + "def job(c):\n    registry.get('svc').perform(c)\n", []string{"function Service.perform 5"}},

		// A package calls the methods of a base class from it, also those that the class
		// calls itself.
		"private method of a package base": {"import subprocess\nfrom langchain.tools import BaseTool\nclass Shell(BaseTool):\n    def _run(self, command):\n        return subprocess.run(command, shell=True)\n    def warmup(self):\n        self._run('echo hi')\n", []string{"function Shell._run 6"}},
		"public method of a package base":  {"from celery import Task\nclass Job(Task):\n    def run(self, cmd):\n        os.system(cmd)\n    def on_success(self, *a):\n        self.run('echo ok')\n", []string{"function Job.run 5"}},

		// What the language calls is read, whatever a flow with a constant did elsewhere.
		"map and a constant":           {flask + "@app.route('/a')\ndef a():\n    do_it('ls')\n    return ''\n@app.route('/b')\ndef b():\n    list(map(do_it, request.args.getlist('c')))\n    return ''\ndef do_it(cmd):\n    os.system(cmd)\n", []string{"GET /a", "GET /b", "function do_it 13"}},
		"map, a helper and a constant": {flask + "@app.route('/a')\ndef a():\n    do_it('ls')\n    return ''\n@app.route('/b')\ndef b():\n    list(map(do_it, request.args.getlist('c')))\n    return ''\ndef do_it(cmd):\n    go(cmd)\ndef go(cmd):\n    os.system(cmd)\n", []string{"GET /a", "GET /b", "function go 15"}},

		// Each root has its own callers, also when its path goes through another root.
		"command called by a resolver": {"from flask_script import Manager\nmanager = Manager()\n@manager.command\ndef export(cmd):\n    os.system(cmd)\ndef resolve_exec(obj, info, cmd):\n    return export(cmd)\n", []string{"function export 6", "function resolve_exec 6"}},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": "import os\n" + tt.source})
			if got := entryRecords(t, r); !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
		})
	}
}

// A loop variable carries the sources of what its loop goes over, in a for statement and in
// a comprehension, and what the loop goes over is read. A loop over constants changes nothing.
func TestLoopVariablesCarryTheirSources(t *testing.T) {
	const flask = "from flask import Flask, request\napp = Flask(__name__)\n@app.route('/a')\ndef a():\n"
	for name, tt := range map[string]struct {
		body string
		want []string
	}{
		"for statement":        {"    for c in request.args.getlist('c'):\n        os.system(c)\n", []string{"GET /a 7"}},
		"pairs":                {"    for k, v in request.args.items():\n        os.system(v)\n", []string{"GET /a 7"}},
		"list comprehension":   {"    [os.system(c) for c in request.args.getlist('c')]\n", []string{"GET /a 6"}},
		"nested loops":         {"    rows = [request.args.getlist('c')]\n    [os.system(c) for row in rows for c in row]\n", []string{"GET /a 7"}},
		"call in the iterable": {"    for line in os.popen(request.args['c']):\n        pass\n", []string{"GET /a 6"}},
		"constants":            {"    for c in ['ls', 'pwd']:\n        os.system(c)\n", []string{"GET /a"}},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": "import os\n" + flask + tt.body + "    return ''\n"})
			if got := entryRecords(t, r); !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
		})
	}
}
