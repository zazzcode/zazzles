package judge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// phpNamedFileSource holds the three file calls known by their name, a file call of PHP
// itself, a redirect known by its name and a command, which keep their requests.
const phpNamedFileSource = `<?php
exec('ls ' . $_GET['d']);
$raw = file_get_contents('/data/' . $_GET['g']);
File::put($_GET['f'], 'x');
$s = new LazyOpenStream('/data/' . $_GET['s'], 'r');
if (isset($_GET['n'])) {
    redirect($_GET['next']);
}
response()->download('/data/' . $_GET['p']);
`

// phpNamedFileOthers pins the Gemini request of every other record of the source, by its
// kind, contract and line, as it was before the file question was added: the question
// changes no other request.
var phpNamedFileOthers = map[string]string{
	"command_execution_candidate php-program-execution-v1 2": "e74fbc7f8cc81a949c3fcb5335e26e3d627e70cf75af08a541210a81b2956c0b",
	"path_traversal_candidate php-filesystem-v1 3":           "4c13e2daebcf0ae978774454e486d96971507ef5c062d088746b4b877c48e783",
	"open_redirect_candidate named-redirect-v1 7":            "4d3dc7f4224d9ba1a29441ae2d315d2c361222c9d8179bf061ba0361fc4c4f57",
}

func phpNamedFileUses(t *testing.T) []analysis.CandidateUse {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "f.php"), []byte(phpNamedFileSource), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	var out []analysis.CandidateUse
	for _, u := range r.Uses {
		if u.Kind != "input_validation_candidate" {
			out = append(out, u)
		}
	}
	return out
}

func phpRecordKey(u analysis.CandidateUse) string {
	return fmt.Sprintf("%s %s %d", u.Kind, contractOf(u), u.Sink.Span.StartLine)
}

// The request of a PHP file call known by its name asks whether the call uses a file at the
// operand, with the code that it names, for every provider; every other request keeps its
// bytes.
func TestPHPNamedFileQuestionIsAdded(t *testing.T) {
	uses := phpNamedFileUses(t)
	files := 0
	for _, u := range uses {
		if contractOf(u) == analysispacks.PHPNamedFileContract {
			files++
		}
	}
	if files != 3 {
		t.Fatalf("%d records of %s, want 3", files, analysispacks.PHPNamedFileContract)
	}
	for provider, model := range map[string]string{"openai": "gpt-6-luna", "gemini": "", "jev": "jev-1.14.0"} {
		c, err := New(provider, model, "key")
		if err != nil {
			t.Fatal(err)
		}
		for _, u := range uses {
			p, err := c.payload(u)
			if err != nil {
				t.Fatalf("%s %s: %v", provider, phpRecordKey(u), err)
			}
			if contractOf(u) != analysispacks.PHPNamedFileContract {
				sum := sha256.Sum256(p)
				if want, ok := phpNamedFileOthers[phpRecordKey(u)]; provider == "gemini" && (!ok || want != hex.EncodeToString(sum[:])) {
					t.Errorf("the request of %s changed: %s, want %q", phpRecordKey(u), hex.EncodeToString(sum[:]), want)
				}
				if strings.Contains(string(p), "uses_file_path") {
					t.Errorf("%s: the request of %s asks about a file", provider, phpRecordKey(u))
				}
				continue
			}
			var body map[string]any
			if err := json.Unmarshal(p, &body); err != nil {
				t.Fatal(err)
			}
			text, _ := body["input"].(string)
			if provider == "jev" {
				text, _ = body["state"].(string)
			}
			var input struct {
				Named map[string]string `json:"named_operation"`
			}
			if err := json.Unmarshal([]byte(text), &input); err != nil {
				t.Fatalf("%s: the input is no longer JSON: %v", provider, err)
			}
			if input.Named["code"] == "" || input.Named["code"] != shortText(u.Sink, maxNamedCode) {
				t.Errorf("%s %s: named_operation %v, sink %q", provider, phpRecordKey(u), input.Named, u.Sink.Text)
			}
			asked, _ := json.Marshal(body["questions"])
			for _, w := range []string{namedQuestion, `"uses_file_path"`, `"` + analysispacks.NotThisOperation + `"`, `"` + analysispacks.OperationUnknown + `"`, "file in the file system", "storage service"} {
				if !strings.Contains(string(asked), w) {
					t.Errorf("%s %s: the questions lack %s", provider, phpRecordKey(u), w)
				}
			}
			if got := requestQuestions(u, p); !slices.ContainsFunc(got, func(q question) bool { return q.name == namedQuestion }) {
				t.Errorf("%s %s: the answer to the question would not be read", provider, phpRecordKey(u))
			}
		}
	}
	if len(phpNamedFileOthers) != len(uses)-files {
		t.Errorf("%d pinned requests for %d other records", len(phpNamedFileOthers), len(uses)-files)
	}
}

// phpFileStub answers the path questions as for an unguarded path, every other family
// question with its first choice, and the question about the operation with answer at
// probability p.
func phpFileStub(t *testing.T, answer string, p float64) *httptest.Server {
	family := map[string]string{"path_traversal": "vulnerable", "containment_control": "none", "protection_coverage": "incomplete"}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Questions map[string]struct{ Criteria map[string]string }
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		answers := map[string]any{}
		for name, q := range body.Questions {
			values := []string{}
			for value := range q.Criteria {
				values = append(values, value)
			}
			slices.Sort(values)
			choice, score := values[0], 1.0
			if v, ok := family[name]; ok {
				choice = v
			}
			if name == namedQuestion {
				choice, score = answer, p
			}
			probabilities := map[string]float64{}
			for _, value := range values {
				probabilities[value] = (1 - score) / float64(len(values)-1)
			}
			probabilities[choice] = score
			answers[name] = map[string]any{"type": "choice", "choice": choice, "probabilities": probabilities}
		}
		json.NewEncoder(w).Encode(map[string]any{"answers": answers})
	}))
}

// The answer about a PHP file call decides as for the other named contracts: the file use keeps
// the family's status, a sure "no" gives Not Applicable, and unknown or a weak "no" Review. The
// replayed response gives the same status, and nothing is Protected.
func TestPHPNamedFileAnswer(t *testing.T) {
	var files []analysis.CandidateUse
	for _, u := range phpNamedFileUses(t) {
		if contractOf(u) == analysispacks.PHPNamedFileContract {
			files = append(files, u)
		}
	}
	if len(files) != 3 {
		t.Fatalf("%d records of %s, want 3", len(files), analysispacks.PHPNamedFileContract)
	}
	for _, tc := range []struct {
		answer      string
		probability float64
		want        string
	}{
		{"uses_file_path", .97, "confirmed_vulnerability"},
		{analysispacks.NotThisOperation, .97, "not_applicable"},
		{analysispacks.NotThisOperation, .8, "needs_evidence"},
		{analysispacks.OperationUnknown, .97, "needs_evidence"},
	} {
		server := phpFileStub(t, tc.answer, tc.probability)
		c, err := New("gemini", "", "key")
		if err != nil {
			t.Fatal(err)
		}
		c.UseEndpoint(server.URL, server.Client())
		for _, u := range files {
			a, trace := c.AssessTrace(context.Background(), u)
			for name, got := range map[string]analysis.Assessment{"scan": a, "replay": c.Replay(u, trace)} {
				r, ok := namedAnswer(got)
				if got.Status != "completed" || !ok || r.Answer != tc.answer || r.QuestionVersion != analysispacks.NamedOperationVersion || got.FindingStatus != tc.want {
					t.Errorf("%s %s with %s at %.2f: %s %s %q, resolution %+v", name, phpRecordKey(u), tc.answer, tc.probability, got.Status, got.FindingStatus, got.Reason, r)
				}
				if got.FindingStatus == "protected_for_claim" || got.Protection == "protected" {
					t.Errorf("%s %s with %s: Protected", name, phpRecordKey(u), tc.answer)
				}
				if tc.want == "needs_evidence" && !slices.ContainsFunc(got.BlockingGaps, func(g analysis.Gap) bool { return g.Kind == analysis.OperationFromName }) {
					t.Errorf("%s %s with %s names no limit: %+v", name, phpRecordKey(u), tc.answer, got.BlockingGaps)
				}
			}
		}
		server.Close()
	}
}
