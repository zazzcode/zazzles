package digest

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// These tests hold each condition of the pnpm rule in place on small graphs built by hand. They
// do not show that a printed command is right: TestPNPMCommandsIntegration in audit/cli does
// that with the real pnpm.

// pnpmPlanFixture is a pnpm project whose plan bumps zz-a, a copy the root manifest alone
// declares, to 1.0.1.
func pnpmPlanFixture(t *testing.T) *fixture {
	f := newFixture(t)
	f.project.Tool = model.Tool{Name: "pnpm", Version: "11.25.0"}
	f.declare("zz-a", "1.0.0", "prod", "1.0.0")
	f.affected(loc("zz-a"), "zz-a", "1.0.0", "prod", "high", "zz-a")
	f.rec("rec-a", "zz-a", "candidate-found", loc("zz-a"))
	f.action("direct-upgrade", "zz-a", loc("zz-a"), "1.0.0", "1.0.1", "patch", "rec-a")
	f.cover(loc("zz-a"))
	f.packages["zz-a"] = PackageFacts{Complete: true, Releases: map[string]ReleaseFacts{"1.0.1": known(nil, nil)}}
	day := 1440
	f.project.ReleaseAgePolicy = &model.ReleaseAgePolicy{Declared: model.ReleaseAgeValue{Minutes: &day, Source: "pnpm-11-default"}}
	return f
}

// withRow adds a second declared dependency, zz-host, that the plan bumps to 1.0.1.
func withRow(f *fixture) {
	f.declare("zz-host", "1.0.0", "prod", "1.0.0")
	f.affected(loc("zz-host"), "zz-host", "1.0.0", "prod", "high", "zz-host")
	f.rec("rec-host", "zz-host", "candidate-found", loc("zz-host"))
	f.action("direct-upgrade", "zz-host", loc("zz-host"), "1.0.0", "1.0.1", "patch", "rec-host")
	f.cover(loc("zz-host"))
}

func known(dependencies, peers map[string]string) ReleaseFacts {
	return ReleaseFacts{Dependencies: dependencies, PeerDependencies: peers, RequirementsKnown: true}
}

// old is a release published long before the fixture's assessment.
func old(dependencies map[string]string) ReleaseFacts {
	r := known(dependencies, nil)
	r.Published = "2020-01-01T00:00:00Z"
	return r
}

func TestPNPMRule(t *testing.T) {
	plain := func() *PNPMFacts { return &PNPMFacts{} }
	command := []string{"pnpm add --ignore-scripts zz-a@1.0.1"}
	for _, tc := range []struct {
		name  string
		facts func() *PNPMFacts
		setup func(*fixture)
		want  []string
	}{
		{"plain project, one holder", plain, nil, command},
		// Condition 1.
		{"nothing captured", func() *PNPMFacts { return nil }, nil, nil},
		{"configuration the check does not cover", func() *PNPMFacts { return &PNPMFacts{Unproven: []string{"workspace_setting"}} }, nil, nil},
		{"overrides not read", func() *PNPMFacts { return &PNPMFacts{OverridesUnknown: true} }, nil, nil},
		{"an edge that is not resolved", plain, func(f *fixture) {
			f.graph.Edges = append(f.graph.Edges, facts.Edge{Manifest: "package.json", Name: "zz-local", Kind: "prod", Reason: "unsupported_resolution"})
		}, nil},
		// Condition 2.
		{"a range pnpm add does not write", plain, func(f *fixture) {
			f.graph.Edges[0].Range = ">=1.0.0 <1.0.1"
			f.recs[0].Controller.Range = ">=1.0.0 <1.0.1"
			f.copies.Copies[0].Paths[0].Range = ">=1.0.0 <1.0.1"
		}, nil},
		// Condition 3.
		{"an override names the package", func() *PNPMFacts { return &PNPMFacts{Overrides: map[string]string{"zz-a": "1.0.0"}} }, nil, nil},
		{"another kind of override names the package", func() *PNPMFacts { return &PNPMFacts{OpaqueOverrides: []string{"zz-a"}} }, nil, nil},
		{"the name is declared in two sections", func() *PNPMFacts { return &PNPMFacts{Repeated: map[string][]string{"": {"zz-a"}}} }, nil, nil},
		{"another copy of the name is locked", plain, func(f *fixture) {
			f.declare("zz-user", "1.0.0", "prod", "1.0.0")
			f.node(loc("zz-user"), loc("zz-user/node_modules/zz-a"), "zz-a", "1.1.0", "^1.1.0")
		}, nil},
		{"another package depends on the copy", plain, func(f *fixture) {
			f.declare("zz-user", "1.0.0", "prod", "1.0.0")
			f.graph.Edges = append(f.graph.Edges, facts.Edge{From: loc("zz-user"), To: loc("zz-a"), Name: "zz-a", Range: "^1.0.0", Kind: "prod"})
		}, nil},
		{"a peer whose owner only the edited manifest reaches", plain, func(f *fixture) {
			f.declare("zz-plugin", "1.0.0", "prod", "1.0.0")
			f.graph.Edges = append(f.graph.Edges, facts.Edge{From: loc("zz-plugin"), To: loc("zz-a"), Name: "zz-a", Range: "^1.0.0", Kind: "peer"})
		}, command},
		{"a peer whose owner another manifest reaches", plain, func(f *fixture) {
			f.declareIn("packages/two/package.json", "zz-plugin", "1.0.0", "prod", "1.0.0", loc("zz-plugin"))
			f.graph.Edges = append(f.graph.Edges, facts.Edge{From: loc("zz-plugin"), To: loc("zz-a"), Name: "zz-a", Range: "^1.0.0", Kind: "peer"})
		}, nil},
		// Condition 4, the row's own target.
		{"the target is not known", plain, func(f *fixture) { delete(f.packages, "zz-a") }, nil},
		{"the target requires a locked package", plain, func(f *fixture) {
			f.declare("zz-kept", "^1.0.0", "prod", "1.0.0")
			f.packages["zz-a"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(map[string]string{"zz-kept": "^1.0.0"}, nil)}}
		}, command},
		{"the target installs a package fresh that depends on the old copy", plain, func(f *fixture) {
			f.packages["zz-a"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(map[string]string{"zz-new": "^1.0.0"}, nil)}}
			f.packages["zz-new"] = PackageFacts{Complete: true, Releases: map[string]ReleaseFacts{"1.0.0": old(map[string]string{"zz-a": "^1.0.0"})}}
		}, nil},
		// Condition 5.
		{"the target installs an old enough package fresh", plain, func(f *fixture) {
			f.packages["zz-a"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(map[string]string{"zz-new": "^1.0.0"}, nil)}}
			f.packages["zz-new"] = PackageFacts{Complete: true, Releases: map[string]ReleaseFacts{"1.0.0": old(nil)}}
		}, command},
		{"the target installs a package fresh that is too young", plain, func(f *fixture) {
			f.packages["zz-a"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(map[string]string{"zz-new": "^1.0.0"}, nil)}}
			young := old(nil)
			young.Published = "2026-12-07T23:00:00Z"
			f.packages["zz-new"] = PackageFacts{Complete: true, Releases: map[string]ReleaseFacts{"1.0.0": young}}
		}, nil},
		{"the target installs a package fresh without a publish time", plain, func(f *fixture) {
			f.packages["zz-a"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(map[string]string{"zz-new": "^1.0.0"}, nil)}}
			f.packages["zz-new"] = PackageFacts{Complete: true, Releases: map[string]ReleaseFacts{"1.0.0": known(nil, nil)}}
		}, nil},
		{"the target installs a newer release of a package locked for something else", plain, func(f *fixture) {
			f.declare("zz-kept", "1.0.0", "prod", "1.0.0")
			f.packages["zz-a"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(map[string]string{"zz-kept": "1.0.1"}, nil)}}
			f.packages["zz-kept"] = PackageFacts{Complete: true, Releases: map[string]ReleaseFacts{"1.0.1": old(nil)}}
		}, nil},
		{"an override replaces the range of what the target requires", func() *PNPMFacts { return &PNPMFacts{Overrides: map[string]string{"zz-new": "2.0.0"}} }, func(f *fixture) {
			f.packages["zz-a"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(map[string]string{"zz-new": "^1.0.0"}, nil)}}
			f.packages["zz-new"] = PackageFacts{Complete: true, Releases: map[string]ReleaseFacts{"1.0.0": old(nil), "2.0.0": old(map[string]string{"zz-a": "1.0.0"})}}
		}, nil},
		{"the target installs a package fresh that a locked package has as a missing optional peer",
			func() *PNPMFacts { return &PNPMFacts{MissingPeers: []string{"zz-new"}} }, func(f *fixture) {
				f.packages["zz-a"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(map[string]string{"zz-new": "^1.0.0"}, nil)}}
				f.packages["zz-new"] = PackageFacts{Complete: true, Releases: map[string]ReleaseFacts{"1.0.0": old(nil)}}
			}, nil},
		{"the workspace file lists member patterns", func() *PNPMFacts { return &PNPMFacts{WorkspaceRoot: true} }, nil,
			[]string{"pnpm add --ignore-scripts -w zz-a@1.0.1"}},
		// Condition 4, the other rows.
		{"another row's release requires nothing", plain, func(f *fixture) {
			withRow(f)
			f.packages["zz-host"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(nil, nil)}}
		}, command},
		{"another row's release is not known", plain, withRow, nil},
		{"another row's release depends on the package", plain, func(f *fixture) {
			withRow(f)
			f.packages["zz-host"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(map[string]string{"zz-a": "^1.0.0"}, nil)}}
		}, nil},
		{"another row's release has the package as a peer, in the edited manifest", plain, func(f *fixture) {
			withRow(f)
			f.packages["zz-host"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(nil, map[string]string{"zz-a": "^1.0.0"})}}
		}, command},
		{"another row's release would install a package fresh that depends on the package", plain, func(f *fixture) {
			withRow(f)
			f.packages["zz-host"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(map[string]string{"zz-new": "^1.0.0"}, nil)}}
			f.packages["zz-new"] = PackageFacts{Complete: true, Releases: map[string]ReleaseFacts{"1.0.0": old(map[string]string{"zz-a": "^1.0.0"})}}
		}, nil},
		{"another row's release would install a package fresh from an incomplete release list", plain, func(f *fixture) {
			withRow(f)
			f.packages["zz-host"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(map[string]string{"zz-new": "^1.0.0"}, nil)}}
			f.packages["zz-new"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.0": known(nil, nil)}}
		}, nil},
		{"another row's release requires a package a locked copy satisfies", plain, func(f *fixture) {
			withRow(f)
			f.node(loc("zz-host"), loc("zz-kept"), "zz-kept", "1.0.0", "^1.0.0")
			f.packages["zz-host"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.0.1": known(map[string]string{"zz-kept": "^1.0.0"}, nil)}}
		}, command},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := pnpmPlanFixture(t)
			if tc.setup != nil {
				tc.setup(f)
			}
			in := f.input()
			in.Projects[0].PNPM = tc.facts()
			rec := byID(built(t, in).Records)["dep:package.json:zz-a"]
			if rec.Action == nil || rec.Action.Target != "1.0.1" {
				t.Fatalf("no bump of zz-a: %+v", rec.Action)
			}
			reason := ""
			if tc.want == nil {
				reason = commandUnverified
			}
			if !slices.Equal(rec.Action.Commands, tc.want) || rec.Action.CommandReason != reason {
				t.Errorf("commands %q %q, want %q %q", rec.Action.Commands, rec.Action.CommandReason, tc.want, reason)
			}
		})
	}
}
