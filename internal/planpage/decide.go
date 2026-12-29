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
	number, of := fmt.Sprint(*end.Cleared.Value), *end.Cleared.Value
	if p.openNotKnown(end) == "" {
		of = *p.Affected.Value
		number += fmt.Sprintf(" of %d", of)
	}
	if of == 1 {
		return number, p.noun.one
	}
	return number, p.noun.many
}

// openNotKnown says why the count of an end does not tell what stays open there, "" when it does. The count
// of today and that of an end can have been taken in two ways, and then the second can be the larger one.
func (p *project) openNotKnown(end plan.End) string {
	switch {
	case p.Affected.Value == nil:
		return affectedOpen
	case *end.Cleared.Value > *p.Affected.Value:
		return moreThanToday
	}
	return ""
}

func (p *project) leavesOpen(end plan.End) []line {
	if why := p.openNotKnown(end); why != "" {
		return []line{{Text: "Not known: " + why + "."}}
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

// credited says what Audit credits to the steps up to a place whose own count was not worked out. Each part
// is counted for itself, and ordinary steps and forced versions apart.
func (p *project) credited(place string) []line {
	out := []line{{Text: notWorkedOut + "."}}
	parts := p.byPart(p.columnSteps(place))
	if len(parts) == 1 { // the column holds nothing else, so there is nothing to tell apart
		parts[0].says = ""
	}
	for _, part := range parts {
		counts, beside := p.part(part.place), ""
		ordinary, forced := split(part.steps)
		if counts.Clears.Value != nil && len(ordinary) > 0 {
			out = append(out, line{Text: part.says + p.credit(counts.Clears, these(len(ordinary), stepNoun))})
			beside = " beside " + them(len(ordinary))
		}
		if counts.ForcedClears.Value != nil && len(forced) > 0 {
			out = append(out, line{Text: part.says + p.credit(counts.ForcedClears, "the "+forcedNoun.count(len(forced))+beside)})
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

func them(n int) string {
	if n == 1 {
		return "it"
	}
	return "them"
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
		none := true
		for _, kind := range []struct {
			steps     []plan.Step
			one, more noun
			hint      string
		}{{ordinary, stepNoun, noun{"more step", "more steps"}, codeHint}, {forced, forcedNoun, noun{"more forced version", "more forced versions"}, "."}} {
			left, unknown, what := atLine(kind.steps, plan.LineLeaves), atLine(kind.steps, plan.LineNotStated), kind.one
			if left > 0 {
				say("%s %s version line%s", kind.one.count(left), leaves(left), kind.hint)
				what = kind.more
			}
			if unknown > 0 {
				say("Whether %s %s version line is not known.", what.count(unknown), leaves(unknown))
			}
			none = none && left+unknown == 0
		}
		switch {
		case !none:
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
		written := valueView{Value: code(value.Value), File: code(value.File), ForcedNotDeclaration: value.Forces,
			OptionA: p.written(plan.PlaceOptionA, value), OptionB: p.written(plan.PlaceOptionB, value)}
		for _, s := range p.Steps {
			for _, e := range s.Edits {
				if writes(e, value) && e.Before != "" {
					written.Today = code(e.Before)
				}
			}
		}
		v.Values = append(v.Values, written)
	}
	for _, place := range []string{plan.PlaceOptionA, plan.PlaceOptionB} {
		steps := stepsAt(p.Steps, place)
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
		return code(e.After)
	case e.After != "":
		return code(e.After) + " (release " + code(e.Target) + ")"
	case e.Target != "":
		return "release " + code(e.Target) + "; the package manager writes the text"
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
		return []line{{Text: "Worked out on " + on.Name + " " + code(*on.Line) + ", not on the runtime that the project states today. " + workedOutOnThat + " " + notForToday}}
	case on.IsToday == plan.IsTodayNotKnown:
		return []line{{Text: "Worked out on " + on.Name + " " + code(*on.Line) + ". " + todayNotKnown + " " + workedOutOnThat, Look: look}}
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
	switch {
	case r.NotJudged:
		v.Sentence = notJudged
	case r.NoSeverities:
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
		m := matter{Title: g.title, Lines: p.runtimeLines(p.runtime(u.Runtime)), Sentences: p.sentences(g, asksForWord)}
		m.Lines = append(m.Lines, p.waitLines(g)...)
		if !g.beside() {
			m.Title += " (" + g.name + ")"
			for _, part := range p.byPart(p.waitingFor(g)) {
				var above []string
				for _, other := range p.groups {
					if other.first().Place == part.place && other.standsOn(g) {
						above = append(above, other.name)
					}
				}
				m.Lines = append(m.Lines, line{Text: part.says + listed(above) + ": " + markOfRaise})
			}
		}
		m.Lines = append(m.Lines, p.mergedWith(g)...)
		out = append(out, m)
	}
	for _, g := range p.groups {
		if g.forced() {
			steps := p.stepsOf(g)
			out = append(out, matter{Title: g.title + ", " + strings.Replace(g.name, "Beside", "beside", 1), Sentences: p.sentences(g, asksForWord),
				Lines: append([]line{{Names: stepNames(steps)}}, p.mergedWith(g)...)})
		}
	}
	return out
}

// mergedWith says without which pull request or place to stop a matter is not merged.
func (p *project) mergedWith(g *group) []line {
	major := majorBelow(g)
	if major == nil {
		if text := p.belongs(g); text != "" {
			return []line{{Text: text}}
		}
		return nil
	}
	it := "it stands"
	if len(g.units) > 1 {
		it = "they stand"
	}
	return []line{{Text: "Merged only with the major upgrade that " + it + " on: " + major.name + "."}}
}

// waitLines lists the steps that wait for a runtime, those of each part for themselves.
func (p *project) waitLines(g *group) []line {
	var out []line
	for _, part := range p.byPart(p.waitingFor(g)) {
		out = append(out, line{Text: part.says + waitFor(len(part.steps)), Names: stepNames(part.steps)})
	}
	if len(out) == 0 {
		return []line{{Text: noStepNeedsIt}}
	}
	return out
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
		out.Items = append(out.Items, code(s.Name))
	}
	return out
}

// majorUpgrades lists the ordinary steps of Option B by what they do to their line.
func (p *project) majorUpgrades() []matter {
	var leaves, notKnown, with []string
	for _, g := range p.groups {
		if u := g.first(); u.Kind != plan.UnitSteps || !slices.Contains(u.Marks, plan.MarkMigration) {
			continue
		}
		for _, s := range p.stepsOf(g) {
			switch s.Line {
			case plan.LineLeaves:
				leaves = append(leaves, code(s.Name))
			case plan.LineNotStated:
				notKnown = append(notKnown, code(s.Name))
			default:
				with = append(with, code(s.Name))
			}
		}
	}
	if len(leaves)+len(notKnown)+len(with) == 0 {
		return nil
	}
	m := matter{Title: "Only for Option B", Sentences: []string{p.majorSentence()}}
	if m.Sentences[0] == insideMajor { // which names the option itself
		m.Title = ""
	}
	add := func(steps []string, one, many string) {
		if len(steps) > 0 {
			m.Lines = append(m.Lines, line{Text: noun{"step " + one, "steps " + many}.count(len(steps)), Names: names{stepNoun, steps}})
		}
	}
	add(leaves, "leaves its version line:", "leave their version line:")
	add(notKnown, "of which it is not known whether it leaves its line:", "of which it is not known whether they leave their line:")
	add(with, "does not leave its version line:", "do not leave their version line:")
	return []matter{m}
}
