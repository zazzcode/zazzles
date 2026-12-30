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
		"another fix is out":    {"", "", "1.5", []string{"brick 1, tile", "d.txt keeps brick 1.5, because grate 1 needs brick <2."}, "still open. No"},
		"once":                  {"", "", "", []string{"brick, tile"}, "brick 1, tile"},
	} {
		r := withSet(t, func(s *plan.VersionSet) {
			s.Apart = []plan.SetApart{{Package: "brick", Files: []string{"a.txt", "b.txt"}}, {Package: "sand", Files: []string{"b.txt", "c.txt"}}, {Package: "tile", Files: []string{"a.txt", "b.txt"}}}
			if tc.left != "" {
				s.LeftOut = []plan.SetLeftOut{{Package: "brick", Today: tc.left, Release: "2", Files: []string{"d.txt"}, Advisories: []plan.Advisory{},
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
		for _, text := range append(tc.says, "a.txt, b.txt and c.txt are not installed together, because they have different versions of brick, sand and tile.",
			"Files that are not installed together brick and tile have different versions in these files: a.txt, b.txt sand has different versions in these files: b.txt, c.txt") {
			if !strings.Contains(page, text) {
				t.Errorf("%s: the page lacks %q: %s", name, text, page)
			}
		}
		if strings.Contains(page, tc.lacks) {
			t.Errorf("%s: the page says %q", name, tc.lacks)
		}
	}
}

// The page names the files that get a fix and those that keep the version, each with its reason.
func TestAFixThatSomeFilesKeepOut(t *testing.T) {
	left := func(release string, open *plan.Note, files ...string) plan.SetLeftOut {
		l := plan.SetLeftOut{Package: "brick", Today: "1", Release: release, Files: files, Open: open, Advisories: []plan.Advisory{}, Because: []plan.SetCause{}}
		if release != "" && open == nil {
			l.Because = []plan.SetCause{{By: plan.SetPart{Package: "grate", Version: "1"}, Needs: "brick", Range: "<2"}}
		}
		return l
	}
	withdrawn := left("2", nil, "b.txt")
	withdrawn.Because = []plan.SetCause{{By: plan.SetPart{Package: "brick", Version: "2"}, Problem: &plan.Note{Code: "w", Text: "it was withdrawn"}}}
	const some, open = "The set puts brick 2 in oven.txt. ", " brick counts as still open."
	for name, tc := range map[string]struct {
		left []plan.SetLeftOut
		want string
	}{
		"one file":     {[]plan.SetLeftOut{left("2", nil, "b.txt")}, some + "b.txt keeps brick 1, because grate 1 needs brick <2." + open},
		"two reasons":  {[]plan.SetLeftOut{left("2", nil, "b.txt", "c.txt"), withdrawn}, some + "b.txt and c.txt keep brick 1, because grate 1 needs brick <2. b.txt keeps brick 1, because brick 2 cannot be taken: it was withdrawn. Audit found no later release that can be taken." + open},
		"no fix there": {[]plan.SetLeftOut{left("", nil, "b.txt")}, some + "b.txt keeps brick 1, because nothing there asks for another version." + open},
		"not known":    {[]plan.SetLeftOut{left("2", &plan.Note{Code: "l", Text: "the limit"}, "b.txt")}, some + "b.txt keeps brick 1. Audit does not know whether brick 2 fits there: the limit." + open},
	} {
		r := withSet(t, func(s *plan.VersionSet) {
			s.Apart = []plan.SetApart{{Package: "tile", Files: []string{"b.txt", "oven.txt"}}}
			s.LeftOut = tc.left
		})
		p := &r.Projects[0]
		p.Beside.StaysOpen[0].Packages[0] = plan.PackageCount{Name: "brick", Version: "1", Count: 1}
		p.Steps[0].Moves[0].From, p.Steps[0].Moves[0].To = "1", "2"
		p.Steps[0].Edits = []plan.Edit{{File: p.Dir + "/oven.txt", Value: "brick", Before: "1", After: "2", Target: "2"}}
		if page := plain(drawn(t, r)); !strings.Contains(page, tc.want) {
			t.Errorf("%s: the page lacks %q: %s", name, tc.want, page)
		} else if strings.Contains(page, "Files that are not installed together") {
			t.Errorf("%s: the details repeat the sentence of the box", name)
		}
	}
}

// With many files the box says once that they are apart, and the details have the rest.
func TestManyFilesApart(t *testing.T) {
	page := plain(drawn(t, withSet(t, func(s *plan.VersionSet) {
		for i, name := range []string{"clay", "glaze", "kiln", "sand", "tile"} {
			files := []string{"py310.txt", "py311.txt", "py312.txt", "py38.txt", "py39.txt"}
			s.Apart = append(s.Apart, plan.SetApart{Package: name, Files: append(files[:i:i], files[i+1:]...)})
		}
	})))
	for text, times := range map[string]int{
		"py310.txt, py311.txt, py312.txt, py38.txt and 1 more are not installed together, because they have different versions of clay, glaze, kiln, sand and 1 more.": 1,
		" not installed together, because": 1, "has different versions in these files": 5,
	} {
		if n := strings.Count(page, text); n != times {
			t.Errorf("%d times %q: %s", n, text, page)
		}
	}
}
