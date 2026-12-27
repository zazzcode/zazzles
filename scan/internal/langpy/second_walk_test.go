package langpy

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// newlyRead is code around a handler whose branches the first walk leaves out.
const newlyRead = `import html
import os
from flask import Flask, request
from jinja2 import Environment, FileSystemLoader
site = Flask(__name__)
pages = Environment(loader=FileSystemLoader('pages'))
KINDS = {'1': 'full', '2': 'short'}
kept = {}
def keep(v):
    if v:
        print(v)
    return len(v)
def named(*, v):
    if v:
        print(v)
def run(v):
    if not v:
        return 1
    return os.system(v)
class Report:
    def row(self, v):
        if v:
            print(v)
    def rows(self, v):
        self.row(v)
        self.row(v)
        self.row(v)
    def pick(self, v):
        kind = KINDS[v]
        if kind == 'full':
            print(v)
    def choose(self, v):
        kind = KINDS[v]
        if kind == 'full':
            os.system(v)
    def publish(self, v):
        if v:
            os.system(v)
`

// Code that is read now takes no call of a limit from the code that was read before, whatever
// kind of call it has and wherever it stands.
func TestNewlyReadCodeTakesNoCallOfALimit(t *testing.T) {
	lines := func(n int, line string) string { return strings.Repeat(line+"\n", n) }
	branch, early := "kind = KINDS[w]\nif kind == 'full':\n", "    kind = KINDS[v]\n    if kind != 'full':\n        return\n"
	for _, c := range []struct{ name, before, lines, last string }{
		{"branch", "", branch + lines(30, "    keep(w)"), "run(w)"},
		{"alternative", "", "kind = KINDS[w]\nif kind != 'full':\n    pass\nelse:\n" + lines(30, "    keep(w)"), "run(w)"},
		{"after a return", "def part(v):\n" + early + lines(30, "    keep(v)"), "part(w)", "run(w)"},
		{"after a return in a nested branch", "def part(v):\n    if v:\n        kind = KINDS[v]\n        if kind != 'full':\n            return\n    else:\n        return\n" + lines(30, "    keep(v)"), "part(w)", "run(w)"},
		{"after a return in a try", "def part(v):\n    try:\n        kind = KINDS[v]\n        if kind != 'full':\n            return\n    except KeyError:\n        return\n" + lines(30, "    keep(v)"), "part(w)", "run(w)"},
		{"flag of a loop", "", "full = False\nfor q in w:\n    if q == 'f':\n        full = True\nif full:\n" + lines(30, "    keep(w)"), "run(w)"},
		{"else of a loop", "", "for q in w:\n    pass\nelse:\n" + lines(30, "    keep(w)"), "run(w)"},
		{"except of a group", "", "try:\n    keep(w)\nexcept* ValueError:\n" + lines(30, "    keep(w)"), "run(w)"},
		{"more calls than any limit", "", branch + lines(300, "    keep(w)"), "run(w)"},
		{"before a long chain", "", branch + lines(97, "    keep(w)") + "if w == 'a':\n    pass\n" + strings.Repeat("elif w == 'b':\n    keep(w)\n", 12), "run(w)"},
		{"methods", "", branch + lines(30, "    Report().row(w)"), "Report().publish(w)"},
		{"methods that call methods", "", branch + lines(8, "    Report().rows(w)"), "Report().publish(w)"},
		{"functions with a bare star", "", branch + lines(30, "    named(v=w)"), "Report().publish(w)"},
		{"methods that hold the branch", "", lines(20, "Report().pick(w)"), "Report().publish(w)"},
		{"method in a branch before others", "", branch + "    Report().publish(w)\n" + lines(24, "Report().row(w)"), "keep(w)"},
		{"method that holds the only branch", "", "Report().choose(w)", "keep(w)"},
		{"keys", "", lines(30, "kept[keep(w)] = 1"), "run(w)"},
		{"behind a star", "", lines(30, "y = [*keep(w)]"), "run(w)"},
		{"in parentheses", "", lines(30, "(keep)(w)"), "run(w)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			body := "    " + strings.ReplaceAll(strings.TrimRight(c.lines, "\n")+"\n"+c.last, "\n", "\n    ")
			got, _ := routeCommands(t, map[string]string{"main.py": newlyRead + c.before + "@site.get('/x')\ndef view():\n    w = request.args['w']\n" + body + "\n    return 'x'\n"})
			if got != "request.args" {
				t.Errorf("a command gets %s", got)
			}
		})
	}
}

// An added record stands beside the old ones: it takes no page from them, and it is there when
// a branch gives a further value.
func TestAddedRecordsStandBesideTheOld(t *testing.T) {
	for _, c := range []struct {
		name, lines string
		old, added  int
	}{
		{"a page that a branch escapes", "body = pages.get_template('list.html').render(q=w)\nif kind == 'full':\n    return '<pre>' + html.escape(body) + '</pre>'\nshow(body)\nreturn 'x'", 1, 1},
		{"a branch without the check", "q = html.escape(w)\nif kind == 'full':\n    q = w\nreturn '<p>' + q + '</p>'", 1, 1},
		{"a branch with the same value", "q = '<p>' + w\nif kind == 'full':\n    print(q)\nreturn q", 1, 0},
		{"a call behind a star", "y = [*os.popen(w)]\nreturn 'x'", 0, 1},
		{"a command in a branch", "c = 'ls ' + str(int(w))\nif kind == 'full':\n    c = 'ls ' + w\nos.system(c)", 1, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, r := methodRecords(t, map[string]string{"pages/list.html": "<p>{{ q }}</p>", "main.py": newlyRead + "@site.get('/x')\ndef view():\n    w = request.args['w']\n    kind = KINDS[request.args['kind']]\n    " + strings.ReplaceAll(c.lines, "\n", "\n    ") + "\n"})
			old, added := 0, 0
			for _, u := range r.Uses {
				if e := u.Kind; e != "xss_candidate" && e != "command_execution_candidate" || !strings.HasPrefix(u.Dependencies[0].Source.Text, "request") {
					continue
				}
				if u.Added {
					added++
				} else {
					old++
				}
			}
			if old != c.old || added != c.added {
				t.Errorf("%d old and %d added records, want %d and %d", old, added, c.old, c.added)
			}
		})
	}
}

// A page record that the second walk adds to one route takes no record from another route, nor
// from another method of the same route.
func TestAddedRecordsTakeNothingFromOtherRoutes(t *testing.T) {
	head := "from flask import render_template\nfrom web import show, prefs\n" + newlyRead + "def word():\n    w = request.args['w']\n    return w\n"
	for _, c := range []struct {
		name, routes string
		old, added   int
	}{
		{"a page of a later route", "@site.get('/a')\ndef a():\n    kind = KINDS['1']\n    if kind == 'short':\n        return render_template('list.html', q=html.escape(word()))\n    return 'x'\n@site.get('/b')\ndef b():\n    y = show('list.html', q=word(), user=prefs())\n    return 'x'\n", 1, 1},
		{"a page behind a star, for two methods", "@site.route('/r', methods=['GET', 'POST'])\ndef r():\n    w = request.args['w']\n    parts = [*render_template('list.html', q=w, user=prefs())]\n    return 'x'\n", 2, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, r := methodRecords(t, map[string]string{"templates/list.html": "<b>{{ q|safe }}</b>", "main.py": head + c.routes})
			old, added := 0, 0
			for _, u := range r.Uses {
				if u.Kind == "xss_candidate" && u.Added {
					added++
				} else if u.Kind == "xss_candidate" {
					old++
				}
			}
			if old != c.old || added != c.added {
				t.Errorf("%d old and %d added page records, want %d and %d", old, added, c.old, c.added)
			}
		})
	}
}

// A statement behind a star has one record, although only the second walk knows its call.
func TestAStarGivesNoSecondRecord(t *testing.T) {
	_, r := methodRecords(t, map[string]string{"main.py": "import sqlite3\n" + newlyRead + "@site.get('/x')\ndef view():\n    w = request.args['w']\n    conn = sqlite3.connect('a.db')\n    rows = [*conn.execute(\"select * from users where n='\" + w + \"'\")]\n    return 'x'\n"})
	if n := len(slices.DeleteFunc(slices.Clone(r.Uses), func(u analysis.CandidateUse) bool { return u.Kind != "sql_query_candidate" })); n != 1 {
		t.Errorf("%d records of the statement, want 1", n)
	}
}

// The same for a function that no entry leads to.
func TestAddedRecordOfAFunction(t *testing.T) {
	_, r := methodRecords(t, map[string]string{"main.py": newlyRead + "def export(w, form):\n    kind = KINDS[form]\n    c = 'ls ' + str(int(w))\n    if kind == 'full':\n        c = 'ls ' + w\n    os.system(c)\n"})
	var got []bool
	for _, u := range r.Uses {
		if u.Sink.Text == "os.system(c)" {
			got = append(got, u.Added)
		}
	}
	if fmt.Sprint(got) != "[false true]" {
		t.Errorf("records of the command, added or not: %v", got)
	}
}

// What only the second walk stores changes no record of the page that shows it.
func TestSecondWalkStoresNothing(t *testing.T) {
	methodRecords(t, map[string]string{"app.py": `from flask import Flask, request, render_template
import sqlite3
app = Flask(__name__)
KINDS = {'1': 'full', '2': 'short'}
@app.post('/write')
def write():
    kind = KINDS[request.form['kind']]
    cur = sqlite3.connect('app.db').cursor()
    if kind == 'full':
        cur.execute('INSERT INTO users (email) VALUES (?)', (request.form['email'],))
    return 'ok'
@app.get('/read')
def read():
    cur = sqlite3.connect('app.db').cursor()
    cur.execute('SELECT * FROM users WHERE id = ?', (request.args['id'],))
    user = cur.fetchone()
    return render_template('view.html', user=user)
`, "templates/view.html": `<p>{{ user.email | safe }}</p>`})
}

// Whatever a program looks like, each line of a report without the second walk is still there
// with it: methodRecords compares both. The programs are the same in each run.
func TestSecondWalkOnlyAdds(t *testing.T) {
	records := func(r *analysis.AnalysisReport) (first, added int) {
		for _, u := range r.Uses {
			if u.Added {
				added++
			} else {
				first++
			}
		}
		return first, added
	}
	first, added := 0, 0
	for seed := range uint64(30) {
		source := randomProgram(rand.New(rand.NewPCG(seed, 736)))
		_, r := methodRecords(t, map[string]string{"main.py": source, "pages/list.html": "<p>{{ q }}</p>"})
		if t.Failed() {
			t.Fatalf("program %d:\n%s", seed, source)
		}
		f, a := records(r)
		first, added = first+f, added+a
	}
	if first < 100 || added < 100 {
		t.Errorf("%d records of the first walk and %d of the second: the programs show too little", first, added)
	}
}

// The same for short routes that show few pages, for two methods, with a value that a function reads
// from the request: there a record of one route can stand for that of another one.
func TestSecondWalkOnlyAddsPages(t *testing.T) {
	forms := []string{
		"y = show('%s.html', q=word(), user=prefs())",
		"y = [*render_template('%s.html', q=word(), user=prefs())]",
		"if kind == 'short':\n        return render_template('%s.html', q=html.escape(word()))",
		"if kind == 'short':\n        return render_template('%s.html', q=word())",
		"for q in kind:\n        pass\n    else:\n        return render_template('%s.html', q=word())",
		"return render_template('%s.html', q=word())",
		"kept[show('%s.html', q=word())] = 1",
	}
	for seed := range uint64(40) {
		r := rand.New(rand.NewPCG(seed, 771))
		source := "from flask import render_template\nfrom web import show, prefs\n" + newlyRead + "def word():\n    w = request.args['w']\n    return w\n"
		for i := range 4 {
			source += fmt.Sprintf("@site.route('/r%d', methods=['GET', 'POST'])\ndef view%d():\n    kind = KINDS['1']\n", i, i)
			for range 1 + r.IntN(2) {
				source += "    " + fmt.Sprintf(forms[r.IntN(len(forms))], []string{"a", "b"}[r.IntN(2)]) + "\n"
			}
			source += "    return 'x'\n"
		}
		methodRecords(t, map[string]string{"main.py": source, "templates/a.html": "<p>{{ q|safe }}</p>", "templates/b.html": "<b>{{ q }}</b>"})
		if t.Failed() {
			t.Fatalf("program %d:\n%s", seed, source)
		}
	}
}

// randomProgram has routes and functions that call each other, near the limits of calls.
func randomProgram(r *rand.Rand) string {
	pick := func(of ...string) string { return of[r.IntN(len(of))] }
	calls := []string{"keep(w)", "run(w)", "run(str(int(w)))", "Report().row(w)", "Report().rows(w)", "Report().publish(w)", "named(v=w)", "open('/d/' + w)", "kept[run(w)] = 1", "kept[keep(w)] = 1", "y = [*keep(w)]", "y = [*run(w), 1]", "(keep)(w)", "(run)(w)", "body = pages.get_template('list.html').render(q=w)", "show(body)", "eval(w)", "w = w.strip()", "kind = KINDS[w]"}
	var block func(indent string, depth int) string
	block = func(indent string, depth int) string {
		var b strings.Builder
		for range 1 + r.IntN(3) {
			in, form := indent+"    ", r.IntN(10)
			if depth == 0 {
				form = 9
			}
			switch form {
			case 0, 1:
				b.WriteString(indent + "if " + pick("kind == 'full'", "kind != 'full'", "w", "kind == 'a'", "flag", "not flag", "w == 'a'") + ":\n" + block(in, depth-1))
				if r.IntN(2) == 0 {
					b.WriteString(indent + "elif w == 'b':\n" + block(in, depth-1))
				}
				if r.IntN(2) == 0 {
					b.WriteString(indent + "else:\n" + block(in, depth-1))
				}
			case 2:
				b.WriteString(indent + "if " + pick("kind != 'full'", "not flag", "not w") + ":\n" + in + "return " + pick("w", "'x'", "keep(w)", "'<p>' + html.escape(body)", "body") + "\n")
			case 3:
				b.WriteString(indent + "try:\n" + block(in, depth-1) + indent + pick("except ValueError", "except* ValueError") + ":\n" + in + pick("pass", "run(w)", "flag = True") + "\n")
			case 4:
				b.WriteString(indent + "for q in w:\n" + in + pick("flag = True", "run(q)", "keep(q)") + "\n")
				if r.IntN(2) == 0 {
					b.WriteString(indent + "else:\n" + block(in, depth-1))
				}
			case 5:
				b.WriteString(strings.Repeat(indent+pick(calls...)+"\n", 5+r.IntN(25)))
			case 6:
				b.WriteString(indent + "other" + fmt.Sprint(r.IntN(3)) + "(" + pick("w", "w, True", "w, flag", "str(int(w))") + ")\n")
			default:
				b.WriteString(indent + pick(calls...) + "\n")
			}
		}
		return b.String()
	}
	source := newlyRead
	for i := range 3 {
		source += fmt.Sprintf("def other%d(w, flag=False, kind='a'):\n", i) + block("    ", 2)
	}
	for i := range 2 {
		source += fmt.Sprintf("@site.get('/r%d')\ndef view%d():\n    w = request.args['w']\n    flag, kind, body = False, KINDS[w], w\n", i, i) + block("    ", 3) + "    return 'x'\n"
	}
	return source
}
