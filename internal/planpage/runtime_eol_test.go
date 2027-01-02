package planpage

import (
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// dueRuntime is the raise of a runtime whose support ends, with its support beside the plan.
type dueRuntime struct {
	name, from, to, status, upgrade, end, next, newest, newestEnd string
}

var (
	nodeDue   = dueRuntime{"node", "22.x", "24.x", plan.StatusEnding, plan.UpgradeWithinLimit, "2027-04-30", "2028-04-30", "26.x", "2029-04-30"}
	phpDue    = dueRuntime{"php", "8.1.x", "8.3.x", plan.StatusEOL, plan.UpgradeEnded, "2025-12-31", "2027-12-31", "", ""}
	pythonDue = dueRuntime{"python", "3.11", "3.12", plan.StatusEnding, plan.UpgradeWithinLimit, "2027-10", "2028-10", "3.15", "2031-10"}
)

// record is a plan with that raise. The steps that wait for it come on top of one update.
func (d dueRuntime) record(t *testing.T, waiting ...string) plan.Record {
	t.Helper()
	steps := []plan.Step{madeStep("spoke")}
	for _, name := range waiting {
		steps = append(steps, madeStep(name, leaves, func(s *plan.Step) {
			s.Runtime = plan.StepRuntime{State: plan.RuntimeNeeded, Runtime: "engine", Requires: "9"}
		}))
	}
	in := madeProject("west", steps...)
	rt := kiln()
	rt.ID, rt.Name, rt.Line, rt.LineStatus, rt.TargetLine, rt.Upgrade, rt.LineEOL, rt.TargetEOL = "engine", d.name, d.from, d.status, d.to, d.upgrade, d.end, d.next
	if d.newest != "" {
		rt.Newest = &plan.RuntimeLine{Line: d.newest, End: d.newestEnd}
	}
	in.Runtimes = []plan.Runtime{rt}
	r := changed(t, made(t, in), func(b *plan.Beside) {
		b.Support = []plan.Support{{Runtime: ptr("engine"), Name: d.name, Today: &plan.SupportLine{Line: d.from, Status: d.status, End: ptr(d.end)},
			Suggested: &plan.SupportLine{Line: d.to, Status: plan.StatusSupported, End: ptr(d.next)}, DeclaredIn: []string{}}}
	})
	run := *r.Run
	run.AssessedAt = ptr("2026-12-29T23:30:00Z")
	r.Run = &run
	return r
}

// stepOfRuntime is the step of the raise on the page, as a person reads it.
func stepOfRuntime(t *testing.T, doc string) pathStop {
	t.Helper()
	for _, s := range readPath(t, doc, "p1") {
		if strings.Contains(s.Head, " → ") {
			return s
		}
	}
	t.Fatal("no step has the raise")
	return pathStop{}
}

// TestAStepBeforeTheEndOfSupport: the step of a due runtime has both marks, both dates and what follows, for three
// runtimes, whether or not another pull request is stacked on it.
func TestAStepBeforeTheEndOfSupport(t *testing.T) {
	for name, tc := range map[string]struct {
		due                 dueRuntime
		waiting             []string
		card, head          string
		merge, closed, last string
	}{
		"Node, and a step needs it": {nodeDue, []string{"sanitize-html"},
			"Node 22.x → 24.x, because support of Node 22.x ends on 2027-04-30. sanitize-html needs it too.",
			"Node 22.x → 24.x recommended Support of Node 22.x ends on 2027-04-30, in 4 months. It comes early, so problems with the new version show first.",
			"Merge: Node 24.x gets security fixes until 2028-04-30. Node 26.x gets them until 2029-04-30.",
			"Close without merging: you stay on Node 22.x, without security fixes after 2027-04-30. Close pull request 4 too: sanitize-html needs the new version.", "is stacked on it."},
		"PHP, ended, and nothing needs it": {phpDue, nil,
			"PHP 8.1.x → 8.3.x, because support of PHP 8.1.x ended on 2025-12-31.",
			"PHP 8.1.x → 8.3.x recommended Support of PHP 8.1.x ended on 2025-12-31. It comes early, so problems with the new version show first.",
			"Merge: PHP 8.3.x gets security fixes until 2027-12-31. Close",
			"Close without merging: you stay on PHP 8.1.x, without security fixes after 2025-12-31.", "Nothing is stacked on it, so you can close it alone."},
		"Python, a month, and two steps need it": {pythonDue, []string{"rim", "tyre"},
			"Python 3.11 → 3.12, because support of Python 3.11 ends on 2027-10. rim and tyre need it too.",
			"Support of Python 3.11 ends on 2027-10, in 9 months.",
			"Merge: Python 3.12 gets security fixes until 2028-10. Python 3.15 gets them until 2031-10.",
			"Close without merging: you stay on Python 3.11, without security fixes after 2027-10.", "stacked on it."},
	} {
		t.Run(name, func(t *testing.T) {
			r := tc.due.record(t, tc.waiting...)
			doc := drawn(t, r)
			step := stepOfRuntime(t, doc)
			has(t, "the card", cardsIn(t, doc), tc.card)
			has(t, "the step", step.Head, tc.head, tc.last)
			has(t, "its decision", step.Ask, "Decision required", tc.merge, tc.closed)
			lacks(t, "the page", plain(doc), "Optional", "optional")
			if difference := differenceOf(doc, r); difference != "" {
				t.Error(difference)
			}
		})
	}
}

// TestAStepFromALowerBound: when only the lowest allowed version is known, the plan keeps the upgrade, and the page says
// what to do first in place of the mark. It never says that the project runs on that version.
func TestAStepFromALowerBound(t *testing.T) {
	for name, tc := range map[string]struct {
		due     dueRuntime
		waiting []string
		file    string
		card    string
	}{
		"Node, and a step needs it": {nodeDue, []string{"sanitize-html"}, "package.json",
			"Node 22.x → 24.x, because the project allows Node 22.x, and support of Node 22.x ends on 2027-04-30. sanitize-html needs it too.|Node 22.x is the lowest version that package.json allows. Which one runs is not known."},
		"PHP, ended": {phpDue, nil, "composer.json",
			"PHP 8.1.x → 8.3.x, because the project allows PHP 8.1.x, and support of PHP 8.1.x ended on 2025-12-31.|PHP 8.1.x is the lowest version that composer.json allows. Which one runs is not known."},
		"Python, and two steps need it": {pythonDue, []string{"rim", "tyre"}, "pyproject.toml",
			"Python 3.11 → 3.12, because the project allows Python 3.11, and support of Python 3.11 ends on 2027-10. rim and tyre need it too.|Python 3.11 is the lowest version that pyproject.toml allows. Which one runs is not known."},
	} {
		t.Run(name, func(t *testing.T) {
			r := changed(t, tc.due.record(t, tc.waiting...), func(b *plan.Beside) {
				b.Support[0].LowerBound, b.Support[0].StatedBy = true, &plan.StatedBy{File: tc.file, Others: []plan.InFile{}}
			})
			name := runtimeName(tc.due.name)
			first := "First find out which " + name + " version runs. Name it in a version file, or measure it and pass it with --runtime-evidence. Then run Audit again."
			doc := drawn(t, r)
			step := stepOfRuntime(t, doc)
			has(t, "the cards", cardsIn(t, doc), strings.Split(tc.card, "|")...) // the source stands once per plan
			has(t, "the step", step.Head, "→ "+tc.due.to+" "+first+" Support of "+name)
			has(t, "its decision", step.Ask, "Decision required", "Close without merging: you stay on the "+name+" version of today.")
			lacks(t, "the step", step.Head+step.Ask, "recommended", "you stay on "+name)
			lacks(t, "the page", plain(doc), "maintenance easier")
			if difference := differenceOf(doc, r); difference != "" {
				t.Error(difference)
			}
			merged := drawnWork(t, r, workOf(r, func(plan.Project, plan.Unit) *plan.Request { return became(plan.WorkMerged) }))
			lacks(t, "the step after the decision", stepOfRuntime(t, merged).Head, "First find out", "recommended")
		})
	}
}

// TestAStepThatOnlyAnUpdateNeeds: without the end of support, neither the mark nor the reason stands there. The same
// holds for a record that does not say why the runtime changes.
func TestAStepThatOnlyAnUpdateNeeds(t *testing.T) {
	for _, upgrade := range []string{plan.UpgradeNeededByStep, ""} {
		due := nodeDue
		due.upgrade = upgrade
		r := due.record(t, "sanitize-html")
		doc := drawn(t, r)
		has(t, "the card", cardsIn(t, doc), "Node 22.x → 24.x, needed by sanitize-html.")
		lacks(t, "the card", cardsIn(t, doc), "because support")
		lacks(t, "the step", stepOfRuntime(t, doc).Head, "recommended", "Support of")
	}
}

// TestTheMonthsUntilTheEnd counts whole months, from the day on which Audit looked and never from today.
func TestTheMonthsUntilTheEnd(t *testing.T) {
	for _, tc := range []struct{ looked, end, want string }{
		{"2026-12-29T23:30:00Z", "2027-04-30", "ends on 2027-04-30, in 4 months."},
		{"2026-12-30T00:00:00Z", "2027-04-30", "ends on 2027-04-30, in 4 months."},
		{"2026-10-31T00:00:00Z", "2027-04-30", "ends on 2027-04-30, in 6 months."}, // the last day of a shorter month
		{"2026-12-29T23:30:00-05:00", "2027-04-29", "ends on 2027-04-29, in 3 months."},
		{"2027-03-30T00:00:00Z", "2027-04-30", "ends on 2027-04-30, in 1 month."},
		{"2027-04-01T00:00:00Z", "2027-04-30", "ends on 2027-04-30. It"},
		{"2026-12-01T00:00:00Z", "2027-10", "ends on 2027-10, in 10 months."},
		{"2026-12-02T00:00:00Z", "2027-10", "ends on 2027-10, in 9 months."},
		{"", "2027-04-30", "ends on 2027-04-30. It"},
		{"yesterday", "2027-04-30", "ends on 2027-04-30. It"},
	} {
		due := nodeDue
		due.end = tc.end
		r := due.record(t)
		if r.Run.AssessedAt = ptr(tc.looked); tc.looked == "" {
			r.Run.AssessedAt = nil
		}
		doc := drawn(t, r)
		has(t, tc.looked, stepOfRuntime(t, doc).Head, tc.want)
		if difference := differenceOf(doc, r); difference != "" {
			t.Error(difference)
		}
	}
}

// TestThePageSaysWhenAuditAddsTheUpgrade: between a year and the limit, the warnings say when the plan gets the upgrade.
func TestThePageSaysWhenAuditAddsTheUpgrade(t *testing.T) {
	for name, tc := range map[string]struct {
		runtime, line, end string
		months             int
		want               string
		change             func(*plan.Support)
	}{
		"a day":              {"node", "22.x", "2027-10-31", 6, "Node 22.x gets security fixes until 2027-10-31. The plan has no upgrade yet. Audit adds it 6 months before that day.", nil},
		"a month":            {"python", "3.11", "2027-10", 1, "Python 3.11 gets security fixes until 2027-10. The plan has no upgrade yet. Audit adds it 1 month before that month.", nil},
		"not known":          {"php", "8.3.x", "2027-12-31", 0, "The support of today's line ends soon, and the plan has no upgrade.", nil},
		"the end is missing": {"php", "8.3.x", "", 6, "The support of today's line ends soon, and the plan has no upgrade.", func(s *plan.Support) { s.Today.End = nil }},
		"no line of today":   {"php", "", "", 6, "Whether an upgrade is needed is not known, so none is planned.", func(s *plan.Support) { s.Today = nil }},
		"it has ended":       {"php", "8.1", "2025-12-31", 6, "The upgrade is needed, but this plan has no step for it.", func(s *plan.Support) { s.Today.Status = plan.StatusEOL }},
	} {
		t.Run(name, func(t *testing.T) {
			r := changed(t, made(t, madeProject("west", madeStep("spoke"))), func(b *plan.Beside) {
				b.Support = []plan.Support{{Name: tc.runtime, Today: &plan.SupportLine{Line: tc.line, Status: plan.StatusEnding, End: ptr(tc.end)},
					Suggested: &plan.SupportLine{Line: "99", Status: plan.StatusSupported}, DeclaredIn: []string{}, UpgradeMonths: tc.months}}
				if tc.change != nil {
					tc.change(&b.Support[0])
				}
			})
			doc := drawn(t, r)
			has(t, "the warnings", warnedOf(t, doc), tc.want)
			lacks(t, "the path", plain(doc), " → 99")
			if difference := differenceOf(doc, r); difference != "" {
				t.Error(difference)
			}
		})
	}
}

// TestTheTagGoesWithTheDecision: a runtime is recommended until its pull request is merged or closed.
func TestTheTagGoesWithTheDecision(t *testing.T) {
	r := nodeDue.record(t, "sanitize-html")
	for state, recommended := range map[string]bool{plan.WorkReady: true, plan.WorkMerged: false, plan.WorkClosed: false} {
		doc := drawnWork(t, r, workOf(r, func(_ plan.Project, u plan.Unit) *plan.Request {
			if u.Kind == plan.UnitRuntime {
				return became(state)
			}
			return became(plan.WorkReady)
		}))
		head := stepOfRuntime(t, doc).Head
		if strings.Contains(head, "→ 24.x recommended") != recommended {
			t.Errorf("%s: the step says %q", state, head)
		}
		has(t, state, head, "Support of Node 22.x ends on 2027-04-30, in 4 months.")
	}
}
