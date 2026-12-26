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

// TestUnresolvedReason tells apart what an advisory without a fix for the installed version still names, with
// a target and without one.
func TestUnresolvedReason(t *testing.T) {
	const (
		start  = "The target is the lowest release that clears the other advisories. Of the unresolved, "
		notIn  = " The target does not include such a version, because the advisory states no fix for the range that holds the installed version. A move to such a version can clear "
		noFix  = "No advisory states a fix for the range that holds this version. Of the advisories, "
		latest = "<=5.3.39 || >=6.1.0 <=6.1.21 || >=6.2.0 <6.2.19 || >=7.0.0 <7.0.8"
	)
	for _, c := range []struct {
		name, target string
		affected     []string // of the advisories without a fix for the installed version
		others       int      // unresolved advisories that name one
		want         string
	}{
		{"no later fix", "5.3.30", []string{"<=5.3.39"}, 0, start + "1 names no later fixed version."},
		{"no end", "5.3.30", []string{">=0.0.0"}, 0, start + "1 names no later fixed version."},
		{"a later line", "5.3.30", []string{latest}, 0, start + "1 names a fixed version only for a later line (first fixed: 6.2.19)." + notIn + "it."},
		{"each kind", "5.3.30", []string{"<=5.3.39", latest, latest, "<=5.3.40 || >=6.1.0 <6.1.14", ""}, 1,
			start + "1 names no later fixed version; 1 gives no version range that Audit can read; 3 name a fixed version only for a later line (first fixed: 6.1.14, 6.2.19); 1 is cleared by no later stable release of the same kind." + notIn + "them."},
		{"a fix below the target", "6.2.5", []string{"<=5.3.40 || >=6.1.0 <6.1.14 || >=6.2.0 <6.2.19"}, 0, start + "1 names a fixed version only for a later line (first fixed: 6.2.19)." + notIn + "it."},
		{"the target is outside", "6.2.5", []string{"<=5.3.40 || >=6.1.0 <6.1.14"}, 0, start + "1 has ranges that do not hold the target, but the whole record does not confirm that the target is clear."},
		{"no target, no later fix", "", []string{"<=5.3.39", ">=0.0.0"}, 0, "The advisories name no later fixed version."},
		{"no target, a later line", "", []string{latest, "<=5.3.39"}, 0, noFix + "1 names no later fixed version; 1 names a fixed version only for a later line (first fixed: 6.2.19). A move to such a version can clear it."},
		{"no target, no range", "", []string{""}, 0, noFix + "1 gives no version range that Audit can read."},
		{"no target, a fix that no release has", "", nil, 1, "An advisory names a fixed version, but no later stable release of the same kind on Maven Central clears all such advisories. " + sameKind},
	} {
		l := model.Library{Version: "5.3.0", Fix: model.Fix{Target: c.target}}
		for i, affected := range c.affected {
			l.Advisories = append(l.Advisories, model.Advisory{IDs: []string{"A" + string(rune('0'+i))}, Affected: affected})
		}
		for range c.others {
			l.Advisories = append(l.Advisories, model.Advisory{IDs: []string{"B"}, Affected: "<5.4", Patched: ">=5.4"})
		}
		for _, a := range l.Advisories {
			l.Fix.Unresolved = append(l.Fix.Unresolved, a.IDs[0])
		}
		reason := unresolvedReason
		if c.target == "" {
			reason = noFixReason
		}
		if got := reason("maven", l); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
		if got := reason("python", l); got != "" {
			t.Errorf("%s, another ecosystem: %q", c.name, got)
		}
		l.Fix.Unresolved = nil
		if got := unresolvedReason("maven", l); got != "" {
			t.Errorf("%s, nothing unresolved: %q", c.name, got)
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
