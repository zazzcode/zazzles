package planpage

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// closedSet reads a closed set of the record from its schema, so a new word needs no change here.
func closedSet(t *testing.T, path ...string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "remediationplan", "testdata", "zazzles.audit.remediation-plan.v1.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var at any
	if err := json.Unmarshal(data, &at); err != nil {
		t.Fatal(err)
	}
	for _, key := range append(append([]string{"$defs"}, path...), "enum") {
		object, _ := at.(map[string]any)
		at = object[key]
	}
	var out []string
	list, _ := at.([]any)
	for _, word := range list {
		out = append(out, word.(string))
	}
	if len(out) == 0 {
		t.Fatalf("the schema has no closed set at %v", path)
	}
	return out
}

func TestEveryOpenReasonHasWords(t *testing.T) {
	covered := func(name string, set []string, has func(string) bool) {
		for _, word := range set {
			if !has(word) {
				t.Errorf("%s %q has no sentence", name, word)
			}
		}
	}
	in := func(words map[string]string) func(string) bool {
		return func(word string) bool { return strings.TrimSpace(words[word]) != "" }
	}
	covered("reason", closedSet(t, "Open", "properties", "reason"), in(openWords))
	covered("reason for no plan", closedSet(t, "NoPlan", "properties", "reason"), in(noPlanWords))
	checks := slices.DeleteFunc(closedSet(t, "NoPlan", "properties", "about"), func(word string) bool { return word == plan.AboutPlan })
	covered("check", checks, in(checkWords))
	covered("mark", closedSet(t, "Unit", "properties", "marks", "items"), func(word string) bool { return markWords[word].Sentence != "" && markWords[word].Tag != "" })
	covered("shape", closedSet(t, "Project", "properties", "shape"), func(word string) bool { return formWords[word] != "" && decideWords[word] != "" })
	covered("unit", closedSet(t, "Count", "properties", "of"), func(word string) bool { return countWords[word] != noun{} })
	covered("severity", closedSet(t, "StaysOpen", "properties", "severity"), in(severityWords))
	covered("status", closedSet(t, "SupportLine", "properties", "status"), in(statusWords))
	covered("state of an exploited advisory", closedSet(t, "StateAt", "properties", "state"), in(exploitedWords))
	for rule := plan.RuleNoPlan; rule <= plan.RuleNothingCompared; rule++ {
		if ruleWords[rule] == "" && rule != plan.RuleMigrationAlone && rule != plan.RuleFork {
			t.Errorf("rule %d has no sentence", rule)
		}
	}
}

// TestAWordWithoutASentenceIsAnError takes a sentence away, as if a later record had a new word.
func TestAWordWithoutASentenceIsAnError(t *testing.T) {
	taken := openWords[plan.ReasonPackageManagerDecides]
	delete(openWords, plan.ReasonPackageManagerDecides)
	defer func() { openWords[plan.ReasonPackageManagerDecides] = taken }()
	var b bytes.Buffer
	err := Write(&b, saved(t, "vuln-nextjs"))
	if err == nil || !strings.Contains(err.Error(), plan.ReasonPackageManagerDecides) || b.Len() > 0 {
		t.Errorf("error %v, %d bytes written", err, b.Len())
	}
}

// rowOf cuts the row of a pull request out of section 3 by the ID of one of its units.
func rowsOf(t *testing.T, r plan.Record, project int) []string {
	t.Helper()
	text := part(t, drawn(t, r), "p"+string(rune('1'+project))+"-requests")
	rows := strings.Split(text, `<tr class="request">`)[1:]
	for i := range rows {
		rows[i] = plain(rows[i])
	}
	return rows
}

func TestMarksSayWhatTheAgentDoes(t *testing.T) {
	sentences := map[string]string{
		plan.MarkRuntime:       "Today the remediation Agent does not ask before it raises a runtime, and its pull request does not carry this mark.",
		plan.MarkForcedVersion: "Today the remediation Agent does not ask before it applies a forced version, and its pull request does not carry this mark.",
		plan.MarkMigration:     "A major upgrade: at least one step leaves its version line. You approve it by merging its pull requests.",
	}
	const fromRaise = "The mark comes from the runtime raise that it stands on."
	seen := map[string]bool{}
	for name, r := range everyPage(t) {
		doc := drawn(t, r)
		for i, p := range r.Projects {
			if p.NoPlan != nil {
				continue
			}
			asks := false
			marks := map[string]bool{}
			// A row has one unit, or the forced versions with one place and one parent.
			units := slices.CompactFunc(slices.Clone(p.Units), func(a, b plan.Unit) bool {
				return a.Kind == plan.UnitForced && b.Kind == plan.UnitForced && a.Place == b.Place && a.Parent == b.Parent
			})
			rows := rowsOf(t, r, i)
			if len(rows) != len(units) {
				t.Fatalf("%s %s: %d rows for %d groups of units", name, p.Dir, len(rows), len(units))
			}
			for j, u := range units {
				for mark, sentence := range sentences {
					if got, want := strings.Contains(rows[j], sentence), slices.Contains(u.Marks, mark); got != want {
						t.Errorf("%s %s: the row of %s has the sentence of %s: %v, want %v", name, p.Dir, u.ID, mark, got, want)
					}
				}
				word := slices.Contains(u.Marks, plan.MarkRuntime) || slices.Contains(u.Marks, plan.MarkForcedVersion)
				if got := strings.Contains(rows[j], "Needs your word"); got != word {
					t.Errorf("%s %s: the row of %s asks for a word: %v, want %v", name, p.Dir, u.ID, got, word)
				}
				if got, want := strings.Contains(rows[j], "planned Major upgrade") || strings.Contains(rows[j], "Needs your word Major upgrade"), slices.Contains(u.Marks, plan.MarkMigration); got != want {
					t.Errorf("%s %s: the row of %s is tagged as a major upgrade: %v, want %v", name, p.Dir, u.ID, got, want)
				}
				inherited := slices.Contains(u.Marks, plan.MarkRuntime) && u.Kind != plan.UnitRuntime
				if got := strings.Contains(rows[j], fromRaise); got != inherited {
					t.Errorf("%s %s: the row of %s says that the mark comes from the raise: %v, want %v", name, p.Dir, u.ID, got, inherited)
				}
				seen["raise"] = seen["raise"] || inherited
				asks = asks || word
				for _, mark := range u.Marks {
					marks[mark], seen[mark] = true, true
				}
			}
			id := "p" + string(rune('1'+i))
			decide, picture := plain(part(t, doc, id+"-decide")), plain(part(t, doc, id+"-picture"))
			for mark, sentence := range sentences {
				if got := strings.Contains(decide, sentence); got != marks[mark] {
					t.Errorf("%s %s: section 1 has the sentence of %s: %v, want %v", name, p.Dir, mark, got, marks[mark])
				}
			}
			if got := strings.Contains(picture, agentIgnoresMark); got != asks {
				t.Errorf("%s %s: the line below the tree stands: %v, want %v", name, p.Dir, got, asks)
			}
		}
	}
	for _, what := range []string{plan.MarkRuntime, plan.MarkForcedVersion, plan.MarkMigration, "raise"} {
		if !seen[what] {
			t.Errorf("no record shows %s", what)
		}
	}
}

// TestMajorUpgradeAsksForNoWord holds the split of section 1: a major upgrade stands under its own label.
func TestMajorUpgradeAsksForNoWord(t *testing.T) {
	cards := func(r plan.Record) (word, major string) {
		doc := part(t, drawn(t, r), "p1-decide")
		cut := func(label string) string {
			_, rest, found := strings.Cut(doc, "<h4>"+label+"</h4>")
			if !found {
				return ""
			}
			card, _, _ := strings.Cut(rest, "</div>")
			return plain(card)
		}
		return cut("Needs your word"), cut("Major upgrade")
	}
	alone := made(t, madeProject("shed", madeStep("nail"), madeStep("beam", leaves)))
	word, major := cards(alone)
	if word != "" {
		t.Errorf("a plan with a major upgrade only asks for a word: %s", word)
	}
	has(t, "the label Major upgrade", major, "1 step leaves its version line: beam", "You approve it by merging its pull requests.")
	word, major = cards(saved(t, "vuln-nextjs"))
	has(t, "Needs your word", word, "1 forced version", "postcss", "minimatch", "not on this page yet.")
	lacks(t, "Needs your word", word, "mongodb-memory-server")
	has(t, "Major upgrade", major, "2 steps leave their version line: next, mongodb-memory-server")
}

// TestMajorUpgradeOfWhichTheLineIsNotKnown: a step can stand in Option B because nobody knows its line.
func TestMajorUpgradeOfWhichTheLineIsNotKnown(t *testing.T) {
	open := func(s *plan.Step) {
		noLine(s)
		for _, about := range []string{"line", "moves.line"} {
			s.Open = append(s.Open, plan.Open{About: about, Reason: plan.ReasonLineNotStated, Look: "both texts"})
		}
	}
	text := plain(drawn(t, made(t, madeProject("loft", madeStep("plank"), madeStep("hinge", open)))))
	has(t, "the page", text, unstatedMajor)
	lacks(t, "the page", text, "at least one step leaves its version line")
}

func TestPageSaysMajorUpgrade(t *testing.T) {
	for name, r := range everyPage(t) {
		lacks(t, name, strings.ToLower(plain(drawn(t, r))), "migration")
	}
}
