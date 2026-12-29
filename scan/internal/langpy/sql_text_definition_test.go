package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// definitionApp is a program whose one handler ends with the statement.
func definitionApp(imports, statement string) string {
	return "from flask import Flask, request\nimport crates\n" + imports + "app = Flask(__name__)\n\n@app.get('/crates')\ndef listing():\n    label = request.args.get('label')\n" + statement
}

// TestPythonSQLTextShowsAFollowedDefinition: the definition of a name in the SQL text is in
// the source of the record, whether its value is literal text or not, in a statement and in
// SQL that is known by the name of the call. What the definition reads in its own file is
// shown too. Synthetic.
func TestPythonSQLTextShowsAFollowedDefinition(t *testing.T) {
	const (
		plus   = "    return crates.find(\"SELECT id FROM crates WHERE label = '\" + label + \"' ORDER BY id \" + %s)\n"
		raw    = "    return crates.raw(%s + label)\n"
		clause = "    return crates.extra(where=[\"label = '\" + label + \"' \" + %s])\n"
		// The value passes through a call, which is read again when the clause is recorded.
		called = "    return crates.extra(where=[\"label = '\" + str(label) + \"' \" + %s])\n"
	)
	const direct, member = "from rules import SUFFIX\n", "from rules import Rules\n"
	const conditional = "SUFFIX = 'DESC' if os.name == FLAVOUR else 'ASC'"
	for _, c := range []struct{ name, imports, statement, use, definition string }{
		{"conditional", direct, plus, "SUFFIX", conditional},
		{"computed", direct, plus, "SUFFIX", "SUFFIX = os.environ.get(FLAVOUR, 'ASC')"},
		{"conditional member of a class", member, plus, "Rules.SUFFIX", "class Rules:\n    " + conditional},
		{"conditional, reached through its module", "import rules\n", plus, "rules.SUFFIX", conditional},
		{"literal in a call named raw", direct, raw, "SUFFIX", "SUFFIX = 'label = '"},
		{"conditional in a call named raw", direct, raw, "SUFFIX", conditional},
		{"literal in a clause", direct, clause, "SUFFIX", "SUFFIX = 'OR shared = 1'"},
		{"conditional in a clause", direct, clause, "SUFFIX", conditional},
		{"literal in a clause with a call", direct, called, "SUFFIX", "SUFFIX = 'OR shared = 1'"},
		{"conditional in a clause with a call", direct, called, "SUFFIX", conditional},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, shown := relevantRecord(t, map[string]string{
				"main.py":  definitionApp(c.imports, fmt.Sprintf(c.statement, c.use)),
				"rules.py": padded("import os\nFLAVOUR = 'posix'\nUNUSED = 'another value'\n" + c.definition + "\n"),
			})
			want := []string{c.definition}
			if strings.Contains(c.definition, "FLAVOUR") {
				want = append(want, "FLAVOUR = 'posix'")
			}
			checkShown(t, shown["rules.py"], want, []string{"another value", "def padding_0"})
		})
	}
}

// TestPythonSQLTextShowsNoOtherDefinition: a name of a package that the project does not
// hold, and a parameter or a local that hides an import, bring no file. In a call known by
// its name only the argument that holds the SQL brings its definitions. Synthetic.
func TestPythonSQLTextShowsNoOtherDefinition(t *testing.T) {
	const query = "\"SELECT id FROM crates WHERE label = '\" + label + \"' ORDER BY id \" + SUFFIX)\n"
	const direct = "from rules import SUFFIX\n"
	for _, c := range []struct{ name, main string }{
		{"package outside the project", definitionApp("from vendor_rules import SUFFIX\n", "    return crates.find("+query)},
		{"parameter", strings.Replace(definitionApp(direct, "    return crates.find("+query), "def listing():", "def listing(SUFFIX='ASC'):", 1)},
		{"local", definitionApp(direct, "    SUFFIX = 'ASC'\n    return crates.find("+query)},
		{"argument that is not the SQL", definitionApp(direct, "    return crates.extra(tables=[SUFFIX + label], where=[\"label = '\" + label + \"'\"])\n")},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, shown := relevantRecord(t, map[string]string{"main.py": c.main, "rules.py": "import os\nSUFFIX = 'one' if os.name == 'nt' else 'two'\n"})
			if len(shown) != 1 || shown["main.py"] == "" {
				t.Errorf("shown: %v", shown)
			}
		})
	}
}

// TestPythonSQLTextDefinitionsAfterChecks: a file that only defines a name of the SQL text
// is served after the file that checks the request, so a large one takes no place from the
// checks. The record says that it was cut. Synthetic.
func TestPythonSQLTextDefinitionsAfterChecks(t *testing.T) {
	const checks = 12
	view := "from flask import request\nimport crates\nfrom a_rules import SUFFIX\n\ndef listing():\n    label = request.args.get('label')\n    return crates.find(\"SELECT id FROM crates WHERE label = '\" + label + \"' ORDER BY id \" + SUFFIX)\n"
	site := "from flask import Flask, abort, request\nfrom listing import listing\napp = Flask(__name__)\napp.add_url_rule('/crates', view_func=listing)\n"
	for i := range checks {
		site += fmt.Sprintf("\n@app.before_request\ndef check_%d():\n    if request.headers.get('x-part-%d') is None:\n        abort(%d)\n", i, i, 400+i)
	}
	loaded := ""
	for i := range 300 {
		loaded += fmt.Sprintf("print('the rule %d is a line that runs when the file is loaded')\n", i)
	}
	for name, definition := range map[string]string{"literal": "SUFFIX = 'DESC'\n", "conditional": "import os\nSUFFIX = 'DESC' if os.name == 'nt' else 'ASC'\n"} {
		t.Run(name, func(t *testing.T) {
			u, shown := relevantRecord(t, map[string]string{"listing.py": view, "a_rules.py": definition + loaded, "z_site.py": site})
			for i := range checks {
				checkShown(t, shown["z_site.py"], []string{fmt.Sprintf("abort(%d)", 400+i)}, nil)
			}
			checkShown(t, shown["a_rules.py"], []string{"SUFFIX = 'DESC'"}, nil)
			if got := notWhole(u); !slices.Equal(got, []string{"a_rules.py"}) {
				t.Errorf("stated for %v", got)
			}
		})
	}
}

// TestPythonSQLTextDefinitionChangesNoReading: a definition that is shown adds source only.
// The reading of the text is what it is when the project does not hold the file. Synthetic.
func TestPythonSQLTextDefinitionChangesNoReading(t *testing.T) {
	main := definitionApp("from rules import SUFFIX\n", "    return crates.find(\"SELECT id FROM crates WHERE label = '\" + label + \"' ORDER BY id \" + SUFFIX)\n")
	with := sqlTextSingle(t, map[string]string{"main.py": main, "rules.py": "import os\nSUFFIX = 'DESC' if os.name == 'nt' else 'ASC'\n"})
	without := sqlTextSingle(t, map[string]string{"main.py": main})
	reading := func(u analysis.CandidateUse) string {
		return fmt.Sprintf("%v\n%v\n%v", u.Completeness.Evidence[parse.SQLTextPlacementKind], sqlTextSlots(u), u.Completeness.Blockers)
	}
	if reading(with) != reading(without) {
		t.Errorf("%s\nwithout the file\n%s", reading(with), reading(without))
	}
}
