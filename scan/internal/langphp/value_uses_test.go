package langphp

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// valueUsesOf scans files with the collection of value uses switched on.
func valueUsesOf(t *testing.T, files map[string]string) parse.ValueUses {
	t.Helper()
	inv, err := testInventory(phpFixture(t, files))
	if err != nil {
		t.Fatal(err)
	}
	_, uses, err := RunWithValueUses(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	return uses
}

// renderValueUses writes each use as "<kind>@<line> <site> <line> [to call|to mark]
// [by <receiver>[?]] [result] [unclear] [text]": a receiver with "?" has no binding that the
// reader resolves, and "text" is a text that only equals the name of a function.
func renderValueUses(uses parse.ValueUses) []string {
	out := []string{}
	for _, u := range uses.Uses {
		s := fmt.Sprintf("%s@%d %s %d", u.DefinitionKind, u.Definition.StartLine, u.Site, u.Line.StartLine)
		if u.HandedTo != "" {
			s += " to " + u.HandedTo
		}
		if u.Receiver != "" {
			s += " by " + u.Receiver
			if u.ReceiverAt == nil {
				s += "?"
			}
		}
		if u.ResultHanded {
			s += " result"
		}
		if slices.Contains(u.Limits, parse.LimitUnclear) {
			s += " unclear"
		}
		if slices.Contains(u.Limits, parse.LimitTextName) {
			s += " text"
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// TestValueUses checks each row of the fixture table of the contract (section 7) for PHP.
func TestValueUses(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		want       []string
	}{
		{"function as argument, in a list, in an object", `<?php
$bus = new Hub\Bus();
function show($req) {}
$bus->before('show');
$bus->attach(['show'], ['h' => 'show']);
`, []string{"function@3 value 4 to call by $bus text", "function@3 value 5 to call by $bus text"}},
		{"method through its class, $this, an instance and a first-class callable", `<?php
$bus = new Hub\Bus();
class Auth {
    public function check($req) {}
    public function setup() {
        $bus = new Hub\Bus();
        $bus->before([$this, 'check']);
        $bus->before($this->check(...));
    }
}
$bus->before([Auth::class, 'check']);
$bus->before('Auth::check');
$a = new Auth();
$bus->before([$a, 'check']);
`, []string{"method@4 value 11 to call by $bus", "method@4 value 12 to call by $bus", "method@4 value 14 to call by $bus", "method@4 value 7 to call by $bus", "method@4 value 8 to call by $bus"}},
		{"class in a list, an attribute, a base list and implements", `<?php
$bus = new Hub\Bus();
interface Checker {}
class Guard {}
class Admin extends Guard implements Checker {
    #[UseGuard(Guard::class)]
    public function run($req) {}
}
$bus->attach([Guard::class]);
`, []string{"class@3 value 5", "class@4 value 5", "class@4 value 6 to mark by UseGuard?", "class@4 value 9 to call by $bus", "class@5 base 5", "class@5 base 5", "method@6 base 5", "method@6 base 5", "method@6 mark 6 to mark by UseGuard?"}},
		{"called factory and a new object handed over", `<?php
$bus = new Hub\Bus();
function limit($n) { return $n; }
class Guard {}
$bus->use(limit(10));
$bus->attach([new Guard()]);
$x = limit(5);
limit(3);
$g = new Guard();
`, []string{"class@4 value 6 to call by $bus result", "function@3 value 5 to call by $bus result"}},
		{"closure and arrow function", `<?php
$bus = new Hub\Bus();
$bus->before(function ($req) { return $req; });
$bus->after(fn($req) => $req);
$all = array_map(fn($x) => $x, [1]);
`, []string{"inline@3 inline 3 to call by $bus", "inline@4 inline 4 to call by $bus"}},
		{"closure named by a variable", `<?php
$bus = new Hub\Bus();
$h = function ($req) { return $req; };
$bus->before($h);
`, []string{"function@3 value 4 to call by $bus"}},
		{"receivers: bound result, field, class, parameter", `<?php
function audit($req) {}
$server = make_server(['interceptors' => ['audit']]);
class App {
    private $bus;
    public function setup() {
        $this->bus->before('audit');
        Pipeline::guard('audit');
    }
    public function wire($b) { $b->before('audit'); }
}
`, []string{"function@2 value 10 to call by $b text", "function@2 value 3 to call by $server text", "function@2 value 7 to call by $this->bus? text", "function@2 value 8 to call by Pipeline? text"}}, // 06 revision V6: a parameter is one binding
		{"mark through an attribute", `<?php
#[Before]
function check_token($req) {}
`, []string{"function@2 mark 2 to mark by Before?"}},
		{"mark on the class", `<?php
#[Controller]
class Pay {
    public function pay($req) {}
}
`, []string{"class@2 mark 2 to mark by Controller?", "method@4 mark 2 to mark by Controller?"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := renderValueUses(valueUsesOf(t, map[string]string{"app.php": tc.code})); !slices.Equal(got, tc.want) {
				t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

// TestValueUsesReceivingCall checks the one rule of the place: the nearest call around the
// value that holds it in its arguments gets it, whatever expression lies between, up to
// the next function body. Each row is one form on line 4; nothing in the reader names
// these forms. A text that only equals the name of a function carries the limit text_name.
func TestValueUsesReceivingCall(t *testing.T) {
	const head = "<?php\n$bus = new Hub\\Bus();\nfunction helper($req) {}\n"
	for _, tc := range []struct {
		form string
		want []string
	}{
		{`$bus->use(helper(...));`, []string{"function@3 value 4 to call by $bus"}},
		{`$bus->use($c ? helper(...) : null);`, []string{"function@3 value 4 to call by $bus"}},
		{`$bus->use($c ?: helper(...));`, []string{"function@3 value 4 to call by $bus"}},
		{`$bus->use($c ?? helper(...));`, []string{"function@3 value 4 to call by $bus"}},
		{`$bus->before(...[helper(...)]);`, []string{"function@3 value 4 to call by $bus"}},
		{`$bus->on(Closure::bind(helper(...), $bus));`, []string{"function@3 value 4 to call by Closure?"}},
		{`$bus->get('/w', wrap(helper(...)));`, []string{"function@3 value 4 to call"}},
		{`$bus->use(helper(1));`, []string{"function@3 value 4 to call by $bus result"}},
		{`$bus->use(helper(1) . 'x');`, []string{"function@3 value 4 to call by $bus result"}},
		{`$server = make_server(helper(...));`, []string{"function@3 value 4 to call by $server"}},
		{`$server = (make_server(['interceptors' => [helper(...)]]));`, []string{"function@3 value 4 to call by $server"}},
		{`$server = new Server(helper(...));`, []string{"function@3 value 4 to call by $server"}},
		{`class App { function setup() { $this->srv = make_server(helper(...)); } }`, []string{"function@3 value 4 to call by $this->srv?"}},
		{`$servers['a'] = make_server(helper(...));`, []string{"function@3 value 4 to call by $servers['a']?"}},
		{`make_server(helper(...));`, []string{"function@3 value 4 to call"}},
		// A chain of calls: the object that the chain starts on.
		{`$bus->add('x')->add(helper(...));`, []string{"function@3 value 4 to call by $bus"}},
		{`$bus->route('/x')->sub->get(helper(...));`, []string{"function@3 value 4 to call by $bus"}},
		{`$bus?->route('/x')?->get(helper(...));`, []string{"function@3 value 4 to call by $bus"}},
		{`class App { function setup() { $this->bus->route('/x')->get(helper(...)); } }`, []string{"function@3 value 4 to call by $this->bus?"}},
		{`Route::middleware('x')->group(helper(...));`, []string{"function@3 value 4 to call by Route?"}},
		{`class Pipe {} Pipe::of('x')->then(helper(...));`, []string{"function@3 value 4 to call by Pipe"}},
		// A call on anything else has that object as its text, without a binding.
		{`make_server()->get(helper(...));`, []string{"function@3 value 4 to call by make_server()?"}},
		{`make_server()->route('/x')->get(helper(...));`, []string{"function@3 value 4 to call by make_server()->route('/x')?"}},
		{`$bus->items[0]->use(helper(...));`, []string{"function@3 value 4 to call by $bus->items[0]?"}},
		{`foreach ($all as $b) { $b->use(helper(...)); }`, []string{"function@3 value 4 to call by $b?"}},
		{`$bus->use(fn($r) => helper(...));`, []string{"function@3 value 4", "inline@4 inline 4 to call by $bus"}},
		{`$x = $c ? helper(...) : null;`, []string{"function@3 value 4"}},
		{`$x = [helper(...)];`, []string{"function@3 value 4"}},
		// A text that equals the name of a function.
		{`$bus->use('helper');`, []string{"function@3 value 4 to call by $bus text"}},
		{`$bus->use($c ? 'helper' : null);`, []string{"function@3 value 4 to call by $bus text"}},
		{`$q = $request->get('helper');`, []string{"function@3 value 4 to call by $request? text"}},
		{`$x = ['run' => 'helper'];`, []string{"function@3 value 4 text"}},
		{`$x = ['helper' => 1];`, []string{}},
		{`$x = $bus->get($m['helper']);`, []string{}},
		{`$bus->use('helper' . $x);`, []string{}},
		{`$x = 'helper';`, []string{}},
	} {
		t.Run(tc.form, func(t *testing.T) {
			if got := renderValueUses(valueUsesOf(t, map[string]string{"app.php": head + tc.form + "\n"})); !slices.Equal(got, tc.want) {
				t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

// TestValueUsesNotTheValue checks the one check of the walk up (D4): a call gets a value
// only when the value itself stands in its arguments. Where the code around takes
// something from it (a member, an element, a call of it), the value is handed to nothing,
// and a call of the definition is only a call. A part of a callable array names the
// method, also when it is a new object. $f->bindTo($x) is the language's own way to bind
// a closure, whose result is that closure.
func TestValueUsesNotTheValue(t *testing.T) {
	const head = "<?php\n$bus = new Hub\\Bus();\nfunction helper($req) {}\nclass Auth { function process($r) {} static function make() {} }\n$h = function ($req) { return $req; };\n"
	for _, tc := range []struct {
		form string
		want []string
	}{
		{`$bus->add([new Auth(), 'process']);`, []string{"method@4 value 6 to call by $bus"}},
		{`$bus->add((new Auth())->process(...));`, []string{"method@4 value 6 to call by $bus"}},
		{`$bus->add((new Auth())->name);`, []string{}},
		{`$bus->add(helper(10)->x);`, []string{}},
		{`$bus->add(helper(10)['x']);`, []string{}},
		{`$bus->add(helper(10)(1));`, []string{}},
		{`$bus->add(Auth::make()->x);`, []string{}},
		// A part of the value, or the result of a call on it: the call and its receiver stay
		// on the line, under a state of their own.
		{`$bus->add($h->name);`, []string{"function@5 value 6 to part by $bus"}},
		{`$bus->add($h::make());`, []string{"function@5 value 6 to part by $bus"}},
		{`$bus->add($h::$table);`, []string{"function@5 value 6 to part by $bus"}},
		{`$bus->add((function ($r) {})->name);`, []string{"inline@6 inline 6 to part by $bus"}},
		{`$x = $h->name;`, []string{}},
		{`$bus->add($h->bindTo($bus));`, []string{"function@5 value 6 to call by $bus"}},
		// The way to bind is read on the closure itself, not on the result of a call.
		{`$bus->add((new Auth())->bindTo($bus));`, []string{}},
		{`$bus->add(helper(1)->bindTo($bus));`, []string{}},
		{`$bus->add(helper(...)->bindTo($bus));`, []string{"function@3 value 6 to call by $bus"}},
		{`$bus->add($h);`, []string{"function@5 value 6 to call by $bus"}},
		{`$bus->add(new Auth());`, []string{"class@4 value 6 to call by $bus result"}},
		{`$bus->add(Auth::make());`, []string{"method@4 value 6 to call by $bus result"}},
		{`$bus->add(Auth::class);`, []string{"class@4 value 6 to call by $bus"}},
		{`$bus->add($m[Auth::class]);`, []string{"class@4 value 6 to call by $bus"}},
	} {
		t.Run(tc.form, func(t *testing.T) {
			if got := renderValueUses(valueUsesOf(t, map[string]string{"app.php": head + tc.form + "\n"})); !slices.Equal(got, tc.want) {
				t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

// TestValueUsesAssignedToField checks that a value assigned to a field of an object, or to
// an element of one, has that target as its receiver, without a call that gets it. A
// plain variable only names the value.
func TestValueUsesAssignedToField(t *testing.T) {
	const head = "<?php\n$bus = new Hub\\Bus();\nfunction helper($req) {}\nclass Guard {}\n"
	for _, tc := range []struct {
		form string
		want []string
	}{
		{`$bus->onError = helper(...);`, []string{"function@3 value 5 by $bus->onError?"}},
		{`$bus->handlers['x'] = helper(...);`, []string{"function@3 value 5 by $bus->handlers['x']?"}},
		{`class App { function setup() { $this->middleware[] = Guard::class; } }`, []string{"class@4 value 5 by $this->middleware[]?"}},
		{`class App { static $all; function setup() { self::$all = [Guard::class]; } }`, []string{"class@4 value 5 by self::$all?"}},
		{`$bus->hooks = [fn($r) => $r];`, []string{"inline@5 inline 5 by $bus->hooks?"}},
		{`$handlers = [helper(...)];`, []string{"function@3 value 5"}},
		{`$bus->onError ??= helper(...);`, []string{"function@3 value 5 by $bus->onError?"}},
	} {
		t.Run(tc.form, func(t *testing.T) {
			uses := valueUsesOf(t, map[string]string{"app.php": head + tc.form + "\n"})
			if got := renderValueUses(uses); !slices.Equal(got, tc.want) {
				t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
			for _, u := range uses.Uses {
				if u.HandedTo != "" {
					t.Errorf("handed to %q, want nothing: no call and no mark gets the value", u.HandedTo)
				}
			}
		})
	}
}

// TestValueUsesMarkHoldsValue checks that a class in the arguments of an attribute has the
// line and the receiver of the mark of the marked definition.
func TestValueUsesMarkHoldsValue(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{"app.php": `<?php
class Guard {}
#[Hub\Before(Guard::class)]
class Shop {}
`})
	var value, mark *parse.ValueUse
	for i, u := range uses.Uses {
		switch {
		case u.Definition.StartLine == 2 && u.Site == parse.SiteValue:
			value = &uses.Uses[i]
		case u.Definition.StartLine == 3 && u.Site == parse.SiteMark:
			mark = &uses.Uses[i]
		}
	}
	if value == nil || mark == nil {
		t.Fatalf("uses %v", renderValueUses(uses))
	}
	if value.Line != mark.Line || value.Receiver != `Hub\Before` || mark.Receiver != `Hub\Before` || value.HandedTo != parse.HandedMark || mark.HandedTo != parse.HandedMark {
		t.Errorf("value %+v\nmark %+v\nwant the same line, the receiver of the attribute and a mark that gets both", *value, *mark)
	}
}

// TestValueUsesObjectIsNoMethod checks that an object or a class is never read as one of
// its methods: a variable stands for a function only when its one assignment gives a
// closure, a callable array or a first-class callable.
func TestValueUsesObjectIsNoMethod(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{"app.php": `<?php
$bus = new Hub\Bus();
class Auth { function process($r, $n) {} }
class Sieve { function filter($r) {} }
function helper($req) {}
$mw = new Auth();
$bus->add($mw);
$f = new Sieve();
$bus->add($f);
$n = 'Auth';
$bus->add($n);
$bus->add('Auth');
$bus->add(new Auth());
$bus->add(Auth::class);
$h = [Auth::class, 'process'];
$bus->add($h);
$c = helper(...);
$bus->add($c);
$t = 'helper';
$bus->add($t);
`})
	want := []string{"class@3 value 13 to call by $bus result", "class@3 value 14 to call by $bus", "function@5 value 17", "function@5 value 18 to call by $bus",
		"function@5 value 20 to call by $bus text", "method@3 value 15", "method@3 value 16 to call by $bus"}
	if got := renderValueUses(uses); !slices.Equal(got, want) {
		t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestValueUsesHookFailure checks that a failure of the collection in a file leaves that
// file unread and does not reach the walk that the hook runs in.
func TestValueUsesHookFailure(t *testing.T) {
	inv, err := testInventory(phpFixture(t, map[string]string{"app.php": "<?php\nfunction show($r) {}\n$bus->before('show');\n"}))
	if err != nil {
		t.Fatal(err)
	}
	ph, err := openPHPSet(inv)
	if err != nil {
		t.Fatal(err)
	}
	defer ph.close()
	ph.values = &phpValues{}
	m := ph.modules["app.php"]
	var text *sitter.Node
	phpWalk(m.tree.RootNode(), func(n *sitter.Node) {
		if n.Kind() == "string" {
			text = n
		}
	})
	src := m.src
	m.src = nil // the text cannot be read: the collection fails at it
	ph.noteValue(m, text, "string")
	m.src = src
	if !slices.Equal(ph.values.uses.FilesUnread, []string{"app.php"}) || ph.values.uses.UnreadWhy["app.php"] != parse.UnreadFailed {
		t.Errorf("unread %v %v, want app.php as %s", ph.values.uses.FilesUnread, ph.values.uses.UnreadWhy, parse.UnreadFailed)
	}
}

// TestValueUsesWithEntry checks that a scan of one entry collects the uses of every file
// of the application, as a whole scan does. A file of tests is read when the report has
// an entry in it: in a whole scan each file that the server maps is an entry, and in a
// scan of one entry only that file is. The test without an entry is listed with its own
// reason and hides no use.
func TestValueUsesWithEntry(t *testing.T) {
	inv, err := testInventory(phpFixture(t, map[string]string{
		"lib.php":           "<?php\nfunction helper($req) {}\n",
		"app.php":           "<?php\n$bus->use(helper(...));\n",
		"far.php":           "<?php\n\n$queue->consume('jobs', helper(...));\n",
		"bad.php":           "<?php function (\n",
		"tests/BusTest.php": "<?php\n\n\n\n$bus->use(helper(...));\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	_, whole, err := RunWithValueUses(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, one, err := RunWithValueUses(inv, "app.php", nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"function@2 value 2 to call by $bus?", "function@2 value 3 to call by $queue?"}
	inTest := "function@2 value 5 to call by $bus?"
	if got := renderValueUses(one); !slices.Equal(got, want) || !slices.Equal(renderValueUses(whole), append(slices.Clone(want), inTest)) {
		t.Errorf("uses with the entry %v, whole %v, want %v and in the whole scan %s too", got, renderValueUses(whole), want, inTest)
	}
	if !slices.Equal(whole.FilesUnread, []string{"bad.php"}) || whole.UnreadWhy["bad.php"] != parse.UnreadSyntax {
		t.Errorf("whole: files unread %v %v, want bad.php with a syntax error only", whole.FilesUnread, whole.UnreadWhy)
	}
	if !slices.Equal(one.FilesUnread, []string{"bad.php", "tests/BusTest.php"}) || one.UnreadWhy["bad.php"] != parse.UnreadSyntax || one.UnreadWhy["tests/BusTest.php"] != parse.UnreadTestWithoutEntry {
		t.Errorf("entry: files unread %v %v, want bad.php with a syntax error and the test without an entry", one.FilesUnread, one.UnreadWhy)
	}
	for mode, uses := range map[string]parse.ValueUses{"entry": one, "whole": whole} {
		if got := uses.FilesHidingUsesOf("app.php"); !slices.Equal(got, []string{"bad.php"}) {
			t.Errorf("%s: files hiding uses of the application %v, want [bad.php]", mode, got)
		}
	}
}

// TestValueUsesExclusions checks that the three exclusions and the callbacks of the language
// give no line.
func TestValueUsesExclusions(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{"app.php": `<?php
namespace App;
use Other\Thing;
function run($x) { return $x; }
run(1);
$y = run(2);
$z = array_map('App\run', [1]);
usort($z, 'App\run');
$w = array_filter($z, function ($v) { return $v; });
`})
	if got := renderValueUses(uses); len(got) != 0 {
		t.Errorf("uses %v, want none: a definition, an import, a call and a callback of the language are no value", got)
	}
}

// TestValueUsesFilesUnread checks that a file the walk does not read is counted.
func TestValueUsesFilesUnread(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{"bad.php": "<?php function (\n", "good.php": "<?php function show($x) {}\n"})
	if !slices.Equal(uses.FilesUnread, []string{"bad.php"}) {
		t.Errorf("files unread %v, want [bad.php]", uses.FilesUnread)
	}
}

// TestValueUsesChangeNothing checks that the scan with the collection gives the same report.
func TestValueUsesChangeNothing(t *testing.T) {
	inv, err := testInventory(phpFixture(t, map[string]string{"app.php": `<?php
$bus = new Hub\Bus();
class Auth {
    public function check($req) { exec('ls ' . $req); }
}
function process($path) { exec('gzip ' . $path); }
$bus->before([new Auth(), 'check']);
$bus->use('process');
$bus->later(fn($d) => exec($d));
`}))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Run(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	with, uses, err := RunWithValueUses(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(uses.Uses) == 0 {
		t.Fatal("no uses collected")
	}
	a, _ := json.Marshal(plain)
	b, _ := json.Marshal(with)
	if string(a) != string(b) {
		t.Errorf("the report changed with the collection:\n%s\n---\n%s", a, b)
	}
}

// TestValueUsesFollowReport checks the one rule of the scope: a file in which the report
// has an entry is read by the collection, also when its path is that of a test, in a whole
// scan and in a scan of that file alike. A function that only a test defines resolves.
func TestValueUsesFollowReport(t *testing.T) {
	inv, err := testInventory(phpFixture(t, map[string]string{
		"tests/app.php": "<?php\nfunction helper($req) {}\nclass Guard { public function check($req) {} }\n$bus->before(helper(...));\n$bus->before([Guard::class, 'check']);\necho $_GET['q'];\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"function@2 value 4 to call by $bus?", "method@3 value 5 to call by $bus?"}
	for _, entry := range []string{"", "tests/app.php"} {
		report, uses, err := RunWithValueUses(inv, entry, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(report.Entries) != 1 || report.Entries[0].Location.Span.File != "tests/app.php" {
			t.Fatalf("entry %q: entries %+v, want the file entry of tests/app.php", entry, report.Entries)
		}
		if got := renderValueUses(uses); !slices.Equal(got, want) {
			t.Errorf("entry %q: uses %v, want %v", entry, got, want)
		}
		if len(uses.FilesUnread) != 0 {
			t.Errorf("entry %q: files unread %v %v, want none: the report reads the file", entry, uses.FilesUnread, uses.UnreadWhy)
		}
	}
}

// TestValueUsesTestWithoutEntry checks the limit of the scope in a whole scan. In a project
// whose server maps one folder only, a file of tests outside of it is no entry of the
// report, so the collection does not read it: what it hands over is not read. The file is
// listed with its reason, and it hides no use of the application.
func TestValueUsesTestWithoutEntry(t *testing.T) {
	inv, err := testInventory(phpFixture(t, map[string]string{
		"composer.json":     `{"require":{"symfony/framework-bundle":"7"}}`,
		"src/lib.php":       "<?php\nfunction helper($req) {}\n",
		"public/index.php":  "<?php\n\n$bus->use(helper(...));\n",
		"tests/BusTest.php": "<?php\n\n\n\n$bus->use(helper(...));\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	report, uses, err := RunWithValueUses(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Entries) != 1 || report.Entries[0].Location.Span.File != "public/index.php" {
		t.Fatalf("entries %+v, want the file entry of public/index.php", report.Entries)
	}
	if got, want := renderValueUses(uses), []string{"function@2 value 3 to call by $bus?"}; !slices.Equal(got, want) {
		t.Errorf("uses %v, want %v: the test has no entry", got, want)
	}
	if !slices.Equal(uses.FilesUnread, []string{"tests/BusTest.php"}) || uses.UnreadWhy["tests/BusTest.php"] != parse.UnreadTestWithoutEntry {
		t.Errorf("files unread %v %v, want tests/BusTest.php as %s", uses.FilesUnread, uses.UnreadWhy, parse.UnreadTestWithoutEntry)
	}
	if got := uses.FilesHidingUsesOf("public/index.php", "src/lib.php"); len(got) != 0 {
		t.Errorf("files hiding uses of the application %v, want none", got)
	}
}

// TestValueUsesEntryInTestPath checks the rule for an entry in a file of tests whose other
// code is in a second file of tests: a scan of that entry reads the first file only. The
// class that the entry hands over is defined in the second file, with its base, and that
// file is not read. For the entry and for that definition it is a file that hides a use;
// for the application it is not.
func TestValueUsesEntryInTestPath(t *testing.T) {
	inv, err := testInventory(phpFixture(t, map[string]string{
		"src/lib.php":         "<?php\nfunction helper($req) {}\n",
		"tests/app.php":       "<?php\nrequire 'FakeGuard.php';\n$bus->before([FakeGuard::class, 'check']);\necho $_GET['q'];\n",
		"tests/FakeGuard.php": "<?php\nclass FakeGuard extends Base { public function check($req) {} }\n$bus->later([FakeGuard::class, 'check']);\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	report, uses, err := RunWithValueUses(inv, "tests/app.php", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Entries) != 1 || report.Entries[0].Location.Span.File != "tests/app.php" {
		t.Fatalf("entries %+v, want the file entry of tests/app.php", report.Entries)
	}
	// The line of the entry names the method by its class, and the reader resolves it into
	// the unread file. The line there and the base of the class are not collected.
	if got, want := renderValueUses(uses), []string{"method@2 value 3 to call by $bus?"}; !slices.Equal(got, want) || uses.Uses[0].Definition.File != "tests/FakeGuard.php" || uses.Uses[0].Line.File != "tests/app.php" {
		t.Errorf("uses %v, want %v: the method of tests/FakeGuard.php at the line of tests/app.php", got, want)
	}
	if !slices.Equal(uses.FilesUnread, []string{"tests/FakeGuard.php"}) || uses.UnreadWhy["tests/FakeGuard.php"] != parse.UnreadTestWithoutEntry {
		t.Fatalf("files unread %v %v, want tests/FakeGuard.php as %s", uses.FilesUnread, uses.UnreadWhy, parse.UnreadTestWithoutEntry)
	}
	for _, file := range []string{"tests/app.php", "tests/FakeGuard.php"} {
		if got := uses.FilesHidingUsesOf(file); !slices.Equal(got, []string{"tests/FakeGuard.php"}) {
			t.Errorf("files hiding uses of %s %v, want [tests/FakeGuard.php]", file, got)
		}
	}
	if got := uses.FilesHidingUsesOf("src/lib.php"); len(got) != 0 {
		t.Errorf("files hiding uses of the application %v, want none", got)
	}
}

// registrationFactsOf scans files with the collection switched on and asks, while the files
// are open, whether the project calls each definition that has a use. called is keyed by
// "<file>:<line>" of the definition.
func registrationFactsOf(t *testing.T, files map[string]string) (parse.ValueUses, map[string]bool) {
	t.Helper()
	inv, err := testInventory(phpFixture(t, files))
	if err != nil {
		t.Fatal(err)
	}
	asked := map[string]bool{}
	_, uses, err := runValueUses(inv, "", nil, func(_ *analysis.AnalysisReport, uses *parse.ValueUses, called func(def, line analysis.Span) bool) {
		for _, u := range uses.Uses {
			asked[fmt.Sprintf("%s:%d", u.Definition.File, u.Definition.StartLine)] = called(u.Definition, analysis.Span{})
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	return uses, asked
}

// renderUseFacts writes each use that step 06 marks as "<kind>@<line> <line> [cond] [package]".
func renderUseFacts(uses parse.ValueUses) []string {
	out := []string{}
	for _, u := range uses.Uses {
		s := fmt.Sprintf("%s@%d %d", u.DefinitionKind, u.Definition.StartLine, u.Line.StartLine)
		if u.Conditional {
			s += " cond"
		}
		if u.ReceiverPackage {
			s += " package"
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// renderCallValues writes each value as "<kind> <line> by <receiver> [of <file>:<line>]
// [cond]": "of" is the binding of an object handed over.
func renderCallValues(uses parse.ValueUses) []string {
	out := []string{}
	for _, v := range uses.Values {
		s := fmt.Sprintf("%s %s:%d by %s", v.Kind, v.Line.File, v.Line.StartLine, v.Receiver)
		if v.Object != nil {
			s += fmt.Sprintf(" of %s:%d", v.Object.File, v.Object.StartLine)
		}
		if v.Conditional {
			s += " cond"
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// TestValueUsesForRegistrations checks each fact that step 06 adds to the collection
// (06 section 2, step 0 of section 8): whether a line stands in a branch, a loop or an
// exception handler; a receiver that is a name of a package; the values on calls that name
// no definition; whether the project calls a definition; one object across files. A PHP
// variable of another file has no binding (328 part 2 A), so the object across files is a
// class: Hub::attach in two files is one object.
func TestValueUsesForRegistrations(t *testing.T) {
	t.Run("conditional", func(t *testing.T) {
		uses, _ := registrationFactsOf(t, map[string]string{"app.php": `<?php
class H {
    public static function a($r) {}
    public static function b($r) {}
    public static function c($r) {}
    public static function d($r) {}
    public static function e($r) {}
}
$bus = new Bus();
if (getenv('X')) { $bus->before([H::class, 'a']); }
$bus->before([H::class, 'b']);
foreach ([1] as $x) { $bus->before([H::class, 'c']); }
try { run(); } catch (Exception $err) { $bus->before([H::class, 'd']); }
$bus->before(getenv('X') ? [H::class, 'e'] : [H::class, 'b']);
function setup($bus) {
    if (getenv('X')) { run(); }
    $bus->before([H::class, 'a']);
}
$y = getenv('X') ? $bus->before([H::class, 'c']) : null;
`})
		want := []string{"method@3 10 cond", "method@3 17", "method@4 11", "method@4 14", "method@5 12 cond", "method@5 19 cond", "method@6 13 cond", "method@7 14"}
		if got := renderUseFacts(uses); !slices.Equal(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	})
	t.Run("receiver of a package", func(t *testing.T) {
		uses, _ := registrationFactsOf(t, map[string]string{"app.php": `<?php
namespace App;
use Quillwire\Guarded;
class AdminGuard {}
class H { public static function h($r) {} }
#[Guarded(AdminGuard::class)]
class Reports {}
function install($app) {
    $app->before([H::class, 'h']);
}
$bus = new \Quillwire\Pipeline();
$bus->before([H::class, 'h']);
`})
		want := []string{"class@4 6 package", "class@6 6 package", "method@5 12", "method@5 9"}
		if got := renderUseFacts(uses); !slices.Equal(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	})
	t.Run("values that name no definition", func(t *testing.T) {
		uses, _ := registrationFactsOf(t, map[string]string{"index.php": `<?php
use Vendor\Cors;
class H { public static function h($r) {} public static function l($r) {} }
$bus = new Bus();
$bus->route('/x', [H::class, 'h']);
$bus->use(new Cors());
$bus->use(cors_handler());
$hooks = make_hooks();
$bus->use($hooks);
$bus->use(...$hooks);
$sub = new Router();
$sub->get('/l', [H::class, 'l']);
$bus->mount('/o', $sub);
$bus->run(['debug' => true], 8000);
$bus->use([H::class, 'h']);
$bus->use(function ($r) { return $r; });
$bus->use($_GET['m']);
$other = new Other();
$other->attach($sub);
if (getenv('X')) { $bus->use(Cors::strict()); }
`})
		want := []string{"object index.php:13 by $bus of index.php:11", "object index.php:19 by $other of index.php:11", "package index.php:20 by $bus cond",
			"package index.php:6 by $bus", "package index.php:7 by $bus", "unresolved index.php:10 by $bus", "unresolved index.php:17 by $bus", "unresolved index.php:9 by $bus"}
		if got := renderCallValues(uses); !slices.Equal(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	})
	t.Run("one object across files", func(t *testing.T) {
		uses, _ := registrationFactsOf(t, map[string]string{
			"a.php":   "<?php\nHub::attach([H::class, 'a']);\n",
			"b.php":   "<?php\nHub::attach([H::class, 'b']);\n",
			"hub.php": "<?php\nclass Hub { public static function attach($f) {} }\n",
			"h.php":   "<?php\nclass H {\n    public static function a($r) {}\n    public static function b($r) {}\n}\n",
		})
		var at []analysis.Span
		for _, u := range uses.Uses {
			if u.ReceiverAt != nil {
				at = append(at, *u.ReceiverAt)
			}
		}
		if len(at) != 2 || at[0] != at[1] || at[0].File != "hub.php" {
			t.Errorf("receivers %v, want one class in hub.php twice", at)
		}
	})
	t.Run("called or never called", func(t *testing.T) {
		_, called := registrationFactsOf(t, map[string]string{"app.php": `<?php
function f() {}
function g() {}
class C {}
class D {}
class E {
    public function m() {}
}
class H {
    public function n() {}
}
function run($x) { $x->m(); }
f();
new C();
$bus = new Bus();
$bus->before('f', 'g', C::class, D::class, [E::class, 'm'], [H::class, 'n']);
`})
		want := map[string]bool{"app.php:2": true, "app.php:3": false, "app.php:4": true, "app.php:5": false, "app.php:7": true, "app.php:10": false}
		for at, w := range want {
			if got, ok := called[at]; !ok || got != w {
				t.Errorf("%s called %v (asked %v), want %v", at, got, ok, w)
			}
		}
	})
}
