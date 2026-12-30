package cli

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
)

// An old advisory whose text leaves the installed version and every later one undecided does not take
// away the fix that the other advisories name.
func TestFixBesideADoubtWithoutAnEnd(t *testing.T) {
	stated := func(id, affected, patched string) publisher.Stated {
		line, named := publisher.Match("python", "p", []model.PublisherEntry{{Ecosystem: "pip", Package: "p", Range: affected, Patched: patched}})
		if !named {
			t.Fatal(id)
		}
		return publisher.Stated{Advisory: publisher.Advisory{ID: id}, Line: line}
	}
	recent, old := stated("G-new", ">=2.0, <2.14.2", "2.14.2"), stated("G-old", "all", "v1.8.2, v1.7.4")
	for version, want := range map[string]string{
		"2.10.4": "2.14.2, left ",
		"1.5.0":  ", left G-new G-old", // here 1.8.2 ends the doubt, so it counts
	} {
		l := model.Library{Name: "p", Version: version, Advisories: []model.Advisory{{IDs: []string{"G-new"}, Source: model.SourcePublisher}},
			Fix: model.Fix{Unresolved: []string{}}}
		got, _ := foldFix(l, []publisher.Stated{recent, old}, nil, versionPolicy("python"))
		if text := got.Target + ", left " + strings.Join(got.Unresolved, " "); text != want {
			t.Errorf("%s: %q, want %q", version, text, want)
		}
	}
}
