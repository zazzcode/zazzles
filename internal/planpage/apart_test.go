package planpage

import (
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// Files that are not installed together can change one package more than once. The versions tell the changes
// apart in the box and in the details, and a fix that is left out is not taken for one that is in the set.
func TestAPackageThatChangesTwice(t *testing.T) {
	for name, tc := range map[string]struct {
		from, to string // of the second step, the first one goes from 1 to 2
		left     string // the version of today of a fix 2 that is left out
		says     []string
		lacks    string
	}{
		"two versions of today": {"1.5", "2", "", []string{"brick 1, brick 1.5"}, "brick, brick"},
		"one version of today":  {"1", "3", "", []string{"brick 1 to 2, brick 1 to 3"}, "brick, brick"},
		"another fix is out":    {"", "", "1.5", []string{"brick 1, tile", "brick 1.5 to 2 is not in the set: grate 1 needs brick <2."}, "brick 2 is not in the set"},
		"once":                  {"", "", "", []string{"brick, tile"}, "brick 1, tile"},
	} {
		r := withSet(t, func(s *plan.VersionSet) {
			s.Apart = []plan.SetApart{{Package: "brick", Files: []string{"a.txt", "b.txt"}}, {Package: "sand", Files: []string{"b.txt", "c.txt"}}, {Package: "tile", Files: []string{"a.txt", "b.txt"}}}
			if tc.left != "" {
				s.LeftOut = []plan.SetLeftOut{{Package: "brick", Today: tc.left, Release: "2", Advisories: []plan.Advisory{},
					Because: []plan.SetCause{{By: plan.SetPart{Package: "grate", Version: "1"}, Needs: "brick", Range: "<2"}}}}
			}
		})
		p := &r.Projects[0]
		for i := range p.Steps {
			p.Steps[i].Moves[0].From, p.Steps[i].Moves[0].To = "1", "2"
		}
		if tc.left != "" {
			p.Beside.StaysOpen[0].Packages[0] = plan.PackageCount{Name: "brick", Version: tc.left, Count: 2}
		}
		if tc.from != "" {
			p.Steps[1].Name, p.Steps[1].Moves[0].Name, p.Steps[1].Moves[0].From, p.Steps[1].Moves[0].To = "brick", "brick", tc.from, tc.to
		}
		page := plain(drawn(t, r))
		for _, text := range append(tc.says, "brick and tile have different versions in a.txt and b.txt, so these files are not installed together. "+
			"sand has different versions in b.txt and c.txt, so these files are not installed together. Audit looked at each file alone, with the files that it includes.") {
			if !strings.Contains(page, text) {
				t.Errorf("%s: the page lacks %q: %s", name, text, page)
			}
		}
		if strings.Contains(page, tc.lacks) {
			t.Errorf("%s: the page says %q", name, tc.lacks)
		}
	}
}
