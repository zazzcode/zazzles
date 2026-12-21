package langphp

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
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
`, []string{"function@2 value 10 to call by $b? text", "function@2 value 3 to call by $server text", "function@2 value 7 to call by $this->bus? text", "function@2 value 8 to call by Pipeline? text"}},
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
// of the project, as a whole scan does.
func TestValueUsesWithEntry(t *testing.T) {
	inv, err := testInventory(phpFixture(t, map[string]string{
		"lib.php": "<?php\nfunction helper($req) {}\n",
		"app.php": "<?php\n$bus->use(helper(...));\n",
		"far.php": "<?php\n\n$queue->consume('jobs', helper(...));\n",
		"bad.php": "<?php function (\n",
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
	if got := renderValueUses(one); !slices.Equal(got, want) || !slices.Equal(renderValueUses(whole), want) {
		t.Errorf("uses with the entry %v, whole %v, want %v", got, renderValueUses(whole), want)
	}
	if !slices.Equal(one.FilesUnread, []string{"bad.php"}) {
		t.Errorf("files unread %v, want [bad.php]", one.FilesUnread)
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
