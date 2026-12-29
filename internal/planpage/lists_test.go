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
	for name, r := range everyPage(t) {
		doc := drawn(t, r)
		for i, p := range r.Projects {
			id := fmt.Sprintf("p%d", i+1)
			if !strings.Contains(doc, `id="`+id+`-warnings"`) || p.Beside == nil {
				continue
			}
			t.Run(name+" "+p.Dir, func(t *testing.T) {
				got := labelsOf(part(t, doc, id+"-warnings"))
				for _, s := range p.Beside.Support {
					has(t, "Runtime", got["Runtime"].text, runtimeText(s))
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
	if age.Minutes != nil {
		has(t, "the minimum age", got.text, "The minimum age of a release is "+many(*age.Minutes, "minute", "minutes"))
	}
	if len(passed) == 0 {
		return 0
	}
	has(t, "the minimum age", got.text, many(len(passed), "release was", "releases were")+" passed over as too young: "+listText(passed, "release", "releases"))
	return 1
}

func exploitedLabel(t *testing.T, p plan.Project, got label) {
	t.Helper()
	text := ""
	for _, e := range p.Beside.Exploited.Entries {
		text += e.Package + " " + e.Version
		for i, at := range e.At {
			text += map[bool]string{true: ", ", false: "; "}[i == 0] + "after " + placeText(p, at.Place) + ": " +
				map[string]string{plan.ExploitedCleared: "cleared", plan.ExploitedOpen: "still open", plan.ExploitedNotKnown: "not known"}[at.State]
		}
		text += ". " + e.ID + " "
		for _, at := range e.At {
			if at.State == plan.ExploitedNotKnown {
				text += exploitedNotKnown + lookText("dependencies.jsonl, the rows of "+e.Package) + " "
				break
			}
		}
	}
	if text = flat(text); !strings.HasPrefix(got.text, text) || (text != "") != (got.amber && len(p.Beside.Exploited.Entries) > 0) {
		t.Errorf("known to be exploited: amber %v, %q, want %q", got.amber, got.text, text)
	}
}

func TestStaysOpenHasTheRowsOfTheRecord(t *testing.T) {
	titles := map[string]int{}
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		if p.Beside == nil {
			return
		}
		section := part(t, doc, id+"-open")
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
		for i, end := range p.Ends {
			sum := 0
			for _, e := range p.Beside.StaysOpen {
				if slices.Contains(e.OpenAt, end.Place) {
					sum += e.Count
				}
			}
			if sum > 0 {
				has(t, "the end", plain(section), "After "+placeText(p, p.Ends[i].Place)+", "+unitText(p, sum)+map[bool]string{true: " stays open.", false: " stay open."}[sum == 1])
			}
		}
	})
	if titles["Open after each"] == 0 || titles["Open only after"] < 2 || titles["Open after everything"] == 0 {
		t.Errorf("the records show only the tables %v", titles)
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

// TestMattersListTheStepsOfTheRecord reads the two cards of section 1 that name steps.
func TestMattersListTheStepsOfTheRecord(t *testing.T) {
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		word := card(t, doc, id, "Needs your word")
		for _, row := range rowsOfRecord(p) {
			u, major := row.units[0], ""
			for at := u; at.Parent != "" && major == ""; {
				if at = unitAt(p, at.Parent); at.Kind == plan.UnitSteps && at.Place == plan.PlaceOptionB {
					for _, below := range rowsOfRecord(p) {
						if below.units[0].ID == at.ID {
							major = below.name
						}
					}
				}
			}
			it := map[bool]string{true: "it stands", false: "they stand"}[len(row.units) == 1]
			switch u.Kind {
			case plan.UnitForced:
				want := namesText(unitSteps(p, row.units...))
				if major != "" {
					want += " Merged only with the major upgrade that " + it + " on: " + major + "."
				}
				has(t, row.name, word, strings.Replace(row.name, "Beside", "beside", 1)+" "+want+" Today the remediation Agent")
			case plan.UnitRuntime:
				has(t, row.name, word, raiseText(p, u.Runtime))
				if waiting := unitSteps(p, over(p, u.ID)...); len(waiting) > 0 {
					has(t, row.name, word, many(len(waiting), "step waits", "steps wait")+" for it: "+namesText(waiting))
				}
				if major != "" {
					has(t, row.name, word, "Merged only with the major upgrade that it stands on: "+major+".")
				}
			}
		}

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
		if text = flat(text); (text == "") != (major == "") || !strings.HasPrefix(major, text) {
			t.Errorf("the major upgrade is %q, want %q", major, text)
		}
	})
}

func TestSourceHasTheListsOfTheRecord(t *testing.T) {
	seen := map[string]bool{}
	for name, r := range everyPage(t) {
		t.Run(name, func(t *testing.T) {
			doc := drawn(t, r)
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
					continue
				}
				nothing := func(list []string) string { return cmp.Or(strings.Join(list, " "), "Nothing.") }
				has(t, "the checks", plain(cards[i]), flat("What was checked "+nothing(p.Beside.Checks.Done)+" What was not checked "+nothing(p.Beside.Checks.NotDone)))
				referencesOf(t, p, references[i], seen)
			}
		})
	}
	for _, what := range []string{"modified", "limits", "schedule", "no address"} {
		if !seen[what] {
			t.Errorf("no record shows: %s", what)
		}
	}
}

func referencesOf(t *testing.T, p plan.Project, section string, seen map[string]bool) {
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
	text := "No step writes a release."
	if len(rows) > 0 {
		text = fmt.Sprintf("The releases that the steps write: %d Release Published %s", len(rows), strings.Join(rows, " "))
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
	section, _, _ = strings.Cut(section, "</section>")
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
