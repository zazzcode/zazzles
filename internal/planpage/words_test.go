package planpage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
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
	covered("shape", closedSet(t, "Project", "properties", "shape"), func(word string) bool {
		return formWords[word] != "" && (decideWords[word] != "" || word == plan.ShapeNone)
	})
	covered("unit", closedSet(t, "Count", "properties", "of"), func(word string) bool { return countWords[word] != noun{} })
	covered("severity", closedSet(t, "StaysOpen", "properties", "severity"), in(severityWords))
	covered("status", closedSet(t, "SupportLine", "properties", "status"), in(statusWords))
	covered("state of an exploited advisory", closedSet(t, "StateAt", "properties", "state"), in(exploitedWords))
	// The sentences of the page are those of the contract. A table of the page that says another thing than its copy
	// fails here, also for a word that no record shows.
	for name, both := range map[string][2]map[string]string{"open values": {openWords, openSaid}, "no plan": {noPlanWords, noPlanSaid},
		"failed checks": {checkWords, checkSaid}, "open fields": {aboutWords, aboutSaid}, "forms": {formWords, formSaid}} {
		for word := range both[0] {
			if got, want := unmarked(both[0][word]), both[1][word]; got != want {
				t.Errorf("%s, %s: the page says %q, and the contract %q", name, word, got, want)
			}
		}
		if len(both[0]) != len(both[1]) {
			t.Errorf("%s: the page has %d sentences, and the contract %d", name, len(both[0]), len(both[1]))
		}
	}
	for rule := plan.RuleOneStack; rule <= plan.RuleNothingCompared; rule++ {
		if ruleWords[rule] == "" && rule != plan.RuleMigrationAlone && rule != plan.RuleFork {
			t.Errorf("rule %d has no sentence", rule)
		}
	}
}

// takenOut takes a word out of a table, and gives back what puts it there again.
func takenOut[K comparable, V any](from map[K]V, word K) func() {
	taken := from[word]
	delete(from, word)
	return func() { from[word] = taken }
}

// TestAWordWithoutASentenceIsAnError takes a sentence away, as if a later record had a new word. The error names the
// word and what it is.
func TestAWordWithoutASentenceIsAnError(t *testing.T) {
	kind := &project{words: &words{}}
	kind.titleOf(&group{units: []plan.Unit{{Kind: "holiday"}}})
	if want := `the page has no words for the kind of pull request "holiday"`; kind.err == nil || kind.err.Error() != want {
		t.Errorf("another kind of pull request gives %v", kind.err)
	}
	next, today, fork := saved(t, "vuln-nextjs"), runtimeOfToday(t, plan.StatusEOL), forkWithValues(t)
	alone := made(t, madeProject("bay", madeStep("keel", leaves, credited(0))))
	for want, c := range map[string]struct {
		take   func() func()
		record plan.Record
	}{
		`reason "package_manager_decides"`:       {func() func() { return takenOut(openWords, plan.ReasonPackageManagerDecides) }, next},
		`reason for no plan "no_step_found"`:     {func() func() { return takenOut(noPlanWords, plan.NoPlanNoStepFound) }, made(t, without("quarry", plan.AboutPlan, plan.NoPlanNoStepFound))},
		`failed check "needs"`:                   {func() func() { return takenOut(checkWords, plan.CheckNeeds) }, notPlaced(t, plan.CheckNeeds)},
		`mark "forced_version"`:                  {func() func() { return takenOut(markWords, plan.MarkForcedVersion) }, next},
		`shape "migration_on_top"`:               {func() func() { return takenOut(formWords, plan.ShapeMigrationOnTop) }, next},
		`shape "fork"`:                           {func() func() { return takenOut(decideWords, plan.ShapeFork) }, fork},
		`unit of a count "affected_copies"`:      {func() func() { return takenOut(countWords, plan.OfAffectedCopies) }, next},
		`severity "high"`:                        {func() func() { return takenOut(severityWords, plan.SeverityHigh) }, today},
		`status "eol"`:                           {func() func() { return takenOut(statusWords, plan.StatusEOL) }, today},
		`state "cleared"`:                        {func() func() { return takenOut(exploitedWords, plan.ExploitedCleared) }, next},
		`rule of the recommendation "2"`:         {func() func() { return takenOut(ruleWords, plan.RuleOneStack) }, today},
		`place of the recommendation ""`:         {func() func() { return takenOut(majorAlone, "") }, alone},
		`place of the recommendation "option_b"`: {func() func() { return takenOut(forkWords, plan.PlaceOptionB) }, fork},
	} {
		putBack := c.take()
		var b bytes.Buffer
		if err := Write(&b, c.record); err == nil || err.Error() != "the page has no words for the "+want || b.Len() > 0 {
			t.Errorf("without a sentence for the %s: error %v, %d bytes written", want, err, b.Len())
		}
		putBack()
	}
}

// rowsOf gives the text of each row of the pull requests in section 3 of a project.
func rowsOf(t *testing.T, r plan.Record, project int) []string {
	t.Helper()
	return rowsIn(t, drawn(t, r), project)
}

func rowsIn(t *testing.T, doc string, project int) []string {
	t.Helper()
	text := part(t, doc, "p"+string(rune('1'+project))+"-requests")
	rows := strings.Split(text, `<tr><th scope="row">`)[1:]
	if len(rows) == 0 {
		t.Fatal("the table of pull requests has no row")
	}
	for i := range rows {
		rows[i] = plain(rows[i])
	}
	return rows
}

func TestMarksSayWhatTheAgentDoes(t *testing.T) {
	sentences := map[string]string{
		plan.MarkRuntime:       "Today the remediation Agent does not ask before it raises a runtime, unless stricter instructions apply. Its pull request does not carry this mark.",
		plan.MarkForcedVersion: "Today the remediation Agent does not ask before it applies a forced version, unless stricter instructions apply. Its pull request does not carry this mark.",
		plan.MarkMigration:     "A major upgrade: at least one step leaves its version line. You approve it by merging its pull requests.",
	}
	const (
		fromRaise = "The mark comes from the change of the runtime that it stands on."
		fromMajor = "The mark comes from the major upgrade that it stands on."
	)
	seen := map[string]bool{}
	for _, at := range chosenPages(t) {
		name, r, doc := at.name, at.record, at.doc
		for i, p := range r.Projects {
			if p.NoPlan != nil {
				continue
			}
			asks := false
			marks := map[string]bool{}
			// A row has one unit, or the forced versions with one place and one parent.
			var units []plan.Unit
			for _, u := range p.Units {
				if u.Kind != plan.UnitForced || !slices.ContainsFunc(units, func(o plan.Unit) bool { return o.Kind == u.Kind && o.Place == u.Place && o.Parent == u.Parent }) {
					units = append(units, u)
				}
			}
			rows := rowsIn(t, doc, i)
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
				below := slices.Contains(u.Marks, plan.MarkMigration) && u.Kind != plan.UnitSteps
				if got := strings.Contains(rows[j], fromMajor); got != below {
					t.Errorf("%s %s: the row of %s says that the mark comes from the major upgrade: %v, want %v", name, p.Dir, u.ID, got, below)
				}
				seen["major below"] = seen["major below"] || below
				asks = asks || word
				for _, mark := range u.Marks {
					marks[mark], seen[mark] = true, true
				}
			}
			id := "p" + string(rune('1'+i))
			decide, picture := plain(part(t, doc, id+"-decide")), plain(part(t, doc, id+"-picture"))
			word, major := card(t, doc, id, "Needs your word"), card(t, doc, id, "Major upgrade")
			lacks(t, name+" "+p.Dir+", Needs your word", word, "A major upgrade:", "Treated as a major upgrade", "You approve it", fromMajor)
			lacks(t, name+" "+p.Dir+", Major upgrade", major, "Today the remediation Agent", fromMajor)
			if got := strings.Contains(word, "Merged only with the major upgrade that"); got != slices.ContainsFunc(units, func(u plan.Unit) bool {
				return slices.Contains(u.Marks, plan.MarkMigration) && u.Kind != plan.UnitSteps
			}) {
				t.Errorf("%s %s: \"Needs your word\" names a major upgrade below: %v", name, p.Dir, got)
			}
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
	for _, what := range []string{plan.MarkRuntime, plan.MarkForcedVersion, plan.MarkMigration, "raise", "major below"} {
		if !seen[what] {
			t.Errorf("no record shows %s", what)
		}
	}
}

// TestMajorUpgradeAsksForNoWord holds the split of section 1: a major upgrade stands under its own label.
func TestMajorUpgradeAsksForNoWord(t *testing.T) {
	cards := func(r plan.Record) (word, major string) {
		doc := drawn(t, r)
		return card(t, doc, "p1", "Needs your word"), card(t, doc, "p1", "Major upgrade")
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
	if n := strings.Count(word, "Merged only with the major upgrade that it stands on: B, 1 of 1."); n != 1 {
		t.Errorf("%d of the two forced versions say that they stand on the major upgrade, want the one: %s", n, word)
	}
	has(t, "Major upgrade", major, "2 steps leave their version line: next, mongodb-memory-server")
}

// card gives the text of a card of section 1 by its label, "" without one.
func card(t *testing.T, doc, project, label string) string {
	t.Helper()
	_, rest, found := strings.Cut(part(t, doc, project+"-decide"), "<h4>"+label+"</h4>")
	if !found {
		return ""
	}
	text, _, _ := strings.Cut(rest, "</div>")
	return plain(text)
}

// TestMajorUpgradeOfWhichTheLineIsNotKnown: a step can stand in Option B because nobody knows its line.
func TestMajorUpgradeOfWhichTheLineIsNotKnown(t *testing.T) {
	text := plain(drawn(t, made(t, madeProject("loft", madeStep("plank"), madeStep("hinge", lineOpen)))))
	const treated = "Treated as a major upgrade: whether its steps leave their version line is not known from the versions."
	has(t, "the page", text, treated)
	lacks(t, "the page", text, "at least one step leaves its version line")

	// A fork can write one step in two ways that both stay inside the line. Then it is known that none leaves.
	in := madeProject("loft", madeStep("plank"), madeStep("mast"))
	in.OptionA = ptr(planInput(madeStep("plank"), madeStep("mast", func(s *plan.Step) { s.Edits[0].After, s.Edits[0].Target = "2.0.9", "2.0.9" })))
	inside := made(t, in)
	text = plain(drawn(t, inside))
	has(t, "a fork inside its lines", text, "No step leaves its version line, so no code change is expected.",
		"Major upgrade 1 other step: mast Treated as a major upgrade only because it stands in Option B alone. You approve it by merging its pull requests.")
	lacks(t, "a fork inside its lines", text, treated, "at least one step leaves its version line")
	is(t, "the whole page", told(drawn(t, inside)), pageText(inside))

	// A package can move across a line with a step whose own line has no value, so the card names such a step and says nothing of its line.
	across := drawn(t, saved(t, "M1"))
	has(t, "a step that is moved across a line", plain(across), "1 package moves across a version line as part of a step: parser 6.0.1 to 7.2.0 (by parser)")
	is(t, "its card", card(t, across, "p2", "Major upgrade"), "Only for Option B 1 step leaves its version line: forms 1 other step: parser A major upgrade: at least one step leaves its version line. You approve it by merging its pull requests.")
}

func TestPageSaysMajorUpgrade(t *testing.T) {
	for _, at := range allPages(t) {
		lacks(t, at.name, strings.ToLower(plain(at.doc)), "migration")
	}
}

// TestAFolderDoesNotReadAsAFullStop: the folder of a project is often ".", so it stands in an element of
// its own, and a sentence of the page does not end on it.
func TestAFolderDoesNotReadAsAFullStop(t *testing.T) {
	bare := regexp.MustCompile(`\s\.\.?\s*</(p|li|td|th|span|h\d|a|dd)>`)
	for _, at := range allPages(t) {
		name, r, doc := at.name, at.record, at.doc
		if found := bare.FindString(doc); found != "" {
			t.Errorf("%s ends a text on a folder: %q", name, found)
		}
		for i, p := range r.Projects {
			has(t, name, doc, fmt.Sprintf(`<h2 id="p%d">Project <code>%s</code> (%s)</h2>`, i+1, p.Dir, p.Ecosystem),
				fmt.Sprintf(`<h3>What was checked for project <code>%s</code> (%s)</h3>`, p.Dir, p.Ecosystem))
			if p.NoPlan != nil {
				has(t, name, doc, `Where to look: <code>`+html.EscapeString(p.NoPlan.Look)+`</code></span>`)
			}
		}
		if n, all := strings.Count(doc, "Where to look: <code>"), strings.Count(doc, "Where to look:"); n != all {
			t.Errorf("%s: %d of %d places to look stand in an element of their own", name, n, all)
		}
	}
	own := func(dir string) string {
		return drawn(t, changed(t, made(t, madeProject(dir, madeStep("flour"))), func(b *plan.Beside) {
			b.JudgedOn = &plan.JudgedOn{Name: "oven", IsToday: plan.IsTodayNotKnown}
			b.ReleaseAge.State = plan.AgeNotKnown
		}))
	}
	has(t, "the root", own("."), "<code>remediation.json, the runtime of the project at the top of the repository (.)</code>",
		"<code>remediation.json, the release age of the project at the top of the repository (.)</code>")
	has(t, "another folder", own("web"), "<code>remediation.json, the runtime of project web</code>")
}

// TestTheLettersAreTwoPlacesOnOneStack: only one stack with two places to stop says so.
func TestTheLettersAreTwoPlacesOnOneStack(t *testing.T) {
	const letters = "Option A and Option B name the two places to stop on this one stack, not two stacks."
	seen := map[bool]int{}
	for _, at := range allPages(t) {
		name, r, doc := at.name, at.record, at.doc
		for i, p := range r.Projects {
			text := plain(part(t, doc, fmt.Sprintf("p%d", i+1)))
			two := p.Shape == plan.ShapeMigrationOnTop || p.Shape == plan.ShapeMigrationAlone && len(p.Ends) == 2
			if got := strings.Count(text, letters); got != map[bool]int{true: 1}[two] {
				t.Errorf("%s %s, %s: the sentence stands %d times", name, p.Dir, p.Shape, got)
			}
			seen[two]++
		}
	}
	dock := madeProject("dock", madeStep("crane", leaves))
	dock.OptionA = ptr(planInput(madeStep("buoy", forced)))
	has(t, "a major upgrade alone with an evaluated Option A", firstPart(t, made(t, dock), "-decide"), "One recommended plan. "+letters)
	has(t, "vuln-nextjs", firstPart(t, saved(t, "vuln-nextjs"), "-decide"), "a place to stop below the major upgrades. "+letters+" You decide how far up to merge.")
	if seen[true] < 3 || seen[false] < 3 {
		t.Errorf("the records have the sentence %d times and lack it %d times", seen[true], seen[false])
	}
}

// TestIdentifiersStandInCode: a path, a version, a package and an ID stand in an element for code, wherever
// the page prints them. The planner's own sentences have none that a reader could find.
func TestIdentifiersStandInCode(t *testing.T) {
	inCode := regexp.MustCompile(`(?s)<code>.*?</code>`)
	identifier := regexp.MustCompile(`(--[a-z]|\b(bead-\d|putty|mason|loom-\d|beef001|tar\b|grout|old-shard|chisel|wheel-\d|crust-\d|file-\d|(ledger|second|third|oven)\.toml|remediation(-plan)?\.json|\d+\.\d+\.\d+|SLATE-\d+|CHALK-\d|c0ffee|search:))`)
	attribute := regexp.MustCompile(`="[^"]*"`)
	for _, at := range allPages(t) {
		if !strings.HasPrefix(at.name, "random-") {
			continue
		}
		body := inCode.ReplaceAllString(attribute.ReplaceAllString(at.doc, `=""`), "")
		if found := identifier.FindAllString(plain(body), -1); len(found) > 0 {
			t.Errorf("%s has outside of code: %q", at.name, found)
		}
		lacks(t, at.name, at.doc, "<code>Audit credits") // a sentence is no identifier
	}
	if strings.Contains(allPages(t)[0].doc, identifierMark) {
		t.Error("a mark of the view stands on the page")
	}
}

// TestRegionsNameTheirProject: several projects have regions of one kind, and a list of them must tell which.
func TestRegionsNameTheirProject(t *testing.T) {
	region := regexp.MustCompile(`role="region" aria-label="([^"]*)"`)
	for _, at := range allPages(t) {
		seen := map[string]bool{}
		for _, found := range region.FindAllStringSubmatch(at.doc, -1) {
			if seen[found[1]] {
				t.Errorf("%s has two regions %q", at.name, found[1])
			}
			seen[found[1]] = true
		}
	}
	has(t, "juice-shop", drawn(t, saved(t, "juice-shop")), `aria-label="Each pull request, project frontend (npm)"`)
	has(t, "vuln-nextjs", drawn(t, saved(t, "vuln-nextjs")), `aria-label="Each pull request"`)
}
