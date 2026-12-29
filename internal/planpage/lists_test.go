package planpage

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// label is a warning as the page prints it.
type label struct {
	amber bool
	text  string
}

func labelsOf(section string) map[string]label {
	out := map[string]label{}
	for _, w := range regexp.MustCompile(`(?s)<div class="warn( info)?"><h4>(.*?)</h4><div>(.*?)</div></div>`).FindAllStringSubmatch(section, -1) {
		out[w[2]] = label{w[1] == "", plain(w[3])}
	}
	return out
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

func TestWarningsHaveTheListsOfTheRecord(t *testing.T) {
	young := 0
	for _, at := range allPages(t) {
		name, r, doc := at.name, at.record, at.doc
		for i, p := range r.Projects {
			id := fmt.Sprintf("p%d", i+1)
			if !strings.Contains(doc, `id="`+id+`-warnings"`) || p.Beside == nil {
				continue
			}
			t.Run(name+" "+p.Dir, func(t *testing.T) {
				got := labelsOf(part(t, doc, id+"-warnings"))
				text, amber := runtimeWarningText(r, p)
				is(t, "Runtime", got["Runtime"].text, text)
				if got["Runtime"].amber != amber {
					t.Errorf("the runtime needs the eye: %v, want %v", got["Runtime"].amber, amber)
				}
				is(t, "Limits of this plan", got["Limits of this plan"].text, limitsText(p))
				if p.NoPlan == nil {
					is(t, "Across a line", got["Across a line"].text, acrossText(p))
					is(t, "Forced versions", got["Forced versions"].text, forcedVersionsText(p))
					is(t, "Other versions than asked for", got["Other versions than asked for"].text, otherText(p))
					young += youngLabel(t, p, got["Under the minimum age"])
				}
				exploitedLabel(t, p, got["Known to be exploited"])
			})
		}
	}
	if young < 2 {
		t.Errorf("%d projects have a release that was passed over", young)
	}
}

func limitsText(p plan.Project) string {
	text := ""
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
			text += " " + openWords[o.Reason] + lookText(o.Look)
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
	if steps := where(where(p.Steps, leaves), ordinaryStep); len(steps) > 0 {
		text += " " + stepsText(len(steps)) + " " + leaveText(len(steps)) + " version line, so code changes are likely (a hint from the version numbers): " + namesText(steps)
	}
	if steps := where(where(p.Steps, leaves), forcedStep); len(steps) > 0 {
		text += " " + forcedText(len(steps)) + " " + leaveText(len(steps)) + " version line: " + namesText(steps)
	}
	if moved := crossed(p.Steps); len(moved) > 0 {
		text += " " + many(len(moved), "package moves", "packages move") + " across a version line as part of a step: " + listText(moved, "package", "packages")
	}
	return text
}

func forcedVersionsText(p plan.Project) string {
	text := ""
	for _, place := range []string{plan.PlaceCommon, plan.PlaceOptionA, plan.PlaceOptionB} {
		steps := where(where(p.Steps, forcedStep), func(s plan.Step) bool { return s.Place == place })
		if len(steps) == 0 {
			continue
		}
		name := map[string]string{plan.PlaceOptionA: "Option A: ", plan.PlaceOptionB: "Option B: "}[place]
		if place == plan.PlaceCommon && p.Shape != plan.ShapeOneStack {
			name = "Common pull requests: "
		}
		text += " " + name + forcedText(len(steps)) + ": " + namesText(steps)
		if open := partOf(p, place).ForcedClears.Open; open != nil {
			text += " Not worked out for this part alone." + lookText(open.Look)
			continue
		}
		sum := 0
		for _, s := range steps {
			sum += *s.Clears.Value
		}
		text += " Audit credits " + map[bool]string{true: "it", false: "them"}[len(steps) == 1] + " with " + unitText(p, sum) + ", in Audit's own order. The count at the end includes that."
	}
	return text
}

func otherText(p plan.Project) string {
	text := ""
	if n := len(where(p.Steps, func(s plan.Step) bool { return s.Forced == plan.ForcedYes })); n > 0 {
		text += forcedText(n) + ". Each gives at least one library another version than it asks for."
	}
	if n := len(where(p.Steps, func(s plan.Step) bool { return s.Forced == plan.ForcedNotKnown })); n > 0 {
		text += " For " + forcedText(n) + " this is not known, because a library's range could not be read."
	}
	var facts []string
	for _, fact := range p.Beside.Fit {
		facts = append(facts, fact.Text)
	}
	if len(facts) > 0 {
		text += " What Audit saved about versions that do not fit together: " + listText(facts, "fact", "facts")
	}
	return text
}

// youngLabel returns how many projects of its record name a release that was passed over.
func youngLabel(t *testing.T, p plan.Project, got label) int {
	t.Helper()
	age := p.Beside.ReleaseAge
	var passed []string
	for _, r := range age.PassedOver {
		passed = append(passed, r.Package+" "+r.Version)
	}
	if want := len(passed) > 0 || age.State != plan.AgeApplied || age.NewUnchecked; got.amber != want {
		t.Errorf("the minimum age needs the eye: %v, want %v", got.amber, want)
	}
	text := ""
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
	is(t, "the minimum age", got.text, text)
	return min(1, len(passed))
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
	for _, s := range p.Beside.Support {
		if s.Runtime == nil {
			text += " No change of " + s.Name + " is planned. " + runtimeText(s)
			amber = amber || s.Today == nil || s.Today.Status != plan.StatusSupported
		}
	}
	return text, amber
}

func exploitedLabel(t *testing.T, p plan.Project, got label) {
	t.Helper()
	entries := p.Beside.Exploited.Entries
	text := ""
	var unknown []string
	for _, e := range entries {
		text += " " + e.Package + " " + e.Version
		open, notKnown := false, false
		for i, at := range e.At {
			text += map[bool]string{true: ", ", false: "; "}[i == 0] + "after " + placeText(p, at.Place) + ": " +
				map[string]string{plan.ExploitedCleared: "cleared", plan.ExploitedOpen: "still open", plan.ExploitedNotKnown: "not known"}[at.State]
			open, notKnown = open || at.State == plan.ExploitedOpen, notKnown || at.State == plan.ExploitedNotKnown
		}
		text += ". " + e.ID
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
		text += " The list of known-exploited advisories did not answer for every advisory of this project, so one that is not named here can still be on it."
	case !amber && p.NoPlan == nil:
		text = "None of this project's advisories is on the list."
	}
	is(t, "known to be exploited", got.text, text)
	if got.amber != amber {
		t.Errorf("known to be exploited needs the eye: %v, want %v", got.amber, amber)
	}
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
		case p.Affected.Value == nil:
			text += " After " + name + ": not known, because " + noCount
			open++
		case e.Cleared.Value == nil:
			text += " After " + name + ": " + alone
			open++
		case *p.Affected.Value > *e.Cleared.Value:
			left := *p.Affected.Value - *e.Cleared.Value
			text += " After " + name + ", " + unitText(p, left) + map[bool]string{true: " stays open.", false: " stay open."}[left == 1]
			open++
		case len(p.Ends) > 1:
			text += " After " + name + ": nothing."
		}
	}
	if open == 0 {
		text = "Nothing, when every planned pull request is merged and holds. Run Audit again after the work to confirm."
	}
	if hasTwoStops(p) && len(p.Ends) == 1 {
		text += " What stays open after the first place to stop: " + alone
	}
	if p.Beside == nil {
		return text + map[bool]string{true: " Which they are, and why: " + lowerNo(missingText(p))}[open > 0]
	}
	if looks := cutLooks(p); len(looks) > 0 {
		text += " The counts are complete, but the list is not: a package that stays open can be missing by name, or without its advisories." + lookText(strings.Join(looks, "; "))
	}
	on := p.Beside.JudgedOn
	if on == nil || on.Line == nil || on.IsToday != plan.IsTodayYes {
		return text
	}
	for _, r := range p.Runtimes {
		var moved []string
		for _, e := range p.Beside.StaysOpen {
			for _, o := range e.Packages {
				for _, s := range p.Steps {
					waits := s.Runtime.State == plan.RuntimeNeeded && s.Runtime.Runtime == r.ID && r.Name == on.Name
					for _, m := range s.Moves {
						if name := o.Name + " " + o.Version; waits && m.Name+" "+m.From == name && !slices.Contains(moved, name) &&
							(s.Place == plan.PlaceCommon || slices.Contains(e.OpenAt, s.Place)) {
							moved = append(moved, name)
						}
					}
				}
			}
		}
		if len(moved) > 0 {
			text += " What stays open was worked out on " + on.Name + " " + *on.Line + ", the runtime of today. For these the plan also has a step that waits for the change of " +
				on.Name + ": " + listText(moved, "package", "packages")
		}
	}
	return text
}

func TestStaysOpenHasTheRowsOfTheRecord(t *testing.T) {
	titles := map[string]int{}
	waiting := 0
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		section := part(t, doc, id+"-open")
		above, _, _ := strings.Cut(section, `<div class="scroll"`)
		is(t, "what stays open", plain(above), staysText(p))
		waiting += strings.Count(staysText(p), "that waits for the change of")
		if p.Beside == nil {
			return
		}
		got := map[string][]string{}
		for _, table := range strings.Split(section, "<table")[1:] {
			title := plain(table[strings.Index(table, "<caption>"):strings.Index(table, "</caption>")])
			_, body, _ := strings.Cut(table, "<tbody>")
			if _, twice := got[title]; twice {
				t.Errorf("two tables %q", title)
			}
			for _, row := range strings.Split(body, "<tr>")[1:] {
				var cells []string
				for _, cell := range cellsOf(row) {
					cells = append(cells, plain(cell))
				}
				got[title] = append(got[title], strings.Join(cells, " | "))
			}
		}
		want := map[string][]string{}
		for _, e := range p.Beside.StaysOpen {
			title := "Open after each of the two"
			switch {
			case len(p.Ends) == 1:
				title = "Open after " + placeText(p, p.Ends[0].Place)
			case len(e.OpenAt) == 1:
				title = "Open only after " + placeText(p, e.OpenAt[0])
			}
			titles[strings.Join(strings.Fields(title)[:3], " ")]++
			_, unit, _ := strings.Cut(unitText(p, 2), " ")
			title += ". The numbers count " + unit + "."
			want[title] = append(want[title], strings.Join(openRow(p, e), " | "))
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("the tables are\n%v, want\n%v", got, want)
		}
	})
	if titles["Open after each"] == 0 || titles["Open only after"] < 2 || titles["Open after everything"] == 0 {
		t.Errorf("the records show only the tables %v", titles)
	}
	if waiting < 2 {
		t.Errorf("%d records have a package that stays open and a step that waits", waiting)
	}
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
		advisories = append(advisories, a.ID)
	}
	name, title := listText(packages, "package", "packages"), many(len(advisories), "advisory", "advisories")
	if e.PackagesMore > 0 {
		name += fmt.Sprintf(" and %d more, which the saved list left out", e.PackagesMore)
	}
	if e.AdvisoriesMore > 0 {
		title += fmt.Sprintf(", and %d more, which the saved list left out", e.AdvisoriesMore)
	}
	word := map[string]string{"critical": "Critical", "high": "High", "moderate": "Moderate", "low": "Low", "unknown": "Unknown"}[e.Severity]
	return []string{flat(name), strconv.Itoa(e.Count), word, flat(title + " " + strings.Join(advisories, " ")), cmp.Or(e.Reason.Text, "Not known."), cmp.Or(e.Way.Text, "Not known.")}
}

// TestMajorUpgradeListsTheStepsOfTheRecord reads that card of section 1. wordText retells the other one.
func TestMajorUpgradeListsTheStepsOfTheRecord(t *testing.T) {
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		text := ""
		var ordinary []plan.Step
		for _, u := range p.Units {
			if u.Kind == plan.UnitSteps && u.Place == plan.PlaceOptionB {
				ordinary = append(ordinary, unitSteps(p, u)...)
			}
		}
		add := func(one, more string, fits func(line string) bool) {
			if steps := where(ordinary, func(s plan.Step) bool { return fits(s.Line) }); len(steps) > 0 {
				text += " " + many(len(steps), "step "+one, "steps "+more) + " " + namesText(steps)
			}
		}
		add("leaves its version line:", "leave their version line:", func(line string) bool { return line == plan.LineLeaves })
		add("of which it is not known whether it leaves its line:", "of which it is not known whether they leave their line:", func(line string) bool { return line == plan.LineNotStated })
		add("that needs one of these, or that only Option B holds:", "that need one of these, or that only Option B holds:", func(line string) bool { return line != plan.LineLeaves && line != plan.LineNotStated })
		major := card(t, doc, id, "Major upgrade")
		if text != "" {
			text += " " + majorText(p)
		}
		is(t, "the major upgrade", major, text)
	})
}

func TestSourceHasTheListsOfTheRecord(t *testing.T) {
	seen := map[string]bool{}
	for _, at := range allPages(t) {
		name, r, doc := at.name, at.record, at.doc
		t.Run(name, func(t *testing.T) {
			source := part(t, doc, "source")
			got := map[string]string{}
			for _, row := range strings.Split(source, "<tr>")[2:] {
				if cells := cellsOf(row); len(cells) == 2 {
					got[plain(cells[0])] = plain(cells[1])
				}
			}
			build := r.Identity.Build.AuditVersion
			if r.Identity.Build.VCSRevision != "" {
				build += ", revision " + r.Identity.Build.VCSRevision
			}
			if m := r.Identity.Build.VCSModified; m != nil && *m {
				build += ", with changes that are not in that revision"
				seen["modified"] = true
			}
			is(t, "the record", got["The plan's record"], "remediation-plan.json, written by Audit "+build+".")
			evaluator := "not known"
			if r.Identity.Evaluator != nil {
				evaluator = strconv.Itoa(*r.Identity.Evaluator)
			}
			is(t, "the evaluator", got["The plan's evaluator"], "Version "+evaluator+".")
			if r.Run != nil {
				assessed := ": not known"
				if r.Run.AssessedAt != nil {
					assessed = " " + timeSaid(*r.Run.AssessedAt)
				}
				has(t, "the header", plain(doc), "Revision "+deref(r.Identity.Revision, "not known")+" · evidence assessed"+assessed+" · scope "+r.Run.Scope)
				var sources []string
				for _, s := range r.Run.Sources {
					sources = append(sources, s.Name+": "+cmp.Or(strings.Join(s.Statuses, ", "), "no state is saved"))
				}
				is(t, "the run", got["The run"], "Made by Audit "+r.Run.AuditVersion+".")
				is(t, "the sources", got["Advisory sources, with the states that Audit saved"], cmp.Or(strings.Join(sources, " "), "None is saved."))
				is(t, "the limits", got["Limits of the run"], cmp.Or(strings.Join(r.Run.Limits, " "), "None is saved."))
				seen["limits"] = seen["limits"] || len(r.Run.Limits) > 1
			}
			cards := strings.Split(source, `<section class="card checked">`)[1:]
			references := strings.Split(part(t, doc, "references"), `<section class="card">`)[1:]
			for i, p := range r.Projects {
				if p.Beside == nil {
					has(t, "the checks", plain(cards[i]), missingText(p))
					continue
				}
				nothing := func(list []string) string { return cmp.Or(strings.Join(list, " "), "Nothing.") }
				has(t, "the checks", plain(cards[i]), flat("What was checked "+nothing(p.Beside.Checks.Done)+" What was not checked "+nothing(p.Beside.Checks.NotDone)))
				referencesOf(t, p, references, seen)
			}
		})
	}
	for _, what := range []string{"modified", "limits", "schedule", "no address", "no release"} {
		if !seen[what] {
			t.Errorf("no record shows: %s", what)
		}
	}
}

func referencesOf(t *testing.T, p plan.Project, cards []string, seen map[string]bool) {
	t.Helper()
	var rows []string
	for _, target := range p.Beside.Targets {
		published := "Not known"
		if target.Published != nil {
			published = timeSaid(*target.Published)
		}
		if row := target.Package + " " + target.Version + " " + published; !slices.Contains(rows, row) {
			rows = append(rows, row)
		}
	}
	text := ""
	if len(rows) > 0 {
		text = fmt.Sprintf("The releases that the steps write: %d Release Published %s", len(rows), strings.Join(rows, " "))
	}
	writes := where(p.Steps, func(s plan.Step) bool {
		return slices.ContainsFunc(s.Edits, func(e plan.Edit) bool { return !e.Removes })
	})
	lost := where(writes, func(s plan.Step) bool {
		return !slices.ContainsFunc(p.Beside.Targets, func(o plan.TargetRelease) bool { return o.Place == s.Place && o.Step == s.ID })
	})
	if len(writes) == 0 && p.NoPlan == nil {
		text += "No step writes a release."
		seen["no release"] = true
	} else if len(lost) > 0 {
		text += fmt.Sprintf(" Steps that write a release which the list of this record does not have: %d of %d.", len(lost), len(writes))
	}
	for _, s := range p.Beside.Support {
		text += " The schedule of support of " + s.Name + ", read on " + deref(s.ScheduleRead, "a day that is not known") + ":"
		if s.ScheduleURL == nil {
			text += " its address is not known."
			seen["no address"] = true
			continue
		}
		text += " " + strings.TrimPrefix(*s.ScheduleURL, "https://")
		seen["schedule"] = true
	}
	at := slices.IndexFunc(cards, func(card string) bool {
		return strings.HasPrefix(plain(card), "References for project "+flat(p.Dir+" ("+p.Ecosystem+")"))
	})
	if at < 0 || text == "" {
		is(t, "the references", map[bool]string{true: "", false: "a card"}[at < 0], text)
		return
	}
	section, _, _ := strings.Cut(cards[at], "</section>")
	is(t, "the references", plain(section[strings.Index(section, "</h3>"):]), text)
}

func deref(text *string, or string) string {
	if text == nil {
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
		counted := unitText(p, *p.Affected.Value) + " today: " + severityText(p.Beside.Severity[0]) + ". This counts every affected package, listed below or not."
		has(t, name, text, counted)
		rows := ""
		for _, pin := range p.Beside.Pins {
			rows += " " + pin.Package + " " + pin.Today + " " + pin.Fixed
		}
		has(t, name, text, some+" Package Pinned today Release with a fix"+rows)
	}
	lacks(t, "without pins", firstPart(t, made(t, without("quarry", plan.AboutPlan, plan.NoPlanNoStepFound)), "-decide"), "This table", "listed below")
}
