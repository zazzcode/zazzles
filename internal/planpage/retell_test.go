package planpage

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// The second computation of whole texts: every sentence that depends on a value, in the order in which
// the page has it. As in recount_test.go, nothing here calls a function of the view.

const (
	onlyInA    = "Only if you stop here. Leave it out if you go on to the major upgrade."
	onlyInB    = "Belongs to the second place to stop (Option B). Leave it out if you stop at the first."
	agentRaise = "Today the remediation Agent does not ask before it raises a runtime, unless stricter instructions apply. Its pull request does not carry this mark."
	agentForce = "Today the remediation Agent does not ask before it applies a forced version, unless stricter instructions apply. Its pull request does not carry this mark."
	fromChange = "The mark comes from the change of the runtime that it stands on."
	noneNeeds  = "No step is known to need it, so it stands beside the stack."
	noCount    = "how many are affected today was not worked out."
)

func openText(o plan.Open) string { return openWords[o.Reason] + lookText(o.Look) }

// missingText stands where the values beside the plan would be.
func missingText(p plan.Project) string {
	for _, o := range p.Open {
		if o.Reason == plan.ReasonBesideNotBalanced {
			return openText(o)
		}
	}
	return "Not in this record."
}

// openLines says each reason once for the steps that have it about the same fields. The steps are named
// when it is not all of them, or when each has another place to look.
func openLines(steps []plan.Step, what string) string {
	type said struct{ names, looks []string }
	of, order := map[string]*said{}, []string{}
	for _, s := range steps {
		var reasons []string
		for _, o := range s.Open {
			if !slices.Contains(reasons, o.Reason) {
				reasons = append(reasons, o.Reason)
			}
		}
		for _, reason := range reasons {
			var fields, looks []string
			for _, o := range s.Open {
				field := aboutWords[o.About]
				if field == "" {
					field = o.About
				}
				if o.Reason == reason && !slices.Contains(fields, field) {
					fields = append(fields, field)
				}
				if o.Reason == reason && !slices.Contains(looks, o.Look) {
					looks = append(looks, o.Look)
				}
			}
			text := openWords[reason] + " This concerns " + andText(fields) + "."
			if of[text] == nil {
				of[text] = &said{}
				order = append(order, text)
			}
			of[text].names = append(of[text].names, s.Name)
			of[text].looks = append(of[text].looks, strings.Join(looks, "; "))
		}
	}
	out := ""
	for _, text := range order {
		names, looks := of[text].names, of[text].looks
		one := len(slices.Compact(slices.Clone(looks))) == 1
		who := fmt.Sprintf("For %d of %s: ", len(names), many(len(steps), what, what+"s"))
		if len(steps) == 1 {
			who = "For this " + what + ": "
		}
		out += " " + who + text
		if one && len(names) < len(steps) {
			out += " " + listText(names, what, what+"s")
		}
		if one {
			out += lookText(looks[0])
			continue
		}
		for i := range names {
			names[i] += ": look at " + looks[i]
		}
		out += " " + listText(names, what, what+"s")
	}
	return out
}

func lowerNo(text string) string { return regexp.MustCompile(`^N`).ReplaceAllString(text, "n") }

func hasTwoStops(p plan.Project) bool {
	return p.Shape == plan.ShapeMigrationOnTop || p.Shape == plan.ShapeMigrationAlone && len(p.Ends) == 2
}

func endAt(p plan.Project, place string) *plan.End {
	for _, e := range p.Ends {
		if e.Place == place {
			return &e
		}
	}
	return nil
}

// ofText is a count at an end beside that of today.
func ofText(p plan.Project, cleared int) string {
	if p.Affected.Value == nil {
		return unitText(p, cleared)
	}
	return fmt.Sprintf("%d of %s", cleared, unitText(p, *p.Affected.Value))
}

// ---- section 1 ----

func decisionText(p plan.Project) string {
	const letters = "Option A and Option B name the two places to stop on this one stack, not two stacks. "
	asks := slices.ContainsFunc(p.Units, func(u plan.Unit) bool {
		return slices.Contains(u.Marks, plan.MarkRuntime) || slices.Contains(u.Marks, plan.MarkForcedVersion)
	})
	two := map[bool]string{true: letters}[hasTwoStops(p)]
	text := ""
	switch p.Shape {
	case plan.ShapeOneStack:
		text = "One recommended plan. " + map[bool]string{true: "No option to choose: there is one stack.", false: "Nothing to decide: there is one stack."}[asks]
	case plan.ShapeMigrationAlone:
		text = "One recommended plan. " + two + "One decision: whether the major upgrade is merged."
	case plan.ShapeMigrationOnTop:
		text = "One recommended plan with one option: a place to stop below the major upgrades. " + two + "No option to choose: you decide how far up to merge."
	case plan.ShapeFork:
		text = "Two separate plans that share their first pull requests. You merge one of them. One decision: which option stack is merged."
	}
	if p.Beside == nil || p.Beside.JudgedOn == nil {
		return text
	}
	on, only := p.Beside.JudgedOn, "What the plan clears was worked out on that line only."
	look := lookText("remediation.json, the runtime of project " + p.Dir)
	if p.Dir == "." {
		look = lookText("remediation.json, the runtime of the project at the top of the repository (.)")
	}
	switch {
	case on.Line == nil:
		return text + " Worked out on " + on.Name + ", on a line that is not known: Audit saved no version for it." + look
	case on.IsToday == plan.IsTodayNo:
		return text + " Worked out on " + on.Name + " " + *on.Line + ", not on the runtime that the project states today. " + only + " It was not worked out for the runtime of today."
	case on.IsToday == plan.IsTodayNotKnown:
		return text + " Worked out on " + on.Name + " " + *on.Line + ". Whether that is the runtime that the project uses today is not known: which line it uses today is not in the saved data. " + only + look
	}
	return text
}

func writtenBy(p plan.Project, place string, v plan.Value) string {
	var out []string
	for _, s := range p.Steps {
		for _, e := range s.Edits {
			if s.Place != place || e.Removes || e.File != v.File || e.Value != v.Value || e.Forces != v.Forces {
				continue
			}
			text := "release " + e.Target + "; the package manager writes the text"
			switch {
			case e.After == "" && e.Target == "":
				text = "a release that is not known"
			case e.After == e.Target || e.After != "" && e.Target == "":
				text = e.After
			case e.After != "":
				text = e.After + " (release " + e.Target + ")"
			}
			if !slices.Contains(out, text) {
				out = append(out, text)
			}
		}
	}
	return andText(out)
}

func questionText(p plan.Project) string {
	text := ""
	for _, v := range p.WrittenByBoth {
		text += v.Value + " in " + v.File + ": Option A writes " + writtenBy(p, plan.PlaceOptionA, v) + ". Option B writes " + writtenBy(p, plan.PlaceOptionB, v) + "."
		today := ""
		for _, s := range p.Steps {
			for _, e := range s.Edits {
				if s.Place != plan.PlaceCommon && !e.Removes && e.File == v.File && e.Value == v.Value && e.Forces == v.Forces && e.Before != "" {
					today = " Today it is " + e.Before + "."
				}
			}
		}
		text += today + map[bool]string{true: " This is a forced version and not a declaration."}[v.Forces] + " "
	}
	for _, place := range []string{plan.PlaceOptionA, plan.PlaceOptionB} {
		own := where(p.Steps, func(s plan.Step) bool { return s.Place == place })
		text += placeText(p, place) + " has " + stepsAndForced(own) + " of its own: " + namesText(own) + " "
	}
	return text
}

// adviceText is the recommendation, by the table of the rules.
func adviceText(p plan.Project) string {
	const (
		clears = " A fixed rule makes this sentence from the plan's numbers. It compares what clears advisories. It does not count being on a newer version as a benefit, " +
			"it counts no forced version, and it does not know how much work a major upgrade is."
		opens = " A fixed rule makes this sentence from the plan's numbers. It compares what stays open at the end of each plan, forced versions included. " +
			"It does not count being on a newer version as a benefit, and it does not know how much work a major upgrade is."
		none = "No recommendation at this stage. "
	)
	if p.Shape == plan.ShapeOneStack {
		return "Merge the stack from the bottom, as far as its trials hold." + clears
	}
	if p.Shape == plan.ShapeFork {
		for _, e := range p.Ends {
			if e.Cleared.Basis != plan.BasisEvaluated {
				return none + "The rule for two plans compares two ends that were each judged with all their steps in place, and here at least one was not." + opens
			}
		}
		if p.Beside == nil || len(p.Beside.Severity) != 3 {
			return none + "The rule for two plans compares the severities of what stays open at the end of each, and this record does not hold them." + opens
		}
		a, b := p.Beside.Severity[1], p.Beside.Severity[2]
		left := func(name string, r plan.SeverityRow) string {
			n := r.Critical + r.High + r.Moderate + r.Low + r.Unknown
			return " " + name + " leaves open " + unitText(p, n) + map[bool]string{true: ": " + severityText(r)}[n > 0] + "."
		}
		all := func(r plan.SeverityRow) int { return r.High + r.Moderate + r.Low + r.Unknown }
		text := "Option A, if its trial holds."
		if b.Critical < a.Critical || b.Critical == a.Critical && (b.High < a.High || b.High == a.High && all(b) < all(a)) {
			text = "Option B, if its trial holds. Option A if it does not."
		}
		return text + left("Option A", a) + left("Option B", b) + opens
	}
	credit := partOf(p, plan.PlaceOptionB).Clears
	if credit.Value == nil {
		return none + "The rule compares what the parts clear, and Audit has not worked that out." + clears
	}
	if *credit.Value == 0 {
		if p.Shape == plan.ShapeMigrationAlone && endAt(p, plan.PlaceOptionA) == nil {
			return "Do not merge the major upgrade. Audit credits it with nothing." + clears
		}
		return "Stop at the first place, if its trial holds. Audit credits the major upgrade with nothing." + clears
	}
	number := " Audit credits the major upgrade with " + unitText(p, *credit.Value) + ", in Audit's own order."
	if credit.Basis == plan.BasisEvaluated {
		number = " The major upgrade: " + unitText(p, *credit.Value) + " cleared, judged with all steps of the plan in place."
	}
	if p.Shape == plan.ShapeMigrationAlone {
		return "Merge the major upgrade, if its trial holds." + number + clears
	}
	return "Go up as far as the trials hold: first the upgrades inside their line, then the major upgrade." + number + clears
}

// changeText is what the page says of a planned change of a runtime.
func changeText(p plan.Project, r plan.Runtime) string {
	status := map[string]string{plan.StatusSupported: "supported", plan.StatusEnding: "support ends soon", plan.StatusEOL: "no longer supported", plan.StatusUnknown: "support not known"}
	text, supported := "", false
	if r.Change == plan.ChangeBuild {
		text = "Change the build, keep the line: line " + r.Line + " of " + r.Name + " is " + status[r.LineStatus] + "."
	}
	if p.Beside != nil {
		for _, s := range p.Beside.Support {
			if s.Runtime != nil && *s.Runtime == r.ID {
				supported = true
				text += " " + runtimeText(s)
			}
		}
	}
	if !supported && r.Change == plan.ChangeRaise {
		if r.Line != "" {
			text += " Today: " + r.Line + ", " + status[r.LineStatus] + "."
		}
		text += " The end of its support: " + map[bool]string{true: "not known.", false: lowerNo(missingText(p))}[p.Beside != nil]
	}
	if r.Publisher != "" {
		text += " Its build today is from " + r.Publisher + ", " + status[r.PublisherStatus] + "."
	}
	if r.TargetPublisher != "" {
		text += " The new build is from " + r.TargetPublisher + "."
	}
	for _, o := range r.Open {
		text += " " + openText(o)
	}
	return flat(text)
}

func runtimeOf(p plan.Project, id string) plan.Runtime {
	return p.Runtimes[slices.IndexFunc(p.Runtimes, func(r plan.Runtime) bool { return r.ID == id })]
}

// majorUnder names the pull request of the major upgrade that a unit stands on, "" without one.
func majorUnder(p plan.Project, u plan.Unit) string {
	for u.Parent != "" {
		if u = unitAt(p, u.Parent); u.Kind == plan.UnitSteps && u.Place == plan.PlaceOptionB {
			for _, row := range rowsOfRecord(p) {
				if row.units[0].ID == u.ID {
					return row.name
				}
			}
		}
	}
	return ""
}

// placeNote says in words to which of two places to stop a row belongs.
func placeNote(p plan.Project, u plan.Unit) string {
	if !hasTwoStops(p) || u.Kind == plan.UnitSteps && u.Place == plan.PlaceOptionB {
		return ""
	}
	if u.Place == plan.PlaceOptionB && majorUnder(p, u) == "" {
		return " " + onlyInB
	}
	return map[bool]string{true: " " + onlyInA}[u.Place == plan.PlaceOptionA]
}

func matterNote(p plan.Project, row madeRow) string {
	if major := majorUnder(p, row.units[0]); major != "" {
		return " Merged only with the major upgrade that " + map[bool]string{true: "it stands", false: "they stand"}[len(row.units) == 1] + " on: " + major + "."
	}
	return placeNote(p, row.units[0])
}

// wordText is the card of what asks for the owner's word.
func wordText(p plan.Project) string {
	rows := rowsOfRecord(p)
	text := ""
	for _, row := range rows {
		u := row.units[0]
		if u.Kind != plan.UnitRuntime {
			continue
		}
		waiting := unitSteps(p, over(p, u.ID)...)
		if len(waiting) == 0 {
			text += " " + raiseText(p, u.Runtime) + " " + changeText(p, runtimeOf(p, u.Runtime)) + " " + noneNeeds
		} else {
			var above []string
			for _, other := range rows {
				if o := other.units[0]; o.Kind != plan.UnitRuntime && slices.Contains(o.Marks, plan.MarkRuntime) {
					above = append(above, other.name)
				}
			}
			text += " " + raiseText(p, u.Runtime) + " (" + row.name + ") " + changeText(p, runtimeOf(p, u.Runtime)) + " " + many(len(waiting), "step waits", "steps wait") + " for it: " + namesText(waiting) +
				" " + andText(above) + ": " + fromChange
		}
		text += matterNote(p, row) + " " + agentRaise
	}
	for _, row := range rows {
		if u := row.units[0]; u.Kind == plan.UnitForced {
			text += " " + titleText(p, row) + ", " + strings.Replace(row.name, "Beside", "beside", 1) + " " + namesText(unitSteps(p, row.units...)) + matterNote(p, row)
			if slices.Contains(u.Marks, plan.MarkRuntime) {
				text += " " + agentRaise + " " + fromChange
			}
			text += " " + agentForce
		}
	}
	if text != "" {
		text += " How to answer in a file, and what happens without an answer: not on this page yet."
	}
	return text
}

// noPlanText is all that a part without a plan says above its warnings.
func noPlanText(p plan.Project) string {
	text := noPlanWords[p.NoPlan.Reason]
	if p.NoPlan.Reason == plan.NoPlanNotPlaced {
		text += " " + checkWords[p.NoPlan.About]
	}
	text = "No plan. " + text + lookText(p.NoPlan.Look)
	var pins []plan.Pin
	if p.Beside != nil {
		pins = p.Beside.Pins
	}
	counted := p.Affected.Value == nil || *p.Affected.Value > 0
	if p.NoPlan.Reason == plan.NoPlanProjectNotAudited || !counted && len(pins) == 0 {
		return text
	}
	text = "Every number in this part counts " + unitText(p, 2)[2:] + ", where it names nothing else. 1 What you must decide " + text
	switch {
	case p.Affected.Value == nil:
		text += " Not known: " + noCount
	case p.Beside != nil && counted:
		text += " " + unitText(p, *p.Affected.Value) + " today: " + severityText(p.Beside.Severity[0]) + "."
	default:
		text += " " + unitText(p, *p.Affected.Value) + " today."
	}
	if len(pins) == 0 {
		return text
	}
	if p.Affected.Value != nil {
		text += " This counts every " + unitText(p, 1)[2:] + ", listed below or not."
	}
	text += " This table lists only the affected packages for which Audit's search found a release with a fix. " +
		"An affected package without one is not in it, and it can be the most severe of all. Where to look: findings.json Package Pinned today Release with a fix"
	for _, pin := range pins {
		text += " " + pin.Package + " " + pin.Today + " " + pin.Fixed
	}
	return text
}

func TestPartsWithoutAPlanAreRetold(t *testing.T) {
	seen := 0
	for _, at := range allPages(t) {
		for i, p := range at.record.Projects {
			if p.NoPlan == nil {
				continue
			}
			whole := part(t, at.doc, fmt.Sprintf("p%d", i+1))
			above, _, _ := strings.Cut(whole, fmt.Sprintf(`<h3 id="p%d-warnings"`, i+1))
			is(t, at.name+" "+p.Dir, plain(above), noPlanText(p))
			if p.Affected.Value == nil {
				seen++
			}
		}
	}
	if seen < 3 {
		t.Errorf("%d projects without a plan have a count that is not known", seen)
	}
}

func titleText(p plan.Project, row madeRow) string {
	u := row.units[0]
	switch u.Kind {
	case plan.UnitTests:
		return "Tests that can fail"
	case plan.UnitRemovals:
		return "Removals"
	case plan.UnitRuntime:
		return raiseText(p, u.Runtime)
	case plan.UnitForced:
		return forcedText(len(row.units)) + map[string]string{plan.PlaceOptionA: ", only for Option A", plan.PlaceOptionB: ", only for Option B"}[u.Place]
	}
	inside := func(s plan.Step) bool { return s.Line == plan.LineInside || s.Line == plan.LineNoValue }
	title := "Upgrades"
	if steps := unitSteps(p, u); p.VersionsStateLines && len(where(steps, inside)) == len(steps) {
		title = "Upgrades inside their line"
	}
	if p.Shape == plan.ShapeFork {
		title = "Common upgrades"
	}
	if own := map[string]string{plan.PlaceOptionA: "Upgrades of Option A", plan.PlaceOptionB: "Major upgrade"}[u.Place]; own != "" {
		title = own
	}
	if under := unitAt(p, u.Parent); under.Kind == plan.UnitRuntime {
		title += ", on the new " + runtimeOf(p, under.Runtime).Name
	}
	return title
}

func TestDecisionIsRetold(t *testing.T) {
	seen := map[string]int{}
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		decide := part(t, doc, id+"-decide")
		first, _, _ := strings.Cut(decide, "</div>")
		is(t, "the first card", plain(first), decisionText(p))
		advice := adviceText(p)
		is(t, "the recommendation", card(t, doc, id, "Recommendation at this stage"), advice)
		is(t, "needs your word", card(t, doc, id, "Needs your word"), wordText(p))
		if p.Shape == plan.ShapeFork {
			is(t, "the question", card(t, doc, id, "What the two options decide differently"), questionText(p))
		}
		seen[strings.Join(strings.Fields(advice)[:min(12, len(strings.Fields(advice)))], " ")]++
		if strings.Contains(card(t, doc, id, "Needs your word"), onlyInB) {
			seen["B on the trunk"]++
		}
	})
	if len(seen) < 11 || seen["B on the trunk"] < 5 {
		t.Errorf("the records show only %v", seen)
	}
}

// ---- section 2 ----

func tagsText(p plan.Project, u plan.Unit) string {
	text := "planned"
	if slices.Contains(u.Marks, plan.MarkRuntime) || slices.Contains(u.Marks, plan.MarkForcedVersion) {
		text += " Needs your word"
	}
	if slices.Contains(u.Marks, plan.MarkMigration) {
		text += " Major upgrade"
	}
	return text
}

// majorText is the sentence of a major upgrade, also when nobody knows whether a step leaves its line.
func majorText(p plan.Project) string {
	known := slices.ContainsFunc(p.Steps, func(s plan.Step) bool {
		return s.Place == plan.PlaceOptionB && ordinaryStep(s) && s.Line == plan.LineLeaves
	})
	if known {
		return "A major upgrade: at least one step leaves its version line. You approve it by merging its pull requests."
	}
	return "Treated as a major upgrade: whether its steps leave their version line is not known from the versions. You approve it by merging its pull requests."
}

// stateText is the cell with the tags of a row and the sentence of each mark.
func stateText(p plan.Project, u plan.Unit) string {
	text := tagsText(p, u)
	if slices.Contains(u.Marks, plan.MarkRuntime) {
		text += " " + agentRaise + map[bool]string{true: " " + fromChange}[u.Kind != plan.UnitRuntime]
	}
	if slices.Contains(u.Marks, plan.MarkForcedVersion) {
		text += " " + agentForce
	}
	if slices.Contains(u.Marks, plan.MarkMigration) {
		text += " " + majorText(p) + map[bool]string{true: " The mark comes from the major upgrade that it stands on."}[u.Kind != plan.UnitSteps]
	}
	return text
}

func fewNames(steps []plan.Step) string {
	names := namesOf(steps)
	if len(names) > 4 {
		return strings.Join(names[:4], ", ") + fmt.Sprintf(" and %d more", len(names)-4)
	}
	return strings.Join(names, ", ")
}

func boxText(p plan.Project, row madeRow) string {
	u, steps := row.units[0], unitSteps(p, row.units...)
	text := row.name + " · " + titleText(p, row) + " " + tagsText(p, u) + " "
	switch u.Kind {
	case plan.UnitTests:
		return text + "Audit did not look for tests."
	case plan.UnitForced:
		return text + requestText(len(steps)) + ": " + fewNames(steps)
	case plan.UnitRuntime:
		if waiting := unitSteps(p, over(p, u.ID)...); len(waiting) > 0 {
			return text + many(len(waiting), "step waits", "steps wait") + " for it: " + fewNames(waiting)
		}
		return text + noneNeeds
	}
	return text + stepsText(len(steps)) + ": " + fewNames(steps)
}

// treeText tells the tree: the rows of each place in their order, what is beside one after it, and the
// place to stop after the last. classes has the colors in the same order.
func treeText(p plan.Project) (text string, classes []string) {
	rows, drawn := rowsOfRecord(p), ""
	color := map[string]string{plan.PlaceOptionA: "a", plan.PlaceOptionB: "b"}
	idle := func(row madeRow) bool {
		u := row.units[0]
		return u.Kind == plan.UnitForced || u.Kind == plan.UnitRuntime && !carries(p, u.ID)
	}
	add := func(row madeRow, on string) {
		text += " " + boxText(p, row) + on + placeNote(p, row.units[0])
		classes = append(classes, strings.TrimSpace("unit "+color[row.units[0].Place]))
	}
	stretch := func(places ...string) {
		in := slices.DeleteFunc(slices.Clone(rows), func(row madeRow) bool { return !slices.Contains(places, row.units[0].Place) })
		has := func(name string) bool {
			return slices.ContainsFunc(in, func(row madeRow) bool { return !idle(row) && row.name == name })
		}
		for _, row := range in {
			if idle(row) {
				continue
			}
			on := ""
			if row.on != drawn && drawn != "" {
				on = " Stands on " + row.on + "."
			}
			add(row, on)
			drawn = row.name
			for _, side := range in {
				if idle(side) && side.on == row.name {
					add(side, "")
				}
			}
		}
		for _, side := range in {
			if idle(side) && !has(side.on) {
				add(side, "")
			}
		}
	}
	stop := func(place, name string) {
		text += " " + name
		if e := endAt(p, place); e != nil && e.Cleared.Value != nil {
			text += ": " + ofText(p, *e.Cleared.Value) + " cleared" + withText(upTo(p, place))
		}
		classes = append(classes, "end "+map[bool]string{true: "b", false: "a"}[place == plan.PlaceOptionB])
	}
	switch {
	case p.Shape == plan.ShapeFork:
		stretch(plan.PlaceCommon)
		below := drawn
		for _, option := range []struct{ place, name string }{{plan.PlaceOptionA, "Option A"}, {plan.PlaceOptionB, "Option B"}} {
			text += " " + option.name + " · Merge only one stack"
			classes = append(classes, "branch "+color[option.place])
			drawn = below
			stretch(option.place)
			stop(option.place, "After "+option.name)
		}
	case hasTwoStops(p):
		stretch(plan.PlaceCommon, plan.PlaceOptionA)
		stop(plan.PlaceOptionA, "First place to stop")
		stretch(plan.PlaceOptionB)
		stop(plan.PlaceOptionB, "Second place to stop")
	default:
		stretch(plan.PlaceCommon, plan.PlaceOptionB)
		stop(p.Ends[0].Place, "After everything")
	}
	return text, classes
}

func TestTreeIsRetold(t *testing.T) {
	elsewhere := 0
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		tree, _, _ := strings.Cut(part(t, doc, id+"-picture"), "<h4>")
		base := "Base: " + noCount[:len(noCount)-1]
		if p.Affected.Value != nil {
			base = "Base: " + unitText(p, *p.Affected.Value) + " today"
		}
		want, classes := treeText(p)
		elsewhere += strings.Count(want, " Stands on ")
		if strings.Contains(tagsOfAll(p), "Needs your word") {
			want += ` The remediation Agent does not know the mark "needs your word" yet: see section 1.`
		}
		is(t, "the tree", plain(tree), base+want)
		var got []string
		for _, class := range regexp.MustCompile(`class="((?:unit|end|branch)[ ab]*)"`).FindAllStringSubmatch(tree, -1) {
			got = append(got, strings.TrimSpace(class[1]))
		}
		if !slices.Equal(got, classes) {
			t.Errorf("the colors are %v, want %v", got, classes)
		}
	})
	if elsewhere < 10 {
		t.Errorf("%d boxes stand on another one than the box above", elsewhere)
	}
}

func tagsOfAll(p plan.Project) string {
	text := ""
	for _, u := range p.Units {
		text += tagsText(p, u) + " "
	}
	return text
}

// TestPictureShowsWhatIsMergedUpToEachStop reads only the page: up to each place to stop the picture has
// as many planned pull requests as the column of that place counts, and it has every unit once.
func TestPictureShowsWhatIsMergedUpToEachStop(t *testing.T) {
	seen := 0
	number := func(text string) int {
		n := 0
		fmt.Sscan(text, &n)
		return n
	}
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		names := map[string]bool{}
		for _, title := range regexp.MustCompile(`(?s)<div class="unit[^>]*><p><strong>(.*?)</strong>`).FindAllStringSubmatch(part(t, doc, id+"-picture"), -1) {
			if name := plain(title[1]); names[name] {
				t.Errorf("two boxes are %q", name)
			} else {
				names[name] = true
			}
		}
		if !hasTwoStops(p) {
			return
		}
		seen++
		picture := part(t, doc, id+"-picture")
		stretches := regexp.MustCompile(`<p class="end [ab]">(First|Second) place to stop`).Split(picture, -1)
		if len(stretches) != 3 || !strings.Contains(picture, `"end a">First`) || !strings.Contains(picture, `"end b">Second`) {
			t.Fatalf("the picture has %d places to stop", len(stretches)-1)
		}
		requests := func(tree string, fits func(class string) bool) int {
			n := 0
			for _, box := range regexp.MustCompile(`(?s)<div class="unit([ ab]*)">(.*?)</div>`).FindAllStringSubmatch(tree, -1) {
				if !fits(strings.TrimSpace(box[1])) {
					continue
				}
				if several := regexp.MustCompile(`(\d+) planned pull requests?: `).FindStringSubmatch(plain(box[2])); several != nil {
					n += number(several[1])
				} else {
					n++
				}
			}
			return n
		}
		any := func(string) bool { return true }
		if got := requests(stretches[0]+stretches[1], any); got != len(p.Units) {
			t.Errorf("the picture has %d pull requests, and the record %d", got, len(p.Units))
		}
		costs := regexp.MustCompile(`<dt>Costs</dt><dd>(.*?)</dd>`).FindAllStringSubmatch(strings.ReplaceAll(part(t, doc, id+"-decide"), "\n", ""), -1)
		counted := func(i int) int {
			n := 0
			for _, m := range regexp.MustCompile(`(\d+) (?:planned pull requests?, with|more for a runtime)`).FindAllStringSubmatch(plain(costs[i][1]), -1) {
				n += number(m[1])
			}
			return n
		}
		if got := requests(stretches[0], any); got != counted(0) {
			t.Errorf("up to the first place to stop the picture has %d pull requests, and its column %d", got, counted(0))
		}
		notA := func(class string) bool { return class != "a" }
		if got := requests(stretches[0]+stretches[1], notA); got != counted(1) {
			t.Errorf("up to the second place to stop the picture has %d pull requests, and its column %d", got, counted(1))
		}
	})
	if seen < 100 {
		t.Errorf("only %d plans have two places to stop", seen)
	}
}
