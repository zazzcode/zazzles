package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// A release that states no requirement and one whose requirement could not be read are two facts, in a
// live run and in its replay.
func TestRequirementThatWasNotReadStaysUnknown(t *testing.T) {
	tarball := func(version string) string { return "https://registry.npmjs.org/zz-pkg/-/zz-pkg-" + version + ".tgz" }
	snapshot := freshness.CandidateSnapshot{Schema: "zazzles.audit.candidate-inputs/v1", Artifacts: map[string]freshness.CandidateArchive{},
		Packages: map[string]freshness.CandidatePackage{"zz-pkg": {Fetched: fixedTime, Complete: true, Releases: map[string]freshness.CandidateRelease{
			"1.0.0": {Tarball: tarball("1.0.0"), OmittedFields: []string{"engines"}},
			"1.1.0": {Tarball: tarball("1.1.0"), Engines: map[string]string{"node": ">=20"}},
			"1.2.0": {Tarball: tarball("1.2.0")},
		}}}}
	data, err := freshness.EncodeCandidateSnapshot(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := freshness.DecodeCandidateSnapshot(data)
	if err != nil {
		t.Fatal(err)
	}
	for name, from := range map[string]freshness.CandidateSnapshot{"live": snapshot, "replay": saved} {
		releases := candidateFacts(from)["zz-pkg"].Releases
		for version, want := range map[string]int{"1.0.0": 0, "1.1.0": 1, "1.2.0": -1} {
			got := releases[version].Engines
			if (got == nil) != (want < 0) || len(got) != max(want, 0) {
				t.Errorf("%s %s: %#v", name, version, got)
			}
		}
	}
}

// How many steps do not say whether today's runtime is enough, in a replay of each full bundle, for
// who has them.
func TestRuntimeOfTheStepsOfSavedBundles(t *testing.T) {
	root := os.Getenv(planBundlesEnv)
	if root == "" {
		t.Skip(planBundlesEnv + " is not set")
	}
	fakeTools(t)
	for name, want := range map[string]map[string]int{
		"capital":           {".": 0, "frontend": 52},
		"juice-shop":        {".": 0, "frontend": 0},
		"vuln-symfony":      {".": 2},
		"DVWA":              {"vulnerabilities/api": 1},
		"vuln-nextjs":       {".": 0},
		"vuln-yarn-berry":   {".": 0},
		"vuln-yarn-classic": {".": 0},
	} {
		t.Run(name, func(t *testing.T) {
			env := replayEnv(t, lifecycleTime)
			out := filepath.Join(t.TempDir(), "out")
			if result := invoke(env, "ingest", "--raw", filepath.Join(root, name, "raw"), "--out", out); result.code > 1 {
				t.Fatalf("replay exited %d: %s", result.code, result.stderr)
			}
			r := savedPlan(t, out)
			if len(r.Projects) != len(want) {
				t.Errorf("%d projects, want %d", len(r.Projects), len(want))
			}
			for _, p := range r.Projects {
				open := 0
				for _, s := range p.Steps {
					if s.Runtime.State == remediationplan.RuntimeNotVerified {
						open++
					}
					if name == "juice-shop" && s.ID == "pkg:frontend:override:vite" && s.Runtime.State != remediationplan.RuntimeNeeded {
						t.Errorf("%s: %+v", s.ID, s.Runtime)
					}
				}
				if open != want[p.Dir] {
					t.Errorf("%s: %d steps are not known, want %d", p.Dir, open, want[p.Dir])
				}
			}
		})
	}
}
