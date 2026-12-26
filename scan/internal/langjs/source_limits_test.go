package langjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestRelevantSourceFallback: a file that is one large statement has no selection.
// The operation keeps the lines around it, with comments blanked, and the record
// says that the file was not sent whole.
func TestRelevantSourceFallback(t *testing.T) {
	pad := strings.Repeat("  console.log('a line to make this statement larger than the limit')\n", 300)
	const route = "  // note one\n  app.get('/x', (req, res) => {\n    // note two\n    db.run(\"SELECT * FROM items WHERE name = '\" + req.query.n + \"'\")\n  })\n"
	for name, routes := range map[string]string{
		"function": "module.exports = function (app) {\n" + pad + route + pad + "}",
		"class":    "class Routes {\n  other() {\n" + pad + "  }\n  static mount(app) {\n" + route + "  }\n}\nmodule.exports = Routes.mount",
	} {
		t.Run(name, func(t *testing.T) {
			relevantLanguages(t, func(t *testing.T, ext string) {
				files := map[string]string{"routes." + ext: routes,
					"server." + ext: "const express = require('express')\nconst app = express()\nrequire('./routes')(app)"}
				uses := sqlTextAnalyze(t, files)
				if len(uses) != 1 {
					t.Fatalf("%d records, want 1", len(uses))
				}
				u := uses[0]
				shown := relevantShown(t, u, files)
				want, _ := parse.SQLTextExcerptEvidence([]byte(routes), u.Sink.Span)
				if len(want.Text) >= len(routes) || !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
					return e.Kind == want.Kind && e.Span.File == want.Span.File && e.Span.StartByte <= want.Span.StartByte && e.Span.EndByte >= want.Span.EndByte
				}) {
					t.Errorf("no window %+v", want.Span)
				}
				checkShown(t, shown["routes"], []string{"a line to make", "db.run("}, []string{"note one", "note two"})
				if got := notWhole(u); !slices.Equal(got, []string{"routes." + ext}) {
					t.Errorf("stated for %v", got)
				}
			})
		})
	}
}

// TestSourceLimit: a file whose slice is too large loses the last of the other entries
// that the request can reach. The record says that it was cut.
func TestSourceLimit(t *testing.T) {
	relevantLanguages(t, func(t *testing.T, ext string) {
		app := relevantApp
		for i := range 9 {
			app += fmt.Sprintf("\napp.get('/:n%d', (req, res) => {\n  // a note\n  res.send('%s')\n})", i, strings.Repeat("x", 2000))
		}
		files := relevantFiles(ext, app, "const { createPool } = require('mysql')\nconst db = createPool({ host: 'localhost' })\nfunction read(value)  {\n"+relevantQuery+"module.exports = { read }")
		u, shown := relevantRecord(t, files)
		checkShown(t, shown["app"], []string{"  read(req.query.n)\n  res.end()", "app.get('/:n0', (req, res) => {\n"}, []string{"'/:n8'", "a note"})
		checkNamed(t, shown["app"], "GET /:n8")
		if got := notWhole(u); !slices.Equal(got, []string{"app." + ext}) {
			t.Errorf("stated for %v", got)
		}
	})
}

// TestRelevantSourceKeepsTheBodyOfAHook: when the limit cuts the file, what a middleware
// reads goes after the statements that follow the middleware. Synthetic.
func TestRelevantSourceKeepsTheBodyOfAHook(t *testing.T) {
	const digits = "function digits(req, res, next) {\n  req.query.id = clean(req.query.id)\n  next()\n}\nfunction clean(value) {\n  return String(Number(value))\n}"
	for _, hook := range []string{"app.use(digits)", "app.param('id', digits)"} {
		app := "const express = require('express')\nconst { createPool } = require('mysql')\nconst log = require('./log')\nconst app = express()\nconst db = createPool({ host: 'localhost' })\n" + digits + "\n" + hook + "\n"
		for i := range 300 {
			app += fmt.Sprintf("log.info('the value %d is a line that runs when the file is loaded')\n", i)
		}
		app += "app.get('/x', (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})"
		relevantLanguages(t, func(t *testing.T, ext string) {
			_, shown := relevantRecord(t, relevantFiles(ext, app, ""))
			checkShown(t, shown["app"], []string{digits, hook, "'the value 0 is"}, []string{"'the value 299 is"})
		})
	}
}

// TestRelevantSourceOfALateCheck pins a known limit: about 16,000 bytes of other code that
// runs before a check are enough to cut its body, at file level and in an opened function.
// The check is named, and the record has the gap. Synthetic.
func TestRelevantSourceOfALateCheck(t *testing.T) {
	const digits = "function digits(req, res, next) {\n  req.query.id = String(Number(req.query.id))\n  next()\n}\n"
	const head = "const joi = require('joi')\nconst ctrl = require('./ctrl')\n" + digits
	for name, form := range map[string][2]string{
		"file level":  {head + "const app = require('express')()\n", "app.param('id', digits)\napp.get('/x/:id', ctrl.read)\n"},
		"in function": {head + "module.exports = function (app) {\n", "app.param('id', digits)\napp.get('/x/:id', ctrl.read)\n}\n"},
	} {
		for n, kept := range map[int]bool{17: true, 20: false} {
			t.Run(fmt.Sprintf("%s-%d", name, n), func(t *testing.T) {
				relevantLanguages(t, func(t *testing.T, ext string) {
					other := ""
					for i := range n {
						other += fmt.Sprintf("const s%d = joi.object('%s')\n", i, strings.Repeat("x", 770))
					}
					u, shown := relevantRecord(t, map[string]string{"ctrl." + ext: registeredQuery, "routes." + ext: form[0] + other + form[1]})
					if strings.Contains(shown["routes"], digits) != kept || len(notWhole(u)) == 0 != kept {
						t.Errorf("the body of the check is not shown %v; cut: %v", kept, notWhole(u))
					}
					if !kept {
						checkNamed(t, shown["routes"], "digits")
					}
				})
			})
		}
	}
}
