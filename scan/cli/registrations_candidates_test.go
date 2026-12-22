package cli

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Step 06c, the candidates for the judge (.zazz/specifications/report-shared-code-middleware/
// 06c-judge-candidates.md): every line that hands a function of the project to other code,
// outside the entries' own code, tied by its object only or untied, before the positive sign
// of 06; each with the sets of entries that the model may choose from. The fixtures use an
// invented interface (quill, wire); no name of a framework enters them.

// renderCandidates writes each candidate as "<site file>:<line> <kind>@<file>:<line>
// [result] <object>|- same=[<entries>] sets=<by>:<path or object>:<kind>[<entries>] ...".
// An entry is named as the blind fixtures name it: a route by its path, a function entry as
// "function@<file>:<line>" of its definition.
func renderCandidates(r *analysis.AnalysisReport) []string {
	out := []string{}
	if r.Registered == nil {
		return out
	}
	byID := map[string]int{}
	for i, e := range r.Entries {
		byID[e.ID] = i
	}
	labels := func(ids []string) string {
		l := []string{}
		for _, id := range ids {
			l = append(l, blindEntryLabel(r, byID[id]))
		}
		slices.Sort(l)
		return "[" + strings.Join(l, " ") + "]"
	}
	objects := map[string]string{}
	for _, c := range r.Registered.Candidates {
		if c.ObjectID != nil {
			objects[*c.ObjectID] = c.Object
		}
	}
	for _, c := range r.Registered.Candidates {
		s := fmt.Sprintf("%s:%d %s@%s:%d", c.Site.File, c.Site.StartLine, c.SiteKind, c.Definition.File, c.Definition.StartLine)
		if c.ResultHanded {
			s += " result"
		}
		object := "-"
		if c.Object != "" {
			object = c.Object
		}
		s += fmt.Sprintf(" %s same=%s sets=", object, labels(c.SameObject))
		var sets []string
		for _, set := range c.Sets {
			where := ""
			switch {
			case set.Path != nil:
				where = *set.Path
			case set.ObjectID != nil:
				where = objects[*set.ObjectID]
			}
			sets = append(sets, fmt.Sprintf("%s:%s:%s%s", set.By, where, set.Kind, labels(set.EntryIDs)))
		}
		s += strings.Join(sets, ",")
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// TestRegistrationCandidates is 06c.1 to 06c.4: the rows of design 4.3 that concern
// collection, in three languages.
func TestRegistrationCandidates(t *testing.T) {
	cases := map[string]struct {
		language string
		files    map[string]string
		want     []string
	}{
		// 06c.1 · A hook, two routes, a start callback and a fallback on one object: each
		// function handed to the object is a candidate with the object's set. Only the
		// model can tell the hook from the callback and the fallback. The routes' own
		// handlers give none.
		"one object, javascript": {"js", map[string]string{
			"app.js": `const quill = require('quill');
const { exec } = require('child_process');
const { check, started, missing } = require('./hooks');
const app = quill();
app.before(check);
app.get('/a', (req, res) => { exec(req.query.a); });
app.post('/b', (req, res) => { exec(req.body.b); });
app.otherwise(missing);
app.listen(3000, started);
`,
			"hooks.js": "function check(req, res, next) { next(); }\nfunction started() { return 1; }\nfunction missing(req, res) { res.end(); }\nmodule.exports = { check, started, missing };\n",
		}, []string{
			"app.js:5 value@hooks.js:1 app same=[/a /b] sets=object::http[/a /b]",
			"app.js:8 value@hooks.js:3 app same=[/a /b] sets=object::http[/a /b]",
			"app.js:9 value@hooks.js:2 app same=[/a /b] sets=object::http[/a /b]",
		}},
		"one object, python": {"py", map[string]string{
			"app.py": `import os
from quill import Pipeline
from hooks import check, started, missing

app = Pipeline()
app.before(check)


def show_a(req):
    return os.system(req.args["a"])


def show_b(req):
    return os.system(req.args["b"])


app.route("/a", show_a)
app.route("/b", show_b)
app.otherwise(missing)
app.on_start(started)
`,
			"hooks.py": "def check(req):\n    return req\n\n\ndef started():\n    return 1\n\n\ndef missing(req):\n    return req\n",
		}, []string{
			"app.py:19 value@hooks.py:9 app same=[/a /b] sets=object::http[/a /b]",
			"app.py:20 value@hooks.py:5 app same=[/a /b] sets=object::http[/a /b]",
			"app.py:6 value@hooks.py:1 app same=[/a /b] sets=object::http[/a /b]",
		}},
		"one object, php": {"php", map[string]string{
			"composer.json": `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"public/index.php": `<?php
use App\Hooks;
use Quill\Pipeline;

$app = new Pipeline();
$app->before([Hooks::class, 'check']);
$app->route('/a', function ($req) { return shell_exec($req->query('a')); });
$app->route('/b', function ($req) { return shell_exec($req->query('b')); });
$app->otherwise([Hooks::class, 'missing']);
$app->start([Hooks::class, 'started']);
`,
			"src/Hooks.php": "<?php\nnamespace App;\n\nclass Hooks\n{\n    public static function check($r) { return $r; }\n    public static function missing($r) { return $r; }\n    public static function started() { return 1; }\n}\n",
		}, []string{
			"public/index.php:10 value@src/Hooks.php:8 $app same=[/a /b] sets=object::http[/a /b]",
			"public/index.php:6 value@src/Hooks.php:6 $app same=[/a /b] sets=object::http[/a /b]",
			"public/index.php:9 value@src/Hooks.php:7 $app same=[/a /b] sets=object::http[/a /b]",
		}},
		// 06c.2 · Names in a list of settings: no object, so the sets are the folders up
		// to the scan root. JavaScript has no full name in text; its form is a list of
		// options given to a call of a package, which 06 only counted (no object).
		"settings list, javascript": {"js", map[string]string{
			"conf/boot.js":    "const { boot } = require('quill');\nconst { check } = require('../guards/check');\nboot({ hooks: [check] });\n",
			"guards/check.js": "function check(req, res, next) { next(); }\nmodule.exports = { check };\n",
			"site/app.js":     "const quill = require('quill');\nconst { exec } = require('child_process');\nconst app = quill();\napp.get('/a', (req, res) => { exec(req.query.a); });\n",
		}, []string{
			"conf/boot.js:3 value@guards/check.js:1 - same=[] sets=folder:.:http[/a]",
		}},
		"settings list, python": {"py", map[string]string{
			"conf/settings.py":   "HOOKS = [\n    \"guards.checks.Check\",\n]\n",
			"guards/__init__.py": "",
			"guards/checks.py":   "class Check:\n    def __call__(self, req):\n        return req\n",
			"site/app.py":        "import os\nfrom quill import Pipeline\n\nbus = Pipeline()\n\n\ndef show(req):\n    return os.system(req.args[\"a\"])\n\n\nbus.route(\"/a\", show)\n",
		}, []string{
			"conf/settings.py:1 text@guards/checks.py:1 - same=[] sets=folder:.:http[/a]",
		}},
		"settings list, php": {"php", map[string]string{
			"composer.json":        `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"config/hooks.php":     "<?php\nreturn [\n    'hooks' => [\n        'App\\Guards\\Check',\n    ],\n];\n",
			"src/Guards/Check.php": "<?php\nnamespace App\\Guards;\n\nclass Check\n{\n    public function handle($r) { return $r; }\n}\n",
			"public/index.php":     "<?php\nuse Quill\\Pipeline;\n\n$bus = new Pipeline();\n$bus->route('/a', function ($req) { return shell_exec($req->query('a')); });\n",
		}, []string{
			"config/hooks.php:2 text@src/Guards/Check.php:4 - same=[] sets=folder:.:http[/a]",
		}},
		// 06c.3 · A check in an option list of a class mark, with no object of the project:
		// 06 counted it (no positive sign); it is a candidate now. The methods that hold a
		// dangerous call are function entries handed over by their marks, and members of
		// the folder sets like routes.
		"class mark, typescript": {"js", map[string]string{
			"desk.ts": `import { Shelf, Ask } from 'quill';
import { exec } from 'child_process';
import { Check } from './check';

@Shelf({ checks: [Check] })
export class Desk {
  @Ask()
  list(args: any) {
    return exec(args.q);
  }

  @Ask()
  pay(args: any) {
    return exec(args.p);
  }
}
`,
			"check.ts": "export class Check {\n  allow(ctx: any) {\n    return true;\n  }\n}\n",
		}, []string{
			"desk.ts:5 value@check.ts:1 - same=[] sets=folder:.:function[function@desk.ts:13 function@desk.ts:8]",
		}},
		"class mark, python": {"py", map[string]string{
			"desk.py": `import os
from quill import shelf, ask
from checks import Check


@shelf(checks=[Check])
class Desk:
    @ask()
    def list(self, args):
        return os.system(args["q"])

    @ask()
    def pay(self, args):
        return os.system(args["p"])
`,
			"checks.py": "class Check:\n    def allow(self, ctx):\n        return True\n",
		}, []string{
			"desk.py:6 value@checks.py:1 - same=[] sets=folder:.:function[function@desk.py:13 function@desk.py:9]",
		}},
		"class mark, php": {"php", map[string]string{
			"composer.json": `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"src/Desk.php": `<?php
namespace App;

use Quill\Shelf;
use Quill\Ask;

#[Shelf(checks: [Check::class])]
class Desk
{
    #[Ask]
    public function list($args) { return shell_exec($args['q']); }

    #[Ask]
    public function pay($args) { return shell_exec($args['p']); }
}
`,
			"src/Check.php": "<?php\nnamespace App;\n\nclass Check\n{\n    public function allow($ctx) { return true; }\n}\n",
		}, []string{
			"src/Desk.php:7 value@src/Check.php:4 - same=[] sets=folder:src:function[function@src/Desk.php:10 function@src/Desk.php:13]",
		}},
		// 06c.4 · A server made with a list of interceptors, a service class handed to it,
		// and a second server in another folder. The interceptor is a candidate on the
		// name its server is bound to (06 counted it). The service methods are function
		// entries and members of the folder sets; the first server's folder holds only
		// its own methods, as the code separates the two servers by folder.
		"interceptors, javascript": {"js", map[string]string{
			"desk/serve.js": `const { makeServer, attach } = require('wire');
const { Desk } = require('./service');
const { Audit } = require('./audit');
const server = makeServer({ interceptors: [new Audit()] });
attach(new Desk(), server);
`,
			"desk/service.js":  "const { exec } = require('child_process');\nclass Desk {\n  list(req) {\n    return exec(req.q);\n  }\n}\nmodule.exports = { Desk };\n",
			"desk/audit.js":    "class Audit {\n  intercept(call, next) {\n    return next(call);\n  }\n}\nmodule.exports = { Audit };\n",
			"kiosk/serve.js":   "const { makeServer, attach } = require('wire');\nconst { Kiosk } = require('./service');\nconst other = makeServer({});\nattach(new Kiosk(), other);\n",
			"kiosk/service.js": "const { exec } = require('child_process');\nclass Kiosk {\n  show(req) {\n    return exec(req.s);\n  }\n}\nmodule.exports = { Kiosk };\n",
		}, []string{
			"desk/serve.js:4 value@desk/audit.js:1 result server same=[] sets=folder:desk:function[function@desk/service.js:3],folder:.:function[function@desk/service.js:3 function@kiosk/service.js:3]",
		}},
		"interceptors, python": {"py", map[string]string{
			"desk/__init__.py":  "",
			"desk/serve.py":     "from wire import make_server, attach\nfrom desk.service import Desk\nfrom desk.audit import Audit\n\nserver = make_server(interceptors=[Audit()])\nattach(Desk(), server)\n",
			"desk/service.py":   "import os\n\n\nclass Desk:\n    def list(self, req, ctx):\n        return os.system(req.q)\n",
			"desk/audit.py":     "class Audit:\n    def intercept(self, call, details):\n        return call(details)\n",
			"kiosk/__init__.py": "",
			"kiosk/serve.py":    "from wire import make_server, attach\nfrom kiosk.service import Kiosk\n\nother = make_server()\nattach(Kiosk(), other)\n",
			"kiosk/service.py":  "import os\n\n\nclass Kiosk:\n    def show(self, req, ctx):\n        return os.system(req.s)\n",
		}, []string{
			"desk/serve.py:5 value@desk/audit.py:1 result server same=[] sets=folder:desk:function[function@desk/service.py:5],folder:.:function[function@desk/service.py:5 function@kiosk/service.py:5]",
		}},
		"interceptors, php": {"php", map[string]string{
			"composer.json": `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"desk/serve.php": `<?php
use App\Desk\Desk;
use App\Desk\Audit;

$server = make_server(['interceptors' => [new Audit()]]);
attach(new Desk(), $server);
`,
			"desk/Desk.php":   "<?php\nnamespace App\\Desk;\n\nclass Desk\n{\n    public function list($req) { return shell_exec($req->q); }\n}\n",
			"desk/Audit.php":  "<?php\nnamespace App\\Desk;\n\nclass Audit\n{\n    public function intercept($call, $next) { return $next($call); }\n}\n",
			"kiosk/serve.php": "<?php\nuse App\\Kiosk\\Kiosk;\n\n$other = make_server([]);\nattach(new Kiosk(), $other);\n",
			"kiosk/Kiosk.php": "<?php\nnamespace App\\Kiosk;\n\nclass Kiosk\n{\n    public function show($req) { return shell_exec($req->s); }\n}\n",
		}, []string{
			"desk/serve.php:5 value@desk/Audit.php:4 result $server same=[] sets=folder:desk:function[function@desk/Desk.php:6],folder:.:function[function@desk/Desk.php:6 function@kiosk/Kiosk.php:6]",
		}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, g := registrationsOf(t, c.language, c.files)
			got := renderCandidates(r)
			want := slices.Clone(c.want)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
			if got := rowsWithoutCandidate(r, g, nil); len(got) != 0 {
				t.Errorf("saved rows without a candidate (06c.8): %q", got)
			}
		})
	}
}

// renderCandidateFacts writes, for each candidate, "<site file>:<line> limits=[<limits>]
// importers=[<files>] tests=[<files>]", with " only-tests" when every importer that the
// reader saw is a file of tests and " files-unread" when the reader left a file unread.
func renderCandidateFacts(r *analysis.AnalysisReport) []string {
	out := []string{}
	if r.Registered == nil {
		return out
	}
	for _, c := range r.Registered.Candidates {
		s := fmt.Sprintf("%s:%d limits=%v importers=%v tests=%v", c.Site.File, c.Site.StartLine, c.Limits, c.Importers.Files, c.Importers.Tests)
		if c.Importers.OnlyTests() {
			s += " only-tests"
		}
		if c.Importers.FilesUnread {
			s += " files-unread"
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// TestRegistrationCandidatesImporters is 06c.5: which files import the file of a line is a
// fact on the candidate and drops none. A line in a file that only a test imports is a
// candidate like the same line in a file that the application imports; the fact names the
// importers that the reader saw and those of them that are tests. Each reader's forms are
// pinned once: a require call, an export-from statement and an import() call of a literal
// (JavaScript); an import of a name, of a module named by "from X import module" and of
// each package of a dotted import (Python); a use clause and a file of the same namespace (PHP).
func TestRegistrationCandidatesImporters(t *testing.T) {
	cases := map[string]struct {
		language string
		files    map[string]string
		want     []string
		facts    []string
	}{
		"javascript": {"js", map[string]string{
			"main.js":            "const quill = require('quill');\nconst { exec } = require('child_process');\nconst { live } = require('./real/live');\nconst app = quill();\napp.get('/a', (req, res) => { exec(req.query.a); });\nimport('./warm').then((w) => w.warm(app));\nmodule.exports = { app, live };\n",
			"barrel.mjs":         "export { live } from './real/live.js';\n",
			"real/live.js":       "const quill = require('quill');\nconst { note } = require('../notes');\nconst live = quill();\nlive.before(note);\nmodule.exports = { live };\n",
			"support/fake.js":    "const quill = require('quill');\nconst { trace } = require('../notes');\nconst fake = quill();\nfake.before(trace);\nmodule.exports = { fake };\n",
			"warm.js":            "const quill = require('quill');\nconst { note } = require('./notes');\nconst bus = quill();\nbus.before(note);\nfunction warm(a) { return a; }\nmodule.exports = { warm };\n",
			"notes.js":           "function note(e) { return e; }\nfunction trace(e) { return e; }\nmodule.exports = { note, trace };\n",
			"tests/app.test.js":  "const { fake } = require('../support/fake');\ntest('x', () => fake);\n",
			"tests/live.test.js": "const { live } = require('../real/live');\ntest('y', () => live);\n",
		}, []string{
			"real/live.js:4 value@notes.js:1 live same=[] sets=folder:.:http[/a]",
			"support/fake.js:4 value@notes.js:2 fake same=[] sets=folder:.:http[/a]",
			"warm.js:4 value@notes.js:1 bus same=[] sets=named_object::http[/a]", // the object app of main.js, in the same folder
		}, []string{
			"real/live.js:4 limits=[] importers=[barrel.mjs main.js tests/live.test.js] tests=[tests/live.test.js]",
			"support/fake.js:4 limits=[] importers=[tests/app.test.js] tests=[tests/app.test.js] only-tests",
			"warm.js:4 limits=[] importers=[main.js] tests=[]",
		}},
		"python": {"py", map[string]string{
			"main.py":             "import os\nimport pack.part\nfrom quill import Pipeline\nfrom real.live import live\n\napp = Pipeline()\n\n\ndef show(req):\n    return os.system(req.args[\"a\"])\n\n\napp.route(\"/a\", show)\n",
			"pack/__init__.py":    "from quill import Pipeline\nfrom notes import note\n\nhub = Pipeline()\nhub.before(note)\n",
			"pack/part.py":        "PART = 1\n",
			"real/__init__.py":    "",
			"real/live.py":        "from quill import Pipeline\nfrom notes import note\n\nlive = Pipeline()\nlive.before(note)\n",
			"support/__init__.py": "",
			"support/fake.py":     "from quill import Pipeline\nfrom notes import trace\n\nfake = Pipeline()\nfake.before(trace)\n",
			"notes.py":            "def note(e):\n    return e\n\n\ndef trace(e):\n    return e\n",
			"tests/test_app.py":   "from support.fake import fake\n\n\ndef test_x():\n    assert fake\n",
			"tests/test_live.py":  "from real import live\n\n\ndef test_y():\n    assert live.live\n",
		}, []string{
			"pack/__init__.py:5 value@notes.py:1 hub same=[] sets=folder:.:http[/a]",
			"real/live.py:5 value@notes.py:1 live same=[] sets=folder:.:http[/a]",
			"support/fake.py:5 value@notes.py:5 fake same=[] sets=folder:.:http[/a]",
		}, []string{
			"pack/__init__.py:5 limits=[] importers=[main.py] tests=[]", // import pack.part imports the package on its way
			"real/live.py:5 limits=[] importers=[main.py tests/test_live.py] tests=[tests/test_live.py]",
			"support/fake.py:5 limits=[] importers=[tests/test_app.py] tests=[tests/test_app.py] only-tests",
		}},
		"php": {"php", map[string]string{
			"composer.json":     `{"autoload": {"psr-4": {"App\\": "src/", "Support\\": "support/"}}}`,
			"public/index.php":  "<?php\nuse App\\Live;\nuse Quill\\Pipeline;\n\n$app = new Pipeline();\n$app->route('/a', function ($req) { return shell_exec($req->query('a')); });\n$live = Live::boot();\n",
			"src/Live.php":      "<?php\nnamespace App;\n\nuse Quill\\Pipeline;\nuse Notes\\Note;\n\nclass Live\n{\n    public static function boot()\n    {\n        $bus = new Pipeline();\n        $bus->before([Note::class, 'note']);\n        return $bus;\n    }\n}\n",
			"src/Start.php":     "<?php\nnamespace App;\n\nclass Start\n{\n    public static function run() { return Live::boot(); }\n}\n",
			"support/Fake.php":  "<?php\nnamespace Support;\n\nuse Quill\\Pipeline;\nuse Notes\\Note;\n\nclass Fake\n{\n    public static function boot()\n    {\n        $bus = new Pipeline();\n        $bus->before([Note::class, 'trace']);\n        return $bus;\n    }\n}\n",
			"notes/Note.php":    "<?php\nnamespace Notes;\n\nclass Note\n{\n    public static function note($e) { return $e; }\n    public static function trace($e) { return $e; }\n}\n",
			"tests/AppTest.php": "<?php\nnamespace Tests;\n\nuse Support\\Fake;\n\nclass AppTest\n{\n    public function testX() { return Fake::boot(); }\n}\n",
		}, []string{
			"src/Live.php:12 value@notes/Note.php:6 $bus same=[] sets=folder:.:http[/a]",
			"support/Fake.php:12 value@notes/Note.php:7 $bus same=[] sets=folder:.:http[/a]",
		}, []string{
			"src/Live.php:12 limits=[] importers=[public/index.php src/Start.php] tests=[]",
			"support/Fake.php:12 limits=[] importers=[tests/AppTest.php] tests=[tests/AppTest.php] only-tests",
		}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, g := registrationsOf(t, c.language, c.files)
			if got := renderCandidates(r); !slices.Equal(got, c.want) {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
			if got := renderCandidateFacts(r); !slices.Equal(got, c.facts) {
				t.Errorf("facts\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.facts, "\n"))
			}
			if got := rowsWithoutCandidate(r, g, nil); len(got) != 0 {
				t.Errorf("saved rows without a candidate: %q", got)
			}
		})
	}
}

// TestRegistrationCandidatesUnseenImporter is 06c.5 and 06c.8 where the reader does not
// see how the application loads a file, and a test imports that file: the line is a row
// that a scan saves, and it stays a candidate. The fact then says that only tests were
// seen importing it, which is true of what the reader saw and proves nothing more. The
// three fixtures are examples of one rule (Go drops nothing on importers), not a list of
// forms: an import inside a function, a class named in full without a use clause, and an
// importing file that has a syntax error, where the fact also says that a file was unread
// and the candidate carries files_unread.
func TestRegistrationCandidatesUnseenImporter(t *testing.T) {
	cases := map[string]struct {
		language string
		files    map[string]string
		want     string
	}{
		"python, an import inside a function": {"py", map[string]string{
			"main.py":            "import os\nfrom quill import Pipeline\n\napp = Pipeline()\n\n\ndef start():\n    from real.live import live\n    return live\n\n\ndef show(req):\n    return os.system(req.args[\"a\"])\n\n\napp.route(\"/a\", show)\n",
			"real/__init__.py":   "",
			"real/live.py":       "from quill import Pipeline\nfrom notes import note\n\nlive = Pipeline()\nlive.before(note)\n",
			"notes.py":           "def note(e):\n    return e\n",
			"tests/test_live.py": "from real.live import live\n\n\ndef test_y():\n    assert live\n",
		}, "real/live.py:5 limits=[] importers=[tests/test_live.py] tests=[tests/test_live.py] only-tests"},
		"php, a class named in full": {"php", map[string]string{
			"composer.json":      `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"public/index.php":   "<?php\nuse Quill\\Pipeline;\n\n$app = new Pipeline();\n$app->route('/a', function ($req) { return shell_exec($req->query('a')); });\n$live = \\App\\Boot\\Live::boot();\n",
			"src/Boot/Live.php":  "<?php\nnamespace App\\Boot;\n\nuse Quill\\Pipeline;\nuse Notes\\Note;\n\nclass Live\n{\n    public static function boot()\n    {\n        $bus = new Pipeline();\n        $bus->before([Note::class, 'note']);\n        return $bus;\n    }\n}\n",
			"notes/Note.php":     "<?php\nnamespace Notes;\n\nclass Note\n{\n    public static function note($e) { return $e; }\n}\n",
			"tests/LiveTest.php": "<?php\nnamespace Tests;\n\nuse App\\Boot\\Live;\n\nclass LiveTest\n{\n    public function testX() { return Live::boot(); }\n}\n",
		}, "src/Boot/Live.php:12 limits=[] importers=[tests/LiveTest.php] tests=[tests/LiveTest.php] only-tests"},
		"javascript, the importing file has a syntax error": {"js", map[string]string{
			"main.js":            "const quill = require('quill');\nconst { exec } = require('child_process');\nconst app = quill();\napp.get('/a', (req, res) => { exec(req.query.a); });\n",
			"start.js":           "const { live } = require('./real/live');\nconst x = = 1;\n",
			"real/live.js":       "const quill = require('quill');\nconst { note } = require('../notes');\nconst live = quill();\nlive.before(note);\nmodule.exports = { live };\n",
			"notes.js":           "function note(e) { return e; }\nmodule.exports = { note };\n",
			"tests/live.test.js": "const { live } = require('../real/live');\ntest('y', () => live);\n",
		}, "real/live.js:4 limits=[files_unread] importers=[tests/live.test.js] tests=[tests/live.test.js] only-tests files-unread"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, g := registrationsOf(t, c.language, c.files)
			if got := renderCandidateFacts(r); !slices.Equal(got, []string{c.want}) {
				t.Errorf("facts\n%s\nwant\n%s\nrows %v", strings.Join(got, "\n"), c.want, renderRegistrationRows(r, g))
			}
			if len(g.Rows) == 0 {
				t.Errorf("the fixture saves no row for the line")
			}
			if got := rowsWithoutCandidate(r, g, nil); len(got) != 0 {
				t.Errorf("saved rows without a candidate: %q", got)
			}
		})
	}
}

// TestRegistrationCandidatesFileOfTests is 06c.5, the one line that test support still
// leaves out: a line inside a file that the reader took as a file of tests. The file is
// read because it holds an entry, and its line is a saved row; it is no candidate. The
// same line in the application is one. Only a route reader records an entry in a file of
// tests, so this one fixture uses the interface of TestRegistrationLimits.
func TestRegistrationCandidatesFileOfTests(t *testing.T) {
	r, g := registrationsOf(t, "py", map[string]string{
		"app.py":               "import os\nfrom flask import Flask, request\nfrom hooks import check\n\napp = Flask(__name__)\napp.before_request(check)\n\n\n@app.get(\"/a\")\ndef a():\n    os.system(request.args[\"c\"])\n    return \"a\"\n",
		"hooks.py":             "def check(req):\n    return True\n",
		"tests/test_server.py": "import os\nfrom flask import Flask, request\nfrom hooks import check\n\ntapp = Flask(__name__)\ntapp.before_request(check)\n\n\n@tapp.get(\"/t\")\ndef t():\n    os.system(request.args[\"c\"])\n    return \"t\"\n",
	})
	if want := []string{"app.py:6 value@hooks.py:1 app same=[/a] sets=object::http[/a],folder:.:http[/a /t]"}; !slices.Equal(renderCandidates(r), want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(renderCandidates(r), "\n"), strings.Join(want, "\n"))
	}
	test := func(file string) bool { return strings.HasPrefix(file, "tests/") }
	if got := rowsWithoutCandidate(r, g, nil); !slices.Equal(got, []string{"tests/test_server.py:6 function@hooks.py:1 same object"}) {
		t.Errorf("rows without a candidate %q, want the one line of the file of tests", got)
	}
	if got := rowsWithoutCandidate(r, g, test); len(got) != 0 {
		t.Errorf("saved rows of the application without a candidate: %q", got)
	}
}

// TestRegistrationCandidatesCoverSavedRows is 06c.8: every row that a scan saves tied by its
// object only, or untied, and that no reader placed, has a candidate, outside the files of
// tests. Run on every fixture of the collection: the three blind fixtures, the two reader
// fixtures and the fixtures of TestRegistrationCandidates.
func TestRegistrationCandidatesCoverSavedRows(t *testing.T) {
	check := func(name, language string, files map[string]string) {
		t.Run(name, func(t *testing.T) {
			r, g := registrationsOf(t, language, files)
			if got := rowsWithoutCandidate(r, g, nil); len(got) != 0 {
				t.Errorf("saved rows without a candidate: %q", got)
			}
		})
	}
	for _, language := range []string{"js", "py", "php"} {
		check("blind "+language, language, copyApplication(t, filepath.Join("testdata", "registrations", "blind", language)))
	}
	for _, reader := range []string{"express", "next"} {
		check("reader "+reader, "js", copyApplication(t, filepath.Join("testdata", "registrations", "readers", reader)))
	}
}

// TestRegistrationCandidatesBlindFixtures pins the candidates of the three blind fixtures of
// 06 (06c.1 and 06c.4 on code that was written before the collector): the set of the object
// with the entries of the objects handed to it, the sets of the other named objects, one
// kind each, and a candidate's own function entry in none of its sets.
func TestRegistrationCandidatesBlindFixtures(t *testing.T) {
	hub := "function@auth.ts:8 function@handlers.ts:15 function@handlers.ts:5 function@handlers.ts:9 function@server.ts:19"
	want := map[string][]string{
		"js": {
			"server.ts:11 value@auth.ts:3 hub same=[" + hub + "] sets=object::function[" + hub + "],named_object:feed:function[function@ops.ts:7],named_object:app:function[function@auth.ts:17],folder:.:function[function@auth.ts:17 function@auth.ts:8 function@handlers.ts:15 function@handlers.ts:5 function@handlers.ts:9 function@ops.ts:7 function@server.ts:19]",
			"server.ts:13 value@ops.ts:3 hub same=[" + hub + "] sets=object::function[" + hub + "],named_object:feed:function[function@ops.ts:7],named_object:app:function[function@auth.ts:17],folder:.:function[function@auth.ts:17 function@auth.ts:8 function@handlers.ts:15 function@handlers.ts:5 function@handlers.ts:9 function@ops.ts:7 function@server.ts:19]",
			"server.ts:14 value@ops.ts:7 feed same=[] sets=named_object:hub:function[" + hub + "],named_object:app:function[function@auth.ts:17],folder:.:function[function@auth.ts:17 function@auth.ts:8 function@handlers.ts:15 function@handlers.ts:5 function@handlers.ts:9 function@server.ts:19]",
			"server.ts:16 value@handlers.ts:5 hub same=[] sets=object::function[function@auth.ts:8 function@handlers.ts:15 function@handlers.ts:9 function@server.ts:19],named_object:feed:function[function@ops.ts:7],named_object:app:function[function@auth.ts:17],folder:.:function[function@auth.ts:17 function@auth.ts:8 function@handlers.ts:15 function@handlers.ts:9 function@ops.ts:7 function@server.ts:19]",
			"server.ts:17 value@auth.ts:8 hub same=[] sets=object::function[function@handlers.ts:15 function@handlers.ts:5 function@handlers.ts:9 function@server.ts:19],named_object:feed:function[function@ops.ts:7],named_object:app:function[function@auth.ts:17],folder:.:function[function@auth.ts:17 function@handlers.ts:15 function@handlers.ts:5 function@handlers.ts:9 function@ops.ts:7 function@server.ts:19]",
			"server.ts:17 value@handlers.ts:9 hub same=[] sets=object::function[function@auth.ts:8 function@handlers.ts:15 function@handlers.ts:5 function@server.ts:19],named_object:feed:function[function@ops.ts:7],named_object:app:function[function@auth.ts:17],folder:.:function[function@auth.ts:17 function@auth.ts:8 function@handlers.ts:15 function@handlers.ts:5 function@ops.ts:7 function@server.ts:19]",
			"server.ts:18 value@handlers.ts:14 hub same=[] sets=object::function[function@auth.ts:8 function@handlers.ts:5 function@handlers.ts:9 function@server.ts:19],named_object:feed:function[function@ops.ts:7],named_object:app:function[function@auth.ts:17],folder:.:function[function@auth.ts:17 function@auth.ts:8 function@handlers.ts:5 function@handlers.ts:9 function@ops.ts:7 function@server.ts:19]",
			"server.ts:19 inline@server.ts:19 hub same=[] sets=object::function[function@auth.ts:8 function@handlers.ts:15 function@handlers.ts:5 function@handlers.ts:9],named_object:feed:function[function@ops.ts:7],named_object:app:function[function@auth.ts:17],folder:.:function[function@auth.ts:17 function@auth.ts:8 function@handlers.ts:15 function@handlers.ts:5 function@handlers.ts:9 function@ops.ts:7]",
			"server.ts:21 value@auth.ts:22 res same=[] sets=named_object:hub:function[" + hub + "],named_object:feed:function[function@ops.ts:7],named_object:app:function[function@auth.ts:17],folder:.:function[function@auth.ts:17 function@auth.ts:8 function@handlers.ts:15 function@handlers.ts:5 function@handlers.ts:9 function@ops.ts:7 function@server.ts:19]",
			"wiring.ts:4 value@auth.ts:17 app same=[] sets=named_object:hub:function[" + hub + "],named_object:feed:function[function@ops.ts:7],folder:.:function[function@auth.ts:8 function@handlers.ts:15 function@handlers.ts:5 function@handlers.ts:9 function@ops.ts:7 function@server.ts:19]",
		},
		"py": {
			"app.py:13 value@auth.py:4 bus same=[/echo /orders /pay /reports function@auth.py:12] sets=object::function[function@auth.py:12],object::http[/echo /orders /pay /reports],named_object:events:function[function@ops.py:8],named_object:app:function[function@auth.py:16],folder:.:function[function@auth.py:12 function@auth.py:16 function@ops.py:8]",
			"app.py:14 text@auth.py:12 bus same=[/echo /orders /pay /reports] sets=object::http[/echo /orders /pay /reports],named_object:events:function[function@ops.py:8],named_object:app:function[function@auth.py:16],folder:.:function[function@auth.py:16 function@ops.py:8]",
			"app.py:15 value@ops.py:4 bus same=[/echo /orders /pay /reports function@auth.py:12] sets=object::function[function@auth.py:12],object::http[/echo /orders /pay /reports],named_object:events:function[function@ops.py:8],named_object:app:function[function@auth.py:16],folder:.:function[function@auth.py:12 function@auth.py:16 function@ops.py:8]",
			"app.py:16 value@ops.py:8 events same=[] sets=named_object:bus:function[function@auth.py:12],named_object:bus:http[/echo /orders /pay /reports],named_object:app:function[function@auth.py:16],folder:.:function[function@auth.py:12 function@auth.py:16]",
			// The object app has no entry of its own: its set holds the entries of bus, which
			// the code hands to it.
			"wiring.py:5 value@auth.py:16 app same=[] sets=object::function[function@auth.py:12],object::http[/echo /orders /pay /reports],named_object:events:function[function@ops.py:8],folder:.:function[function@auth.py:12 function@ops.py:8]",
		},
		"php": {
			"Wiring.php:7 value@Auth.php:22 $app same=[] sets=object::function[function@Auth.php:17 function@Handlers.php:23],object::http[/echo /orders /pay],named_object:$ledger:function[function@Ops.php:12],folder:.:function[function@Auth.php:17 function@Handlers.php:23 function@Ops.php:12]",
			"index.php:18 value@Auth.php:7 $router same=[/echo /orders /pay function@Auth.php:17 function@Handlers.php:23] sets=object::function[function@Auth.php:17 function@Handlers.php:23],object::http[/echo /orders /pay],named_object:$app:function[function@Auth.php:22],named_object:$ledger:function[function@Ops.php:12],folder:.:function[function@Auth.php:17 function@Auth.php:22 function@Handlers.php:23 function@Ops.php:12]",
			"index.php:19 value@Auth.php:17 $router same=[/echo /orders /pay] sets=object::function[function@Handlers.php:23],object::http[/echo /orders /pay],named_object:$app:function[function@Auth.php:22],named_object:$ledger:function[function@Ops.php:12],folder:.:function[function@Auth.php:22 function@Handlers.php:23 function@Ops.php:12]",
			"index.php:20 value@Ops.php:7 $router same=[/echo /orders /pay function@Auth.php:17 function@Handlers.php:23] sets=object::function[function@Auth.php:17 function@Handlers.php:23],object::http[/echo /orders /pay],named_object:$app:function[function@Auth.php:22],named_object:$ledger:function[function@Ops.php:12],folder:.:function[function@Auth.php:17 function@Auth.php:22 function@Handlers.php:23 function@Ops.php:12]",
			"index.php:21 value@Ops.php:12 $ledger same=[] sets=named_object:$app:function[function@Auth.php:22],named_object:$router:function[function@Auth.php:17 function@Handlers.php:23],named_object:$router:http[/echo /orders /pay],folder:.:function[function@Auth.php:17 function@Auth.php:22 function@Handlers.php:23]",
			"index.php:25 value@Handlers.php:20 $router same=[/echo /orders /pay] sets=object::function[function@Auth.php:17],object::http[/echo /orders /pay],named_object:$app:function[function@Auth.php:22],named_object:$ledger:function[function@Ops.php:12],folder:.:function[function@Auth.php:17 function@Auth.php:22 function@Ops.php:12]",
		},
	}
	for _, language := range []string{"js", "py", "php"} {
		t.Run(language, func(t *testing.T) {
			r, _ := registrationsOf(t, language, copyApplication(t, filepath.Join("testdata", "registrations", "blind", language)))
			if got := renderCandidates(r); !slices.Equal(got, want[language]) {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want[language], "\n"))
			}
		})
	}
}

// TestRegistrationCandidatesChangeNoRow is 06c.6 on the fixtures: the rows that a scan
// without the decision model saves are the rows that the positive sign of 06 keeps, with
// the candidates collected or not. A candidate that 06 counted stays a count.
func TestRegistrationCandidatesChangeNoRow(t *testing.T) {
	r, g := registrationsOf(t, "py", map[string]string{
		"desk/__init__.py": "",
		"desk/serve.py":    "from wire import make_server\nfrom desk.audit import Audit\n\nserver = make_server(interceptors=[Audit()])\n",
		"desk/audit.py":    "class Audit:\n    def intercept(self, call, details):\n        return call(details)\n",
	})
	if len(g.Rows) != 0 || g.UntiedWithoutObject != 1 {
		t.Errorf("rows %v, untied_without_object %d: want no row and one count", renderRegistrationRows(r, g), g.UntiedWithoutObject)
	}
	if got := renderCandidates(r); len(got) != 1 {
		t.Errorf("candidates %q, want the one counted line", got)
	}
}

// TestRegistrationCandidatesLeaveOut is 06c.1, the lines that are no candidates: an own
// line of a route (proven, never asked), a line that an existing reader placed (it knows the
// order), a base named in a class header and a function written in a mark (a type thunk).
// Each of the last two is counted by 06 as before.
func TestRegistrationCandidatesLeaveOut(t *testing.T) {
	t.Run("own line and reader", func(t *testing.T) {
		r, g := registrationsOf(t, "js", copyApplication(t, filepath.Join("testdata", "registrations", "readers", "express")))
		placed, own := map[int]bool{}, map[int]bool{}
		for _, row := range g.Rows {
			if row.Placement != nil {
				placed[row.Line.StartLine] = true
			}
			if row.Tie == parse.TieOwnLine {
				own[row.Line.StartLine] = true
			}
		}
		if len(placed) == 0 || len(own) == 0 {
			t.Fatalf("the fixture gives no placed row or no own line: %v", renderRegistrationRows(r, g))
		}
		for _, c := range renderCandidates(r) {
			var line int
			fmt.Sscanf(strings.SplitN(c, ":", 2)[1], "%d", &line)
			if placed[line] || own[line] {
				t.Errorf("candidate %q stands at a placed row or an own line", c)
			}
		}
	})
	// No reader knows the interface of this fixture, so nothing but the collector's own
	// rule keeps the route's own line out.
	t.Run("own line, no reader", func(t *testing.T) {
		r, g := registrationsOf(t, "js", map[string]string{
			"app.js":   "const quill = require('quill');\nconst { exec } = require('child_process');\nconst { check } = require('./hooks');\nconst app = quill();\napp.get('/a', check, (req, res) => { exec(req.query.a); });\n",
			"hooks.js": "function check(req, res, next) { next(); }\nmodule.exports = { check };\n",
		})
		if want := []string{"app.js:5 function@hooks.js:1 app own line [/a]"}; !slices.Equal(renderRegistrationRows(r, g), want) {
			t.Fatalf("rows %q, want %q", renderRegistrationRows(r, g), want)
		}
		if g.Rows[0].Placement != nil {
			t.Fatalf("a reader placed the row")
		}
		if got := renderCandidates(r); len(got) != 0 {
			t.Errorf("candidates %q, want none: an own line is proven and never asked", got)
		}
	})
	t.Run("base and type thunk", func(t *testing.T) {
		r, g := registrationsOf(t, "js", map[string]string{
			"desk.ts": `import { Field } from 'quill';
import { Base } from './base';
import { Item } from './item';

export class Desk extends Base {
  @Field(() => Item)
  item: any;
}
`,
			"base.ts": "export class Base {}\n",
			"item.ts": "export class Item {}\n",
		})
		if got := renderCandidates(r); len(got) != 0 {
			t.Errorf("candidates %q, want none", got)
		}
		if g.UntiedWithoutObject != 2 {
			t.Errorf("untied_without_object %d, want the base and the thunk counted", g.UntiedWithoutObject)
		}
	})
}

// rowsWithoutCandidate gives the rows of a collection that the judged phase would ask
// about (tied by their object only, or untied; no reader placed them) and that have no
// candidate, outside the files that test names as files of tests.
func rowsWithoutCandidate(r *analysis.AnalysisReport, g parse.Registrations, test func(file string) bool) []string {
	type key struct{ line, definition analysis.Span }
	have := map[key]bool{}
	if r.Registered != nil {
		for _, c := range r.Registered.Candidates {
			have[key{c.Site.Span, c.Definition.Span}] = true
		}
	}
	out := []string{}
	for _, row := range g.Rows {
		if row.Definition == nil || row.Placement != nil || row.Tie != parse.TieSameObject && row.Tie != parse.TieNone {
			continue
		}
		if test != nil && test(row.Line.File) || have[key{row.Line, *row.Definition}] {
			continue
		}
		out = append(out, fmt.Sprintf("%s:%d %s@%s:%d %s", row.Line.File, row.Line.StartLine, row.DefinitionKind, row.Definition.File, row.Definition.StartLine, row.Tie))
	}
	return out
}
