package cli

import (
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// No target is a release that a publisher's advisory covers: not the fix of the record, not an
// evaluated candidate and not the plan.
func TestPublisherTargets(t *testing.T) {
	parallel(t)
	next := func(placeholder string) []byte {
		return []byte(`[{"ghsa_id":"GHSA-rq6j-fh97-5944","severity":"high","state":"published","html_url":"https://github.com/npm/next/security/advisories/GHSA-rq6j-fh97-5944",
			"vulnerabilities":[{"package":{"ecosystem":"npm","name":"next"},"vulnerable_version_range":">= 15.0.0, <= 15.5.29","patched_versions":"15.5.31"}]}` + placeholder + `]`)
	}
	for _, tc := range []struct {
		name, kind, pkg, repository, version string
		tool                                 [4]string
		releases                             []string
		advisories                           []byte
		want                                 string
	}{
		{name: "publisher only", kind: "npm", pkg: "undici", version: "8.12.4", releases: []string{"8.12.4", "8.13.0", "8.14.1"}, want: "8.14.1"},
		// The tool's own fix is a release that only the publisher calls affected.
		{name: "tool's fix covered", kind: "npm", pkg: "undici", version: "7.0.0", tool: [4]string{"undici", "GHSA-aaaa-bbbb-cccc", "<7.30.0", "low"},
			releases: []string{"7.0.0", "7.30.0", "7.30.1", "7.30.4"}, want: "7.30.4"},
		{name: "past the undecided gap", kind: "npm", pkg: "marked", version: "4.0.8", releases: []string{"4.0.8", "4.0.9", "4.0.10"}, want: "4.0.10"},
		{name: "real fix", kind: "npm", pkg: "next", version: "15.3.0", releases: []string{"15.3.0", "15.5.30", "15.5.31"}, advisories: next(""), want: "15.5.31"},
		{name: "placeholder", kind: "npm", pkg: "next", version: "15.3.0", releases: []string{"15.3.0", "15.5.30", "15.5.31"}, advisories: next(`,
			{"ghsa_id":"GHSA-4jqv-mc3x-m676","severity":"medium","state":"published","html_url":"https://github.com/npm/next/security/advisories/GHSA-4jqv-mc3x-m676",
			"vulnerabilities":[{"package":{"ecosystem":"npm","name":"next"},"vulnerable_version_range":">= 15.0.0","patched_versions":"15.5.?"}]}`)},
		{name: "python", kind: "python", pkg: "urllib3", version: "2.7.0", releases: []string{"2.7.0", "2.8.0", "2.8.1"}, want: "2.8.1"},
		{name: "php", kind: "composer", pkg: "egulias/email-validator", repository: "egulias/EmailValidator", version: "4.0.3",
			releases: []string{"4.0.3", "4.0.4", "4.0.5"}, want: "4.0.5"},
	} {
		for _, extra := range [][]string{nil, {"--remediation-facts", "--min-release-age=0"}} {
			target := filepath.Join(t.TempDir(), "target")
			switch tc.kind {
			case "npm":
				npmProject(t, target, tc.pkg, tc.version, "")
				if tc.tool[0] != "" {
					put(t, filepath.Join(target, "audit.json"), []byte(npmReport(tc.tool)))
				}
			case "python":
				uvProject(t, target, tc.pkg, tc.version)
			case "composer":
				composerProject(t, target, tc.pkg, tc.version, tc.repository)
			}
			p := recordedPublishers(t)
			p.releases = map[string][]string{tc.pkg: tc.releases}
			if tc.advisories != nil {
				p.advisories["npm/"+tc.pkg] = tc.advisories
			}
			env := p.env()
			out, got := ingestPublishers(t, env, target, [][2]string{{tc.kind, "."}}, extra...)
			if got.code != 0 {
				t.Fatalf("%s: exit %d\n%s", tc.name, got.code, got.stderr)
			}
			if fix := oneRecord(t, bundleFindings(t, out).Projects[0], tc.pkg, tc.version).Fix; fix.Target != tc.want {
				t.Errorf("%s %v: fix %+v", tc.name, extra, fix)
			}
			if extra == nil {
				continue
			}
			entry, plan := readRecommendationCompanion(t, out).Candidates[0], ""
			if entry.Plan != nil {
				for _, a := range entry.Plan.Actions {
					if a.Package == tc.pkg {
						plan += a.Target
					}
				}
			}
			if plan != tc.want {
				t.Errorf("%s: plan %q, %+v", tc.name, plan, entry.Plan)
			}
			for _, a := range entry.Assessments {
				for _, r := range a.Results {
					if r.Target != "" && r.Target != tc.want {
						t.Errorf("%s: candidate %+v", tc.name, r)
					}
				}
			}
			// The saved check gives the same targets without a network.
			expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(t.TempDir(), "replay"))
		}
	}
}

// Each Python input takes the publishers' records of the packages it installs, not the project's.
func TestPublisherRecordsOfPass(t *testing.T) {
	record := func(version, source string) model.Library {
		return model.Library{Name: "p", Version: version, Advisories: []model.Advisory{{IDs: []string{source}, Source: source}}}
	}
	enriched := []model.Library{record("1.0", "publisher"), record("2.0", "publisher"), record("1.0", "osv-scanner")}
	got := pythonCandidateLibraries([]model.Library{record("1.0", "osv-scanner")}, enriched, map[string]facts.Node{"a": {Name: "p", Version: "1.0.0"}})
	if len(got) != 1 || len(got[0].Advisories) != 2 {
		t.Errorf("%+v", got)
	}
	if got = pythonCandidateLibraries(nil, enriched, map[string]facts.Node{"b": {Name: "p", Version: "2.0"}}); len(got) != 1 || got[0].Version != "2.0" {
		t.Errorf("%+v", got)
	}
}
