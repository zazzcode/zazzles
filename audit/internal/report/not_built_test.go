package report

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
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
// open, and does not say of the others that no release clears them.
func TestFixReasonBesideYoungRelease(t *testing.T) {
	advisory := func(id, affected, patched string) model.Advisory {
		return model.Advisory{IDs: []string{id}, Affected: affected, Patched: patched}
	}
	const other = "Of the other advisories, 1 gives only a last affected version (1.5). On Maven Central, the newest stable release of the same kind in the 1 line is 1.7. It is outside the range of every advisory listed for the installed version."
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
		{"one stays open beside a target", both, "1.2", []string{"A", "B"}, "eligible", other},
		{"the age of the later release is not known", both, "", []string{"A", "B"}, "unknown", other + " Audit does not know its age, and it can be younger than the minimum release age."},
		{"the later release is too young", both, "", []string{"A", "B"}, "ineligible", other + " It is younger than the minimum release age."},
		{"a named fix that no release has", []model.Advisory{both[0], advisory("C", "<9", ">=9")}, "", []string{"A", "C"}, "eligible",
			"Of the other advisories, 1 is cleared by no later stable release of the same kind. No later release is named here: the newest stable release of the same kind on Maven Central, 1.7, is inside the range of an advisory listed for the installed version."},
	} {
		l := model.Library{Name: "g:a", Version: "1.0", Advisories: c.advisories,
			Fix: model.Fix{Target: c.target, Unresolved: c.unresolved, TooNew: []model.TooNew{{Target: "1.4", Clears: []string{"A"}}}}}
		if got := fixReason("maven", l, map[string][]string{"g:a": {"1.0", "1.2", "1.4", "1.7"}}, func(string, string) string { return c.next }); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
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
