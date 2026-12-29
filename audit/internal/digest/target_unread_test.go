package digest

import (
	"reflect"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

// registryCase is a project of one registry, with the words that the registry uses.
type registryCase struct {
	ecosystem, runtime, current, line string
	name, key                         string // the package, and the key of its saved facts
	selector                          string // the name of the runtime in the registry
	enough, newer                     string // a need that today's runtime meets, and one that only the line meets
	match                             func(version, requirement string) (bool, bool)
}

var registryCases = []registryCase{
	{"npm", "node", "22.0.0", "24.x", "zz-kind", "zz-kind", "node", ">=20", ">=24", npm.MatchRange},
	{"pnpm", "node", "22.0.0", "24.x", "@zz/kind", "@zz/kind", "node", ">=20", ">=24", npm.MatchRange},
	{"yarn", "node", "22.0.0", "24.x", "zz-kind", "zz-kind", "node", ">=20", ">=24", npm.MatchRange},
	{"python", "python", "3.11.4", "3.13.x", "zz-kind", "python/pypi.org/zz-kind", "python_full_version", ">=3.9", ">=3.12", model.MatchPythonSpecifier},
	{"php", "php", "8.1.0", "8.4.x", "zz/kind", "composer/repo.packagist.org/zz/kind", "php", ">=7.2", "^8.3", model.MatchComposerConstraint},
}

// on puts the made-up project on the registry.
func (r registryCase) on(f *fixture) Input {
	f.project.Ecosystem, f.copies.Ecosystem, f.cand.Ecosystem = r.ecosystem, r.ecosystem, r.ecosystem
	f.runtime(r.current, r.line)
	f.cand.Runtime.Runtime = r.runtime
	in := f.input()
	in.Findings.Remediation.Projects[0].Ecosystem = r.ecosystem
	in.Projects[0].Policy.Match = r.match
	return in
}

// A release that asks for nothing and one that was not read are two answers. Only the first is enough.
func TestTargetSaysWhetherItsNeedWasRead(t *testing.T) {
	const target = "1.3.0"
	saved := func(engines map[string]string) *ReleaseFacts { return &ReleaseFacts{Engines: engines} }
	for _, r := range registryCases {
		need := func(value string) map[string]string { return map[string]string{r.selector: value} }
		evidence := func(engines map[string]string) *facts.RecommendationRelease {
			return &facts.RecommendationRelease{Package: r.name, Version: target, Engines: engines}
		}
		for _, tc := range []struct {
			name     string
			evidence *facts.RecommendationRelease
			saved    *ReleaseFacts
			want     string
			requires string
		}{
			{"evidence, enough", evidence(need(r.enough)), nil, runtimeMet, r.enough},
			{"evidence, newer", evidence(need(r.newer)), nil, runtimeNeeds, r.newer},
			{"evidence goes first", evidence(need(r.newer)), saved(need(r.enough)), runtimeNeeds, r.newer},
			{"evidence asks for nothing", evidence(nil), nil, runtimeMet, ""},
			{"evidence and saved inputs ask for nothing", evidence(nil), saved(map[string]string{}), runtimeMet, ""},
			{"evidence without a need that was not read", evidence(nil), saved(nil), runtimeUnknown, ""},
			{"saved, enough", nil, saved(need(r.enough)), runtimeMet, r.enough},
			{"saved, newer", nil, saved(need(r.newer)), runtimeNeeds, r.newer},
			{"saved, asks for nothing", nil, saved(map[string]string{}), runtimeMet, ""},
			{"saved, not read", nil, saved(nil), runtimeUnknown, ""},
			{"nothing saved", nil, nil, runtimeUnknown, ""},
		} {
			t.Run(r.ecosystem+"/"+tc.name, func(t *testing.T) {
				f := newFixture(t)
				f.declare(r.name, "^1.0.0", "prod", "1.0.0")
				f.affected(loc(r.name), r.name, "1.0.0", "prod", "high", r.name)
				rec := f.rec("rec-1", r.name, "candidate-found", loc(r.name))
				if tc.evidence != nil {
					rec.ReleaseEvidence = []facts.RecommendationRelease{*tc.evidence}
				}
				f.action("direct-upgrade", r.name, loc(r.name), "1.0.0", target, "minor", "rec-1")
				f.cover(loc(r.name))
				if tc.saved != nil {
					f.packages[r.key] = PackageFacts{Releases: map[string]ReleaseFacts{target: *tc.saved}}
				}
				row := byID(built(t, r.on(f)).Records)["dep:"+f.root(r.name).Manifest+":"+r.name]
				if row.Target == nil || row.Target.RuntimeStatus != tc.want || row.Target.Runtime[r.runtime] != tc.requires {
					t.Errorf("target %+v, want %s and %q", row.Target, tc.want, tc.requires)
				}
				if waits := reflect.DeepEqual(row.Action.Requires, []string{"rt:.:" + r.runtime}); waits != (tc.want == runtimeNeeds) {
					t.Errorf("the row waits for %v", row.Action.Requires)
				}
			})
		}
	}
}

// A project without a stated runtime, or without one that Audit knows, has the same two answers.
func TestUnreadNeedWithoutARuntime(t *testing.T) {
	for _, runtime := range []bool{true, false} {
		for want, engines := range map[string]map[string]string{runtimeMet: {}, runtimeUnknown: nil} {
			f := newFixture(t)
			f.declare("zz-kind", "^1.0.0", "prod", "1.0.0")
			f.affected(loc("zz-kind"), "zz-kind", "1.0.0", "prod", "high", "zz-kind")
			if runtime {
				f.runtime("", "24.x")
			}
			f.rec("rec-1", "zz-kind", "candidate-found", loc("zz-kind"))
			f.action("direct-upgrade", "zz-kind", loc("zz-kind"), "1.0.0", "1.3.0", "minor", "rec-1")
			f.cover(loc("zz-kind"))
			f.packages["zz-kind"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.3.0": {Engines: engines}}}
			if got := byID(built(t, f.input()).Records)["dep:package.json:zz-kind"].Target.RuntimeStatus; got != want {
				t.Errorf("runtime %t, need %#v: %s, want %s", runtime, engines, got, want)
			}
		}
	}
}

// The releases of a forced or refreshed package are read by the same key.
func TestPackageRowReadsItsRegistry(t *testing.T) {
	for _, r := range registryCases {
		f := newFixture(t)
		f.declare("zz-host", "^1.0.0", "prod", "1.0.0")
		location := loc("zz-host/node_modules/" + r.name)
		f.affected(location, r.name, "1.0.0", "prod", "high", "zz-host")
		f.action("child-refresh", r.name, location, "1.0.0", "1.1.0", "minor", "rec-1")
		f.rec("rec-1", "zz-host", "candidate-found", location)
		f.cover(location)
		f.packages[r.key] = PackageFacts{Releases: map[string]ReleaseFacts{"1.1.0": {Engines: map[string]string{r.selector: r.newer}}}}
		want := []PackageRelease{{"1.1.0", map[string]string{r.runtime: r.newer}, runtimeNeeds}}
		row, found := byID(built(t, r.on(f)).Records)["pkg:.:refresh:"+r.name]
		if !found || !reflect.DeepEqual(row.Package.Releases, want) {
			t.Errorf("%s: %+v, want %+v", r.ecosystem, row.Package, want)
		}
	}
}
