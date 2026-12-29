package planpage

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// The words of the page, copied from the contract, D-3 and D-4, and not from the page.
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
		plan.ReasonJudgedWithWholePlan:        "Judged with all steps of the plan in place, also those that leave their line.",
		plan.ReasonRangeNotRead:               "Whether a library accepts this version is not known: its range could not be read.",
		plan.ReasonListCut:                    "The saved list is cut, so this is not complete.",
		plan.ReasonBesideNotBalanced:          "Severity, open entries and dates are left out for this project: their sums did not hold.",
		plan.ReasonRangeJudgedBeforePlan:      "Compared with what the libraries accept today, not after the plan.",
		plan.ReasonCommandCoversMore:          "The printed command changes more than this step.",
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
	formSaid = map[string]string{
		plan.ShapeOneStack:       "One recommended plan.",
		plan.ShapeMigrationAlone: "One recommended plan.",
		plan.ShapeMigrationOnTop: "One recommended plan with one option: a place to stop below the major upgrades.",
		plan.ShapeFork:           "Two separate plans that share their first pull requests. You merge one of them.",
		plan.ShapeNone:           "No plan.",
	}
)

// The second computation: what the page must say, worked out straight from the record. Nothing here calls
// a function of the view, so a wrong number there cannot agree with itself.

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

func stepsText(n int) string { return many(n, "step", "steps") }

func forcedText(n int) string { return many(n, "forced version", "forced versions") }

func requestText(n int) string { return many(n, "planned pull request", "planned pull requests") }

// stepsAndForced counts the two kinds apart.
func stepsAndForced(steps []plan.Step) string {
	text := stepsText(len(where(steps, ordinaryStep)))
	if n := len(where(steps, forcedStep)); n > 0 {
		text += " and " + forcedText(n)
	}
	return text
}

func leaveText(n int) string {
	return map[bool]string{true: "leaves its", false: "leave their"}[n == 1]
}

func lookText(at string) string { return " {sub} Where to look: " + at }

func unitText(p plan.Project, n int) string {
	if p.Affected.Of == plan.OfAffectedCopies {
		return many(n, "affected copy", "affected copies")
	}
	return many(n, "affected package", "affected packages")
}

// listText is a list as the page prints it: in a line, or below its number when it is long.
func listText(items []string, one, more string) string {
	if len(items) <= 4 {
		return strings.Join(items, ", ")
	}
	return "{details} All " + many(len(items), one, more) + " " + strings.Join(items, " ")
}

func andText(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

func namesText(steps []plan.Step) string {
	var items []string
	forced := 0
	for _, s := range steps {
		items = append(items, s.Name)
		if s.Forced != plan.ForcedNo {
			forced++
		}
	}
	switch forced {
	case 0:
		return listText(items, "step", "steps")
	case len(steps):
		return listText(items, "forced version", "forced versions")
	}
	return listText(items, "step, forced versions included", "steps, forced versions included")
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

func where(steps []plan.Step, fits func(plan.Step) bool) []plan.Step {
	return slices.DeleteFunc(slices.Clone(steps), func(s plan.Step) bool { return !fits(s) })
}

func ordinaryStep(s plan.Step) bool { return s.Forced == plan.ForcedNo }

func forcedStep(s plan.Step) bool { return s.Forced != plan.ForcedNo }

// byParts tells something of the steps of each part by itself: the common ones, those of Option A alone and those of
// Option B alone. begin says which part it is, but for a plan that is one stack.
func byParts(p plan.Project, steps []plan.Step, tell func(begin string, part plan.Part, steps []plan.Step) string) string {
	text := ""
	for _, at := range []struct{ place, begin string }{{plan.PlaceCommon, " Common pull requests: "}, {plan.PlaceOptionA, " Only for Option A: "}, {plan.PlaceOptionB, " Only for Option B: "}} {
		if p.Shape == plan.ShapeOneStack {
			at.begin = " "
		}
		if own := where(steps, func(s plan.Step) bool { return s.Place == at.place }); len(own) > 0 {
			text += tell(at.begin, partOf(p, at.place), own)
		}
	}
	return text
}

// upTo gives what is merged up to a place.
func upTo(p plan.Project, place string) []plan.Step {
	return where(p.Steps, func(s plan.Step) bool { return s.Place == plan.PlaceCommon || s.Place == place })
}

func filesText(steps []plan.Step) string {
	var files []string
	for _, s := range steps {
		for _, e := range s.Edits {
			if e.File != "" {
				files = append(files, e.File)
			}
		}
	}
	slices.Sort(files)
	if n := len(slices.Compact(files)); n > 0 {
		return "At least " + many(n, "file", "files") + ". The rest is not known at this stage."
	}
	return "Not known at this stage."
}

// creditText adds the credits of steps, when no count was judged for all of them.
func creditText(p plan.Project, steps []plan.Step, judged plan.Count, these string) string {
	if judged.Value != nil && judged.Basis == plan.BasisEvaluated {
		return unitText(p, *judged.Value) + " cleared, judged with all steps of the plan in place."
	}
	sum := 0
	for _, s := range steps {
		if s.Clears.Value == nil {
			return openText(*s.Clears.Open)
		}
		sum += *s.Clears.Value
	}
	return fmt.Sprintf("Audit credits %s with %s, in Audit's own order.", these, unitText(p, sum))
}

func theseText(n int, what string) string {
	if n == 1 {
		return "this " + what
	}
	return "these " + what + "s"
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

// unitSteps gives the steps of units, in the order of the record.
func unitSteps(p plan.Project, units ...plan.Unit) []plan.Step {
	var out []plan.Step
	for _, u := range units {
		for _, id := range u.Steps {
			out = append(out, where(p.Steps, func(s plan.Step) bool { return s.Place == u.Place && s.ID == id })...)
		}
	}
	return out
}

func unitAt(p plan.Project, id string) plan.Unit {
	return p.Units[slices.IndexFunc(p.Units, func(u plan.Unit) bool { return u.ID == id })]
}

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

func raiseText(p plan.Project, id string) string {
	r := p.Runtimes[slices.IndexFunc(p.Runtimes, func(r plan.Runtime) bool { return r.ID == id })]
	if r.Change == plan.ChangeBuild {
		return flat("Change the build of " + r.Name + ", keep the line " + r.Line)
	}
	text := "Raise " + r.Name
	if r.Line != "" && r.TargetLine != "" {
		text += " from " + r.Line
	}
	if r.TargetLine != "" {
		text += " to " + r.TargetLine
	}
	return text
}

// crossed lists the packages that a step takes over a line beside its own.
func crossed(steps []plan.Step) []string {
	var out []string
	for _, s := range steps {
		for _, m := range s.Moves {
			if m.Line == plan.LineLeaves && !(s.Line == plan.LineLeaves && m.Name == s.Name) {
				out = append(out, strings.TrimSuffix(movedText(m), ", across a version line")+" (by "+s.Name+")")
			}
		}
	}
	return out
}

func movedText(m plan.Move) string {
	text := flat(m.Name+" "+m.From) + " to " + cmp.Or(m.To, "a version that is not known")
	if m.Line == plan.LineLeaves {
		text += ", across a version line"
	}
	return text
}

func risksText(p plan.Project, place string) string {
	steps := upTo(p, place)
	at := func(line string, fits func(plan.Step) bool) int {
		return len(where(steps, func(s plan.Step) bool { return s.Line == line && fits(s) }))
	}
	var out []string
	left, forcedLeft := at(plan.LineLeaves, ordinaryStep), at(plan.LineLeaves, forcedStep)
	unknown, forcedUnknown := at(plan.LineNotStated, ordinaryStep), at(plan.LineNotStated, forcedStep)
	whether := func(n int, one, more string, before int) string {
		if before > 0 {
			one, more = "more "+one, "more "+more
		}
		return "Whether " + many(n, one, more) + " " + leaveText(n) + " version line is not known."
	}
	moved := len(crossed(steps))
	if !p.VersionsStateLines {
		out = append(out, "The versions of this project state no line, so the plan cannot say which step is likely to need a code change.")
	} else {
		if left > 0 {
			out = append(out, stepsText(left)+" "+leaveText(left)+" version line, so code changes are likely. That is a hint from the version numbers.")
		}
		if unknown > 0 {
			out = append(out, whether(unknown, "step", "steps", left))
		}
		if forcedLeft > 0 {
			out = append(out, forcedText(forcedLeft)+" "+leaveText(forcedLeft)+" version line.")
		}
		if forcedUnknown > 0 {
			out = append(out, whether(forcedUnknown, "forced version", "forced versions", forcedLeft))
		}
		if left+forcedLeft+unknown+forcedUnknown == 0 && moved > 0 {
			out = append(out, "No step leaves its version line.")
		} else if left+forcedLeft+unknown+forcedUnknown == 0 {
			out = append(out, "No step leaves its version line, so no code change is expected. That is a hint from the version numbers.")
		}
	}
	if moved > 0 {
		out = append(out, many(moved, "package moves", "packages move")+" across a version line as part of a step.")
	}
	if n := len(where(steps, func(s plan.Step) bool { return s.Forced == plan.ForcedYes })); n > 0 {
		out = append(out, forcedText(n)+": at least one library gets another version than it asks for.")
	}
	if n := len(where(steps, func(s plan.Step) bool { return s.Forced == plan.ForcedNotKnown })); n > 0 {
		out = append(out, "For "+forcedText(n)+" it is not known whether a library accepts it.")
	}
	for _, u := range p.Units {
		if u.Kind == plan.UnitRuntime && (u.Place == plan.PlaceCommon || u.Place == place) && carries(p, u.ID) {
			n := len(where(unitSteps(p, over(p, u.ID)...), func(s plan.Step) bool { return s.Place == plan.PlaceCommon || s.Place == place }))
			out = append(out, many(n, "step stands", "steps stand")+" on a change of the runtime: "+raiseText(p, u.Runtime)+".")
		}
	}
	return strings.Join(out, " ")
}

func costsText(p plan.Project, place string) string {
	requests, beside := 0, 0
	for _, u := range p.Units {
		switch {
		case u.Place != plan.PlaceCommon && u.Place != place:
		case u.Kind == plan.UnitRuntime && !carries(p, u.ID):
			beside++
		default:
			requests++
		}
	}
	text := requestText(requests) + ", with the one for tests."
	if beside > 0 {
		text += fmt.Sprintf(" %d more for a runtime, beside the stack.", beside)
	}
	return text + " " + filesText(upTo(p, place))
}

func withText(steps []plan.Step) string {
	if n := len(where(steps, forcedStep)); n > 0 {
		return ", with the " + forcedText(n)
	}
	return ""
}

// madeRow is a row of the table of pull requests: a unit, or the forced versions of one place on one
// pull request.
type madeRow struct {
	units    []plan.Unit
	name, on string
}

func rowsOfRecord(p plan.Project) []madeRow {
	letters := map[string]string{plan.PlaceOptionA: "A", plan.PlaceOptionB: "B"}
	stands := func(u plan.Unit) bool {
		return u.Kind != plan.UnitForced && (u.Kind != plan.UnitRuntime || carries(p, u.ID))
	}
	all, so := map[string]int{}, map[string]int{}
	for _, u := range p.Units {
		if stands(u) {
			all[u.Place]++
		}
	}
	names, rowAt := map[string]string{}, map[string]int{}
	var out []madeRow
	for _, u := range p.Units {
		parent := u.Parent
		for parent != "" && u.Kind == plan.UnitForced && unitAt(p, parent).Kind == plan.UnitForced {
			parent = unitAt(p, parent).Parent
		}
		switch {
		case u.Kind == plan.UnitForced:
			key := u.Place + " on " + parent
			if i, ok := rowAt[key]; ok {
				out[i].units = append(out[i].units, u)
				continue
			}
			rowAt[key], names[u.ID] = len(out), "Beside "+names[parent]
		case !stands(u):
			names[u.ID] = "Beside"
		case letters[u.Place] != "":
			so[u.Place]++
			names[u.ID] = fmt.Sprintf("%s, %d of %d", letters[u.Place], so[u.Place], all[u.Place])
		default:
			so[u.Place]++
			names[u.ID] = fmt.Sprintf("PR %d", so[u.Place])
		}
		out = append(out, madeRow{[]plan.Unit{u}, names[u.ID], cmp.Or(names[parent], "the base")})
	}
	return out
}

// stepText is everything that the page says of one step, in its order.
func stepText(p plan.Project, s plan.Step) string {
	out := []string{s.Name}
	if s.Line == plan.LineLeaves {
		out = append(out, "{tag b} leaves its line")
	}
	out = append(out, "{sub} ("+s.Source+")")
	var edits []string
	times := map[string]int{}
	for _, e := range s.Edits {
		text := editSaid(e)
		if times[text]++; times[text] == 1 {
			edits = append(edits, text)
		}
	}
	for _, text := range edits {
		if times[text] > 1 {
			text += fmt.Sprintf(" (%d entries)", times[text])
		}
		out = append(out, text)
	}
	switch {
	case s.Clears.Value == nil:
		out = append(out, openText(*s.Clears.Open))
	case s.Clears.Basis == plan.BasisEvaluated:
		out = append(out, unitText(p, *s.Clears.Value)+" cleared, judged with all steps of the plan in place.")
	default:
		out = append(out, "Audit credits it with "+unitText(p, *s.Clears.Value)+", in Audit's own order.")
	}
	if s.Forced == plan.ForcedNotKnown {
		out = append(out, "Whether a library accepts this version is not known: its range could not be read.")
	}
	var needs []string
	for _, id := range s.Needs {
		need := where(p.Steps, func(o plan.Step) bool { return o.ID == id && o.Place == s.Place })
		need = append(need, where(p.Steps, func(o plan.Step) bool { return o.ID == id && o.Place == plan.PlaceCommon })...)
		needs = append(needs, need[0].Name)
	}
	if len(needs) > 0 {
		out = append(out, "Needs "+andText(needs)+".")
	}
	if s.Runtime.State == plan.RuntimeNeeded {
		name := p.Runtimes[slices.IndexFunc(p.Runtimes, func(r plan.Runtime) bool { return r.ID == s.Runtime.Runtime })].Name
		out = append(out, "Needs the change of "+name+" first.")
	}
	if s.Runtime.Requires != "" {
		out = append(out, "The release asks for the runtime "+s.Runtime.Requires+".")
	}
	if p.Beside != nil {
		for _, target := range p.Beside.Targets {
			if target.Place == s.Place && target.Step == s.ID && target.Published != nil {
				out = append(out, "Published "+timeSaid(*target.Published)+":"+linkText(target.Package+" "+target.Version, target.URL))
			}
		}
	}
	var moves []string
	for _, m := range s.Moves {
		moves = append(moves, movedText(m))
	}
	if len(moves) > 0 {
		out = append(out, "Moves: "+listText(moves, "package", "packages"))
	} else if i := slices.IndexFunc(s.Open, func(o plan.Open) bool { return o.About == "moves" }); i >= 0 {
		out = append(out, "What it moves: "+strings.Replace(openSaid[s.Open[i].Reason], "Not ", "not ", 1)+lookText(s.Open[i].Look))
	}
	if len(s.Commands) > 0 {
		out = append(out, "As Audit prints it: "+strings.Join(s.Commands, " "))
	}
	return strings.Join(out, " ")
}

func editSaid(e plan.Edit) string {
	value, file := e.Value, cmp.Or(e.File, "a file that is not known")
	if e.Forces {
		value = "the entry that forces " + e.Value
	}
	writes := "a release that is not known"
	switch {
	case e.After != "":
		writes = e.After
		if e.Target != "" && e.Target != e.After {
			writes += " (release " + e.Target + ")"
		}
	case e.Target != "":
		writes = "release " + e.Target + "; the package manager writes the text"
	}
	switch {
	case e.Removes:
		return "Removes " + value + map[bool]string{true: " (today " + e.Before + ")"}[e.Before != ""] + " from " + file
	case e.Absent:
		return "Adds " + value + " to " + file + ": " + writes
	}
	return strings.Replace(value, "the entry", "The entry", 1) + " in " + file + ": " + map[bool]string{true: e.Before + " "}[e.Before != ""] + "to " + writes
}

// timeSaid gives a saved time to the minute, in UTC.
func timeSaid(saved string) string {
	at, err := time.Parse("2006-01-02T15:04:05Z07:00", saved)
	if err != nil {
		return saved
	}
	y, m, d := at.UTC().Date()
	return fmt.Sprintf("%04d-%02d-%02d %02d:%02d UTC", y, m, d, at.UTC().Hour(), at.UTC().Minute())
}

// placeText names an end in a sentence.
func placeText(p plan.Project, place string) string {
	switch {
	case p.Shape == plan.ShapeFork:
		return map[string]string{plan.PlaceOptionA: "Option A", plan.PlaceOptionB: "Option B"}[place]
	case p.Shape == plan.ShapeMigrationOnTop || len(p.Ends) > 1:
		return map[string]string{plan.PlaceOptionA: "the first place to stop", plan.PlaceOptionB: "the second place to stop"}[place]
	}
	return "everything"
}

func namesOf(steps []plan.Step) []string {
	var out []string
	for _, s := range steps {
		out = append(out, s.Name)
	}
	return out
}
