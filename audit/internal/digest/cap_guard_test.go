package digest

import (
	"fmt"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// longCapFixture fills every capped list of a dependency record and of a residual group with
// long scoped names: zz-host alone reaches the given number of reasons (nine gives eight
// entries and other) of 25 packages each and 25 shared packages, a shared package is reached by
// 31 controllers, and a vendored owner holds 60 packages reached by 30 controllers.
func longCapFixture(t *testing.T, reasons int) *fixture {
	f := newFixture(t)
	f.declare("@zz-scope-name/zz-host-name", "^1.0.0", "prod", "1.0.0")
	f.rec("rec-host", "@zz-scope-name/zz-host-name", "unknown")
	var controllers []string
	for i := range 30 {
		name := fmt.Sprintf("@zz-scope-name/zz-controller-name-%03d", i)
		f.declare(name, "^1.0.0", "prod", "1.0.0")
		controllers = append(controllers, name)
	}
	for reason := range reasons {
		for i := range 25 {
			name := fmt.Sprintf("@zz-scope-name/zz-left-name-%d-%03d", reason, i)
			location := loc("@zz-scope-name/zz-host-name/node_modules/" + name)
			f.affected(location, name, "1.0.0", "prod", "high", "@zz-scope-name/zz-host-name")
			f.remain(location, fmt.Sprintf("reason_%d", reason),
				facts.RecommendationStep{Action: "replace", Package: name, Location: location, Reason: fmt.Sprintf("reason_%d", reason)})
		}
	}
	for i := range 25 {
		name := fmt.Sprintf("@zz-scope-name/zz-shared-name-%03d", i)
		location := loc(name)
		f.affected(location, name, "1.0.0", "prod", "high", append([]string{"@zz-scope-name/zz-host-name"}, controllers...)...)
		f.remain(location, "range_excludes")
	}
	yes := true
	f.declare("@zz-scope-name/zz-owner-name", "^1.0.0", "prod", "1.0.0")
	for i := range 60 {
		name := fmt.Sprintf("@zz-scope-name/zz-vendored-name-%03d", i)
		location := loc("@zz-scope-name/zz-owner-name/node_modules/" + name)
		c := f.affected(location, name, "1.0.0", "prod", "critical", controllers...)
		c.Bundled, c.BundleOwner = &yes, loc("@zz-scope-name/zz-owner-name")
		f.remain(location, "bundle_unverified")
	}
	return f
}

// TestEveryRecordWithinCap fails on any record over the cap, every kind. The long-name
// fixture with nine residual reasons (eight entries and other, 20 long packages each), the same
// with two reasons, and nine short-name reasons of 25 copies each all build, fit, balance, and
// render the same digest.md from stored records as from a fresh build.
func TestEveryRecordWithinCap(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   Input
	}{
		{"nine long-name reasons", longCapFixture(t, 9).input()},
		{"two long-name reasons", longCapFixture(t, 2).input()},
		{"nine short-name reasons", shortReasonsFixture(t).input()},
		{"monorepo long paths", monorepoFixture(t).input()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := built(t, tc.in)
			largest := map[string]int{}
			for _, r := range res.Records {
				line, err := EncodeRecord(r)
				if err != nil {
					t.Fatal(err)
				}
				largest[r.Kind] = max(largest[r.Kind], len(line))
				if len(line) > RecordLimit {
					t.Errorf("%s %s is %d bytes", r.Kind, r.ID, len(line))
				}
				for _, cause := range r.Residual {
					if cause.Copies == 0 || cause.WorstBand == "" || cause.Route.Class == "" {
						t.Errorf("entry lost its fields: %+v", cause)
					}
				}
				if r.Leaves != nil && r.Kind == KindDependency {
					inLines := 0
					for _, cause := range r.Residual {
						inLines += cause.Copies
					}
					grouped := 0
					for _, other := range res.Records {
						if other.Kind == KindResidual && slices.Contains(r.Leaves.Groups, other.ID) {
							grouped += other.Affected.Copies
						}
					}
					if len(r.Leaves.Groups) <= capGroups && r.Leaves.GroupsMore == 0 && inLines+grouped < r.Leaves.Copies {
						t.Errorf("%s: leaves %d, Left open lines %d + groups %d", r.ID, r.Leaves.Copies, inLines, grouped)
					}
				}
			}
			fresh, _ := Render(res.Header, res.Records)
			data, err := Encode(res.Records)
			if err != nil {
				t.Fatal(err)
			}
			stored, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _ := Render(res.Header, stored)
			if string(fresh) != string(again) {
				t.Fatal("digest.md differs when rendered from stored records")
			}
			for _, r := range res.Records {
				if r.Kind == KindDependency && r.Name == "@zz-scope-name/zz-host-name" {
					t.Logf("host: %d residual entries; largest by kind %v", len(r.Residual), largest)
				}
			}
		})
	}
}

// shortReasonsFixture is a dependency with nine left reasons of 25 copies each, short names.
func shortReasonsFixture(t *testing.T) *fixture {
	f := newFixture(t)
	f.declare("zz-h", "^1.0.0", "prod", "1.0.0")
	f.rec("rec-h", "zz-h", "unknown")
	for reason := range 9 {
		for i := range 25 {
			name := fmt.Sprintf("zz-%d-%02d", reason, i)
			location := loc("zz-h/node_modules/" + name)
			f.affected(location, name, "1.0.0", "prod", "high", "zz-h")
			f.remain(location, fmt.Sprintf("reason_%d", reason),
				facts.RecommendationStep{Action: "replace", Package: name, Location: location, Reason: fmt.Sprintf("reason_%d", reason)})
		}
	}
	return f
}

func TestFitRecord(t *testing.T) {
	long := func(n int, prefix string) []PackageCount {
		var out []PackageCount
		for i := range n {
			out = append(out, PackageCount{Name: fmt.Sprintf("@zz-scope-name/%s-%03d", prefix, i), Version: "1.0.0", Copies: 1})
		}
		return out
	}
	r := rowRecord(1, KindDependency, ClassNone, nil)
	for i := range 4 {
		r.Residual = append(r.Residual, ResidualCause{ID: fmt.Sprintf("%s#reason_%d", r.ID, i), Reason: fmt.Sprintf("reason_%d", i), Copies: 20,
			WorstBand: "high", Packages: long(20, fmt.Sprintf("zz-package-name-%d", i)), Route: Route{Class: ClassNone}})
	}
	if recordFits(r) || !fitRecord(&r) || !recordFits(r) {
		t.Fatal("dependency record did not fit")
	}
	listed := []int{}
	for _, cause := range r.Residual {
		listed = append(listed, len(cause.Packages))
		if len(cause.Packages)+cause.PackagesMore != 20 || cause.Copies != 20 {
			t.Errorf("entry %s: %d listed + %d more", cause.ID, len(cause.Packages), cause.PackagesMore)
		}
	}
	// The entry listing the most loses one at a time, the later entry on a tie, so the
	// counts differ by at most one and never favour a later entry.
	for i := 1; i < len(listed); i++ {
		if listed[i] > listed[i-1] || listed[0]-listed[len(listed)-1] > 1 {
			t.Fatalf("packages listed %v", listed)
		}
	}
	g := groupRecord("res:.:vendored:@zz-scope-name/zz-owner-name", ClassNone, "high")
	g.Group.Packages = long(20, "zz-vendored-name-with-a-much-longer-name")
	for i := range 20 {
		g.Group.Controllers = append(g.Group.Controllers, fmt.Sprintf("dep:package.json:@zz-scope-name/zz-controller-name-with-a-long-tail-%03d", i))
	}
	g.Group.Refs = make([]string, 20)
	for i := range g.Group.Refs {
		g.Group.Refs[i] = fmt.Sprintf("c-%010d", i)
	}
	if !fitRecord(&g) || !recordFits(g) || g.Group.PackagesMore == 0 {
		t.Fatalf("group did not fit by packages: %d listed +%d", len(g.Group.Packages), g.Group.PackagesMore)
	}
	g.Group.Packages, g.Group.PackagesMore = nil, 20
	for i := range 40 {
		g.Group.Controllers = append(g.Group.Controllers, fmt.Sprintf("dep:package.json:@zz-scope-name/zz-more-controllers-%03d", i))
	}
	if !fitRecord(&g) || !recordFits(g) || g.Group.ControllersMore == 0 {
		t.Fatal("group did not fit by controllers")
	}
	big := rowRecord(2, KindDependency, ClassNone, func(r *Record) { r.Notes = make([]string, 3000) })
	if fitRecord(&big) {
		t.Fatal("a record that cannot be cut reported that it fits")
	}
}
