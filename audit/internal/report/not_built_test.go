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
		{[]string{"python"}, true, ""}, {[]string{"ruby"}, true, ""}, {[]string{"jvm"}, false, ""}, {[]string{"jvm", "ruby"}, false, ""}, {[]string{"npm", "jvm"}, true, ""},
		{[]string{"maven", "ruby"}, false, "Maven yet."}, {[]string{"maven", "gradle", "maven"}, false, "Maven and Gradle yet."},
		{[]string{"npm", "gradle"}, true, "Gradle yet."},
	} {
		var f model.Findings
		for _, e := range c.ecosystems {
			f.Projects = append(f.Projects, model.Project{Dir: e, Ecosystem: e, Status: "audited"})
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

// TestUnresolvedReason tells an advisory without a fixed version from one that no later release clears.
func TestUnresolvedReason(t *testing.T) {
	advisory := func(id, patched string) model.Advisory { return model.Advisory{IDs: []string{id}, Patched: patched} }
	l := model.Library{Advisories: []model.Advisory{advisory("A", ""), advisory("B", "3"), advisory("C", ""), advisory("D", "2")},
		Fix: model.Fix{Target: "2", Unresolved: []string{"A", "B", "C"}}}
	const want = "The target is the lowest release that clears the other advisories. Of the unresolved, 2 name no fixed version for this version; 1 is cleared by no later stable release of the same kind."
	if got := unresolvedReason("maven", l); got != want {
		t.Errorf("%q", got)
	}
	if got := unresolvedReason("python", l); got != "" {
		t.Errorf("another ecosystem: %q", got)
	}
	l.Fix.Unresolved = nil
	if got := unresolvedReason("maven", l); got != "" {
		t.Errorf("nothing unresolved: %q", got)
	}
}
