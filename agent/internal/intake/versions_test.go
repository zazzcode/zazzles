package intake

import (
	"slices"
	"testing"
)

func TestLockVersionsRetainNestedCopies(t *testing.T) {
	for _, tc := range []struct{ manager, lock string }{
		{"npm", `{"packages":{"":{"name":"project","version":"9"},"node_modules/@scope/p":{"version":"2"},"node_modules/y/node_modules/@scope/p":{"version":"1"},"node_modules/z":{"name":"@scope/p","version":"1"}}}`},
		{"pnpm", "packages:\n  '@scope/p@2': {}\n  '@scope/p@1': {}\n"},
	} {
		v, err := lockVersions(tc.manager, []byte(tc.lock))
		if err != nil || len(v) != 1 || !slices.Equal(v["@scope/p"], []string{"1", "2"}) {
			t.Fatal(v, err)
		}
	}
}
