package digest

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
)

// The texts name the host whose limit stopped the check. A row without a cause is GitHub's, as in
// the files of older builds.
func TestPublisherLimitNamesHost(t *testing.T) {
	const github, npm = "GitHub's rate limit was reached", "The npm registry's rate limit was reached"
	for _, tc := range []struct {
		name      string
		causes    []string
		condition string
		reasons   []string
	}{
		{"GitHub", []string{""}, "stopped by GitHub's rate limit; ", []string{github + ": `a`"}},
		{"npm", []string{publisher.NPMRegistry}, "stopped by the npm registry's rate limit; ", []string{npm + ": `a`"}},
		{"both", []string{publisher.NPMRegistry, "", publisher.NPMRegistry}, "stopped by the rate limits of GitHub and the npm registry; ",
			[]string{github + ": `b`", npm + ": `a`, `c`"}},
	} {
		check := &model.PublisherAdvisories{State: "rate_limited", Packages: 4, PackagesChecked: 1}
		for i, cause := range tc.causes {
			check.NotChecked = append(check.NotChecked, model.PublisherNotChecked{Ecosystem: "npm", Package: string(rune('a' + i)), Reason: "rate_limited", Cause: cause})
		}
		text := NewPublisherText(model.Findings{PublisherAdvisories: check})
		if !strings.HasPrefix(text.Condition, tc.condition) || !strings.Contains(text.Verdict, "This check stopped early.") {
			t.Errorf("%s: %s\n%s", tc.name, text.Condition, text.Verdict)
		}
		section := text.Section()
		if got := strings.Count(section, "rate limit was reached"); got != len(tc.reasons) {
			t.Errorf("%s: %d reasons in\n%s", tc.name, got, section)
		}
		for _, want := range tc.reasons {
			if !strings.Contains(section, "- Not checked. "+want+".") {
				t.Errorf("%s: no %q in\n%s", tc.name, want, section)
			}
		}
	}
}
