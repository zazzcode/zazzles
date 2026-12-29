package planpage

import (
	"fmt"
	"slices"
	"strings"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// warning is one label of the closed set. Amber needs the owner's eye, the others inform.
type warning struct {
	Label string
	Amber bool
	Lines []line
}

// warnings gives the labels that apply, in the order of the set. A project without an ordered plan
// has only those that do not speak of a plan.
func (p *project) warnings() []warning {
	all := []func() (warning, bool){p.acrossLine, p.runtimeWarning, p.limits, p.notSeen, p.tests, p.newAdvisories, p.aToB,
		p.forcedVersions, p.exploited, p.youngReleases, p.size, p.otherVersions}
	if p.NoPlan != nil {
		all = []func() (warning, bool){p.runtimeWarning, p.limits, p.exploited}
	}
	var out []warning
	for _, find := range all {
		if w, ok := find(); ok {
			out = append(out, w)
		}
	}
	return out
}

// crossing lists the packages that move across a line as part of a step, apart from the package that
// the step itself takes out of its line.
func crossing(steps []plan.Step) names {
	out := names{Of: packageNoun}
	for _, s := range steps {
		for _, m := range s.Moves {
			if m.Line == plan.LineLeaves && (s.Line != plan.LineLeaves || m.Name != s.Name) {
				out.Items = append(out.Items, strings.TrimSuffix(moveText(m), ", across a version line")+" (by "+code(s.Name)+")")
			}
		}
	}
	return out
}

func packagesMove(n int) string {
	if n == 1 {
		return "1 package moves across a version line as part of a step"
	}
	return fmt.Sprintf("%d packages move across a version line as part of a step", n)
}

func (p *project) acrossLine() (warning, bool) {
	w := warning{Label: "Across a line", Amber: true}
	if !p.VersionsStateLines {
		w.Lines = append(w.Lines, line{Text: noStatedLines})
	}
	add := func(says string, steps []plan.Step, what noun, more string) {
		verb := "leave their"
		if len(steps) == 1 {
			verb = "leaves its"
		}
		if len(steps) > 0 {
			w.Lines = append(w.Lines, line{Text: fmt.Sprintf("%s%s %s version line%s", says, what.count(len(steps)), verb, more), Names: stepNames(steps)})
		}
	}
	for _, part := range p.byPart(p.Steps) {
		ordinary, forced := split(slices.DeleteFunc(slices.Clone(part.steps), func(s plan.Step) bool { return s.Line != plan.LineLeaves }))
		add(part.says, ordinary, stepNoun, ", so code changes are likely (a hint from the version numbers):")
		add(part.says, forced, forcedNoun, ":")
		if moved := crossing(part.steps); len(moved.Items) > 0 {
			w.Lines = append(w.Lines, line{Text: part.says + packagesMove(len(moved.Items)) + ":", Names: moved})
		}
	}
	return w, len(w.Lines) > 0
}

// raises says whether the plan of a project has a planned raise of a runtime. A project without a plan
// has none, and a change of the build keeps the line.
func raises(p plan.Project, name string) bool {
	return p.NoPlan == nil && slices.ContainsFunc(p.Runtimes, func(r plan.Runtime) bool { return r.Name == name && r.Change == plan.ChangeRaise })
}

// runtimeWarning states each runtime: those that the plan changes, of which section 1 has the facts, and
// those that it leaves.
func (p *project) runtimeWarning() (warning, bool) {
	w := warning{Label: "Runtime"}
	for _, r := range p.Runtimes {
		w.Amber = true
		if p.NoPlan != nil {
			w.Lines = append(append(w.Lines, line{Text: runtimeTitle(r) + ": in no plan, so no pull request is planned for it."}), p.runtimeLines(r)...)
			continue
		}
		w.Lines = append(w.Lines, line{Text: runtimeTitle(r) + ": see section 1."})
		if n := p.raising[r.Name]; n > 1 && r.Change == plan.ChangeRaise {
			w.Lines = append(w.Lines, line{Text: fmt.Sprintf("%d parts of this page raise it. Whether that is one change is not in the saved data.", n)})
		}
	}
	if p.Beside != nil {
		for _, s := range p.Beside.Support {
			if s.Runtime == nil {
				w.Amber = w.Amber || s.Today == nil || s.Today.Status != plan.StatusSupported
				w.Lines = append(w.Lines, line{Text: "No change of " + s.Name + " is planned."})
				w.Lines = append(w.Lines, p.supportLines(s)...)
			}
		}
	}
	return w, len(w.Lines) > 0
}

// runtimeLines says what the record knows of a planned change of a runtime.
func (p *project) runtimeLines(r plan.Runtime) []line {
	var out []line
	if r.Change == plan.ChangeBuild {
		text := "Change the build, keep the line"
		if r.Line != "" {
			text += ": line " + code(r.Line) + " of " + r.Name + " is " + say(p.words, "status", statusWords, r.LineStatus)
		}
		out = append(out, line{Text: text + "."})
	}
	supported := false
	if p.Beside != nil {
		for _, s := range p.Beside.Support {
			if s.Runtime != nil && *s.Runtime == r.ID {
				supported = true
				out = append(out, p.supportLines(s)...)
			}
		}
	}
	if !supported && r.Change != plan.ChangeBuild {
		if r.Line != "" {
			out = append(out, line{Text: "Today: " + code(r.Line) + ", " + say(p.words, "status", statusWords, r.LineStatus) + "."})
		}
		missing := p.besideMissing()
		if missing == nil {
			missing = &line{Text: "Not known."}
		}
		out = append(out, line{Text: "The end of its support: " + lowerNot(missing.Text), Look: missing.Look})
	}
	if r.Publisher != "" {
		out = append(out, line{Text: "Its build today is from " + r.Publisher + ", " + say(p.words, "status", statusWords, r.PublisherStatus) + "."})
	}
	if r.TargetPublisher != "" {
		out = append(out, line{Text: "The new build is from " + r.TargetPublisher + "."})
	}
	for _, o := range r.Open {
		out = append(out, p.open(o))
	}
	return out
}

func (p *project) supportLines(s plan.Support) []line {
	var out []line
	add := func(label string, at *plan.SupportLine) {
		if at == nil {
			return
		}
		end := "not known"
		if at.End != nil {
			end = *at.End
		}
		out = append(out, line{Text: fmt.Sprintf("%s: %s, %s (end of support: %s).", label, code(at.Line), say(p.words, "status", statusWords, at.Status), end)})
	}
	add("Today", s.Today)
	add("Suggested", s.Suggested)
	if f := s.Fallback; f != nil && (s.Today == nil || s.Today.Line != f.Line) && (s.Suggested == nil || s.Suggested.Line != f.Line) {
		add("Another supported line", f)
	}
	// What a file names is not in the record, only that it names the runtime.
	var said []string
	if s.Today == nil && s.Runtime == nil {
		said = append(said, "Which line of "+s.Name+" the project uses today is not in the saved data.")
	}
	if n := len(s.DeclaredIn); n > 0 {
		verb := "name"
		if n == 1 {
			verb = "names"
		}
		said = append(said, fileNoun.count(n)+" "+verb+" "+s.Name+":")
	}
	if len(said) > 0 {
		out = append(out, line{Text: strings.Join(said, " "), Names: names{fileNoun, codes(s.DeclaredIn)}})
	}
	return out
}

func (p *project) limits() (warning, bool) {
	w := warning{Label: "Limits of this plan", Amber: true}
	if p.Beside != nil && p.Beside.Limits != nil && p.Beside.Limits.State == plan.LimitsPartial {
		var reasons []string
		for _, r := range p.Beside.Limits.Reasons {
			reasons = append(reasons, r.Text)
		}
		text := "Audit's search for repairs is partial."
		if len(reasons) > 0 {
			text += " Its reasons:"
		}
		w.Lines = append(w.Lines, line{Text: text, Names: names{reasonNoun, reasons}})
	}
	for _, o := range p.Open {
		if o.About == aboutStaysOpen { // section 5 says it, where the list stands
			continue
		}
		w.Lines = append(w.Lines, p.open(o))
	}
	return w, len(w.Lines) > 0
}

func (p *project) notSeen() (warning, bool) {
	return warning{Label: "What the plan cannot see", Amber: true, Lines: []line{{Text: "The plan is made from saved dependency data. " +
		"It does not say that the project installs, builds or runs, and it does not see an API that moved to another name."}}}, true
}

func (p *project) tests() (warning, bool) {
	return warning{Label: "Tests", Amber: true, Lines: []line{{Text: "Audit did not look for tests."}}}, true
}

func (p *project) newAdvisories() (warning, bool) {
	return warning{Label: "New advisories", Amber: true, Lines: []line{{Text: notAtThisTime +
		" A new version can have advisories that the project does not have today."}}}, true
}

func (p *project) aToB() (warning, bool) {
	return warning{Label: "A does not lead to B", Amber: true, Lines: []line{{Text: "Not checked: whether Option B can still be reached after Option A is merged."}}},
		p.Shape == plan.ShapeFork
}

func (p *project) forcedVersions() (warning, bool) {
	w := warning{Label: "Forced versions", Amber: true}
	_, all := split(p.Steps)
	for _, part := range p.byPart(all) {
		w.Lines = append(w.Lines, line{Text: part.says + forcedNoun.count(len(part.steps)) + ":", Names: stepNames(part.steps)})
		if credit := p.part(part.place).ForcedClears; credit.Value != nil {
			w.Lines = append(w.Lines, line{Text: fmt.Sprintf("Audit credits %s with %s, in Audit's own order. The count at the end includes that.", them(len(part.steps)), p.noun.count(*credit.Value))})
		} else {
			w.Lines = append(w.Lines, p.open(*credit.Open))
		}
	}
	return w, len(w.Lines) > 0
}

func (p *project) exploited() (warning, bool) {
	w := warning{Label: "Known to be exploited"}
	if missing := p.besideMissing(); missing != nil {
		return warning{Label: w.Label, Lines: []line{*missing}}, p.NoPlan == nil
	}
	e := p.Beside.Exploited
	var notKnown []string
	for _, entry := range e.Entries {
		w.Amber = true
		var at []string
		is := func(state string) bool {
			return slices.ContainsFunc(entry.At, func(at plan.StateAt) bool { return at.State == state })
		}
		for _, state := range entry.At {
			at = append(at, "after "+p.stopName(state.Place)+": "+say(p.words, "state", exploitedWords, state.State))
		}
		text := code(entry.Package + " " + entry.Version)
		if len(at) > 0 {
			text += ", " + strings.Join(at, "; ")
		}
		w.Lines = append(w.Lines, line{Text: text + ".", Links: []ref{linked(code(entry.ID), entry.URL)}})
		if is(plan.ExploitedNotKnown) && !slices.Contains(notKnown, entry.Package) {
			notKnown = append(notKnown, entry.Package)
		}
		if is(plan.ExploitedOpen) && !p.staysOpenAs(entry.Package, entry.Version) {
			w.Lines = append(w.Lines, line{Text: exploitedOtherName})
		}
	}
	if len(notKnown) > 0 {
		look := p.staysOpenLook()
		if look == "" {
			look = "dependencies.jsonl, the rows of " + listed(notKnown)
		}
		w.Lines = append(w.Lines, line{Text: exploitedNotKnown, Look: look})
	}
	if len(e.Entries) > 0 && p.twoStops() && p.end(plan.PlaceOptionA) == nil {
		w.Lines = append(w.Lines, line{Text: "After the first place to stop: not worked out for this part alone."})
	}
	affected := p.Affected.Value == nil || *p.Affected.Value > 0
	switch {
	case e.List == plan.ListNotRead:
		w.Amber = true
		w.Lines = append(w.Lines, line{Text: listNotWhole})
		return w, p.NoPlan == nil || affected || len(e.Entries) > 0
	case len(e.Entries) == 0:
		w.Lines = []line{{Text: "None of the advisories that Audit found for this project is on the list."}}
		return w, p.NoPlan == nil
	}
	return w, true
}

func (p *project) youngReleases() (warning, bool) {
	w := warning{Label: "Under the minimum age"}
	if missing := p.besideMissing(); missing != nil {
		w.Lines = []line{*missing}
		return w, true
	}
	age := p.Beside.ReleaseAge
	switch age.State {
	case plan.AgeNotApplied:
		w.Amber = true
		w.Lines = append(w.Lines, line{Text: "Audit applies no minimum age here. Nobody checked the age of a target."})
	case plan.AgeNotKnown:
		w.Amber = true
		w.Lines = append(w.Lines, line{Text: ageNotKnown, Look: "remediation.json, the release age of " + projectAt(p.Dir)})
	default:
		text := "The minimum age of a release is not known"
		if age.Minutes != nil {
			text = "The minimum age of a release is " + minutes(*age.Minutes)
		}
		w.Lines = append(w.Lines, line{Text: text + ". Its source: " + orNotKnown(age.Source) + "."})
	}
	var passed []string
	for _, r := range age.PassedOver {
		passed = append(passed, code(r.Package+" "+r.Version))
	}
	switch {
	case len(passed) > 0:
		w.Amber = true
		were := "releases were"
		if len(passed) == 1 {
			were = "release was"
		}
		w.Lines = append(w.Lines, line{Text: fmt.Sprintf("%d %s passed over as too young:", len(passed), were), Names: names{releaseNoun, passed}})
	case age.State == plan.AgeApplied:
		w.Lines = append(w.Lines, line{Text: "No release was passed over as too young."})
	}
	if age.NewUnchecked {
		w.Amber = true
		w.Lines = append(w.Lines, line{Text: "Nobody checked the age of the packages that an upgrade newly brings in."})
	}
	return w, true
}

func minutes(n int) string {
	text := noun{"minute", "minutes"}.count(n)
	if n >= 60 && n%60 == 0 {
		text += " (" + noun{"hour", "hours"}.count(n/60) + ")"
	}
	return text
}

func (p *project) size() (warning, bool) {
	return warning{Label: "Size", Lines: []line{{Text: "The size of each pull request is not known at this stage."}}}, true
}

func (p *project) otherVersions() (warning, bool) {
	w := warning{Label: "Other versions than asked for", Amber: true}
	for _, part := range p.byPart(p.Steps) {
		accepted, notKnown := 0, 0
		for _, s := range part.steps {
			switch s.Forced {
			case plan.ForcedYes:
				accepted++
			case plan.ForcedNotKnown:
				notKnown++
			}
		}
		if accepted > 0 {
			each := "Each"
			if accepted == 1 {
				each = "It"
			}
			w.Lines = append(w.Lines, line{Text: part.says + forcedNoun.count(accepted) + ". " + each + " gives at least one library another version than it asks for."})
		}
		if notKnown > 0 {
			w.Lines = append(w.Lines, line{Text: part.says + "Whether a library accepts " + forcedNoun.count(notKnown) + " is not known, because its range could not be read."})
		}
	}
	if p.Beside != nil && len(p.Beside.Fit) > 0 {
		var facts []string
		for _, n := range p.Beside.Fit {
			facts = append(facts, n.Text)
		}
		w.Lines = append(w.Lines, line{Text: "What Audit saved about versions that do not fit together:", Names: names{factNoun, facts}})
	}
	return w, len(w.Lines) > 0
}
