package judge

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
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
