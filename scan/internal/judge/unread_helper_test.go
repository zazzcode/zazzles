package judge

import (
	"context"
	"crypto/sha256"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// helperFiles has a file of every supported language and of the planned ones. The rule
// reads the kind of the gap only, so all of them behave the same.
var helperFiles = []string{"a.js", "a.ts", "a.py", "a.php", "A.java", "a.go"}

func withHelper(use analysis.CandidateUse, file string) analysis.CandidateUse {
	g := analysis.Gap{Kind: unreadHelperGap, Detail: "a call was not followed", At: analysis.Span{File: file, StartLine: 900, EndLine: 900, StartByte: 90000, EndByte: 90010}}
	c := *use.Completeness
	c.Blockers = append(slices.Clone(c.Blockers), g)
	use.Completeness, use.Gaps = &c, append(slices.Clone(use.Gaps), g)
	return use
}

// TestUnreadHelperInEveryFamily adds an unread helper to a record of every kind and contract
// of the fixtures. The record is sent when it was sent before; every status stays, except
// that Protected becomes Review.
func TestUnreadHelperInEveryFamily(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	random := rand.New(rand.NewSource(1))
	seen, statuses := map[string]bool{}, map[string]map[string]int{}
	for _, root := range []string{"../langjs/testdata/javascript", "../langjs/testdata/typescript", "../langpy/testdata", "../langphp/testdata"} {
		dirs, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, dir := range dirs {
			r, err := pipeline.Analyze(filepath.Join(root, dir.Name()), "")
			if err != nil {
				continue // a fixture of one file
			}
			for _, use := range r.Uses {
				family := familyOf(use)
				key := family
				if use.APIModel != nil {
					key += " " + use.APIModel.ID
				}
				if seen[key] || use.Completeness == nil || sqlTextOperation(use) || !slices.Contains([]string{"sql", "nosql", "xss", "path", "command", "ssrf", "code", "redirect"}, family) {
					continue
				}
				if _, held := resolutionGate(use); held || len(use.Completeness.Blockers) > 0 {
					continue
				}
				payload, err := c.payload(use)
				if err != nil {
					continue
				}
				seen[key] = true
				questions := requestQuestions(use, payload)
				for i := range 240 {
					helped := withHelper(use, helperFiles[i%len(helperFiles)])
					if _, held := resolutionGate(helped); held {
						t.Fatalf("%s: a record with an unread helper is held back", key)
					}
					answers := map[string]string{}
					for _, q := range questions {
						if !strings.HasPrefix(q.name, resolvePrefix) {
							answers[q.name] = questionChoices(q)[random.Intn(len(questionChoices(q)))]["value"]
						}
					}
					judged := func(u analysis.CandidateUse) analysis.Assessment {
						a := analysis.Assessment{Status: "completed", Answers: maps.Clone(answers), QuestionVersion: protocolVersion(use), Provider: "gemini", Model: "m"}
						if namedOperation(use) {
							a.Resolutions = append(a.Resolutions, analysis.Resolution{Question: namedQuestion, Answer: analysispacks.NamedOperationChoices(use.APIModel.ID)[0]["value"]})
						}
						if destinationStart(use) {
							a.Resolutions = append(a.Resolutions, analysis.Resolution{Question: startQuestion, Answer: analysispacks.SenderChoosesStart})
						}
						applyPolicy(u, &a)
						return a
					}
					before, after := judged(use), judged(helped)
					want := before.FindingStatus
					if want == "protected_for_claim" {
						want = "needs_evidence"
					}
					if after.FindingStatus != want {
						t.Errorf("%s: %s without the helper, %s with it (answers %v)", key, before.FindingStatus, after.FindingStatus, answers)
					}
					if statuses[family] == nil {
						statuses[family] = map[string]int{}
					}
					statuses[family][before.FindingStatus]++
				}
			}
		}
	}
	for _, family := range []string{"sql", "path", "command", "ssrf", "code", "redirect"} {
		if statuses[family]["confirmed_vulnerability"] == 0 {
			t.Errorf("%s: no answers gave Confirmed: %v", family, statuses[family])
		}
	}
	t.Logf("%d contracts: %v", len(seen), statuses)
}

// TestUnreadHelperBesideAnotherBlocker: the other blocker still holds the record back.
func TestUnreadHelperBesideAnotherBlocker(t *testing.T) {
	use := analysis.CandidateUse{Kind: "xss_candidate", Completeness: &analysis.Completeness{Blockers: []analysis.Gap{{Kind: "render_protection_unresolved"}}}}
	a, held := resolutionGate(withHelper(use, "A.java"))
	if !held || len(a.BlockingGaps) != 1 || a.BlockingGaps[0].Kind != "render_protection_unresolved" {
		t.Errorf("held %v, by %v", held, a.BlockingGaps)
	}
}

// TestAttachUnreadHelpers: a helper gets its source for a bare name with one definition in
// its language, and never on a guess.
func TestAttachUnreadHelpers(t *testing.T) {
	for _, tt := range []struct {
		name, file, call string
		files            map[string]string
		source           string
	}{
		{"python function", "a.py", "check(name)", map[string]string{"b.py": "def check(value):\n    # stops\n    raise ValueError(value)\n"}, "b.py"},
		{"javascript function", "a.js", "check(name)", map[string]string{"b.js": "function check(value) {\n  throw new Error(value);\n}\n"}, "b.js"},
		{"php function", "a.php", "check($name)", map[string]string{"b.php": "<?php\nfunction check($value) {\n  exit;\n}\n"}, "b.php"},
		{"two definitions", "a.py", "check(name)", map[string]string{"b.py": "def check(value):\n    pass\n", "c.py": "def check(value):\n    raise ValueError\n"}, ""},
		{"call on an object", "a.py", "folder.mkdir(name)", map[string]string{"b.py": "def mkdir(value):\n    pass\n"}, ""},
		{"no definition", "a.py", "check(name)", nil, ""},
		// A language without a definition pattern gets no source of another language.
		{"java", "A.java", "check(name)", map[string]string{"b.js": "function check(value) {\n  return value;\n}\n"}, ""},
		{"go", "a.go", "check(name)", map[string]string{"b.js": "function check(value) {\n  return value;\n}\n"}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{tt.file: "x = 1\n" + tt.call + "\n"}
			maps.Copy(files, tt.files)
			root := writeFixture(t, files)
			r := &analysis.AnalysisReport{Root: root}
			for name, text := range files {
				r.Files = append(r.Files, analysis.Evidence{SHA256: digestOf(text), Span: analysis.Span{File: name}})
			}
			at := analysis.Span{File: tt.file, StartLine: 2, EndLine: 2, StartByte: 6, EndByte: 6 + len(tt.call)}
			shared := make([]analysis.Evidence, 0, 8)
			use := analysis.CandidateUse{ID: "u", Kind: "command_execution_candidate", Context: shared, Completeness: &analysis.Completeness{Blockers: []analysis.Gap{{Kind: unreadHelperGap, At: at}}}}
			r.Uses = []analysis.CandidateUse{use, {ID: "other", Kind: "command_execution_candidate", Context: shared, Completeness: &analysis.Completeness{}}}
			for range 2 { // a second run adds nothing
				attachUnreadHelpers(context.Background(), r, ScheduleOptions{})
			}
			got := r.Uses[0].Context
			if len(got) == 0 || got[0].Kind != unreadHelperCall || got[0].Text != tt.call || len(r.Uses[1].Context) != 0 {
				t.Fatalf("context %+v, other record %+v", got, r.Uses[1].Context)
			}
			source := ""
			if len(got) == 2 && got[1].Kind == unreadHelperDefinition {
				source = got[1].Span.File
				if strings.Contains(got[1].ModelText, "stops") {
					t.Error("the comment of the helper is sent")
				}
			}
			if source != tt.source || len(got) > 2 {
				t.Errorf("source %q, want %q (%d items)", source, tt.source, len(got))
			}
			c, _ := New("gemini", "", "key")
			p, err := c.withUnreadHelpers([]byte(`{"input":"{\"use\":1}","questions":{}}`), r.Uses[0])
			if err != nil || !strings.Contains(string(p), "unread_helpers") || strings.Contains(string(p), `\"source\"`) != (tt.source != "") {
				t.Errorf("request %s %v", p, err)
			}
			if p, _ := c.withUnreadHelpers([]byte(`{}`), r.Uses[1]); string(p) != `{}` {
				t.Error("the request of another record changed")
			}
		})
	}
}

func digestOf(text string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(text))) }
