package langphp

import (
	"fmt"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// renderTextUses writes each use of a full name in text as "<file>:<line of the value>
// (<line>) <kind>@<file>:<line>": the line of a use is its whole statement (328 D4).
func renderTextUses(uses parse.ValueUses) []string {
	out := []string{}
	for _, u := range uses.Uses {
		if u.Site == parse.SiteText {
			out = append(out, fmt.Sprintf("%s:%d (%d) %s@%s:%d", u.Value.File, u.Value.StartLine, u.Line.StartLine, u.DefinitionKind, u.Definition.File, u.Definition.StartLine))
		}
	}
	slices.Sort(out)
	return out
}

// TestRegistrationFullNames is step 06's full name in text (06.2): the namespaced name of a
// class in a list of strings gives a use of the one class it names; an equal word that is
// no full name and a name of no class of the project give none. A text that names a
// function or a method ('App\Http\Guard::handle') is read by 328 already, as a value.
func TestRegistrationFullNames(t *testing.T) {
	uses, _ := registrationFactsOf(t, map[string]string{
		"config.php":    "<?php\nreturn [\n    'middleware' => [\n        'App\\Http\\Guard',\n        '\\App\\Http\\Trace',\n        'Guard',\n        'App\\Http\\Missing',\n        'Vendor\\Pkg\\Cors',\n    ],\n];\n",
		"src/Guard.php": "<?php\nnamespace App\\Http;\n\nclass Guard\n{\n    public function handle($request) { return $request; }\n}\n",
		"src/Trace.php": "<?php\nnamespace App\\Http;\n\nclass Trace\n{\n    public function handle($request) { return $request; }\n}\n",
	})
	want := []string{"config.php:4 (2) class@src/Guard.php:4", "config.php:5 (2) class@src/Trace.php:4"}
	if got := renderTextUses(uses); !slices.Equal(got, want) {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// TestRegistrationsBesideAGroupBody: a closure that registers routes in a class is no entry,
// so the span rule ("inside a class whose methods are entries, its marks only") does not drop
// the other registration lines of that class.
func TestRegistrationsBesideAGroupBody(t *testing.T) {
	inv, err := testInventory(phpFixture(t, map[string]string{
		"src/H.php":    "<?php\nclass H { public static function a($r) {} }\nclass Hub { public static function attach($f) {} }\n",
		"src/boot.php": "<?php\nHub::attach(ArticlesService::class);\n",
		"src/Svc.php":  "<?php\nclass ArticlesService {\n    public function routes() {\n        Hub::attach([H::class, 'a']);\n        Gate::scope('/', function ($routes) {\n            $routes->connect('/articles', ['target' => 'articles']);\n        });\n    }\n}\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	r, g, err := RunWithRegistrations(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range r.Entries {
		if e.HTTP != nil && e.HTTP.Framework == generalFramework {
			t.Errorf("entry %q, want no route: the closure is a group body", e.Name)
		}
	}
	var lines []string
	for _, row := range g.Rows {
		lines = append(lines, fmt.Sprintf("%s:%d", row.Line.File, row.Line.StartLine))
	}
	if !slices.Contains(lines, "src/Svc.php:4") {
		t.Errorf("rows at %q, want the line beside the group body, src/Svc.php:4", lines)
	}
}

func TestCallbackNameNeedsARegisteredObject(t *testing.T) {
	inv, err := testInventory(phpFixture(t, map[string]string{"index.php": `<?php
use Slim\Factory\AppFactory;
$api = AppFactory::create();
$other = new Other();
function check($req) { return $req; }
$api->hook('check');
$other->hook('check');
$api->hook('missing');
$api->get('/', function ($req, $res) { return $res; });
$api->run();
`}))
	if err != nil {
		t.Fatal(err)
	}
	_, g, err := RunWithRegistrations(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	var lines []int
	for _, row := range g.Rows {
		if row.Definition.StartLine == 5 {
			lines = append(lines, row.Line.StartLine)
		}
	}
	if !slices.Equal(lines, []int{6}) {
		t.Fatal(lines)
	}
}
