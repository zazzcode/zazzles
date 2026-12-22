package evidence

import (
	"slices"
	"testing"
)

// TestReadDeclaredOverrideNames: the packages a pnpm lockfile's override keys force, whatever
// form the key has.
func TestReadDeclaredOverrideNames(t *testing.T) {
	d := readDeclared("pnpm", []byte("lockfileVersion: '9.0'\noverrides:\n  zz-a@>=1.0.0 <1.6.0: '>=1.6.0'\n  '@zz-scope/b@<2': 2.0.0\n  zz-p@>1>zz-c: 1.0.0\n  zz-d: 1.0.0\n"))
	slices.Sort(d.overrides)
	if want := []string{"@zz-scope/b", "zz-a", "zz-c", "zz-d"}; !slices.Equal(d.overrides, want) {
		t.Errorf("overrides %q, want %q", d.overrides, want)
	}
}
