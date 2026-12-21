package cli

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// checkProtectionAnswers requires the saved answer of every record's check,
// equal to scanmeaning.ProtectionAnswer for its assessment and the outcome of
// the use's own finding, and returns the answers by the sink line of the use.
func checkProtectionAnswers(t *testing.T, name string, raw []byte) map[string]string {
	t.Helper()
	r, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if n := bytes.Count(raw, []byte(`"protection_answer"`)); n != len(r.Uses) {
		t.Errorf("%s: %d saved answers for %d records", name, n, len(r.Uses))
	}
	findings := map[string]analysis.Finding{}
	for _, f := range r.Findings {
		findings[f.UseID] = f
	}
	at := map[string]string{}
	for _, u := range r.Uses {
		a := u.Assessment
		want, _ := scanmeaning.ProtectionAnswer(a.Status, a.Protection, analysis.OutcomeOf(findings[u.ID]))
		if a.ProtectionAnswer != want {
			t.Errorf("%s: %s saves %q, want %q", name, u.ID, a.ProtectionAnswer, want)
		}
		at[filepath.Base(u.Sink.Span.File)+":"+findings[u.ID].Status] = a.ProtectionAnswer
	}
	return at
}

// TestFreshProtectionAnswer is 350.15 on real scans: every assessment of a
// fresh scan, without a model and with a local stub, saves the answer of its
// check, from the final status of its own finding. A record that the scanner
// settled as Protected without a request protects; an exposure that a rule
// proved without a request is not judged.
func TestFreshProtectionAnswer(t *testing.T) {
	for run, want := range map[string]map[string]string{
		"free": {
			"server.js:protected_for_claim":    "protects",
			"trace.js:confirmed_data_exposure": "not_judged",
			"server.js:poor_practice":          "not_judged",
			"server.js:needs_review":           "not_judged",
		},
		"judged": {
			"trace.js:confirmed_data_exposure":  "does_not_protect",
			"server.js:needs_evidence":          "not_judged",
			"server.js:confirmed_vulnerability": "does_not_protect",
		},
	} {
		t.Run(run, func(t *testing.T) {
			findings, _ := scanExposureFixture(t, run)
			got := checkProtectionAnswers(t, run, findings)
			for key, answer := range want {
				if got[key] != answer {
					t.Errorf("%s: %q, want %q (all: %v)", key, got[key], answer, got)
				}
			}
		})
	}
}

// TestSARIFAssessmentIsTheSavedOne pins what SARIF holds of the answer. Each
// result's scan.assessment property is a copy of the saved assessment of the
// result's use, so in the SARIF of a fresh scan it holds protection_answer
// with the saved word, and it holds nothing that the saved assessment does
// not. SARIF derives nothing here: exported from a report without the key,
// the property has none.
func TestSARIFAssessmentIsTheSavedOne(t *testing.T) {
	// assessments reads each result's use and scan.assessment.
	type result struct {
		use        string
		assessment map[string]any
	}
	assessments := func(t *testing.T, sarif []byte) []result {
		t.Helper()
		var log struct {
			Runs []struct {
				Results []struct {
					Properties struct {
						UseID      string         `json:"scan.useId"`
						Assessment map[string]any `json:"scan.assessment"`
					} `json:"properties"`
				} `json:"results"`
			} `json:"runs"`
		}
		if err := json.Unmarshal(sarif, &log); err != nil || len(log.Runs) != 1 {
			t.Fatalf("SARIF: %d runs, %v", len(log.Runs), err)
		}
		var out []result
		for _, r := range log.Runs[0].Results {
			out = append(out, result{r.Properties.UseID, r.Properties.Assessment})
		}
		return out
	}
	export := func(t *testing.T, findings []byte) []byte {
		t.Helper()
		path := filepath.Join(t.TempDir(), "findings.json")
		if err := os.WriteFile(path, findings, 0600); err != nil {
			t.Fatal(err)
		}
		var out, stderr bytes.Buffer
		if code := Run([]string{"--export-sarif", path}, &out, &stderr); code != 0 {
			t.Fatalf("--export-sarif exit %d: %s", code, &stderr)
		}
		return out.Bytes()
	}
	for _, run := range []string{"free", "judged"} {
		t.Run(run, func(t *testing.T) {
			findings, _, bundle := scanExposureBundle(t, exposureRoot, exposureStubClient(t), exposureRuns[run]...)
			var saved struct {
				Uses []struct {
					ID         string         `json:"id"`
					Assessment map[string]any `json:"assessment"`
				} `json:"uses"`
			}
			if err := json.Unmarshal(findings, &saved); err != nil {
				t.Fatal(err)
			}
			of := map[string]map[string]any{}
			for _, u := range saved.Uses {
				of[u.ID] = u.Assessment
			}
			fresh, err := os.ReadFile(filepath.Join(bundle, "findings.sarif"))
			if err != nil {
				t.Fatal(err)
			}
			for name, sarif := range map[string][]byte{"the bundle's SARIF": fresh, "the exported SARIF": export(t, findings)} {
				results := assessments(t, sarif)
				if len(results) == 0 {
					t.Fatalf("%s: no result", name)
				}
				for _, r := range results {
					want, ok := of[r.use]
					if !ok {
						t.Fatalf("%s: a result names the use %q, which the report does not save", name, r.use)
					}
					word, _ := r.assessment["protection_answer"].(string)
					if word == "" || word != want["protection_answer"] {
						t.Errorf("%s: %s holds the answer %q, saved %q", name, r.use, word, want["protection_answer"])
					}
					if !reflect.DeepEqual(r.assessment, want) {
						t.Errorf("%s: %s: scan.assessment is no copy of the saved assessment:\n%v\n%v", name, r.use, r.assessment, want)
					}
				}
			}

			// The same report as an earlier build saved it, without the key.
			without := savedAnswerMember.ReplaceAll(findings, nil)
			if bytes.Contains(without, []byte(`"protection_answer"`)) || !json.Valid(without) {
				t.Fatal("the key was not stripped")
			}
			results := assessments(t, export(t, without))
			if len(results) == 0 {
				t.Fatal("without the key: no result")
			}
			for _, r := range results {
				want := maps.Clone(of[r.use])
				delete(want, "protection_answer")
				if _, has := r.assessment["protection_answer"]; has || !reflect.DeepEqual(r.assessment, want) {
					t.Errorf("without the key: %s: scan.assessment is %v, want %v", r.use, r.assessment, want)
				}
			}
		})
	}
}

// savedAnswerMember matches one saved protection_answer member with the comma
// before it. The key is never the first member of an assessment.
var savedAnswerMember = regexp.MustCompile(`,\s*"protection_answer":\s*"[a-z_]+"`)

// TestCapturesProtectionAnswer: every saved findings capture that the tests
// read was written by this build, so each of its records saves the answer.
func TestCapturesProtectionAnswer(t *testing.T) {
	var paths []string
	for _, root := range []string{"testdata", "../testdata/remediation/shared-helper/reference"} {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".json") && !strings.HasSuffix(path, ".json.gz") {
				return err
			}
			raw := readCapture(t, path)
			var top map[string]json.RawMessage
			if json.Unmarshal(raw, &top) == nil && top["schema_version"] != nil && bytes.HasPrefix(top["uses"], []byte("[")) {
				paths = append(paths, path)
				checkProtectionAnswers(t, path, raw)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(paths) < 25 {
		t.Errorf("read %d captures: %v", len(paths), paths)
	}
}

func readCapture(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(path, ".gz") {
		r, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if raw, err = io.ReadAll(r); err != nil {
			t.Fatal(err)
		}
	}
	return raw
}

// TestOneProtectionAnswerWriter: one place in the scanner writes the saved
// answer, the assignment in analysis.SetProtectionAnswers. No reader fills it
// on read, so re-encoding a report never adds it. The syntax tree of every
// file is searched for each way to write a field: an assignment, a keyed
// member of a composite literal, and its address.
func TestOneProtectionAnswerWriter(t *testing.T) {
	const field = "ProtectionAnswer"
	named := func(e ast.Expr) bool {
		sel, ok := e.(*ast.SelectorExpr)
		return ok && sel.Sel.Name == field
	}
	var at []string
	err := filepath.WalkDir("..", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, decl := range f.Decls {
			in := ""
			if fn, ok := decl.(*ast.FuncDecl); ok {
				in = fn.Name.Name
			}
			write := func(n ast.Node, how string) {
				at = append(at, fmt.Sprintf("%s: %s in %s", filepath.ToSlash(fset.Position(n.Pos()).String()), how, in))
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.AssignStmt:
					for _, left := range n.Lhs {
						if named(left) {
							write(left, "assignment")
						}
					}
				case *ast.IncDecStmt:
					if named(n.X) {
						write(n, "assignment")
					}
				case *ast.CompositeLit:
					for _, el := range n.Elts {
						if kv, ok := el.(*ast.KeyValueExpr); ok {
							if key, ok := kv.Key.(*ast.Ident); ok && key.Name == field {
								write(kv, "composite literal")
							}
						}
					}
				case *ast.UnaryExpr:
					if n.Op == token.AND && named(n.X) {
						write(n, "address")
					}
				}
				return true
			})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(at) != 1 || !strings.HasPrefix(at[0], "../internal/analysis/saved.go:") || !strings.HasSuffix(at[0], ": assignment in SetProtectionAnswers") {
		t.Errorf("writes of the saved answer: %q", at)
	}
}
