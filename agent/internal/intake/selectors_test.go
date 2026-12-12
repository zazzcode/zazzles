package intake

import (
	"strings"
	"testing"
)

func TestPnpmLockSelectors(t *testing.T) {
	const lock = `lockfileVersion: '9.0'
importers:
  .:
    dependencies:
      root-lib: {specifier: ^1, version: 1.2.3}
  workspace/a:
    devDependencies:
      member-lib: {specifier: ~2, version: 2.0.0}
    optionalDependencies:
      optional-lib: {specifier: 3, version: 3.0.0}
`
	manifests := map[string][]byte{
		".":           []byte(`{"dependencies":{"root-lib":"^1"}}`),
		"workspace/a": []byte(`{"devDependencies":{"member-lib":"~2"},"optionalDependencies":{"optional-lib":"3"}}`),
	}
	for _, tc := range []struct {
		name, from, to, want string
	}{
		{"matched v9 importers", "", "", ""},
		{"absent member dev dependency", "      member-lib: {specifier: ~2, version: 2.0.0}\n", "", "member-lib"},
		{"stale optional selector", "specifier: 3", "specifier: 2", "optional-lib"},
		{"unresolved importer selector", "{specifier: ^1, version: 1.2.3}", "{specifier: ^1}", "root-lib"},
		{"legacy unsupported format", "'9.0'", "'5.4'", "unsupported pnpm lockfile"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var data = lock
			if tc.from != "" {
				data = strings.Replace(data, tc.from, tc.to, 1)
			}
			err := verifyLockedSelectors("pnpm", []byte(data), manifests)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}
