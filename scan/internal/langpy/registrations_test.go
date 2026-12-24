package langpy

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

// TestRegistrationFullNames is step 06's full name in text (06.2): the dotted module path
// of a file and the name, in a list of strings, gives a use of the one definition it names;
// an equal word that is no full name, a name of no definition, a docstring and a name that
// two definitions share give none.
func TestRegistrationFullNames(t *testing.T) {
	uses, _ := registrationFactsOf(t, map[string]string{
		"settings.py":            "MIDDLEWARE = [\n    'accounts.middleware.Trace',\n    'accounts.middleware.check_token',\n    'accounts.middleware.Trace.process',\n    'Trace',\n    'accounts.middleware.missing',\n    'django.middleware.common.CommonMiddleware',\n]\n'accounts.middleware.Trace'\nSHARED = ['shared.run']\n",
		"accounts/__init__.py":   "",
		"accounts/middleware.py": "class Trace:\n    def process(self, request):\n        return request\n\ndef check_token(request):\n    return request\n",
		"shared.py":              "def run():\n    pass\n",
		"src/shared.py":          "def run():\n    pass\n",
	})
	want := []string{"settings.py:2 (1) class@accounts/middleware.py:1", "settings.py:3 (1) function@accounts/middleware.py:5", "settings.py:4 (1) method@accounts/middleware.py:2"}
	if got := renderTextUses(uses); !slices.Equal(got, want) {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// TestRegistrationFullNamesDeclarationWithoutAValue is a name with a type and no value
// (x: str), which binds nothing in Python: a scan of it ended in a panic. It is in no
// table, and it does not take away the value that the name had.
func TestRegistrationFullNamesDeclarationWithoutAValue(t *testing.T) {
	files := map[string]string{
		"settings.py":            "MIDDLEWARE = ['accounts.middleware.check_token']\nMIDDLEWARE: list[str]\n",
		"accounts/__init__.py":   "",
		"accounts/middleware.py": "name: str\n\ndef check_token(request):\n    return request\n",
	}
	uses, _ := registrationFactsOf(t, files)
	want := []string{"settings.py:1 (1) function@accounts/middleware.py:3"}
	if got := renderTextUses(uses); !slices.Equal(got, want) {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}
