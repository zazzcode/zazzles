package freshness

import (
	"reflect"
	"testing"
	"time"
)

func readRelease(t *testing.T, fields string) CandidateRelease {
	t.Helper()
	data := `{"packages":{"acme/framework":[{"name":"acme/framework","version":"1.0.0"` + fields + `}]}}`
	pkg := readPackagist([]byte(data), "acme/framework", time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC))
	return pkg.Releases["1.0.0"]
}

// Packagist conflict constraints and sorted provide and replace names are recorded on the release.
func TestPackagistRelationsRecorded(t *testing.T) {
	release := readRelease(t, `,"conflict":{"acme/other":"<2.0"},"provide":{"psr/log-implementation":"1.0","acme/b":"1.0","acme/a":"1.0"},"replace":{"acme/old":"self.version"}`)
	if !reflect.DeepEqual(release.Conflicts, map[string]string{"acme/other": "<2.0"}) ||
		!reflect.DeepEqual(release.Provides, []string{"acme/a", "acme/b", "psr/log-implementation"}) ||
		!reflect.DeepEqual(release.Replaces, []string{"acme/old"}) || release.DependencyReason != "" {
		t.Fatalf("relations not recorded: %+v", release)
	}
	if !validRegistryRelease("composer", "1.0.0", release) {
		t.Fatalf("recorded relations rejected: %+v", release)
	}
}

// A platform conflict or a non-string constraint clears the relations and marks the dependencies unknown.
func TestPackagistUnrepresentableRelations(t *testing.T) {
	for name, fields := range map[string]string{
		"platform conflict": `,"conflict":{"ext-foo":"*","acme/other":"<2.0"}`,
		"non-string value":  `,"provide":{"acme/a":["1.0"]},"conflict":{"acme/other":"<2.0"}`,
	} {
		t.Run(name, func(t *testing.T) {
			release := readRelease(t, fields)
			if release.DependencyReason != "virtual_or_conflicting_dependency" || release.Conflicts != nil ||
				release.Provides != nil || release.Replaces != nil {
				t.Fatalf("unrepresentable relation kept: %+v", release)
			}
		})
	}
}

// Replay validation accepts sorted Composer relations and rejects unsorted names or other ecosystems.
func TestValidRegistryReleaseRelations(t *testing.T) {
	base := CandidateRelease{Dependencies: map[string]string{}, Engines: map[string]string{}}
	with := func(edit func(*CandidateRelease)) CandidateRelease {
		release := base
		edit(&release)
		return release
	}
	for name, tc := range map[string]struct {
		ecosystem string
		release   CandidateRelease
		want      bool
	}{
		"composer sorted": {"composer", with(func(r *CandidateRelease) {
			r.Conflicts, r.Provides, r.Replaces = map[string]string{"acme/other": "<2.0"}, []string{"acme/a", "acme/b"}, []string{"acme/x"}
		}), true},
		"composer unsorted provides":  {"composer", with(func(r *CandidateRelease) { r.Provides = []string{"acme/b", "acme/a"} }), false},
		"composer duplicate provides": {"composer", with(func(r *CandidateRelease) { r.Provides = []string{"acme/a", "acme/a"} }), false},
		"composer platform conflict":  {"composer", with(func(r *CandidateRelease) { r.Conflicts = map[string]string{"ext-foo": "*"} }), false},
		"python with conflicts":       {"python", with(func(r *CandidateRelease) { r.Conflicts = map[string]string{"acme/other": "<2.0"} }), false},
	} {
		t.Run(name, func(t *testing.T) {
			version := "1.0.0"
			if got := validRegistryRelease(tc.ecosystem, version, tc.release); got != tc.want {
				t.Fatalf("valid=%v, want %v: %+v", got, tc.want, tc.release)
			}
		})
	}
}
