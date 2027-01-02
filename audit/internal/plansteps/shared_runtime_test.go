package plansteps

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// Two projects share the change of a runtime only when one file states the version of both. A measured release comes from no
// file. So a project with one shares nothing, also when a file that both have stands beside it with the same version.
func TestAMeasuredRuntimeIsNotShared(t *testing.T) {
	image := facts.RuntimeStatement{File: "Dockerfile", Text: "engine:11.0.0", Place: "image"}
	measured := facts.RuntimeStatement{Text: "11.0.0", Place: "measured"}
	stated := &facts.StatedBy{RuntimeStatement: image}
	beside := &facts.StatedBy{RuntimeStatement: measured, Others: []facts.RuntimeStatement{image}}
	for name, tc := range map[string]struct {
		first, second *facts.StatedBy
		files         []string
		shared        bool
	}{
		"one file for both":     {stated, stated, []string{"Dockerfile", "Dockerfile"}, true},
		"measured for both":     {beside, beside, []string{"", ""}, false},
		"measured for the one":  {stated, beside, []string{"Dockerfile", ""}, false},
		"an older run, no file": {nil, nil, []string{"", ""}, false},
	} {
		t.Run(name, func(t *testing.T) {
			var in remediationplan.Input
			for i, by := range []*facts.StatedBy{tc.first, tc.second} {
				p := &project{}
				p.raise("11.0.0", "exact")
				p.runtime.StatedBy = by
				p.do(upgrade("declared", "1.2.0", "r"))
				p.add(row("declared", "bump", "1.2.0", "minor"))
				of := Project(p.source())
				of.Dir, of.Ecosystem = []string{"app", "web"}[i], []string{"made-up", "other"}[i]
				in.Projects = append(in.Projects, of)
			}
			r, err := remediationplan.Build(in)
			if err != nil {
				t.Fatal(err)
			}
			var files []string
			raises, shared := 0, false
			for _, p := range r.Projects {
				if p.NoPlan != nil || len(p.Runtimes) != 1 {
					t.Fatalf("%s: no plan %+v, runtimes %+v", p.Dir, p.NoPlan, p.Runtimes)
				}
				files = append(files, p.Runtimes[0].StatedFile)
				for _, u := range p.Units {
					if u.Kind == remediationplan.UnitRuntime {
						raises, shared = raises+1, shared || len(u.SharedWith) > 0
					}
				}
			}
			if want := map[bool]int{true: 1, false: 2}[tc.shared]; !slices.Equal(files, tc.files) || shared != tc.shared || raises != want {
				t.Errorf("the files are %q, %d pull requests change the runtime, shared %v", files, raises, shared)
			}
		})
	}
}
