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

// callAnswers are the answers to the question about the calls, and none.
var callAnswers = []string{analysispacks.CallsLeaveValue, analysispacks.CallsStillUnsafe, analysispacks.CallsMakeSafe, analysispacks.CallsUnknown, ""}

func withHelper(use analysis.CandidateUse, file, kind string, code bool) analysis.CandidateUse {
	g := analysis.Gap{Kind: unreadHelperGap, Detail: "a call was not followed", At: analysis.Span{File: file, StartLine: 900, EndLine: 900, StartByte: 90000, EndByte: 90010}}
	c := *use.Completeness
	c.Blockers = append(slices.Clone(c.Blockers), g)
	use.Context = append(slices.Clone(use.Context), analysis.Evidence{Kind: kind, Span: g.At})
	if code {
		use.Context = append(use.Context, analysis.Evidence{Kind: unreadHelperDefinition, Span: g.At})
	}
	use.Completeness, use.Gaps = &c, append(slices.Clone(use.Gaps), g)
	return use
}

// TestUnreadHelperInEveryFamily adds an unread helper to a record of every kind and contract
// of the fixtures. The record is sent when it was sent before. Confirmed stays when the calls
// leave the value alone, or when their code is shown and lets an unsafe value through, and is Review for every other answer about them and for none.
// Protected becomes Review, and every other status stays.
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
					code := random.Intn(2) == 0
					kind := []string{unreadHelperCall, unreadHelperStatement}[random.Intn(2)]
					helped := withHelper(use, helperFiles[i%len(helperFiles)], kind, code)
					if _, held := resolutionGate(helped); held {
						t.Fatalf("%s: a record with an unread helper is held back", key)
					}
					answers := map[string]string{}
					for _, q := range questions {
						if !strings.HasPrefix(q.name, resolvePrefix) {
							answers[q.name] = questionChoices(q)[random.Intn(len(questionChoices(q)))]["value"]
						}
					}
					calls := callAnswers[random.Intn(len(callAnswers))]
					judged := func(u analysis.CandidateUse, calls string) analysis.Assessment {
						a := analysis.Assessment{Status: "completed", Answers: maps.Clone(answers), QuestionVersion: protocolVersion(use), Provider: "gemini", Model: "m"}
						if namedOperation(use) {
							a.Resolutions = append(a.Resolutions, analysis.Resolution{Question: namedQuestion, Answer: analysispacks.NamedOperationChoices(use.APIModel.ID)[0]["value"]})
						}
						if destinationStart(use) {
							a.Resolutions = append(a.Resolutions, analysis.Resolution{Question: startQuestion, Answer: analysispacks.SenderChoosesStart})
						}
						if calls != "" {
							a.Resolutions = append(a.Resolutions, analysis.Resolution{Question: unreadQuestion, Answer: calls})
						}
						applyPolicy(u, &a)
						return a
					}
					before, after := judged(use, ""), judged(helped, calls)
					want := before.FindingStatus
					stands := calls == analysispacks.CallsLeaveValue || calls == analysispacks.CallsStillUnsafe && code
					if want == "protected_for_claim" || want == "confirmed_vulnerability" && !stands {
						want = "needs_evidence"
					}
					// A record that is in Review for another reason too can name the call as well.
					named := hasGapKind(after.BlockingGaps, unreadUnresolved)
					if stands && named || before.FindingStatus == "confirmed_vulnerability" && !stands && !named {
						t.Errorf("%s: the gap that names the call, with answer %q: %v", key, calls, after.BlockingGaps)
					}
					if after.FindingStatus != want {
						t.Errorf("%s: %s without the helper, %s with it and the answer %q (answers %v)", key, before.FindingStatus, after.FindingStatus, calls, answers)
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
	a, held := resolutionGate(withHelper(use, "A.java", unreadHelperCall, false))
	if !held || len(a.BlockingGaps) != 1 || a.BlockingGaps[0].Kind != "render_protection_unresolved" {
		t.Errorf("held %v, by %v", held, a.BlockingGaps)
	}
}

// TestAttachUnreadHelpers: a helper gets its source when the file says which code the call
// runs, and never because a name is the same.
func TestAttachUnreadHelpers(t *testing.T) {
	for _, tt := range []struct {
		name, file, head, call string
		files                  map[string]string
		source                 string
	}{
		{"python function", "a.py", "from b import check", "check(name)", map[string]string{"b.py": "def check(value):\n    # stops\n    raise ValueError(value)\n"}, "b.py"},
		{"python function of several names", "a.py", "from lib.b import (\n    other,\n    check,\n)", "check(name)", map[string]string{"lib/b.py": "def check(value):\n    raise ValueError(value)\n"}, "lib/b.py"},
		{"python function of a package with the same name", "a.py", "from checks import check", "check(name)", map[string]string{"b.py": "def check(value):\n    pass\n"}, ""},
		{"python function that is not imported", "a.py", "x = 1", "check(name)", map[string]string{"b.py": "def check(value):\n    pass\n"}, ""},
		{"python function of an imported file", "a.py", "from lib import b", "b.check(name)", map[string]string{"lib/b.py": "def check(value):\n    pass\n", "c.py": "def check(value):\n    raise ValueError\n"}, "lib/b.py"},
		{"python method", "a.py", "from b import Ledger\nledger = Ledger()", "ledger.touch(name)", map[string]string{"b.py": "class Ledger:\n    def touch(self, value):\n        raise ValueError(value)\n", "c.py": "class Other:\n    def touch(self, value):\n        pass\n"}, "b.py"},
		{"python method of a parent class", "a.py", "from b import Ledger\nledger = Ledger()", "ledger.touch(name)", map[string]string{"b.py": "class Ledger(Base):\n    pass\n"}, ""},
		{"python object with two assignments", "a.py", "from b import Ledger\nledger = Ledger()\nledger = other()", "ledger.touch(name)", map[string]string{"b.py": "class Ledger:\n    def touch(self, value):\n        pass\n"}, ""},
		{"python object of the same name in two handlers", "a.py", "from b import Ledger\nfrom c import Other\ndef one(name):\n    item = Other()\n    item.touch(name)\ndef two(name):\n    item = Ledger()", "item.touch(name)", map[string]string{"b.py": "class Ledger:\n    def touch(self, value):\n        pass\n", "c.py": "class Other:\n    def touch(self, value):\n        pass\n"}, "b.py"},
		{"python object of another handler", "a.py", "from b import Ledger\ndef one(name):\n    item = Ledger()\ndef two(name, item):\n    pass", "item.touch(name)", map[string]string{"b.py": "class Ledger:\n    def touch(self, value):\n        pass\n", "c.py": "class Other:\n    def touch(self, value):\n        pass\n"}, ""},
		{"python object constructed in the call", "a.py", "from b import Ledger", "Ledger(open('x')).touch(name)", map[string]string{"b.py": "class Ledger:\n    def touch(self, value):\n        pass\n", "c.py": "class Other:\n    def touch(self, value):\n        pass\n"}, "b.py"},
		{"python function result with the same method", "a.py", "from b import Ledger", "ledger(1).touch(name)", map[string]string{"b.py": "class Ledger:\n    def touch(self, value):\n        pass\n", "c.py": "class Other:\n    def touch(self, value):\n        pass\n"}, ""},
		{"javascript object constructed in the call", "a.js", "const { Ledger } = require('./b');", "new Ledger(1).touch(name)", map[string]string{"b.js": "class Ledger {\n  touch(value) {\n    throw new Error(value);\n  }\n}\n"}, "b.js"},
		{"php object constructed in the call", "a.php", "<?php", "(new Ledger(1))->touch($name)", map[string]string{"b.php": "<?php\nclass Ledger {\n  public function touch($value) {\n    exit;\n  }\n}\n"}, "b.php"},
		{"python object that is a parameter", "a.py", "from b import Ledger\nledger = Ledger()\ndef run(ledger, name):", "ledger.touch(name)", map[string]string{"b.py": "class Ledger:\n    def touch(self, value):\n        pass\n"}, ""},
		{"javascript function", "a.js", "const { check } = require('./b');", "check(name)", map[string]string{"b.js": "function check(value) {\n  throw new Error(value);\n}\n"}, "b.js"},
		{"javascript default import", "a.js", "const check = require('./lib/b');", "check(name)", map[string]string{"lib/b.js": "function check(value) {\n  throw new Error(value);\n}\nmodule.exports = check;\n"}, "lib/b.js"},
		{"typescript import", "a.ts", "import { check } from './b';", "check(name)", map[string]string{"b.ts": "export function check(value: string) {\n  throw new Error(value);\n}\n"}, "b.ts"},
		{"javascript package with the same name", "a.js", "const check = require('check');", "check(name)", map[string]string{"check.js": "function check(value) {\n  return value;\n}\n"}, ""},
		{"javascript method", "a.js", "const { Ledger } = require('./b');\nconst ledger = new Ledger();", "ledger.touch(name)", map[string]string{"b.js": "class Ledger {\n  touch(value) {\n    throw new Error(value);\n  }\n}\n"}, "b.js"},
		{"php method", "a.php", "<?php\n$ledger = new Ledger();", "$ledger->touch($name)", map[string]string{"b.php": "<?php\nclass Ledger {\n  public function touch($value) {\n    exit;\n  }\n}\n"}, "b.php"},
		{"php function", "a.php", "<?php", "check($name)", map[string]string{"b.php": "<?php\nfunction check($value) {\n  exit;\n}\n"}, "b.php"},
		{"two definitions", "a.py", "from b import *\nx = 1", "check(name)", map[string]string{"b.py": "def check(value):\n    pass\n", "c.py": "def check(value):\n    raise ValueError\n"}, ""},
		{"call on an object", "a.py", "from b import mkdir", "folder.mkdir(name)", map[string]string{"b.py": "def mkdir(value):\n    pass\n"}, ""},
		{"no definition", "a.py", "from b import check", "check(name)", nil, ""},
		// A language without a definition pattern gets no source of another language.
		{"java", "A.java", "import b.check;", "check(name)", map[string]string{"b.js": "function check(value) {\n  return value;\n}\n"}, ""},
		{"go", "a.go", "import \"b\"", "check(name)", map[string]string{"b.js": "function check(value) {\n  return value;\n}\n"}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			head := tt.head + "\n"
			files := map[string]string{tt.file: head + tt.call + "\n"}
			maps.Copy(files, tt.files)
			root := writeFixture(t, files)
			r := &analysis.AnalysisReport{Root: root}
			for name, text := range files {
				r.Files = append(r.Files, analysis.Evidence{SHA256: digestOf(text), Span: analysis.Span{File: name}})
			}
			line := strings.Count(head, "\n") + 1
			at := analysis.Span{File: tt.file, StartLine: line, EndLine: line, StartByte: len(head), EndByte: len(head) + len(tt.call)}
			shared := make([]analysis.Evidence, 0, 8)
			use := analysis.CandidateUse{ID: "u", Kind: "command_execution_candidate", Context: shared, Completeness: &analysis.Completeness{Blockers: []analysis.Gap{{Kind: unreadHelperGap, At: at}}}}
			r.Uses = []analysis.CandidateUse{use, {ID: "other", Kind: "command_execution_candidate", Context: shared, Completeness: &analysis.Completeness{}}}
			for range 2 { // a second run adds nothing
				attachUnreadHelpers(context.Background(), r, ScheduleOptions{})
			}
			got := r.Uses[0].Context
			if len(got) == 0 || got[0].Kind != unreadHelperStatement || got[0].Text != tt.call || len(r.Uses[1].Context) != 0 {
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
			p, err := c.withUnreadQuestion([]byte(`{"input":"{\"use\":1}","questions":{}}`), r.Uses[0])
			if err != nil || !strings.Contains(string(p), "unread_helpers") || !strings.Contains(string(p), unreadQuestion) || strings.Contains(string(p), `\"source\"`) != (tt.source != "") {
				t.Errorf("request %s %v", p, err)
			}
			if p, _ := c.withUnreadQuestion([]byte(`{}`), r.Uses[1]); string(p) != `{}` {
				t.Error("the request of another record changed")
			}
		})
	}
}

func digestOf(text string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(text))) }

func TestCalleeOf(t *testing.T) {
	for call, want := range map[string]string{
		"check(name)":                      "check",
		"(ROOMS / digest).mkdir(mode=(1))": "(ROOMS / digest).mkdir",
		"a.b(c)(d)":                        "a.b(c)",
		"$ledger->touch($x)":               "$ledger->touch",
		"check":                            "check",
	} {
		if got := calleeOf(call); got != want {
			t.Errorf("%s: %q, want %q", call, got, want)
		}
	}
}

// TestWholeStatement: a result counts as not used only for a call that is a statement.
func TestWholeStatement(t *testing.T) {
	for src, want := range map[string]bool{
		"  «check(x)»\n  open(x)":        true,
		"  await «check(x)»;\n":          true,
		"if (a) { «check(x)»; }":         true,
		"  «check(x)» # note\n":          true,
		"ok = «check(x)»\n":              false,
		"ok = (\n  «check(x)»\n)":        false,
		"ok = a and \\\n  «check(x)»\n":  false,
		"return «check(x)»\n":            false,
		"if «check(x)»:\n":               false,
		"  «check(x)»\n    .orFail()\n":  false,
		"  «check(x)».orFail()\n":        false,
		"run(a,\n  «check(x)»,\n  b)":    false,
		"const f = x =>\n  «check(x)»\n": false,
	} {
		start := strings.Index(src, "«")
		text := strings.Replace(src, "«", "", 1)
		end := strings.Index(text, "»")
		text = strings.Replace(text, "»", "", 1)
		if got := wholeStatement([]byte(text), analysis.Span{StartByte: start, EndByte: end}); got != want {
			t.Errorf("%q: %v", src, got)
		}
	}
}

// TestCallAroundTheOperation: a call that encloses the operation runs after it, so it is not
// asked about, holds nothing back and lowers nothing.
func TestCallAroundTheOperation(t *testing.T) {
	use := analysis.CandidateUse{Kind: "command_execution_candidate", Completeness: &analysis.Completeness{}}
	use.Sink.Span = analysis.Span{File: "a.js", StartByte: 20, EndByte: 30}
	use.Completeness.Blockers = []analysis.Gap{{Kind: unreadHelperGap, At: analysis.Span{File: "a.js", StartByte: 10, EndByte: 40}}}
	a := analysis.Assessment{FindingStatus: "confirmed_vulnerability"}
	applyUnreadCalls(use, &a)
	if _, held := resolutionGate(use); held || len(callsBefore(use)) != 0 || a.FindingStatus != "confirmed_vulnerability" {
		t.Errorf("held %v, asked about %v, %s", held, callsBefore(use), a.FindingStatus)
	}
	if c := judgedApart(use).Completeness; len(c.Blockers) != 0 || len(c.Coverage) != 1 {
		t.Errorf("the request still states it as a blocker: %+v", c)
	}
}

// TestUnnamedUnreadHelper: the request names a limited number of calls. An answer about them
// does not keep a finding when one more call receives the value and was not named.
func TestUnnamedUnreadHelper(t *testing.T) {
	u, _ := familyFixtureUse(t, map[string]string{"server.js": `const express=require('express');const app=express();app.get('/go',(req,res)=>{res.redirect('/'+req.query.url)});`}, "open_redirect_candidate")
	judged := func(u analysis.CandidateUse, calls string) analysis.Assessment {
		a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.RedirectProtocol, Answers: map[string]string{"destination_control": "path_only", "destination_restriction": "none", "protection_coverage": "incomplete"},
			Resolutions: []analysis.Resolution{{Question: unreadQuestion, Answer: calls}}}
		applyPolicy(u, &a)
		return a
	}
	named := withHelper(u, "server.js", unreadHelperCall, true)
	other := analysis.Gap{Kind: unreadHelperGap, Detail: "a call was not followed", At: analysis.Span{File: "server.js", StartLine: 901, EndLine: 901, StartByte: 91000, EndByte: 91010}}
	c := *named.Completeness
	c.Blockers = append(slices.Clone(c.Blockers), other)
	unnamed := named
	unnamed.Completeness, unnamed.Gaps = &c, append(slices.Clone(named.Gaps), other)
	for _, calls := range []string{analysispacks.CallsLeaveValue, analysispacks.CallsStillUnsafe} {
		if a := judged(named, calls); a.FindingStatus != "confirmed_vulnerability" {
			t.Fatalf("%s, every call named: %s (%s)", calls, a.FindingStatus, a.Reason)
		}
		if a := judged(unnamed, calls); a.FindingStatus != "needs_evidence" || !hasGapKind(a.BlockingGaps, unreadUnresolved) {
			t.Errorf("%s, one call not named: %s (%s)", calls, a.FindingStatus, a.Reason)
		}
	}
}
