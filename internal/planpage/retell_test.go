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

func pathText(p plan.Project, id string) string {
	names, stretches := boxNames(p), pathOf(p)
	today := "how many are affected today was not worked out"
	if p.Affected.Value != nil {
		today = fmt.Sprintf("%d open", *p.Affected.Value)
	}
	text := " {ol} {path} {dot} Today: " + today
	draw := func(steps []*toldStep, class string) {
		for _, s := range steps {
			text += pathStepText(p, s, id, class, names)
		}
	}
	reached := func(place string) string {
		if e := endAt(p, place); e != nil && e.Cleared.Value != nil {
			return ": " + ofToday(p, *e.Cleared.Value) + " fixed"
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
		if n, known := firstFixes(p); known && endAt(p, plan.PlaceOptionA) != nil {
			text += ": " + ofToday(p, n) + " fixed"
		} else if known {
			text += ": " + cmp.Or(when(n == 0, "Audit credits Phase 1 with no fix."), shareText(p, plan.PlaceCommon, n))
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

func pathStepText(p plan.Project, s *toldStep, id, class string, names map[string]string) string {
	mark := "Optional"
	if s.number > 0 {
		mark = fmt.Sprintf("Step %d", s.number)
	}
	text := " {step" + when(s.kind() != plan.UnitTests, " "+class) + when(s.number == 0, " optional") + "} {no} " + mark + " " + titleText(p, s)
	for _, note := range notesOf(p, s) {
		text += " {sub} " + note
	}
	if asks(s) {
		trade, merge, closed := tradeOf(p, s)
		text += fmt.Sprintf(" {ask} {details} Decision required {#%s-decision-%d} Merge or close? %s Merge: %s Close without merging: %s", id, s.link, trade, merge, closed)
	}
	text += " {requests}"
	for _, u := range s.units {
		tests, body := boxText(p, u)
		text += " {request} " + names[u.ID] + " {tag planned} planned {tag tests} " + tests + " " + body
		if u.Kind == plan.UnitForced && unitAt(p, u.Parent).Kind == plan.UnitForced {
			text += " Stands on " + insideText(names[u.Parent]) + "."
		}
	}
	return text
}

// insideText writes the name of a pull request as it stands inside a sentence. An option keeps its capital.
func insideText(name string) string { return strings.Replace(name, "Pull", "pull", 1) }

// carriedOn names each pull request that stands on a forced version of a step, and that one. on has the other steps in
// which they are.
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

// notesOf says how much a step fixes, who needs it and on what it stands.
func notesOf(p plan.Project, s *toldStep) []string {
	var out []string
	if fixesAddUp(p) && len(s.units[0].Steps) > 0 && !leftOutLater(p, s.place()) {
		n, _ := creditOf(unitSteps(p, s.units...))
		out = append(out, map[bool]string{true: "Audit credits it with no fix.", false: upper(shareText(p, s.place(), n)) + "."}[n == 0])
	}
	switch {
	case s.kind() == plan.UnitForced:
		above, below, on := carriedOn(p, s)
		switch {
		case len(on) > 0:
			if len(s.units) > 1 { // which of them is needed
				for i := range above {
					out = append(out, strings.Replace(above[i], "pull", "Pull", 1)+" needs "+below[i]+".")
				}
			} else if len(on) == 1 {
				out = append(out, upper(stepName(p, on[0]))+" needs it.")
			} else {
				out = append(out, upper(groupedSteps(p, on))+" need it.")
			}
		case len(s.units) == 1:
			out = append(out, "You can take or leave it: no later step needs it.")
		case len(above) == 0:
			out = append(out, "You can take or leave each one: no later step needs them.")
		default:
			text := "No later step needs them."
			for i := range above {
				text += " " + strings.Replace(above[i], "pull", "Pull", 1) + " needs " + below[i] + "."
			}
			out = append(out, text)
		}
	case s.number == 0:
		out = append(out, "No step is known to need it.")
		if p.Beside != nil {
			for _, line := range p.Beside.Support {
				if line.Runtime != nil && *line.Runtime == s.units[0].Runtime && line.Today != nil && line.Today.End != nil {
					ends := map[bool]string{true: "ended", false: "ends"}[line.Today.Status == plan.StatusEOL]
					out = append(out, "Support of "+titled(line.Name)+" "+line.Today.Line+" "+ends+" on "+*line.Today.End+".")
				}
			}
		}
	case s.kind() == plan.UnitRuntime:
		who, many := waitingSteps(p, s)
		out = append(out, upper(who)+map[bool]string{true: " need it.", false: " needs it."}[many])
	}
	if leftOutLater(p, s.place()) {
		out = append(out, onlyInA)
	}
	if s.apart {
		out = append(out, "Stands on "+stepName(p, s.on)+".")
	}
	return out
}

// stepName names a step. The options of a fork count alike, so there the option is named too.
func stepName(p plan.Project, s *toldStep) string {
	return fmt.Sprintf("step %d", s.number) + when(p.Shape == plan.ShapeFork, map[string]string{plan.PlaceOptionA: " of Option A", plan.PlaceOptionB: " of Option B"}[s.place()])
}

// waitingSteps names the steps that stand on a change of the runtime, also through others.
func waitingSteps(p plan.Project, s *toldStep) (who string, several bool) {
	var on []*toldStep
	next := false
	for _, steps := range pathOf(p) {
		for i, other := range steps {
			for at := other.on; at != nil; at = at.on {
				if at.link == s.link {
					on = append(on, other)
					next = i > 0 && steps[i-1].link == s.link
				}
			}
		}
	}
	if len(on) == 1 {
		return map[bool]string{true: "the next step", false: stepName(p, on[0])}[next], false
	}
	return groupedSteps(p, on), true
}

func groupedSteps(p plan.Project, on []*toldStep) string {
	var groups []string // the common ones, then those of each option
	for _, option := range []string{"", " of Option A", " of Option B"} {
		var numbers []string
		for _, other := range on {
			if stepName(p, other) == fmt.Sprintf("step %d", other.number)+option {
				numbers = append(numbers, strconv.Itoa(other.number))
			}
		}
		if len(numbers) > 0 {
			groups = append(groups, map[bool]string{true: "step ", false: "steps "}[len(numbers) == 1]+andText(numbers)+option)
		}
	}
	return andText(groups)
}

// tradeOf gives the three sentences of a decision.
func tradeOf(p plan.Project, s *toldStep) (trade, merge, closed string) {
	steps := unitSteps(p, s.units...)
	if s.kind() == plan.UnitForced {
		trade, closed = "Whether a library accepts the fixed version is not known. We force it and test it. No pull request if the tests fail.", "it stays open."
		if len(where(steps, func(s plan.Step) bool { return s.Forced == plan.ForcedYes })) > 0 {
			trade = "Another library asks for the old version. We force the fixed one and test it. No pull request if the tests fail."
		}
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
			closed += " With " + below[i] + ", close " + upper[i] + " too."
		}
		if missing := missingShare(p, steps); missing != "" && len(steps) > 1 && len(elsewhere) == 0 && !leftOutLater(p, s.place()) {
			closed += " All of them closed: " + missing
		}
		return trade, merge, closed
	}
	r := runtimeOf(p, s.units[0].Runtime)
	trade = "The application is then built and run on " + newText(r) + "."
	if s.number == 0 {
		closed = "no step is known to need it."
		if p.Beside != nil && p.Beside.JudgedOn != nil {
			if on := p.Beside.JudgedOn; on.Name == r.Name && on.Line != nil && on.IsToday != plan.IsTodayYes {
				closed += " Audit worked the counts of this part out for " + titled(on.Name) + " " + *on.Line +
					when(on.IsToday == plan.IsTodayNotKnown, " and does not know the version of today") + ", so they can differ."
			}
		}
		return trade, "build servers and production need " + newText(r) + ".", closed
	}
	who, _ := waitingSteps(p, s)
	above := waitingFor(p, s.units[0].ID)
	closed = "close " + who + " too, because " + fewText(above) + " cannot move without it."
	if missing := missingShare(p, above); missing != "" {
		closed += " " + upper(missing)
	}
	return trade, who + " can be merged too.", closed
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
	if !slices.ContainsFunc(p.Ends, open) {
		merged := map[bool]string{true: "every pull request of the option that you choose", false: "every planned pull request"}[p.Shape == plan.ShapeFork]
		text += "Nothing of what Audit found, when " + merged + " is merged and holds. Run Audit again after the work to confirm."
	}
	if p.Beside == nil {
		if slices.ContainsFunc(p.Ends, open) {
			text += "Which packages stay open, and why: " + lowerNo(missingText(p))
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

// waitText names what is listed as open although a step of the plan moves it: Audit judged on the runtime of today,
// and that step waits for the new one.
func waitText(p plan.Project) string {
	on := p.Beside.JudgedOn
	if on == nil || on.Line == nil || on.IsToday != plan.IsTodayYes {
		return ""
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
	return " What stays open was worked out for " + titled(on.Name) + " " + *on.Line + ", the version of today." + said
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
func whyText(reason plan.Note) string {
	own, known := whySaid[reason.Code]
	if !known {
		return cmp.Or(reason.Text, "Not known.")
	}
	return own + when(strings.Contains(reason.Text, ": "), " {details} Audit's own words "+reason.Text)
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
	return []string{flat(name), "{tag sev-" + e.Severity + "} " + upper(e.Severity) + " " + flat("{details} "+title+" "+strings.Join(advisories, " ")), whyText(e.Reason), way}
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
				text += " " + supportedText(s)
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
func supportedText(s plan.Support) string {
	line := func(name string, l *plan.SupportLine) string {
		if l == nil {
			return ""
		}
		return " " + name + ": " + l.Line + ", " + statusSaid[l.Status] + " (end of support: " + deref(l.End, "not known") + ")."
	}
	text := line("Today", s.Today) + line("Suggested", s.Suggested)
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
	return flat(text)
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
