package freshness

import (
	"net/http"
	"testing"
)

// An ecosystem without a registry reader is not looked up in npm's registry or advisories.
func TestUnknownEcosystemIsRefused(t *testing.T) {
	asked := 0
	client := NewCandidateClient(candidateNow, false, stubTransport(func(r *http.Request) (*http.Response, error) {
		asked++
		return registryTransport(r)
	}))
	var seen []string
	client.CheckAdvisories(advisoryTransport(t, func(string) (int, string) { return 200, `{"vulns":[]}` }, &seen))

	t.Run("candidate advisories", func(t *testing.T) {
		found := CandidatePackage{Releases: map[string]CandidateRelease{"1.0.0": {}}}
		if got := client.attachAdvisories(t.Context(), found, "zz-unknown", "minimatch"); got.AdvisoriesChecked || got.Advisories != nil || len(seen) != 0 {
			t.Errorf("advisories of another ecosystem were read: %+v, %v", got, seen)
		}
		for ecosystem, want := range map[string]string{"": "npm", "npm": "npm", "pnpm": "npm", "yarn": "npm", "python": "PyPI", "composer": "Packagist", "zz-unknown": ""} {
			if got := osvEcosystem(ecosystem); got != want {
				t.Errorf("osvEcosystem(%q) = %q, want %q", ecosystem, got, want)
			}
		}
		if got := client.attachAdvisories(t.Context(), found, "npm", "minimatch"); !got.AdvisoriesChecked {
			t.Errorf("npm lost its advisories: %+v", got)
		}
	})
	t.Run("candidate registry", func(t *testing.T) {
		if key := RegistryCandidateKey("zz-unknown", "minimatch"); key != "" || CandidateEcosystem("zz-unknown") {
			t.Errorf("an unknown ecosystem has a registry: %q", key)
		}
		if got := client.RegistryPackage(t.Context(), "zz-unknown", "minimatch", true); got.Reason != "registry_ineligible" {
			t.Errorf("reason %q", got.Reason)
		}
		client.ProjectionPackage(t.Context(), "zz-unknown", "minimatch")
		if asked != 0 || client.Has("", "minimatch") {
			t.Error("the npm registry was asked")
		}
		for _, ecosystem := range []string{"", "npm", "pnpm", "yarn", "python", "composer"} {
			if !CandidateEcosystem(ecosystem) {
				t.Errorf("%q lost its registry", ecosystem)
			}
		}
	})
}
