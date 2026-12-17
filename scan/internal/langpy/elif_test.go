package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const elifHead = "import os\nfrom flask import Flask, request\napp = Flask(__name__)\n@app.get('/')\ndef entry():\n    q = request.args.get('q')\n    k = request.args.get('k')\n"

// elifCommands returns the source text of every command that a record of the
// entry names.
func elifCommands(t *testing.T, body string) []string {
	t.Helper()
	source := elifHead + body
	r, err := Analyze(pythonFixture(t, map[string]string{"main.py": source}), "")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, u := range r.Uses {
		if u.Kind == "command_execution_candidate" {
			out = append(out, strings.TrimSpace(strings.Split(source, "\n")[u.Sink.Span.StartLine-1]))
		}
	}
	slices.Sort(out)
	return out
}

func TestPythonEveryBranchOfAnElifChainIsFollowed(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		want       []string
	}{
		{"a command in each branch",
			"    if k == 'a':\n        os.system('a' + q)\n    elif k == 'b':\n        os.system('b' + q)\n    elif k == 'c':\n        os.system('c' + q)\n    else:\n        os.system('d' + q)\n",
			[]string{"os.system('a' + q)", "os.system('b' + q)", "os.system('c' + q)", "os.system('d' + q)"}},
		{"else after one elif",
			"    if k == 'a':\n        pass\n    elif k == 'b':\n        pass\n    else:\n        os.system('d' + q)\n",
			[]string{"os.system('d' + q)"}},
		{"no else",
			"    if k == 'a':\n        pass\n    elif k == 'b':\n        pass\n    elif k == 'c':\n        os.system('c' + q)\n",
			[]string{"os.system('c' + q)"}},
		{"value set in a late branch",
			"    if k == 'a':\n        c = 'x'\n    elif k == 'b':\n        c = 'y'\n    elif k == 'c':\n        c = q\n    else:\n        c = 'z'\n    os.system(c)\n",
			[]string{"os.system(c)"}},
		{"value set in else",
			"    if k == 'a':\n        c = 'x'\n    elif k == 'b':\n        c = 'y'\n    else:\n        c = q\n    os.system(c)\n",
			[]string{"os.system(c)"}},
		{"a later condition runs the command",
			"    if k == 'a':\n        pass\n    elif k == 'b':\n        pass\n    elif os.system('t' + q):\n        pass\n",
			[]string{"elif os.system('t' + q):"}},
		{"a comment between the clauses",
			"    if k == 'a':\n        pass\n    # one\n    elif k == 'b':\n        pass\n    # two\n    else:\n        # three\n        os.system('d' + q)\n",
			[]string{"os.system('d' + q)"}},
		{"a chain inside a late branch",
			"    if k == 'a':\n        pass\n    elif k == 'b':\n        pass\n    else:\n        if q == 'a':\n            pass\n        elif q == 'b':\n            pass\n        else:\n            os.system('d' + q)\n",
			[]string{"os.system('d' + q)"}},
		{"every branch returns, so the rest does not run",
			"    if k == 'a':\n        return 'a'\n    elif k == 'b':\n        return 'b'\n    else:\n        return 'c'\n    os.system(q)\n",
			nil},
		{"one late branch falls through",
			"    if k == 'a':\n        return 'a'\n    elif k == 'b':\n        pass\n    else:\n        return 'c'\n    os.system(q)\n",
			[]string{"os.system(q)"}},
		{"no else falls through",
			"    if k == 'a':\n        return 'a'\n    elif k == 'b':\n        return 'b'\n    os.system(q)\n",
			[]string{"os.system(q)"}},
		{"a constant condition ends the chain",
			"    if k == 'a':\n        pass\n    elif 1 == 1:\n        os.system('b' + q)\n    else:\n        os.system('c' + q)\n",
			[]string{"os.system('b' + q)"}},
		{"a false constant condition is skipped",
			"    if 1 == 2:\n        os.system('a' + q)\n    elif 1 == 3:\n        os.system('b' + q)\n    elif k == 'c':\n        os.system('c' + q)\n    else:\n        os.system('d' + q)\n",
			[]string{"os.system('c' + q)", "os.system('d' + q)"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := elifCommands(t, tt.body); !slices.Equal(got, tt.want) {
				t.Errorf("commands = %q, want %q", got, tt.want)
			}
		})
	}
}

// A branch keeps the conditions that lead to it: all earlier ones failed.
func TestPythonElifBranchKeepsItsConditions(t *testing.T) {
	source := elifHead + "    if k == 'a':\n        pass\n    elif k == 'b':\n        pass\n    elif k == 'c':\n        os.system('c' + q)\n"
	r, err := Analyze(pythonFixture(t, map[string]string{"main.py": source}), "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, u := range r.Uses {
		if u.Kind != "command_execution_candidate" {
			continue
		}
		for _, e := range u.Context {
			switch e.Kind {
			case "branch_false_precondition", "command_branch_precondition":
				got = append(got, fmt.Sprintf("%s:%d", e.Kind, e.Span.StartLine))
			}
		}
	}
	want := []string{"branch_false_precondition:8", "branch_false_precondition:10", "command_branch_precondition:12"}
	if got = slices.Compact(got); !slices.Equal(got, want) {
		t.Errorf("conditions = %q, want %q", got, want)
	}
}

// A long chain with a helper call in each branch stays fast: the open branches
// join once, and equal gaps of a guard are kept once.
func TestPythonLongElifChainIsFast(t *testing.T) {
	var b strings.Builder
	b.WriteString("    if k == '0':\n        check(q)\n")
	for i := 1; i < 300; i++ {
		fmt.Fprintf(&b, "    elif k == '%d':\n        check(q)\n", i)
	}
	b.WriteString("    os.system(q)\n")
	start := time.Now()
	if got := elifCommands(t, b.String()); len(got) != 1 {
		t.Errorf("commands = %q", got)
	}
	if d := time.Since(start); d > 20*time.Second {
		t.Errorf("a chain of 300 branches took %s", d)
	}
}

func elifReport(t *testing.T, body string) *analysis.AnalysisReport {
	t.Helper()
	r, err := Analyze(pythonFixture(t, map[string]string{"main.py": elifHead + body}), "")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// The branches after the first elif have their own limit of helper calls. They
// take none from the code after the chain, and reaching the limit leaves a gap.
func TestPythonLateBranchesHaveTheirOwnCallLimit(t *testing.T) {
	const helpers = "def one(v):\n    if v:\n        print(v)\n        os.system('one ' + v)\ndef step(v):\n    one(v)\n    one(v)\n    one(v)\ndef finish(v):\n    w = v.strip()\n    os.system('end ' + w)\n"
	chain := func(n int) string {
		var b strings.Builder
		b.WriteString("    if k == '0':\n        step(q)\n")
		for i := 1; i < n; i++ {
			fmt.Fprintf(&b, "    elif k == '%d':\n        step(q)\n", i)
		}
		return b.String() + "    finish(q)\n" + helpers
	}
	for name, body := range map[string]string{
		"five calls before the chain": strings.Repeat("    step(q)\n", 5) + "    if k == 'a':\n        x = 1\n    elif step(q):\n        x = 2\n    finish(q)\n" + helpers,
		"six chains":                  strings.Repeat("    if k == 'a':\n        x = 1\n    elif step(q):\n        x = 2\n", 6) + "    finish(q)\n" + helpers,
	} {
		if got := elifCommands(t, body); !slices.Contains(got, "os.system('end ' + w)") {
			t.Errorf("%s: commands = %q", name, got)
		}
	}
	for _, tt := range []struct {
		branches int
		limited  bool
	}{{6, false}, {60, true}} {
		r := elifReport(t, chain(tt.branches))
		commands, limited := 0, false
		for _, u := range r.Uses {
			if u.Kind == "command_execution_candidate" && strings.Contains(u.Sink.Text, "end ") {
				commands++
			}
		}
		for _, g := range r.Entries[0].Gaps {
			limited = limited || g.Kind == "work_limit"
		}
		if commands != 1 || limited != tt.limited {
			t.Errorf("%d branches: commands %d, limit gap %v, want 1 and %v", tt.branches, commands, limited, tt.limited)
		}
	}
}

// Only the condition of a clause is a control. The body of the clause uses the
// value, which does not check it.
func TestPythonElifBodyIsNoGuard(t *testing.T) {
	for name, tt := range map[string]struct{ body, want string }{
		"first elif":        {"    if k == 'a':\n        pass\n    elif k == 'b':\n        os.system('b' + q)\n", "raw"},
		"late elif":         {"    if k == 'a':\n        pass\n    elif k == 'b':\n        pass\n    elif k == 'c':\n        os.system('c' + q)\n", "raw"},
		"a checking elif":   {"    if k == 'a':\n        pass\n    elif k == 'b':\n        pass\n    elif q.isalnum():\n        os.system('c' + q)\n", "guarded"},
		"a check before":    {"    with open('lock'):\n        if not q.isalnum():\n            return 'bad'\n        elif k == 'b':\n            k = 'c'\n    os.system('c' + q)\n", "guarded"},
		"check, two after":  {"    with open('lock'):\n        if k == 'a':\n            return 'a'\n        elif not q.isalnum():\n            return 'bad'\n        elif k == 'b':\n            k = 'c'\n        else:\n            k = 'd'\n    os.system('c' + q)\n", "guarded"},
		"check in one only": {"    with open('lock'):\n        if k == 'a':\n            k = 'c'\n        elif not q.isalnum():\n            return 'bad'\n        else:\n            k = 'd'\n    os.system('c' + q)\n", "raw"},
	} {
		t.Run(name, func(t *testing.T) {
			var got []string
			for _, u := range elifReport(t, tt.body).Uses {
				if u.Command != nil {
					for _, p := range u.Command.Paths {
						got = append(got, p.Protection)
					}
				}
			}
			if !slices.Equal(got, []string{tt.want}) {
				t.Errorf("protection = %q, want %q", got, tt.want)
			}
		})
	}
}

// Two branches of one chain never run together, so a secret that one sends and
// a log call of another are not one record.
func TestPythonElifBranchesExcludeEachOther(t *testing.T) {
	const send, log = "        requests.post(url, json={})\n", "        logging.warning(url)\n"
	// chain has a clause that sends at position at and one that logs after it.
	chain := func(at int, end, after string) string {
		var b strings.Builder
		b.WriteString("    if k == '0':\n        pass\n")
		for i := 1; i < at; i++ {
			fmt.Fprintf(&b, "    elif k == '%d':\n        pass\n", i)
		}
		return b.String() + "    elif k == 'send':\n" + send + end + after
	}
	for _, tt := range []struct {
		name, body string
		logged     bool
	}{
		{"next clause", chain(1, "", "    elif k == 'log':\n"+log), false},
		{"else", chain(1, "", "    else:\n"+log), false},
		{"next clause after 40", chain(40, "", "    elif k == 'log':\n"+log), false},
		{"else after 40", chain(40, "", "    else:\n"+log), false},
		{"log after clauses that all return", strings.ReplaceAll(chain(40, "        return 'x'\n", "    logging.warning(url)\n"), "pass", "return 'p'"), false},
		{"log after the chain", chain(40, "", "    logging.warning(url)\n"), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, _ := elifLogged(t, "get", "", tt.body); got != tt.logged {
				t.Errorf("log record = %v, want %v", got, tt.logged)
			}
		})
	}
}

// A helper that has returned excludes nothing: the log call after it also runs
// when the helper sent the value.
func TestPythonHelperBranchDoesNotExcludeALaterLog(t *testing.T) {
	const sends = "    if kind == 'none':\n        return None\n    elif kind == 'hook':\n        return requests.post(url, json={})\n"
	long := "    if k == '0':\n        return '0'\n"
	for i := range 40 {
		long += fmt.Sprintf("    elif k == 'n%d':\n        return 'n'\n", i)
	}
	for _, tt := range []struct {
		name, helper, after string
		logged              bool
	}{
		{"elif sends and returns", "    if kind == 'none':\n        return None\n    elif kind == 'hook':\n        return requests.post(url, json={})\n    return None\n", "    logging.warning(url)\n", true},
		{"if sends and returns", "    if kind == 'hook':\n        return requests.post(url, json={})\n    return None\n", "    logging.warning(url)\n", true},
		{"value read after the helper", sends, "    url = os.environ['HOOK_URL']\n    send(url, k)\n    logging.warning(url)\n", true},
		{"first call sends, second logs", sends + "    logging.warning(url)\n", "    send(url, request.args.get('q'))\n", true},
		{"value read after two long chains", sends, long + long + "    url = os.environ['HOOK_URL']\n    send(url, k)\n    logging.warning(url)\n", true},
		{"excluded inside the helper", "    if kind == 'hook':\n        return requests.post(url, json={})\n    logging.warning(url)\n", "", false},
		{"excluded inside, called twice", "    if kind == 'hook':\n        return requests.post(url, json={})\n    logging.warning(url)\n", "    send(url, k)\n", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, _ := elifLogged(t, "get", "def send(url, kind):\n"+tt.helper, "    send(url, k)\n"+tt.after); got != tt.logged {
				t.Errorf("log record = %v, want %v", got, tt.logged)
			}
		})
	}
}

// After an if that never holds, the first elif excludes like a plain if.
func TestPythonElifAfterADeadIfExcludesLikeAnIf(t *testing.T) {
	for name, body := range map[string]string{
		"elif":   "    if request.method == 'GET':\n        return 'form'\n    elif k == 'hook':\n        requests.post(url, json={})\n        return 'sent'\n    logging.warning(url)\n",
		"nested": "    if request.method == 'GET':\n        return 'form'\n    else:\n        if k == 'hook':\n            requests.post(url, json={})\n            return 'sent'\n    logging.warning(url)\n",
	} {
		if got, _ := elifLogged(t, "post", "", body); got {
			t.Errorf("%s: a log record joins two branches", name)
		}
	}
}

// Sends of late branches take no place from a send after the chain. The entry
// says when their own places are full.
func TestPythonLateSendsHaveTheirOwnPlaces(t *testing.T) {
	for _, tt := range []struct {
		clauses int
		limited bool
	}{{48, false}, {60, true}} {
		body := "    if k == 'log':\n        logging.warning(url)\n"
		for i := range tt.clauses {
			body += fmt.Sprintf("    elif k == '%d':\n        requests.post(url + '/%d')\n", i, i)
		}
		logged, limited := elifLogged(t, "get", "", body+"    requests.get(url)\n")
		if !logged || limited != tt.limited {
			t.Errorf("%d clauses: log record %v, limit gap %v, want true and %v", tt.clauses, logged, limited, tt.limited)
		}
	}
}

// A configured value keeps 32 ways in which it is set, and 48 steps of each. The
// entry says when more are left out. Late branches give way first.
func TestPythonEntryTellsTheLimitsOfAConfiguredValue(t *testing.T) {
	origins := func(n int) string {
		body := "    logging.warning(url)\n"
		for i := range n {
			body += fmt.Sprintf("    %s k == '%d':\n        url = os.environ['U_%d']\n", []string{"if", "elif"}[min(i, 1)], i, i)
		}
		return body + "    requests.post(url, json={})\n"
	}
	steps := func(clauses, lines int) string {
		body := "    url = None\n"
		for i := range clauses {
			body += fmt.Sprintf("    %s k == '%d':\n        return 'x'\n", []string{"if", "elif"}[min(i, 1)], i)
		}
		body += "    url = os.environ['HOOK_URL']\n"
		for i := range lines {
			body += fmt.Sprintf("    url = url + '/%d'\n", i)
		}
		return body + "    logging.warning(url)\n    requests.post(url, json={})\n"
	}
	for _, tt := range []struct {
		name, body      string
		logged, limited bool
	}{
		{"32 origins", origins(31), true, false},
		{"33 origins", origins(32), true, true},
		{"few steps", steps(3, 4), true, false},
		{"too many steps", steps(40, 20), false, true},
	} {
		if logged, limited := elifLogged(t, "get", "", tt.body); logged != tt.logged || limited != tt.limited {
			t.Errorf("%s: log record %v, limit gap %v, want %v and %v", tt.name, logged, limited, tt.logged, tt.limited)
		}
	}
}

// A value keeps 64 paths of request data. Late branches push out none that was
// read before, and the entry says when no log record is left to show the limit.
func TestPythonLateBranchesPushOutNoPersonalData(t *testing.T) {
	chain := func(n int, key string, line func(int) string) string {
		body := ""
		for i := range n {
			body += fmt.Sprintf("    %s %s == '%d':\n        %s\n", []string{"if", "elif"}[min(i, 1)], key, i, line(i))
		}
		return body
	}
	other := func(i int) string { return fmt.Sprintf("v = request.args.get('f%d')", i) }
	for _, tt := range []struct {
		name, body      string
		logged, limited bool
	}{
		{"one long chain", "    v = request.args.get('email')\n" + chain(64, "k", other) + "    logging.info(v)\n", true, false},
		{"two short chains", "    v = request.args.get('nick')\n" + chain(8, "k", func(i int) string { return fmt.Sprintf("v = v + '/%d'", i) }) +
			"    w = request.args.get('email')\n" + chain(8, "k", func(i int) string { return fmt.Sprintf("w = v + '/%d'", i) }) + "    logging.info(w)\n", true, false},
		{"helper", "    logging.info(pick(request.args.get('email'), k))\n", true, false},
		{"only a late branch sets it", "    v = request.args.get('nick')\n" + chain(70, "k", func(i int) string {
			if i == 69 {
				return "v = request.args.get('email')"
			}
			return other(i)
		}) + "    logging.info(v)\n", false, true},
		{"no limit", "    v = request.args.get('nick')\n" + chain(8, "k", other) + "    logging.info(v)\n", false, false},
	} {
		helper := "def pick(v, k):\n" + chain(70, "k", func(i int) string { return fmt.Sprintf("return request.args.get('g%d')", i) }) + "    return v\n"
		if logged, limited := elifLogged(t, "get", helper, tt.body); logged != tt.logged || limited != tt.limited {
			t.Errorf("%s: log record %v, limit gap %v, want %v and %v", tt.name, logged, limited, tt.logged, tt.limited)
		}
	}
}

// A log record that a limit cut is never Protected: the content can be on the path
// that was left out. When no place for a send is left, the entry says so.
func TestPythonLimitsNeverProtectALog(t *testing.T) {
	ways := func(v string, n int) string {
		body := ""
		for i := range n {
			body += fmt.Sprintf("    if request.args.get('o%d'):\n        %s = %s + '/%d'\n", i, v, v, i)
		}
		return body
	}
	const strip = "    if k == 'a':\n        v = 'x'\n    elif k == 'b':\n        v = 'y'\n    else:\n        v = v.strip()\n    logging.info(v + w)\n"
	send := "    requests.post('https://h.io', headers={'Authorization': v})\n"
	// The last send of url gets no place after three sends in 16 ways.
	sendsFull := func(n int) string {
		return "    key = os.environ['API_KEY']\n" + ways("url", n) + "    if request.args.get('dry'):\n        requests.head(url)\n        requests.get(url)\n        requests.put(url)\n        return 'dry'\n" +
			"    requests.post(url, headers={'Authorization': key})\n    logging.info('posted to %s, key length %s', url, len(key))\n"
	}
	for _, tt := range []struct {
		name, body string
		onlyFact   bool // the record claims that only a derived fact is logged
	}{
		{"length alone", "    logging.info(str(len(request.args.get('email'))))\n", true},
		{"request data, plain", "    w = str(len(request.args.get('email')))\n" + ways("w", 6) + "    logging.info(w + request.args.get('email'))\n", false},
		{"request data, chain", "    w = str(len(request.args.get('email')))\n" + ways("w", 6) + "    v = request.args.get('email')\n" + strip, false},
		{"configured, length alone", "    v = url\n    logging.info(str(len(v)))\n" + send, true},
		{"sends have no place", sendsFull(4), false},
		{"sends have a place", sendsFull(3), false},
		{"another log, sends have no place", sendsFull(4) + "    logging.info(str(len(key)))\n", false},
		{"configured, chain", "    w = str(len(url))\n" + ways("w", 5) + "    v = url\n" + strip + send, false},
	} {
		r := elifRead(t, "get", "", tt.body)
		found := false
		for _, u := range r.Uses {
			if u.Kind != "log_sink_candidate" {
				continue
			}
			found = true
			has := func(kind string) bool {
				return slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == kind })
			}
			fact := has("log_non_content_only") && !has("log_transform_unresolved") && !has("log_sensitive_field_hint")
			if has(analysis.ConfiguredLoggingEvidence) {
				fact = !slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool {
					return d.SinkSlot == analysis.ConfiguredContent || d.SinkSlot == analysis.ConfiguredUnknownContent
				})
			}
			if fact != tt.onlyFact {
				t.Errorf("%s: only a derived fact = %v, want %v", tt.name, fact, tt.onlyFact)
			}
		}
		if !found {
			t.Errorf("%s: no log record", tt.name)
		}
	}
	for name, body := range map[string]string{
		"sent in many ways":      ways("url", 6) + "    requests.post(url)\n",
		"request data is logged": ways("url", 6) + "    requests.post(url)\n    logging.info(str(len(request.args.get('email'))))\n",
	} {
		if _, limited := elifLogged(t, "get", "", body); limited {
			t.Errorf("%s: no configured value is logged, but the entry says that a log record can be missing", name)
		}
	}
	sends := ways("url", 5) + "    if request.args.get('dry'):\n        requests.get(url)\n        requests.head(url)\n        return 'dry'\n    logging.info(url)\n    requests.post(url)\n"
	if logged, limited := elifLogged(t, "get", "", sends); !logged && !limited {
		t.Error("a log record is lost and the entry does not say so")
	}
}

func elifRead(t *testing.T, method, helpers, body string) *analysis.AnalysisReport {
	t.Helper()
	r, err := Analyze(pythonFixture(t, map[string]string{"main.py": "import os, logging, requests\nfrom flask import Flask, request\napp = Flask(__name__)\n" + helpers + "@app." + method + "('/')\ndef entry():\n    k = request.args.get('k')\n    url = os.environ['HOOK_URL']\n" + body + "    return 'x'\n"}), "")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// elifLogged reads a handler with a configured value and reports whether it has
// a log record of that value and a gap of a limit.
func elifLogged(t *testing.T, method, helpers, body string) (logged, limited bool) {
	t.Helper()
	r := elifRead(t, method, helpers, body)
	return slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Kind == "log_sink_candidate" }),
		slices.ContainsFunc(r.Entries[0].Gaps, func(g analysis.Gap) bool { return g.Kind == "work_limit" || g.Kind == "dependency_limit" })
}

// The gaps of a late branch that returns stay on the entry.
func TestPythonGapsOfAnEndedElifStayOnTheEntry(t *testing.T) {
	r := elifReport(t, "    if k == 'a':\n        pass\n    elif k == 'b':\n        pass\n    elif k == 'c':\n        for i in range(3):\n            print(i)\n        return 'c'\n    return 'x'\n")
	if !slices.ContainsFunc(r.Entries[0].Gaps, func(g analysis.Gap) bool { return g.Kind == "python_loop_unresolved" }) {
		t.Errorf("gaps = %v", r.Entries[0].Gaps)
	}
}

// Chains in a row that extend one value do not multiply its gaps and evidence.
func TestPythonElifChainsInARowStayFast(t *testing.T) {
	body := "    c = q\n" + strings.Repeat("    if k == 'a':\n        c = c + 'a'\n    elif k == 'b':\n        c = c + 'b'\n    elif k == 'c':\n        c = c + 'c'\n    elif k == 'd':\n        c = c + 'd'\n", 14) + "    os.system(c)\n"
	start := time.Now()
	if got := elifCommands(t, body); len(got) != 1 {
		t.Errorf("commands = %q", got)
	}
	if d := time.Since(start); d > 20*time.Second {
		t.Errorf("14 chains took %s", d)
	}
}

// A record repeats at most 32 failed conditions of one chain.
func TestPythonLateBranchRecordsFewConditions(t *testing.T) {
	var b strings.Builder
	b.WriteString("    if k == '0':\n        pass\n")
	for i := 1; i < 80; i++ {
		fmt.Fprintf(&b, "    elif k == '%d':\n        pass\n", i)
	}
	b.WriteString("    else:\n        os.system(q)\n")
	for _, u := range elifReport(t, b.String()).Uses {
		n := 0
		for _, e := range u.Context {
			if e.Kind == "branch_false_precondition" {
				n++
			}
		}
		if u.Kind == "command_execution_candidate" && n != 32 {
			t.Errorf("failed conditions = %d, want 32", n)
		}
	}
}

// Routes that a factory registers in an elif chain: the branch that holds, not
// the first elif.
func TestPythonFactoryRoutesOfAnElifChain(t *testing.T) {
	for name, tt := range map[string]struct {
		chain string
		want  []string
	}{
		"second elif holds":          {"    if mode == 'a':\n        add('/first-' + mode)\n    elif mode == 'b':\n        add('/second-' + mode)\n    elif mode == 'c':\n        add('/third-' + mode)\n    else:\n        add('/rest-' + mode)\n", []string{"/first-a", "/rest-z", "/third-c"}},
		"an unknown elif may hold":   {"    if mode == 'a':\n        add('/first-' + mode)\n    elif os.environ.get('DEBUG'):\n        add('/debug-' + mode)\n", []string{"/debug-c", "/debug-z", "/first-a"}},
		"nothing holds without else": {"    if mode == 'a':\n        add('/first-' + mode)\n    elif mode == 'b':\n        add('/second-' + mode)\n", []string{"/first-a"}},
	} {
		t.Run(name, func(t *testing.T) {
			chain := strings.NewReplacer("        add(", "        @app.get(", ")\n", ")\n        def page():\n            os.system(request.args.get('q'))\n").Replace(tt.chain)
			r, err := Analyze(pythonFixture(t, map[string]string{"main.py": "import os\nfrom flask import Flask, request\napp = Flask(__name__)\ndef register(mode):\n" + chain + "for m in ['a', 'c', 'z']:\n    register(m)\n"}), "")
			if err != nil {
				t.Fatal(err)
			}
			withoutFunctionEntries(r)
			var got []string
			for _, e := range r.Entries {
				got = append(got, strings.TrimPrefix(e.Name, "GET "))
			}
			slices.Sort(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("routes = %q, want %q", got, tt.want)
			}
		})
	}
}
