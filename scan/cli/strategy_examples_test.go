package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unsafe"

	sitter "github.com/tree-sitter/go-tree-sitter"
	js "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	python "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const strategyCardsDir = "../../agent/assets/remediate/references/strategies"

// pendingStrategyExamples are cards not written yet (cards specification,
// section 4.5). The list shrinks with each group.
var pendingStrategyExamples = []string{
	"remove-dynamic-code", "escape-or-compare-patterns", "restrict-stored-files", "keep-secrets-out-of-output",
	"parse-plain-data", "guard-object-keys", "hide-account-existence", "protect-account-recovery",
	"store-passwords-with-a-slow-hash", "secure-the-setting", "enforce-the-field-policy",
}

var exampleGrammars = map[string]unsafe.Pointer{"js": js.Language(), "python": python.Language(), "php": php.LanguagePHP()}

// cardExample is one fenced example of a card or data-layer note.
type cardExample struct {
	file, language, code string
	line                 int
}

func cardExamples(t *testing.T, file string) []cardExample {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(strategyCardsDir, file))
	if err != nil {
		t.Fatal(err)
	}
	var out []cardExample
	var current *cardExample
	for i, line := range strings.Split(string(raw), "\n") {
		switch {
		case current == nil && strings.HasPrefix(line, "```"):
			current = &cardExample{file: file, language: strings.TrimPrefix(line, "```"), line: i + 1}
		case current != nil && line == "```":
			out = append(out, *current)
			current = nil
		case current != nil:
			current.code += line + "\n"
		}
	}
	if current != nil {
		t.Fatalf("%s: unterminated example at line %d", file, current.line)
	}
	return out
}

// noteExample returns the first example of one language entry of a card's
// language notes, such as "**JavaScript and TypeScript.**".
func noteExample(t *testing.T, id, entry string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(strategyCardsDir, id+".md"))
	if err != nil {
		t.Fatal(err)
	}
	_, notes, _ := strings.Cut(string(raw), "\n## Language notes\n")
	_, rest, ok := strings.Cut(notes, "\n"+entry+" ")
	if !ok {
		t.Fatalf("%s has no %s entry", id, entry)
	}
	_, code, ok := strings.Cut(rest, "```")
	if !ok {
		t.Fatalf("%s %s has no example", id, entry)
	}
	_, code, _ = strings.Cut(code, "\n")
	code, _, _ = strings.Cut(code, "\n```")
	return code + "\n"
}

// exampleClaims are the language notes that say what a rescan records for
// their safe example. Each wraps the card's example, unchanged, in the smallest
// application that reaches it, scans it offline without a judge and checks the
// scanner's own facts.
var exampleClaims = []struct {
	id, entry, note string
	files           func(example string) map[string]string
	check           func(t *testing.T, uses []map[string]any)
}{
	{"bind-values", "**JavaScript and TypeScript.**", "the protection catalog lists this as `sql.js.bound-parameters`",
		func(example string) map[string]string {
			return map[string]string{"server.js": "const express = require('express');\nconst mysql = require('mysql2/promise');\n" +
				"const pool = mysql.createPool({});\nconst app = express();\napp.get('/users', async (req, res) => {\n" +
				example + "res.json(rows);\n});\n"}
		},
		func(t *testing.T, uses []map[string]any) {
			slots := dependencySlots(usesOfKind(uses, "sql_query_candidate"))
			if len(slots) == 0 || slices.ContainsFunc(slots, func(s string) bool { return s != "sql_parameters" }) {
				t.Errorf("request value slots = %v, want only sql_parameters", slots)
			}
		}},
	{"encode-for-the-output", "**PHP.**", "A rescan records the encoding; the decision model judges the context.",
		func(example string) map[string]string {
			return map[string]string{"page.php": example + "echo greeting($_GET['name']);\n"}
		},
		func(t *testing.T, uses []map[string]any) {
			xss := usesOfKind(uses, "xss_candidate")
			if len(xss) != 1 {
				t.Fatalf("xss candidates = %d, want 1", len(xss))
			}
			if got, _ := xss[0]["xss"].(map[string]any)["protection"].(string); got != "encoded" {
				t.Errorf("recorded protection = %q, want encoded", got)
			}
		}},
	{"constrain-the-process-call", "**JavaScript and TypeScript.**", "The scanner records the guard and the decision model judges it",
		func(example string) map[string]string {
			return map[string]string{"server.js": "const express = require('express');\nconst app = express();\n" + example +
				"app.get('/lookup', (req, res) => { lookup(req.query.host, () => res.end()); });\n"}
		},
		func(t *testing.T, uses []map[string]any) {
			commands := usesOfKind(uses, "command_execution_candidate")
			if len(commands) != 1 {
				t.Fatalf("command candidates = %d, want 1", len(commands))
			}
			evidence, _ := commands[0]["completeness"].(map[string]any)["evidence"].(map[string]any)
			guards, _ := evidence["terminating_guard"].([]any)
			if len(guards) == 0 || !strings.Contains(guards[0].(map[string]any)["text"].(string), "host.startsWith('-')") {
				t.Errorf("no terminating guard of the example recorded: %v", guards)
			}
		}},
}

// TestStrategyExamples is AC-4: every example of every card and data-layer
// note parses, a language note that names what a rescan records holds that
// against the scanner's facts for its own example, and every other note says
// that a rescan may still report a correct repair. No card has an unsafe
// example block: traps are written inline, so no unsafe example needs a
// candidate.
func TestStrategyExamples(t *testing.T) {
	entries, err := os.ReadDir(strategyCardsDir)
	if err != nil {
		t.Fatal(err)
	}
	parsers := map[string]*sitter.Parser{}
	for lang, grammar := range exampleGrammars {
		p, err := parse.OpenParser(grammar)
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		parsers[lang] = p
	}
	counted := map[string]int{}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".md") || e.Name() == "index.md" {
			continue
		}
		for _, ex := range cardExamples(t, e.Name()) {
			p, ok := parsers[ex.language]
			if !ok {
				t.Errorf("%s:%d: example language %q is not js, python or php", ex.file, ex.line, ex.language)
				continue
			}
			tree := p.Parse([]byte(ex.code), nil)
			if tree == nil || tree.RootNode().HasError() {
				t.Errorf("%s:%d: the %s example does not parse", ex.file, ex.line, ex.language)
			}
			if tree != nil {
				tree.Close()
			}
			counted[ex.language]++
		}
		id := strings.TrimSuffix(e.Name(), ".md")
		if strings.HasPrefix(id, "data-layers-") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(strategyCardsDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		_, notes, _ := strings.Cut(string(raw), "\n## Language notes\n")
		if flat := strings.Join(strings.Fields(notes), " "); !strings.Contains(flat, "A rescan may") || !strings.Contains(flat, "behavior tests decide") {
			t.Errorf("%s: the language notes do not say that a rescan may still report a correct repair", id)
		}
	}
	for _, lang := range []string{"js", "python", "php"} {
		if counted[lang] == 0 {
			t.Errorf("no %s example was parsed", lang)
		}
	}
	for _, claim := range exampleClaims {
		if slices.Contains(pendingStrategyExamples, claim.id) {
			continue
		}
		t.Run(claim.id+" "+strings.Trim(claim.entry, "*."), func(t *testing.T) {
			notes := strings.Join(strings.Fields(readStrategyCard(t, claim.id)), " ")
			if !strings.Contains(notes, claim.note) {
				t.Fatalf("the note no longer says %q; update the claim with it", claim.note)
			}
			claim.check(t, offlineUses(t, claim.files(noteExample(t, claim.id, claim.entry))))
		})
	}
}

func readStrategyCard(t *testing.T, id string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(strategyCardsDir, id+".md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// offlineUses scans files with no judge and returns the saved uses.
func offlineUses(t *testing.T, files map[string]string) []map[string]any {
	t.Helper()
	t.Setenv("SCAN_FINDINGS_DIR", "")
	root := t.TempDir()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"--analyze", "--json", root}, &out, &errOut); code != exitOK {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	var report struct {
		Uses []map[string]any `json:"uses"`
	}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	return report.Uses
}

func usesOfKind(uses []map[string]any, kind string) []map[string]any {
	var out []map[string]any
	for _, u := range uses {
		if u["kind"] == kind {
			out = append(out, u)
		}
	}
	return out
}

func dependencySlots(uses []map[string]any) []string {
	var slots []string
	for _, u := range uses {
		deps, _ := u["dependencies"].([]any)
		for _, d := range deps {
			slot, _ := d.(map[string]any)["sink_slot"].(string)
			slots = append(slots, slot)
		}
	}
	return slots
}
