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

// The sentences for a project without a plan, and for the check that failed, copied from contract 03, D-4.
var (
	reasonsWithoutPlan = map[string]string{
		plan.NoPlanProjectNotAudited:          "Audit did not audit this project.",
		plan.NoPlanEvaluationUnsupported:      "Audit cannot work out recommendations for this project.",
		plan.NoPlanRecommendationsNotComputed: "This run has no recommendations. Run Audit with --remediation-facts to ask for them.",
		plan.NoPlanDigestUnbalanced:           "Audit wrote no rows for this project: a count did not add up, or a record was too large. The smaller plan in remediation.json is not shown in its place.",
		plan.NoPlanNothingAffected:            "No affected dependency was found, so there is nothing to plan.",
		plan.NoPlanPinsWithoutOrder:           "Audit found fixed releases for single pinned packages and no order for them. What must move together is not known.",
		plan.NoPlanNoStepFound:                "Audit looked for repairs and found none.",
		plan.NoPlanNotPlaced:                  "Audit found steps for this project and could not put them into an order that holds. This concerns this project only.",
		plan.NoPlanEvidenceIncomplete:         "The saved data was not enough for a plan.",
	}
	checksThatFailed = map[string]string{
		plan.CheckInput:   "A step is not complete.",
		plan.CheckRuntime: "Steps need two different runtimes.",
		plan.CheckUnits:   "A step needs two pull requests that do not stand on each other.",
		plan.CheckNeeds:   "A step would stand where something that it needs is missing.",
		plan.CheckBalance: "A step or a count is missing or was counted twice.",
	}
)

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
	drawable := slices.DeleteFunc(closedSet(t, "Project", "properties", "shape"), func(word string) bool { return word == plan.ShapeNone })
	covered("shape", drawable, func(word string) bool { return slices.Contains(shapes, word) })
	covered("unit", closedSet(t, "Count", "properties", "of"), func(word string) bool { return countWords[word] != noun{} })
	covered("severity", closedSet(t, "StaysOpen", "properties", "severity"), in(severityWords))
	covered("status", closedSet(t, "SupportLine", "properties", "status"), in(statusWords))
	covered("state of an exploited advisory", closedSet(t, "StateAt", "properties", "state"), in(exploitedWords))
	// The sentences of the page are those of the contract. A table of the page that says another thing than its copy
	// fails here, also for a word that no record shows.
	for name, both := range map[string][2]map[string]string{"open values": {openWords, openSaid}, "no plan": {noPlanWords, reasonsWithoutPlan},
		"failed checks": {checkWords, checksThatFailed}, "open fields": {aboutWords, aboutSaid}} {
		for word := range both[0] {
			if got, want := unmarked(both[0][word]), both[1][word]; got != want {
				t.Errorf("%s, %s: the page says %q, and the contract %q", name, word, got, want)
			}
		}
		if len(both[0]) != len(both[1]) {
			t.Errorf("%s: the page has %d sentences, and the contract %d", name, len(both[0]), len(both[1]))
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
	for want, c := range map[string]struct {
		take   func() func()
		record plan.Record
	}{
		`reason "package_manager_decides"`:   {func() func() { return takenOut(openWords, plan.ReasonPackageManagerDecides) }, next},
		`reason for no plan "no_step_found"`: {func() func() { return takenOut(noPlanWords, plan.NoPlanNoStepFound) }, made(t, without("quarry", plan.AboutPlan, plan.NoPlanNoStepFound))},
		`failed check "needs"`:               {func() func() { return takenOut(checkWords, plan.CheckNeeds) }, notPlaced(t, plan.CheckNeeds)},
		`shape "migration_on_top"`: {func() func() {
			all := shapes
			shapes = []string{plan.ShapeOneStack}
			return func() { shapes = all }
		}, next},
		`unit of a count "affected_copies"`:      {func() func() { return takenOut(countWords, plan.OfAffectedCopies) }, next},
		`severity "high"`:                        {func() func() { return takenOut(severityWords, plan.SeverityHigh) }, today},
		`status "eol"`:                           {func() func() { return takenOut(statusWords, plan.StatusEOL) }, today},
		`state "cleared"`:                        {func() func() { return takenOut(exploitedWords, plan.ExploitedCleared) }, next},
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

// TestASeverityHasOneWord: another word in the catalog changes each place that names the severity.
func TestASeverityHasOneWord(t *testing.T) {
	today := runtimeOfToday(t, plan.StatusEOL)
	word := regexp.MustCompile(`(?i)\bhigh\b`)
	before := len(word.FindAllString(plain(drawn(t, today)), -1))
	was := severityWords[plan.SeverityHigh]
	severityWords[plan.SeverityHigh] = "Grave"
	defer func() { severityWords[plan.SeverityHigh] = was }()
	text := plain(drawn(t, today))
	if left, now := word.FindAllString(text, -1), strings.Count(strings.ToLower(text), "grave"); len(left) > 0 || before == 0 || now != before {
		t.Errorf("%d places say high, and with another word %d say high and %d the new word", before, len(left), now)
	}
}

// ---- reading a page ----

// atMost reports what many pages have wrong in one line: how many, and the first three.
func atMost(t *testing.T, wrong []string, what string) {
	t.Helper()
	if len(wrong) > 0 {
		t.Errorf("%d %s: %s", len(wrong), what, strings.Join(wrong[:min(3, len(wrong))], "; "))
	}
}

// readCard gives the text of a card by its title: a phase, an option, or the plan.
func readCard(t *testing.T, doc, id, title string) string {
	t.Helper()
	for _, card := range strings.Split(part(t, doc, id), `<section class="card`)[1:] {
		card, _, _ = strings.Cut(card, "</section>")
		_, card, _ = strings.Cut(card, ">")
		if strings.Contains(card, "<h3>"+title+"</h3>") {
			return plain(card)
		}
	}
	t.Fatalf("part %s has no card %q", id, title)
	return ""
}

// fold gives what stands in a fold of a part, by the name of the fold.
func fold(t *testing.T, doc, id, name string) string {
	t.Helper()
	_, rest, found := strings.Cut(part(t, doc, id), "<details><summary>"+name+"</summary>")
	if !found {
		t.Fatalf("part %s has no fold %q", id, name)
	}
	depth := 1
	for _, tag := range regexp.MustCompile(`<details|</details>`).FindAllStringIndex(rest, -1) {
		if rest[tag[0]+1] == '/' {
			depth--
		} else {
			depth++
		}
		if depth == 0 {
			return rest[:tag[0]]
		}
	}
	t.Fatalf("the fold %q has no end", name)
	return ""
}

const (
	foldRequests = "Every pull request, with its version changes and commands"
	foldWarnings = "Warnings requiring attention"
	foldChecks   = "What was checked"
)

func warningsOf(t *testing.T, r plan.Record, id string) string {
	t.Helper()
	return plain(fold(t, drawn(t, r), id, foldWarnings))
}

// rowsOf gives the text of each row of the pull requests in the details of a project.
func rowsOf(t *testing.T, r plan.Record, project int) []string {
	t.Helper()
	return rowsIn(t, drawn(t, r), project)
}

func rowsIn(t *testing.T, doc string, project int) []string {
	t.Helper()
	rows := strings.Split(fold(t, doc, fmt.Sprintf("p%d", project+1), foldRequests), `<tr><th scope="row">`)[1:]
	if len(rows) == 0 {
		t.Fatal("the table of pull requests has no row")
	}
	for i := range rows {
		rows[i] = plain(rows[i])
	}
	return rows
}

// pathStop is a step of the path as the page draws it. Head is its number, title and notes, and Ask its decision.
type pathStop struct {
	Class, Head, Ask string
	Boxes            []pathBox
}

type pathBox struct{ Name, Tags, Text string }

// readPath reads the steps of the path with the box of each pull request.
func readPath(t *testing.T, doc, id string) []pathStop {
	t.Helper()
	var out []pathStop
	for _, text := range strings.Split(part(t, doc, id+"-path"), `<div class="step `)[1:] {
		class, text, _ := strings.Cut(text, `">`)
		head, boxes, _ := strings.Cut(text, `<div class="requests">`)
		head, ask, _ := strings.Cut(head, `<div class="ask">`)
		s := pathStop{Class: class, Head: plain(head), Ask: plain(ask)}
		for _, box := range strings.Split(boxes, `<div class="request">`)[1:] {
			box, _, _ = strings.Cut(box, "</div>")
			name, _, _ := strings.Cut(strings.TrimPrefix(box, "<p><strong>"), "</strong>")
			tags := ""
			for _, tag := range regexp.MustCompile(`<span class="tag [a-z]+">([^<]*)</span>`).FindAllStringSubmatch(box, -1) {
				tags += "[" + tag[1] + "]"
			}
			s.Boxes = append(s.Boxes, pathBox{name, tags, plain(box)})
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		t.Fatalf("part %s has no path", id)
	}
	return out
}

// ---- words on every page ----

// TestDecisionRequiredStandsWhereATradeIs: a forced version and a change of the runtime ask for a decision, and
// nothing else does. A major upgrade does not: its phase or option states the trade.
func TestDecisionRequiredStandsWhereATradeIs(t *testing.T) {
	normal := regexp.MustCompile(`^Step \d+ (Tests|\d+ (update|major upgrade|package)s?)\b`)
	seen := map[bool]int{}
	for _, at := range allPages(t) {
		for i, p := range at.record.Projects {
			if p.NoPlan != nil {
				continue
			}
			id := fmt.Sprintf("p%d", i+1)
			for _, s := range readPath(t, at.doc, id) {
				trade := !normal.MatchString(s.Head)
				if trade != (s.Ask != "") {
					t.Errorf("%s %s: %q has the decision %q", at.name, id, s.Head, s.Ask)
				}
				if trade {
					has(t, at.name, s.Ask, "Decision required Merge or close? ", " Merge: ", " Close without merging: ")
				}
				seen[trade]++
			}
			cards := plain(part(t, at.doc, id))
			cards, _, _ = strings.Cut(cards, "The path, step by step")
			trades := slices.ContainsFunc(p.Units, func(u plan.Unit) bool { return u.Kind == plan.UnitForced || u.Kind == plan.UnitRuntime })
			if strings.Contains(cards, "Decision required") != trades {
				t.Errorf("%s %s: the cards ask for a decision: %v, want %v", at.name, id, !trades, trades)
			}
		}
	}
	if seen[true] < 100 || seen[false] < 100 {
		t.Errorf("the pages have %d steps with a trade and %d without", seen[true], seen[false])
	}
}

// TestADecisionSaysWhatFollows has the three things that a decision must say: the trade, what follows from a merge, and
// what stays open or must be closed too.
func TestADecisionSaysWhatFollows(t *testing.T) {
	const forcing = "Another library asks for the old version. We force the fixed one and test it. No pull request if the tests fail. Merge: fixed, and the tests passed. Close without merging: it stays open."
	shop := readPath(t, drawn(t, saved(t, "juice-shop")), "p1")
	is(t, "three forced versions", shop[2].Ask, "Decision required Merge or close? "+forcing+" All of them closed: 3 of the plan's 51 fixes are missing.")
	is(t, "a runtime that a step needs", shop[3].Ask, "Decision required Merge or close? Your builds and servers then run on Node 26.x. All tests of the application run on it first. No merge if they fail. "+
		"Merge: Node 26.x gets security fixes until 2029-04-30. Close without merging: you stay on Node 22.x, without security fixes after 2027-04-30. Close pull request 12 too: sanitize-html needs the new version. 1 of the plan's 51 fixes is missing.")
	symfony := readPath(t, drawn(t, saved(t, "vuln-symfony")), "p1")
	is(t, "a runtime that no step needs", symfony[2].Ask, "Decision required Merge or close? Your builds and servers then run on PHP 8.6.x. All tests of the application run on it first. No merge if they fail. "+
		"Merge: PHP 8.6.x gets security fixes until 2030-12-31. Close without merging: you stay on PHP 8.1.x, without security fixes after 2025-12-31. Audit worked the counts of this part out for PHP 8.6.x, so they can differ.")
	unread := readPath(t, drawn(t, made(t, madeProject("west", madeStep("spoke", notRead)))), "p1")
	is(t, "a range that was not read", unread[1].Ask, "Decision required Merge or close? Whether a library accepts the fixed version is not known. We force it and test it. No pull request if the tests fail. "+
		"Merge: fixed, and the tests passed. Close without merging: it stays open.")
}

// TestAForcedVersionThatFixesNothingSaysSo: Audit can credit a forced version with no fix. Then a merge fixes nothing.
func TestAForcedVersionThatFixesNothingSaysSo(t *testing.T) {
	idle := readPath(t, drawn(t, made(t, madeProject("west", madeStep("spoke"), madeStep("rim", forced, credited(0))))), "p1")[2]
	has(t, "the step", idle.Head, "Audit credits it with no fix.")
	lacks(t, "its decision", idle.Ask, "Merge: fixed", "it stays open")
}

// TestAForcedVersionUnderAnotherOne: when one forced version needs another one, a reader who closes the lower one must
// close the other one too, so the decision names it.
func TestAForcedVersionUnderAnotherOne(t *testing.T) {
	doc := drawn(t, made(t, madeProject("west", madeStep("spoke"), madeStep("rim", forced), madeStep("tyre", forced, needing("rim")))))
	s := readPath(t, doc, "p1")[2]
	has(t, "the box above", s.Boxes[1].Text, "tyre", "Stacked on pull request 3 ")
	lacks(t, "the step", s.Head, "Nothing is stacked on them")
	has(t, "its decision", strings.ToLower(s.Ask), "pull request 4 of 4")
}

// TestAMajorUpgradeIsNoDecision: a plan with a major upgrade alone asks for no decision, and its phase says what it costs.
func TestAMajorUpgradeIsNoDecision(t *testing.T) {
	doc := drawn(t, made(t, madeProject("shed", madeStep("nail"), madeStep("beam", leaves))))
	lacks(t, "the page", plain(doc), "Decision required", "Merge or close?")
	has(t, "Phase 2", readCard(t, doc, "p1", "Phase 2 · Major upgrades"), "Rework Likely. 1 package moves to a new major version: beam. How much code must change is not known before it is tried.")
}

// TestWhatTheVersionsSayOfRework: "None expected" needs that every version says so.
func TestWhatTheVersionsSayOfRework(t *testing.T) {
	open := drawn(t, made(t, madeProject("loft", madeStep("plank"), madeStep("hinge", lineOpen))))
	has(t, "a line that is not known", readCard(t, open, "p1", "Phase 2 · Upgrades"), "Rework Not known. The versions do not say whether 1 step is a major upgrade.")
	has(t, "the phase below", readCard(t, open, "p1", "Phase 1 · Updates only"), "Rework None expected. Every package stays within its current major version.")
	both := drawn(t, made(t, madeProject("loft", madeStep("hinge", lineOpen), madeStep("beam", leaves))))
	has(t, "a line that is not known beside a major upgrade", readCard(t, both, "p1", "The plan · Major upgrade"),
		"Rework Likely. 1 package moves to a new major version: beam. The versions do not say whether 1 step is a major upgrade.")
	// A major upgrade can take other packages across a line with it.
	parent := drawn(t, made(t, madeProject("loft", madeStep("roof", leaves, func(s *plan.Step) {
		s.Moves = append(s.Moves, plan.Move{Name: "slate", From: "1.0.0", To: "2.0.0", Line: plan.LineLeaves}, plan.Move{Name: "gutter", From: "4.1.0", To: "4.2.0", Line: plan.LineInside})
	}))))
	has(t, "a major upgrade that moves another package", readCard(t, parent, "p1", "The plan · Major upgrade"),
		"Rework Likely. 1 package moves to a new major version: roof. 1 package moves across a version line as part of a step.")
	// A package can move across a line with a step that stays inside its own.
	has(t, "a package that a step moves", readCard(t, drawn(t, saved(t, "vuln-nextjs")), "p1", "Phase 1 · Updates only"),
		"Rework None expected. 1 package moves across a version line as part of a step. Runtime")
}

// TestTheTradeAgreesWithTheCards: an option is merged with the steps that both options have, so the sentence on the
// trade can say that no code change is expected only when the card says so.
func TestTheTradeAgreesWithTheCards(t *testing.T) {
	var wrong []string
	for _, at := range allPages(t) {
		for i, p := range at.record.Projects {
			if p.Shape != plan.ShapeFork {
				continue
			}
			id := fmt.Sprintf("p%d", i+1)
			opening := openingOf(t, at.doc, id)
			other := map[string]string{plan.PlaceOptionA: plan.PlaceOptionB, plan.PlaceOptionB: plan.PlaceOptionA}
			for option, place := range map[string]string{"Option A": plan.PlaceOptionA, "Option B": plan.PlaceOptionB} {
				title := option + " · Updates only"
				for _, c := range []struct {
					forced     bool
					line, what string
				}{{true, plan.LineNotStated, "Updates and forced versions"}, {true, plan.LineLeaves, "Updates and forced versions"},
					{false, plan.LineNotStated, "Upgrades"}, {false, plan.LineLeaves, "Major upgrades"}} {
					if slices.ContainsFunc(p.Steps, func(s plan.Step) bool {
						return s.Place != other[place] && isForced(s) == c.forced && s.Line == c.line
					}) {
						title = option + " · " + c.what
					}
				}
				card := readCard(t, at.doc, id, title)
				if strings.Contains(opening, "For "+option+" no code change is expected.") && !strings.Contains(card, "Rework None expected.") {
					wrong = append(wrong, at.name+" "+id+", "+option)
				}
			}
		}
	}
	slices.Sort(wrong)
	atMost(t, wrong, "options need no code change in the trade, and perhaps or likely one on the card")
}

// TestAnOptionInsideItsLinesIsNoMajorUpgrade: a fork can write one step in two ways that both stay inside the line.
func TestAnOptionInsideItsLinesIsNoMajorUpgrade(t *testing.T) {
	in := madeProject("loft", madeStep("plank"), madeStep("mast"))
	in.OptionA = ptr(planInput(madeStep("plank"), madeStep("mast", func(s *plan.Step) { s.Edits[0].After, s.Edits[0].Target = "2.0.9", "2.0.9" })))
	text := plain(part(t, drawn(t, made(t, in)), "p1"))
	has(t, "a fork inside its lines", text, "Rework None expected. Every package stays within its current major version.")
	lacks(t, "a fork inside its lines", text, "Major upgrade", "major upgrades")
}

// TestWordsThatThePageNeverUses: counts are exact, a major upgrade has one name, and nothing planned is called done.
func TestWordsThatThePageNeverUses(t *testing.T) {
	never := regexp.MustCompile(`(?i)migration|\babout \d|\bat least \d+ (?:[a-z]+ )*?(?:fix|vulnerable|of\b)|\b(?:is|are|was|were) (?:done|merged|open now)\b|\btests (?:have )?passed\b`)
	for _, at := range allPages(t) {
		// What a merge gives is said of the time after it, and only there the tests have passed.
		text := strings.ReplaceAll(plain(at.doc), "Merge: fixed, and the tests passed.", "")
		text = strings.ReplaceAll(text, "Merge: the forced version is in place, and the tests passed.", "")
		text = strings.ReplaceAll(text, "Merge: the forced version is in place, and the tests passed. A new audit shows", "")
		text = strings.ReplaceAll(text, "when every planned pull request is merged and holds", "")
		text = strings.ReplaceAll(text, "when every pull request of the option that you choose is merged and holds", "")
		text = strings.ReplaceAll(text, "whether Option B can still be reached after Option A is merged", "")
		if found := never.FindString(text); found != "" {
			t.Errorf("%s says %q", at.name, found)
		}
	}
}

// TestPhasesAreNotOptions: "Option A" and "Option B" are two plans of which one is merged. One plan has phases or neither.
func TestPhasesAreNotOptions(t *testing.T) {
	option, phase := regexp.MustCompile(`(?i)option [ab]\b|two options`), regexp.MustCompile(`(?i)phase \d`)
	var wrong []string
	seen := map[string]int{}
	for _, at := range allPages(t) {
		for i, p := range at.record.Projects {
			text := plain(part(t, at.doc, fmt.Sprintf("p%d", i+1)))
			options, phases := option.MatchString(text), phase.MatchString(text)
			if p.NoPlan != nil { // its reason can have Audit's own words, and they can name an option
				continue
			}
			if options != (p.Shape == plan.ShapeFork) || options && phases {
				wrong = append(wrong, fmt.Sprintf("%s %s is a %s: options %v, phases %v", at.name, p.Dir, p.Shape, options, phases))
			}
			if lead := strings.Contains(text, "One plan, in two phases."); lead != phases {
				t.Errorf("%s %s: the part begins with two phases: %v, and names one: %v", at.name, p.Dir, lead, phases)
			}
			for what, is := range map[string]bool{"options": options, "phases": phases, "neither": !options && !phases} {
				if is {
					seen[what]++
				}
			}
		}
	}
	atMost(t, wrong, "parts call a phase an option, or an option a phase")
	if seen["options"] < 20 || seen["phases"] < 20 || seen["neither"] < 20 {
		t.Errorf("the records show %v", seen)
	}
}

// TestANameKeepsItsCapital: "Option A" and "Phase 1" are names, so they have a capital letter inside a sentence too.
func TestANameKeepsItsCapital(t *testing.T) {
	small := regexp.MustCompile(`.{0,30}\b(option [AB]|phase [12])\b.{0,10}`)
	var wrong []string
	for _, at := range allPages(t) {
		if found := small.FindString(plain(at.doc)); found != "" {
			wrong = append(wrong, fmt.Sprintf("%s says %q", at.name, found))
		}
	}
	atMost(t, wrong, "pages write a name small")
}

// TestAFolderDoesNotReadAsAFullStop: the folder of a project is often ".", so the page names that one in words, and a
// sentence of the page does not end on a folder.
func TestAFolderDoesNotReadAsAFullStop(t *testing.T) {
	bare := regexp.MustCompile(`\s\.\.?\s*</(p|li|td|th|span|h\d|a|dd)>`)
	for _, at := range allPages(t) {
		name, r, doc := at.name, at.record, at.doc
		if found := bare.FindString(doc); found != "" {
			t.Errorf("%s ends a text on a folder: %q", name, found)
		}
		for i, p := range r.Projects {
			called := "<code>" + html.EscapeString(p.Dir) + "</code> directory"
			if p.Dir == "." {
				called = "Root directory"
			}
			has(t, name, doc, fmt.Sprintf(`<h2 id="p%d">%s <small>%s · `, i+1, called, p.Ecosystem))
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

// TestTheRepositoryNamesItsParts: only a repository with several parts says what it contains, and each part has a link.
func TestTheRepositoryNamesItsParts(t *testing.T) {
	lead := func(r plan.Record) string {
		doc := drawn(t, r)
		return plain(doc[strings.Index(doc, `id="agent-is-behind"`):strings.Index(doc, `<h2 id="p1"`)])
	}
	lacks(t, "one part", lead(noLines(t)), "monorepo", "directory", "directories")
	has(t, "two directories", lead(saved(t, "juice-shop")), "juice-shop is a monorepo. 2 directories have their own dependencies, and each has its own part below: Root directory , frontend directory .")
	other := func(dir string) plan.ProjectInput {
		in := madeProject(dir, madeStep("reed"))
		in.Ecosystem = "woven"
		return in
	}
	pier := madeProject("pier", madeStep("plank"))
	has(t, "two kinds in one directory", lead(made(t, pier, other("pier"))), "clay-shop has 2 kinds of dependencies in one directory. Each has its own part below: pier directory (made-up) , pier directory (woven) .")
	has(t, "three parts in two directories", lead(made(t, pier, other("pier"), other("quay"))), "clay-shop is a monorepo. Its dependencies stand in 3 parts below: pier directory (made-up) , pier directory (woven) , quay directory (woven) .")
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
		body := inCode.ReplaceAllString(attribute.ReplaceAllString(shown(at.doc), `=""`), "")
		if found := identifier.FindAllString(plain(body), -1); len(found) > 0 {
			t.Errorf("%s has outside of code: %q", at.name, found)
		}
		lacks(t, at.name, at.doc, "<code>Audit credits") // a sentence is no identifier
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
	has(t, "juice-shop", drawn(t, saved(t, "juice-shop")), `aria-label="Each pull request, frontend (npm)"`)
	has(t, "vuln-nextjs", drawn(t, saved(t, "vuln-nextjs")), `aria-label="Each pull request"`)
}

// TestTheTradeNamesEasierMaintenanceOnlyWhenItIsTrue: the sentence needs a runtime that leaves a line whose support ended
// or ends soon, for the supported line that the record names.
func TestTheTradeNamesEasierMaintenanceOnlyWhenItIsTrue(t *testing.T) {
	const easier = "easier"
	has(t, "juice-shop", openingOf(t, drawn(t, saved(t, "juice-shop")), "p1"),
		"It also makes future upgrades and maintenance easier: Node 26.x is supported until 2029-04-30, and support of Node 22.x ends on 2027-04-30.")
	for _, name := range []string{"vuln-nextjs", "vuln-symfony", "F1"} { // no change of a runtime that a phase needs, or no line of today
		lacks(t, name, firstPart(t, saved(t, name), ""), easier)
	}
	for name, change := range map[string]func(*plan.Support){
		"the line of today is supported":     func(s *plan.Support) { s.Today.Status = plan.StatusSupported },
		"the line of today is not known":     func(s *plan.Support) { s.Today = nil },
		"the support of today is not known":  func(s *plan.Support) { s.Today.Status = plan.StatusUnknown },
		"the new line ends soon too":         func(s *plan.Support) { s.Suggested.Status = plan.StatusEnding },
		"the schedule is about another line": func(s *plan.Support) { s.Suggested.Line = "25.x" },
	} {
		r := changed(t, saved(t, "juice-shop"), func(b *plan.Beside) { change(&b.Support[0]) })
		lacks(t, name, openingOf(t, drawn(t, r), "p1"), easier)
	}
	ended := changed(t, saved(t, "juice-shop"), func(b *plan.Beside) {
		b.Support[0].Today.Status, b.Support[0].Today.End, b.Support[0].Suggested.End = plan.StatusEOL, nil, nil
	})
	has(t, "support without dates", openingOf(t, drawn(t, ended), "p1"), "maintenance easier: Node 26.x is supported, and Node 22.x no longer is.")
}

// TestNoOptionClaimsWhatBothHave: when steps of both options wait for the runtime, both leave the line whose support
// ended. So neither of them makes later work easier than the other one.
func TestNoOptionClaimsWhatBothHave(t *testing.T) {
	fork := func(ofA ...func(*plan.Step)) string {
		in := madeProject("bay", madeStep("mast", leaves, waits))
		in.OptionA, in.Runtimes = ptr(planInput(madeStep("mast", ofA...))), []plan.Runtime{kiln()}
		return openingOf(t, drawn(t, changed(t, made(t, in), func(b *plan.Beside) {
			b.Support = []plan.Support{{Runtime: ptr("kiln"), Name: "kiln", DeclaredIn: []string{}, Today: &plan.SupportLine{Line: "7", Status: plan.StatusEOL, End: ptr("2025-01")},
				Suggested: &plan.SupportLine{Line: "9", Status: plan.StatusSupported}}}
		})), "p1")
	}
	has(t, "only Option B needs the runtime", fork(), "It also makes future upgrades and maintenance easier: Kiln 9 is supported, and support of Kiln 7 ended on 2025-01.")
	lacks(t, "both options need it", fork(waits), "easier")
}

// TestAPageSaysNoMoreThanTheRecord has a record for each rule on what a sentence may say, and the sentence that would
// say too much.
func TestAPageSaysNoMoreThanTheRecord(t *testing.T) {
	withRuntime := func(steps ...plan.Step) plan.ProjectInput {
		in := madeProject("loft", steps...)
		in.Affected, in.Runtimes = count(20, plan.BasisEvaluated), []plan.Runtime{kiln()}
		return in
	}
	withStop := func(in plan.ProjectInput, steps ...plan.Step) plan.ProjectInput {
		in.OptionA = ptr(planInput(steps...))
		return in
	}
	named := func(name string) func(*plan.Step) { return func(s *plan.Step) { s.Name = name } }
	unread := func(s *plan.Step) {
		s.Runtime = plan.StepRuntime{State: plan.RuntimeNotVerified, Requires: "9"}
		s.Open = append(s.Open, plan.Open{About: "runtime", Reason: plan.ReasonRuntimeAboveTarget, Look: s.Name})
	}
	refresh := func(line string) func(*plan.Step) {
		return func(s *plan.Step) {
			s.Kind, s.Line, s.Moves[0].Line = plan.KindRefresh, plan.LineNoValue, line
			if line == plan.LineNotStated {
				s.Open = append(s.Open, plan.Open{About: "moves.line", Reason: plan.ReasonLineNotStated, Look: "versions"})
			}
		}
	}
	takes := func(name string) func(*plan.Step) {
		return func(s *plan.Step) {
			s.Moves = append(s.Moves, plan.Move{Name: name, From: "1.0.0", To: "2.0.0", Line: plan.LineLeaves})
		}
	}
	takesOpen := func(s *plan.Step) {
		s.Moves = append(s.Moves, plan.Move{Name: "wire", From: "1", To: "2", Line: plan.LineNotStated})
		s.Open = append(s.Open, plan.Open{About: "moves.line", Reason: plan.ReasonLineNotStated, Look: "versions"})
	}
	unconfirmed := func(s *plan.Step) {
		s.Open = append(s.Open, plan.Open{About: "clears", Reason: plan.ReasonClearsUnconfirmed, Look: s.Name})
	}
	nothing := credited(0)
	ends := withStop(withRuntime(madeStep("rope"), madeStep("mast", leaves, nothing)), madeStep("rope"), madeStep("shaft", forced))
	ends.Plan.Cleared, ends.OptionA.Cleared = count(8, plan.BasisEvaluated), count(5, plan.BasisEvaluated)
	agreed := withStop(withRuntime(madeStep("rope"), madeStep("mast", leaves)), madeStep("rope"), madeStep("shaft", forced))
	both := madeProject("loft", madeStep("mast"))
	both.Ecosystem, both.Affected.Of, both.Plan.Cleared.Of, both.Plan.Steps[0].Clears.Of = "woven", plan.OfAffectedCopies, plan.OfAffectedCopies, plan.OfAffectedCopies
	const inPlace = "Merge: the forced version is in place, and the tests passed."
	for _, c := range []struct {
		name     string
		projects []plan.ProjectInput
		says     []string
		not      []string
	}{
		{"a runtime of which it is not known whether it is enough", []plan.ProjectInput{withRuntime(madeStep("rope", unread), madeStep("nail", forced), madeStep("mast", leaves, unread))},
			[]string{"Runtime No change is planned. For 1 of 2 steps it is not known whether today's runtime is enough.", "Runtime Kiln 7 → 9. For 1 of 1 steps it is not known", "Close without merging: you stay on Kiln 7."},
			[]string{"No change needed.", "other step"}},
		{"a package whose line is not known", []plan.ProjectInput{madeProject("loft", madeStep("rope", refresh(plan.LineNotStated)))},
			[]string{"Rework Not known. The versions do not say whether 1 step is a major upgrade.", "planned new tests if code changes Stacked on pull request 1 rope"}, []string{"stays within"}},
		{"a package that crosses a line", []plan.ProjectInput{madeProject("loft", madeStep("rope", refresh(plan.LineLeaves)))},
			[]string{"Rework None expected. 1 package moves across a version line as part of a step. Runtime"}, []string{"stays within"}},
		{"a raise without a major upgrade", []plan.ProjectInput{withRuntime(madeStep("rope", waits))},
			[]string{"stays within its current major version. The change to Kiln 9 can need code changes. Runtime"}, nil},
		{"a raise with a major upgrade", []plan.ProjectInput{withRuntime(madeStep("mast", leaves, waits))}, []string{"Rework Likely."}, []string{"can need code changes"}},
		{"a forced version that Phase 2 needs", []plan.ProjectInput{withRuntime(madeStep("rope"), madeStep("nail", forced), madeStep("mast", leaves, waits), madeStep("hook", forced, leaves, needing("nail")))},
			[]string{"1 forced version 1 of the plan's 4 fixes. Stacked by choice of the plan: it is tested together with the updates below it. Pull request 6 is stacked on it. Decision required", "it stays open. With pull request 3 of 6, close pull request 6 of 6 too."}, nil},
		{"two forced versions of which Phase 2 needs one", []plan.ProjectInput{withRuntime(madeStep("rope"), madeStep("nail", forced), madeStep("peg", forced), madeStep("mast", leaves, waits), madeStep("hook", forced, leaves, needing("nail")))},
			[]string{"2 forced versions 2 of the plan's 5 fixes. Stacked by choice of the plan: each is tested together with the updates below it. Pull request 7 is stacked on pull request 3. Nothing is stacked on the other one, so you can close it alone. Decision required", "With pull request 3 of 7, close pull request 7 of 7 too."}, []string{"All of them closed", "Nothing is stacked on them"}},
		{"forced versions of which one fixes nothing", []plan.ProjectInput{madeProject("loft", madeStep("rope"), madeStep("nail", forced, nothing), madeStep("hook", forced, credited(2)))},
			[]string{inPlace + " A new audit shows which ones are fixed. Close without merging: the old version stays. All of them closed: 2 of the plan's 3 fixes are missing."}, []string{"Merge: fixed", "it stays open"}},
		{"a forced version that is not confirmed", []plan.ProjectInput{madeProject("loft", madeStep("rope"), madeStep("nail", forced, unconfirmed))},
			[]string{inPlace + " A new audit shows whether it is fixed. Close without merging: the old version stays."}, []string{"Merge: fixed", "it stays open"}},
		{"a forced version without a credit", []plan.ProjectInput{madeProject("loft", madeStep("rope"), madeStep("nail", forced, notCredited))},
			[]string{inPlace + " A new audit shows whether it is fixed. Close without merging: the old version stays."}, []string{"Merge: fixed"}},
		{"a step that is left out later waits for the runtime", []plan.ProjectInput{withStop(withRuntime(madeStep("rope"), madeStep("wire", waits), madeStep("mast", leaves, waits)),
			madeStep("rope"), madeStep("wire", waits), madeStep("shaft", forced, waits, credited(4)))},
			[]string{"need the new version. 2 of the plan's 3 fixes are missing."}, []string{"6 of the plan's"}},
		{"credits that the ends do not agree with", []plan.ProjectInput{ends},
			[]string{"No recommendation yet. What Audit credits to Phase 2 and the counts at the two ends do not agree. The trade: Phase 2 fixes 3 more, and costs likely code changes and a new Kiln version. The path"}, []string{"Recommended", "A fixed rule"}},
		{"credits that add up to both ends", []plan.ProjectInput{agreed}, []string{"Recommended: merge Phase 1 first.", "The trade: Phase 2 fixes 0 more"}, []string{"do not agree"}},
		{"a major upgrade that also moves a package whose line is not known", []plan.ProjectInput{madeProject("loft", madeStep("rope"), madeStep("mast", leaves, takesOpen))},
			[]string{"Rework Likely. 1 package moves to a new major version: mast. How much"}, []string{"do not say whether"}},
		{"an option with a raise that nothing needs", []plan.ProjectInput{withStop(withRuntime(madeStep("mast", leaves)), madeStep("mast"))}, []string{"Option B costs likely code changes and a new Kiln version."}, []string{"For Option B no code change is expected"}},
		{"a phase that fixes nothing", []plan.ProjectInput{madeProject("loft", madeStep("rope", nothing), madeStep("mast", leaves, nothing))},
			[]string{"Phase 1 · Updates only Audit credits it with no fix. Rework", "You can stop here: Audit credits Phase 1 with no fix."}, []string{"plan's 0"}},
		{"an option that leaves its line", []plan.ProjectInput{withStop(madeProject("loft", madeStep("mast", leaves, func(s *plan.Step) { s.Edits[0].After, s.Edits[0].Target = "4.0.0", "4.0.0" })), madeStep("mast", leaves))},
			[]string{"Option A · Major upgrades Step 2 1 major upgrade"}, []string{"1 update"}},
		{"two parts in one directory", []plan.ProjectInput{madeProject("loft", madeStep("rope")), both},
			[]string{"Counts of loft directory (woven) are installed copies", "Counts of loft directory (made-up) are packages"}, nil},
		{"a range that was not read", []plan.ProjectInput{madeProject("loft", madeStep("rope"), madeStep("nail", notRead))}, nil, []string{"asks for another one"}},
		{"one package in two steps", []plan.ProjectInput{madeProject("loft", madeStep("rope"), madeStep("m1", leaves, named("mast")), madeStep("m2", leaves, named("mast")))},
			[]string{"1 package moves to a new major version: mast.", "Step 3 2 major upgrades"}, []string{"mast and mast"}},
		{"one package that two steps remove", []plan.ProjectInput{madeProject("loft", madeStep("r1", named("rope"), taking("ledger.toml")), madeStep("r2", named("rope"), taking("yard.toml")))}, []string{"Step 2 1 package to remove"}, []string{"2 packages to remove"}},
		{"one package that two steps move", []plan.ProjectInput{madeProject("loft", madeStep("rope", takes("wire")), madeStep("nail", takes("wire")))},
			[]string{"None expected. 1 package moves across a version line as part of a step."}, []string{"2 packages move"}},
	} {
		text := plain(drawn(t, made(t, c.projects...)))
		has(t, c.name, text, c.says...)
		lacks(t, c.name, text, c.not...)
	}
}
