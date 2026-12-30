package planpage

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// The page is told a second time, straight from the record. Nothing in this file, nor in numbers_test.go,
// retell_test.go and lists_test.go, calls a function of the view or reads one of its tables, so a wrong number there
// cannot agree with itself. The words are copied from the contract and from pages that a person read. When each
// sentence stands, and with which numbers and names, is worked out here.

var (
	openSaid = map[string]string{
		plan.ReasonPackageManagerDecides:      "Not known before the package manager runs.",
		plan.ReasonValueNotRead:               "The text that stands in the file today is not in the saved data.",
		plan.ReasonLineNotStated:              "Whether this leaves the line is not known from the two versions.",
		plan.ReasonRuntimeNotStated:           "Which runtime the project uses today is not in the saved data.",
		plan.ReasonRuntimeRequirementUnknown:  "The runtime that the release needs was not read.",
		plan.ReasonRuntimeRequirementNotSaved: "Audit judged the release on the suggested runtime and saved nothing for today's.",
		plan.ReasonRuntimeAboveTarget:         "The release needs a newer runtime than the suggested one.",
		plan.ReasonPublisherNotRead:           "The publisher of the build is not read.",
		plan.ReasonClearsUnconfirmed:          "Not confirmed: an affected version can still be installed after the step.",
		plan.ReasonReleasesRefuse:             "Not confirmed: this version and the planned one of another step refuse each other, so the package manager does not take both.",
		plan.ReasonJudgedWithWholePlan:        "Judged with all steps of the plan in place, also those that leave their line.",
		plan.ReasonRangeNotRead:               "Whether a library accepts this version is not known: its range could not be read.",
		plan.ReasonListCut:                    "The saved list is cut, so this is not complete.",
		plan.ReasonBesideNotBalanced:          "Severity, open entries and dates are left out for this project: their sums did not hold.",
		plan.ReasonRangeJudgedBeforePlan:      "Compared with what the libraries accept today, not after the plan.",
		plan.ReasonCommandCoversMore:          "The printed command changes more than this step.",
		plan.ReasonDeclarationCovers:          "There is no command: the package manager refuses to force a version on copies that your own declaration covers, and Audit does not write that declaration. Change it by hand, so that it no longer covers the old version.",
		plan.ReasonCountNotWorkedOut:          "Not worked out for this part alone.",
	}

	noPlanSaid = map[string]string{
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
	checkSaid = map[string]string{
		plan.CheckInput:   "A step is not complete.",
		plan.CheckRuntime: "Steps need two different runtimes.",
		plan.CheckUnits:   "A step needs two pull requests that do not stand on each other.",
		plan.CheckNeeds:   "A step would stand where something that it needs is missing.",
		plan.CheckBalance: "A step or a count is missing or was counted twice.",
	}
	aboutSaid = map[string]string{
		"forced":                 "whether a library accepts it",
		"line":                   "its version line",
		"edits.file":             "the file",
		"edits.before":           "the text that stands there today",
		"edits.after":            "the text that is written",
		"edits.target":           "the release",
		"moves":                  "what else moves",
		"moves.line":             "the version line of what it moves",
		"installed_after.file":   "the lockfile",
		"installed_after.digest": "what is installed afterwards",
		"runtime":                "whether today's runtime is enough",
		"runtime.requires":       "the runtime that it needs",
		"clears":                 "what it clears",
	}
	statusSaid = map[string]string{plan.StatusSupported: "supported", plan.StatusEnding: "support ends soon", plan.StatusEOL: "no longer supported", plan.StatusUnknown: "support not known"}
)

func is(t *testing.T, where, got, want string) {
	t.Helper()
	if want = flat(want); got != want {
		t.Errorf("%s:\n got %q\nwant %q", where, short(got), short(want))
	}
}

func flat(text string) string { return strings.Join(strings.Fields(text), " ") }

// many writes a number with its noun, and one with another.
func many(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + more
}

// when gives a text only when something holds.
func when(holds bool, text string) string {
	if holds {
		return text
	}
	return ""
}

func upper(text string) string { return strings.ToUpper(text[:1]) + text[1:] }

func deref(text *string, or string) string {
	if text == nil || *text == "" {
		return or
	}
	return *text
}

func requestText(n int) string { return many(n, "pull request", "pull requests") }

func forcedText(n int) string { return many(n, "forced version", "forced versions") }

func leaveText(n int) string { return many(n, "leaves its", "leave their")[len(strconv.Itoa(n))+1:] }

func lookText(at string) string { return " {sub} Where to look: " + at }

func openText(o plan.Open) string { return openSaid[o.Reason] + lookText(o.Look) }

func unitText(p plan.Project, n int) string {
	if p.Affected.Of == plan.OfAffectedCopies {
		return many(n, "vulnerable package copy", "vulnerable package copies")
	}
	return many(n, "vulnerable package", "vulnerable packages")
}

// unitsText is the noun alone, for several.
func unitsText(p plan.Project) string { return unitText(p, 2)[2:] }

func andText(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// listText is a list as the page prints it: in a line, or below its number when it is long.
func listText(items []string, one, more string) string {
	if len(items) <= 4 {
		return strings.Join(items, ", ")
	}
	return "{details} All " + many(len(items), one, more) + " " + strings.Join(items, " ")
}

func namesOf(steps []plan.Step) []string {
	var out []string
	for _, s := range steps {
		out = append(out, s.Name)
	}
	return out
}

func namesText(steps []plan.Step) string {
	switch len(where(steps, forcedStep)) {
	case 0:
		return listText(namesOf(steps), "step", "steps")
	case len(steps):
		return listText(namesOf(steps), "forced version", "forced versions")
	}
	return listText(namesOf(steps), "step, forced versions included", "steps, forced versions included")
}

// fewText names four steps at most, and says how many more there are.
func fewText(steps []plan.Step) string { return fewNames(namesOf(steps)) }

// different leaves out each name that stood before.
func different(names []string) []string {
	var out []string
	for _, name := range names {
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

func fewNames(names []string) string {
	if len(names) > 4 {
		return strings.Join(names[:4], ", ") + fmt.Sprintf(" and %d more", len(names)-4)
	}
	return andText(names)
}

func severityText(r plan.SeverityRow) string {
	var out []string
	for _, at := range []struct {
		n    int
		word string
	}{{r.Critical, "critical"}, {r.High, "high"}, {r.Moderate, "moderate"}, {r.Low, "low"}, {r.Unknown, "of unknown severity"}} {
		if at.n > 0 {
			out = append(out, fmt.Sprintf("%d %s", at.n, at.word))
		}
	}
	return andText(out)
}

// ---- what the record says ----

func where(steps []plan.Step, fits func(plan.Step) bool) []plan.Step {
	return slices.DeleteFunc(slices.Clone(steps), func(s plan.Step) bool { return !fits(s) })
}

func ordinaryStep(s plan.Step) bool { return s.Forced == plan.ForcedNo }

func forcedStep(s plan.Step) bool { return s.Forced != plan.ForcedNo }

func onLine(line string) func(plan.Step) bool {
	return func(s plan.Step) bool { return s.Line == line }
}

func at(places ...string) func(plan.Step) bool {
	return func(s plan.Step) bool { return slices.Contains(places, s.Place) }
}

// creditOf adds the credits of steps. It does not hold when one is not known.
func creditOf(steps []plan.Step) (sum int, holds bool) {
	for _, s := range steps {
		if s.Clears.Value == nil {
			return 0, false
		}
		sum += *s.Clears.Value
	}
	return sum, true
}

func endAt(p plan.Project, place string) *plan.End {
	for _, e := range p.Ends {
		if e.Place == place {
			return &e
		}
	}
	return nil
}

// partOf gives the two counts of a place, empty without one.
func partOf(p plan.Project, place string) plan.Part {
	for _, part := range p.Parts {
		if part.Place == place {
			return part
		}
	}
	return plan.Part{}
}

func unitAt(p plan.Project, id string) plan.Unit {
	return p.Units[slices.IndexFunc(p.Units, func(u plan.Unit) bool { return u.ID == id })]
}

func runtimeOf(p plan.Project, id string) plan.Runtime {
	return p.Runtimes[slices.IndexFunc(p.Runtimes, func(r plan.Runtime) bool { return r.ID == id })]
}

// unitSteps gives the steps of units, in the order of the units.
func unitSteps(p plan.Project, units ...plan.Unit) []plan.Step {
	var out []plan.Step
	for _, u := range units {
		for _, id := range u.Steps {
			out = append(out, where(p.Steps, func(s plan.Step) bool { return s.Place == u.Place && s.ID == id })...)
		}
	}
	return out
}

// carries says whether another pull request stands on a unit.
func carries(p plan.Project, id string) bool {
	return slices.ContainsFunc(p.Units, func(u plan.Unit) bool { return u.Parent == id })
}

// over gives the units that stand on another one, also through others, in the order of the record.
func over(p plan.Project, id string) []plan.Unit {
	var out []plan.Unit
	for _, u := range p.Units {
		at := u
		for at.Parent != "" && at.Parent != id {
			at = unitAt(p, at.Parent)
		}
		if at.Parent == id {
			out = append(out, u)
		}
	}
	return out
}

// waitingFor gives the steps that stand on a change of the runtime, in the order of the path.
func waitingFor(p plan.Project, id string) []plan.Step {
	var out []plan.Step
	above := over(p, id)
	for _, steps := range pathOf(p) {
		for _, s := range steps {
			for _, u := range s.units {
				if slices.ContainsFunc(above, func(o plan.Unit) bool { return o.ID == u.ID }) {
					out = append(out, unitSteps(p, u)...)
				}
			}
		}
	}
	return out
}

// twoPhases holds for one plan of which an ordinary step stands in Option B, and any other step below it.
func twoPhases(p plan.Project) bool {
	major := where(where(p.Steps, at(plan.PlaceOptionB)), ordinaryStep)
	return p.Shape != plan.ShapeFork && len(major) > 0 && len(where(p.Steps, at(plan.PlaceCommon, plan.PlaceOptionA))) > 0
}

// toldCard is one column of the opening: a phase, an option, or the whole plan.
type toldCard struct {
	class, title, name string
	end                string // the place at which it ends
	places             []string
}

func cardsOf(p plan.Project) []toldCard {
	a, b := []string{plan.PlaceCommon, plan.PlaceOptionA}, []string{plan.PlaceCommon, plan.PlaceOptionB}
	// kind says what the steps of a phase or of an option are by the lines that they state.
	kind := func(name string, places ...string) string {
		leaves, unstated := where(where(p.Steps, at(places...)), onLine(plan.LineLeaves)), where(where(p.Steps, at(places...)), onLine(plan.LineNotStated))
		switch {
		case len(where(leaves, ordinaryStep)) > 0:
			return name + " · Major upgrades"
		case len(where(unstated, ordinaryStep)) > 0:
			return name + " · Upgrades"
		case len(leaves)+len(unstated) > 0:
			return name + " · Updates and forced versions"
		}
		return name + " · Updates only"
	}
	switch {
	case p.Shape == plan.ShapeFork:
		return []toldCard{{"a", kind("Option A", a...), "Option A", plan.PlaceOptionA, a}, {"b", kind("Option B", b...), "Option B", plan.PlaceOptionB, b}}
	case twoPhases(p):
		return []toldCard{{"a", kind("Phase 1", a...), "Phase 1", plan.PlaceOptionA, a}, {"b", kind("Phase 2", b[1]), "Phase 2", plan.PlaceOptionB, b[1:]}}
	case onlyMajor(p):
		return []toldCard{{"b", "The plan · Major upgrade", "the plan", plan.PlaceOptionB, b}}
	}
	return []toldCard{{"a", "The plan", "the plan", p.Ends[len(p.Ends)-1].Place, b}}
}

// onlyMajor holds for a plan without phases of which a step leaves its version line.
func onlyMajor(p plan.Project) bool {
	return p.Shape == plan.ShapeMigrationAlone && !twoPhases(p) && len(where(where(p.Steps, ordinaryStep), onLine(plan.LineLeaves))) > 0
}

// endName names a place to stop. A plan without phases can have an end before its first step.
func endName(p plan.Project, place string) string {
	cards := cardsOf(p)
	if len(cards) == 1 {
		return map[bool]string{true: "the first pull request", false: "the plan"}[place == plan.PlaceOptionA]
	}
	return map[bool]string{true: cards[0].name, false: cards[1].name}[place == plan.PlaceOptionA]
}

// byParts tells something of the steps of each part by itself, and says first which part it is. A plan without phases
// has one part.
func byParts(p plan.Project, steps []plan.Step, tell func(begin string, part plan.Part, steps []plan.Step) string) string {
	begins := map[string]string{plan.PlaceCommon: " Phase 1: ", plan.PlaceOptionA: " Only for a stop after Phase 1: ", plan.PlaceOptionB: " Phase 2: "}
	if p.Shape == plan.ShapeFork {
		begins = map[string]string{plan.PlaceCommon: " In both options: ", plan.PlaceOptionA: " Option A: ", plan.PlaceOptionB: " Option B: "}
	} else if !twoPhases(p) {
		begins = map[string]string{plan.PlaceCommon: " ", plan.PlaceOptionB: " "}
	}
	text := ""
	for _, place := range []string{plan.PlaceCommon, plan.PlaceOptionA, plan.PlaceOptionB} {
		if own := where(steps, at(place)); len(own) > 0 {
			text += tell(begins[place], partOf(p, place), own)
		}
	}
	return text
}

// ---- how much is fixed ----

// fixesAddUp holds when the credits of the steps add up to the count at every end. Only then has a step a share of what
// is fixed there. Phase 1 can have a count of its own: its credits must add up to that one too, or its steps would have
// other shares than the card above them. A fork has shares only when both options have.
func fixesAddUp(p plan.Project) bool {
	return !slices.ContainsFunc(p.Ends, func(e plan.End) bool {
		sum, known := creditOf(where(p.Steps, at(plan.PlaceCommon, e.Place)))
		return !known || e.Cleared.Value == nil || sum != *e.Cleared.Value
	})
}

// shareText is a part of the fixes of the plan, or of the option in which it stands. What both options have is a part of
// neither alone.
func shareText(p plan.Project, place string, n int) string {
	of, end := "the plan's", p.Ends[len(p.Ends)-1]
	if p.Shape == plan.ShapeFork {
		if place == plan.PlaceCommon {
			return many(n, "fix", "fixes") + " in both options"
		}
		end = *endAt(p, place)
		of = endName(p, place) + "'s"
	}
	switch all := *end.Cleared.Value; {
	case n != all:
		return fmt.Sprintf("%d of %s %s", n, of, many(all, "fix", "fixes"))
	case all == 1:
		return of + " one fix"
	default:
		return fmt.Sprintf("all of %s %d fixes", of, all)
	}
}

// missingShare says how much is missing without some steps. Steps of both options have no one share, and a plan does
// not count at its end what is left out on the way there.
func missingShare(p plan.Project, steps []plan.Step) string {
	if p.Shape != plan.ShapeFork {
		steps = where(steps, at(plan.PlaceCommon, p.Ends[len(p.Ends)-1].Place))
	}
	n, _ := creditOf(steps)
	if !fixesAddUp(p) || n == 0 || p.Shape == plan.ShapeFork && len(where(steps, at(steps[0].Place))) < len(steps) {
		return ""
	}
	return shareText(p, steps[0].Place, n) + map[bool]string{true: " is missing.", false: " are missing."}[n == 1]
}

// firstFixes is what Phase 1 fixes: the count of its own end, else the share of its steps.
func firstFixes(p plan.Project) (n int, known bool) {
	if e := endAt(p, plan.PlaceOptionA); e != nil {
		if e.Cleared.Value == nil {
			return 0, false
		}
		return *e.Cleared.Value, true
	}
	if !fixesAddUp(p) {
		return 0, false
	}
	return creditOf(where(p.Steps, at(plan.PlaceCommon)))
}

// secondFixes is what Phase 2 adds to that. Ends that do not grow do not say it.
func secondFixes(p plan.Project) (n int, known bool) {
	first, known := firstFixes(p)
	end := endAt(p, plan.PlaceOptionB).Cleared.Value
	if !known || end == nil || *end < first {
		return 0, false
	}
	return *end - first, true
}

// ofToday sets a count against that of today, but never a larger one.
func ofToday(p plan.Project, n int) string {
	if p.Affected.Value == nil || n > *p.Affected.Value {
		return unitText(p, n)
	}
	return fmt.Sprintf("%d of %d", n, *p.Affected.Value)
}

// doubtTold says what is not certain about the fixes of some steps: beside a count, and as sentences. A step that has a
// count of its own says beside that one what is not confirmed.
func doubtTold(steps []plan.Step) (beside, said string) {
	for _, reason := range []string{plan.ReasonReleasesRefuse, plan.ReasonClearsUnconfirmed} {
		var of []string
		for _, s := range steps {
			if slices.ContainsFunc(s.Open, func(o plan.Open) bool { return o.Reason == reason }) && (reason == plan.ReasonReleasesRefuse || s.Clears.Value == nil) {
				name := s.Name
				for _, m := range s.Moves {
					if m.Name == s.Name && m.To != "" && name == s.Name {
						name += " " + m.To
					}
				}
				of = append(of, name)
			}
		}
		switch n := len(of); {
		case n == 0:
		case reason == plan.ReasonClearsUnconfirmed:
			beside += ", " + many(n, "step", "steps") + " not confirmed"
			said += " For " + many(n, "step", "steps") + " it is not confirmed that no affected version stays: " + strings.Join(of, "; ") + "."
		default:
			refuse := map[bool]string{true: "1 planned version refuses another one", false: fmt.Sprintf("%d planned versions refuse one another", n)}[n == 1]
			beside += ", " + refuse
			said += " " + refuse + ", so the package manager does not take them together: " + strings.Join(of, "; ") + "."
		}
	}
	return beside, said
}

func doubtAtEnd(p plan.Project, place string) (beside, said string) {
	return doubtTold(where(p.Steps, at(plan.PlaceCommon, place)))
}

// staysText is what is open at an end.
func staysText(p plan.Project, place string) string {
	e := endAt(p, place)
	switch {
	case e.Cleared.Value == nil:
		return "Not known: how much the plan fixes was not worked out."
	case p.Affected.Value == nil:
		return "Not known: how many are affected today was not worked out."
	case *e.Cleared.Value > *p.Affected.Value:
		return "Not known: more is counted as cleared than is affected today."
	case *e.Cleared.Value == *p.Affected.Value:
		_, said := doubtAtEnd(p, place)
		return cmp.Or(strings.TrimSpace(said), "Nothing that Audit found.")
	}
	_, said := doubtAtEnd(p, place)
	text := strconv.Itoa(*p.Affected.Value - *e.Cleared.Value)
	if p.Beside != nil {
		text += " (" + severityText(p.Beside.Severity[slices.IndexFunc(p.Beside.Severity, func(r plan.SeverityRow) bool { return r.At == place })]) + ")"
	}
	return text + "." + said
}

// ---- the runtimes ----

// titled writes the name of a runtime as its product does.
func titled(name string) string {
	return cmp.Or(map[string]string{"php": "PHP"}[name], upper(name))
}

// raiseText is a change of a runtime in a few words, and newText what is there after it.
func raiseText(r plan.Runtime) string {
	switch {
	case r.Change == plan.ChangeBuild:
		return flat("New build of " + titled(r.Name) + " " + r.Line)
	case r.TargetLine == "":
		return "A newer " + titled(r.Name)
	case r.Line == "":
		return titled(r.Name) + " to " + r.TargetLine
	}
	return titled(r.Name) + " " + r.Line + " → " + r.TargetLine
}

func newText(r plan.Runtime) string {
	switch {
	case r.Change == plan.ChangeBuild:
		return "the new build of " + titled(r.Name)
	case r.TargetLine == "":
		return "the new " + titled(r.Name)
	}
	return titled(r.Name) + " " + r.TargetLine
}

// ---- the path ----

// toldStep is a step of the path: one pull request, or the major upgrades or the forced versions of one place.
type toldStep struct {
	units  []plan.Unit
	number int
	link   int // its place on the page, which the ID of its decision has
}

func (s *toldStep) kind() string { return s.units[0].Kind }

func (s *toldStep) place() string { return s.units[0].Place }

// majorUnit holds for a pull request that leaves a line, or perhaps does, where versions state one.
func majorUnit(p plan.Project, u plan.Unit) bool {
	return u.Kind == plan.UnitSteps && p.VersionsStateLines && len(where(unitSteps(p, u), func(s plan.Step) bool { return s.Line == plan.LineLeaves || s.Line == plan.LineNotStated })) > 0
}

// pathOf gives the steps in the order of the record: one stretch for each phase, or the common one and one for each
// option of a fork. Major upgrades that follow each other are one step, and so are forced versions.
func pathOf(p plan.Project) [][]*toldStep {
	stretches := [][]string{{plan.PlaceCommon, plan.PlaceOptionA, plan.PlaceOptionB}}
	if p.Shape == plan.ShapeFork {
		stretches = [][]string{{plan.PlaceCommon}, {plan.PlaceOptionA}, {plan.PlaceOptionB}}
	} else if twoPhases(p) {
		stretches = [][]string{{plan.PlaceCommon, plan.PlaceOptionA}, {plan.PlaceOptionB}}
	}
	var out [][]*toldStep
	number, link, common := 0, 0, 0
	for i, places := range stretches {
		var steps []*toldStep
		shared := ""
		for _, u := range p.Units {
			if !slices.Contains(places, u.Place) {
				continue
			}
			key := when(u.Kind == plan.UnitForced || majorUnit(p, u), u.Kind+" of "+u.Place)
			if key != "" && key == shared {
				steps[len(steps)-1].units = append(steps[len(steps)-1].units, u)
				continue
			}
			steps, shared = append(steps, &toldStep{units: []plan.Unit{u}}), key
		}
		if i == 2 { // Option B starts where Option A did
			number = common
		}
		for _, s := range steps {
			number, link = number+1, link+1
			s.number, s.link = number, link
		}
		if i == 0 {
			common = number
		}
		out = append(out, steps)
	}
	return out
}

// boxNames gives each planned pull request its name, counted in the order of the page.
func boxNames(p plan.Project) map[string]string {
	names := map[string]string{}
	for i, steps := range pathOf(p) {
		var units []plan.Unit
		for _, s := range steps {
			units = append(units, s.units...)
		}
		for _, u := range units {
			switch {
			case p.Shape != plan.ShapeFork:
				names[u.ID] = fmt.Sprintf("Pull request %d of %d", len(names)+1, len(p.Units))
			case i == 0:
				names[u.ID] = fmt.Sprintf("Pull request %d, in both options", len(names)+1)
			default:
				names[u.ID] = fmt.Sprintf("Option %s, %d of %d", []string{"A", "B"}[i-1], 1+slices.IndexFunc(units, func(o plan.Unit) bool { return o.ID == u.ID }), len(units))
			}
		}
	}
	return names
}

// titleText says what a step of the path does.
func titleText(p plan.Project, s *toldStep) string {
	switch s.kind() {
	case plan.UnitTests:
		return "Tests"
	case plan.UnitRuntime:
		return raiseText(runtimeOf(p, s.units[0].Runtime))
	case plan.UnitForced:
		return forcedText(len(s.units))
	}
	steps := unitSteps(p, s.units...)
	below := s.units[0].Parent
	onNew := ""
	if under := unitAt(p, below); under.Kind == plan.UnitRuntime && !slices.ContainsFunc(s.units, func(u plan.Unit) bool { return u.Parent != below }) {
		onNew = " on the new " + titled(runtimeOf(p, under.Runtime).Name)
	}
	if n := len(s.units); n > 1 && n == len(steps) {
		major := len(where(steps, onLine(plan.LineLeaves)))
		return when(major > 0, many(major, "major upgrade", "major upgrades")) + when(major > 0 && major < n, " and ") + when(major < n, many(n-major, "update", "updates")) + onNew + ", one pull request each"
	}
	return kindsText(steps) + onNew
}

// kindsText counts what some steps are.
func kindsText(steps []plan.Step) string {
	removes := func(s plan.Step) bool { return s.Kind == plan.KindRemove }
	taken, rest := where(steps, removes), where(steps, func(s plan.Step) bool { return !removes(s) })
	var out []string
	packages := func(steps []plan.Step) string { return many(len(different(namesOf(steps))), "package", "packages") }
	switch n, major := len(rest), len(where(rest, onLine(plan.LineLeaves))); {
	case n == 0:
	case major == 0:
		out = append(out, many(n, "update", "updates"))
	case major == n:
		out = append(out, many(n, "major upgrade", "major upgrades"))
	default: // some only come with the others
		out = append(out, packages(rest)+" for the major upgrades")
	}
	if len(taken) > 0 {
		out = append(out, packages(taken)+" to remove")
	}
	return andText(out)
}
