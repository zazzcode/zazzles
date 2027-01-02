package planpage

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// firstPart gives the text of the first project, or of a section of it.
func firstPart(t *testing.T, r plan.Record, section string) string {
	t.Helper()
	return plain(part(t, drawn(t, r), "p1"+section))
}

// openingOf gives the text of a part above its path: the lead, the bar, the cards and the recommendation.
func openingOf(t *testing.T, doc, id string) string {
	t.Helper()
	text, _, found := strings.Cut(plain(part(t, doc, id)), " The path, step by step ")
	if !found {
		t.Fatalf("part %s has no path", id)
	}
	return text
}

// unitOf is written out here a second time, so that the words of the page are not asked about themselves.
func unitOf(p plan.Project) string {
	if p.Affected.Of == plan.OfAffectedCopies {
		return "vulnerable package copies"
	}
	return "vulnerable packages"
}

// TestAShareIsNeverAResult: Audit counts a step with the whole plan in place. So what a phase or a step fixes is a share
// of the plan's fixes, and never a count of what is fixed when only that part is merged.
func TestAShareIsNeverAResult(t *testing.T) {
	const meaning = "A share such as “4 of the plan's 51 fixes” is counted with the whole plan merged. When you merge only a part, a new audit gives the exact number."
	for _, c := range []struct {
		record        string
		project       int
		phase1, end   int
		missing, more string
	}{{"juice-shop", 0, 36, 51, "15", "58"}, {"vuln-nextjs", 0, 6, 10, "4", "10"}} {
		doc := drawn(t, saved(t, c.record))
		id := fmt.Sprintf("p%d", c.project+1)
		first := readCard(t, doc, id, "Phase 1 · Updates only")
		has(t, c.record, first, fmt.Sprintf("%d of the plan's %d fixes Rework", c.phase1, c.end), "If you stop The "+c.missing+" fixes of Phase 2 are missing.")
		lacks(t, c.record, first, fmt.Sprintf("%d of %s", c.phase1, c.more), " fixed", "Still open")
		has(t, c.record, readCard(t, doc, id, "Phase 2 · Major upgrades"), fmt.Sprintf("Fixes %s more: %d of %s", c.missing, c.end, c.more))
		has(t, c.record, plain(part(t, doc, id+"-path")), fmt.Sprintf("You can stop here: %d of the plan's %d fixes", c.phase1, c.end))
		if n := strings.Count(plain(doc), meaning); n != 1 {
			t.Errorf("%s says %d times what a share is", c.record, n)
		}
		for _, row := range rowsIn(t, doc, c.project) { // the details say it as Audit does
			lacks(t, c.record+", a row", row, " fixed")
		}
	}
}

// TestSharesAddUp reads only the page. The shares on the path are those of all steps that fix something, so together they
// are the count at the end of the plan. In a fork each option adds up with the steps that both options have.
func TestSharesAddUp(t *testing.T) {
	share := regexp.MustCompile(`(\d+) of (the plan|Option [AB])'s \d+ fix|[Aa]ll of (the plan|Option [AB])'s (\d+) fix|([Tt]he plan|Option [AB])'s one fix|(\d+) fix(?:es)? in both options`)
	end := regexp.MustCompile(`End of (the plan|Option [AB]): (\d+)`)
	read, wrong := map[string]int{}, []string{} // by the name of the end in small letters
	for _, at := range allPages(t) {
		for i, p := range at.record.Projects {
			if p.NoPlan != nil {
				continue
			}
			id := fmt.Sprintf("p%d", i+1)
			sums, both := map[string]int{}, 0
			for _, s := range readPath(t, at.doc, id) {
				for _, m := range share.FindAllStringSubmatch(s.Head, -1) {
					switch {
					case m[6] != "":
						n, _ := strconv.Atoi(m[6])
						both += n
					case m[5] != "":
						sums[strings.ToLower(m[5])]++
					default:
						n, _ := strconv.Atoi(m[1] + m[4])
						sums[strings.ToLower(m[2]+m[3])] += n
					}
				}
			}
			for _, m := range end.FindAllStringSubmatch(plain(part(t, at.doc, id+"-path")), -1) {
				name := strings.ToLower(m[1])
				sum, has := sums[name]
				if !has { // no step has a share of this end
					continue
				}
				read[name]++
				if m[2] != strconv.Itoa(sum+both) {
					wrong = append(wrong, fmt.Sprintf("%s %s: the shares of %s are %d, and its end is %s", at.name, id, m[1], sum+both, m[2]))
				}
			}
		}
	}
	atMost(t, wrong, "ends are not what their shares add up to")
	if read["the plan"] < 50 || read["option a"] < 10 || read["option b"] < 10 {
		t.Errorf("the pages have shares of %v", read)
	}
}

func TestStateTwoPhases(t *testing.T) {
	for _, c := range []struct {
		record  string
		project int
	}{{"vuln-nextjs", 0}, {"juice-shop", 0}, {"juice-shop", 1}, {"capital", 1}, {"M1", 1}} {
		doc := drawn(t, saved(t, c.record))
		id := fmt.Sprintf("p%d", c.project+1)
		if n := strings.Count(part(t, doc, id), `<section class="card`); n != 2 {
			t.Errorf("%s: %d cards", c.record, n)
		}
		has(t, c.record, openingOf(t, doc, id), "One plan, in two phases. Phase 2 builds on Phase 1.", "You decide how far to merge.")
		text := plain(part(t, doc, id+"-path"))
		first, stop, second, end := strings.Index(text, "Phase 1 · Updates only Step 1 Tests"), strings.Index(text, " You can stop here"), strings.Index(text, " Phase 2 · Major upgrades Step "), strings.Index(text, " End of the plan")
		if first < 0 || stop < first || second < stop || end < second {
			t.Errorf("%s: the path has its marks at %d, %d, %d and %d", c.record, first, stop, second, end)
		}
	}
}

func TestStateOnePlan(t *testing.T) {
	for name, r := range map[string]plan.Record{"vuln-symfony": saved(t, "vuln-symfony"), "vuln-yarn-berry": saved(t, "vuln-yarn-berry"),
		"vuln-yarn-classic": saved(t, "vuln-yarn-classic"), "python-eol-plan": saved(t, "python-eol-plan"), "made-up": noLines(t),
		"made-up, one line": made(t, madeProject("pier", madeStep("plank")))} {
		doc := drawn(t, r)
		if n := strings.Count(part(t, doc, "p1"), `<section class="card`); n != 1 {
			t.Errorf("%s: %d cards", name, n)
		}
		has(t, name, openingOf(t, doc, "p1"), "One plan. There is nothing to choose between.", "Recommended: merge the plan in the order below, as far as its tests pass.")
		lacks(t, name, plain(part(t, doc, "p1")), "You can stop here", "Major upgrades", "The trade:")
		const noLine = "The versions of this project state no line, so the plan cannot say which step is likely to need a code change"
		if stated := r.Projects[0].VersionsStateLines; stated == strings.Contains(warningsOf(t, r, "p1"), noLine) || stated == strings.Contains(readCard(t, doc, "p1", "The plan"), "Rework Not known.") {
			t.Errorf("%s: versions state lines: %v, and the page says otherwise", name, stated)
		}
	}
}

func TestStateNoPlan(t *testing.T) {
	if set := closedSet(t, "NoPlan", "properties", "reason"); len(set) != len(reasonsWithoutPlan) {
		t.Fatalf("%d sentences for the reasons %v", len(reasonsWithoutPlan), set)
	}
	for reason, sentence := range reasonsWithoutPlan {
		about := plan.AboutPlan
		if reason == plan.NoPlanNotPlaced {
			about = plan.CheckBalance
			sentence += " " + checksThatFailed[about]
		}
		doc := part(t, drawn(t, made(t, without("quarry", about, reason))), "p1")
		text := plain(doc)
		want := "No ordered plan. " + sentence + " Where to look: the saved reasons of quarry What Audit has instead No release with a fix is in the record Rework Not known. To review No pull request is planned here."
		if reason == plan.NoPlanProjectNotAudited { // nobody counted, so its reason is all that there is
			want = "No ordered plan. " + sentence + " Where to look: the saved reasons of quarry Details What was checked"
		}
		if !strings.HasPrefix(text, want) {
			t.Errorf("%s: the part begins with %q, want %q", reason, text[:min(len(text), len(want))], want)
		}
		for other, not := range reasonsWithoutPlan {
			if other != reason && strings.Contains(text, not) {
				t.Errorf("%s: the page also gives the reason %s", reason, other)
			}
		}
		lacks(t, reason, doc, `class="path"`, `id="p1-path"`, `id="p1-open"`, foldRequests, "<svg", "Recommended", "No recommendation")
	}

	pins := saved(t, "capital")
	text := plain(part(t, drawn(t, pins), "p1"))
	for _, pin := range pins.Projects[0].Beside.Pins {
		has(t, "the pins", text, pin.Package+" "+pin.Today+" "+pin.Fixed)
	}
	has(t, "the pins", text, "A release with a fix for 2 of 3 vulnerable packages", "1 more has no release with a fix in this list. It can be the most severe. See the audit report.")
	lacks(t, "the pins", text, "Known to be exploited", "Attackers already use")

	quarry := made(t, without("quarry", plan.AboutPlan, plan.NoPlanNoStepFound))
	listed := changed(t, quarry, func(b *plan.Beside) {
		b.Exploited.Entries = []plan.ExploitedEntry{{ID: "SLATE-77", Package: "chisel", Version: "0.3", At: []plan.StateAt{}}}
	})
	has(t, "an exploited package without a plan", firstPart(t, listed, ""), "Attackers already use this one: chisel 0.3 (SLATE-77). No ordered plan.")
	has(t, "an exploited package without a plan", warningsOf(t, listed, "p1"), "Known to be exploited chisel 0.3. SLATE-77")
	unread := changed(t, quarry, func(b *plan.Beside) { b.Exploited.List = plan.ListNotRead })
	has(t, "a list that was not read", warningsOf(t, unread, "p1"), "The list of known-exploited advisories is not known to have answered for every advisory of this project")
	has(t, "the hand record", firstPart(t, saved(t, "N"), ""), reasonsWithoutPlan[plan.NoPlanEvidenceIncomplete])
}

// TestNobodyCounted: a saved count of 0 is no zero when Audit did not audit the project.
func TestNobodyCounted(t *testing.T) {
	head := func(reason string) string {
		doc := drawn(t, emptyProject(t, reason))
		return plain(doc[strings.Index(doc, `<h2 id="p1"`):strings.Index(doc, `<h3 id="p1-details"`)])
	}
	is(t, "not audited", head(plan.NoPlanProjectNotAudited), "empty directory made-up · not audited No ordered plan. "+reasonsWithoutPlan[plan.NoPlanProjectNotAudited]+" Where to look: the saved reasons of empty")
	is(t, "nothing affected", head(plan.NoPlanNothingAffected), "empty directory made-up · 0 vulnerable packages today No ordered plan. "+reasonsWithoutPlan[plan.NoPlanNothingAffected]+" Where to look: the saved reasons of empty")
}

// TestStateNotPlaced has one project that could not be placed beside one with a plan, once for each check.
func TestStateNotPlaced(t *testing.T) {
	alone := made(t, madeProject("cellar", madeStep("shelf"), madeStep("lamp", leaves)))
	complete := strings.NewReplacer(`"p1-`, `"p2-`, `"#p1-`, `"#p2-`).Replace(part(t, drawn(t, alone), "p1"))
	region := regexp.MustCompile(`(role="region" aria-label="[^"]*), cellar \(made-up\)"`)
	for check, sentence := range checksThatFailed {
		doc := drawn(t, notPlaced(t, check))
		text := plain(part(t, doc, "p1"))
		has(t, check, text, sentence, "Where to look: the saved reasons of attic")
		for other, not := range checksThatFailed {
			if other != check && strings.Contains(text, not) {
				t.Errorf("%s: the page also names the check %s", check, other)
			}
		}
		if got := region.ReplaceAllString(part(t, doc, "p2"), `$1"`); got != complete || !region.MatchString(doc) {
			t.Errorf("%s: the other project's part is not the one that it has alone", check)
		}
	}
}

func TestStateFork(t *testing.T) {
	for _, name := range []string{"F1", "F2"} {
		r := saved(t, name)
		p, doc := r.Projects[0], drawn(t, r)
		has(t, name, openingOf(t, doc, "p1"), "Two separate plans. Both are prepared, and you merge one of them.")
		path := part(t, doc, "p1-path")
		if a, b := strings.Index(path, `<h4 class="phase a">Option A · Updates only</h4>`), strings.Index(path, `<h4 class="phase b">Option B · Major upgrades</h4>`); a < 0 || b < a {
			t.Errorf("%s: the options stand at %d and %d", name, a, b)
		}
		has(t, name, plain(path), "Choose one option. Merge its pull requests, and close those of the other. Option A · Updates only Step ")
		for _, end := range p.Ends {
			option, title := "Option A", "Option A · Updates only"
			if end.Place == plan.PlaceOptionB {
				option, title = "Option B", "Option B · Major upgrades"
			}
			of := fmt.Sprintf("%d of %d", *end.Cleared.Value, *p.Affected.Value)
			has(t, name, readCard(t, doc, "p1", title), "Fixes "+of+" Rework")
			has(t, name, plain(path), "End of "+option+": "+of+" fixed")
		}
	}
	// Each option has a bar with its own count, and what stays open after it.
	is(t, "F1", strings.Join(barsOf(drawn(t, saved(t, "F1")), "The two options as bars"), "; "), "9 Option A 11 open; 14 Option B 6 open")
	for _, at := range allPages(t) {
		for i, p := range at.record.Projects {
			if n := strings.Count(part(t, at.doc, fmt.Sprintf("p%d", i+1)), "<svg"); p.Shape == plan.ShapeFork && n != 0 && n != 2 {
				t.Errorf("%s %s: %d bars for two options", at.name, p.Dir, n)
			}
		}
	}
	// A step has a share of its own option, and a common step has a count in both.
	in := madeProject("bay", madeStep("mast", credited(5)), madeStep("oar", leaves), madeStep("sail", leaves, credited(8)))
	in.OptionA = ptr(planInput(madeStep("mast", credited(5)), madeStep("oar", credited(4))))
	steps := readPath(t, drawn(t, made(t, in)), "p1")
	has(t, "a common step", steps[1].Head, "5 fixes in both options.")
	has(t, "a step of Option A", steps[2].Head, "4 of Option A's 9 fixes.")
	has(t, "the note on shares", plain(drawn(t, made(t, in))), "is counted with the whole option merged.")
	lacks(t, "a page without a share", plain(drawn(t, saved(t, "F1"))), "A share such as")
	// A card of an option has the common pull requests too, because they are merged with it.
	doc := drawn(t, saved(t, "F1"))
	has(t, "F1", readCard(t, doc, "p1", "Option A · Updates only"), "To review 3 pull requests, the first one for tests.")
	has(t, "F1", readCard(t, doc, "p1", "Option B · Major upgrades"), "To review 5 pull requests, the first one for tests.")
}

// barsOf gives the text of each bar in the region of that name.
func barsOf(doc, name string) []string {
	var out []string
	_, region, _ := strings.Cut(doc, `aria-label="`+name)
	region, _, _ = strings.Cut(region, "</div>")
	for _, bar := range strings.Split(region, "<svg")[1:] {
		_, bar, _ = strings.Cut(bar, ">")
		out = append(out, plain(bar))
	}
	return out
}

func TestForkNamesItsQuestion(t *testing.T) {
	const name = "What Option A and Option B write differently"
	doc := drawn(t, saved(t, "F1"))
	has(t, "F1", openingOf(t, doc, "p1"), "Both write platform.version, each in another version")
	is(t, "F1", plain(fold(t, doc, "p1", name)), "platform.version in billing/versions.toml: Option A writes 3.4.9. Option B writes 4.1.0. Today it is 3.4.1.")

	// The two options force other releases of one package. The package manager writes the text of one.
	forces := func(version string, open bool) func(*plan.Step) {
		return func(s *plan.Step) {
			forced(s)
			s.Edits[0].After, s.Edits[0].Target = version, version
			if open {
				s.Edits[0].After = ""
				s.Open = append(s.Open, plan.Open{About: "edits.after", Reason: plan.ReasonPackageManagerDecides, Look: "the difference"})
			}
		}
	}
	in := madeProject("orchard", madeStep("ladder"), madeStep("press", leaves), madeStep("cork", forces("2.9.0", true)))
	in.OptionA = ptr(planInput(madeStep("ladder"), madeStep("press"), madeStep("cork", forces("2.1.0", false))))
	r := made(t, in)
	if len(r.Projects[0].WrittenByBoth) != 2 {
		t.Fatalf("the options write %v", r.Projects[0].WrittenByBoth)
	}
	text := plain(fold(t, drawn(t, r), "p1", name))
	has(t, "forced versions", text, "cork in ledger.toml: Option A writes 2.1.0. Option B writes release 2.9.0; the package manager writes the text. Today it is 2.0.0. This is a forced version and not a declaration.")
	if n := strings.Count(text, "This is a forced version and not a declaration."); n != 1 {
		t.Errorf("%d values are called forced", n)
	}

	// Without a value that both write, the page has only what each plan has of its own.
	in = madeProject("orchard", madeStep("ladder"), madeStep("press", leaves))
	in.OptionA = ptr(planInput(madeStep("ladder"), madeStep("sieve")))
	text = firstPart(t, made(t, in), "")
	has(t, "a fork without such a value", text, "Option A, 1 of 1 planned existing tests Stacked on pull request 2 sieve", "Option B, 1 of 1 planned new tests if code changes Stacked on pull request 2 press")
	lacks(t, "a fork without such a value", text, "Both write", name)
}

func TestStateMigrationAlone(t *testing.T) {
	doc := drawn(t, saved(t, "M2"))
	text := part(t, doc, "p1")
	if n := strings.Count(text, `<section class="card b">`); n != 1 || strings.Count(text, `<section class="card`) != 1 {
		t.Errorf("%d violet cards of %d", n, strings.Count(text, `<section class="card`))
	}
	has(t, "M2", openingOf(t, doc, "p1"), "One plan, and it is a major upgrade. The plan has no smaller step.", "Recommended: merge the major upgrade, if its tests pass.")
	has(t, "M2", readCard(t, doc, "p1", "The plan · Major upgrade"), "Fixes 5 of 6 Rework Likely.")
	lacks(t, "M2", plain(text), "You can stop here", "There is nothing to choose between")
}

func TestEveryNumberNamesItsUnit(t *testing.T) {
	credits := 0
	for _, at := range allPages(t) {
		for i, p := range at.record.Projects {
			id, name := fmt.Sprintf("p%d", i+1), at.name+" "+p.Dir
			text := plain(part(t, at.doc, id))
			one := map[string]string{"vulnerable package copies": "vulnerable package copy", "vulnerable packages": "vulnerable package"}[unitOf(p)]
			if other := map[string]string{"vulnerable package copies": "vulnerable packages", "vulnerable packages": "vulnerable package cop"}[unitOf(p)]; strings.Contains(text, other) {
				t.Errorf("%s also counts %s", name, other)
			}
			if p.Affected.Value != nil && (p.NoPlan == nil || p.NoPlan.Reason != plan.NoPlanProjectNotAudited) {
				today := fmt.Sprintf(" · %s today", many(*p.Affected.Value, one, unitOf(p)))
				has(t, name, plain(at.doc[strings.Index(at.doc, `<h2 id="`+id+`"`):]), today)
			}
			if p.NoPlan == nil {
				has(t, name, text, "Every number here counts "+unitOf(p)+" that Audit found, where it names nothing else.")
			}
			for _, credit := range regexp.MustCompile(`Audit credits [^.]*? with (\d+) ([^,.]*)`).FindAllStringSubmatch(text, -1) {
				credits++
				if n, _ := strconv.Atoi(credit[1]); credit[1]+" "+credit[2] != many(n, one, unitOf(p)) {
					t.Errorf("%s: %q names no unit", name, credit[0])
				}
			}
		}
	}
	if credits < 1000 {
		t.Errorf("only %d credits were read", credits)
	}
	// Two parts can count in two units. The page says which one counts how, and adds nothing up.
	doc := plain(drawn(t, saved(t, "M1")))
	has(t, "M1", doc, "Counts of web directory are installed copies: a package that is installed in two vulnerable versions counts twice.", "Counts of jobs directory are packages: each vulnerable package counts once.")
	sum := 0
	for _, p := range saved(t, "capital").Projects {
		sum += *p.Affected.Value
	}
	lacks(t, "capital", plain(drawn(t, saved(t, "capital"))), fmt.Sprintf(" %d vulnerable", sum), fmt.Sprintf(" %d open", sum))
}

// TestForcedVersionsStandApart: those of a phase are a step of their own, the last one, and each is a pull request of its
// own.
func TestForcedVersionsStandApart(t *testing.T) {
	r := saved(t, "juice-shop")
	doc := drawn(t, r)
	steps := readPath(t, doc, "p1")
	is(t, "Phase 1", steps[2].Head, "Step 3 3 forced versions 3 of the plan's 51 fixes. Stacked by choice of the plan: each is tested together with the updates below it. Nothing is stacked on them, so you can close each one alone.")
	want := []pathBox{{"Pull request 3 of 20", "[planned][new tests]", "Pull request 3 of 20 planned new tests Stacked on pull request 2 handlebars 4.7.9 → 4.7.10"},
		{"Pull request 4 of 20", "[planned][new tests]", "Pull request 4 of 20 planned new tests Stacked on pull request 2 moment 2.0.0 → 2.31.0"}, {"Pull request 5 of 20", "[planned][new tests]", "Pull request 5 of 20 planned new tests Stacked on pull request 2 ws 8.21.0 → 8.23.4"}}
	if !slices.Equal(steps[2].Boxes, want) {
		t.Errorf("the boxes are %q", steps[2].Boxes)
	}
	has(t, "Phase 2", steps[5].Head, "Step 6 8 forced versions 10 of the plan's 51 fixes.")
	has(t, "the card", readCard(t, doc, "p1", "Phase 1 · Updates only"), "Decision required 3 forced versions: handlebars, moment and ws.")
	has(t, "the card", readCard(t, doc, "p1", "Phase 2 · Major upgrades"), "8 forced versions: @fastify/busboy, @tootallnate/once, base64url, glob and 4 more.")
	has(t, "the warnings", warningsOf(t, r, "p1"), "Phase 1: 3 forced versions: handlebars, moment, ws Audit credits them with 3 vulnerable package copies, in Audit's own order. The count at the end includes that.",
		"Phase 2: 8 forced versions:", "Audit credits them with 10 vulnerable package copies")

	// The major upgrade waits for a runtime and the forced version of Phase 2 does not. It comes last all the same.
	yard := readPath(t, drawn(t, forcedOfB(t)), "p1")
	at := slices.IndexFunc(yard, func(s pathStop) bool { return strings.Contains(s.Boxes[0].Text, "hook") })
	if at != len(yard)-1 || at < 2 {
		t.Fatalf("hook is not the last step: %+v", yard)
	}
	has(t, "the runtime", yard[at-2].Head, "Kiln 7 → 9")
	has(t, "the major upgrade", yard[at-1].Head, "1 major upgrade on the new Kiln")
	lacks(t, "the runtime", yard[at-2].Ask, "hook")
}

func TestRuntimeStandsWhereTheRecordSays(t *testing.T) {
	for _, c := range []struct {
		record  string
		project int
		title   string
		card    string
		row     string
	}{
		{"juice-shop", 0, "Node 22.x → 26.x It comes early, so problems with the new version show first. Pull request 12 is stacked on it.", "Runtime Node 22.x → 26.x, needed by sanitize-html.", "1 step waits for it: sanitize-html"},
		{"F1", 0, "Engine 11 → 17 It comes early, so problems with the new version show first. Option B, 3 of 3 is stacked on it.", "Runtime Engine 11 → 17, needed by platform.version.", "Option B: 1 step waits for it: platform.version"},
		{"M2", 0, "New build of Engine 8 It comes early, so problems with the new version show first. Nothing is stacked on it, so you can close it alone.", "Runtime New build of Engine 8.", "No step is known to need it."},
		{"python-eol-plan", 0, "Python 3.9.x → 3.13.x recommended Support of Python 3.9.x ended on 2025-10-31. It comes early, so problems with the new version show first. Pull request 4 is stacked on it.", "Runtime Python 3.9.x → 3.13.x, because support of Python 3.9.x ended on 2025-10-31. zz-tool and zz-web need it too.", "2 steps wait for it: zz-tool, zz-web"},
		{"vuln-symfony", 0, "PHP 8.1.x → 8.6.x Support of PHP 8.1.x ended on 2025-12-31. It comes early, so problems with the new version show first. Nothing is stacked on it, so you can close it alone.", "Runtime PHP 8.1.x → 8.6.x. For 2 of 23 steps it is not known whether today's runtime is enough.", "No step is known to need it."},
	} {
		doc := drawn(t, saved(t, c.record))
		steps := readPath(t, doc, fmt.Sprintf("p%d", c.project+1))
		at := slices.IndexFunc(steps, func(s pathStop) bool { return strings.Contains(s.Head, c.title) })
		if at < 0 {
			t.Errorf("%s has no step %q", c.record, c.title)
			continue
		}
		has(t, c.record, openingOf(t, doc, fmt.Sprintf("p%d", c.project+1)), c.card)
		rows := rowsIn(t, doc, c.project)
		if !slices.ContainsFunc(rows, func(row string) bool {
			return strings.HasPrefix(row, steps[at].Boxes[0].Name+" ") && strings.Contains(row, c.row)
		}) {
			t.Errorf("%s: no row of %s has %q", c.record, steps[at].Boxes[0].Name, c.row)
		}
	}
	// Two pull requests can stand on a raise, in two steps. The step of the raise names both.
	has(t, "steps of two phases", readPath(t, drawn(t, richStack(t)), "p1")[5].Head, "Kiln 7 → 9", "Pull request 9 and pull request 13 are stacked on it.")
	// What does not stand on the raise says on what it stands.
	yard := readPath(t, drawn(t, twoOnOne(t)), "p1")
	has(t, "a major upgrade beside a raise", yard[len(yard)-1].Head, "1 major upgrade", "Stacked by choice of the plan: it is tested together with the updates below it.")
}

func TestLargePlanFoldsAndLosesNothing(t *testing.T) {
	for name, r := range map[string]plan.Record{"made-up": largePlan(t), "capital": saved(t, "capital")} {
		doc := drawn(t, r)
		for i, p := range r.Projects {
			if p.NoPlan != nil {
				continue
			}
			requests := fold(t, doc, fmt.Sprintf("p%d", i+1), foldRequests) // so every step stands inside a fold
			if n := strings.Count(requests, `<li class="step">`); n != len(p.Steps) || strings.Count(doc, `<li class="step">`) != n {
				t.Errorf("%s: %d steps in the details, %d in the record", name, n, len(p.Steps))
			}
			for _, s := range p.Steps {
				if n := strings.Count(requests, `<li class="step"><strong><code>`+s.Name+`</code></strong>`); n < 1 || name == "made-up" && n != 1 {
					t.Errorf("%s: step %s stands %d times", name, s.Name, n)
				}
			}
		}
	}
	steps := readPath(t, drawn(t, largePlan(t)), "p1")
	has(t, "a box with 200 steps", steps[1].Boxes[0].Text, "All 200 steps tile-000 tile-002", "tile-398")
	if n := len(steps[2].Boxes); n != 200 {
		t.Errorf("200 forced versions have %d boxes", n)
	}
	has(t, "the card", readCard(t, drawn(t, largePlan(t)), "p1", "The plan"), "200 forced versions: tile-001, tile-003, tile-005, tile-007 and 196 more.")
}

func TestStateForcedLeavesItsLine(t *testing.T) {
	r := forcedLeaves(t)
	doc := drawn(t, r)
	has(t, "the card", readCard(t, doc, "p1", "The plan"), "Rework Likely. 1 forced version crosses a major version.")
	lacks(t, "the part", plain(part(t, doc, "p1")), "Major upgrade", "You can stop here")
	has(t, "the warnings", warningsOf(t, r, "p1"), "Across a line 1 forced version leaves its version line: anchor")
	has(t, "the row", rowsOf(t, r, 0)[2], "Pull request 3 of 3 Forced version of anchor On pull request 2 of 3", "anchor leaves its line")
}

// TestStateForcedOnlyInA has an Option A that was judged by itself, with a forced version that Phase 2 does not need.
func TestStateForcedOnlyInA(t *testing.T) {
	doc := drawn(t, forcedOnlyInA(t))
	has(t, "Phase 1", readCard(t, doc, "p1", "Phase 1 · Updates only"), "2 of 5 fixed Rework", "1 is only for a stop after Phase 1.", "If you stop 3 stay open (3 high).")
	second := readCard(t, doc, "p1", "Phase 2 · Major upgrades")
	has(t, "Phase 2", second, "Fixes 1 more: 3 of 5 Rework", "Still open 2 (2 high).")
	lacks(t, "Phase 2", second, "forced version")
	const only = "Only if you stop after Phase 1. Leave it out if you go on to Phase 2."
	shaft := readPath(t, doc, "p1")[2]
	has(t, "the step", shaft.Head, "Step 3 1 forced version", only)
	lacks(t, "the step", shaft.Head, "of the plan's") // it is not merged with the whole plan
	has(t, "the row", rowsIn(t, doc, 0)[2], only)
	has(t, "the path", plain(part(t, doc, "p1-path")), "You can stop here: 2 of 5 fixed")
	lacks(t, "a fork", plain(drawn(t, forkWithValues(t))), only)
}

// TestAPhaseThatFixesFewerIsNotUnknown: with two counts of their own, the end of the plan can fix fewer than the stop
// after Phase 1. Both counts are known then, and the page may not say that they are not.
func TestAPhaseThatFixesFewerIsNotUnknown(t *testing.T) {
	in := madeProject("mill", madeStep("wheel"), madeStep("stone", leaves))
	in.OptionA = ptr(planInput(madeStep("wheel"), madeStep("shaft", forced), madeStep("cog", forced)))
	text := openingOf(t, drawn(t, made(t, in)), "p1")
	has(t, "the opening", text, "3 of 4 fixed", "2 of 4")
	lacks(t, "the opening", text, "not worked out")
}

func TestEachPartOpensWithItsForm(t *testing.T) {
	alarms := regexp.MustCompile(`(?s)<p class="alarm">.*?</p>`) // an exploited package stands above the plan
	seen := map[string]bool{}
	for _, at := range allPages(t) {
		for i, p := range at.record.Projects {
			text := plain(alarms.ReplaceAllString(part(t, at.doc, fmt.Sprintf("p%d", i+1)), ""))
			form := map[string]string{plan.ShapeOneStack: "One plan. There is nothing to choose between. ", plan.ShapeMigrationOnTop: "One plan, in two phases. ",
				plan.ShapeMigrationAlone: "One plan, and it is a major upgrade. ", plan.ShapeFork: "Two separate plans. ", plan.ShapeNone: "No ordered plan. "}[p.Shape]
			if p.Shape == plan.ShapeMigrationAlone && slices.ContainsFunc(p.Steps, func(s plan.Step) bool { return s.Place != plan.PlaceOptionB }) {
				form = "One plan, in two phases. " // a forced version stands below the major upgrade
			}
			if form == "One plan, and it is a major upgrade. " && !slices.ContainsFunc(p.Steps, func(s plan.Step) bool { return !isForced(s) && s.Line == plan.LineLeaves }) {
				form = "One plan. There is nothing to choose between. " // no version says that it is one
			}
			if !strings.HasPrefix(text, form) {
				t.Errorf("%s %s opens with %q", at.name, p.Dir, text[:min(len(text), 120)])
			}
			seen[form] = true
		}
	}
	if len(seen) != 5 {
		t.Errorf("the records show only the forms %v", seen)
	}
}

// TestEveryPullRequestHasABox: each planned pull request has one box, with a name of its own that the details use too, and
// the state "planned". No pull request exists yet, so neither the box nor the row has a link to one.
func TestEveryPullRequestHasABox(t *testing.T) {
	for _, at := range allPages(t) {
		for i, p := range at.record.Projects {
			if p.NoPlan != nil {
				continue
			}
			id := fmt.Sprintf("p%d", i+1)
			var boxes []string
			for _, s := range readPath(t, at.doc, id) {
				for _, box := range s.Boxes {
					boxes = append(boxes, box.Name)
					if !strings.HasPrefix(box.Tags, "[planned][") || strings.Count(box.Tags, "[") != 2 {
						t.Errorf("%s %s: %s has the tags %s", at.name, id, box.Name, box.Tags)
					}
				}
			}
			if len(boxes) != len(p.Units) {
				t.Errorf("%s %s: %d boxes for %d planned pull requests", at.name, id, len(boxes), len(p.Units))
			}
			var rows []string
			for _, row := range regexp.MustCompile(`<tr><th scope="row"><span class="tag [ab]?">([^<]*)</span>`).FindAllStringSubmatch(fold(t, at.doc, id, foldRequests), -1) {
				rows = append(rows, row[1])
			}
			if !slices.Equal(rows, boxes) {
				t.Errorf("%s %s: the boxes are %q, and the rows %q", at.name, id, boxes, rows)
			}
			if slices.Sort(rows); len(slices.Compact(rows)) != len(p.Units) {
				t.Errorf("%s %s: two pull requests have one name: %q", at.name, id, boxes)
			}
			for _, href := range hrefForm.FindAllStringSubmatch(part(t, at.doc, id+"-path"), -1) {
				if box, ok := strings.CutPrefix(href[1], "#"); !ok || !strings.Contains(part(t, at.doc, id+"-path"), `<p class="order" id="`+box+`">`) {
					t.Errorf("%s %s: the path links %q", at.name, id, href[1])
				}
			}
		}
	}
}

// TestTestsOfEachPullRequest: new tests go where the risk is.
func TestTestsOfEachPullRequest(t *testing.T) {
	var got []string
	for _, s := range readPath(t, drawn(t, richStack(t)), "p1") {
		title, _, _ := strings.Cut(regexp.MustCompile(`^Step \d+ `).ReplaceAllString(s.Head, ""), " Stacked by")
		got = append(got, title+" "+s.Boxes[0].Tags)
	}
	text := strings.Join(got, "\n")
	for _, want := range []string{"Tests [planned][tests of the application]", "2 packages to remove [planned][existing tests]", "3 updates [planned][existing tests]", "2 forced versions [planned][new tests]"} {
		has(t, "the path", text, want)
	}
	for _, title := range []string{"3 packages for the major upgrades", "Kiln 7 → 9", "Forge to 9"} {
		if !regexp.MustCompile(`(?m)^` + title + `.*\[planned\]\[new tests if code changes\]$`).MatchString(text) {
			t.Errorf("%q does not say that new tests come if code changes:\n%s", title, text)
		}
	}
	// The versions do not say whether this one is a major upgrade, so code can change.
	has(t, "a line that is not known", readPath(t, drawn(t, noLines(t)), "p1")[1].Boxes[0].Tags, "[new tests if code changes]")
}

// TestEveryPlanThatBuildMakesIsDrawn: the records that are made at random have every form of a plan and
// every reason for none, and each is drawn with every step.
func TestEveryPlanThatBuildMakesIsDrawn(t *testing.T) {
	shapes, reasons := map[string]int{}, map[string]int{}
	pages := allPages(t)
	for _, at := range pages[len(pages)-randomPages:] {
		steps := 0
		for _, p := range at.record.Projects {
			shapes[p.Shape]++
			steps += len(p.Steps)
			if p.NoPlan != nil {
				reasons[p.NoPlan.Reason]++
			}
		}
		if got := strings.Count(at.doc, `<li class="step">`); got != steps {
			t.Errorf("%s: %d steps on the page, %d in the record", at.name, got, steps)
		}
	}
	if len(reasons) != 9 {
		t.Errorf("the records have only the reasons %v", reasons)
	}
	for _, shape := range []string{plan.ShapeOneStack, plan.ShapeMigrationOnTop, plan.ShapeMigrationAlone, plan.ShapeFork, plan.ShapeNone} {
		if shapes[shape] < 20 {
			t.Errorf("the records have the shapes %v", shapes)
		}
	}
}
