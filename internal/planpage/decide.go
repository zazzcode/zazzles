package planpage

import (
	"cmp"
	"fmt"
	"slices"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// openingView is what the owner decides from: what the plan is, what each phase or option fixes and
// costs, and what is recommended.
type openingView struct {
	Lead      words2
	BarsName  string
	Bars      []*barView // one, or one for each option
	One       bool       // a single card
	Cards     []card
	Recommend recommendView
}

// words2 is a statement whose first words stand out.
type words2 struct{ Strong, Text string }

// card is one part of the plan. Fixes is only the number, and Under what that number takes for granted.
type card struct {
	Class, Title, Fixes, Under string
	Rows                       []cardRow
}

// cardRow is one line of a card. With a URL its label leads to a decision.
type cardRow struct {
	Label, URL string
	words2
}

type recommendView struct {
	words2
	Trade string
	Rule  string
}

// phases says whether the plan is one plan in two phases: a major upgrade with something to merge below it.
func (p *project) phases() bool {
	major := func(s plan.Step) bool { return s.Place == plan.PlaceOptionB }
	return p.Shape != plan.ShapeFork && slices.ContainsFunc(p.Steps, func(s plan.Step) bool { return major(s) && !isForced(s) }) &&
		slices.ContainsFunc(p.Steps, func(s plan.Step) bool { return !major(s) })
}

// columns are the places that the page shows together, in its order.
func (p *project) columns() [][]string {
	switch {
	case p.Shape == plan.ShapeFork:
		return [][]string{{plan.PlaceCommon}, {plan.PlaceOptionA}, {plan.PlaceOptionB}}
	case p.phases():
		return [][]string{{plan.PlaceCommon, plan.PlaceOptionA}, {plan.PlaceOptionB}}
	}
	return [][]string{{plan.PlaceCommon, plan.PlaceOptionA, plan.PlaceOptionB}}
}

// major says whether a plan without phases is a major upgrade as a whole.
func (p *project) major() bool {
	return p.Shape == plan.ShapeMigrationAlone && !p.phases() && leavesLine(p.Steps)
}

// leavesLine says whether a step that is not forced goes to a new major version.
func leavesLine(steps []plan.Step) bool {
	return slices.ContainsFunc(steps, func(s plan.Step) bool { return !isForced(s) && s.Line == plan.LineLeaves })
}

// heading names a phase or an option, and what its own steps are.
func (p *project) heading(place string, own ...string) string {
	what, steps := ownUpdates, p.stepsIn(own...)
	switch {
	case leavesLine(steps):
		what = ownMajor
	case slices.ContainsFunc(steps, func(s plan.Step) bool { return !isForced(s) && s.Line == plan.LineNotStated }):
		what = ownUpgrades
	case slices.ContainsFunc(steps, func(s plan.Step) bool { return s.Line == plan.LineLeaves || s.Line == plan.LineNotStated }):
		what = ownForced
	}
	return fmt.Sprintf(partHeading, p.stopName(place), what)
}

func (p *project) stepsIn(places ...string) []plan.Step {
	return slices.DeleteFunc(slices.Clone(p.Steps), func(s plan.Step) bool { return !slices.Contains(places, s.Place) })
}

func (p *project) groupsIn(places ...string) []*group {
	return slices.DeleteFunc(slices.Clone(p.groups), func(g *group) bool { return !slices.Contains(places, g.first().Place) })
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

// ---- counts ----

// creditOf adds the credits of the steps in some places, nil when one is not known.
func (p *project) creditOf(places ...string) *int { return added(p.stepsIn(places...)).Value }

// creditsHold says whether the credits of the steps add up to the count at every end. Only then can a
// credit stand for what a step or a phase fixes.
func (p *project) creditsHold() bool {
	return !slices.ContainsFunc(p.Ends, func(e plan.End) bool {
		sum := p.creditOf(plan.PlaceCommon, e.Place)
		return sum == nil || e.Cleared.Value == nil || *e.Cleared.Value != *sum
	})
}

// firstPhase is what Phase 1 fixes. Without an end of its own it is a share: Audit counted it with the whole plan
// in place, so it says how many of the plan's fixes the phase has, and not what is fixed when only the phase is
// merged.
func (p *project) firstPhase() (fixes *int, share bool) {
	if end := p.end(plan.PlaceOptionA); end != nil {
		return end.Cleared.Value, false
	}
	if p.creditsHold() {
		return p.creditOf(plan.PlaceCommon), true
	}
	return nil, true
}

// hasShares says whether the page shows a share of the plan's fixes for a phase or a step.
func (p *project) hasShares() bool {
	return slices.ContainsFunc(p.groups, func(g *group) bool {
		n := p.stepFixes(p.stepsOf(g))
		return n != nil && *n > 0
	})
}

// shareOf says how many of the fixes a part at the place has: of the plan's, or of those of its option. A part without
// a fix has no share, and stepNoFix stands there.
func (p *project) shareOf(n int, place string) string {
	whole, end := thePlan, p.Ends[len(p.Ends)-1]
	if p.Shape == plan.ShapeFork {
		if place == plan.PlaceCommon {
			return fmt.Sprintf(shareInBoth, fixNoun.count(n))
		}
		whole, end = p.stopName(place), *p.end(place)
	}
	switch all := *end.Cleared.Value; {
	case n != all:
		return fmt.Sprintf(shareSome, n, whole, fixNoun.count(all))
	case n == 1:
		return fmt.Sprintf(shareOne, whole)
	default:
		return fmt.Sprintf(shareAll, whole, n)
	}
}

// firstText is what Phase 1 fixes, as a share of the plan's fixes or as a count of its own. It stands inside a sentence.
func (p *project) firstText() string {
	switch fixes, share := p.firstPhase(); {
	case fixes == nil || share && p.end(plan.PlaceOptionB).Cleared.Value == nil:
		return ""
	case share && *fixes == 0:
		return stepNoFix
	case share:
		return p.shareOf(*fixes, plan.PlaceCommon)
	default:
		if p.requests != nil {
			return fmt.Sprintf(fixedPlanned, p.ofToday(*fixes))
		}
		return fmt.Sprintf(fixedCount, p.ofToday(*fixes))
	}
}

// more is how many the second of two counts has above the first, nil when that is not known.
func more(first, second *int) *int {
	if first == nil || second == nil || *second < *first {
		return nil
	}
	n := *second - *first
	return &n
}

// comparable says whether a count can be set against that of today. The two can have been taken in two
// ways, and then the first can be the larger one.
func (p *project) comparable(n int) bool { return p.Affected.Value != nil && n <= *p.Affected.Value }

// ofToday gives a count beside that of today.
func (p *project) ofToday(n int) string {
	if !p.comparable(n) {
		return p.noun.count(n)
	}
	return fmt.Sprintf(ofAll, n, *p.Affected.Value)
}

// openNotKnown says why the count at an end does not tell what stays open there, "" when it does.
func (p *project) openNotKnown(end plan.End) string {
	switch {
	case end.Cleared.Value == nil:
		return planFixesOpen
	case p.Affected.Value == nil:
		return affectedOpen
	case !p.comparable(*end.Cleared.Value):
		return moreThanToday
	}
	return ""
}

// openAt counts what stays open at an end, and gives the severities when they are saved. Where there is no such number,
// or nothing stays open, instead says so.
func (p *project) openAt(place string) (open int, bySeverity, instead string) {
	end := p.end(place)
	if end == nil {
		return 0, "", notKnown
	}
	if why := p.openNotKnown(*end); why != "" {
		return 0, "", fmt.Sprintf(notKnownBecause, why)
	}
	if open = *p.Affected.Value - *end.Cleared.Value; open == 0 {
		return 0, "", cmp.Or(p.doubtAt(place), nothingFound)
	}
	if row := p.severityAt(place); row != nil {
		bySeverity = p.severities(*row)
	}
	return open, bySeverity, ""
}

// openRow says what stays open at the end of the plan or of an option.
func (p *project) openRow(place string) cardRow {
	open, bySeverity, text := p.openAt(place)
	switch {
	case text != "":
	case bySeverity != "":
		text = fmt.Sprintf(openSeverities, open, bySeverity)
	default:
		text = fmt.Sprintf(openCount, open)
	}
	if open > 0 {
		text = sentences(text, p.doubtAt(place))
	}
	return cardRow{Label: labelOpen, words2: words2{Text: text}}
}

// doubtAt says what the counts at an end take for fixed although it is not certain, "" when there is nothing.
func (p *project) doubtAt(place string) string {
	var said []string
	for _, d := range p.Doubts(place) {
		said = append(said, withCode(d.Said))
	}
	return sentences(said...)
}

// withDoubt sets the short form of it beside a count.
func (p *project) withDoubt(count, place string) string {
	for _, d := range p.Doubts(place) {
		count = inRow([]string{count, d.Beside})
	}
	return count
}

// underCount says below the number of a card what that number takes for granted, "" when there is nothing.
func (p *project) underCount(place string) string {
	var said []string
	for _, d := range p.Doubts(place) {
		said = append(said, d.Beside)
	}
	if p.canBeRefused() {
		said = append(said, plan.IfSetAccepted)
	}
	return capital(inRow(said))
}

// ---- the opening ----

func (p *project) opening() openingView {
	v := openingView{Bars: p.bars(), BarsName: barOfPlan}
	oneMissing := p.Shape == plan.ShapeFork && p.finished() && p.withoutRequest() != ""
	if !p.decided(p.Units) && !oneMissing {
		v.Recommend = p.recommend()
	}
	switch {
	case p.Shape == plan.ShapeFork:
		v.Lead, v.BarsName = words2{leadFork, p.whyOneOnly()}, barsOfOptions
		if !p.prepared() {
			v.Lead.Strong = leadForkAfter
		}
		v.Cards = []card{p.optionCard(plan.PlaceOptionA), p.optionCard(plan.PlaceOptionB)}
	case p.phases():
		if v.Lead = leadPhases; !p.prepared() {
			v.Lead.Text = leadPhasesAfter
		}
		v.Cards = []card{p.firstCard(), p.secondCard()}
	default:
		v.Lead = leadPlan
		if p.major() {
			v.Lead = leadMajor
		}
		v.Cards, v.One = []card{p.wholeCard()}, true
	}
	return v
}

// whyOneOnly says why only one option of a fork is merged.
func (p *project) whyOneOnly() string {
	var both []string
	for _, v := range p.WrittenByBoth {
		both = append(both, code(v.Value))
	}
	if len(both) == 0 {
		return ""
	}
	return fmt.Sprintf(whyOneOnly, someNames(distinct(both)))
}

func (p *project) firstCard() card {
	c := card{Class: "a", Title: p.heading(plan.PlaceOptionA, p.columns()[0]...), Fixes: fixesNotKnown}
	if text := capital(p.firstText()); text != "" {
		if c.Fixes = text; text != stepNoFix {
			c.Under = p.underCount(plan.PlaceOptionA)
		}
	}
	stop := cardRow{Label: labelStop, words2: words2{Text: stopOpenNotKnown}}
	if fixes, share := p.firstPhase(); !share { // it has an end of its own
		open, bySeverity, text := p.openAt(plan.PlaceOptionA)
		switch {
		case text != "":
		case bySeverity != "":
			text = stopOpenSeverities.of(open, open, bySeverity)
		default:
			text = stopOpen.of(open, open)
		}
		if stop.Text = text; open > 0 {
			stop.Text = sentences(text, p.doubtAt(plan.PlaceOptionA))
		}
	} else if n := more(fixes, p.end(plan.PlaceOptionB).Cleared.Value); n != nil {
		stop.Text = noFixIsMissing
		if *n > 0 {
			stop.Text = phaseTwoMissing.of(*n, fixNoun.count(*n))
		}
		stop.Text = sentences(stop.Text, p.doubtAt(plan.PlaceOptionA))
	}
	places := p.columns()[0]
	c.Rows = append(p.costRows(places, p.reviewText(places, reviewFirst, requestNoun)), stop)
	return c
}

func (p *project) secondCard() card {
	c := card{Class: "b", Title: p.heading(plan.PlaceOptionB, plan.PlaceOptionB), Fixes: fixesNotKnown}
	first, _ := p.firstPhase()
	if end := p.end(plan.PlaceOptionB); end != nil && end.Cleared.Value != nil {
		c.Fixes = fmt.Sprintf(bothPhasesFix, p.ofToday(*end.Cleared.Value))
		if n := more(first, end.Cleared.Value); n != nil {
			c.Fixes = fmt.Sprintf(fixesMore, *n, p.ofToday(*end.Cleared.Value))
		}
		c.Under = p.underCount(plan.PlaceOptionB)
	}
	places := p.columns()[1]
	review := sentences(p.reviewText(places, reviewMore, moreRequestNoun), fmt.Sprintf(reviewTotal, p.count(p.Units)))
	c.Rows = append(p.costRows(places, review), p.openRow(plan.PlaceOptionB))
	return c
}

func (p *project) optionCard(place string) card {
	c := card{Class: placeClass(place), Title: p.heading(place, plan.PlaceCommon, place), Fixes: fixesNotKnown}
	if end := p.end(place); end != nil && end.Cleared.Value != nil {
		c.Fixes, c.Under = fmt.Sprintf(fixesCount, p.ofToday(*end.Cleared.Value)), p.underCount(place)
	}
	places := []string{plan.PlaceCommon, place}
	c.Rows = append(p.costRows(places, p.reviewText(places, reviewFirst, requestNoun)), p.openRow(place))
	return c
}

func (p *project) wholeCard() card {
	c := card{Class: "a", Title: cardPlan, Fixes: fixesNotKnown}
	if p.major() {
		c.Class, c.Title = "b", cardMajor
	}
	end := p.Ends[len(p.Ends)-1]
	if n := end.Cleared.Value; n != nil {
		c.Fixes = fmt.Sprintf(fixesCount, p.ofToday(*n))
		if today := p.Affected.Value; today != nil && *today == *n && *n > 0 && len(p.Doubts(end.Place)) == 0 {
			c.Fixes = fmt.Sprintf(fixesAll, *n)
			if *n == 1 {
				c.Fixes = fmt.Sprintf(fixesTheOne, p.noun.one)
			}
		}
		c.Under = p.underCount(end.Place)
	}
	places := p.columns()[0]
	c.Rows = append(p.costRows(places, p.reviewText(places, reviewFirst, requestNoun)), p.openRow(end.Place))
	return c
}

// costRows are the lines that every card has between what it fixes and what stays open.
func (p *project) costRows(places []string, review string) []cardRow {
	steps := p.stepsIn(places...)
	work := rework(steps)
	if work.Strong != reworkLikely {
		for _, g := range p.raised(places...) {
			work.Text = sentences(work.Text, fmt.Sprintf(reworkByRaise, runtimeTo(p.runtime(g.first().Runtime))))
		}
	}
	rows := []cardRow{{Label: labelRework, words2: work}, {Label: labelRuntime, words2: p.runtimeRow(places, steps)}, {Label: labelReview, words2: words2{Text: review}}}
	if text, target := p.decisions(places, steps); text != "" {
		var units []plan.Unit
		for _, g := range p.groupsIn(places...) {
			if g.ask != "" {
				units = append(units, g.units...)
			}
		}
		rows = append(rows, cardRow{Label: p.askLabel(units), URL: target, words2: words2{Text: text}})
	}
	return rows
}

// raised gives the steps that bring a runtime to a newer line in some places.
func (p *project) raised(places ...string) []*group {
	return slices.DeleteFunc(p.groupsIn(places...), func(g *group) bool {
		return g.first().Kind != plan.UnitRuntime || p.runtime(g.first().Runtime).Change != plan.ChangeRaise
	})
}

// reviewText counts the planned pull requests of some places.
func (p *project) reviewText(places []string, statement string, what noun) string {
	count, onlyHere, there := 0, 0, ""
	for _, g := range p.groupsIn(places...) {
		count += p.count(g.units)
		if p.leftOutLater(g) {
			onlyHere += p.count(g.units)
		}
		if u := g.first(); !p.has(u) {
			there = fmt.Sprintf(reviewThere, capital(p.short[u.ID]))
		}
	}
	text := fmt.Sprintf(statement, what.count(count))
	if onlyHere > 0 {
		text = sentences(text, reviewForStop.of(onlyHere, onlyHere))
	}
	return sentences(text, there)
}

// lineNotKnown says whether the versions leave open that a step crosses a line, by itself or with a package that it moves.
// A step that leaves its own line is a major upgrade, whatever it moves.
func lineNotKnown(s plan.Step) bool {
	return s.Line == plan.LineNotStated || s.Line != plan.LineLeaves && slices.ContainsFunc(s.Moves, func(m plan.Move) bool { return m.Line == plan.LineNotStated })
}

// rework says whether code changes are to be expected, from the lines of the versions alone.
func rework(steps []plan.Step) words2 {
	ordinary, forced := split(slices.DeleteFunc(slices.Clone(steps), func(s plan.Step) bool { return s.Line != plan.LineLeaves }))
	unknown := len(slices.DeleteFunc(slices.Clone(steps), func(s plan.Step) bool { return !lineNotKnown(s) }))
	var likely, also []string
	if up := distinct(stepNames(ordinary).Items); len(up) > 0 {
		likely = append(likely, majorMoves.of(len(up), len(up), someNames(up)))
	}
	if n := len(forced); n > 0 {
		likely = append(likely, forcedMoves.of(n, n))
	}
	if n := len(crossing(steps).Items); n > 0 {
		also = append(also, moveAcrossInStep.of(n, n))
	}
	switch {
	case len(likely) > 0:
		if unknown > 0 {
			also = append(also, majorNotKnown.of(unknown, unknown))
		}
		return words2{reworkLikely, sentences(slices.Concat(likely, also, []string{reworkHowMuch})...)}
	case unknown > 0:
		return words2{reworkNotKnown, majorNotKnown.of(unknown, unknown)}
	case len(also) > 0:
		return words2{reworkNone, sentences(also...)}
	}
	return words2{reworkNone, staysInside}
}

// runtimeName is the name of a runtime as a person writes it. It decides nothing.
func runtimeName(name string) string { return cmp.Or(runtimeNames[name], capital(name)) }

// runtimeTo names what a change of a runtime leads to.
func runtimeTo(r plan.Runtime) string {
	switch {
	case r.Change == plan.ChangeBuild:
		return fmt.Sprintf(runtimeNewBuild, runtimeName(r.Name))
	case r.TargetLine == "":
		return fmt.Sprintf(runtimeNew, runtimeName(r.Name))
	}
	return fmt.Sprintf(runtimeLine, runtimeName(r.Name), code(r.TargetLine))
}

// runtimeMove names a change of a runtime.
func runtimeMove(r plan.Runtime) string {
	name := runtimeName(r.Name)
	switch {
	case r.Change == plan.ChangeBuild && r.Line != "":
		return fmt.Sprintf(moveBuild, fmt.Sprintf(runtimeLine, name, code(r.Line)))
	case r.Change == plan.ChangeBuild:
		return fmt.Sprintf(moveBuild, name)
	case r.Line != "" && r.TargetLine != "":
		return fmt.Sprintf(moveFromTo, name, code(r.Line), code(r.TargetLine))
	case r.TargetLine != "":
		return fmt.Sprintf(moveTo, name, code(r.TargetLine))
	}
	return fmt.Sprintf(moveNewer, name)
}

// runtimeRow says what happens to the runtime, and where the version of today comes from. Phase 2 begins where Phase 1
// ends, so only the first card of the two says that.
func (p *project) runtimeRow(places []string, steps []plan.Step) words2 {
	row := p.runtimeWork(places, steps)
	if p.Beside != nil && places[0] != plan.PlaceOptionB {
		for _, s := range p.Beside.Support {
			if said := statedText(s); len(said) > 0 {
				row.Text = sentences(row.Text, said[0])
			}
		}
	}
	if places[0] != plan.PlaceOptionB {
		row.Text = sentences(row.Text, p.changesToo(places))
	}
	return row
}

// statedText says what states the version of a runtime, and then what names another one. When it is not known which one
// the project uses, it says so, and names the files that differ and each file that says too little.
func statedText(s plan.Support) []string {
	var out []string
	if s.LowerBound {
		version, by := s.Today.Line, runtimeTheProject
		if s.StatedBy != nil {
			version = cmp.Or(s.StatedBy.Version, version)
			by = cmp.Or(code(s.StatedBy.File), by)
		}
		out = append(out, fmt.Sprintf(runtimeLowest, runtimeName(s.Name), code(version), by))
	}
	if len(s.VersionFiles) > 0 {
		out = append(out, fmt.Sprintf(runtimeFilesDiffer, listed(inFiles(s.VersionFiles))))
	}
	for _, named := range s.NotUsable {
		out = append(out, fmt.Sprintf(runtimeNotUsable, code(named.File), code(named.Text)))
	}
	by := s.StatedBy
	if by == nil {
		return out
	}
	name, version := runtimeName(s.Name), code(cmp.Or(by.Version, s.Today.Line))
	switch {
	case s.LowerBound:
	case by.File == "":
		out = append(out, fmt.Sprintf(runtimeMeasured, name, version))
	default:
		out = append(out, fmt.Sprintf(runtimeFrom, name, version, code(by.File)))
	}
	if others := inFiles(by.Others); len(others) > 0 {
		text := listed(others)
		if by.OthersMore > 0 {
			text = fmt.Sprintf(andMore, inRow(others), by.OthersMore)
		}
		out = append(out, fmt.Sprintf(runtimeOthers, text))
	}
	return out
}

// inFiles says what each file names, each once.
func inFiles(files []plan.InFile) []string {
	var out []string
	for _, f := range files {
		if f.File == "" {
			out = append(out, fmt.Sprintf(runtimeOtherSeen, code(f.Text)))
		} else {
			out = append(out, fmt.Sprintf(runtimeOther, code(f.Text), code(f.File)))
		}
	}
	return distinct(out)
}

// runtimeWork says what happens to the runtime, and for how many steps nobody knows whether that of today is enough.
func (p *project) runtimeWork(places []string, steps []plan.Step) words2 {
	open := len(slices.DeleteFunc(slices.Clone(steps), func(s plan.Step) bool { return s.Runtime.State != plan.RuntimeNotVerified }))
	if open == 0 {
		return p.runtimeChange(places, steps, runtimeNoChange)
	}
	none := runtimeNonePlanned
	if p.Beside != nil {
		for _, s := range p.Beside.Support {
			if s.Runtime == nil {
				none = cmp.Or(p.noUpgrade(s), none)
			}
		}
	}
	row := p.runtimeChange(places, steps, none)
	row.Text = sentences(row.Text, fmt.Sprintf(runtimeUnverified, open, len(steps)))
	return row
}

// changeSaid names the change of a runtime, with the end of support when that is its reason.
func (p *project) changeSaid(r plan.Runtime) words2 {
	if end := p.dueEnd(r); end != "" {
		because := fmt.Sprintf(runtimeBecause, end)
		if s := p.supportToday(r.ID); s.LowerBound {
			because = fmt.Sprintf(runtimeAllowed, fmt.Sprintf(runtimeLine, runtimeName(s.Name), code(s.Today.Line)), end)
		}
		return words2{fmt.Sprintf(runtimeNeeded, runtimeMove(r)), because}
	}
	return words2{Strong: fmt.Sprintf(decisionMove, runtimeMove(r))}
}

// runtimeChange gives the changes that are planned, first the one that steps wait for, or else what stays. Without
// either it says none.
func (p *project) runtimeChange(places []string, steps []plan.Step, none string) words2 {
	waiting := slices.DeleteFunc(slices.Clone(steps), func(s plan.Step) bool { return s.Runtime.State != plan.RuntimeNeeded })
	var changes []words2
	moves := ""
	for _, g := range p.groupsIn(places...) {
		if u := g.first(); u.Kind == plan.UnitRuntime && (len(waiting) == 0 || u.Runtime != waiting[0].Runtime.Runtime) {
			change := p.changeSaid(p.runtime(u.Runtime))
			changes, moves = append(changes, change), sentences(moves, change.Strong, change.Text)
		}
	}
	if len(waiting) > 0 { // a plan has one runtime that steps wait for
		r := p.runtime(waiting[0].Runtime.Runtime)
		if !slices.ContainsFunc(p.groupsIn(places...), func(g *group) bool { return g.first().Runtime == r.ID }) {
			return words2{Text: sentences(fmt.Sprintf(runtimeFromFirst, runtimeTo(r), firstNames(waiting)), moves)}
		}
		if change := p.changeSaid(r); change.Text != "" {
			needed := runtimeNeededToo.of(len(distinct(stepNames(waiting).Items)), firstNames(waiting))
			return words2{change.Strong, sentences(change.Text, needed, moves)}
		}
		return words2{fmt.Sprintf(runtimeNeeded, runtimeMove(r)), sentences(fmt.Sprintf(runtimeNeededBy, firstNames(waiting)), moves)}
	}
	switch len(changes) {
	case 0:
	case 1:
		return changes[0]
	default:
		return words2{Strong: moves}
	}
	if places[0] == plan.PlaceOptionB {
		return words2{Text: none}
	}
	var out []string
	if p.Beside != nil {
		for _, s := range p.Beside.Support {
			today := s.Today
			if today == nil && s.Runtime != nil { // the plan can know the line of which no support is saved
				if r := p.runtime(*s.Runtime); r.Line != "" {
					today = &plan.SupportLine{Line: r.Line, Status: r.LineStatus}
				}
			}
			if s.LowerBound {
				out = append(out, fmt.Sprintf(runtimeStaysToday, runtimeName(s.Name)))
				continue
			}
			out = append(out, supportText(s.Name, today))
		}
	}
	return words2{Text: cmp.Or(sentences(out...), none)}
}

// supportText says which line of a runtime stays, and whether its support ended.
func supportText(runtime string, today *plan.SupportLine) string {
	name := runtimeName(runtime)
	switch {
	case today == nil:
		return fmt.Sprintf(runtimeNoToday, name)
	case today.Status != plan.StatusEOL:
		return fmt.Sprintf(runtimeStays, name, code(today.Line))
	case today.End == nil:
		return fmt.Sprintf(runtimeStaysEnded, name, code(today.Line))
	}
	return fmt.Sprintf(runtimeStaysEndOn, name, code(today.Line), *today.End)
}

// decisions lists what asks for a decision in some places, and where the first one stands.
func (p *project) decisions(places []string, steps []plan.Step) (text, target string) {
	var needed []string
	for _, g := range p.groupsIn(places...) {
		if g.ask == "" {
			continue
		}
		target = cmp.Or(target, "#"+g.ask)
		if g.first().Kind == plan.UnitRuntime {
			needed = append(needed, fmt.Sprintf(decisionMove, runtimeMove(p.runtime(g.first().Runtime))))
		}
	}
	if _, forced := split(steps); len(forced) > 0 {
		needed = append(needed, fmt.Sprintf(decisionForced, forcedNoun.count(len(forced)), firstNames(forced)))
	}
	return sentences(needed...), target
}

// ---- the recommendation ----

func (p *project) recommend() recommendView {
	r := plan.Recommend(p.Project)
	advise := func(sentence, trade, rule string) recommendView {
		return recommendView{words2{recommended, sentence}, trade, rule}
	}
	none := func(sentence, trade string) recommendView {
		return recommendView{words2: words2{noRecommendation, sentence}, Trade: trade}
	}
	switch {
	case r.Rule == plan.RuleOneStack:
		return advise(recommendPlan, "", "")
	case r.Rule == plan.RuleFork:
		return advise(say(p.words, setRecommend, forkWords, r.Place), p.tradeOfFork(), ruleOfFork)
	case r.NotJudged:
		return none(notJudged, p.tradeOfFork())
	case r.NoSeverities:
		return none(noSeverities, p.tradeOfFork())
	case r.Rule == plan.RuleNothingCompared:
		return none(nothingCompared, p.tradeOfPhases())
	case r.Rule != plan.RuleGoUp && r.Rule != plan.RuleStopFirst && r.Rule != plan.RuleMigrationAlone:
		p.missing(setRule, r.Rule)
	case p.creditsDiffer():
		return none(creditsDiffer, p.tradeOfPhases())
	}
	worth, sentence := r.Place == plan.PlaceOptionB, ""
	switch {
	case worth && p.phases():
		sentence = recommendPhases
		if slices.ContainsFunc(p.groups, p.leftOutLater) {
			sentence = sentences(recommendPhases, recommendLeaveOut)
		}
	case worth && !p.major():
		return advise(recommendPlan, "", "")
	case worth:
		sentence = recommendMajor
	case p.phases():
		sentence = recommendStop
		if _, forced := split(p.stepsIn(plan.PlaceOptionB)); len(forced) > 0 {
			sentence = recommendStopForced
		}
	case p.major():
		sentence = recommendNotMajor
	default:
		sentence = recommendNotThePlan
	}
	return advise(sentence, p.tradeOfPhases(), ruleOfPhases)
}

// creditsDiffer says whether the credits say that Phase 2 fixes something and the ends of the two phases say that it
// does not, or the other way round. An end counts the forced versions too, so their credits belong to it. Credits that add
// up to both ends agree with them: Phase 2 can leave out what only a stop needs.
func (p *project) creditsDiffer() bool {
	if !p.phases() || p.end(plan.PlaceOptionA) == nil || p.creditsHold() {
		return false
	}
	credit, first, all := p.creditOf(plan.PlaceOptionB), p.end(plan.PlaceOptionA).Cleared.Value, p.end(plan.PlaceOptionB).Cleared.Value
	return credit != nil && first != nil && all != nil && (*credit > 0) != (*all > *first)
}

// price names what a part of the plan costs that a normal update does not.
func (p *project) price(places ...string) []string {
	steps, out := p.stepsIn(places...), []string{}
	switch rework(steps).Strong {
	case reworkLikely:
		out = append(out, costLikely)
	case reworkNotKnown:
		out = append(out, costPerhaps)
	}
	for _, g := range p.groupsIn(places...) {
		if g.first().Kind == plan.UnitRuntime {
			if r := p.runtime(g.first().Runtime); r.Change == plan.ChangeBuild {
				out = append(out, fmt.Sprintf(costBuild, runtimeName(r.Name)))
			} else {
				out = append(out, fmt.Sprintf(costRuntime, runtimeName(r.Name)))
			}
		}
	}
	return out
}

// costs says what a part of the plan costs.
func (p *project) costs(who string, places ...string) string {
	if price := p.price(places...); len(price) > 0 {
		return fmt.Sprintf(costsThis, who, listed(price))
	}
	return fmt.Sprintf(costsNothing, who)
}

// tradeOfPhases says what going on to Phase 2 gives and costs.
func (p *project) tradeOfPhases() string {
	if !p.phases() {
		return ""
	}
	first, _ := p.firstPhase()
	all := p.end(plan.PlaceOptionB).Cleared.Value
	n := more(first, all)
	switch {
	case first != nil && all != nil && n == nil:
		return sentences(fmt.Sprintf(tradePhaseFewer, *all, *first), p.costs(phaseTwo, plan.PlaceOptionB))
	case n == nil:
		return sentences(tradePhaseNotKnown, p.costs(phaseTwo, plan.PlaceOptionB), p.maintenance(plan.PlaceOptionB))
	}
	price := p.price(plan.PlaceOptionB)
	if len(price) == 0 {
		return fmt.Sprintf(tradePhaseFree, *n)
	}
	return sentences(fmt.Sprintf(tradePhase, *n, listed(price)), p.maintenance(plan.PlaceOptionB))
}

// maintenance says that a phase or an option makes later work easier, only where the record shows it: it leaves a line
// of a runtime whose support ended or ends soon, for one that is supported. The lowest version that the project allows
// does not show that.
func (p *project) maintenance(place string) string {
	if p.Beside == nil {
		return ""
	}
	for _, g := range p.raised(place) {
		r := p.runtime(g.first().Runtime)
		for _, s := range p.Beside.Support {
			if s.Runtime == nil || *s.Runtime != r.ID || s.Today == nil || s.LowerBound || s.Suggested == nil || s.Suggested.Line != r.TargetLine ||
				s.Suggested.Status != plan.StatusSupported || s.Today.Status != plan.StatusEOL && s.Today.Status != plan.StatusEnding {
				continue
			}
			next := fmt.Sprintf(supportNew, runtimeTo(r))
			if s.Suggested.End != nil {
				next = fmt.Sprintf(supportNewUntil, runtimeTo(r), *s.Suggested.End)
			}
			today := p.supportEnd(r.ID)
			if today == "" {
				statement := map[string]string{plan.StatusEOL: supportNoLonger, plan.StatusEnding: supportEndsSoon}[s.Today.Status]
				today = fmt.Sprintf(statement, runtimeName(s.Name), code(s.Today.Line))
			}
			return fmt.Sprintf(easierMaintenance, next, today)
		}
	}
	return ""
}

// tradeOfFork sets the two options against each other.
func (p *project) tradeOfFork() string {
	a, b := p.end(plan.PlaceOptionA), p.end(plan.PlaceOptionB)
	text := tradeOptionsOpen
	if a != nil && b != nil {
		switch up, down := more(a.Cleared.Value, b.Cleared.Value), more(b.Cleared.Value, a.Cleared.Value); {
		case up != nil && *up > 0:
			text = fmt.Sprintf(tradeOption, optionB, *up)
		case down != nil && *down > 0:
			text = fmt.Sprintf(tradeOption, optionA, *down)
		case up != nil:
			text = tradeOptionsSame
		}
	}
	// A runtime that steps of both options need is a common change, so it is no difference between them.
	return sentences(text, p.costs(optionB, plan.PlaceCommon, plan.PlaceOptionB), p.maintenance(plan.PlaceOptionB),
		p.costs(optionA, plan.PlaceCommon, plan.PlaceOptionA), p.maintenance(plan.PlaceOptionA))
}

// ---- what the options write, and on what the counts were worked out ----

// bothView is what the two options, or the two phases, write differently: a sentence for each value.
type bothView struct {
	Title  string
	Values []words2
}

func (p *project) writtenByBoth() *bothView {
	if len(p.WrittenByBoth) == 0 {
		return nil
	}
	first, second := p.stopName(plan.PlaceOptionA), p.stopName(plan.PlaceOptionB)
	out := &bothView{Title: fmt.Sprintf(bothTitle, first, second)}
	for _, value := range p.WrittenByBoth {
		text := fmt.Sprintf(bothWrite, code(value.File), first, p.written(plan.PlaceOptionA, value), second, p.written(plan.PlaceOptionB, value))
		today, forced := "", ""
		for _, s := range p.Steps {
			for _, e := range s.Edits {
				if writes(e, value) && e.Before != "" {
					today = fmt.Sprintf(bothToday, code(e.Before))
				}
			}
		}
		if value.Forces {
			forced = bothForced
		}
		out.Values = append(out.Values, words2{code(value.Value), sentences(text, today, forced)})
	}
	return out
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
		return fmt.Sprintf(releaseBehind, code(e.After), code(e.Target))
	case e.Target != "":
		return fmt.Sprintf(releaseByTool, code(e.Target))
	}
	return releaseNotKnown
}

func (p *project) judgedOn() []line {
	if p.Beside == nil || p.Beside.JudgedOn == nil {
		return nil
	}
	on := p.Beside.JudgedOn
	name, look := runtimeName(on.Name), fmt.Sprintf(runtimeOfProject, projectAt(p.Dir))
	switch {
	case on.Line == nil:
		return []line{{Text: fmt.Sprintf(countedLineMissing, name), Look: look}}
	case on.IsToday == plan.IsTodayNo:
		return []line{{Text: fmt.Sprintf(countedOtherLine, name, code(*on.Line))}}
	case on.IsToday == plan.IsTodayNotKnown:
		return []line{{Text: fmt.Sprintf(countedNoToday, name, code(*on.Line)), Look: look}}
	}
	return nil
}

// ---- texts that several parts use ----

// credit states a count for a part of the plan. Only a count that was judged is a result.
func (p *project) credit(c plan.Count, these string) string {
	if c.Basis == plan.BasisEvaluated {
		return fmt.Sprintf(creditJudged, p.noun.count(*c.Value))
	}
	return fmt.Sprintf(creditInOrder, these, p.noun.count(*c.Value))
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
	return fmt.Sprintf(sizeAtLeast, fileNoun.count(len(files)))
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

// namesInText is how many names a sentence has. The path has every one.
const namesInText = 4

func firstNames(steps []plan.Step) string { return someNames(stepNames(steps).Items) }

func someNames(names []string) string {
	if len(names) <= namesInText {
		return listed(names)
	}
	return fmt.Sprintf(andMore, inRow(names[:namesInText]), len(names)-namesInText)
}
