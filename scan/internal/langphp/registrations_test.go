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
