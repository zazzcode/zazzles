package judge

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// definitionRecords scans the files and returns their SQL text records.
func definitionRecords(t *testing.T, files map[string]string) (uses []analysis.CandidateUse) {
	t.Helper()
	report, err := pipeline.Analyze(writeFixture(t, files), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, use := range report.Uses {
		if sqlTextOperation(use) {
			uses = append(uses, use)
		}
	}
	return uses
}

// definitionRequest returns the one SQL text record of the files, with the input of its
// request and the source in it, by file.
func definitionRequest(t *testing.T, files map[string]string) (analysis.CandidateUse, map[string]json.RawMessage, map[string]string) {
	t.Helper()
	uses := definitionRecords(t, files)
	if len(uses) != 1 {
		t.Fatalf("%d SQL text records, want 1", len(uses))
	}
	_, _, input := sqlTextBuild(t, "openai", uses[0])
	var excerpts []sqlTextExcerpt
	if err := json.Unmarshal(input["source"], &excerpts); err != nil {
		t.Fatal(err)
	}
	source := map[string]string{}
	for _, e := range excerpts {
		source[e.File] += e.Text + "\n"
	}
	return uses[0], input, source
}

// TestSQLTextRequestKeepsChecksBesideDefinitions: the request has the definition of a name
// in the SQL text whose value the scanner cannot read, and a large file of definitions takes
// no place from the checks of the application, in each language that slices its files. Synthetic.
func TestSQLTextRequestKeepsChecksBesideDefinitions(t *testing.T) {
	const checks = 12
	repeat := func(n int, form string) string {
		var b strings.Builder
		for i := range n {
			fmt.Fprintf(&b, form, i)
		}
		return b.String()
	}
	const jsView = "const crates = require('crates');\nconst { SUFFIX } = require('./a_rules');\nfunction listing(req, res) {\n  crates.find(\"SELECT id FROM crates WHERE label = '\" + req.query.label + \"' ORDER BY id \" + SUFFIX);\n  res.send('ok');\n}\nmodule.exports = { listing };\n"
	const jsRules = "const SUFFIX = process.platform === 'win32' ? 'DESC' : 'ASC';\nmodule.exports = { SUFFIX };\n"
	jsSite := "const express = require('express');\nconst { listing } = require('./listing');\nconst app = express();\n" +
		repeat(checks, "app.use((req, res, next) => {\n  if (!req.headers['x-part']) return res.sendStatus(4%02d);\n  next();\n});\n") + "app.get('/crates', listing);\n"
	jsLoaded := repeat(300, "console.log('the rule %d is a line that runs when the file is loaded');\n")
	for _, c := range []struct{ name, view, rules, site, extension, check, definition string }{
		{"python", "from flask import request\nimport crates\nfrom a_rules import SUFFIX\n\ndef listing():\n    return crates.find(\"SELECT id FROM crates WHERE label = '\" + request.args.get('label') + \"' ORDER BY id \" + SUFFIX)\n",
			"import os\nSUFFIX = 'DESC' if os.name == 'nt' else 'ASC'\n" + repeat(300, "print('the rule %d is a line that runs when the file is loaded')\n"),
			"from flask import Flask, abort, request\nfrom listing import listing\napp = Flask(__name__)\napp.add_url_rule('/crates', view_func=listing)\n" +
				repeat(checks, "\n@app.before_request\ndef check_%[1]d():\n    if request.headers.get('x-part') is None:\n        abort(4%02[1]d)\n"),
			".py", "abort(4%02d)", "SUFFIX = 'DESC' if os.name == 'nt' else 'ASC'"},
		{"javascript", jsView, jsRules + jsLoaded, jsSite, ".js", "sendStatus(4%02d)", "SUFFIX = process.platform"},
		{"typescript", jsView, jsRules + jsLoaded, jsSite, ".ts", "sendStatus(4%02d)", "SUFFIX = process.platform"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, _, source := definitionRequest(t, map[string]string{"listing" + c.extension: c.view, "a_rules" + c.extension: c.rules, "z_site" + c.extension: c.site})
			for i := range checks {
				if check := fmt.Sprintf(c.check, i); !strings.Contains(source["z_site"+c.extension], check) {
					t.Errorf("%s is not in the request", check)
				}
			}
			if !strings.Contains(source["a_rules"+c.extension], c.definition) {
				t.Errorf("the definition is not in the request:\n%s", source["a_rules"+c.extension])
			}
		})
	}
}

// TestSQLTextRequestShowsACalledMethod: the request has the static method that the SQL text
// calls in another file, whatever it returns, in Python as in PHP. Synthetic.
func TestSQLTextRequestShowsACalledMethod(t *testing.T) {
	for _, c := range []struct {
		name, extension, main, rules string
		returns                      map[string]string
	}{
		{"python", ".py", "from flask import Flask, request\nimport crates\nfrom rules import Terms\napp = Flask(__name__)\n\n@app.get('/crates')\ndef listing():\n    return crates.find(\"SELECT id FROM crates WHERE label = '\" + request.args.get('label') + \"' \" + Terms.order())\n",
			"import os\n\nclass Terms:\n    @staticmethod\n    def order():\n        %s\n", map[string]string{
				"literal":     "return 'OR shared = 1'",
				"conditional": "return 'OR shared = 1' if os.name == 'nt' else 'OR shared = 2'",
				"computed":    "return os.environ.get('OR shared = 1')",
				"two returns": "if os.name == 'nt':\n            return 'OR shared = 1'\n        return 'OR shared = 2'",
			}},
		{"php", ".php", "<?php\nrequire 'rules.php';\n$label = $_GET['label'];\n$crates->find(\"SELECT id FROM crates WHERE label = '\" . $label . \"' \" . Terms::order());\n",
			"<?php\nclass Terms {\n    static function order() {\n        %s\n    }\n}\n", map[string]string{
				"literal":     "return 'OR shared = 1';",
				"conditional": "return PHP_OS === 'WINNT' ? 'OR shared = 1' : 'OR shared = 2';",
				"computed":    "return getenv('OR shared = 1');",
				"two returns": "if (PHP_OS === 'WINNT') { return 'OR shared = 1'; }\n        return 'OR shared = 2';",
			}},
	} {
		for name, returns := range c.returns {
			t.Run(c.name+", "+name, func(t *testing.T) {
				_, _, source := definitionRequest(t, map[string]string{"main" + c.extension: c.main, "rules" + c.extension: fmt.Sprintf(c.rules, returns)})
				if !strings.Contains(source["rules"+c.extension], returns) {
					t.Errorf("the method is not in the request: %v", source)
				}
			})
		}
	}
}

// TestSQLTextRequestKeepsWhatTheHandlerReads: the file of the call does not fit its size limit.
// A large definition of a name in the SQL text, in that file, does not take the place of the
// allowlist and the two checks that the handler reads, and does not make the request too
// large. Also when another file leads back to the definition, and in SQL that is known by the
// name of the call. A handler that is a method of the class that holds the definition is sent
// without the three. Synthetic.
func TestSQLTextRequestKeepsWhatTheHandlerReads(t *testing.T) {
	lines := func(indent, form string, size int) string {
		var b strings.Builder
		for i := 0; b.Len() < size; i++ {
			fmt.Fprintf(&b, indent+form+"\n", i)
		}
		return b.String()
	}
	const start = "import os\nfrom functools import wraps\nfrom flask import Flask, abort, request, session\nimport kilns\n%sapp = Flask(__name__)\nGLAZES = ('ash', 'celadon', 'tenmoku')\n\n" +
		"def members_only(view):\n    @wraps(view)\n    def inner(*args):\n        if 'member' not in session:\n            abort(401)\n        return view(*args)\n    return inner\n\n" +
		"def short_only(view):\n    @wraps(view)\n    def inner(*args):\n        if len(request.args.get('glaze', '')) > 40:\n            abort(413)\n        return view(*args)\n    return inner\n\n"
	const view = "\n@app.get('/firings')\n@members_only\n@short_only\ndef firings():\n    glaze = request.args.get('glaze', '')\n    if glaze not in GLAZES:\n        abort(422)\n%s" +
		"    return kilns."
	const handler = view + "find(\"SELECT id FROM firings WHERE glaze = '\" + glaze + \"' ORDER BY id \" + %s)\n"
	const method = "\n    @members_only\n    @short_only\n    def get(self):\n        glaze = request.args.get('glaze', '')\n        if glaze not in GLAZES:\n            abort(422)\n" +
		"        return kilns.find(\"SELECT id FROM firings WHERE glaze = '\" + glaze + \"' ORDER BY id \" + self.ORDER)\n\napp.add_url_rule('/firings', view_func=Sorting.as_view('firings'))\n"
	unread := lines("", "def unread_%d():\n    return 'a function that nothing here reads'\n", 9000)
	step := func(size int) string { return lines("    ", "print('step %d of the listing')", size) }
	classWith := func(size int, member string) string {
		return "class Sorting:\n    def other(self):\n" + lines("        ", "print('line %d of the class')", size) + "\n    " + member + "\n"
	}
	class := func(size int) string {
		return classWith(size, "@staticmethod\n    def tail():\n        return 'DESC' if os.name == 'nt' else 'ASC'")
	}
	function := func(size int) string {
		return "def tail():\n" + lines("    ", "print('line %d of the function')", size) + "    return 'DESC' if os.name == 'nt' else 'ASC'\n"
	}
	table := func(name string, size int) string {
		return name + " = {\n" + lines("        ", "'key %d': 'a value of the table',", size) + "    }.get(os.name)\n"
	}
	type program struct {
		name, imports, definition, handler, rules string
		sizeOnly                                  bool
	}
	programs := []program{
		{"class of 4 KB, long handler", "", class(4000), fmt.Sprintf(handler, step(12500), "Sorting.tail()"), "", false},
		{"class of 20 KB", "", class(20000), fmt.Sprintf(handler, "", "Sorting.tail()"), "", false},
		{"table of 10 KB", "", table("TAIL", 10000), fmt.Sprintf(handler, step(7000), "TAIL"), "", false},
		{"literal text of 10 KB", "", "TAIL = (\n" + lines("    ", "'id + %d, '", 10000) + "    'id')\n", fmt.Sprintf(handler, step(7000), "TAIL"), "", false},
		{"list of 10 KB", "", "TAIL = [\n" + lines("    ", "'id + %d',", 10000) + "]\n", fmt.Sprintf(handler, step(7000), "', '.join(TAIL)"), "", false},
		{"table of 58 KB", "", table("TAIL", 58000), fmt.Sprintf(handler, "", "TAIL"), "", false},
		{"class attribute of 10 KB", "", "class Sorting:\n    " + table("ORDER", 10000), fmt.Sprintf(handler, step(7000), "Sorting.ORDER"), "", false},
		{"class attribute of 58 KB", "", "class Sorting:\n    " + table("ORDER", 58000), fmt.Sprintf(handler, "", "Sorting.ORDER"), "", false},
		{"function of 20 KB behind a constant of another file", "from rules import TAIL\n", function(20000), fmt.Sprintf(handler, "", "TAIL"), "from main import tail\nTAIL = tail()\n", false},
		{"table of 10 KB behind a constant of another file", "from rules import TAIL\n", table("BASE", 10000), fmt.Sprintf(handler, step(7000), "TAIL"), "from main import BASE\nTAIL = BASE\n", false},
		{"table of 58 KB behind a constant of another file", "from rules import TAIL\n", table("BASE", 58000), fmt.Sprintf(handler, "", "TAIL"), "from main import BASE\nTAIL = BASE\n", false},
		{"class attribute of 10 KB behind a constant of another file", "from rules import TAIL\n", "class Sorting:\n    " + table("ORDER", 10000), fmt.Sprintf(handler, step(7000), "TAIL"), "from main import Sorting\nTAIL = Sorting.ORDER\n", false},
		{"attribute of 58 KB of the class of the handler", "from flask.views import MethodView\n", "class Sorting(MethodView):\n    " + table("ORDER", 58000), method, "", true},
	}
	const literal = "@staticmethod\n    def tail():\n        return 'glaze = '"
	text := func(name string, size int) string {
		return name + " = (\n" + lines("        ", "'glaze <> %d and '", size) + "        'glaze = ')\n"
	}
	for form, handler := range map[string]string{
		"raw":   view + "raw(%s + glaze)\n",
		"where": view + "extra(where=[\"glaze = '\" + glaze + \"' and \" + %s])\n",
	} {
		programs = append(programs,
			program{form + ", line of text in a class of 20 KB", "", classWith(20000, "ORDER = 'glaze = '"), fmt.Sprintf(handler, "", "Sorting.ORDER"), "", false},
			program{form + ", literal return in a class of 20 KB", "", classWith(20000, literal), fmt.Sprintf(handler, "", "Sorting.tail()"), "", false},
			program{form + ", literal return in a class of 4 KB, long handler", "", classWith(4000, literal), fmt.Sprintf(handler, step(12500), "Sorting.tail()"), "", false},
			program{form + ", text attribute of 10 KB", "", "class Sorting:\n    " + text("ORDER", 10000), fmt.Sprintf(handler, step(7000), "Sorting.ORDER"), "", false},
			program{form + ", text attribute of 58 KB", "", "class Sorting:\n    " + text("ORDER", 58000), fmt.Sprintf(handler, "", "Sorting.ORDER"), "", false},
			program{form + ", text of 10 KB behind a constant of another file", "from rules import TAIL\n", text("BASE", 10000), fmt.Sprintf(handler, step(7000), "TAIL"), "from main import BASE\nTAIL = BASE\n", false},
		)
	}
	for _, c := range programs {
		t.Run(c.name, func(t *testing.T) {
			main := fmt.Sprintf(start, c.imports) + unread + c.definition + c.handler
			if len(main) <= parse.SQLTextExcerptWholeFileLimit {
				t.Fatalf("the file of the call has %d bytes and fits", len(main))
			}
			files := map[string]string{"main.py": main}
			if c.rules != "" {
				files["rules.py"] = c.rules
			}
			use, _, source := definitionRequest(t, files)
			for _, want := range []string{"GLAZES = (", "abort(401)", "abort(413)", "abort(422)"} {
				if !c.sizeOnly && !strings.Contains(source["main.py"], want) {
					t.Errorf("%s is not in the request", want)
				}
			}
			client, err := New("openai", "fixture-model", "offline-no-key")
			if err != nil {
				t.Fatal(err)
			}
			payload, omitted, err := client.budgetedPayload(use)
			if err != nil || len(payload) > requestLimit || len(omitted) != 0 {
				t.Errorf("request of %d bytes, %d items left out, %v", len(payload), len(omitted), err)
			}
		})
	}
}

// TestSQLTextRequestOfTwinsWithADefinition: two programs differ only in how the request value
// reaches the query, in the text or bound. Both read an imported conditional value in the text.
// Each request has its definition, and the record says which way the value goes. A clause with
// no request value in its text is no record. Synthetic.
func TestSQLTextRequestOfTwinsWithADefinition(t *testing.T) {
	const head = "from flask import Flask, request\nimport crates\nfrom rules import SUFFIX\napp = Flask(__name__)\n\n@app.get('/crates')\ndef listing():\n    label = request.args.get('label')\n"
	const definition = "SUFFIX = 'OR shared = 1' if os.name == 'nt' else 'OR shared = 2'"
	files := func(statement string) map[string]string {
		return map[string]string{"main.py": head + statement, "rules.py": "import os\n" + definition + "\n"}
	}
	for _, c := range []struct{ name, statement, slot string }{
		{"joined, in the text", "    return crates.find(\"SELECT id FROM crates WHERE label = '\" + label + \"' \" + SUFFIX)\n", "sql_text"},
		{"joined, bound", "    return crates.find(\"SELECT id FROM crates WHERE label = %s \" + SUFFIX, [label])\n", "sql_parameters"},
		{"clause, in the text", "    return crates.extra(where=[\"label = '\" + label + \"' \" + SUFFIX])\n", "sql_text"},
	} {
		t.Run(c.name, func(t *testing.T) {
			use, input, source := definitionRequest(t, files(c.statement))
			for _, d := range use.Dependencies {
				if d.SinkSlot != c.slot {
					t.Errorf("slot %s", d.SinkSlot)
				}
			}
			if !strings.Contains(source["rules.py"], definition) {
				t.Errorf("the definition is not in the request: %v", source)
			}
			if got := string(input["request_values"]); got != `["request.args.get('label')"]` {
				t.Errorf("request_values %s", got)
			}
		})
	}
	if uses := definitionRecords(t, files("    return crates.extra(where=[\"label = %s \" + SUFFIX], params=[label])\n")); len(uses) != 0 {
		t.Errorf("%d records of a clause with a bound value", len(uses))
	}
}
