package planpage

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// The second computation of the details below the table of pull requests, and of the end of the page. numbers_test.go
// puts a page together.

func detailsText(r plan.Record, p plan.Project, id string) string {
	text := ""
	if p.NoPlan == nil {
		text = requestsText(r, p)
	}
	if len(p.WrittenByBoth) > 0 {
		text += bothWriteText(p)
	}
	warnings, references := warningsText(r, p), flat(referencesOf(p))
	if warnings != "" {
		text += " {details} Warnings requiring attention" + warnings
	}
	text += " {details} What was checked "
	if p.Beside == nil {
		text += missingText(p)
	} else {
		nothing := func(list []string) string { return cmp.Or(strings.Join(list, " "), "Nothing.") }
		text += "{options} {h4} Checked " + nothing(p.Beside.Checks.Done) + " {h4} Not checked " + nothing(p.Beside.Checks.NotDone)
	}
	if references != "" {
		text += " {details} References An address that the registry's rule gives was not opened. The list of known-exploited advisories is the catalog of CISA [→ https://www.cisa.gov/known-exploited-vulnerabilities-catalog] . " + references
	}
	return headText("h3", id+"-details", "Details") + text
}

// bothWriteText names each value that the two options, or the two phases, write differently.
func bothWriteText(p plan.Project) string {
	by := func(place string, v plan.Value) (writes, before string) {
		var out []string
		for _, s := range where(p.Steps, at(place)) {
			for _, e := range s.Edits {
				if e.Removes || e.File != v.File || e.Value != v.Value || e.Forces != v.Forces {
					continue
				}
				if text := writesText(e); !slices.Contains(out, text) {
					out = append(out, text)
				}
				before = cmp.Or(e.Before, before)
			}
		}
		return andText(out), before
	}
	cards := cardsOf(p)
	first, second := cards[0].name, cards[len(cards)-1].name
	text := " {details} What " + first + " and " + second + " write differently"
	for _, v := range p.WrittenByBoth {
		a, beforeA := by(plan.PlaceOptionA, v)
		b, beforeB := by(plan.PlaceOptionB, v)
		before := cmp.Or(beforeB, beforeA)
		text += " " + v.Value + " in " + v.File + ": " + first + " writes " + a + ". " + second + " writes " + b + "." +
			when(before != "", " Today it is "+before+".") + when(v.Forces, " This is a forced version and not a declaration.")
	}
	return text
}

// amber has the labels that always need the eye, by the table of the contract. The runtime, the exploited
// advisories and the minimum age need it by what they found, and "Size" only informs.
var amber = map[string]bool{"Across a line": true, "Limits of this plan": true, "What the plan cannot see": true, "Tests": true, "New advisories": true,
	"A does not lead to B": true, "Forced versions": true, "Other versions than asked for": true}

// warningsText has the labels in their order. One without a text does not stand there.
func warningsText(r plan.Record, p plan.Project) string {
	text := ""
	add := func(label, said string, eye bool) {
		if said = flat(said); said != "" {
			text += map[bool]string{true: " {warn} ", false: " {warn info} "}[eye || amber[label]] + "{h4} " + label + " " + said
		}
	}
	planned := p.NoPlan == nil
	if planned {
		add("Across a line", acrossText(p), false)
	}
	runtime, eye := runtimeWarningText(r, p)
	add("Runtime", runtime, eye)
	add("Limits of this plan", limitsText(p), false)
	if planned {
		add("What the plan cannot see", "The plan is made from saved dependency data. It does not say that the project installs, builds or runs, "+
			"and it does not see an API that moved to another name.", false)
		add("Tests", "Audit did not look for tests.", false)
		add("New advisories", "Not known at this stage. A new version can have advisories that the project does not have today.", false)
		if p.Shape == plan.ShapeFork {
			add("A does not lead to B", "Not checked: whether Option B can still be reached after Option A is merged.", false)
		}
		add("Forced versions", forcedVersionsText(p), false)
	}
	exploited, eye := exploitedText(p)
	add("Known to be exploited", exploited, eye)
	if planned {
		young, eye := youngText(p)
		add("Under the minimum age", young, eye)
		add("Size", "The size of each pull request is not known at this stage.", false)
		add("Other versions than asked for", otherText(p), false)
	}
	return text
}

func limitsText(p plan.Project) string {
	text := ""
	if p.Beside != nil && p.Beside.Limits != nil && p.Beside.Limits.State == plan.LimitsPartial {
		text = "Audit's search for repairs is partial."
		var reasons []string
		for _, reason := range p.Beside.Limits.Reasons {
			reasons = append(reasons, reason.Text)
		}
		if len(reasons) > 0 {
			text += " Its reasons: " + listText(reasons, "reason", "reasons")
		}
	}
	for _, o := range p.Open {
		if o.About != "beside.stays_open" {
			text += " " + openText(o)
		}
	}
	return text
}

func acrossText(p plan.Project) string {
	text := when(!p.VersionsStateLines, "The versions of this project state no line, so the plan cannot say which step is likely to need a code change.")
	return text + byParts(p, p.Steps, func(begin string, _ plan.Part, all []plan.Step) string {
		said := ""
		if steps := where(where(all, onLine(plan.LineLeaves)), ordinaryStep); len(steps) > 0 {
			said += begin + many(len(steps), "step", "steps") + " " + leaveText(len(steps)) + " version line, so code changes are likely (a hint from the version numbers): " + namesText(steps)
		}
		if steps := where(where(all, onLine(plan.LineLeaves)), forcedStep); len(steps) > 0 {
			said += begin + forcedText(len(steps)) + " " + leaveText(len(steps)) + " version line: " + namesText(steps)
		}
		if moved := crossed(all); len(moved) > 0 {
			said += begin + many(len(moved), "package moves", "packages move") + " across a version line as part of a step: " + listText(moved, "package", "packages")
		}
		return said
	})
}

func forcedVersionsText(p plan.Project) string {
	return byParts(p, where(p.Steps, forcedStep), func(begin string, part plan.Part, steps []plan.Step) string {
		text := begin + forcedText(len(steps)) + ": " + namesText(steps)
		if part.ForcedClears.Open != nil {
			return text + " " + openText(*part.ForcedClears.Open)
		}
		sum, _ := creditOf(steps)
		return text + " Audit credits " + map[bool]string{true: "it", false: "them"}[len(steps) == 1] + " with " + unitText(p, sum) + ", in Audit's own order. The count at the end includes that."
	})
}

func otherText(p plan.Project) string {
	text := byParts(p, p.Steps, func(begin string, _ plan.Part, steps []plan.Step) string {
		said := ""
		if n := len(where(steps, func(s plan.Step) bool { return s.Forced == plan.ForcedYes })); n > 0 {
			said += begin + forcedText(n) + map[bool]string{true: ". It gives", false: ". Each gives"}[n == 1] + " at least one library another version than it asks for."
		}
		if n := len(where(steps, func(s plan.Step) bool { return s.Forced == plan.ForcedNotKnown })); n > 0 {
			said += begin + "Whether a library accepts " + forcedText(n) + " is not known, because its range could not be read."
		}
		return said
	})
	var facts []string
	if p.Beside != nil {
		for _, fact := range p.Beside.Fit {
			facts = append(facts, fact.Text)
		}
	}
	return text + when(len(facts) > 0, " What Audit saved about versions that do not fit together: "+listText(facts, "fact", "facts"))
}

func youngText(p plan.Project) (text string, eye bool) {
	if p.Beside == nil {
		return missingText(p), false
	}
	age := p.Beside.ReleaseAge
	var passed []string
	for _, r := range age.PassedOver {
		passed = append(passed, r.Package+" "+r.Version)
	}
	switch age.State {
	case plan.AgeNotApplied:
		text = "Audit applies no minimum age here. Nobody checked the age of a target."
	case plan.AgeNotKnown:
		at := map[bool]string{true: "the project at the top of the repository (.)", false: "project " + p.Dir}[p.Dir == "."]
		text = "Whether Audit applied a minimum age is not known: nothing is saved about it." + lookText("remediation.json, the release age of "+at)
	case plan.AgeApplied:
		least := "not known"
		if age.Minutes != nil {
			least = many(*age.Minutes, "minute", "minutes")
			if hours := *age.Minutes / 60; hours > 0 && *age.Minutes == hours*60 {
				least += " (" + many(hours, "hour", "hours") + ")"
			}
		}
		text = "The minimum age of a release is " + least + ". Its source: " + deref(age.Source, "not known") + "."
	}
	if len(passed) > 0 {
		text += " " + many(len(passed), "release was", "releases were") + " passed over as too young: " + listText(passed, "release", "releases")
	} else if age.State == plan.AgeApplied {
		text += " No release was passed over as too young."
	}
	text += when(age.NewUnchecked, " Nobody checked the age of the packages that an upgrade newly brings in.")
	return text, len(passed) > 0 || age.State != plan.AgeApplied || age.NewUnchecked
}

// runtimeWarningText has the facts of each planned change of a runtime, and of each runtime that stays.
func runtimeWarningText(r plan.Record, p plan.Project) (text string, eye bool) {
	for _, change := range p.Runtimes {
		eye = true
		text += " " + raiseText(change) + map[bool]string{true: ".", false: ": in no plan, so no pull request is planned for it."}[p.NoPlan == nil] + " " + changeText(p, change)
		parts := 0
		for _, o := range r.Projects {
			if o.NoPlan == nil && slices.ContainsFunc(o.Runtimes, func(r plan.Runtime) bool { return r.Name == change.Name && r.Change == plan.ChangeRaise }) {
				parts++
			}
		}
		if p.NoPlan == nil && parts > 1 && change.Change == plan.ChangeRaise {
			text += fmt.Sprintf(" %d parts of this page raise it. Whether that is one change is not in the saved data.", parts)
		}
	}
	if p.Beside == nil {
		return text, eye
	}
	for _, s := range p.Beside.Support {
		if s.Runtime == nil {
			text += " " + whyNoUpgrade(p, s) + " " + supportedText(s, false)
			eye = eye || s.Today == nil || s.Today.Status != plan.StatusSupported
		}
	}
	return text, eye
}

// whyNoUpgrade says why a runtime has no planned change. Only a supported line can stay, and a missing order is the
// reason only where the record says so.
func whyNoUpgrade(p plan.Project, s plan.Support) string {
	switch {
	case s.Today == nil || s.Today.Status == plan.StatusUnknown:
		return "Whether an upgrade is needed is not known, so none is planned."
	case s.Today.Status == plan.StatusSupported:
		return "No change of " + titled(s.Name) + " is planned."
	case s.Today.Status == plan.StatusEnding && s.UpgradeMonths > 0 && s.Today.End != nil:
		return titled(s.Name) + " " + s.Today.Line + " gets security fixes until " + *s.Today.End + ". The plan has no upgrade yet. Audit adds it " +
			many(s.UpgradeMonths, "month", "months") + " before that " + map[bool]string{true: "day", false: "month"}[strings.Count(*s.Today.End, "-") == 2] + "."
	case s.Suggested == nil:
		return "No supported version line has longer support, so the plan has no upgrade."
	case s.Today.Status == plan.StatusEnding:
		return "The support of today's line ends soon, and the plan has no upgrade."
	case p.NoPlan != nil && p.NoPlan.Reason == plan.NoPlanPinsWithoutOrder:
		return "The upgrade is needed, but Audit found no order for it. So the plan has no step for it."
	}
	return "The upgrade is needed, but this plan has no step for it."
}

func exploitedText(p plan.Project) (text string, eye bool) {
	if p.Beside == nil {
		return when(p.NoPlan == nil, missingText(p)), false
	}
	entries := p.Beside.Exploited.Entries
	var unknown []string
	for _, e := range entries {
		text += " " + e.Package + " " + e.Version
		open, notKnown := false, false
		for i, at := range e.At {
			text += map[bool]string{true: ", ", false: "; "}[i == 0] + "after " + endName(p, at.Place) + ": " +
				map[string]string{plan.ExploitedCleared: "cleared", plan.ExploitedOpen: "still open", plan.ExploitedNotKnown: "not known"}[at.State]
			open, notKnown = open || at.State == plan.ExploitedOpen, notKnown || at.State == plan.ExploitedNotKnown
		}
		text += "." + linkText(e.ID, e.URL)
		if notKnown && !slices.Contains(unknown, e.Package) {
			unknown = append(unknown, e.Package)
		}
		listed := false
		for _, left := range p.Beside.StaysOpen {
			for _, o := range left.Packages {
				listed = listed || o.Name == e.Package && o.Version == e.Version
			}
		}
		text += when(open && !listed, " The list of what stays open has no package of this name and version. It can stand there under the name of the installed copy.")
	}
	if len(unknown) > 0 {
		look := cmp.Or(strings.Join(cutLooks(p), "; "), "dependencies.jsonl, the rows of "+andText(unknown))
		text += " Where the state is not known, the saved data does not say whether that version stays open." + lookText(look)
	}
	text += when(len(entries) > 0 && twoPhases(p) && len(p.Ends) == 1, " After Phase 1: not worked out for this part alone.")
	switch open := p.NoPlan == nil || p.Affected.Value == nil || *p.Affected.Value > 0; {
	case p.Beside.Exploited.List == plan.ListNotRead && (open || len(entries) > 0):
		return text + " The list of known-exploited advisories is not known to have answered for every advisory of this project, so one that is not named here can still be on it.", true
	case len(entries) == 0 && p.NoPlan == nil:
		return "None of the advisories that Audit found for this project is on the list.", false
	}
	return text, len(entries) > 0
}

// ---- where it came from ----

// sourceText is the end of the page: what its numbers mean, and from what they were made.
func sourceText(r plan.Record) string {
	build := cmp.Or(r.Identity.Build.AuditVersion, "not known")
	build += when(r.Identity.Build.VCSRevision != "", ", revision "+r.Identity.Build.VCSRevision)
	if m := r.Identity.Build.VCSModified; m != nil && *m {
		build += ", with changes that are not in that revision"
	}
	evaluator := "not known"
	if r.Identity.Evaluator != nil {
		evaluator = strconv.Itoa(*r.Identity.Evaluator)
	}
	rows := [][]string{{"What the plan was made from", "Audit's saved data alone. Nothing was installed, built or tested."},
		{"The plan's record", "remediation-plan.json, written by Audit " + build + "."}, {"The plan's evaluator", "Version " + evaluator + "."}}
	if r.Run == nil {
		rows = append(rows, []string{"The run: Audit's version, advisory sources, limits", "Not in this record."})
	} else {
		var sources []string
		for _, s := range r.Run.Sources {
			sources = append(sources, s.Name+": "+cmp.Or(strings.Join(s.Statuses, ", "), "no state is saved for this run's advisories"))
		}
		rows = append(rows, []string{"The run", "Made by Audit " + cmp.Or(r.Run.AuditVersion, "of a version that is not known") + "."},
			[]string{"Advisory sources, with the states that Audit saved", cmp.Or(strings.Join(sources, " "), "None is saved.")},
			[]string{"Limits of the run", cmp.Or(strings.Join(r.Run.Limits, " "), "None is saved.")})
	}
	return headText("h2", "source", "About this page") + meaningText(r) +
		" {details} Where the plan came from {scroll} {role region} {label Where the plan came from} {tabindex 0}" + tableText([]string{"What", "Source"}, rows...)
}

// meaningText says what the numbers of the page count, and what must be known to read them.
func meaningText(r plan.Record) string {
	said := map[bool]string{true: "installed copies: a package that is installed in two vulnerable versions counts twice.", false: "packages: each vulnerable package counts once."}
	of, kinds := map[bool][]string{}, []string{}
	planned, forced, leaves := false, false, false
	for _, p := range r.Projects {
		copies := p.Affected.Of == plan.OfAffectedCopies
		of[copies] = append(of[copies], partName(r, p))
		if p.NoPlan != nil {
			continue
		}
		planned = true
		if kind := map[bool]string{true: "option", false: "plan"}[p.Shape == plan.ShapeFork]; showsShare(p) && !slices.Contains(kinds, kind) {
			kinds = append(kinds, kind)
		}
		forced = forced || slices.ContainsFunc(p.Steps, func(s plan.Step) bool { return s.Forced == plan.ForcedYes })
		leaves = leaves || len(where(p.Steps, onLine(plan.LineLeaves))) > 0
	}
	text := ""
	for _, copies := range []bool{true, false} {
		if len(of[copies]) == 0 {
			continue
		}
		if len(of[!copies]) == 0 {
			text = " Counts are " + said[copies]
		} else {
			text += " Counts of " + andText(of[copies]) + " are " + said[copies]
		}
	}
	if !planned {
		return text
	}
	slices.Sort(kinds)
	slices.Reverse(kinds) // the plan first
	return text + " They assume that every planned pull request passes its tests." +
		when(len(kinds) > 0, " A share such as “4 of the plan's 51 fixes” is counted with the whole "+strings.Join(kinds, " or ")+" merged. When you merge only a part, a new audit gives the exact number.") +
		when(forced, " A forced version is installed although the library that uses it asks for another one.") +
		when(leaves, " Below 1.0, a new second number counts as a major version, such as 0.2 to 0.3.")
}

// showsShare holds when a step of the path has a part of the fixes, as its note says it.
func showsShare(p plan.Project) bool {
	return fixesAddUp(p) && slices.ContainsFunc(slices.Concat(pathOf(p)...), func(s *toldStep) bool {
		n, _ := creditOf(unitSteps(p, s.units...))
		return n > 0 && !leftOutLater(p, s.place())
	})
}

func referencesOf(p plan.Project) string {
	if p.Beside == nil {
		return missingText(p)
	}
	text := byParts(p, p.Steps, func(begin string, part plan.Part, _ []plan.Step) string {
		var rows [][]string
		for _, target := range p.Beside.Targets {
			row := []string{linkText(target.Package+" "+target.Version, target.URL), "Not known"}
			if target.Published != nil {
				row[1] = timeSaid(*target.Published)
			}
			if target.Place == part.Place && !slices.ContainsFunc(rows, func(o []string) bool { return slices.Equal(o, row) }) {
				rows = append(rows, row)
			}
		}
		if len(rows) == 0 {
			return ""
		}
		return " {h4}" + begin + "The releases that the steps write" + tableText([]string{"Release", "Published"}, rows...)
	})
	writes := where(p.Steps, func(s plan.Step) bool {
		return slices.ContainsFunc(s.Edits, func(e plan.Edit) bool { return !e.Removes })
	})
	text += when(len(writes) == 0 && p.NoPlan == nil, " No step writes a release.")
	text += byParts(p, writes, func(begin string, _ plan.Part, steps []plan.Step) string {
		lost := where(steps, func(s plan.Step) bool {
			return !slices.ContainsFunc(p.Beside.Targets, func(o plan.TargetRelease) bool { return o.Place == s.Place && o.Step == s.ID })
		})
		return when(len(lost) > 0, fmt.Sprintf("%sSteps that write a release which the list of this record does not have: %d of %d.", begin, len(lost), len(steps)))
	})
	for _, s := range p.Beside.Support {
		text += " The schedule of support of " + titled(s.Name) + ", read on " + deref(s.ScheduleRead, "a day that is not known") + ":"
		if s.ScheduleURL == nil {
			text += " its address is not known."
			continue
		}
		text += linkText(strings.TrimPrefix(*s.ScheduleURL, "https://"), s.ScheduleURL)
	}
	return text
}

// ---- the claims of the lists, read from the page alone ----

// TestPinsAreNotTheWholeList: a project without an order names only the packages with a release that has a fix, so the
// page must not let the table stand for the count above it.
func TestPinsAreNotTheWholeList(t *testing.T) {
	quarry := changed(t, made(t, without("quarry", plan.AboutPlan, plan.NoPlanPinsWithoutOrder)), func(b *plan.Beside) {
		b.Pins = []plan.Pin{{Package: "chisel", Today: "0.3", Fixed: "0.4"}, {Package: "chisel", Today: "0.1", Fixed: "0.4"}}
	})
	for name, r := range map[string]plan.Record{"capital": saved(t, "capital"), "made-up": quarry} {
		p := r.Projects[0]
		all, listed := *p.Affected.Value, len(p.Beside.Pins)
		if all <= listed {
			t.Fatalf("%s: the list of %d has all %d", name, listed, all)
		}
		has(t, name, told(drawn(t, r)), fmt.Sprintf("A release with a fix for %d of %s", listed, unitText(p, all)),
			many(all-listed, "more has", "more have")+" no release with a fix in this list.", "can be the most severe.")
	}
	lacks(t, "without pins", told(drawn(t, made(t, without("quarry", plan.AboutPlan, plan.NoPlanNoStepFound)))), "in this list", "Releases with a fix")
}

// TestNoListTakesInBothOptions reads only the page of a fork of which no two parts share a word. Only one option is
// merged, so no list, card or count has steps of both. The one exception is a change of the runtime that both wait for.
func TestNoListTakesInBothOptions(t *testing.T) {
	doc := drawn(t, twoPlans(t))
	names := map[string]*regexp.Regexp{"west": regexp.MustCompile(`\bwest-`), "east": regexp.MustCompile(`\beast-`), "trunk": regexp.MustCompile(`\btrunk-`)}
	seen := map[string]int{}
	for _, form := range []string{`<details.*?</details>`, `<table.*?</table>`, `<p.*?</p>`, `<li.*?</li>`, `<dd.*?</dd>`} {
		for _, piece := range regexp.MustCompile(`(?s)`+form).FindAllString(doc, -1) {
			text := plain(piece)
			if strings.Contains(piece, ">What it changes<") || strings.Contains(text, "cannot move without it") || strings.HasPrefix(form, "<li") && strings.Contains(piece, "<p") || strings.Contains(piece, "<h4") {
				continue // the table has a row for each pull request, and what has paragraphs or heads is read by its parts
			}
			for part, name := range names {
				if name.MatchString(text) {
					seen[part]++
				}
			}
			if names["west"].MatchString(text) && names["east"].MatchString(text) {
				t.Errorf("one piece names both options: %s", short(text))
			}
		}
	}
	for part := range names {
		if seen[part] < 15 {
			t.Errorf("only %d pieces name something of %s", seen[part], part)
		}
	}
}

// TestWarningsAgreeWithTheCards reads only the page: a card counts the common steps and its own, and the warnings count
// each part by itself. A package that crosses a line in both is one name on the card, so there the names are counted.
func TestWarningsAgreeWithTheCards(t *testing.T) {
	kinds := []struct{ above, below string }{
		{`(\d+) packages? moves? to a new major version`, `(\d+) steps? leaves? (?:its|their) version line, so`},
		{`(\d+) forced versions? cross(?:es)? a major version`, `(\d+) forced versions? leaves? (?:its|their) version line:`},
		{`(\d+) packages? moves? across`, `(\d+) packages? moves? across`},
		{`(\d+) forced versions?: `, `(\d+) forced versions?: `},
	}
	sum := func(form, text string) int {
		n := 0
		for _, found := range regexp.MustCompile(form).FindAllStringSubmatch(text, -1) {
			one, _ := strconv.Atoi(found[1])
			n += one
		}
		return n
	}
	nextPart, item := regexp.MustCompile(` \{warn|(?:Phase [12]|Only for a stop after Phase 1|In both options|Option [AB]): `), regexp.MustCompile(`(\S+)(?: \S+)? to [^()]*\(by `)
	crossing := func(begin, warnings string) int {
		names := map[string]bool{}
		for _, at := range regexp.MustCompile(begin+`\d+ packages? moves? across a version line as part of a step: `).FindAllStringIndex(warnings, -1) {
			for _, found := range item.FindAllStringSubmatch(nextPart.Split(warnings[at[1]:], 2)[0], -1) {
				names[found[1]] = true
			}
		}
		return len(names)
	}
	compared := map[string]int{}
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		page := told(doc)
		cards := strings.Split(between(page, "{#"+id+"}", "{note}"), "{card ")[1:]
		warnings := between(between(page, "{#"+id+"-details}", "{details} What was checked"), "{details} Warnings requiring attention", "{no such mark}")
		for i, card := range cards {
			begin := ""
			switch {
			case p.Shape == plan.ShapeFork:
				begin = []string{"(?:In both options: |Option A: )", "(?:In both options: |Option B: )"}[i]
			case twoPhases(p):
				begin = []string{"(?:Phase 1: |Only for a stop after Phase 1: )", "Phase 2: "}[i]
			}
			for _, kind := range kinds {
				above, below := sum(kind.above, card), sum(begin+kind.below, warnings)
				if strings.Contains(kind.above, "across") {
					if above == 0 {
						continue // a card names these only when nothing else asks for work
					}
					below = crossing(begin, warnings)
				}
				if above != below {
					t.Errorf("%q: the card %d has %d and the warnings %d", kind.above, i, above, below)
				} else if above > 0 {
					compared[kind.above]++
				}
			}
		}
	})
	for _, kind := range kinds {
		if compared[kind.above] < 5 {
			t.Errorf("%q: only %d numbers were compared", kind.above, compared[kind.above])
		}
	}
}
