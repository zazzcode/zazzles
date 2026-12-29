package plansteps

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func found(name, version, severity string, advisories ...string) FoundPackage {
	p := FoundPackage{Name: name, Version: version, Severity: severity}
	for _, id := range advisories {
		// A name with a star is on the list of known-exploited advisories.
		plain, exploited := strings.CutSuffix(id, "*")
		p.Advisories = append(p.Advisories, FoundAdvisory{remediationplan.Advisory{ID: plain, URL: orNull("https://advisories.example/" + plain)}, exploited})
	}
	return p
}

func installedCopy(name, version, status string, public bool) facts.Copy {
	return facts.Copy{Name: name, Version: version, Location: version + "@" + name, Status: status, Public: public,
		Record: &facts.RecordKey{Name: name, Version: version}}
}

func with(s Source) remediationplan.Record {
	in := remediationplan.Input{Projects: []remediationplan.ProjectInput{Project(s)}}
	r, err := remediationplan.Build(in)
	if err != nil {
		panic(err)
	}
	return WithBeside(r, RunOf(model.Findings{Scope: "all"}, ""), []Source{s})
}

// besideIn gives what is shown beside the plan, and fails when it does not add up.
func besideIn(t *testing.T, s Source) (remediationplan.Project, remediationplan.Beside) {
	t.Helper()
	p := with(s).Projects[0]
	if p.Beside == nil {
		t.Fatalf("nothing stands beside the plan: %+v, no plan %+v", p.Open, p.NoPlan)
	}
	return p, *p.Beside
}

// rowsProject has seven affected copies: small, pressed and twice twin are cleared, stuck, odd and deep are not.
func rowsProject() Source {
	p := &project{}
	p.do(upgrade("small", "1.0.1", "r"))
	p.leave("override", "pressed", "1.0.0@pressed", "2.0.0", library("x", "^1.0.0"))
	p.add(row("small", digest.ClassBump, "1.0.1", "patch", func(r *digest.Record) {
		r.Clears = &digest.Cleared{Copies: 3, Refs: ids("1.0.0@small", "a", "b"), ByBand: map[string]int{"high": 1, "low": 2}}
		r.Target.Published = "2026-01-02T03:04:05Z"
		r.Residual = []digest.ResidualCause{{ID: "dep:app/wanted.json:small#no_clearing_release", Reason: "no_clearing_release", Copies: 1, WorstBand: "critical",
			Packages: []digest.PackageCount{{Name: "stuck", Version: "3.0.0", Copies: 1}}, Route: digest.Route{Class: digest.ClassReplace, Package: "stuck"}}}
	}))
	pressed := member("pressed", "2.0.0", "1.0.0@pressed")
	pressed.Clears.ByBand = map[string]int{"moderate": 1} // The set has the credit of its member.
	p.set(digest.ClassOverride, pressed)
	set := &p.records[slices.IndexFunc(p.records, func(r digest.Record) bool { return r.Kind == digest.KindSet })]
	set.Clears.ByBand = map[string]int{"moderate": 1}
	p.add(digest.Record{Kind: digest.KindResidual, ID: "res:app:shared:odd", Affected: digest.Counts{Copies: 2}, Advisories: &digest.AdvisoryRefs{IDs: []string{"A-odd", "A-both", "A-hidden"}, More: 3},
		Group: &digest.GroupInfo{Packages: []digest.PackageCount{{Name: "odd", Version: "1.0.0", Copies: 1}}, PackagesMore: 1, WorstBand: "high",
			ByReason: map[string]int{"selected_again": 1, "range_excludes": 1}, Route: digest.Route{Class: digest.ClassNone, Package: "odd", Target: "9.0.0"}}})
	s := p.source()
	s.Affected = 7
	s.Copies = []facts.Copy{installedCopy("small", "1.0.0", "affected", true), installedCopy("twin", "1.0.0", "affected", true), installedCopy("twin", "1.0.0", "affected", true),
		installedCopy("pressed", "1.0.0", "affected", false), installedCopy("stuck", "3.0.0", "affected", true), installedCopy("odd", "1.0.0", "affected", true),
		installedCopy("deep", "1.0.0", "affected", true), installedCopy("clear", "1.0.0", "clear", true)}
	s.Packages = []FoundPackage{found("small", "1.0.0", "high", "A-small*"), found("twin", "1.0.0", "low", "A-both"), found("pressed", "1.0.0", "moderate", "A-pressed"),
		found("stuck", "3.0.0", "critical", "A-stuck*", "A-both"), found("odd", "1.0.0", "unknown", "A-odd", "A-both"), found("deep", "1.0.0", "high", "A-deep*"),
		found("nowhere", "1.0.0", "low", "A-nowhere*")}
	s.ExploitedRead = true
	return s
}

func TestBesideOfRows(t *testing.T) {
	s := rowsProject()
	p, b := besideIn(t, s)
	if *p.Affected.Value != 7 || *p.Ends[0].Cleared.Value != 4 {
		t.Fatalf("affected %s, cleared %s", value(p.Affected), value(p.Ends[0].Cleared))
	}
	same(t, "severity", b.Severity, []remediationplan.SeverityRow{{At: "today", Critical: 1, High: 2, Moderate: 1, Low: 2, Unknown: 1},
		{At: "common", Critical: 1, High: 1, Unknown: 1}})
	at := []string{"common"}
	link := func(ids ...string) []remediationplan.Advisory {
		var out []remediationplan.Advisory
		for _, id := range ids {
			out = append(out, remediationplan.Advisory{ID: id, URL: known("https://advisories.example/" + id)})
		}
		return out
	}
	same(t, "stays open", b.StaysOpen, []remediationplan.StaysOpen{
		{Source: "dep:app/wanted.json:small#no_clearing_release", Packages: []remediationplan.PackageCount{{Name: "stuck", Version: "3.0.0", Count: 1}}, Count: 1, Severity: "critical",
			Advisories: link("A-stuck", "A-both"), Reason: remediationplan.Note{Code: "no_clearing_release", Text: "no clearing release"},
			Way: remediationplan.Way{Action: "replace", Package: known("stuck"), Text: "Replace stuck."}, OpenAt: at},
		{Source: "res:app:shared:odd", Packages: []remediationplan.PackageCount{{Name: "odd", Version: "1.0.0", Count: 1}}, PackagesMore: 1, Count: 2, Severity: "high",
			Advisories: link("A-odd", "A-both"), AdvisoriesMore: 4, Reason: remediationplan.Note{Code: "range_excludes, selected_again", Text: "range excludes, installed again by a planned upgrade"},
			Way: remediationplan.Way{Action: "blocked", Package: known("odd"), Target: known("9.0.0"), Text: "The upgrade of odd to 9.0.0 is blocked."}, OpenAt: at}})

	// Cleared; open in a row; perhaps among the packages that a list left out; in no affected copy.
	states := map[string]string{}
	for _, e := range b.Exploited.Entries {
		states[e.Package] = e.At[0].State
	}
	same(t, "exploited", states, map[string]string{"small": "not_known", "stuck": "open", "deep": "not_known", "nowhere": "not_known"})
	whole := rowsProject()
	group := whole.Records[len(whole.Records)-1].Group
	group.Packages, group.PackagesMore = append(group.Packages, digest.PackageCount{Name: "deep", Version: "1.0.0", Copies: 1}), 0
	_, b = besideIn(t, whole)
	for _, e := range b.Exploited.Entries {
		states[e.Package] = e.At[0].State
	}
	same(t, "exploited, with whole lists", states, map[string]string{"small": "cleared", "stuck": "open", "deep": "open", "nowhere": "not_known"})

	same(t, "published", b.Targets[0], remediationplan.TargetRelease{Place: "common", Step: "dep:app/wanted.json:small", Package: "small", Version: "1.0.1", Published: known("2026-01-02T03:04:05Z")})
	same(t, "published of a member", b.Targets[1].Published, (*string)(nil))

	// A row that cut its list says so, because nobody knows how many advisories went with it.
	cutList := rowsProject()
	cutList.Records[0].Residual[0].PackagesMore = 4
	p, _ = besideIn(t, cutList)
	if !slices.ContainsFunc(p.Open, func(o remediationplan.Open) bool {
		return o.About == "beside.stays_open" && o.Reason == remediationplan.ReasonListCut && strings.HasSuffix(o.Look, "no_clearing_release: 4 packages more")
	}) {
		t.Errorf("a list that was cut: %+v", p.Open)
	}

	// The sums are compared: a credit by severity that is one too high, a copy too many, an entry that is missing.
	for name, change := range map[string]func(*Source){
		"a credit by severity": func(s *Source) { s.Records[0].Clears.ByBand["low"]++ },
		"a copy too many":      func(s *Source) { s.Copies = append(s.Copies, installedCopy("small", "1.0.0", "affected", true)) },
		"no copies":            func(s *Source) { s.Copies = nil },
		"an entry is missing":  func(s *Source) { s.Records = s.Records[:len(s.Records)-1] },
		"a word nobody placed": func(s *Source) { s.Records[0].Residual[0].Route.Class = "teleport" },
	} {
		changed := rowsProject()
		change(&changed)
		got := with(changed).Projects[0]
		last := got.Open[len(got.Open)-1]
		if got.Beside != nil || len(got.Steps) != 2 || last.About != "beside" || last.Reason != remediationplan.ReasonBesideNotBalanced {
			t.Errorf("%s: %+v beside %d steps, open %+v", name, got.Beside, len(got.Steps), got.Open)
		}
	}
}

func TestBesideOfPlanActions(t *testing.T) {
	made := &project{}
	made.do(refresh("a", "1.0.0@a", "1.1.0"), refresh("b", "1.0.0@b", "1.2.0"))
	made.plan.Actions[0].UnmetPeers = []string{"a 1.1.0 → c ^2.0.0 (1.0.0)"}
	made.leave("upgrade-blocked", "c", "1.0.0@c", "3.0.0")
	made.leave("refresh", "d", "1.0.0@d", "1.0.9")
	made.plan.Remaining = append(made.plan.Remaining, facts.RecommendationCopy{Location: "e", Name: "e", Version: "1.0.0", Reason: "range_excludes", Hold: "consolidated_limit"})
	made.plan.Remaining[0].Reason = "affected_release"
	made.plan.Remaining[0].NextSteps[0].Reason = "conflicting_dependency:b 1.0.0 (<1.4)"
	made.plan.Remaining[1].Reason = "child_routes_unverified"
	s := made.withoutRows()
	s.Affected = 5
	s.Packages = []FoundPackage{found("a", "1.0.0", "critical", "A-1*"), found("b", "1.0.0", "high", "A-2"), found("c", "1.0.0", "high", "A-3*"), found("d", "1.0.0", "low", "A-4"), found("e", "1.0.0", "unknown", "A-5")}
	_, b := besideIn(t, s)
	same(t, "severity", b.Severity, []remediationplan.SeverityRow{{At: "today", Critical: 1, High: 2, Low: 1, Unknown: 1}, {At: "common", High: 1, Low: 1, Unknown: 1}})
	var reasons, ways []string
	for _, e := range b.StaysOpen {
		reasons, ways = append(reasons, e.Reason.Code+": "+e.Reason.Text), append(ways, e.Way.Action+": "+e.Way.Text)
	}
	same(t, "reasons", reasons, []string{"conflicting_dependency: conflicting dependency: b 1.0.0 (<1.4)", "child_routes_unverified: child routes unverified", "consolidated_limit: consolidated limit"})
	same(t, "ways", ways, []string{"blocked: The upgrade of c to 3.0.0 is blocked.", "refresh: Refresh d to 1.0.9, inside the range that is declared today.", "none: Audit names no step for it."})
	same(t, "fit", b.Fit, []remediationplan.Note{{Code: "unmet_peers", Text: "a 1.1.0 → c ^2.0.0 (1.0.0)"}, {Code: "conflicting_dependency", Text: "c 3.0.0: b 1.0.0 (<1.4)"}})
	same(t, "exploited", []string{b.Exploited.List, b.Exploited.Entries[0].At[0].State, b.Exploited.Entries[1].At[0].State}, []string{"not_read", "cleared", "open"})

	// One package more that is open and that the plan does not name.
	s.Affected, s.Packages = 6, append(s.Packages, found("f", "1.0.0", "low", "A-6"))
	if p := with(s).Projects[0]; p.Beside != nil || len(p.Steps) != 2 {
		t.Errorf("a package that the plan does not name: %+v", p.Beside)
	}
}

// Every word that Audit has for what goes on with an open copy has its place among the six.
func TestWayOfAnOpenEntry(t *testing.T) {
	want := map[string]string{
		"bump": "upgrade", "major": "upgrade", "parent-led": "upgrade", "parent-upgrade": "upgrade", "manifest-edit": "upgrade", "owner-upgrade": "upgrade",
		"refresh-in-range": "refresh", "refresh": "refresh", "override": "override", "owner-override": "override", "replace": "replace",
		"upgrade-blocked": "blocked", "none": "none"}
	same(t, "the places", wayWords, want)
	for word := range stepWords {
		if wayWords[word] == "" {
			t.Errorf("the next step %q has no place", word)
		}
	}
	// The classes of a row are those of a route, apart from the two that are about no open copy.
	for _, class := range digest.ClassOrder {
		if class != digest.ClassRuntime && class != digest.ClassRemove && wayWords[class] == "" {
			t.Errorf("the class %q has no place", class)
		}
	}
	for word, action := range want {
		if w := wayOf(word, "a", "2"); w.Action != action || w.Text == "" || *w.Package != "a" || *w.Target != "2" {
			t.Errorf("%s: %+v", word, w)
		}
	}
	if w := wayOf("teleport", "", ""); w.Action != "" || w.Package != nil || w.Target != nil {
		t.Errorf("a word that nobody placed: %+v", w)
	}
}

func TestReleaseAddressIsData(t *testing.T) {
	address := func(page, name, version string, copies ...facts.Copy) string {
		b := shown{Source: Source{Copies: copies, ReleasePage: page}}
		if a := b.releasePage(remediationplan.PackageRelease{Package: name, Version: version}); a != nil {
			return *a
		}
		return ""
	}
	of := func(name string, public ...bool) []facts.Copy {
		var out []facts.Copy
		for i, p := range public {
			out = append(out, installedCopy(name, fmt.Sprint(i, ".0.0"), "clear", p))
		}
		return out
	}
	const made = "https://registry.example/{name}/is/{version}"
	for name, tc := range map[string]struct{ got, want string }{
		"public":                     {address(made, "oak", "1.2.3", of("oak", true)...), "https://registry.example/oak/is/1.2.3"},
		"a scope":                    {address(made, "@tree/oak", "1.2.3", of("@tree/oak", true)...), "https://registry.example/@tree/oak/is/1.2.3"},
		"a version with v":           {address(made, "tree/oak", "v1.2.3", of("tree/oak", true, true)...), "https://registry.example/tree/oak/is/v1.2.3"},
		"another source":             {address(made, "oak", "1.2.3", of("oak", false)...), ""},
		"one copy of another source": {address(made, "oak", "1.2.3", of("oak", true, false, true)...), ""},
		"no saved copy":              {address(made, "oak", "1.2.3", of("elm", true)...), ""},
		"an empty cell":              {address("", "oak", "1.2.3", of("oak", true)...), ""},
		"characters of an address":   {address(made, "oak?x=1#y", "1.0.0+b c", of("oak?x=1#y", true)...), "https://registry.example/oak%3Fx=1%23y/is/1.0.0+b%20c"},
	} {
		if tc.got != tc.want {
			t.Errorf("%s: %q, want %q", name, tc.got, tc.want)
		}
	}
	// The cells of the table: the packages of an ecosystem that Audit plans for have a page.
	for name, want := range map[string]string{"npm": "https://www.npmjs.com/package/@tree/oak/v/1.2.3", "pnpm": "https://www.npmjs.com/package/@tree/oak/v/1.2.3",
		"yarn": "https://www.npmjs.com/package/@tree/oak/v/1.2.3", "python": "https://pypi.org/project/@tree/oak/1.2.3/",
		"php": "https://packagist.org/packages/@tree/oak#1.2.3", "maven": "", "gradle": "", "go": "", "in-no-table": ""} {
		if got := address(model.EcosystemOf(name).ReleasePage, "@tree/oak", "1.2.3", of("@tree/oak", true)...); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	// A manifest can name a package by an alias. The page is that of the package.
	s := rowsProject()
	s.ReleasePage = made
	s.Records[0].Declared = "npm:@tree/twin@~1.0.0"
	s.Copies = append(s.Copies, installedCopy("@tree/twin", "1.0.0", "clear", true))
	_, b := besideIn(t, s)
	if got := b.Targets[0]; got.Package != "@tree/twin" || got.URL == nil || *got.URL != "https://registry.example/@tree/twin/is/1.0.1" || got.Published == nil {
		t.Errorf("an alias: %+v", got)
	}
	if got := b.Targets[1]; got.Package != "pressed" || got.URL != nil {
		t.Errorf("a package of another source: %+v", got)
	}
}

func TestBesideOfTheRuntime(t *testing.T) {
	base := func(change func(*facts.RuntimeBaseline)) Source {
		p := &project{}
		p.add(row("x", digest.ClassBump, "1.0.1", "patch"))
		s := p.source()
		b := &facts.RuntimeBaseline{Runtime: "engine", Current: "11.0.4", CurrentStatus: "eol", CurrentEOL: "2024-10", Evaluated: "17.x", Recommended: "17.x",
			RecommendedEOL: "2029-09-30", Fallback: &facts.RuntimeFallback{Line: "15.x", End: "2028-01"}, Schedule: "https://schedule.example/engine", ScheduleRetrieved: "2026-12-12"}
		change(b)
		s.Candidates.Runtime = b
		s.RuntimeFiles = []RuntimeFile{{"engine", "app/wanted.json"}, {"other", "app/other.txt"}, {"engine", "Dockerfile"}}
		return s
	}
	values := func(s Source, runtimes ...remediationplan.Runtime) (*remediationplan.JudgedOn, []remediationplan.Support) {
		b := shown{Source: s, plan: remediationplan.Project{Runtimes: runtimes}}
		return b.judgedOn(), b.support()
	}
	line := func(name, status, end string) *remediationplan.SupportLine {
		return &remediationplan.SupportLine{Line: name, Status: status, End: known(end)}
	}
	judged, support := values(base(func(*facts.RuntimeBaseline) {}), remediationplan.Runtime{ID: "the engine", Name: "engine"})
	same(t, "judged on", *judged, remediationplan.JudgedOn{Name: "engine", Line: known("17.x"), IsToday: "no"})
	same(t, "support", support, []remediationplan.Support{{Runtime: known("the engine"), Name: "engine", Today: line("11.x", "eol", "2024-10"), Suggested: line("17.x", "supported", "2029-09-30"),
		Fallback: line("15.x", "supported", "2028-01"), DeclaredIn: []string{"app/wanted.json", "Dockerfile"}, ScheduleURL: known("https://schedule.example/engine"), ScheduleRead: known("2026-12-12")}})

	judged, support = values(base(func(b *facts.RuntimeBaseline) { b.Evaluated = b.Current }))
	same(t, "judged on today's", *judged, remediationplan.JudgedOn{Name: "engine", Line: known("11.x"), IsToday: "yes"})
	same(t, "no raise is planned", support[0].Runtime, (*string)(nil))
	judged, support = values(base(func(b *facts.RuntimeBaseline) { b.Current, b.CurrentStatus, b.CurrentEOL = "", "unknown", "" }))
	same(t, "nothing is stated today", *judged, remediationplan.JudgedOn{Name: "engine", Line: known("17.x"), IsToday: "not_known"})
	same(t, "nothing is stated today", support[0].Today, (*remediationplan.SupportLine)(nil))
	judged, _ = values(base(func(b *facts.RuntimeBaseline) { b.Evaluated = "" }))
	same(t, "the line was not saved", *judged, remediationplan.JudgedOn{Name: "engine", IsToday: "not_known"})
	_, support = values(base(func(b *facts.RuntimeBaseline) { b.Fallback, b.ScheduleRetrieved = nil, "" }))
	same(t, "without a fallback", []any{support[0].Suggested.Status, support[0].Fallback, support[0].ScheduleRead}, []any{"unknown", (*remediationplan.SupportLine)(nil), (*string)(nil)})
	_, support = values(base(func(b *facts.RuntimeBaseline) { b.RecommendedEOL = "2027-02" }))
	same(t, "a line that ends before the fallback", support[0].Suggested.Status, "unknown")
	_, support = values(base(func(*facts.RuntimeBaseline) {}), remediationplan.Runtime{ID: "another", Name: "other"})
	same(t, "the raise of another runtime", support[0].Runtime, (*string)(nil))
	_, support = values(base(func(b *facts.RuntimeBaseline) { b.ScheduleRetrieved = "2026-12-12\x07\u202e" }))
	same(t, "a day with what does not print", support[0].ScheduleRead, known("2026-12-12"))
	if judged, support = values(base(func(b *facts.RuntimeBaseline) { b.Runtime = "" })); judged != nil || len(support) != 0 {
		t.Errorf("a runtime without a name: %+v, %+v", judged, support)
	}
	none := base(func(*facts.RuntimeBaseline) {})
	none.Candidates.Runtime = nil
	if judged, support = values(none); judged != nil || support == nil || len(support) != 0 {
		t.Errorf("no runtime was looked at: %+v, %+v", judged, support)
	}
}

func TestBesideOfTheEvaluation(t *testing.T) {
	seven := 7
	trials := []facts.Recommendation{{Controller: facts.Edge{Name: "a"}, Evaluated: []facts.RecommendationTrial{{Target: "2.0.0", Held: []string{"deprecated", releaseTooNew}},
		{Target: "2.0.0", Held: []string{releaseTooNew}}, {Target: "1.9.0", Held: []string{"deprecated"}}, {Held: []string{releaseTooNew}}}}}
	groups := []facts.CandidateGroup{{Package: "a", Current: "1", Target: "2", Location: "x"}, {Package: "a", Current: "1", Target: "2", Location: "y"}}
	order := &remediationplan.Open{Reason: remediationplan.NoPlanPinsWithoutOrder}
	for name, tc := range map[string]struct {
		candidates *facts.ProjectCandidates
		noPlan     *remediationplan.Open
		limits     *remediationplan.PlannerLimits
		age        remediationplan.ReleaseAge
		pins       []remediationplan.Pin
	}{
		"nothing was evaluated": {nil, nil, nil, remediationplan.ReleaseAge{State: "not_known", PassedOver: []remediationplan.PackageRelease{}}, []remediationplan.Pin{}},
		"it cannot be evaluated": {&facts.ProjectCandidates{Status: "unsupported", Reasons: []string{"ecosystem"}}, nil, nil,
			remediationplan.ReleaseAge{State: "not_known", PassedOver: []remediationplan.PackageRelease{}}, []remediationplan.Pin{}},
		"complete, without a minimum": {&facts.ProjectCandidates{Status: "computed", Groups: groups}, nil, &remediationplan.PlannerLimits{State: "complete", Reasons: []remediationplan.Note{}},
			remediationplan.ReleaseAge{State: "not_applied", PassedOver: []remediationplan.PackageRelease{}}, []remediationplan.Pin{}},
		"partial, with a minimum": {&facts.ProjectCandidates{Status: "partial", Reasons: []string{"recommendation_limit"}, Groups: groups, Recommendations: &trials,
			ReleaseAge: &facts.ReleaseAgeRecord{Minutes: 7, Source: "a file", NewUnchecked: true}}, order,
			&remediationplan.PlannerLimits{State: "partial", Reasons: []remediationplan.Note{{Code: "recommendation_limit", Text: "search limit reached"}}},
			remediationplan.ReleaseAge{State: "applied", Minutes: &seven, Source: known("a file"), PassedOver: []remediationplan.PackageRelease{{Package: "a", Version: "2.0.0"}}, NewUnchecked: true},
			[]remediationplan.Pin{{Package: "a", Today: "1", Fixed: "2"}}},
		"partial, and single pins are not the reason": {&facts.ProjectCandidates{Status: "partial", Groups: groups}, &remediationplan.Open{Reason: remediationplan.NoPlanNotPlaced},
			&remediationplan.PlannerLimits{State: "partial", Reasons: []remediationplan.Note{}},
			remediationplan.ReleaseAge{State: "not_applied", PassedOver: []remediationplan.PackageRelease{}}, []remediationplan.Pin{}},
	} {
		b := shown{Source: Source{Audited: true, Candidates: tc.candidates}, plan: remediationplan.Project{NoPlan: tc.noPlan}}
		same(t, name+": limits", b.limits(), tc.limits)
		same(t, name+": release age", b.releaseAge(), tc.age)
		same(t, name+": pins", b.pins(), tc.pins)
	}
	// A project that was not audited has no limit and no minimum age, whatever else was saved.
	b := shown{Source: Source{Candidates: &facts.ProjectCandidates{Status: "computed"}}}
	if age := b.releaseAge(); b.limits() != nil || age.State != "not_known" {
		t.Errorf("a project that was not audited: limits %+v, release age %+v", b.limits(), age)
	}
}

func TestFoundInTheFindings(t *testing.T) {
	kev := func(state string, listed bool) *model.Enrichment {
		return &model.Enrichment{Aliases: []string{"CVE-2026-0001"}, Status: model.SourceStatus{KEV: state},
			KEV: []model.KEVEntry{{CVE: "CVE-2026-0001", CatalogVersion: "2026.01.01", Listed: listed}}}
	}
	// The record of the advisory was read, and it names no CVE.
	withoutCVE := func(id string) *model.Enrichment {
		return &model.Enrichment{Status: model.SourceStatus{OSV: "fetched", KEV: "not_applicable"}, OSV: &model.OSVDetail{ID: id}}
	}
	advisory := func(id, severity string, band string, e *model.Enrichment) model.Advisory {
		a := model.Advisory{IDs: []string{id}, Severity: severity, URL: "https://advisories.example/" + id, Enrichment: e}
		if band != "" {
			a.Ordering = &model.Ordering{Band: band}
		}
		return a
	}
	// The report links another of its IDs than the first, and that one is shown.
	shown := advisory("GHSA-first", "low", "", nil)
	shown.IDs, shown.URL = append(shown.IDs, "GHSA-linked"), model.GitHubAdvisoryURL+"GHSA-linked"
	same(t, "the ID that a reader sees", FoundIn(model.Findings{}, model.Project{Libraries: []model.Library{{Name: "a", Advisories: []model.Advisory{shown}}}}).Packages[0].Advisories[0].ID, "GHSA-linked")
	p := model.Project{Dir: "app", Ecosystem: "made-up", Lockfile: &model.File{}, Libraries: []model.Library{{Name: "clean"},
		{Name: "a", Version: "1", Advisories: []model.Advisory{advisory("X-1", "low", "medium", kev("fetched", true)), advisory("X-2", "critical", "info", withoutCVE("OSV-2"))}},
		{Name: "b", Version: "2", Advisories: []model.Advisory{advisory("X-3", "strange", "", kev("cached", false))}}}}
	f := model.Findings{Run: asking("kev", "osv"), Runtimes: &model.Runtimes{Declarations: []model.RuntimeDeclaration{{Project: "app", Runtime: "engine", File: "a"}, {Project: "app", Runtime: "engine", File: "a"},
		{Project: "app", Runtime: "engine"}, {Project: "other", Runtime: "engine", File: "b"}}}}
	got := FoundIn(f, p)
	link := func(id string) remediationplan.Advisory {
		return remediationplan.Advisory{ID: id, URL: known("https://advisories.example/" + id)}
	}
	same(t, "found", got, Found{ExploitedRead: true, RuntimeFiles: []RuntimeFile{{"engine", "a"}}, Packages: []FoundPackage{
		{Name: "a", Version: "1", Severity: "moderate", Advisories: []FoundAdvisory{{link("X-1"), true}, {link("X-2"), false}}},
		{Name: "b", Version: "2", Severity: "unknown", Advisories: []FoundAdvisory{{link("X-3"), false}}}}})
	for name, e := range map[string]*model.Enrichment{"unavailable": kev("unavailable", false), "nobody asked": nil} {
		p.Libraries[2].Advisories[0].Enrichment = e
		if FoundIn(f, p).ExploitedRead {
			t.Errorf("%s: the list counts as read", name)
		}
	}
	if FoundIn(f, model.Project{}).ExploitedRead {
		t.Error("without an advisory the list counts as read")
	}

	// Only findings that are left of a failed audit are those of a part.
	for status, left := range map[string]bool{"failed": true, "audited": false, "": false} {
		p.Status = status
		if FoundIn(f, p).FailedInPart != left || FoundIn(f, model.Project{Status: status}).FailedInPart {
			t.Errorf("status %q: failed in part, want %v with findings and false without", status, left)
		}
	}
}

// What the record tells about the run is what the run saved. The states of a source are those of the
// advisories of every project, each once, and no word about the whole run stands for one.
func TestRunIsWhatWasSaved(t *testing.T) {
	saved := func(states ...string) model.Project {
		p := model.Project{Libraries: []model.Library{{Name: "clean"}}}
		for _, state := range states {
			p.Libraries = append(p.Libraries, model.Library{Name: "a", Advisories: []model.Advisory{{}, {Enrichment: &model.Enrichment{Status: model.SourceStatus{OSV: state, KEV: "of-kev", EPSS: "of-epss", NVD: "of-nvd"}}}}})
		}
		return p
	}
	f := model.Findings{AuditVersion: "1.0.0\x07", Scope: "prod", Limits: []string{"z", "a limit in /srv/somebody/x"}, Run: asking("osv")}
	want := func(statuses ...string) remediationplan.Run {
		return remediationplan.Run{AuditVersion: "1.0.0", Scope: "prod", Limits: []string{"z", "a limit in [local path]"},
			Sources: []remediationplan.AdvisorySource{{Name: "OSV", Statuses: append([]string{}, statuses...)}}}
	}
	for name, tc := range map[string]struct {
		projects []model.Project
		statuses []string
	}{
		"no advisory":               {[]model.Project{saved()}, nil},
		"an advisory without state": {[]model.Project{saved("")}, nil},
		"one state":                 {[]model.Project{saved("fetched", "fetched")}, []string{"fetched"}},
		"states of two projects":    {[]model.Project{saved("not_found", "fetched"), saved("failed", "fetched"), saved("cached")}, []string{"cached", "unavailable (failed)", "fetched", "unavailable (not_found)"}},
		"a project that failed":     {[]model.Project{{Status: "failed", Libraries: saved("fetched").Libraries}}, []string{"fetched"}},
		"the other words":           {[]model.Project{saved("skipped", "sleeping\x07", "not_applicable")}, []string{"not_applicable", "unavailable (skipped)", "sleeping"}},
	} {
		for _, details := range []string{"enabled", "cached", "partial", "offline", ""} {
			f.Projects, f.AdvisoryDetails = tc.projects, details
			same(t, name+", details "+details, RunOf(f, ""), want(tc.statuses...))
		}
	}
	// The sources stand in one order, each once. One that has no name keeps its word.
	f.Projects, f.Run = []model.Project{saved("fetched")}, asking("unnamed", "osv", "nvd", "kev", "epss", "osv")
	same(t, "sources", RunOf(f, "").Sources, []remediationplan.AdvisorySource{{Name: "FIRST EPSS", Statuses: []string{"of-epss"}}, {Name: "CISA KEV", Statuses: []string{"of-kev"}},
		{Name: "NVD", Statuses: []string{"of-nvd"}}, {Name: "OSV", Statuses: []string{"fetched"}}, {Name: "unnamed", Statuses: []string{}}})
	same(t, "the time", RunOf(f, "2026-12-12T00:00:00Z\x07").AssessedAt, known("2026-12-12T00:00:00Z"))
	same(t, "a run that was not saved", RunOf(model.Findings{Scope: "all"}, ""), remediationplan.Run{Scope: "all", Sources: []remediationplan.AdvisorySource{}, Limits: []string{}})
}

// The values are the same whatever the ecosystem is called.
func TestBesideDoesNotReadTheLabel(t *testing.T) {
	s := rowsProject()
	want := with(s)
	for _, label := range []string{"python", "php", "in-no-table", ""} {
		s.Ecosystem = label
		got := with(s)
		got.Projects[0].Ecosystem = want.Projects[0].Ecosystem
		if !reflect.DeepEqual(got, want) {
			t.Errorf("the label %q changes the values", label)
		}
	}
}

// What the projects made at random need for the words of a line, for what does not fit and for the support
// of the runtime stands here. Nothing of it asks the adapter.

// The words of the record, written out a second time: for a reason, and for what goes on.
var (
	reasonWords = map[string]string{"affected_release": "affected release", "conflicting_dependency": "conflicting dependency", "consolidated_limit": "consolidated limit",
		"no_clearing_release": "no clearing release", "parent_selector_excludes": "parent selector excludes", "range_excludes": "range excludes",
		"recommendation_limit": "search limit reached", "selected_again": "installed again by a planned upgrade"}
	wayTexts = map[string]string{"upgrade": "Upgrade {}.", "refresh": "Refresh {}, inside the range that is declared today.", "override": "Force {}.",
		"replace": "Replace {}.", "blocked": "The upgrade of {} is blocked.", "none": "Audit names no step for it."}
)

// way is what goes on with a line, in words.
func (l worldLine) way() string {
	to := l.name
	if l.target != "" {
		to = l.name + " to " + l.target
	}
	return strings.ReplaceAll(wayTexts[l.action], "{}", to)
}

// orNull is the rule of the record for a text that is not saved.
func orNull(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

// notes gives each note once, at its first place.
func notes(all ...remediationplan.Note) []remediationplan.Note {
	out := []remediationplan.Note{}
	for _, n := range all {
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// act adds an action to the plan, with the peers that it leaves unmet.
func (w *world) act(a facts.PlanAction) {
	for range w.IntN(3) {
		peer := fmt.Sprint("peer ", w.IntN(5))
		a.UnmetPeers, w.peers = append(a.UnmetPeers, peer), append(w.peers, remediationplan.Note{Code: "unmet_peers", Text: peer})
	}
	w.made.do(a)
}

// after gives a next step. Only a conflict of a blocked one says that something does not fit.
func (w *world) after(action, name string) facts.RecommendationStep {
	s := facts.RecommendationStep{Action: action, Package: name, Target: oneOf(w, "", "9.0.0"), Reason: oneOf(w, "", "conflicting_dependency:x 1.0.0", "conflicting_dependency:y 2.0.0 (<3)", "parent_selector_excludes:z ^1")}
	if action == "upgrade-blocked" {
		s.Target = oneOf(w, "9.0.0", "9.1.0")
		if other, conflict := strings.CutPrefix(s.Reason, "conflicting_dependency:"); conflict {
			w.conflicts = append(w.conflicts, remediationplan.Note{Code: "conflicting_dependency", Text: name + " " + s.Target + ": " + other})
		}
	}
	return s
}

// supported gives the lines of the runtime their ends, and says until when each is supported. The fallback
// is supported. The suggested line is so when its end is known, and is not before that of the fallback.
func (w *world) supported(base *facts.RuntimeBaseline, today string) {
	ends := []string{"", "2028-10", "2029-04"}
	line := func(name, status string, end int) *remediationplan.SupportLine {
		return &remediationplan.SupportLine{Line: name, Status: status, End: orNull(ends[end])}
	}
	want := remediationplan.Support{Name: "engine", DeclaredIn: []string{}}
	if status, end := oneOf(w, "", "eol", "ending", "supported"), w.IntN(3); base.Current != "" {
		base.CurrentStatus, base.CurrentEOL = status, ends[end]
		if want.Today = line(today, status, end); base.Current != today {
			want.Today.Line = today + ".x"
		}
		if status == "" {
			want.Today.Status = "unknown"
		}
	}
	suggested, status := w.IntN(3), "unknown"
	base.RecommendedEOL = ends[suggested]
	if w.one(4) {
		w.reach("no fallback", true)
	} else {
		fallback := w.IntN(3)
		base.Fallback = &facts.RuntimeFallback{Line: "24.x", End: ends[fallback]}
		want.Fallback = line("24.x", "supported", fallback)
		if fallback > 0 && suggested >= fallback {
			status = "supported"
		}
		w.reach("both lines end together", fallback > 0 && suggested == fallback)
		w.reach("the end of the fallback is not known", fallback == 0 && suggested > 0)
		w.reach("the suggested line ends first", fallback > 0 && suggested < fallback)
	}
	want.Suggested = line(base.Recommended, status, suggested)
	if w.one(2) {
		base.Schedule, base.ScheduleRetrieved = "https://schedule.example/engine", "2026-12-12"
		want.ScheduleURL, want.ScheduleRead = &base.Schedule, &base.ScheduleRetrieved
	}
	for i := range w.IntN(4) {
		file := RuntimeFile{Runtime: oneOf(w, "engine", "other"), File: fmt.Sprint("file-", i)}
		if w.files = append(w.files, file); file.Runtime == "engine" {
			want.DeclaredIn = append(want.DeclaredIn, file.File)
		}
	}
	w.support = append(w.support, want)
}

// planPage has the records from which the page of the plan is tested.
var planPage = filepath.Join("..", "..", "..", "internal", "planpage", "testdata", "records")

// recordFrom makes the record of a sample from its bundle. The digests of the files that a writer
// names are left out, because a test of the page does not ask for them.
func recordFrom(t *testing.T, name string) []byte {
	t.Helper()
	bundle := bundleOf(name)
	findings := decode[model.Findings](t, read(t, filepath.Join(bundle, "findings.json")))
	companion := decode[struct {
		Evaluator  *int                      `json:"candidate_evaluation_version"`
		Projects   []facts.ProjectCopies     `json:"projects"`
		Candidates []facts.ProjectCandidates `json:"candidates"`
	}](t, read(t, filepath.Join(bundle, "remediation.json")))
	manifest := decode[struct {
		AssessedAt string `json:"candidate_assessed_at"`
	}](t, read(t, filepath.Join(bundle, "raw", "run.json")))
	in := remediationplan.Input{Identity: remediationplan.Identity{Target: findings.Target, Evaluator: companion.Evaluator,
		Build: remediationplan.ToolBuild{AuditVersion: "dev"}, FactsSHA256: strings.Repeat("0", 64)}}
	if findings.TargetRevision != "" {
		in.Identity.Revision = &findings.TargetRevision
	}
	sources := sample(t, name)
	for i := range sources {
		s := &sources[i]
		s.ReleasePage = model.EcosystemOf(s.Ecosystem).ReleasePage
		for _, p := range findings.Projects {
			if p.Dir == s.Dir && p.Ecosystem == s.Ecosystem {
				s.Found = FoundIn(findings, p)
			}
		}
		for _, c := range companion.Projects {
			if c.Dir == s.Dir && c.Ecosystem == s.Ecosystem {
				s.Copies = c.Copies
			}
		}
		for j, c := range companion.Candidates {
			if c.Dir == s.Dir && c.Ecosystem == s.Ecosystem {
				s.Candidates = &companion.Candidates[j]
			}
		}
		in.Projects = append(in.Projects, Project(*s))
	}
	r, err := remediationplan.Build(in)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := remediationplan.Encode(WithBeside(r, RunOf(findings, manifest.AssessedAt), sources))
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

// withoutFacts leaves out the four facts that a record can lack. The saved records were made before them,
// and the tests of each fact have it. Everything else is compared.
func withoutFacts(t *testing.T, record []byte) []byte {
	t.Helper()
	r, err := remediationplan.Decode(record)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range r.Projects {
		if p.Beside == nil {
			continue
		}
		p.Beside.PinsOpen, p.Beside.PinNeeds, p.Beside.AskedBy = nil, nil, nil
		for i := range p.Beside.StaysOpen {
			p.Beside.StaysOpen[i].NoFix = nil
		}
	}
	encoded, err := remediationplan.Encode(r)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

// The records of the samples, which the page is drawn from in its tests. With the bundles they are
// compared byte for byte, and written with -update. Without them the plan in each is still that of the
// saved sample: what stands beside it has changed no place, unit, order or count.
func TestSampleRecords(t *testing.T) {
	published, err := schema.Raw(schema.RemediationPlan)
	if err != nil {
		t.Fatal(err)
	}
	compiled, err := schema.Compile(published)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range sampleNames {
		t.Run(name, func(t *testing.T) {
			file := filepath.Join(planPage, name+".json")
			if name == madeUp || os.Getenv(bundlesVariable) != "" {
				made := withoutFacts(t, recordFrom(t, name))
				if *update {
					if err := os.MkdirAll(planPage, 0o755); err != nil {
						t.Fatal(err)
					}
					write(t, file, made)
				}
				if !bytes.Equal(read(t, file), made) {
					t.Errorf("%s is not the record of its bundle", file)
				}
			}
			data := read(t, file)
			if err := compiled.Validate(data, schema.Current); err != nil {
				t.Fatal(err)
			}
			r, err := remediationplan.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if r.Run == nil || r.Run.AssessedAt == nil {
				t.Errorf("run %+v", r.Run)
			}
			for i, p := range r.Projects {
				if p.Beside == nil {
					t.Errorf("%s: nothing stands beside the plan: %+v", p.Dir, p.Open)
					continue
				}
				// The sums, added a second time.
				for j, row := range p.Beside.Severity {
					open := *p.Affected.Value
					listed := open
					if j > 0 {
						open, listed = open-*p.Ends[j-1].Cleared.Value, 0
						for _, e := range p.Beside.StaysOpen {
							listed += e.Count
						}
					}
					if sum := row.Critical + row.High + row.Moderate + row.Low + row.Unknown; sum != open || listed != open {
						t.Errorf("%s at %s: %d by severity, %d in the entries, %d open", p.Dir, row.At, sum, listed, open)
					}
				}
				r.Projects[i].Beside = nil
			}
			r.Run = nil
			if want := recordOf(t, sample(t, name)...); !bytes.Equal(planLines(t, r), planLines(t, want)) {
				t.Error("the plan is another one than that of the saved sample")
			}
		})
	}
}
