package planpage

import (
	"fmt"
	"slices"
	"strings"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

func (p *project) decide() decideView {
	v := decideView{Letters: p.letters(), Sentence: say(p.words, "shape", decideWords, p.Shape), Columns: p.columns(), JudgedOn: p.judgedOn(),
		Recommend: p.recommend(), Word: p.needsWord(), Major: p.majorUpgrades()}
	if p.Shape == plan.ShapeOneStack && p.asksForWord() {
		v.Sentence = stackWithWord
	}
	if p.Shape == plan.ShapeFork {
		v.Question = p.question()
	}
	return v
}

// letters says what Option A and Option B are where they are no two stacks.
func (p *project) letters() string {
	if p.twoStops() {
		return lettersOfStops
	}
	return ""
}

func (p *project) columns() []column {
	switch {
	case p.Shape == plan.ShapeFork:
		return []column{p.column(plan.PlaceOptionA, "a", "Option A"), p.column(plan.PlaceOptionB, "b", "Option B")}
	case p.twoStops():
		first := "First place to stop · Option A"
		if p.OptionA == plan.OptionADerived {
			first += " (derived)"
		}
		return []column{p.column(plan.PlaceOptionA, "a", first), p.column(plan.PlaceOptionB, "b", "Second place to stop · Option B")}
	case p.Shape == plan.ShapeMigrationAlone:
		return []column{p.column(plan.PlaceOptionB, "b", "Option B")}
	}
	return []column{p.column(plan.PlaceCommon, "a", "One stack")}
}

// columnSteps gives the steps that are merged up to a place: the common ones and its own.
func (p *project) columnSteps(place string) []plan.Step {
	var out []plan.Step
	for _, s := range p.Steps {
		if s.Place == plan.PlaceCommon || s.Place == place {
			out = append(out, s)
		}
	}
	return out
}

func isForced(s plan.Step) bool { return s.Forced != plan.ForcedNo }

func split(steps []plan.Step) (ordinary, forced []plan.Step) {
	for _, s := range steps {
		if isForced(s) {
			forced = append(forced, s)
		} else {
			ordinary = append(ordinary, s)
		}
	}
	return ordinary, forced
}

// withForced names the forced versions that a count includes.
func (p *project) withForced(steps []plan.Step) string {
	if _, forced := split(steps); len(forced) > 0 {
		return ", with the " + forcedNoun.count(len(forced))
	}
	return ""
}

func (p *project) column(place, class, title string) column {
	steps := p.columnSteps(place)
	c := column{Class: class, Title: title}
	if place == plan.PlaceOptionA && p.OptionA == plan.OptionADerived {
		c.Derived = derivedStop
	}
	if end := p.end(place); end != nil && end.Cleared.Value != nil {
		c.Number, c.Rest = p.result(*end, steps)
		c.Leaves = p.leavesOpen(*end)
	} else {
		c.NotWorkedOut = p.credited(place)
		c.Leaves = []line{{Text: notWorkedOut + "."}}
	}
	ordinary, forced := split(steps)
	count := stepNoun.count(len(ordinary))
	if len(forced) > 0 {
		count += " and " + forcedNoun.count(len(forced))
	}
	c.Steps = []line{{Text: count + "."}}
	c.Costs, c.Risks = p.costs(place, steps), p.risks(place, steps)
	return c
}

// result is the count at an end. It includes the forced versions, so it always names them.
func (p *project) result(end plan.End, steps []plan.Step) (number, rest string) {
	number, unit := p.cleared(end)
	upTo := "when every planned pull request is merged"
	if len(p.Ends) > 1 {
		upTo = "when every planned pull request up to here is merged"
	}
	return number, unit + " cleared " + upTo + p.withForced(steps)
}

// cleared gives the count at an end beside that of today, and the noun of the two.
func (p *project) cleared(end plan.End) (number, unit string) {
	if p.Affected.Value == nil {
		return fmt.Sprint(*end.Cleared.Value), p.noun.many
	}
	unit = p.noun.many
	if *p.Affected.Value == 1 {
		unit = p.noun.one
	}
	return fmt.Sprintf("%d of %d", *end.Cleared.Value, *p.Affected.Value), unit
}

func (p *project) leavesOpen(end plan.End) []line {
	if p.Affected.Value == nil {
		return []line{{Text: "Not known: how many are affected today was not worked out."}}
	}
	open := *p.Affected.Value - *end.Cleared.Value
	text := p.noun.count(open)
	if open == 0 {
		return []line{{Text: text + "."}}
	}
	if row := p.severityAt(end.Place); row != nil {
		return []line{{Text: text + ": " + severities(*row) + "."}}
	}
	missing := p.besideMissing()
	return []line{{Text: text + "."}, {Text: "By severity: " + missing.Text, Look: missing.Look}}
}

// credited says what Audit credits to the common steps, for a place whose own count was not worked
// out. Ordinary steps and forced versions are counted apart.
func (p *project) credited(place string) []line {
	out := []line{{Text: notWorkedOut + "."}}
	for _, at := range []string{plan.PlaceCommon, place} {
		part := p.part(at)
		if part == nil {
			continue
		}
		ordinary, forced := split(slices.DeleteFunc(p.columnSteps(at), func(s plan.Step) bool { return s.Place != at }))
		if part.Clears.Value != nil && len(ordinary) > 0 {
			out = append(out, line{Text: p.credit(part.Clears, these(len(ordinary), stepNoun))})
		}
		if part.ForcedClears.Value != nil && len(forced) > 0 {
			out = append(out, line{Text: p.credit(part.ForcedClears, "the "+forcedNoun.count(len(forced))+" beside them")})
		}
	}
	return out
}

// credit states a count for a part of the plan. Only a count that was judged is a result.
func (p *project) credit(c plan.Count, these string) string {
	if c.Basis == plan.BasisEvaluated {
		return p.noun.count(*c.Value) + " cleared, judged with all steps of the plan in place."
	}
	return fmt.Sprintf("Audit credits %s with %s, in Audit's own order.", these, p.noun.count(*c.Value))
}

func these(n int, what noun) string {
	if n == 1 {
		return "this " + what.one
	}
	return "these " + what.many
}

func (p *project) costs(place string, steps []plan.Step) []line {
	requests, beside := 0, 0
	for _, g := range p.groups {
		switch {
		case g.first().Place != plan.PlaceCommon && g.first().Place != place:
		case g.beside() && !g.forced():
			beside++
		default:
			requests += len(g.units)
		}
	}
	text := requestNoun.count(requests) + ", with the one for tests."
	if beside > 0 {
		text += fmt.Sprintf(" %d more for a runtime, beside the stack.", beside)
	}
	return []line{{Text: text}, {Text: sizeOf(steps)}}
}

// sizeOf counts the files that the edits name. It is a lower bound.
func sizeOf(steps []plan.Step) string {
	files := map[string]bool{}
	for _, s := range steps {
		for _, e := range s.Edits {
			if e.File != "" {
				files[e.File] = true
			}
		}
	}
	if len(files) == 0 {
		return notAtThisTime
	}
	return "At least " + fileNoun.count(len(files)) + ". " + restNotKnown
}

func (p *project) risks(place string, steps []plan.Step) []line {
	var out []line
	say := func(format string, args ...any) { out = append(out, line{Text: fmt.Sprintf(format, args...)}) }
	atLine := func(steps []plan.Step, word string) int {
		return len(slices.DeleteFunc(slices.Clone(steps), func(s plan.Step) bool { return s.Line != word }))
	}
	leaves := func(n int) string {
		if n == 1 {
			return "leaves its"
		}
		return "leave their"
	}
	ordinary, forced := split(steps)
	moved := len(crossing(steps).Items)
	if !p.VersionsStateLines {
		say(noStatedLines)
	} else {
		left, unknown := atLine(ordinary, plan.LineLeaves), atLine(steps, plan.LineNotStated)
		if left > 0 {
			say("%s %s version line%s", stepNoun.count(left), leaves(left), codeHint)
		}
		if n := atLine(forced, plan.LineLeaves); n > 0 {
			say("%s %s version line.", forcedNoun.count(n), leaves(n))
		}
		if unknown > 0 {
			say("Whether %s more %s version line is not known.", stepNoun.count(unknown), leaves(unknown))
		}
		switch {
		case left+unknown+atLine(forced, plan.LineLeaves) > 0:
		case moved > 0:
			say("No step leaves its version line.")
		default:
			say("No step leaves its version line, so no code change is expected. That is a hint from the version numbers.")
		}
	}
	if moved > 0 {
		say("%s.", packagesMove(moved))
	}
	accepted, notKnown := 0, 0
	for _, s := range forced {
		if s.Forced == plan.ForcedYes {
			accepted++
		} else {
			notKnown++
		}
	}
	if accepted > 0 {
		say("%s: at least one library gets another version than it asks for.", forcedNoun.count(accepted))
	}
	if notKnown > 0 {
		say("For %s it is not known whether a library accepts it.", forcedNoun.count(notKnown))
	}
	for _, g := range p.groups {
		if u := g.first(); u.Kind == plan.UnitRuntime && !g.beside() && (u.Place == plan.PlaceCommon || u.Place == place) {
			waiting := slices.DeleteFunc(p.waitingFor(g), func(s plan.Step) bool { return s.Place != plan.PlaceCommon && s.Place != place })
			stand := "stand"
			if len(waiting) == 1 {
				stand = "stands"
			}
			say("%s %s on a change of the runtime: %s.", stepNoun.count(len(waiting)), stand, runtimeTitle(p.runtime(u.Runtime)))
		}
	}
	return out
}

// question says what the two options decide differently: the values that both write, and what each
// has that the other lacks.
func (p *project) question() *questionView {
	v := &questionView{}
	for _, value := range p.WrittenByBoth {
		written := valueView{Value: value.Value, File: value.File, ForcedNotDeclaration: value.Forces,
			OptionA: p.written(plan.PlaceOptionA, value), OptionB: p.written(plan.PlaceOptionB, value)}
		for _, s := range p.Steps {
			for _, e := range s.Edits {
				if s.Place != plan.PlaceCommon && writes(e, value) && e.Before != "" {
					written.Today = e.Before
				}
			}
		}
		v.Values = append(v.Values, written)
	}
	for _, place := range []string{plan.PlaceOptionA, plan.PlaceOptionB} {
		steps := slices.DeleteFunc(slices.Clone(p.Steps), func(s plan.Step) bool { return s.Place != place })
		ordinary, forced := split(steps)
		text := stepNoun.count(len(ordinary))
		if len(forced) > 0 {
			text += " and " + forcedNoun.count(len(forced))
		}
		v.Own = append(v.Own, line{Text: p.stopName(place) + " has " + text + " of its own:", Names: stepNames(steps)})
	}
	return v
}

func writes(e plan.Edit, v plan.Value) bool {
	return !e.Removes && e.File == v.File && e.Value == v.Value && e.Forces == v.Forces
}

// written gives what the steps of an option write into a value.
func (p *project) written(place string, value plan.Value) string {
	var out []string
	for _, s := range p.Steps {
		for _, e := range s.Edits {
			if s.Place != place || !writes(e, value) {
				continue
			}
			if text := writtenText(e); !slices.Contains(out, text) {
				out = append(out, text)
			}
		}
	}
	return listed(out)
}

// writtenText gives the text that an edit writes, or its release when the package manager writes it.
func writtenText(e plan.Edit) string {
	switch {
	case e.After != "" && (e.Target == "" || e.Target == e.After):
		return e.After
	case e.After != "":
		return e.After + " (release " + e.Target + ")"
	case e.Target != "":
		return "release " + e.Target + "; the package manager writes the text"
	}
	return "a release that is not known"
}

func (p *project) judgedOn() []line {
	if p.Beside == nil || p.Beside.JudgedOn == nil {
		return nil
	}
	on := p.Beside.JudgedOn
	look := "remediation.json, the runtime of " + projectAt(p.Dir)
	switch {
	case on.Line == nil:
		return []line{{Text: "Worked out on " + on.Name + ", " + judgedLineMissing, Look: look}}
	case on.IsToday == plan.IsTodayNo:
		return []line{{Text: "Worked out on " + on.Name + " " + *on.Line + ", not on the runtime that the project states today. " + workedOutOnThat + " " + notForToday}}
	case on.IsToday == plan.IsTodayNotKnown:
		return []line{{Text: "Worked out on " + on.Name + " " + *on.Line + ". " + todayNotKnown + " " + workedOutOnThat, Look: look}}
	}
	return nil
}

func (p *project) recommend() recommendView {
	r := plan.Recommend(p.Project)
	v := recommendView{Rule: ruleOfClears}
	if p.Shape == plan.ShapeFork {
		v.Rule = ruleOfFork
	}
	switch r.Rule {
	case plan.RuleNoPlan:
		v.Rule = ""
	case plan.RuleMigrationAlone:
		v.Sentence = say(p.words, "place of the recommendation", majorAlone, r.Place)
	case plan.RuleFork:
		v.Sentence = say(p.words, "place of the recommendation", forkWords, r.Place)
		for _, option := range []struct {
			name string
			row  *plan.SeverityRow
		}{{"Option A", r.OptionA}, {"Option B", r.OptionB}} {
			open := p.noun.count(option.row.Total())
			if option.row.Total() > 0 {
				open += ": " + severities(*option.row)
			}
			v.Numbers = append(v.Numbers, option.name+" leaves open "+open+".")
		}
	}
	if r.NoSeverities {
		v.Sentence = noSeverities
	}
	if v.Sentence == "" {
		v.Sentence = say(p.words, "rule of the recommendation", ruleWords, r.Rule)
	}
	if r.Credit != nil && *r.Credit.Value > 0 {
		number := p.credit(*r.Credit, "the major upgrade")
		if r.Credit.Basis == plan.BasisEvaluated {
			number = "The major upgrade: " + number
		}
		v.Numbers = append(v.Numbers, number)
	}
	return v
}

// needsWord lists what asks for the owner's word: each runtime, then the forced versions of each part.
func (p *project) needsWord() []matter {
	var out []matter
	for _, g := range p.groups {
		u := g.first()
		if u.Kind != plan.UnitRuntime {
			continue
		}
		m := matter{Title: runtimeTitle(p.runtime(u.Runtime)), Lines: p.runtimeLines(p.runtime(u.Runtime)), Sentences: p.sentences(g, asksForWord)}
		if waiting := p.waitingFor(g); len(waiting) > 0 {
			m.Lines = append(m.Lines, line{Text: waitFor(len(waiting)), Names: stepNames(waiting)})
			var above []string
			for _, other := range p.groups {
				if other != g && slices.Contains(other.first().Marks, plan.MarkRuntime) && !own(other, plan.MarkRuntime) {
					above = append(above, other.name)
				}
			}
			m.Lines = append(m.Lines, line{Text: listed(above) + ": " + markOfRaise})
		} else {
			m.Lines = append(m.Lines, line{Text: noStepNeedsIt})
		}
		m.Lines = append(m.Lines, onlyWithMajor(g)...)
		out = append(out, m)
	}
	for _, g := range p.groups {
		if g.forced() {
			steps := p.stepsOf(g)
			out = append(out, matter{Title: g.title + ", " + strings.Replace(g.name, "Beside", "beside", 1), Sentences: p.sentences(g, asksForWord),
				Lines: append([]line{{Names: stepNames(steps)}}, onlyWithMajor(g)...)})
		}
	}
	return out
}

// onlyWithMajor says that a matter which stands on a major upgrade is not merged without it.
func onlyWithMajor(g *group) []line {
	major := majorBelow(g)
	if major == nil {
		return nil
	}
	it := "it stands"
	if len(g.units) > 1 {
		it = "they stand"
	}
	return []line{{Text: "Merged only with the major upgrade that " + it + " on: " + major.name + "."}}
}

func waitFor(steps int) string {
	if steps == 1 {
		return "1 step waits for it:"
	}
	return fmt.Sprintf("%d steps wait for it:", steps)
}

func stepNames(steps []plan.Step) names {
	out := names{Of: stepNoun}
	switch ordinary, forced := split(steps); {
	case len(ordinary) == 0:
		out.Of = forcedNoun
	case len(forced) > 0:
		out.Of = everyStep
	}
	for _, s := range steps {
		out.Items = append(out.Items, s.Name)
	}
	return out
}

// majorUpgrades lists the steps that leave their line in the stack of Option B.
func (p *project) majorUpgrades() []matter {
	var leaves, notKnown, with []string
	var sentence string
	for _, g := range p.groups {
		if u := g.first(); u.Kind != plan.UnitSteps || !slices.Contains(u.Marks, plan.MarkMigration) {
			continue
		}
		sentence = markWords[plan.MarkMigration].Sentence
		for _, s := range p.stepsOf(g) {
			switch s.Line {
			case plan.LineLeaves:
				leaves = append(leaves, s.Name)
			case plan.LineNotStated:
				notKnown = append(notKnown, s.Name)
			default:
				with = append(with, s.Name)
			}
		}
	}
	if sentence == "" {
		return nil
	}
	m := matter{Sentences: []string{sentence}}
	if len(leaves) == 0 {
		m.Sentences = []string{unstatedMajor}
	}
	add := func(steps []string, one, many string) {
		if len(steps) == 1 {
			m.Lines = append(m.Lines, line{Text: "1 step " + one, Names: names{stepNoun, steps}})
		} else if len(steps) > 1 {
			m.Lines = append(m.Lines, line{Text: fmt.Sprintf("%d steps %s", len(steps), many), Names: names{stepNoun, steps}})
		}
	}
	add(leaves, "leaves its version line:", "leave their version line:")
	add(notKnown, "of which it is not known whether it leaves its line:", "of which it is not known whether they leave their line:")
	add(with, "that needs one of these, or that only Option B holds:", "that need one of these, or that only Option B holds:")
	return []matter{m}
}
