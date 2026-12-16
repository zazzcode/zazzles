package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const strategyCardsDir = "../assets/remediate/references/strategies"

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
	"bind-values": 9, "build-structure-in-code": 6, "copy-named-fields": 7, "limit-records-to-the-caller": 9,
	"map-names-to-a-list": 7, "encode-for-the-output": 8, "constrain-the-process-call": 6, "contain-file-paths": 7,
	"restrict-destination": 6, "remove-dynamic-code": 8, "escape-or-compare-patterns": 6, "restrict-stored-files": 7,
	"keep-secrets-out-of-output": 6, "parse-plain-data": 5, "guard-object-keys": 5, "hide-account-existence": 8,
	"protect-account-recovery": 7, "store-passwords-with-a-slow-hash": 5, "secure-the-setting": 6,
	"enforce-the-field-policy": 5,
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

// writtenCards returns the catalog entries and fails for a missing card.
func writtenCards(t *testing.T) []strategyEntry {
	t.Helper()
	var out []strategyEntry
	for _, s := range strategyCatalog(t) {
		if _, err := os.Stat(filepath.Join(strategyCardsDir, s.ID+".md")); err != nil {
			t.Errorf("%s has no card: %v", s.ID, err)
			continue
		}
		out = append(out, s)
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

// TestStrategyCardFallbacks holds two review findings so that they cannot
// return. A dummy password hash does comparable work only: it is made from
// random bytes and its result never signs anyone in, also for an account
// without a stored hash. A character format protects a statement value only
// by where it lands: an identifier format outside quotes still names a column.
func TestStrategyCardFallbacks(t *testing.T) {
	hide := readCard(t, "hide-account-existence")
	repair, _ := cardSection(hide, "Repair")
	flat := strings.ToLower(strings.Join(strings.Fields(repair), " "))
	for _, want := range []string{"once from random bytes, never from a password written in code",
		"its result never signs anyone in", "an account without a stored hash never logs in"} {
		if !strings.Contains(flat, want) {
			t.Errorf("hide-account-existence Repair omits %q", want)
		}
	}
	fixed, _ := cardSection(hide, "Looks fixed, is not")
	if !strings.Contains(fixed, "fallback for a missing stored hash") {
		t.Error("hide-account-existence lacks the dummy-hash fallback among its partial repairs")
	}
	// No example anywhere falls back to a dummy hash or builds one from a
	// literal.
	fallback := regexp.MustCompile(`(\?\?|\|\||\bor\b)\s*\$?(dummy|DUMMY)|(?i)dummy\w*\s*(\?\?=|=)[^\n]*\(\s*['"]`)
	entries, err := os.ReadDir(strategyCardsDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		body, err := os.ReadFile(filepath.Join(strategyCardsDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for _, block := range regexp.MustCompile("(?s)```[a-z]+\n(.*?)\n```").FindAllStringSubmatch(string(body), -1) {
			if m := fallback.FindString(block[1]); m != "" {
				t.Errorf("%s: an example falls back to or hard-codes a dummy hash: %q", e.Name(), m)
			}
		}
	}

	bind := readCard(t, "bind-values")
	check, _ := cardSection(bind, "Check that it is real")
	flat = strings.Join(strings.Fields(check), " ")
	for _, want := range []string{"inside a quoted literal, ASCII letters, digits and underscore", "outside quotes, the digits 0 to 9 only",
		"a word or identifier format for a value outside quotes"} {
		if !strings.Contains(flat, want) {
			t.Errorf("bind-values protections omit %q", want)
		}
	}
	if strings.Contains(flat, "such as an identifier format") {
		t.Error("bind-values counts an identifier format as a protection")
	}

	// An async check that is not awaited is a promise, which is always true.
	passwords := readCard(t, "store-passwords-with-a-slow-hash")
	for _, want := range []string{"without `await` is always true, so every password signs in", "await scrypt(password"} {
		if !strings.Contains(passwords, want) {
			t.Errorf("store-passwords-with-a-slow-hash omits %q", want)
		}
	}
	fixed, _ = cardSection(bind, "Looks fixed, is not")
	if !strings.Contains(fixed, "`owner_id` passes") {
		t.Error("bind-values lacks the column name outside quotes among its partial repairs")
	}
	names, _ := cardSection(readCard(t, "map-names-to-a-list"), "Check that it is real")
	if !strings.Contains(strings.Join(strings.Fields(names), " "), "an identifier format or other filter of characters") {
		t.Error("map-names-to-a-list does not refuse an identifier format")
	}
}

// TestHideAccountExamplesRun runs the three login examples where the runtime
// is installed, and skips a language without it. Each prints one line per
// case; every line must be "ok". The checks are those of the review finding:
// no account, an account with a null, missing, empty, list or object hash, a
// truthy but not true check, the wrong and the right password, and Unicode.
func TestHideAccountExamplesRun(t *testing.T) {
	card := readCard(t, "hide-account-existence")
	example := func(lang string) string {
		m := regexp.MustCompile("(?s)```" + lang + "\n(.*?)\n```").FindStringSubmatch(card)
		if m == nil {
			t.Fatalf("no %s example", lang)
		}
		return m[1] + "\n"
	}
	for _, tc := range []struct{ runtime, file, code string }{
		{"node", "check.js", example("js") + `
const verify = (pw, stored) => stored === 'h:' + pw;
const truthy = () => 'yes';
const always = () => true;
const user = { passwordHash: 'h:pässwörd' };
(async () => {
  for (const [u, pw, v, want] of [[user, 'pässwörd', verify, true], [user, 'pässwörd', verify, false],
    [user, "' OR 1=1", verify, false], [null, 'x', verify, false], [undefined, 'x', truthy, false],
    [{ passwordHash: null }, '', truthy, false], [{}, '', truthy, false], [{ passwordHash: '' }, '', truthy, false],
    [{ passwordHash: ['h:x'] }, 'x', truthy, false], [{ passwordHash: { a: 1 } }, 'x', truthy, false],
    [null, 'x', always, false], [{ passwordHash: null }, 'x', always, false], [{}, 'x', always, false],
    [{ passwordHash: '' }, 'x', always, false], [user, 'pässwörd', truthy, false]]) {
    console.log((await checkLogin(u, pw, v, 'h:' + Math.random())) === want ? 'ok' : 'BAD');
  }
})();
`},
		{"python3", "check.py", example("python") + `
class U:
    def __init__(self, **kw): self.__dict__.update(kw)
verify = lambda pw, stored: stored == "h:" + pw
truthy = lambda pw, stored: "yes"
always = lambda pw, stored: True
user = U(password_hash="h:pässwörd")
for u, pw, v, want in [(user, "pässwörd", verify, True), (user, "pässwörd", verify, False),
        (user, "' OR 1=1", verify, False), (None, "x", truthy, False), (U(password_hash=None), "", truthy, False),
        (U(), "", truthy, False), (U(password_hash=""), "", truthy, False), (U(password_hash=["h:x"]), "x", truthy, False),
        (None, "x", always, False), (U(password_hash=None), "x", always, False), (U(), "x", always, False),
        (U(password_hash=""), "x", always, False),
        (U(password_hash={"a": 1}), "x", truthy, False), (user, "pässwörd", truthy, False)]:
    print("ok" if check_login(u, pw, v, "h:dummy") is want else "BAD")
`},
		{"php", "check.php", example("php") + `
$seeded = ['password_hash' => password_hash('pässwörd', PASSWORD_DEFAULT)];
foreach ([[$seeded, 'pässwörd', true], [$seeded, "pa\u{0308}sswo\u{0308}rd", false], [$seeded, "' OR 1=1", false],
    [null, '', false], [['password_hash' => null], '', false], [[], '', false], [['password_hash' => ''], '', false],
    [['password_hash' => ['a']], 'a', false], [['password_hash' => null], 'unused-dummy-password', false]] as [$u, $pw, $want]) {
    echo check_login($u, $pw) === $want ? "ok\n" : "BAD\n";
}
`},
	} {
		t.Run(tc.runtime, func(t *testing.T) {
			bin, err := exec.LookPath(tc.runtime)
			if err != nil {
				t.Skipf("%s is not installed", tc.runtime)
			}
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, tc.file), []byte(tc.code), 0o600); err != nil {
				t.Fatal(err)
			}
			args := []string{tc.file}
			if tc.runtime == "python3" {
				args = []string{"-I", tc.file}
			}
			cmd := exec.Command(bin, args...)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			lines := strings.Fields(string(out))
			if err != nil || len(lines) < 9 || slices.ContainsFunc(lines, func(l string) bool { return l != "ok" }) {
				t.Fatalf("%s: %v\n%s", tc.runtime, err, out)
			}
		})
	}
}
