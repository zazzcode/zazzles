package planpage

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// The second computation of the path, of what stays open and of the table of pull requests. As in recount_test.go,
// nothing here calls a function of the view.

const onlyInA = "Only if you stop after Phase 1. Leave it out if you go on to Phase 2."

// missingText stands where the values beside the plan would be.
func missingText(p plan.Project) string {
	for _, o := range p.Open {
		if o.Reason == plan.ReasonBesideNotBalanced {
			return openText(o)
		}
	}
	return "Not in this record."
}

func lowerNo(text string) string { return regexp.MustCompile(`^N`).ReplaceAllString(text, "n") }

// ---- the path ----

func pathText(p plan.Project, id, looked string) string {
	names, stretches := boxNames(p), pathOf(p)
	today := "how many are affected today was not worked out"
	if p.Affected.Value != nil {
		today = fmt.Sprintf("%d open", *p.Affected.Value)
	}
	text := " {ol} {path} {dot} Today: " + today
	draw := func(steps []*toldStep, class string) {
		for _, s := range steps {
			text += pathStepText(p, s, id, class, looked, names)
		}
	}
	reached := func(place string) string {
		if e := endAt(p, place); e != nil && e.Cleared.Value != nil {
			beside, _ := doubtAtEnd(p, place)
			return ": " + ofToday(p, *e.Cleared.Value) + " fixed" + beside
		}
		return ""
	}
	cards := cardsOf(p)
	switch {
	case p.Shape == plan.ShapeFork:
		draw(stretches[0], "a")
		text += " {dot} Choose one option. Merge its pull requests, and close those of the other. {cards}"
		for i, c := range cards {
			text += " {ol} {path} {h4} {phase " + c.class + "} " + c.title
			draw(stretches[i+1], c.class)
			text += " {dot " + c.class + "} End of " + c.name + reached(c.end)
		}
	case twoPhases(p):
		text += " {h4} {phase a} " + cards[0].title
		draw(stretches[0], "a")
		text += " {dot a} You can stop here"
		beside, _ := doubtAtEnd(p, plan.PlaceOptionA)
		if n, known := firstFixes(p); known && endAt(p, plan.PlaceOptionA) != nil {
			text += ": " + ofToday(p, n) + " fixed" + beside
		} else if known {
			text += ": " + cmp.Or(when(n == 0, "Audit credits Phase 1 with no fix."), shareText(p, plan.PlaceCommon, n)+beside)
		}
		text += " {h4} {phase b} " + cards[1].title
		draw(stretches[1], "b")
		text += " {dot b} End of the plan" + reached(plan.PlaceOptionB)
	default:
		draw(stretches[0], cards[0].class)
		text += " {dot " + cards[0].class + "} End of the plan" + reached(cards[0].end)
	}
	return text
}

func pathStepText(p plan.Project, s *toldStep, id, class, looked string, names map[string]string) string {
	text := " {step" + when(s.kind() != plan.UnitTests, " "+class) + "} {no} " + fmt.Sprintf("Step %d ", s.number) + titleText(p, s)
	if s.kind() == plan.UnitRuntime {
		if r := runtimeOf(p, s.units[0].Runtime); onlyAllowed(p, r) {
			text += " {sub} First find out which " + titled(r.Name) + " version runs. Name it in a version file, or measure it and pass it with --runtime-evidence. Then run Audit again."
		} else if dueOf(p, r) != "" {
			text += " {tag tests} recommended"
		}
	}
	for _, note := range notesOf(p, s, looked) {
		text += " {sub} " + note
	}
	if asks(s) {
		trade, merge, closed := tradeOf(p, s)
		text += fmt.Sprintf(" {ask} {details} Decision required {#%s-decision-%d} Merge or close? %s Merge: %s Close without merging: %s", id, s.link, trade, merge, closed)
	}
	text += " {requests}"
	for _, u := range s.units {
		tests, body := boxText(p, u)
		text += " {request} " + names[u.ID] + " {tag planned} planned {tag tests} " + tests + labelText(p, u, id) + " " + body
	}
	return text
}

// insideText writes the name of a pull request as it stands inside a sentence. An option keeps its capital.
func insideText(name string) string { return strings.Replace(name, "Pull", "pull", 1) }

// carriedOn names each pull request that stands on one of a step, and that one. on has the other steps in which they are.
func carriedOn(p plan.Project, s *toldStep) (upper, below []string, on []*toldStep) {
	names := boxNames(p)
	for _, other := range slices.Concat(pathOf(p)...) {
		for _, u := range other.units {
			if !slices.ContainsFunc(s.units, func(o plan.Unit) bool { return o.ID == u.Parent }) {
				continue
			}
			upper, below = append(upper, insideText(names[u.ID])), append(below, insideText(names[u.Parent]))
			if other.link != s.link && !slices.Contains(on, other) {
				on = append(on, other)
			}
		}
	}
	return upper, below, on
}

// leftOutLater holds for what the last end of a plan with two phases does not have.
func leftOutLater(p plan.Project, place string) bool {
	return twoPhases(p) && place == plan.PlaceOptionA
}

// labelText says on which pull request another one stands, with a link to the label of that one.
func labelText(p plan.Project, u plan.Unit, id string) string {
	if u.Parent == "" {
		return " {order} {#" + id + "-" + strconv.Itoa(placeOnPage(p, u.ID)) + "} {ind} Independent"
	}
	return fmt.Sprintf(" {order} {#%s-%d} {st} Stacked on %s [→ #%s-%d]", id, placeOnPage(p, u.ID), shortName(p, u.Parent), id, placeOnPage(p, u.Parent))
}

// placeOnPage counts the boxes of a part from its first one.
func placeOnPage(p plan.Project, id string) int {
	at := 0
	for _, s := range slices.Concat(pathOf(p)...) {
		for _, u := range s.units {
			if at++; u.ID == id {
				return at
			}
		}
	}
	return 0
}

// shortName names a pull request without how many there are, unless it is one of an option.
func shortName(p plan.Project, id string) string {
	name := insideText(boxNames(p)[id])
	if strings.HasPrefix(name, "pull") {
		name = strings.Join(strings.Fields(strings.ReplaceAll(name, ",", ""))[:3], " ")
	}
	return name
}

func shortNames(p plan.Project, units []plan.Unit) string {
	var out []string
	for _, u := range units {
		out = append(out, shortName(p, u.ID))
	}
	return fewNames(out)
}

// inTrunk holds for a common pull request below which nothing but tests, removals and common steps stands.
func inTrunk(p plan.Project, u plan.Unit) bool {
	for ; u.Parent != ""; u = unitAt(p, u.Parent) {
		if u.Place != plan.PlaceCommon || u.Kind == plan.UnitForced || u.Kind == plan.UnitRuntime {
			return false
		}
	}
	return true
}

// howToMerge stands above the path. The first part of the page that has it explains the words.
func howToMerge(r plan.Record, p plan.Project) string {
	var trunk []string
	over, common := 0, false
	for i, u := range p.Units {
		if inTrunk(p, u) {
			trunk = append(trunk, strconv.Itoa(i+1))
			continue
		}
		over++
		common = common || u.Place == plan.PlaceCommon
	}
	text := " {stack} These are stacked branches and stacked pull requests. Merge " + map[bool]string{true: "pull request ", false: "pull requests "}[len(trunk) == 1] + andText(trunk) +
		when(over > 0, " first") + when(len(trunk) > 1, ", in this order") + "."
	switch {
	case over == 0:
	case p.Shape == plan.ShapeFork:
		text += " Then merge " + when(common, "the others of both options and ") + "those of the option you choose, each after the one that it names."
	case over == 1:
		text += " Then merge the other one."
	default:
		text += " Then merge the others in any order, each after the one that it names."
	}
	if first := slices.IndexFunc(r.Projects, func(p plan.Project) bool { return p.NoPlan == nil }); r.Projects[first].Dir != p.Dir || r.Projects[first].Ecosystem != p.Ecosystem {
		return text
	}
	return text + " {details} What stacked means Independent: it stands on no other pull request, so you can merge it at any time." +
		" Stacked on pull request 2: its branch starts from the branch of pull request 2. So it shows only its own change, and you merge it after that one." +
		" After you merge the lower one, point the next one at the main branch, if your host did not do it." +
		" When you close the lower one, the next one must be built again without it, or closed too when it needs that one." +
		" One lockfile: all pull requests of a directory change it. After each merge, bring the next one up to date and run its tests again."
}

// namedBy finds the step that another one names by an ID: beside it, or among the common ones.
func namedBy(p plan.Project, s plan.Step, id string) plan.Step {
	found := where(p.Steps, func(o plan.Step) bool { return o.ID == id && o.Place == s.Place })
	return append(found, where(p.Steps, func(o plan.Step) bool { return o.ID == id && o.Place == plan.PlaceCommon })...)[0]
}

func sameStep(a, b plan.Step) bool { return a.ID == b.ID && a.Place == b.Place }

// reaches holds when a step needs another one, by whatever way.
func reaches(p plan.Project, from, to plan.Step) bool {
	all := []plan.Step{from}
	for i := 0; i < len(all); i++ {
		for _, id := range all[i].Needs {
			next := namedBy(p, all[i], id)
			if sameStep(next, to) {
				return true
			}
			if !slices.ContainsFunc(all, func(o plan.Step) bool { return sameStep(o, next) }) {
				all = append(all, next)
			}
		}
	}
	return false
}

// unknownOrder holds for two steps of one plan of which either names the other. A step stands on none of the other option.
func unknownOrder(a, b plan.Step) bool {
	return slices.Contains(a.OrderUnknown, b.ID) || slices.Contains(b.OrderUnknown, a.ID)
}

// unlike names packages for a sentence about others: the same name on both sides is another change of that package.
func unlike(what, who []string) []string {
	out := slices.Clone(what)
	for i, name := range out {
		if slices.Contains(who, name) {
			out[i] = "the other change of " + name
		}
	}
	return out
}

func unitCalled(p plan.Project, name string) plan.Unit {
	for id, text := range boxNames(p) {
		if insideText(text) == name {
			return unitAt(p, id)
		}
	}
	return plan.Unit{}
}

// becauseOf names the units without which another one, begun or not, has to be built again, the nearest first. When it needs
// one of them, it has to be closed too, and then only the one that was closed is named. It asks each unit on the way down. One
// that has to be closed counts as a closed one. One that was not made has no branch, so nothing stands on it.
func becauseOf(p plan.Project, state func(id string) string, u plan.Unit) (gone []string, closes bool) {
	if s := state(u.ID); s == plan.WorkClosed || s == plan.WorkNotMade || s == plan.WorkMerged {
		return nil, false
	}
	for at := u; at.Parent != ""; {
		at = unitAt(p, at.Parent)
		root, away := []string{at.ID}, state(at.ID) == plan.WorkClosed
		if because, closes := becauseOf(p, state, at); closes {
			root, away = because, true
		}
		if away && standsOnlyWith(p, u, at) {
			return root, true
		}
		if away {
			gone = append(gone, at.ID)
		}
	}
	return gone, false
}

// standsOnlyWith holds when a step of a unit waits for the new runtime of another one or names a step of it as a need.
func standsOnlyWith(p plan.Project, u, below plan.Unit) bool {
	for _, s := range unitSteps(p, u) {
		if below.Kind == plan.UnitRuntime && s.Runtime.State == plan.RuntimeNeeded && s.Runtime.Runtime == below.Runtime {
			return true
		}
		for _, id := range s.Needs {
			if slices.ContainsFunc(unitSteps(p, below), func(o plan.Step) bool { return sameStep(namedBy(p, s, id), o) }) {
				return true
			}
		}
	}
	return false
}

// fallWith gives the units that have to be closed too when one is closed.
func fallWith(p plan.Project, id string) []string {
	var out []string
	for _, u := range p.Units {
		if _, closes := becauseOf(p, func(at string) string { return map[bool]string{true: plan.WorkClosed}[at == id] }, u); closes {
			out = append(out, u.ID)
		}
	}
	return out
}

// reasonsOf says why each pull request of a step stands where it does.
func reasonsOf(p plan.Project, s *toldStep) []string {
	verbs := func(names []string) (string, string, string) {
		if len(names) == 1 {
			return names[0] + " is", "it needs", "it needs"
		}
		return fewNames(names) + " are", "they need", "they need"
	}
	var out, waiting, shared []string
	engine, free, onUpdates := "", 0, false
	for _, u := range s.units {
		below, own := unitAt(p, u.Parent), unitSteps(p, u)
		lower := unitSteps(p, below)
		if both := different(namesOf(where(own, func(s plan.Step) bool { return s.Line == plan.LineLeaves || s.Line == plan.LineNotStated }))); majorUnit(p, u) && len(both) > 1 {
			shared = append(shared, fewNames(both)+" are linked, so they share one pull request.")
		}
		pairs := func(holds func(a, b plan.Step) bool) (who, what []string) {
			for _, a := range own {
				for _, b := range lower {
					if holds(a, b) {
						who = append(who, a.Name)
					}
				}
			}
			for _, b := range lower {
				if len(where(own, func(a plan.Step) bool { return holds(a, b) })) > 0 {
					what = append(what, b.Name)
				}
			}
			return different(who), different(what)
		}
		needy := where(own, func(s plan.Step) bool { return s.Runtime.State == plan.RuntimeNeeded })
		who, what := pairs(func(a, b plan.Step) bool { return reaches(p, a, b) })
		mayWho, mayWhat := pairs(func(a, b plan.Step) bool { return unknownOrder(a, b) })
		those := func(names []string) string { return map[bool]string{true: "that one", false: "those"}[len(names) == 1] }
		base := fewNames(unlike(different(namesOf(lower)), different(namesOf(own))))
		if below.Kind == plan.UnitRuntime {
			r := runtimeOf(p, below.Runtime)
			base = map[bool]string{true: newText(r), false: "the " + titled(r.Name) + " upgrade"}[r.Change == plan.ChangeBuild]
		}
		switch {
		case below.Kind == plan.UnitRuntime && len(needy) > 0:
			engine, waiting = base, append(waiting, namesOf(needy)...)
		case len(who) > 0:
			begin, need, _ := verbs(who)
			out = append(out, begin+" stacked on "+fewNames(unlike(what, who))+", because "+need+" "+those(what)+".")
		case len(mayWho) > 0:
			begin, _, need := verbs(mayWho)
			out = append(out, begin+" stacked on "+fewNames(unlike(mayWhat, mayWho))+" as a precaution: Audit does not know whether "+need+" "+those(mayWhat)+".")
		case (inTrunk(p, below) || below.Kind == plan.UnitSteps && !majorUnit(p, below)) && !slices.ContainsFunc(s.units, func(o plan.Unit) bool { return o.ID == below.ID }):
			free++
			onUpdates = below.Kind == plan.UnitSteps
		default:
			begin, _, _ := verbs(different(namesOf(own)))
			out = append(out, begin+" stacked on "+base+" by choice of the plan, so that a later pull request can stand on "+map[bool]string{true: "both.", false: "all of them."}[len(different(namesOf(own))) == 1])
		}
	}
	if waiting = different(waiting); len(waiting) > 0 {
		begin, need, _ := verbs(waiting)
		out = append([]string{begin + " stacked on " + engine + ", because " + need + " the new version."}, out...)
	}
	switch {
	case free > 0 && len(out) > 0:
		out = append(out, map[bool]string{true: "The other one is", false: "The others are"}[free == 1]+" stacked on the "+map[bool]string{true: "updates", false: "tests"}[onUpdates]+" by choice of the plan.")
	case free > 0 && onUpdates:
		out = append(out, "Stacked by choice of the plan: "+map[bool]string{true: "it", false: "each"}[len(s.units) == 1]+" is tested together with the updates below it.")
	case free > 0:
		out = append(out, "Stacked by choice of the plan: the tests of the application come first.")
	}
	return append(shared, out...)
}

// closedAlone says what stands on the pull requests of a step, and which ones can be closed without another.
func closedAlone(p plan.Project, s *toldStep) []string {
	var out []string
	alone := 0
	for _, u := range s.units {
		var over []plan.Unit
		for _, step := range slices.Concat(pathOf(p)...) {
			for _, o := range step.units {
				if o.Parent == u.ID {
					over = append(over, o)
				}
			}
		}
		if len(over) == 0 {
			alone++
			continue
		}
		on := map[bool]string{true: "it", false: shortName(p, u.ID)}[len(s.units) == 1]
		out = append(out, upper(shortNames(p, over))+map[bool]string{true: " is", false: " are"}[len(over) == 1]+" stacked on "+on+".")
	}
	if alone > 0 {
		on := map[bool]string{true: map[bool]string{true: "it", false: "them"}[alone == 1], false: map[bool]string{true: "the other one", false: "the others"}[alone == 1]}[len(out) == 0]
		out = append(out, "Nothing is stacked on "+on+", so you can close "+map[bool]string{true: "it", false: "each one"}[alone == 1]+" alone.")
	}
	return out
}

// notesOf says how much a step fixes, on what it stands and why, and what stands on it.
func notesOf(p plan.Project, s *toldStep, looked string) []string {
	var out []string
	if fixesAddUp(p) && len(s.units[0].Steps) > 0 && !leftOutLater(p, s.place()) {
		n, _ := creditOf(unitSteps(p, s.units...))
		out = append(out, map[bool]string{true: "Audit credits it with no fix.", false: upper(shareText(p, s.place(), n)) + "."}[n == 0])
	}
	switch u := s.units[0]; {
	case s.kind() == plan.UnitRuntime:
		if due := dueOf(p, runtimeOf(p, u.Runtime)); due != "" {
			n := 0
			if end := due[strings.LastIndex(due, " ")+1:]; strings.Contains(due, " ends on ") {
				n = monthsUntil(looked, end)
			}
			out = append(out, upper(due)+when(n > 0, ", in "+many(n, "month", "months"))+".")
		} else if p.Beside != nil && !carries(p, u.ID) {
			for _, line := range p.Beside.Support {
				if line.Runtime != nil && *line.Runtime == u.Runtime && line.Today != nil && line.Today.End != nil {
					ends := map[bool]string{true: "ended", false: "ends"}[line.Today.Status == plan.StatusEOL]
					out = append(out, "Support of "+titled(line.Name)+" "+line.Today.Line+" "+ends+" on "+*line.Today.End+".")
				}
			}
		}
		out = append(append(out, "It comes early, so problems with the new version show first."), closedAlone(p, s)...)
	case s.kind() == plan.UnitForced || majorUnit(p, u):
		out = append(append(out, reasonsOf(p, s)...), closedAlone(p, s)...)
	case u.Parent != "" && !inTrunk(p, u) && !inTrunk(p, unitAt(p, u.Parent)):
		out = append(out, reasonsOf(p, s)...)
	}
	if leftOutLater(p, s.place()) {
		out = append(out, onlyInA)
	}
	return out
}

// dueOf says until when the line of today is supported, where that is why the runtime changes.
func dueOf(p plan.Project, r plan.Runtime) string {
	if p.Beside == nil || r.Change == plan.ChangeBuild || !slices.Contains([]string{plan.UpgradeEnded, plan.UpgradeWithinLimit}, r.Upgrade) {
		return ""
	}
	for _, line := range p.Beside.Support {
		if line.Runtime != nil && *line.Runtime == r.ID && line.Today != nil && line.Today.End != nil {
			return "support of " + titled(line.Name) + " " + line.Today.Line + map[bool]string{true: " ended", false: " ends"}[line.Today.Status == plan.StatusEOL] + " on " + *line.Today.End
		}
	}
	return ""
}

// onlyAllowed says that nobody knows the version which a raise replaces, only the lowest that the project allows.
func onlyAllowed(p plan.Project, r plan.Runtime) bool {
	return r.Change != plan.ChangeBuild && p.Beside != nil && slices.ContainsFunc(p.Beside.Support, func(s plan.Support) bool { return s.LowerBound && deref(s.Runtime, "") == r.ID })
}

// allowedOf begins the reason of such a raise.
func allowedOf(p plan.Project, r plan.Runtime) string {
	for _, s := range p.Beside.Support {
		if onlyAllowed(p, r) && deref(s.Runtime, "") == r.ID {
			return "the project allows " + titled(s.Name) + " " + s.Today.Line + ", and "
		}
	}
	return ""
}

// monthsUntil walks from the day on which Audit looked, month by month, as long as the end is not passed.
func monthsUntil(looked, end string) int {
	at, err := time.Parse(time.RFC3339, looked)
	if len(end) == len("2006-01") {
		end += "-01"
	}
	if err != nil {
		return 0
	}
	at = at.UTC()
	for n := 1; ; n++ {
		first := time.Date(at.Year(), at.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
		day := first.AddDate(0, 0, at.Day()-1)
		if day.Month() != first.Month() { // a shorter month
			day = first.AddDate(0, 1, -1)
		}
		if day.Format(time.DateOnly) > end {
			return n - 1
		}
	}
}

// tradeOf gives the three sentences of a decision.
func tradeOf(p plan.Project, s *toldStep) (trade, merge, closed string) {
	steps := unitSteps(p, s.units...)
	if s.kind() == plan.UnitForced {
		trade, closed = "Whether a library accepts the fixed version is not known. We force it and test it. No pull request if the tests fail.", "it stays open."
		if len(where(steps, func(s plan.Step) bool { return s.Forced == plan.ForcedYes })) > 0 {
			trade = "Another library asks for the old version. We force the fixed one and test it. No pull request if the tests fail."
		}
		var own []string
		for _, s := range steps {
			for _, m := range s.Moves {
				if !m.Own {
					continue
				}
				own = append(own, flat(m.Name+" "+m.From)+" to "+cmp.Or(m.To, "a version that is not known")+when(m.Line == plan.LineLeaves, ", across a version line"))
			}
		}
		trade += when(len(own) > 0, " This also upgrades your own dependency: "+andText(own)+".")
		merge = "the forced version is in place, and the tests passed."
		none, open := 0, 0
		for _, s := range steps {
			unsure := slices.ContainsFunc(s.Open, func(o plan.Open) bool { return o.Reason == plan.ReasonClearsUnconfirmed })
			if n := s.Clears.Value; n != nil && *n == 0 {
				none++
			} else if n == nil || unsure {
				open++
			}
		}
		switch len(steps) {
		case none:
			closed = "no fix is missing."
		case open:
			merge, closed = merge+" A new audit shows whether it is fixed.", "the old version stays."
		default:
			if none+open > 0 {
				merge, closed = merge+" A new audit shows which ones are fixed.", "the old version stays."
			} else {
				merge = "fixed, and the tests passed."
			}
		}
		upper, below, elsewhere := carriedOn(p, s)
		for i := range upper {
			if u, on := unitCalled(p, upper[i]), unitCalled(p, below[i]); slices.Contains(fallWith(p, on.ID), u.ID) {
				closed += " With " + below[i] + ", close " + upper[i] + " too."
			} else {
				closed += " Without " + below[i] + ", build " + upper[i] + " again."
			}
		}
		if missing := missingShare(p, steps); missing != "" && len(steps) > 1 && len(elsewhere) == 0 && !leftOutLater(p, s.place()) {
			closed += " All of them closed: " + missing
		}
		return trade, merge, closed
	}
	r := runtimeOf(p, s.units[0].Runtime)
	name, end, ended := titled(r.Name), "", ""
	if p.Beside != nil {
		for _, one := range p.Beside.Support {
			if one.Runtime == nil || *one.Runtime != r.ID {
				continue
			}
			if one.Suggested != nil && one.Suggested.Line == r.TargetLine && r.TargetLine != "" {
				end = deref(one.Suggested.End, "")
			}
			if one.Today != nil && one.Today.Line == r.Line {
				ended = deref(one.Today.End, "")
			}
		}
	}
	trade = "Your builds and servers then run on " + newText(r) + ". All tests of the application run on it first. No merge if they fail."
	merge = "the application runs on " + newText(r) + "."
	if end != "" {
		merge = newText(r) + " gets security fixes until " + end + "."
		if r.Newest != nil {
			merge += " " + titled(r.Name) + " " + r.Newest.Line + " gets them until " + r.Newest.End + "."
		}
	}
	switch {
	case r.Change == plan.ChangeBuild:
		closed = "you stay on the " + name + " build of today."
	case r.Line == "" || onlyAllowed(p, r):
		closed = "you stay on the " + name + " version of today."
	default:
		closed = "you stay on " + name + " " + r.Line + when(ended != "", ", without security fixes after "+ended) + "."
	}
	fall := fallWith(p, s.units[0].ID)
	above := where(waitingFor(p, s.units[0].ID), func(o plan.Step) bool {
		return slices.ContainsFunc(p.Units, func(u plan.Unit) bool {
			return slices.Contains(fall, u.ID) && u.Place == o.Place && slices.Contains(u.Steps, o.ID)
		})
	})
	if len(above) == 0 {
		if p.Beside != nil && p.Beside.JudgedOn != nil {
			if on := p.Beside.JudgedOn; on.Name == r.Name && on.Line != nil && on.IsToday != plan.IsTodayYes {
				closed += " Audit worked the counts of this part out for " + titled(on.Name) + " " + *on.Line +
					when(on.IsToday == plan.IsTodayNotKnown, " and does not know the version of today") + ", so they can differ."
			}
		}
		return trade, merge, closed
	}
	needy := different(namesOf(where(above, func(s plan.Step) bool { return s.Runtime.State == plan.RuntimeNeeded })))
	closed += " Close " + shortNames(p, slices.DeleteFunc(over(p, s.units[0].ID), func(u plan.Unit) bool { return !slices.Contains(fall, u.ID) })) + " too: " + fewNames(needy) + map[bool]string{true: " needs", false: " need"}[len(needy) == 1] + " the new version."
	if missing := missingShare(p, above); missing != "" {
		closed += " " + upper(missing)
	}
	left := len(over(p, s.units[0].ID)) - len(fall) // those above it, also through others, that are not closed with it
	if left > 0 {
		closed += " What is stacked on a closed one must be built again without it, before you merge it."
	}
	return trade, merge, closed
}

// boxText says which tests run on a pull request and what it changes.
func boxText(p plan.Project, u plan.Unit) (tests, body string) {
	steps := unitSteps(p, u)
	switch u.Kind {
	case plan.UnitTests:
		return "tests of the application", "Makes the tests of the application work, before anything changes."
	case plan.UnitRuntime:
		return "new tests if code changes", raiseText(runtimeOf(p, u.Runtime))
	case plan.UnitForced:
		body = arrows(steps[0])
		if body == "" {
			body = " " + strings.Join(editsText(steps[0]), " ")
		}
		return "new tests", steps[0].Name + body + when(steps[0].Forced == plan.ForcedNotKnown, " Whether a library accepts it is not known.")
	}
	tests = "existing tests"
	unread := func(m plan.Move) bool { return m.Line == plan.LineNotStated }
	if len(where(steps, func(s plan.Step) bool {
		return s.Line != plan.LineInside && s.Line != plan.LineNoValue || slices.ContainsFunc(s.Moves, unread)
	})) > 0 {
		tests = "new tests if code changes"
	}
	if len(steps) > 30 {
		return tests, "{details} All " + many(len(steps), "step", "steps") + " " + strings.Join(namesOf(steps), " ")
	}
	body = strings.Join(namesOf(steps), ", ")
	if u.Kind == plan.UnitSteps && len(steps) == 1 { // one step alone has room for its versions
		body += arrows(steps[0])
	}
	return tests, body
}

// arrows shows how a step moves the package that it is named after.
func arrows(s plan.Step) (text string) {
	for _, m := range s.Moves {
		if m.Name == s.Name && m.From != "" && m.To != "" {
			text += " " + m.From + " → " + m.To
		}
	}
	return text
}

// ---- what stays open ----

// openPartText lists what stays open: at one end, or what is open at both and at each one alone.
func openPartText(r plan.Record, p plan.Project, id string) string {
	title := map[bool]string{true: "What the whole plan leaves open", false: "What stays open"}[len(p.Ends) == 1]
	text := headText("h3", id+"-open", title)
	open := func(e plan.End) bool {
		return e.Cleared.Value == nil || p.Affected.Value == nil || *e.Cleared.Value != *p.Affected.Value
	}
	list := byParts(p, p.Steps, func(begin string, _ plan.Part, steps []plan.Step) string {
		_, said := doubtTold(steps)
		return when(said != "", begin+strings.TrimSpace(said))
	})
	text += list
	if !slices.ContainsFunc(p.Ends, open) {
		merged := map[bool]string{true: "every pull request of the option that you choose", false: "every planned pull request"}[p.Shape == plan.ShapeFork]
		text += when(list != "", " ") + "Nothing " + when(list != "", "else ") + "of what Audit found, when " + merged + " is merged and holds. Run Audit again after the work to confirm."
	}
	if p.Beside == nil {
		if slices.ContainsFunc(p.Ends, open) {
			text += when(list != "", " ") + "Which packages stay open, and why: " + lowerNo(missingText(p))
		}
		return text + judgedText(p)
	}
	if looks := cutLooks(p); len(looks) > 0 {
		text += " The counts have all that Audit found, but the list does not: a package that stays open can be missing by name, or without its advisories." + lookText(strings.Join(looks, "; "))
	}
	text += waitText(p)
	table := func(caption string, fits func(plan.StaysOpen) bool) {
		var rows [][]string
		for _, severity := range []string{"critical", "high", "moderate", "low", "unknown"} { // the worst first
			for _, e := range p.Beside.StaysOpen {
				if e.Severity == severity && fits(e) {
					rows = append(rows, openRow(p, e))
				}
			}
		}
		if len(rows) > 0 {
			text += regionText(cmp.Or(caption, title), r, p) + "{wide} " + when(caption != "", "{caption} "+caption) +
				tableText([]string{"Package", "Severity", "Why", "What could be done"}, rows...)
		}
	}
	if len(p.Ends) == 1 {
		table("", func(plan.StaysOpen) bool { return true })
		return text + judgedText(p)
	}
	table("Open after "+endName(p, plan.PlaceOptionA)+" and after "+endName(p, plan.PlaceOptionB), func(e plan.StaysOpen) bool { return len(e.OpenAt) == 2 })
	for _, end := range p.Ends {
		table("Open only after "+endName(p, end.Place), func(e plan.StaysOpen) bool { return slices.Equal(e.OpenAt, []string{end.Place}) })
	}
	return text + judgedText(p)
}

// cutLooks says where to look for what the list of what stays open lacks.
func cutLooks(p plan.Project) []string {
	var looks []string
	for _, o := range p.Open {
		if o.About == "beside.stays_open" && !slices.Contains(looks, o.Look) {
			looks = append(looks, o.Look)
		}
	}
	return looks
}

// waitText names what is listed as open although a step of the plan moves it: Audit judged on the runtime of today, or on
// the lowest allowed one, and that step waits for the new one.
func waitText(p plan.Project) string {
	on := p.Beside.JudgedOn
	if on == nil || on.Line == nil {
		return ""
	}
	judged := ", the version of today."
	if on.IsToday != plan.IsTodayYes {
		judged = ", the lowest version that the project allows."
		if !slices.ContainsFunc(p.Beside.Support, func(s plan.Support) bool { return s.LowerBound && s.Name == on.Name && s.Today.Line == *on.Line }) {
			return ""
		}
	}
	waits := where(p.Steps, func(s plan.Step) bool {
		return s.Runtime.State == plan.RuntimeNeeded && runtimeOf(p, s.Runtime.Runtime).Name == on.Name
	})
	said := byParts(p, waits, func(begin string, part plan.Part, steps []plan.Step) string {
		var moved []string
		for _, e := range p.Beside.StaysOpen {
			for _, o := range e.Packages {
				name := o.Name + " " + o.Version
				for _, s := range steps {
					for _, m := range s.Moves {
						if m.Name+" "+m.From == name && !slices.Contains(moved, name) && (part.Place == plan.PlaceCommon || slices.Contains(e.OpenAt, part.Place)) {
							moved = append(moved, name)
						}
					}
				}
			}
		}
		if len(moved) == 0 {
			return ""
		}
		return begin + "For these the plan also has a step that waits for the change of " + titled(on.Name) + ": " + listText(moved, "package", "packages")
	})
	if said == "" {
		return ""
	}
	return " What stays open was worked out for " + titled(on.Name) + " " + *on.Line + judged + said
}

// judgedText says for which runtime the numbers hold, when that is not known to be the one of today.
func judgedText(p plan.Project) string {
	if p.Beside == nil || p.Beside.JudgedOn == nil {
		return ""
	}
	on := p.Beside.JudgedOn
	look := lookText("remediation.json, the runtime of " + map[bool]string{true: "the project at the top of the repository (.)", false: "project " + p.Dir}[p.Dir == "."])
	begin := " {sub} Audit worked these numbers out for " + titled(on.Name)
	switch {
	case on.Line == nil:
		return begin + ", on a line that is not known: Audit saved no version for it." + look
	case on.IsToday == plan.IsTodayNo:
		return begin + " " + *on.Line + ", and not for the version that the project states today."
	case on.IsToday == plan.IsTodayNotKnown:
		return begin + " " + *on.Line + ". Which version the project uses today is not known." + look
	}
	return ""
}

// whySaid has the reasons that the page says in its own sentence.
var whySaid = map[string]string{
	"no_clearing_release":            "The package has no release with a fix.",
	"no_clearing_release_deprecated": "The package has no release with a fix, and it is no longer maintained.",
	"higher_step_available":          "The planned version still brings it in. A higher version would not.",
	"selected_again":                 "A planned upgrade installs it again.",
	"requires_resolution":            "Which version the package manager then installs is not known.",
	"conflicting_dependency":         "Another installed package does not accept the fixed version.",
	"runtime_unbound":                "Whether the runtime of the project is enough for the fixed version is not known.",
	"peer_context_unbound":           "Whether the packages beside it accept the fixed version is not known.",
	"child_routes_unverified":        "What the fixed version brings in was not verified.",
}

// whyText says why something stays open. What Audit wrote is there too when it names more than the reason.
func whyText(reason plan.Note, effect string) string {
	own, known := whySaid[reason.Code]
	if !known {
		return cmp.Or(reason.Text, "Not known.") + effect
	}
	return own + effect + when(strings.Contains(reason.Text, ": "), " {details} Audit's own words "+reason.Text)
}

func openRow(p plan.Project, e plan.StaysOpen) []string {
	var packages, advisories []string
	for _, o := range e.Packages {
		packages = append(packages, o.Name+" "+o.Version+when(o.Count > 1, ", "+unitText(p, o.Count)))
	}
	for _, a := range e.Advisories {
		advisories = append(advisories, linkText(a.ID, a.URL))
	}
	name, title := listText(packages, "package", "packages"), many(len(advisories), "advisory", "advisories")
	if e.PackagesMore > 0 {
		name += fmt.Sprintf(" and %d more, which the saved list left out", e.PackagesMore)
	}
	if e.AdvisoriesMore > 0 {
		title += fmt.Sprintf(", and %d more, which the saved list left out", e.AdvisoriesMore)
	}
	way := "No known step. Left for a follow-up."
	if e.Way.Action != "none" {
		way = e.Way.Text
	}
	return []string{flat(name), "{tag sev-" + e.Severity + "} " + upper(e.Severity) + " " + flat("{details} "+title+" "+strings.Join(advisories, " ")), whyText(e.Reason, effectText(e.Release)), way}
}

// effectText says what the best release would change, when the record has it.
func effectText(r *plan.ReleaseEffect) string {
	if r == nil {
		return ""
	}
	if len(r.NamedBy) > 0 {
		return " a release that advisories name is retold in its own test"
	}
	if r.Removes == r.Of && r.Of > 1 {
		return fmt.Sprintf(" %s would remove all %d advisories of today's version.", r.Version, r.Of)
	} else if r.Removes == r.Of {
		return " " + r.Version + " would remove the advisory of today's version."
	}
	return fmt.Sprintf(" %s would remove %d of %s.", r.Version, r.Removes, many(r.Of, "advisory", "advisories"))
}

// ---- the table of pull requests ----

func requestsText(r plan.Record, p plan.Project) string {
	names := boxNames(p)
	var rows [][]string
	for _, steps := range pathOf(p) {
		for _, s := range steps {
			for _, u := range s.units {
				rows = append(rows, requestRow(p, s, u, names))
			}
		}
	}
	return " {details} Every pull request, with its version changes and commands {sub} Every number here counts " + unitsText(p) +
		" that Audit found, where it names nothing else." + regionText("Each pull request", r, p) + "{wide}" +
		tableText([]string{"{w20} Pull request", "What it changes", "{w20} What it fixes", "{w12} Size"}, rows...)
}

func requestRow(p plan.Project, s *toldStep, u plan.Unit, names map[string]string) []string {
	steps := unitSteps(p, u)
	what := map[bool]string{true: "forced version", false: "step"}[u.Kind == plan.UnitForced]
	title, on := titleText(p, s), "On the code of today"
	if u.Kind == plan.UnitForced {
		title = "Forced version of " + steps[0].Name
	} else if len(s.units) > 1 {
		title = kindsText(steps)
		if len(where(steps, onLine(plan.LineLeaves))) == len(steps) {
			title = "Major upgrade of " + andText(different(namesOf(steps)))
		}
	}
	if u.Parent != "" {
		on = "On " + insideText(names[u.Parent])
	}
	tag := map[string]string{plan.PlaceOptionA: " a", plan.PlaceOptionB: " b"}[u.Place]
	first := "{tag" + tag + "} " + names[u.ID] + " " + title + " {sub} " + on + when(leftOutLater(p, u.Place), " "+onlyInA)
	switch u.Kind {
	case plan.UnitTests:
		return []string{first, "Working tests for the application, so that a later pull request can fail them. Audit did not look for tests.", "Nothing by itself.", "Not known until they are written."}
	case plan.UnitRuntime:
		waits := " No step is known to need it."
		if carries(p, u.ID) {
			waits = byParts(p, waitingFor(p, u.ID), func(begin string, _ plan.Part, steps []plan.Step) string {
				return begin + many(len(steps), "step waits", "steps wait") + " for it: " + namesText(steps)
			})
		}
		return []string{first, flat(changeText(p, runtimeOf(p, u.Runtime)) + waits), "Nothing by itself.", "Not known at this stage."}
	}
	text := "{details} " + when(len(steps) <= 3, "{open} ") + many(len(steps), what, what+"s") + " {ol} {steps}"
	for _, step := range steps {
		text += " {step} " + stepText(p, step)
	}
	return []string{first, flat(text + openLines(steps, what)), creditText(p, u, steps, what), filesText(steps)}
}

// creditText adds the credits of a pull request, when no count was judged for all of its place.
func creditText(p plan.Project, u plan.Unit, steps []plan.Step, what string) string {
	part := partOf(p, u.Place)
	judged := map[bool]plan.Count{true: part.ForcedClears, false: part.Clears}[u.Kind == plan.UnitForced]
	alone := len(steps) == len(where(p.Steps, func(s plan.Step) bool { return s.Place == u.Place && forcedStep(s) == (u.Kind == plan.UnitForced) }))
	if alone && judged.Value != nil && judged.Basis == plan.BasisEvaluated {
		return unitText(p, *judged.Value) + " fixed, judged with all steps of the plan in place."
	}
	if alone && judged.Open != nil {
		return flat(openText(*judged.Open))
	}
	for _, s := range steps {
		if s.Clears.Value == nil {
			return flat(openText(*s.Clears.Open))
		}
	}
	sum, _ := creditOf(steps)
	return fmt.Sprintf("Audit credits %s with %s, in Audit's own order.", map[bool]string{true: "this " + what, false: "these " + what + "s"}[len(steps) == 1], unitText(p, sum))
}

func filesText(steps []plan.Step) string {
	var files []string
	for _, s := range steps {
		for _, e := range s.Edits {
			if e.File != "" && !slices.Contains(files, e.File) {
				files = append(files, e.File)
			}
		}
	}
	if len(files) == 0 {
		return "Not known at this stage."
	}
	return "At least " + many(len(files), "file", "files") + ". The rest is not known at this stage."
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
				field := cmp.Or(aboutSaid[o.About], o.About)
				if o.Reason == reason && !slices.Contains(fields, field) {
					fields = append(fields, field)
				}
				if o.Reason == reason && !slices.Contains(looks, o.Look) {
					looks = append(looks, o.Look)
				}
			}
			text := openSaid[reason] + " This concerns " + andText(fields) + "."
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

// stepText is everything that the page says of one step, in its order.
func stepText(p plan.Project, s plan.Step) string {
	out := []string{s.Name + when(s.Line == plan.LineLeaves, " {tag b} leaves its line"), "{sub} (" + s.Source + ")"}
	out = append(out, editsText(s)...)
	switch {
	case s.Clears.Value == nil:
		out = append(out, openText(*s.Clears.Open))
	case s.Clears.Basis == plan.BasisEvaluated:
		out = append(out, unitText(p, *s.Clears.Value)+" fixed, judged with all steps of the plan in place.")
	default:
		out = append(out, "Audit credits it with "+unitText(p, *s.Clears.Value)+", in Audit's own order.")
	}
	if s.Clears.Value != nil && s.Forced != plan.ForcedNo && slices.ContainsFunc(s.Open, func(o plan.Open) bool { return o.Reason == plan.ReasonClearsUnconfirmed }) {
		out = append(out, "This holds only when no old copy is left after the install: the package manager can leave one and report success. "+
			"The check at the end of the commands, where there is one, lists every copy at a version that Audit does not know to be good. "+
			"Such a copy can also be a newer one that no advisory names. "+
			"Remove the entry of a listed copy from the lockfile, run the install again and repeat the check. "+
			"A copy that is still there counts as open until the next audit.")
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
		out = append(out, "Needs the change of "+titled(runtimeOf(p, s.Runtime.Runtime).Name)+" first.")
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
		moves = append(moves, flat(m.Name+" "+m.From)+" to "+cmp.Or(m.To, "a version that is not known")+when(m.Line == plan.LineLeaves, ", across a version line"))
	}
	if len(moves) > 0 {
		out = append(out, "Moves: "+listText(moves, "package", "packages"))
	} else if i := slices.IndexFunc(s.Open, func(o plan.Open) bool { return o.About == "moves" }); i >= 0 {
		out = append(out, "What it moves: "+lowerNo(openSaid[s.Open[i].Reason])+lookText(s.Open[i].Look))
	}
	if len(s.Commands) > 0 {
		out = append(out, "As Audit prints it: "+strings.Join(s.Commands, " "))
	}
	return strings.Join(out, " ")
}

// editsText tells what a step writes, and how often when it writes the same several times.
func editsText(s plan.Step) []string {
	var out []string
	times := map[string]int{}
	for _, e := range s.Edits {
		text := editSaid(e)
		if times[text]++; times[text] == 1 {
			out = append(out, text)
		}
	}
	for i, text := range out {
		out[i] += when(times[text] > 1, fmt.Sprintf(" (%d entries)", times[text]))
	}
	return out
}

// writesText is what an edit writes: the text in the file, the release that it names, or both.
func writesText(e plan.Edit) string {
	switch {
	case e.After == "" && e.Target == "":
		return "a release that is not known"
	case e.After == "":
		return "release " + e.Target + "; the package manager writes the text"
	}
	return e.After + when(e.Target != "" && e.Target != e.After, " (release "+e.Target+")")
}

func editSaid(e plan.Edit) string {
	value, file := e.Value, cmp.Or(e.File, "a file that is not known")
	if e.Forces {
		value = "the entry that forces " + e.Value
	}
	switch {
	case e.Removes:
		return "Removes " + value + when(e.Before != "", " (today "+e.Before+")") + " from " + file
	case e.Absent:
		return "Adds " + value + " to " + file + ": " + writesText(e)
	}
	return strings.Replace(value, "the entry", "The entry", 1) + " in " + file + ": " + when(e.Before != "", e.Before+" ") + "to " + writesText(e)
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

// changeText is what the page says of a planned change of a runtime.
func changeText(p plan.Project, r plan.Runtime) string {
	text, supported := "", false
	if r.Change == plan.ChangeBuild {
		text = "Change the build, keep the line" + when(r.Line != "", ": line "+r.Line+" of "+titled(r.Name)+", "+statusSaid[r.LineStatus]) + "."
	}
	if p.Beside != nil {
		for _, s := range p.Beside.Support {
			if s.Runtime != nil && *s.Runtime == r.ID {
				supported = true
				text += " " + supportedText(s, r.Change == plan.ChangeRaise)
			}
		}
	}
	if !supported && r.Change == plan.ChangeRaise {
		text += when(r.Line != "", " Today: "+r.Line+", "+statusSaid[r.LineStatus]+".") + " The end of its support: "
		if p.Beside != nil {
			text += "not known."
		} else {
			text += lowerNo(missingText(p))
		}
	}
	text += when(r.Publisher != "", " Its build today is from "+r.Publisher+", "+statusSaid[r.PublisherStatus]+".") + when(r.TargetPublisher != "", " The new build is from "+r.TargetPublisher+".")
	for _, o := range r.Open {
		text += " " + openText(o)
	}
	return flat(text)
}

// supportedText is what the page says of the support of a runtime.
func supportedText(s plan.Support, raised bool) string {
	line := func(name string, l *plan.SupportLine) string {
		if l == nil {
			return ""
		}
		return " " + name + ": " + l.Line + ", " + statusSaid[l.Status] + " (end of support: " + deref(l.End, "not known") + ")."
	}
	text := line(map[bool]string{true: "Lowest allowed", false: "Today"}[s.LowerBound], s.Today)
	switch at := s.Suggested; {
	case raised:
		text += line("Suggested", at)
	case at != nil && (s.Today == nil || s.Today.Line != at.Line):
		// Nothing is suggested where no upgrade is planned.
		label := "Line for later"
		if at.Status == plan.StatusSupported {
			label = map[bool]string{true: "Line", false: "Next line"}[s.Today == nil] + " with enough support"
		}
		text += " " + label + ": " + at.Line + when(at.End != nil, " (until "+deref(at.End, "")+")") + "."
	}
	same := func(l *plan.SupportLine) bool { return l != nil && s.Fallback != nil && l.Line == s.Fallback.Line }
	if !same(s.Today) && !same(s.Suggested) {
		text += line("Another supported line", s.Fallback)
	}
	if s.Today == nil && s.Runtime == nil {
		text += " Which line of " + titled(s.Name) + " the project uses today is not in the saved data."
	}
	if n := len(s.DeclaredIn); n > 0 {
		text += " " + many(n, "file names", "files name") + " " + titled(s.Name) + ": " + listText(s.DeclaredIn, "file", "files")
	}
	return flat(text + " " + strings.Join(sourceOf(s), " ") + othersOf(s))
}

// sourceOf says from what the version of today comes, or what each file names instead.
func sourceOf(s plan.Support) []string {
	var out []string
	by := s.StatedBy
	if s.LowerBound {
		version, file := s.Today.Line, "the project"
		if by != nil {
			version, file = cmp.Or(by.Version, version), cmp.Or(by.File, file)
		}
		out = append(out, titled(s.Name)+" "+version+" is the lowest version that "+file+" allows. Which one runs is not known.")
	}
	if len(s.VersionFiles) > 0 {
		out = append(out, "These files name different versions, and Audit takes none of them: "+andText(namedIn(s.VersionFiles))+".")
	}
	for _, one := range s.NotUsable {
		out = append(out, one.File+" names "+one.Text+", which is no exact version line.")
	}
	if by != nil && !s.LowerBound {
		out = append(out, titled(s.Name)+" "+cmp.Or(by.Version, s.Today.Line)+", from "+cmp.Or(by.File, "a measured release")+".")
	}
	return out
}

// namedIn says once what each file names.
func namedIn(files []plan.InFile) []string {
	var out []string
	for _, one := range files {
		text := one.Text + " in " + one.File
		if one.File == "" {
			text = one.Text + " (measured)"
		}
		if !slices.Contains(out, text) {
			out = append(out, text)
		}
	}
	return out
}

// othersOf lists once what else names a version.
func othersOf(s plan.Support) string {
	if s.StatedBy == nil || len(s.StatedBy.Others) == 0 {
		return ""
	}
	out := namedIn(s.StatedBy.Others)
	list := andText(out)
	if n := s.StatedBy.OthersMore; n > 0 {
		list = strings.Join(out, ", ") + fmt.Sprintf(" and %d more", n)
	}
	return " Not used, and different: " + list + "."
}

// TestACardLeadsToItsDecision reads only the page: "Decision required" on a card leads to the first step of its own
// part that asks, and there the trade stands with both answers.
func TestACardLeadsToItsDecision(t *testing.T) {
	linkForm := regexp.MustCompile(`Decision required \[→ #([^\]]+)\]`)
	askForm := regexp.MustCompile(`\{(?:phase [ab]|#p\d+-decision-\d+)\}`)
	seen := 0
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		page := told(doc)
		path := between(page, "{#"+id+"-path}", "{#"+id+"-open}")
		for i, card := range strings.Split(between(page, "{#"+id+"}", "{#"+id+"-path}"), "{card ")[1:] {
			link := linkForm.FindStringSubmatch(card)
			if link == nil {
				continue
			}
			first, part := "", "" // a fork begins with steps of both options
			for _, mark := range askForm.FindAllString(path, -1) {
				if strings.HasPrefix(mark, "{phase") {
					part = mark
				} else if first == "" && (part == "" || part == []string{"{phase a}", "{phase b}"}[i]) {
					first = mark
				}
			}
			if seen++; first != "{#"+link[1]+"}" {
				t.Errorf("card %d leads to %s, and its first decision is %s", i+1, link[1], first)
			}
			has(t, link[1], between(path, first, "{requests}"), "Merge or close? ", " Merge: ", " Close without merging: ")
		}
	})
	if seen < 100 {
		t.Errorf("only %d cards ask for a decision", seen)
	}
}

// between gives what stands after one text and before the next other one.
func between(text, from, to string) string {
	_, text, found := strings.Cut(text, from)
	if !found {
		return ""
	}
	text, _, _ = strings.Cut(text, to)
	return text
}
