package compare

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// An advisory of a publisher is absent from a side only when that side shows it, for the unit and for
// every other installed version when the group has no unit there.
func TestPublisherAbsence(t *testing.T) {
	const id = "GHSA-2222-2222-2222"
	published := adv(id, "high", "<2.0.0")
	published.Source = model.SourcePublisher
	markers := &model.PythonMarkers{Version: "3.12", Platform: "linux", Machine: "x86_64"}
	pins := func(version string, records ...Record) Project {
		return pythonProject("p=="+version+"\nq==1.0.0\n", markers, records...)
	}
	php := func(version string, records ...Record) Project {
		return composerProject(t, `{"name":"a/a","require":{"v/p":"*"}}`, `{"packages":[{"name":"v/p","version":"`+version+`"}],"packages-dev":[]}`, records...)
	}
	// Two copies of p: one of the root and one below holder.
	npm := func(top, nested string, records ...Record) Project {
		nodes := []node{{"node_modules/p", "p", top}, {"node_modules/holder", "holder", "1.0.0"}}
		edges := []edge{{"", "p", "node_modules/p"}, {"", "holder", "node_modules/holder"}}
		if nested != "" {
			nodes = append(nodes, node{"node_modules/holder/node_modules/p", "p", nested})
			edges = append(edges, edge{"node_modules/holder", "p", "node_modules/holder/node_modules/p"})
		}
		return npmProject(graphOf(nodes, edges), records...)
	}
	checked := func(p Project) Project {
		p.PublisherClear = func(_, version string, _ []string) bool { return strings.HasPrefix(version, "2.") }
		return p
	}
	const open = "inconclusive"
	for _, tc := range []struct {
		name          string
		before, after Project
		want          []string
	}{
		{"python, other version not checked before", pins("2.0.0"), checked(pins("1.0.0", rec("p", "1.0.0", published))), []string{open}},
		{"python, same version not checked before", pins("1.0.0"), checked(pins("1.0.0", rec("p", "1.0.0", published))), []string{open}},
		{"python, checked before", checked(pins("2.0.0")), checked(pins("1.0.0", rec("p", "1.0.0", published))), []string{OutcomeNew}},
		{"python, not checked after", checked(pins("1.0.0", rec("p", "1.0.0", published))), pins("2.0.0"), []string{open}},
		{"python, checked after", checked(pins("1.0.0", rec("p", "1.0.0", published))), checked(pins("2.0.0")), []string{OutcomeCleared}},
		{"php, not checked before", php("2.0.0"), checked(php("1.0.0", rec("v/p", "1.0.0", published))), []string{open}},
		{"php, checked before", checked(php("2.0.0")), checked(php("1.0.0", rec("v/p", "1.0.0", published))), []string{OutcomeNew}},
		{"php, not checked after", checked(php("1.0.0", rec("v/p", "1.0.0", published))), php("2.0.0"), []string{open}},
		{"php, checked after", checked(php("1.0.0", rec("v/p", "1.0.0", published))), checked(php("2.0.0")), []string{OutcomeCleared}},
		{"another version has it from the tool, not checked after", checked(npm("1.0.0", "1.1.0", rec("p", "1.0.0", adv(id, "high", "<1.1.0")), rec("p", "1.1.0", published))),
			npm("2.0.0", "2.0.0"), []string{OutcomeCleared, open}},
		{"copy removed, the other not checked", checked(npm("2.0.0", "1.0.0", rec("p", "1.0.0", published))), npm("2.0.0", ""), []string{open}},
		{"copy removed, the other checked", checked(npm("2.0.0", "1.0.0", rec("p", "1.0.0", published))), checked(npm("2.0.0", "")), []string{OutcomeCleared}},
	} {
		before, after := sideOf("before", tc.before), sideOf("after", tc.after)
		bound(before, after)
		var got []string
		for _, r := range run(t, before, after, nil).Rows {
			if r.Kind != KindAdvisory {
				continue
			}
			got = append(got, r.Outcome)
			if (r.Outcome == open) != slices.Contains(r.Reasons, ReasonPublisherIncomplete) {
				t.Errorf("%s: %s %v", tc.name, r.Outcome, r.Reasons)
			}
		}
		if slices.Sort(got); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v", tc.name, got)
		}
	}
}
