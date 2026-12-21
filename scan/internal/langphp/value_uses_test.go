package langphp

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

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

// renderValueUses writes each use as "<kind>@<line> <site> <line> [by <receiver>[?]] [result]":
// a receiver with "?" has no binding that the reader resolves.
func renderValueUses(uses parse.ValueUses) []string {
	out := []string{}
	for _, u := range uses.Uses {
		s := fmt.Sprintf("%s@%d %s %d", u.DefinitionKind, u.Definition.StartLine, u.Site, u.Line.StartLine)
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
`, []string{"function@3 value 4 by $bus", "function@3 value 5 by $bus"}},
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
`, []string{"method@4 value 11 by $bus", "method@4 value 12 by $bus", "method@4 value 14 by $bus", "method@4 value 7 by $bus", "method@4 value 8 by $bus"}},
		{"class in a list, an attribute, a base list and implements", `<?php
$bus = new Hub\Bus();
interface Checker {}
class Guard {}
class Admin extends Guard implements Checker {
    #[UseGuard(Guard::class)]
    public function run($req) {}
}
$bus->attach([Guard::class]);
`, []string{"class@3 value 5", "class@4 value 5", "class@4 value 6", "class@4 value 9 by $bus", "class@5 base 5", "class@5 base 5", "method@6 base 5", "method@6 base 5", "method@6 mark 6 by UseGuard?"}},
		{"called factory and a new object handed over", `<?php
$bus = new Hub\Bus();
function limit($n) { return $n; }
class Guard {}
$bus->use(limit(10));
$bus->attach([new Guard()]);
$x = limit(5);
limit(3);
$g = new Guard();
`, []string{"class@4 value 6 by $bus result", "function@3 value 5 by $bus result"}},
		{"closure and arrow function", `<?php
$bus = new Hub\Bus();
$bus->before(function ($req) { return $req; });
$bus->after(fn($req) => $req);
$all = array_map(fn($x) => $x, [1]);
`, []string{"inline@3 inline 3 by $bus", "inline@4 inline 4 by $bus"}},
		{"closure named by a variable", `<?php
$bus = new Hub\Bus();
$h = function ($req) { return $req; };
$bus->before($h);
`, []string{"function@3 value 4 by $bus"}},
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
`, []string{"function@2 value 10 by $b?", "function@2 value 3 by $server", "function@2 value 7 by $this->bus?", "function@2 value 8 by Pipeline?"}},
		{"mark through an attribute", `<?php
#[Before]
function check_token($req) {}
`, []string{"function@2 mark 2 by Before?"}},
		{"mark on the class", `<?php
#[Controller]
class Pay {
    public function pay($req) {}
}
`, []string{"class@2 mark 2 by Controller?", "method@4 mark 2 by Controller?"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := renderValueUses(valueUsesOf(t, map[string]string{"app.php": tc.code})); !slices.Equal(got, tc.want) {
				t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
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
