package pythonset

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// What the source archive of a release states counts like the needs of a wheel. The set still names the release,
// because pip has to build it. A pin does not move to such a release.
func TestNeedsOfASourceArchive(t *testing.T) {
	source := func(needs ...string) model.PythonRelease {
		return with(release(needs...), func(r *model.PythonRelease) { r.Wheels = nil })
	}
	silent := model.PythonRelease{Reason: model.PinNoWheel, Source: model.PinSourceUnclear}
	a, b := Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}
	for _, tc := range []struct {
		name  string
		index index
		want  string
	}{
		{"it accepts the fix", index{"a@2": release(), "b@1": source("a>=1")}, "found; a 2; not checked b source_needs"},
		{"it refuses the fix", index{"a@1": release(), "a@2": release(), "b@1": source("a==1")}, "none no_fix_fits; without a [b 1 ==1]"},
		{"a later one accepts it", index{"a@2": release(), "b@1": source("a==1"), "b@2": release("a>=2")}, "found; a 2; b 2 [b 1 a ==1]"},
		{"a later one has no wheel", index{"a@1": release(), "a@2": release(), "b@1": source("a==1"), "b@2": source()}, "none no_fix_fits; without a [b 1 ==1]"},
		{"the fix has no wheel", index{"a@1": release(), "a@2": source(), "b@1": release()}, "none no_fix_fits; without a [a 2 no_wheel]"},
		{"it states nothing", index{"a@2": release(), "b@1": silent}, "found; a 2; not checked b no_wheel"},
	} {
		set := Find(on("3.12", a, b), tc.index, Share)
		if got := short(set); got != tc.want {
			t.Errorf("%s: %s", tc.name, got)
		}
		for _, n := range set.NotChecked {
			if strings.HasSuffix(tc.want, "no_wheel") != (n.Source == model.PinSourceUnclear) {
				t.Errorf("%s: %+v", tc.name, n)
			}
		}
	}
}
