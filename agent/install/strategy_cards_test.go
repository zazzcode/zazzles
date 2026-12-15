package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const strategyCardsDir = "../assets/remediate/references/strategies"

// pendingStrategyCards are catalog IDs whose card is not written yet. The
// list shrinks with each group of 02 section 4.5 and is empty when the
// branch is complete.
var pendingStrategyCards = []string{
	"parse-plain-data", "guard-object-keys", "hide-account-existence", "protect-account-recovery",
	"store-passwords-with-a-slow-hash", "secure-the-setting", "enforce-the-field-policy",
}

// dataLayerNotes are not cards: no catalog entry, no seven sections.
var dataLayerNotes = []string{"data-layers-javascript.md", "data-layers-php.md", "data-layers-python.md"}

// languageSpecificCards may name their language in every section. Each entry
// needs its reason, so the exception cannot grow unnoticed.
var languageSpecificCards = map[string]string{
	"guard-object-keys": "object prototypes, which only JavaScript and TypeScript objects inherit from",
}

var cardSections = []string{
	"Pattern", "Check that it is real", "Repair", "Looks fixed, is not", "Find the intended limit", "Prove it",
	"Language notes",
}

var cardLanguages = []string{"**JavaScript and TypeScript.**", "**Python.**", "**PHP.**"}

// ruleWords are languages, runtimes, frameworks, data layers and packages. A
// rule section names none of them; algorithms, HTTP terms and attack syntax
// are not on the list.
var ruleWords = strings.Fields(`JavaScript TypeScript Python PHP Node Node.js Deno Express Fastify Koa Next.js NestJS
	Flask Django FastAPI Laravel Symfony Rails Spring React Vue Angular Svelte EJS Handlebars Jinja Jinja2 Twig Blade
	Mongoose MongoDB Sequelize Prisma TypeORM Drizzle Knex SQLAlchemy PyMongo psycopg PDO mysqli mysql2 Doctrine
	Eloquent SQLite PostgreSQL MySQL MariaDB Lodash lodash multer Werkzeug PyYAML js-yaml pickle npm pip Composer
	Apache nginx axios jQuery DOMPurify bcryptjs Ruby Java Kotlin Rust`)

// The reproduction table of 02 section 4.3, the same in every card.
const reproductionTable = `| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | ` + "`no_change`" + ` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | ` + "`needs_owner`" + `, with what was tried and what prevented a result |

Failing to reproduce alone never supports ` + "`no_change`" + `.`

const sharedCodeSentence = "- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it."

// lastStep is the lead's wording, byte for byte in every card (02 section 4.2).
const lastStep = "- **Last step.** Before you choose the disposition, reread your own notes on this item. If the\n" +
	"  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note\n" +
	"  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question."

// looksFixedEntries pins the number of partial repairs per card, so that
// removing one fails (AC-5). Add an entry by raising the count.
var looksFixedEntries = map[string]int{
	"bind-values": 8, "build-structure-in-code": 6, "copy-named-fields": 7, "limit-records-to-the-caller": 8,
	"map-names-to-a-list": 7, "encode-for-the-output": 8, "constrain-the-process-call": 6, "contain-file-paths": 7,
	"restrict-destination": 6, "remove-dynamic-code": 8, "escape-or-compare-patterns": 6, "restrict-stored-files": 7,
	"keep-secrets-out-of-output": 6,
}

type strategyEntry struct{ ID, Title, Pattern string }

func strategyCatalog(t *testing.T) []strategyEntry {
	t.Helper()
	raw, err := os.ReadFile("../internal/codescan/strategies.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalog []strategyEntry
	if err := json.Unmarshal(raw, &catalog); err != nil {
		t.Fatal(err)
	}
	if len(catalog) == 0 {
		t.Fatal("empty strategy catalog")
	}
	return catalog
}

// writtenCards returns the catalog entries whose card exists, and fails for
// a missing card that is not pending.
func writtenCards(t *testing.T) []strategyEntry {
	t.Helper()
	var out []strategyEntry
	for _, s := range strategyCatalog(t) {
		_, err := os.Stat(filepath.Join(strategyCardsDir, s.ID+".md"))
		pending := slices.Contains(pendingStrategyCards, s.ID)
		switch {
		case err == nil && pending:
			t.Errorf("%s is written; remove it from pendingStrategyCards", s.ID)
		case err == nil:
			out = append(out, s)
		case !pending:
			t.Errorf("%s has no card: %v", s.ID, err)
		}
	}
	return out
}

// cardSection returns the body of a "## " section, without its heading.
func cardSection(body, name string) (string, bool) {
	_, rest, ok := strings.Cut(body, "\n## "+name+"\n")
	if !ok {
		return "", false
	}
	section, _, _ := strings.Cut(rest, "\n## ")
	return section, true
}

// withoutCode drops fenced blocks and inline code spans, which may hold any
// syntax.
func withoutCode(body string) string {
	var b strings.Builder
	fenced := false
	for line := range strings.SplitSeq(body, "\n") {
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		if !fenced {
			b.WriteString(regexp.MustCompile("`[^`]*`").ReplaceAllString(line, "") + "\n")
		}
	}
	return b.String()
}

// TestStrategyCardShape is AC-2: seven sections in order, at most 120 lines,
// no language, framework or package in the rule sections outside the listed
// language-specific classes, an entry for every language, and the fixed
// shared-code sentence and last step.
func TestStrategyCardShape(t *testing.T) {
	for id, reason := range languageSpecificCards {
		if strings.TrimSpace(reason) == "" {
			t.Errorf("%s is listed as language specific without a reason", id)
		}
	}
	for _, s := range writtenCards(t) {
		t.Run(s.ID, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(strategyCardsDir, s.ID+".md"))
			if err != nil {
				t.Fatal(err)
			}
			body := string(raw)
			if lines := strings.Count(body, "\n"); lines > 120 || !strings.HasSuffix(body, "\n") {
				t.Errorf("%d lines, want at most 120 ending in a line break", lines)
			}
			if !strings.HasPrefix(body, "# "+s.Title+"\n") {
				t.Errorf("first line is not the catalog title %q", s.Title)
			}
			header := "Strategy `" + s.ID + "` · [All strategies](index.md) · [Code Scan handoff](../sources.md)\n"
			if !strings.Contains(body, "\n"+header) {
				t.Error("missing the strategy line")
			}
			var headings []string
			for line := range strings.SplitSeq(body, "\n") {
				if h, ok := strings.CutPrefix(line, "## "); ok {
					headings = append(headings, h)
				}
			}
			if !slices.Equal(headings, cardSections) {
				t.Errorf("sections = %q, want %q", headings, cardSections)
			}
			rules, notes, _ := strings.Cut(body, "\n## Language notes\n")
			if _, specific := languageSpecificCards[s.ID]; specific {
				first, _, _ := strings.Cut(strings.TrimPrefix(body, "# "+s.Title+"\n\n"), "\n\n")
				if !strings.Contains(first, "exists only in") {
					t.Error("a language-specific card says so in its first line")
				}
			} else {
				plain := withoutCode(rules)
				for _, word := range ruleWords {
					if regexp.MustCompile(`(^|[^\w.-])` + regexp.QuoteMeta(word) + `($|[^\w-])`).MatchString(plain) {
						t.Errorf("a rule section names %q", word)
					}
				}
			}
			// One entry per language, in order: a note, or one line with the
			// reason none is needed.
			at := 0
			for i, lang := range cardLanguages {
				pos := strings.Index(notes, "\n"+lang+" ")
				if pos < at {
					t.Errorf("no entry for %s after the previous language", lang)
					continue
				}
				at = pos
				entry := notes[pos+1:]
				if i+1 < len(cardLanguages) {
					entry, _, _ = strings.Cut(entry, "\n"+cardLanguages[i+1])
				}
				if strings.Contains(entry, "No note is needed") {
					_, reason, _ := strings.Cut(entry, "No note is needed")
					if len(strings.Fields(reason)) < 5 || strings.Contains(entry, "```") {
						t.Errorf("%s: none needed without a reason, or with an example", lang)
					}
				} else if !strings.Contains(entry, "```") {
					t.Errorf("%s: a note needs its safe form as an example", lang)
				}
			}
			if !strings.Contains(notes, "A rescan may") || !strings.Contains(notes, "behavior tests decide") {
				t.Error("the language notes do not say that a rescan may still report a correct repair")
			}
			repair, _ := cardSection(body, "Repair")
			if !strings.Contains(repair, "\n"+sharedCodeSentence+"\n") {
				t.Error("Repair lacks the fixed shared-code sentence")
			}
			prove, _ := cardSection(body, "Prove it")
			if !strings.HasSuffix(strings.TrimRight(prove, "\n"), lastStep) {
				t.Error("Prove it does not end with the fixed last step")
			}
			if !strings.Contains(strings.ToLower(prove), "each caller") {
				t.Error("Prove it does not ask for a check of each caller")
			}
		})
	}
}

// TestStrategyCardRules is AC-5: the reproduction table, every "looks fixed"
// entry, the limit section with its reach question and owner question, and the
// sentence that failing to reproduce never supports no_change. No card permits
// closing, hiding or downgrading an item, and none sets a threshold.
func TestStrategyCardRules(t *testing.T) {
	forbidden := regexp.MustCompile(`(?i)\b(downgrade|suppress|close the (item|finding)|mark (it|the item) (safe|protected)|protected_for_claim|not_applicable|threshold)\b|confidence (below|above|under|over|of|at least)|confidence[^.\n]*\b0?\.\d`)
	for _, s := range writtenCards(t) {
		t.Run(s.ID, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(strategyCardsDir, s.ID+".md"))
			if err != nil {
				t.Fatal(err)
			}
			body := string(raw)
			check, _ := cardSection(body, "Check that it is real")
			if !strings.Contains(check, reproductionTable) {
				t.Error("the reproduction table or its closing sentence changed")
			}
			fixed, _ := cardSection(body, "Looks fixed, is not")
			if got := strings.Count(fixed, "\n- "); got != looksFixedEntries[s.ID] {
				t.Errorf("%d looks-fixed entries, pinned %d", got, looksFixedEntries[s.ID])
			}
			limit, _ := cardSection(body, "Find the intended limit")
			if !strings.Contains(limit, "reach question") || !strings.Contains(limit, "`needs_owner`") {
				t.Error("the limit section lacks the reach question or the owner question")
			}
			if m := forbidden.FindString(body); m != "" {
				t.Errorf("forbidden text %q", m)
			}
		})
	}
	for _, name := range append([]string{"index.md"}, dataLayerNotes...) {
		if raw, err := os.ReadFile(filepath.Join(strategyCardsDir, name)); err == nil {
			if m := forbidden.FindString(string(raw)); m != "" {
				t.Errorf("%s: forbidden text %q", name, m)
			}
		}
	}
}

// TestDataLayerNotes holds the shared notes apart from the cards: the first
// rule, what a rescan shows, at most 120 lines, and links from every card that
// touches a store.
func TestDataLayerNotes(t *testing.T) {
	const firstRule = "**First rule.** Find the data layer the project already uses and repair with it. Do not add a library or mix in a\nsecond one. Hold work that needs an unauthorized dependency."
	for _, name := range dataLayerNotes {
		raw, err := os.ReadFile(filepath.Join(strategyCardsDir, name))
		if err != nil {
			t.Fatal(err)
		}
		body := string(raw)
		if lines := strings.Count(body, "\n"); lines > 120 {
			t.Errorf("%s: %d lines", name, lines)
		}
		flat := strings.Join(strings.Fields(body), " ")
		if !strings.Contains(body, firstRule) || !strings.Contains(flat, "neither finds nor confirms") {
			t.Errorf("%s lacks the first rule or what a rescan shows", name)
		}
	}
	for _, id := range []string{"bind-values", "map-names-to-a-list", "build-structure-in-code", "copy-named-fields",
		"limit-records-to-the-caller", "remove-dynamic-code"} {
		if slices.Contains(pendingStrategyCards, id) {
			continue
		}
		notes, _ := cardSection(readCard(t, id), "Language notes")
		for _, name := range dataLayerNotes {
			if !strings.Contains(notes, "]("+name+")") {
				t.Errorf("%s does not link %s", id, name)
			}
		}
	}
}

// TestPairedStrategyCards holds the links between cards whose repairs meet in
// one value, each saying which comes first.
func TestPairedStrategyCards(t *testing.T) {
	for _, pair := range []struct{ from, to, first string }{
		{"bind-values", "map-names-to-a-list", "map the names first"},
		{"map-names-to-a-list", "bind-values", "map the names first"},
		{"map-names-to-a-list", "remove-dynamic-code", "map it here"},
		{"remove-dynamic-code", "map-names-to-a-list", "first, then wrap the"},
		{"build-structure-in-code", "copy-named-fields", "build its structure here first"},
		{"copy-named-fields", "build-structure-in-code", "build its structure in code first"},
	} {
		if slices.Contains(pendingStrategyCards, pair.from) || slices.Contains(pendingStrategyCards, pair.to) {
			continue
		}
		repair, _ := cardSection(readCard(t, pair.from), "Repair")
		flat := strings.Join(strings.Fields(repair), " ")
		if !strings.Contains(repair, "("+pair.to+".md)") || !strings.Contains(flat, pair.first) {
			t.Errorf("%s does not send %s first to %s", pair.from, pair.first, pair.to)
		}
	}
}

func readCard(t *testing.T, id string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(strategyCardsDir, id+".md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
