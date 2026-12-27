package report

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maveninv"
)

// TestRecommendationAdvice checks that the page names the flag only where the flag does something.
func TestRecommendationAdvice(t *testing.T) {
	const flag, notBuilt = "Request candidate evaluation with <code>--remediation-facts</code>.", "Audit does not build recommendations for "
	for _, c := range []struct {
		ecosystems []string
		flag       bool
		want       string
	}{
		{[]string{"python"}, true, ""}, {[]string{"ruby"}, true, ""}, {[]string{"jvm"}, false, "Gradle yet."}, {[]string{"jvm", "ruby"}, false, "Gradle yet."}, {[]string{"npm", "jvm"}, true, "Gradle yet."},
		{[]string{"maven", "jvm"}, false, "Maven and Gradle yet."}, {[]string{"ruby", "-jvm"}, true, ""}, {[]string{"npm", "-maven", "-jvm"}, true, ""},
		{[]string{"maven", "ruby"}, false, "Maven yet."}, {[]string{"maven", "gradle", "maven"}, false, "Maven and Gradle yet."},
		{[]string{"npm", "gradle"}, true, "Gradle yet."},
	} {
		var f model.Findings
		for _, e := range c.ecosystems {
			// A minus stands for a project outside the requested ecosystems.
			p := model.Project{Dir: e, Ecosystem: e, Status: "audited"}
			if name, excluded := strings.CutPrefix(e, "-"); excluded {
				p.Ecosystem, p.Status = name, "excluded"
			}
			f.Projects = append(f.Projects, p)
		}
		var b strings.Builder
		if err := WriteHTML(&b, f); err != nil {
			t.Fatal(err)
		}
		text := b.String()
		if strings.Contains(text, flag) != c.flag || strings.Contains(text, notBuilt) != (c.want != "") || !strings.Contains(text, notBuilt+c.want) && c.want != "" {
			t.Errorf("%v: flag %v, want %q", c.ecosystems, strings.Contains(text, flag), c.want)
		}
	}
}

// TestFixTargetNoteNeedsRecords checks that the note on fix targets names only an ecosystem with a vulnerable package.
func TestFixTargetNoteNeedsRecords(t *testing.T) {
	found := []model.Library{{Name: "g:a", Version: "1", Scope: "prod", Advisories: []model.Advisory{{IDs: []string{"GHSA-a"}, Severity: "high"}}}}
	for _, c := range []struct {
		java model.Project
		want string
	}{
		{model.Project{Dir: "s", Ecosystem: "jvm", Status: "unsupported"}, ""}, {model.Project{Dir: "s", Ecosystem: "maven", Status: "audited"}, ""},
		{model.Project{Dir: "s", Ecosystem: "maven", Status: "audited", Libraries: found}, " (for Maven, a fix is a fix target, which can leave advisories open)"},
	} {
		var b strings.Builder
		if err := WriteHTML(&b, model.Findings{Projects: []model.Project{{Dir: "web", Ecosystem: "npm", Status: "audited", Libraries: found}, c.java}}); err != nil {
			t.Fatal(err)
		}
		if _, line, shown := strings.Cut(b.String(), "Records without a fix: "); !shown || !strings.HasPrefix(line[1:], c.want+"</li>") {
			t.Errorf("%s with %d records: %.120q", c.java.Ecosystem, len(c.java.Libraries), line)
		}
	}
}

// TestFixReason prints facts: one clause for each case, one version at most, and why there is none. The facts
// themselves are tested in maveninv, and what a page may name in audit/cli.
func TestFixReason(t *testing.T) {
	const (
		newest  = "On Maven Central, the newest stable release of the same kind in the "
		outside = "outside the range of every advisory listed for the installed version."
		open    = "The target is the lowest release that clears the other advisories. Of the unresolved, "
		noFix   = "No advisory states a fix for the range that holds this version. Of the advisories, "
		none    = "Maven Central has no later stable release of the same kind."
	)
	advisory := func(affected, patched string) model.Advisory {
		return model.Advisory{IDs: []string{affected}, Affected: affected, Patched: patched}
	}
	for _, c := range []struct {
		name, target string
		advisories   []model.Advisory
		releases     []string
		want         string
	}{
		{"a later line", "5.3.30", []model.Advisory{advisory("<=5.3.39 || >=6.1.0 <6.1.9", ""), advisory("<=5.3.40 || >=6.0.0 <6.2.1", "")}, []string{"6.1.9", "6.2.1", "6.2.2", "7.0"},
			open + "2 name a fixed version only for a later range of versions. " + newest + "6 line is 6.2.2 (a major version). It is " + outside},
		{"above a gap of the line", "", []model.Advisory{advisory("<=5.3.39 || >=5.5 <5.6", "")}, []string{"5.4", "5.5", "5.6"},
			noFix + "1 names a fixed version only for a later range of versions. " + newest + "5 line is 5.6. It is " + outside},
		{"each other case", "5.3.30", []model.Advisory{advisory(">=0.0.0", ""), advisory("<=5.3.39", ""), advisory("<=5.3.30", ""), advisory("<5.2", ""), advisory("<5.4", ">=5.4")}, []string{"5.3.30"},
			open + "1 gives no end of the affected versions; 2 give only a last affected version (5.3.30, 5.3.39); 1 has ranges that do not hold the target, but the whole record does not confirm that the target is clear; " +
				"1 is cleared by no later stable release of the same kind. " + none},
		{"the newest release is affected", "", []model.Advisory{advisory("<=5.3.39 || >=5.5 <5.6", "")}, []string{"5.4", "5.5"},
			noFix + "1 names a fixed version only for a later range of versions. No later release is named here: the newest stable release of the same kind on Maven Central, 5.5, is inside the range of an advisory listed for the installed version."},
		{"no range", "", []model.Advisory{advisory("", "")}, []string{"9"},
			noFix + "1 gives no version range that Audit can read. No later release is named here, because Audit cannot compare one with every advisory."},
		{"the target is outside", "5.3.30", []model.Advisory{advisory("<5.2", "")}, []string{"9"},
			open + "1 has ranges that do not hold the target, but the whole record does not confirm that the target is clear. The target is " + outside},
		{"no release list", "", []model.Advisory{advisory("<=5.3.39", "")}, nil,
			noFix + "1 gives only a last affected version (5.3.39). No later release is named here: the list of releases is in the raw files of the run, in `raw/`."},
		{"another kind", "", []model.Advisory{advisory("<=5.3.39", "")}, []string{"6.0-jre"}, noFix + "1 gives only a last affected version (5.3.39). " + none + " " + sameKind},
		{"a fix that no release has", "", []model.Advisory{advisory("<5.4", ">=5.4")}, []string{"5.3.1"}, "An advisory names a fixed version, but no later stable release of the same kind on Maven Central clears all such advisories."},
	} {
		l := model.Library{Name: "g:a", Version: "5.3.0", Advisories: c.advisories, Fix: model.Fix{Target: c.target}}
		for _, a := range l.Advisories {
			l.Fix.Unresolved = append(l.Fix.Unresolved, a.IDs[0])
		}
		releases := map[string][]string{}
		if c.releases != nil {
			releases["g:a"] = c.releases
		}
		if got := fixReason("maven", l, releases, nil); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
		if got := fixReason("python", l, releases, nil); got != "" {
			t.Errorf("%s, another ecosystem: %q", c.name, got)
		}
		if l.Fix.Unresolved = nil; c.target != "" && fixReason("maven", l, releases, nil) != "" {
			t.Errorf("%s: a reason with nothing unresolved", c.name)
		}
	}
}

// TestLimitTextKeepsOtherEcosystems checks that only a limit of a project with an inventory gets code marks.
func TestLimitTextKeepsOtherEcosystems(t *testing.T) {
	projects := []model.Project{{Dir: "a", Ecosystem: "maven"}, {Dir: "b", Ecosystem: "npm"}}
	f := model.Findings{Projects: projects, Limits: []string{"a (maven): the scope `provided`", "b (npm): `x` + y"}}
	var b strings.Builder
	if err := WriteHTML(&b, f); err != nil {
		t.Fatal(err)
	}
	if want := "Limits: a (maven): the scope <code>provided</code>; b (npm): `x` &#43; y."; !strings.Contains(b.String(), want) {
		t.Errorf("no %q", want)
	}
}

// TestCoverageOfExcludedProjects checks that a project outside the requested ecosystems keeps the saved words.
func TestCoverageOfExcludedProjects(t *testing.T) {
	projects := []model.Project{{Dir: "a", Ecosystem: "maven", Status: "excluded"}, {Dir: "b", Ecosystem: "jvm", Status: "excluded"}, {Dir: "c", Ecosystem: "maven", Status: "audited"}}
	for i, want := range []string{"not requested", "not requested", "not built yet for Maven"} {
		p := model.RemediationProject{Dir: projects[i].Dir, Ecosystem: projects[i].Ecosystem, Candidates: "not_requested"}
		if got := candidateCoverage(projects, p); got != want {
			t.Errorf("%s: %q, want %q", p.Dir, got, want)
		}
	}
}

// TestFixReasonBesideYoungRelease checks that the reason speaks only of what the release that is too new leaves
// open, and that it says the same of what no release clears as it does without a young release.
func TestFixReasonBesideYoungRelease(t *testing.T) {
	advisory := func(id, affected, patched string) model.Advisory {
		return model.Advisory{IDs: []string{id}, Affected: affected, Patched: patched}
	}
	const last = "1 gives only a last affected version (1.5). On Maven Central, the newest stable release of the same kind in the 1 line is 1.7. It is outside the range of every advisory listed for the installed version."
	const other = "Of the other advisories, " + last
	both := []model.Advisory{advisory("A", "<1.4", ">=1.4"), advisory("B", "<=1.5", "")}
	for _, c := range []struct {
		name       string
		advisories []model.Advisory
		target     string
		unresolved []string
		next       string // the state of the age of every release
		want       string
	}{
		{"all are cleared, no target", both[:1], "", []string{"A"}, "unknown", ""},
		{"all are cleared, a target clears a part", both[:1], "1.2", []string{"A"}, "unknown", ""},
		{"one stays open", both, "", []string{"A", "B"}, "eligible", other},
		{"one stays open beside a target", both, "1.2", []string{"A", "B"}, "eligible", "Of the unresolved advisories, " + last},
		{"the age of the later release is not known", both, "", []string{"A", "B"}, "unknown", other + " Audit does not know its age, and it can be younger than the minimum release age."},
		{"the later release is too young", both, "", []string{"A", "B"}, "ineligible", other + " It is younger than the minimum release age."},
		{"a named fix that no release has", []model.Advisory{both[0], advisory("C", "<9", ">=9")}, "", []string{"A", "C"}, "eligible",
			"An advisory names a fixed version, but no later stable release of the same kind on Maven Central clears all such advisories."},
		{"a named fix that no release has beside a target", []model.Advisory{both[0], advisory("C", "<9", ">=9")}, "1.2", []string{"A", "C"}, "eligible",
			"Of the unresolved advisories, 1 is cleared by no later stable release of the same kind. No later release is named here: the newest stable release of the same kind on Maven Central, 1.7, is inside the range of an advisory listed for the installed version."},
	} {
		l := model.Library{Name: "g:a", Version: "1.0", Advisories: c.advisories,
			Fix: model.Fix{Target: c.target, Unresolved: c.unresolved, TooNew: []model.TooNew{{Target: "1.4", Clears: []string{"A"}}}}}
		if got := fixReason("maven", l, map[string][]string{"g:a": {"1.0", "1.2", "1.4", "1.7"}}, func(string, string) string { return c.next }); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

// TestFixTextIsTrue checks the sentences beside a package against its releases and ranges, on random ones: what the page says
// that a release clears lies outside the ranges, and it says that no release clears only when none does, young or old. The
// first case has an old release that clears one advisory and a young one that clears the other.
func TestFixTextIsTrue(t *testing.T) {
	const young, old = "2026-11-29T02:00:00Z", "2026-11-25T02:00:00Z"
	policy := facts.ReleaseAgePolicy{Minutes: 1440, FloorMinutes: 1440, AssessedAt: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
	tooNew := regexp.MustCompile("Too new to install: `([^`]+)`.*?It clears ([0-9]+) of ([0-9]+) advisor(?:y|ies); (.*?)\\.(?: |$)")
	clause := regexp.MustCompile(`([0-9]+) (?:gives?|has|have|names?|is|are) `)
	none := regexp.MustCompile(`([0-9]+) (?:is|are) cleared by no later stable release`)
	next := regexp.MustCompile(`line is ([0-9.]+)`)
	random := rand.New(rand.NewPCG(37, 3))
	seen := map[string]int{}
	for n := range 6000 {
		installed, versions := "1.0", []string{"1.1", "1.2", "1.3", "2.0", "2.1", "3.0"}
		bounds := append([]string{"0"}, versions...)
		var specs [][]string // the ranges of each advisory: the start, "<" or "<=", and the end
		times := map[string]string{}
		for range 1 + random.IntN(3) {
			var ranges []string
			for k := range 1 + random.IntN(3) {
				from := 0
				if k > 0 {
					from = random.IntN(len(bounds))
				}
				to := from + 1 + random.IntN(len(bounds)-from)
				end := "9"
				if to < len(bounds) {
					end = bounds[to]
				}
				ranges = append(ranges, bounds[from]+" "+[]string{"<", "<", "<", "<="}[random.IntN(4)]+" "+end)
			}
			specs = append(specs, ranges)
		}
		for _, v := range versions {
			times[v] = []string{young, young, young, old, old, old, ""}[random.IntN(7)]
		}
		if n == 0 {
			installed, versions, times = "1.33", []string{"1.34", "2.0.9", "2.1.3"}, map[string]string{"1.34": old, "2.0.9": young, "2.1.3": old}
			specs = [][]string{{"0 < 1.34", "2.0 < 3"}, {"0 < 2.0.9", "2.1 < 2.1.3"}}
		}
		var records []string
		for k, ranges := range specs {
			var texts []string
			for _, r := range ranges {
				part := strings.Fields(r)
				texts = append(texts, fmt.Sprintf(`{"type":"ECOSYSTEM","events":[{"introduced":"%s"},{"%s":"%s"}]}`, part[0], map[string]string{"<": "fixed", "<=": "last_affected"}[part[1]], part[2]))
			}
			records = append(records, fmt.Sprintf(`{"id":"GHSA-222%d-2222-2222","affected":[{"package":{"ecosystem":"Maven","name":"g:a"},"ranges":[%s]}]}`, k+2, strings.Join(texts, ",")))
		}
		raw := []byte(`{"results":[{"source":{"type":"sbom"},"packages":[{"package":{"name":"g:a","version":"` + installed + `","ecosystem":"Maven"},"vulnerabilities":[` + strings.Join(records, ",") + `]}]}]}`)
		releases := []inventory.Releases{{Name: "g:a", Versions: versions, Changed: young}}
		maveninv.ReadTimes(raw, releases, policy, func(_, version string) string { return times[version] })
		i := inventory.Inventory{Releases: releases, Modules: []inventory.Module{{Path: ".", Packages: []inventory.Package{{Name: "g:a", Version: installed, Scope: "compile", Direct: true}}}}}
		libraries, err := maveninv.Libraries(raw, i, "all", policy)
		if err != nil || len(libraries) != 1 {
			t.Fatalf("%v %v", libraries, err)
		}
		l := libraries[0]
		clears := func(version string, a model.Advisory) bool {
			inside, understood := model.MavenMatchRange(version, a.Affected)
			return understood && !inside
		}
		// The advisories that name a fixed version for the installed one, and those of them that some release clears.
		var named []model.Advisory
		unclearedOpen, clearedOpen := 0, []string{}
		for _, a := range l.Advisories {
			if !slices.ContainsFunc(strings.Split(a.Affected, "||"), func(part string) bool {
				inside, _ := model.MavenMatchRange(installed, part)
				return inside && strings.Contains(part, "<") && !strings.Contains(part, "<=")
			}) {
				continue
			}
			named = append(named, a)
			if open := slices.Contains(l.Fix.Unresolved, a.IDs[0]) && (l.Fix.Target == "" || !clears(l.Fix.Target, a)); !open {
				continue
			}
			if slices.ContainsFunc(versions, func(v string) bool { return clears(v, a) }) {
				clearedOpen = append(clearedOpen, a.IDs[0])
			} else {
				unclearedOpen++
			}
		}
		together := len(named) > 0 && slices.ContainsFunc(versions, func(v string) bool {
			return !slices.ContainsFunc(named, func(a model.Advisory) bool { return !clears(v, a) })
		})
		for _, listed := range []map[string][]string{{"g:a": versions}, nil} { // nil is a page without raw/
			age, reason := model.FixAgeText(l), fixReason("maven", l, listed, nil)
			text := age + " | " + reason
			fail := func(what string) {
				t.Helper()
				t.Fatalf("case %d, %s\nranges %q of %s, times %v, list %v\n%s", n, what, specs, installed, times, listed != nil, text)
			}
			if strings.Contains(reason, "clears all such advisories") {
				if seen["none together"]++; together {
					fail("a listed release clears all that name a fixed version")
				}
			}
			if m := none.FindStringSubmatch(reason); m != nil {
				if seen["none"]++; m[1] != strconv.Itoa(unclearedOpen) {
					fail(fmt.Sprintf("%d advisories are cleared by no listed release", unclearedOpen))
				}
			} else if listed != nil && l.Fix.Target != "" && unclearedOpen > 0 {
				fail("the page does not say that no release clears an advisory")
			}
			if m := next.FindStringSubmatch(reason); m != nil && slices.ContainsFunc(l.Advisories, func(a model.Advisory) bool { return !clears(m[1], a) }) {
				fail("the later release is inside a range")
			}
			spoken := map[string]bool{}
			rows := tooNew.FindAllStringSubmatch(age, -1)
			if len(rows) != len(l.Fix.TooNew) {
				fail("a release that is too new has no sentence")
			}
			for k, m := range rows {
				ids := l.Fix.TooNew[k].Clears
				if m[2] != strconv.Itoa(len(ids)) || m[3] != strconv.Itoa(len(l.Advisories)) {
					fail("the count of the advisories")
				}
				for _, a := range l.Advisories {
					if id := a.IDs[0]; slices.Contains(ids, id) {
						if spoken[id] = true; !clears(m[1], a) {
							fail(m[1] + " is inside the ranges of " + id)
						}
						if strings.Contains(m[4], "leaves open") {
							if strings.Contains(m[4], id) == clears(l.Fix.Target, a) {
								fail("what the target leaves open")
							}
						} else if l.Fix.Target != "" && !clears(l.Fix.Target, a) {
							fail("the target does not clear the same")
						}
					}
				}
			}
			if l.Fix.Target != "" || together {
				for _, id := range clearedOpen {
					if !spoken[id] {
						fail("nothing says which release clears " + id)
					}
				}
			}
			if strings.Contains(reason, "Of the other advisories") {
				seen["other"]++
				sum := 0
				for _, m := range clause.FindAllStringSubmatch(strings.SplitN(reason, ". ", 2)[0], -1) {
					count, _ := strconv.Atoi(m[1])
					sum += count
				}
				if sum != len(l.Advisories)-len(spoken) {
					fail(fmt.Sprintf("%d other advisories, and the text before speaks of %d of %d", sum, len(spoken), len(l.Advisories)))
				}
			}
			if len(rows) > 0 && strings.Contains(reason, "is the lowest release that clears") {
				fail("a lower release that is too new clears them too")
			}
			if len(rows) > 0 && listed == nil {
				if seen["no list"]++; strings.Contains(reason, "no later stable release") {
					fail("the page has no list to say so")
				}
			}
		}
	}
	for _, kind := range []string{"none together", "none", "other", "no list"} {
		if seen[kind] < 20 {
			t.Errorf("%d cases of %q", seen[kind], kind)
		}
	}
}

// A path in a field of a release that is too new keeps the findings from being written, as in every other field.
func TestTooNewHoldsNoPath(t *testing.T) {
	const path = "/Users/someone/x"
	good := model.TooNew{Target: "2", Change: "major", Published: "2026-11-29T02:00:00Z", InstallableAt: "2026-11-30T02:00:00Z", Clears: []string{"A"}}
	if !safeLibrary(model.Library{Name: "g:a", Fix: model.Fix{TooNew: []model.TooNew{good}}}) || safeLibrary(model.Library{Name: "g:a", Fix: model.Fix{AgeReason: path}}) {
		t.Error("the check of a release without a path, or of the reason")
	}
	for name, change := range map[string]func(*model.TooNew){
		"target": func(n *model.TooNew) { n.Target = path }, "change": func(n *model.TooNew) { n.Change = path }, "published": func(n *model.TooNew) { n.Published = path },
		"installable_at": func(n *model.TooNew) { n.InstallableAt = path }, "clears": func(n *model.TooNew) { n.Clears = []string{"A", path} },
	} {
		bad := good
		change(&bad)
		if safeLibrary(model.Library{Name: "g:a", Fix: model.Fix{TooNew: []model.TooNew{good, bad}}}) {
			t.Errorf("%s holds a path", name)
		}
	}
}
