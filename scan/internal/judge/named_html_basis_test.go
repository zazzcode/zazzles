package judge

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// namedHTMLUses returns the records of the contract of HTML known by its name in a project
// of the given files.
func namedHTMLUses(t *testing.T, files map[string]string) []analysis.CandidateUse {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	var out []analysis.CandidateUse
	for _, u := range r.Uses {
		if contractOf(u) == analysispacks.NamedHTMLContract {
			out = append(out, u)
		}
	}
	return out
}

// The question about HTML, and the contract text in the guidance and in the record, say that
// the framework is not known only for a record whose route is known by its form. A record of
// plain PHP, where a call named after a response gets the markup, is told so in both; the
// requests of Python and of a PHP route found by its form keep their bytes.
func TestNamedHTMLBasisFollowsTheGap(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	unknownFramework := "The handler belongs to a framework that the scanner does not know."
	byName := "a call named after a response gets it and it holds markup"
	unknownContract := "The handler of a framework that the scanner does not know returns text with HTML markup"
	byNameContract := "A call named after a response gets text with HTML markup."
	for name, tc := range map[string]struct {
		files  map[string]string
		digest string // the Gemini request before the change, "" for a record whose request changes
	}{
		"python, unknown framework": {map[string]string{"site.py": namedSources["site.py"]}, "426aa47cb0df51b894e2532a3ef412ba7780a11d500d64adcc898f5fd6e37548"},
		"php, route by its form":    {map[string]string{"a.php": "<?php\n$app->get('/a', function ($r, $res) {\n    $res->getBody()->write('<b>' . $r->get('n') . '</b>');\n    return $res;\n});\n"}, "93e538757c91877b7fb97adbf963f0750afb5a6250efad4100886824b189191e"},
		"php, plain":                {map[string]string{"a.php": "<?php\necho new HtmlResponse('<b>' . $_GET['n'] . '</b>');\n"}, ""},
	} {
		uses := namedHTMLUses(t, tc.files)
		if len(uses) != 1 {
			t.Fatalf("%s: %d records of %s", name, len(uses), analysispacks.NamedHTMLContract)
		}
		p, err := c.payload(uses[0])
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(p)
		text := string(p)
		switch {
		case tc.digest != "" && hex.EncodeToString(sum[:]) != tc.digest:
			t.Errorf("%s: the request changed: %s", name, hex.EncodeToString(sum[:]))
		case tc.digest != "" && !strings.Contains(text, unknownFramework):
			t.Errorf("%s: the question does not say that the framework is not known", name)
		case tc.digest == "" && (strings.Contains(text, unknownFramework) || !strings.Contains(text, byName)):
			t.Errorf("%s: the question gives the wrong basis", name)
		case tc.digest != "" && strings.Count(text, unknownContract) != 2:
			t.Errorf("%s: the guidance and the record do not both say that the framework is not known", name)
		case tc.digest == "" && (strings.Contains(text, unknownContract) || strings.Count(text, byNameContract) != 2):
			t.Errorf("%s: the contract text of the guidance or of the record is wrong: %d of 2", name, strings.Count(text, byNameContract))
		}
	}
}
