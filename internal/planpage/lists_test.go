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

// The second computation of the header and of sections 4 to 7. numbers_test.go puts a page together.

func aboutText(r plan.Record) string {
	text := "Revision " + deref(r.Identity.Revision, "not known")
	switch {
	case r.Run == nil:
		return text + " · Evidence assessed, scope: not in this record"
	case r.Run.AssessedAt == nil:
		text += " · evidence assessed: not known"
	default:
		text += " · evidence assessed " + timeSaid(*r.Run.AssessedAt)
	}
	return text + " · scope " + r.Run.Scope
}

// hasWarnings says whether a part has a section 4. A plan always has one.
func hasWarnings(r plan.Record, p plan.Project) bool { return warningsText(r, p, "") != "" }

// noNumbers says whether a part without a plan has only its reason: nobody counted, or nothing is affected.
func noNumbers(p plan.Project) bool {
	none := p.NoPlan.Reason == plan.NoPlanProjectNotAudited || p.Affected.Value != nil && *p.Affected.Value == 0
	return none && (p.Beside == nil || len(p.Beside.Pins) == 0)
}

func navText(r plan.Record) string {
	text := " {nav} {label Sections}"
	add := func(name, target string) { text += " " + name + " [→ #" + target + "]" }
	for i, p := range r.Projects {
		id := fmt.Sprintf("p%d", i+1)
		if len(r.Projects) > 1 || p.NoPlan != nil && noNumbers(p) {
			add("Project "+projectText(p), id)
			continue
		}
		add("1 What you must decide", id+"-decide")
		if p.NoPlan == nil {
			add("2 The picture of the plan", id+"-picture")
			add("3 Each pull request", id+"-requests")
		}
		if hasWarnings(r, p) {
			add("4 Warnings that need your eye", id+"-warnings")
		}
		if p.NoPlan == nil {
			add("5 What stays open", id+"-open")
		}
	}
	add("6 Where it came from", "source")
	add("7 References", "references")
	return text
}

func tableOfProjectsText(r plan.Record) string {
	var rows [][]string
	for i, p := range r.Projects {
		form, affected, cleared := "no plan: see below", "not worked out", []string{}
		if p.Affected.Value != nil {
			affected = unitText(p, *p.Affected.Value)
		}
		for _, end := range p.Ends {
			at, count := "", "not worked out"
			if len(p.Ends) > 1 {
				at = placeText(p, end.Place) + ": "
			}
			if end.Cleared.Value != nil {
				count = unitText(p, *end.Cleared.Value)
			}
			cleared = append(cleared, at+count+withText(upTo(p, end.Place)))
		}
		if p.NoPlan == nil {
			form = formSaid[p.Shape]
		} else {
			cleared = []string{"no plan"}
			if p.NoPlan.Reason == plan.NoPlanProjectNotAudited {
				affected = "not known: Audit did not audit this project"
			}
		}
		rows = append(rows, []string{fmt.Sprintf("%s [→ #p%d]", projectText(p), i+1), form, affected, strings.Join(cleared, "; ")})
	}
	return " {scroll} {role region} {label The projects of this page} {tabindex 0} {wide} {caption} The projects of this page. The numbers of two projects are not added up." +
		tableText([]string{"Project", "Plan", "Affected today", "Cleared when every planned pull request is merged"}, rows...)
}

// amber has the labels that always need the eye, by the table of section 4 in the contract. The runtime, the exploited
// advisories and the minimum age need it by what they found, and "Size" only informs.
var amber = map[string]bool{"Across a line": true, "Limits of this plan": true, "What the plan cannot see": true, "Tests": true, "New advisories": true,
	"A does not lead to B": true, "Forced versions": true, "Other versions than asked for": true}

// warningsText has the twelve labels in their order. One without a text does not stand there.
func warningsText(r plan.Record, p plan.Project, id string) string {
	text := ""
	add := func(label, said string, eye bool) {
		if said = flat(said); said != "" {
			text += map[bool]string{true: " {warn} ", false: " {warn info} "}[eye || amber[label]] + "{h4} " + label + " " + said
		}
	}
	planned := p.NoPlan == nil
	across, runtime, runtimeEye := "", "", false
	runtime, runtimeEye = runtimeWarningText(r, p)
	if planned {
		across = acrossText(p)
	}
	add("Across a line", across, false)
	add("Runtime", runtime, runtimeEye)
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
	exploited, exploitedEye := exploitedText(p)
	add("Known to be exploited", exploited, exploitedEye)
	if planned {
		young, youngEye := youngText(p)
		add("Under the minimum age", young, youngEye)
		add("Size", "The size of each pull request is not known at this stage.", false)
		add("Other versions than asked for", otherText(p), false)
	}
	if text == "" {
		return ""
	}
	return headText("h3", id+"-warnings", "4 Warnings that need your eye") + text
}

func supportText(name string, l *plan.SupportLine) string {
	if l == nil {
		return ""
	}
	status := map[string]string{plan.StatusSupported: "supported", plan.StatusEnding: "support ends soon", plan.StatusEOL: "no longer supported", plan.StatusUnknown: "support not known"}[l.Status]
	end := "not known"
	if l.End != nil {
		end = *l.End
	}
	return fmt.Sprintf(" %s: %s, %s (end of support: %s).", name, l.Line, status, end)
}

// runtimeText is what the page says of the support of a runtime.
func runtimeText(s plan.Support) string {
	text := supportText("Today", s.Today) + supportText("Suggested", s.Suggested)
	same := func(l *plan.SupportLine) bool { return l != nil && s.Fallback != nil && l.Line == s.Fallback.Line }
	if !same(s.Today) && !same(s.Suggested) {
		text += supportText("Another supported line", s.Fallback)
	}
	if s.Today == nil && s.Runtime == nil {
		text += " Which line of " + s.Name + " the project uses today is not in the saved data."
	}
	if n := len(s.DeclaredIn); n > 0 {
		text += " " + many(n, "file names", "files name") + " " + s.Name + ": " + listText(s.DeclaredIn, "file", "files")
	}
	return flat(text)
}

func limitsText(p plan.Project) string {
	text := ""
	if p.Beside == nil {
		p.Beside = &plan.Beside{}
	}
	if l := p.Beside.Limits; l != nil && l.State == plan.LimitsPartial {
		text = "Audit's search for repairs is partial."
		var reasons []string
		for _, reason := range l.Reasons {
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
	text := ""
	if !p.VersionsStateLines {
		text = "The versions of this project state no line, so the plan cannot say which step is likely to need a code change."
	}
	leaves := func(s plan.Step) bool { return s.Line == plan.LineLeaves }
	return text + byParts(p, p.Steps, func(begin string, _ plan.Part, all []plan.Step) string {
		said := ""
		if steps := where(where(all, leaves), ordinaryStep); len(steps) > 0 {
			said += begin + stepsText(len(steps)) + " " + leaveText(len(steps)) + " version line, so code changes are likely (a hint from the version numbers): " + namesText(steps)
		}
		if steps := where(where(all, leaves), forcedStep); len(steps) > 0 {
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
		sum := 0
		for _, s := range steps {
			sum += *s.Clears.Value
		}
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
	if len(facts) > 0 {
		text += " What Audit saved about versions that do not fit together: " + listText(facts, "fact", "facts")
	}
	return text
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
	if age.NewUnchecked {
		text += " Nobody checked the age of the packages that an upgrade newly brings in."
	}
	return text, len(passed) > 0 || age.State != plan.AgeApplied || age.NewUnchecked
}

// runtimeWarningText names a planned change and points to section 1, which has its facts. A project
// without a plan has no section 1 for them.
func runtimeWarningText(r plan.Record, p plan.Project) (text string, amber bool) {
	planned := func(o plan.Project, name string) bool {
		return o.NoPlan == nil && slices.ContainsFunc(o.Runtimes, func(r plan.Runtime) bool { return r.Name == name && r.Change == plan.ChangeRaise })
	}
	for _, change := range p.Runtimes {
		amber = true
		if p.NoPlan != nil {
			text += " " + raiseText(p, change.ID) + ": in no plan, so no pull request is planned for it. " + changeText(p, change)
			continue
		}
		text += " " + raiseText(p, change.ID) + ": see section 1."
		parts := 0
		for _, o := range r.Projects {
			if planned(o, change.Name) {
				parts++
			}
		}
		if parts > 1 && change.Change == plan.ChangeRaise {
			text += fmt.Sprintf(" %d parts of this page raise it. Whether that is one change is not in the saved data.", parts)
		}
	}
	if p.Beside == nil {
		return text, amber
	}
	for _, s := range p.Beside.Support {
		if s.Runtime == nil {
			text += " No change of " + s.Name + " is planned. " + runtimeText(s)
			amber = amber || s.Today == nil || s.Today.Status != plan.StatusSupported
		}
	}
	return text, amber
}

func exploitedText(p plan.Project) (text string, eye bool) {
	if p.Beside == nil {
		return map[bool]string{true: missingText(p)}[p.NoPlan == nil], false
	}
	entries := p.Beside.Exploited.Entries
	var unknown []string
	for _, e := range entries {
		text += " " + e.Package + " " + e.Version
		open, notKnown := false, false
		for i, at := range e.At {
			text += map[bool]string{true: ", ", false: "; "}[i == 0] + "after " + placeText(p, at.Place) + ": " +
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
		if open && !listed {
			text += " Section 5 has no package of this name and version. It can stand there under the name of the installed copy."
		}
	}
	if len(unknown) > 0 {
		look := cmp.Or(strings.Join(cutLooks(p), "; "), "dependencies.jsonl, the rows of "+andText(unknown))
		text += " Where the state is not known, the saved data does not say whether that version stays open." + lookText(look)
	}
	if len(entries) > 0 && hasTwoStops(p) && len(p.Ends) == 1 {
		text += " After the first place to stop: not worked out for this part alone."
	}
	open := p.NoPlan == nil || p.Affected.Value == nil || *p.Affected.Value > 0
	amber := len(entries) > 0
	switch {
	case p.Beside.Exploited.List == plan.ListNotRead && (open || amber):
		amber = true
		text += " The list of known-exploited advisories is not known to have answered for every advisory of this project, so one that is not named here can still be on it."
	case !amber && p.NoPlan == nil:
		text = "None of the advisories that Audit found for this project is on the list."
	}
	return text, amber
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

// staysText is what section 5 says above its tables.
func staysText(p plan.Project) string {
	const alone = "not worked out for this part alone."
	text, open := "", 0
	for _, e := range p.Ends {
		name := placeText(p, e.Place)
		switch {
		case e.Cleared.Value == nil:
			text += " After " + name + ": " + alone
			open++
		case p.Affected.Value == nil:
			text += " After " + name + ": not known, because " + noCount
			open++
		case *e.Cleared.Value > *p.Affected.Value:
			text += " After " + name + ": not known, because " + tooMany
			open++
		case *p.Affected.Value > *e.Cleared.Value:
			left := *p.Affected.Value - *e.Cleared.Value
			text += " After " + name + ", " + unitText(p, left) + map[bool]string{true: " stays open.", false: " stay open."}[left == 1]
			open++
		case len(p.Ends) > 1:
			text += " After " + name + ": nothing of what Audit found."
		}
	}
	if open == 0 {
		text = "Nothing of what Audit found, when every planned pull request is merged and holds. Run Audit again after the work to confirm."
	}
	if hasTwoStops(p) && len(p.Ends) == 1 {
		text += " What stays open after the first place to stop: " + alone
	}
	if p.Beside == nil {
		return text + map[bool]string{true: " Which they are, and why: " + lowerNo(missingText(p))}[open > 0]
	}
	if looks := cutLooks(p); len(looks) > 0 {
		text += " The counts have all that Audit found, but the list does not: a package that stays open can be missing by name, or without its advisories." + lookText(strings.Join(looks, "; "))
	}
	on := p.Beside.JudgedOn
	if on == nil || on.Line == nil || on.IsToday != plan.IsTodayYes {
		return text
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
		return begin + "For these the plan also has a step that waits for the change of " + on.Name + ": " + listText(moved, "package", "packages")
	})
	if said != "" {
		text += " What stays open was worked out on " + on.Name + " " + *on.Line + ", the runtime of today." + said
	}
	return text
}

// staysTablesText has what is open at every end first, and then what is open at one end only.
func staysTablesText(r plan.Record, p plan.Project) string {
	if p.Beside == nil {
		return ""
	}
	text := ""
	table := func(title string, fits func(plan.StaysOpen) bool) {
		var rows [][]string
		for _, e := range p.Beside.StaysOpen {
			if fits(e) {
				rows = append(rows, openRow(p, e))
			}
		}
		if len(rows) > 0 {
			text += " {scroll}" + regionText(title, r, p) + "{wide} {caption} " + title + ". The numbers count " + unitOf(p) + "." +
				tableText([]string{"Package", "{n} Count", "Worst severity", "Advisories", "Why it stays open", "What would go on"}, rows...)
		}
	}
	if len(p.Ends) == 1 {
		table("Open after "+placeText(p, p.Ends[0].Place), func(plan.StaysOpen) bool { return true })
		return text
	}
	table("Open after each of the two", func(e plan.StaysOpen) bool { return len(e.OpenAt) == 2 })
	for _, end := range p.Ends {
		table("Open only after "+placeText(p, end.Place), func(e plan.StaysOpen) bool { return slices.Equal(e.OpenAt, []string{end.Place}) })
	}
	return text
}

func openRow(p plan.Project, e plan.StaysOpen) []string {
	var packages, advisories []string
	for _, o := range e.Packages {
		text := o.Name + " " + o.Version
		if len(e.Packages) > 1 || o.Count != e.Count {
			text += ", " + unitText(p, o.Count)
		}
		packages = append(packages, text)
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
	word := map[string]string{"critical": "Critical", "high": "High", "moderate": "Moderate", "low": "Low", "unknown": "Unknown"}[e.Severity]
	return []string{flat(name), strconv.Itoa(e.Count), "{tag sev-" + e.Severity + "} " + word, flat("{details} " + title + " " + strings.Join(advisories, " ")), cmp.Or(e.Reason.Text, "Not known."), cmp.Or(e.Way.Text, "Not known.")}
}

// ---- sections 6 and 7 ----

func sourceText(r plan.Record) string {
	build := cmp.Or(r.Identity.Build.AuditVersion, "not known")
	if r.Identity.Build.VCSRevision != "" {
		build += ", revision " + r.Identity.Build.VCSRevision
	}
	if m := r.Identity.Build.VCSModified; m != nil && *m {
		build += ", with changes that are not in that revision"
	}
	evaluator := "not known"
	if r.Identity.Evaluator != nil {
		evaluator = strconv.Itoa(*r.Identity.Evaluator)
	}
	rows := [][]string{{"Stage of this page", "Stage 1: from Audit's data alone."}, {"The plan's record", "remediation-plan.json, written by Audit " + build + "."},
		{"The plan's evaluator", "Version " + evaluator + "."}}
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
	text := headText("h2", "source", "6 Where it came from") + " {scroll} {role region} {label Where it came from} {tabindex 0}" + tableText([]string{"What", "Source"}, rows...)
	nothing := func(list []string) string { return cmp.Or(strings.Join(list, " "), "Nothing.") }
	for _, p := range r.Projects {
		text += " {card} {h3} What was checked for project " + projectText(p) + " "
		if p.Beside == nil {
			text += missingText(p)
			continue
		}
		text += "{options} {h4} What was checked " + nothing(p.Beside.Checks.Done) + " {h4} What was not checked " + nothing(p.Beside.Checks.NotDone)
	}
	return text
}

func referencesText(r plan.Record) string {
	text := headText("h2", "references", "7 References") + " An address that the registry's rule gives was not opened. An advisory is linked where it is named. " +
		"The list of known-exploited advisories is the catalog of CISA [→ https://www.cisa.gov/known-exploited-vulnerabilities-catalog] ."
	for _, p := range r.Projects {
		if card := flat(referencesOf(p)); card != "" {
			text += " {card} {h3} References for project " + projectText(p) + " " + card
		}
	}
	return text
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
		return fmt.Sprintf(" {details}%sThe releases that the steps write: %d", begin, len(rows)) + tableText([]string{"Release", "Published"}, rows...)
	})
	writes := where(p.Steps, func(s plan.Step) bool {
		return slices.ContainsFunc(s.Edits, func(e plan.Edit) bool { return !e.Removes })
	})
	if len(writes) == 0 && p.NoPlan == nil {
		text += " No step writes a release."
	}
	text += byParts(p, writes, func(begin string, _ plan.Part, steps []plan.Step) string {
		lost := where(steps, func(s plan.Step) bool {
			return !slices.ContainsFunc(p.Beside.Targets, func(o plan.TargetRelease) bool { return o.Place == s.Place && o.Step == s.ID })
		})
		if len(lost) == 0 {
			return ""
		}
		return fmt.Sprintf("%sSteps that write a release which the list of this record does not have: %d of %d.", begin, len(lost), len(steps))
	})
	for _, s := range p.Beside.Support {
		text += " The schedule of support of " + s.Name + ", read on " + deref(s.ScheduleRead, "a day that is not known") + ":"
		if s.ScheduleURL == nil {
			text += " its address is not known."
			continue
		}
		text += linkText(strings.TrimPrefix(*s.ScheduleURL, "https://"), s.ScheduleURL)
	}
	return text
}

func deref(text *string, or string) string {
	if text == nil || *text == "" {
		return or
	}
	return *text
}

// TestPinsAreNotTheWholeList: a project without an order names only the packages with a release that has
// a fix, so the page must not let the table stand for the count above it.
func TestPinsAreNotTheWholeList(t *testing.T) {
	const some = "This table lists only the affected packages for which Audit's search found a release with a fix. " +
		"An affected package without one is not in it, and it can be the most severe of all. Where to look: findings.json"
	quarry := changed(t, made(t, without("quarry", plan.AboutPlan, plan.NoPlanPinsWithoutOrder)), func(b *plan.Beside) {
		b.Pins = []plan.Pin{{Package: "chisel", Today: "0.3", Fixed: "0.4"}, {Package: "chisel", Today: "0.1", Fixed: "0.4"}}
	})
	for name, r := range map[string]plan.Record{"capital": saved(t, "capital"), "made-up": quarry} {
		p := r.Projects[0]
		text := firstPart(t, r, "-decide")
		counted := unitText(p, *p.Affected.Value) + " today: " + severityText(p.Beside.Severity[0]) + ". This counts every affected package that Audit found, listed below or not."
		has(t, name, text, counted)
		rows := ""
		for _, pin := range p.Beside.Pins {
			rows += " " + pin.Package + " " + pin.Today + " " + pin.Fixed
		}
		has(t, name, text, some+" Package Pinned today Release with a fix"+rows)
	}
	lacks(t, "without pins", firstPart(t, made(t, without("quarry", plan.AboutPlan, plan.NoPlanNoStepFound)), "-decide"), "This table", "listed below")
}
