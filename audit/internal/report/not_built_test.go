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
		{[]string{"python"}, true, ""}, {[]string{"ruby"}, true, ""}, {[]string{"jvm"}, true, ""},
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
