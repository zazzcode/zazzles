package plansteps

import (
	"encoding/json"
	"fmt"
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

// asking is a run that asks these sources about its advisories.
func asking(sources ...string) *model.RunRecord {
	return &model.RunRecord{Options: &model.RunOptions{AdvisoryOptions: model.AdvisoryOptions{Sources: sources}}}
}

// The list of known-exploited advisories is asked by CVE. It counts as read when the saved data proves that
// it answered about each CVE of an advisory, or that there was none to ask about. No word of a state is a
// proof: every one of them can stand beside data that nobody read.
func TestListOfExploitedAdvisories(t *testing.T) {
	const cve, other = "CVE-2026-0001", "CVE-2026-0002"
	both := []string{"osv", "kev"}
	record := &model.OSVDetail{ID: "GHSA-1"}
	catalog := func(cves ...string) (out []model.KEVEntry) {
		for _, id := range cves {
			out = append(out, model.KEVEntry{CVE: id, CatalogVersion: "2026.01.01"})
		}
		return out
	}
	for name, tc := range map[string]struct {
		sources  []string
		osv, kev string
		record   *model.OSVDetail
		id       string // the ID in the report
		aliases  []string
		entries  []model.KEVEntry
		read     bool
	}{
		"it answered":                                 {both, "fetched", "fetched", record, "GHSA-1", []string{cve}, catalog(cve), true},
		"it answered from the cache":                  {both, "cached", "cached", record, "GHSA-1", []string{cve}, catalog(cve), true},
		"it answered about the CVE of the report":     {both, "failed", "fetched", nil, cve, nil, catalog(cve), true},
		"it answered about both":                      {both, "fetched", "fetched", record, "GHSA-1", []string{cve, other}, catalog(cve, other), true},
		"a saved reply that holds no catalog":         {both, "cached", "cached", record, "GHSA-1", []string{cve}, []model.KEVEntry{{CVE: cve}}, false},
		"the same, with the word of an answer":        {both, "fetched", "fetched", record, "GHSA-1", []string{cve}, []model.KEVEntry{{CVE: cve}}, false},
		"a word without an entry":                     {both, "cached", "cached", record, "GHSA-1", []string{cve}, nil, false},
		"it answered about one of two":                {both, "fetched", "fetched", record, "GHSA-1", []string{cve, other}, catalog(other), false},
		"it answered about another advisory":          {both, "fetched", "fetched", record, "GHSA-1", []string{cve}, catalog(other), false},
		"entries of a catalog, and the lookup failed": {both, "fetched", "failed", record, "GHSA-1", []string{cve}, catalog(cve), false},
		"a CVE that cannot be asked about":            {both, "fetched", "not_applicable", record, "GHSA-1", []string{"cve-2026-0001"}, nil, false},
		"the record names no CVE":                     {both, "fetched", "not_applicable", record, "GHSA-1", nil, nil, true},
		"a cached record names no CVE":                {both, "cached", "not_applicable", record, "GHSA-1", nil, nil, true},
		"the record is that of a CVE":                 {both, "fetched", "not_applicable", &model.OSVDetail{ID: cve}, "GHSA-1", nil, nil, false},
		"a record that was read and not saved":        {both, "fetched", "not_applicable", nil, "GHSA-1", nil, nil, false},
		"a saved reply that holds no record":          {both, "cached", "not_applicable", nil, "GHSA-1", nil, nil, false},
		"the record could not be read":                {both, "failed", "not_applicable", nil, "GHSA-1", nil, nil, false},
		"there is no record":                          {both, "not_found", "not_applicable", nil, "GHSA-1", nil, nil, false},
		"the record was not asked for":                {[]string{"kev"}, "skipped", "not_applicable", nil, "GHSA-1", nil, nil, false},
		"nothing names the advisory for its record":   {both, "not_applicable", "not_applicable", nil, "A-1", nil, nil, false},
		"the list is not selected":                    {[]string{"osv"}, "fetched", "skipped", record, "GHSA-1", []string{cve}, nil, false},
		"no CVE, and the list is not selected":        {[]string{"osv"}, "fetched", "not_applicable", record, "GHSA-1", nil, nil, false},
		"the list could not be read":                  {both, "fetched", "failed", record, "GHSA-1", []string{cve}, nil, false},
		"a state that nobody knows":                   {both, "fetched", "sleeping", record, "GHSA-1", []string{cve}, catalog(cve), false},
		"no CVE, and a state that nobody knows":       {both, "fetched", "sleeping", record, "GHSA-1", nil, nil, false},
		"a state of the record that nobody knows":     {both, "sleeping", "not_applicable", record, "GHSA-1", nil, nil, false},
	} {
		sound := model.Advisory{IDs: []string{cve}, Enrichment: &model.Enrichment{Status: model.SourceStatus{OSV: "fetched", KEV: "fetched"}, KEV: catalog(cve)}}
		asked := model.Advisory{IDs: []string{tc.id}, Enrichment: &model.Enrichment{Aliases: tc.aliases, OSV: tc.record, KEV: tc.entries, Status: model.SourceStatus{OSV: tc.osv, KEV: tc.kev}}}
		p := model.Project{Libraries: []model.Library{{Name: "a", Version: "1", Advisories: []model.Advisory{sound, asked}}}}
		if got := FoundIn(model.Findings{Run: asking(tc.sources...)}, p).ExploitedRead; got != tc.read {
			t.Errorf("%s: read %v, want %v", name, got, tc.read)
		}
	}
}

// An address that is no plain web address is not saved.
func TestAddressIsAPlainWebAddress(t *testing.T) {
	for address, kept := range map[string]bool{"https://a.example/x": true, "http://a.example/x": true, "javascript:alert(1)": false, "//a.example/x": false,
		"https://who:secret@a.example/x": false, "ftp://a.example/x": false, "a.example/x": false, "": false} {
		want := (*string)(nil)
		if kept {
			want = &address
		}
		found := FoundIn(model.Findings{}, model.Project{Libraries: []model.Library{{Name: "a", Advisories: []model.Advisory{{IDs: []string{"A-1"}, URL: address}}}}})
		same(t, "the advisory's address "+address, found.Packages[0].Advisories[0].URL, want)
		b := shown{Source: Source{Candidates: &facts.ProjectCandidates{Runtime: &facts.RuntimeBaseline{Runtime: "engine", Schedule: address}}}}
		same(t, "the schedule's address "+address, b.support()[0].ScheduleURL, want)
	}
}

// aliased gives a project whose findings name every package otherwise than its copies do.
func aliased(s Source) Source {
	const alias = "alias-of-"
	record := func(r *facts.RecordKey, name, version string) *facts.RecordKey {
		key := facts.RecordKey{Name: name, Version: version}
		if r != nil {
			key = *r
		}
		return &facts.RecordKey{Name: alias + key.Name, Version: key.Version}
	}
	s.Copies, s.Packages = slices.Clone(s.Copies), slices.Clone(s.Packages)
	for i, c := range s.Copies {
		s.Copies[i].Record = record(c.Record, c.Name, c.Version)
	}
	for i := range s.Packages {
		s.Packages[i].Name = alias + s.Packages[i].Name
	}
	candidates, plan := *s.Candidates, *s.Candidates.Plan
	plan.Remaining = slices.Clone(plan.Remaining)
	for i, c := range plan.Remaining {
		plan.Remaining[i].Record = record(c.Record, c.Name, c.Version)
	}
	candidates.Plan, s.Candidates = &plan, &candidates
	return s
}

// actionsProject has no rows: a and b are cleared, c and d stay open.
func actionsProject() Source {
	made := &project{}
	made.do(refresh("a", "1.0.0@a", "1.1.0"), refresh("b", "1.0.0@b", "1.2.0"))
	made.leave("upgrade-blocked", "c", "1.0.0@c", "3.0.0")
	made.leave("refresh", "d", "1.0.0@d", "1.0.9")
	s := made.withoutRows()
	s.Affected = 4
	s.Packages = []FoundPackage{found("a", "1.0.0", "critical", "A-1*"), found("b", "1.0.0", "high", "A-2"), found("c", "1.0.0", "high", "A-3*"), found("d", "1.0.0", "low", "A-4*")}
	return s
}

// A finding can name a package by its alias. Whatever joins a finding with a copy, a row or an entry of
// the plan does it by the finding's key, so the names of the copies change no value.
func TestFindingIsJoinedByItsKey(t *testing.T) {
	whole := rowsProject()
	group := whole.Records[len(whole.Records)-1].Group
	group.Packages, group.PackagesMore = append(group.Packages, digest.PackageCount{Name: "deep", Version: "1.0.0", Copies: 1}), 0
	for name, s := range map[string]Source{"rows": rowsProject(), "rows with whole lists": whole, "actions": actionsProject()} {
		plain, want := besideIn(t, s)
		p, got := besideIn(t, aliased(s))
		states := map[string]bool{}
		for i, e := range got.Exploited.Entries {
			states[e.At[0].State] = true
			if e.Package != "alias-of-"+want.Exploited.Entries[i].Package {
				t.Errorf("%s: the entry names %s", name, e.Package)
			}
			got.Exploited.Entries[i].Package = want.Exploited.Entries[i].Package
		}
		if !states["open"] || name != "rows" && !states["cleared"] {
			t.Errorf("%s: the states are %v", name, states)
		}
		same(t, name, got, want)
		same(t, name+": open", p.Open, plain.Open)
	}
}

// Where nobody can say which finding a package that stays open has, no other package counts as cleared,
// and the entry says that its advisories are not complete.
func TestOpenPackageWithoutItsFinding(t *testing.T) {
	stuck := func(s *Source) *facts.Copy {
		return &s.Copies[slices.IndexFunc(s.Copies, func(c facts.Copy) bool { return c.Name == "stuck" })]
	}
	whole := func() Source {
		s := rowsProject()
		group := s.Records[len(s.Records)-1].Group
		group.Packages, group.PackagesMore = append(group.Packages, digest.PackageCount{Name: "deep", Version: "1.0.0", Copies: 1}), 0
		return s
	}
	for name, tc := range map[string]struct {
		s      func() Source
		change func(*Source)
		want   map[string]string
		look   string
	}{
		"no copy has the name of the row": {whole, func(s *Source) { stuck(s).Name = "renamed" },
			map[string]string{"small": "not_known", "stuck": "not_known", "deep": "open", "nowhere": "not_known"}, "findings.json, project app: no single finding for stuck 3.0.0"},
		"two findings for one name": {whole, func(s *Source) { stuck(s).Name, stuck(s).Version = "deep", "1.0.0" },
			map[string]string{"small": "not_known", "stuck": "not_known", "deep": "not_known", "nowhere": "not_known"}, "findings.json, project app: no single finding for deep 1.0.0"},
		"an entry of the plan without a finding": {actionsProject, func(s *Source) { s.Candidates.Plan.Remaining[1].Record = &facts.RecordKey{Name: "e", Version: "1.0.0"} },
			map[string]string{"a": "not_known", "c": "open", "d": "not_known"}, "findings.json, project app: no single finding for d 1.0.0"},
	} {
		s := tc.s()
		tc.change(&s)
		p, b := besideIn(t, s)
		states := map[string]string{}
		for _, e := range b.Exploited.Entries {
			states[e.Package] = e.At[0].State
		}
		same(t, name, states, tc.want)
		if !slices.Contains(p.Open, remediationplan.Open{About: "beside.stays_open", Reason: remediationplan.ReasonListCut, Look: tc.look}) {
			t.Errorf("%s: open %+v, want %q", name, p.Open, tc.look)
		}
	}
}

// No text is cut, however long it is.
func TestNoTextIsCut(t *testing.T) {
	long := strings.Repeat("services/a-long-folder/", 5000) + "end"
	reason := "conflicting_dependency:tree/oak dev-latest (" + strings.Repeat(">=10.0,<10.4.55|", 20) + ">=14,<14.0.2)"
	s := actionsProject()
	s.Candidates.Plan.Remaining[0].NextSteps[0].Reason = reason
	s.Candidates.Runtime = &facts.RuntimeBaseline{Runtime: "engine", Evaluated: "17.x", Current: "17.x"}
	f := model.Findings{Scope: "all", Limits: []string{long}, Runtimes: &model.Runtimes{Declarations: []model.RuntimeDeclaration{{Project: "app", Runtime: "engine", File: long}}}}
	s.RuntimeFiles = FoundIn(f, model.Project{Dir: "app"}).RuntimeFiles
	_, b := besideIn(t, s)
	_, detail, _ := strings.Cut(reason, ":")
	same(t, "a reason", b.StaysOpen[0].Reason, remediationplan.Note{Code: "conflicting_dependency", Text: "conflicting dependency: " + detail})
	same(t, "what does not fit", b.Fit, []remediationplan.Note{{Code: "conflicting_dependency", Text: "c 3.0.0: " + detail}})
	same(t, "a path", b.Support[0].DeclaredIn, []string{long})
	same(t, "a limit", RunOf(f, "").Limits, []string{long})

	// The names, too. What does not print is still taken out.
	s = rowsProject()
	name := strings.Repeat("n", 300)
	s.Packages[0].Name, s.Copies[0].Name, s.Copies[0].Record = name+"\x07", name, &facts.RecordKey{Name: name + "\x07", Version: "1.0.0"}
	_, b = besideIn(t, s)
	if got := b.Exploited.Entries[0].Package; got != name {
		t.Errorf("a name of %d characters has %d", len(name), len(got))
	}
}

// Every list has one order: that of the saved files, or a sorted one where the saved form has none. The
// saved lists are not sorted here, so a list that is sorted, turned or taken from a map differs.
func TestOrderOfTheLists(t *testing.T) {
	unsorted := func() Source {
		s := rowsProject()
		reasons := map[string]int{}
		for _, reason := range strings.Fields("r7 r2 r9 r1 r8 r3 r6 r4 r5 r0") {
			reasons[reason] = 1
		}
		group := s.Records[len(s.Records)-1].Group
		group.ByReason = reasons
		group.Packages = []digest.PackageCount{{Name: "odd", Version: "1.0.0", Copies: 1}, {Name: "deep", Version: "1.0.0", Copies: 1}, {Name: "more", Version: "2.0.0"}, {Name: "less", Version: "2.0.0"}}
		s.Copies = append(s.Copies, installedCopy("more", "2.0.0", "affected", true), installedCopy("less", "2.0.0", "affected", true))
		s.Affected += 2
		s.Records[len(s.Records)-1].Affected.Copies += 2
		s.Packages = append(s.Packages, found("more", "2.0.0", "low", "A-9*", "A-both", "A-1*"), found("less", "2.0.0", "low", "A-5", "A-1", "A-9"))
		s.RuntimeFiles = []RuntimeFile{{"engine", "z"}, {"engine", "a"}, {"engine", "m"}}
		s.Candidates.Runtime = &facts.RuntimeBaseline{Runtime: "engine", Evaluated: "1"}
		s.Candidates.Reasons = []string{"z", "a", "m"}
		s.Candidates.Recommendations = &[]facts.Recommendation{{Controller: facts.Edge{Name: "z"}, Evaluated: []facts.RecommendationTrial{{Target: "2", Held: []string{releaseTooNew}}, {Target: "1", Held: []string{releaseTooNew}}}},
			{Controller: facts.Edge{Name: "a"}, Evaluated: []facts.RecommendationTrial{{Target: "3", Held: []string{releaseTooNew}}}}}
		s.Candidates.Plan.Actions[0].UnmetPeers = []string{"z", "a", "z", "m"}
		return s
	}
	s := unsorted()
	_, b := besideIn(t, s)
	group := b.StaysOpen[1]
	same(t, "the reasons of a group", group.Reason.Code, "r0, r1, r2, r3, r4, r5, r6, r7, r8, r9")
	var got []string
	for _, a := range group.Advisories {
		got = append(got, a.ID)
	}
	same(t, "the advisories of a group, each once", got, strings.Fields("A-odd A-both A-deep A-9 A-1 A-5"))
	got = nil
	for _, p := range group.Packages {
		got = append(got, p.Name)
	}
	same(t, "the packages of a group", got, strings.Fields("odd deep more less"))
	got = nil
	for _, e := range b.Exploited.Entries {
		got = append(got, e.ID)
	}
	same(t, "the exploited advisories", got, strings.Fields("A-small A-stuck A-deep A-nowhere A-9 A-1"))
	same(t, "the files of a runtime", b.Support[0].DeclaredIn, strings.Fields("z a m"))
	same(t, "the reasons of the limits", b.Limits.Reasons, []remediationplan.Note{{Code: "z", Text: "z"}, {Code: "a", Text: "a"}, {Code: "m", Text: "m"}})
	same(t, "the releases that were passed over", b.ReleaseAge.PassedOver, []remediationplan.PackageRelease{{Package: "z", Version: "2"}, {Package: "z", Version: "1"}, {Package: "a", Version: "3"}})
	same(t, "what does not fit, each once", b.Fit, []remediationplan.Note{{Code: "unmet_peers", Text: "z"}, {Code: "unmet_peers", Text: "a"}, {Code: "unmet_peers", Text: "m"}})

	encoded := func(r remediationplan.Record) string {
		data, err := remediationplan.Encode(r)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	want := encoded(with(s))
	for range 20 {
		if encoded(with(unsorted())) != want {
			t.Fatal("the same evidence gives other bytes")
		}
	}
	// The order of the copies says nothing, and changes nothing.
	turned := unsorted()
	slices.Reverse(turned.Copies)
	if encoded(with(turned)) != want {
		t.Error("the copies in another order give other bytes")
	}
}

// A step can write one release into two files, and two releases. Only the release of its row has the
// time at which it was published.
func TestReleasesOfAStep(t *testing.T) {
	s := rowsProject()
	edit := func(file, value, target string) remediationplan.Edit {
		return remediationplan.Edit{File: file, Value: value, Before: "~1.0.0", Target: target}
	}
	b := shown{Source: s, plan: remediationplan.Project{Steps: []remediationplan.Step{{ID: "one", Place: "common", Source: s.Records[0].ID,
		Edits: []remediationplan.Edit{edit("a", "small", "1.0.1"), edit("b", "small", "1.0.1"), edit("a", "small-types", "1.0.9"), {File: "a", Value: "gone", Removes: true}}}}}}
	same(t, "the releases", b.targets(), []remediationplan.TargetRelease{{Place: "common", Step: "one", Package: "small", Version: "1.0.1", Published: known("2026-01-02T03:04:05Z")},
		{Place: "common", Step: "one", Package: "small-types", Version: "1.0.9"}})
	b.Records[0].Target.Published += "\x07\u202e"
	same(t, "a time with what does not print", b.targets()[0].Published, known("2026-01-02T03:04:05Z"))
}

// Only a blocked step says that a package keeps an upgrade out.
func TestConflictIsThatOfABlockedStep(t *testing.T) {
	s := actionsProject()
	for i := range s.Candidates.Plan.Remaining {
		s.Candidates.Plan.Remaining[i].NextSteps[0].Reason = "conflicting_dependency:b 1.0.0"
	}
	_, b := besideIn(t, s)
	same(t, "what does not fit", b.Fit, []remediationplan.Note{{Code: "conflicting_dependency", Text: "c 3.0.0: b 1.0.0"}})
}

// What was checked is what the run did. Each case is a reason for no plan, made as Audit makes it.
func TestChecksAreThoseThatWereMade(t *testing.T) {
	const (
		compared = "The installed versions were compared with the advisories."
		looked   = "Audit looked for releases that clear them."
		together = "The steps of Audit's consolidated plan were judged together, on the saved dependency data."
		after    = "A step for a copy that the consolidated plan leaves open was judged after that plan."
		inPart   = "Installed versions were compared with the advisories."
		rest     = "That every installed version was compared: a part of this project's audit failed."
		runs     = "That the project installs, builds, runs or passes its tests."
		runsNew  = "That the project installs, builds, runs or passes its tests with the new versions."
		alone    = "What a part of the plan clears when it stands alone."
		build    = "Who publishes the build of a runtime."
		order    = "In which order the steps can be merged."
	)
	evaluated := func(c *facts.ProjectCandidates) Source {
		return Source{Dir: "app", Audited: true, Affected: 1, Candidates: c, Found: Found{Packages: []FoundPackage{found("a", "1", "high", "A-1")}}}
	}
	raise := &facts.ConsolidatedPlan{Actions: []facts.PlanAction{{RecommendationAction: facts.RecommendationAction{Action: "runtime-upgrade", Package: "engine", Target: "17.x"}}}}
	changed := func(change func(*Source)) Source {
		s := rowsProject()
		change(&s)
		return s
	}
	unread := []string{"lockfile_graph_unavailable"}
	groups := []facts.CandidateGroup{{Package: "a", Current: "1", Target: "2"}}
	// A removal comes from the usage scan, so it is a plan of which nothing was judged together.
	unused := &project{}
	unused.add(row("gone", digest.ClassRemove, "", "", func(r *digest.Record) { r.Clears.ByBand = map[string]int{"high": 1} }))
	removal := unused.source()
	removal.Affected, removal.Copies = 1, []facts.Copy{installedCopy("gone", "1.0.0", "affected", true)}
	removal.Packages = []FoundPackage{found("gone", "1.0.0", "high", "A-1")}
	for name, tc := range map[string]struct {
		s             Source
		reason        string
		done, notDone []string
	}{
		"not audited":    {Source{Dir: "app"}, remediationplan.NoPlanProjectNotAudited, []string{}, []string{"The packages of this project."}},
		"clean":          {Source{Dir: "app", Audited: true, Candidates: &facts.ProjectCandidates{Status: "computed"}}, remediationplan.NoPlanNothingAffected, []string{compared}, []string{runs}},
		"failed in part": {changed(func(s *Source) { s.FailedInPart = true }), "", []string{inPart, together, after}, []string{rest, runsNew, alone, build}},
		"failed in part, without recommendations": {changed(func(s *Source) { s.FailedInPart, s.Candidates = true, nil }), remediationplan.NoPlanRecommendationsNotComputed,
			[]string{inPart}, []string{rest, "Which releases clear them.", runs}},
		"the run names what is not checked": {changed(func(s *Source) {
			unlisted := "app (made-up): " + model.LimitUnlisted
			s.NotCompared = FoundIn(model.Findings{Scope: "all", Limits: []string{unlisted, "other (made-up): 1" + model.LimitNotLocked, "app (made-up): " + model.LimitNoScopeSplit, unlisted, "app (made-up): 2" + model.LimitUnread}},
				model.Project{Dir: "app", Ecosystem: "made-up"}).NotCompared
		}), "", []string{inPart, together, after}, []string{"The packages that the listed ones bring in, if the requirements files do not list them.",
			"2 locked packages whose source Audit does not read.", runsNew, alone, build}},
		"no recommendations": {evaluated(nil), remediationplan.NoPlanRecommendationsNotComputed, []string{compared},
			[]string{"Which releases clear them.", runs}},
		"it cannot be evaluated": {evaluated(&facts.ProjectCandidates{Status: "unsupported", Reasons: []string{"ecosystem"}}), remediationplan.NoPlanEvaluationUnsupported,
			[]string{compared}, []string{"Which releases clear them.", runs}},
		"no rows": {changed(func(s *Source) { s.Limit = "digest_unbalanced" }), remediationplan.NoPlanDigestUnbalanced, []string{compared, together, after},
			[]string{order, runsNew, alone, build}},
		"no rows, and nothing was found": {changed(func(s *Source) {
			s.Limit, s.Records, s.Candidates = "digest_unbalanced", nil, &facts.ProjectCandidates{Status: "partial", Reasons: unread}
		}), remediationplan.NoPlanDigestUnbalanced, []string{compared}, []string{"A whole search for releases that clear them.", runs}},
		"single pins": {evaluated(&facts.ProjectCandidates{Status: "partial", Reasons: unread, Groups: groups}), remediationplan.NoPlanPinsWithoutOrder,
			[]string{compared, looked}, []string{"What must move together.", runsNew}},
		"single pins, and a raise of the runtime": {evaluated(&facts.ProjectCandidates{Status: "computed", Groups: groups, Plan: raise}), remediationplan.NoPlanPinsWithoutOrder,
			[]string{compared, looked}, []string{"What must move together.", runsNew}},
		"no step": {evaluated(&facts.ProjectCandidates{Status: "computed"}), remediationplan.NoPlanNoStepFound, []string{compared, looked}, []string{runs}},
		"the graph could not be read": {evaluated(&facts.ProjectCandidates{Status: "partial", Reasons: unread}), remediationplan.NoPlanEvidenceIncomplete,
			[]string{compared}, []string{"A whole search for releases that clear them.", runs}},
		"no order holds": {changed(func(s *Source) { s.Records = slices.Delete(slices.Clone(s.Records), 0, 1) }), remediationplan.NoPlanNotPlaced, []string{compared, together, after},
			[]string{order, runsNew, alone, build}},
		"a plan of rows": {rowsProject(), "", []string{compared, together, after}, []string{runsNew, alone, build}},
		"a plan of rows that leaves nothing with a step": {changed(func(s *Source) { s.Candidates.Plan.Remaining = nil }), "", []string{compared, together}, []string{runsNew, alone, build}},
		"a plan of rows that leaves copies without a step": {changed(func(s *Source) {
			for i := range s.Candidates.Plan.Remaining {
				s.Candidates.Plan.Remaining[i].NextSteps = nil
			}
		}), "", []string{compared, together}, []string{runsNew, alone, build}},
		"a removal alone":   {removal, "", []string{compared, looked}, []string{runsNew, alone, build}},
		"a plan of actions": {actionsProject(), "", []string{compared, together}, []string{runsNew, alone, build}},
	} {
		p := with(tc.s).Projects[0]
		reason := ""
		if p.NoPlan != nil {
			reason = p.NoPlan.Reason
		}
		if p.Beside == nil || reason != tc.reason {
			t.Errorf("%s: the reason is %q, want %q; open %+v", name, reason, tc.reason, p.Open)
			continue
		}
		same(t, name, p.Beside.Checks, remediationplan.Checks{Done: tc.done, NotDone: tc.notDone})
	}
}

// The published schema and the reader of a record refuse the same values beside a plan. The edges are
// those that the schema states: of every closed set, of every least number and of every pattern.
func TestSchemaAndReaderAgreeOnTheEdges(t *testing.T) {
	published, err := schema.Raw(schema.RemediationPlan)
	if err != nil {
		t.Fatal(err)
	}
	compiled, err := schema.Compile(published)
	if err != nil {
		t.Fatal(err)
	}
	s := rowsProject()
	s.Candidates.Runtime = &facts.RuntimeBaseline{Runtime: "engine", Current: "11", CurrentEOL: "2024-10", Evaluated: "17", Recommended: "17", RecommendedEOL: "2029-09-30",
		StatedBy: &facts.StatedBy{RuntimeStatement: facts.RuntimeStatement{File: "a", Text: "11", Place: "pin"}}}
	for i := range remediationplan.MaxOthers + 2 {
		s.Named = append(s.Named, RuntimeNamed{RuntimeText: RuntimeText{RuntimeFile{"engine", fmt.Sprintf("b%d", i)}, "12"}, Lines: []string{"12"}})
	}
	encoded, err := remediationplan.Encode(with(s))
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]any
	var root map[string]any
	if json.Unmarshal(encoded, &saved) != nil || json.Unmarshal(published, &root) != nil {
		t.Fatal("no JSON")
	}
	// No run fills this field any more. The record still has it.
	support := saved["projects"].([]any)[0].(map[string]any)["beside"].(map[string]any)["support"].([]any)[0].(map[string]any)
	support["upgrade_months"] = 6.0 // a run has it only without an upgrade
	support["fallback"] = map[string]any{"line": "15", "status": "supported", "end": "2028-01"}
	// And what an advisory says of a release, for which the project has no example.
	{
		project := saved["projects"].([]any)[0].(map[string]any)
		first := func(of map[string]any, list string) map[string]any { return of[list].([]any)[0].(map[string]any) }
		beside, move := project["beside"].(map[string]any), first(first(project, "steps"), "moves")
		advisory := map[string]any{"id": "A-1", "url": nil}
		beside["undecided"] = []any{map[string]any{"package": move["name"], "version": move["to"], "advisory": advisory, "severity": "low"}}
		first(beside, "stays_open")["release"] = map[string]any{"version": "9", "removes": 1.0, "of": 1.0,
			"named_by": []any{map[string]any{"advisory": advisory, "severity": "low", "today": false, "undecided": true}}}
	}
	if encoded, err = json.Marshal(saved); err != nil {
		t.Fatal(err)
	}
	taken, refused, tried := 0, 0, map[string]bool{}
	try := func(at string, set func(any), was any, values ...any) {
		tried[at] = true
		for _, value := range append(values, was) {
			set(value)
			data, err := json.Marshal(saved)
			if err != nil {
				t.Fatal(err)
			}
			broken := compiled.Validate(data, schema.Current)
			_, unread := remediationplan.Decode(data)
			if (broken == nil) != (unread == nil) {
				t.Errorf("%s is %v: the schema says %v, the reader %v", at, value, broken, unread)
			}
			if broken == nil {
				taken++
			} else {
				refused++
			}
		}
	}
	defs := root["$defs"].(map[string]any)
	var walk func(at string, node map[string]any, value any, set func(any))
	walk = func(at string, node map[string]any, value any, set func(any)) {
		if ref, ok := node["$ref"].(string); ok {
			node = defs[strings.TrimPrefix(ref, "#/$defs/")].(map[string]any)
		}
		if words, ok := node["enum"].([]any); ok {
			try(at, set, value, append(slices.Clone(words), "", "in-no-set", strings.ToUpper(words[0].(string)))...)
		}
		if least, ok := node["minimum"].(float64); ok {
			try(at, set, value, least-1, least, least+1, -1000)
		}
		if _, ok := node["pattern"]; ok {
			try(at, set, value, nil, "", "2028", "2028-1", "2028-01", "2028-01-31", "2028-01-31T00", " 2028-01", "2028-01\n")
		}
		switch v := value.(type) {
		case map[string]any:
			for key, child := range node["properties"].(map[string]any) {
				walk(at+"/"+key, child.(map[string]any), v[key], func(x any) { v[key] = x })
			}
		case []any:
			for i := range v {
				walk(at+"/*", node["items"].(map[string]any), v[i], func(x any) { v[i] = x })
			}
		}
	}
	// The edges begin at the two objects. Neither is required, and none can be null.
	project := saved["projects"].([]any)[0].(map[string]any)
	for name, holder := range map[string]map[string]any{"run": saved, "beside": project} {
		before := refused
		try("/"+name, func(x any) { holder[name] = x }, holder[name], nil, "", 1, []any{}, map[string]any{})
		if refused != before+5 {
			t.Errorf("%d of 5 values that are no %s are refused", refused-before, name)
		}
	}
	walk("/run", map[string]any{"$ref": "#/$defs/Run"}, saved["run"], nil)
	walk("/beside", map[string]any{"$ref": "#/$defs/Beside"}, saved["projects"].([]any)[0].(map[string]any)["beside"], nil)

	// Every edge that the schema states for the two objects was tried.
	var list func(at string, node map[string]any)
	list = func(at string, node map[string]any) {
		if ref, ok := node["$ref"].(string); ok {
			node = defs[strings.TrimPrefix(ref, "#/$defs/")].(map[string]any)
		}
		if (node["enum"] != nil || node["minimum"] != nil || node["pattern"] != nil) && !tried[at] {
			t.Errorf("%s was not tried", at)
		}
		if items, ok := node["items"].(map[string]any); ok {
			list(at+"/*", items)
		}
		properties, _ := node["properties"].(map[string]any)
		for key, child := range properties {
			list(at+"/"+key, child.(map[string]any))
		}
	}
	list("/run", map[string]any{"$ref": "#/$defs/Run"})
	list("/beside", map[string]any{"$ref": "#/$defs/Beside"})
	if taken < 50 || refused < 50 || len(tried) < 25 {
		t.Errorf("%d places, %d values taken, %d refused", len(tried), taken, refused)
	}
	if !reflect.DeepEqual(saved, func() (again map[string]any) { _ = json.Unmarshal(encoded, &again); return }()) {
		t.Error("a value was not put back")
	}
}
