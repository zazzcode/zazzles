package pythonset

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Files that are not installed together get one set in which each file with a change fits by itself. The order of
// the files decides nothing.
func TestFindApart(t *testing.T) {
	// A file has its pins as "a==1 -> 2" with the fix, or as "a==1!" with an advisory and no fix. "base:" stands before a pin of the file that others include.
	read := func(name, text string) Problem {
		p := on("3.12")
		for n, part := range strings.Split(text, ", ") {
			part, shared := strings.CutPrefix(part, "base:")
			pin := Pin{At: []model.PinLine{{File: name, Line: n + 1}}}
			if shared {
				pin.At[0] = model.PinLine{File: "base"}
			}
			part, pin.Fix, _ = strings.Cut(part, " -> ")
			part, pin.Affected = strings.CutSuffix(part, "!")
			pin.Name, pin.Version, _ = strings.Cut(part, "==")
			p.Pins = append(p.Pins, pin)
		}
		return p
	}
	free := release()
	for name, tc := range map[string]struct {
		one, two string
		index    index
		want     string
	}{
		"a shared pin": {"base:s==1 -> 2, a==1 -> 2", "base:s==1 -> 2, a==2",
			index{"s@2": free, "a@2": free}, "found; fix a 1 2 [one]; fix s 1 2 [base]"},
		"one version in both files": {"s==1 -> 2, a==1", "s==1 -> 2, a==2",
			index{"s@2": free, "a@1": free, "a@2": free}, "found; fix s 1 2 [one two]"},
		"two versions, each with a fix": {"a==1 -> 3", "a==2 -> 4",
			index{"a@3": free, "a@4": free}, "found; fix a 1 3 [one]; fix a 2 4 [two]"},
		// The pins of the second file do not even fit together. Nothing in it has a fix, so nobody asks.
		"a file without a fix": {"a==1 -> 2", "a==2, b==1",
			index{"a@2": free, "b@1": release("a>=9")}, "found; fix a 1 2 [one]"},
		"a fix that one file cannot take": {"base:s==1 -> 2, a==1 -> 2", "base:s==1 -> 2, a==2, b==1",
			index{"s@1": free, "s@2": free, "a@2": free, "b@1": release("s<2")}, "found; fix a 1 2 [one]; without s [b 1 <2]"},
		"no fix at all": {"base:s==1 -> 2, a==1", "base:s==1 -> 2, a==2",
			index{"s@1": free, "s@2": with(free, func(r *model.PythonRelease) { r.Withdrawn = true }), "a@1": free, "a@2": free}, "none no_fix_fits; without s [s 2 withdrawn]"},
		"an answer that is missing": {"base:s==1 -> 2, a==1", "base:s==1 -> 2, a==2",
			index{"s@1": free, "s@2": unread("metadata_limit"), "a@1": free, "a@2": free}, "not_known metadata_limit; without s metadata_limit"},
		"the later of two moves": {"base:s==1, a==1 -> 2", "base:s==1, a==3, b==1 -> 2",
			index{"s@1": free, "s@2": free, "s@3": free, "a@2": release("s>=2"), "a@3": free, "b@2": release("s>=3")},
			"found; fix a 1 2 [one]; fix b 1 2 [two]; needed s 1 3 [base]"},
		"a move that the other file refuses": {"base:s==1, a==1 -> 2, w==1", "base:s==1, b==1, w==2",
			index{"s@1": free, "s@2": free, "a@2": release("s>=2"), "b@1": release("s<2"), "w@1": free, "w@2": free}, "none no_fix_fits; without a [a 2 s >=2] [b 1 s <2]"},
		"it costs no other fix": {"base:s==1, a==1 -> 2, z==1 -> 2, w==1", "base:s==1, t==1, w==2",
			index{"a@2": release("s>=2"), "z@1": free, "z@2": free, "s@1": free, "s@2": free, "t@1": release("s<2"), "w@1": free, "w@2": free, "a@1": free},
			"found; fix z 1 2 [one]; without a [a 2 s >=2] [t 1 s <2]"},
		"files with a line of their own": {"s==1, a==1 -> 2, w==1", "s==1, t==1, w==2",
			index{"a@2": release("s>=2"), "s@1": free, "s@2": free, "t@1": release("s<2"), "w@1": free, "w@2": free},
			"found; fix a 1 2 [one]; needed s 1 2 [one]"},
		// Moved in one file only, s 1 would still be in the other, and its advisory with it.
		"an advisory without a fix": {"s==1!, a==1 -> 2, w==1", "s==1, t==1, w==2",
			index{"a@2": release("s>=2"), "s@1": free, "s@2": free, "t@1": release("s<2"), "w@1": free, "w@2": free},
			"none no_fix_fits; without a [a 2 s >=2] [t 1 s <2]"},
		// c 2 fits in the first file and not in the second, so it does not keep out d 2.
		"a fix that is out keeps out no other": {"c==1 -> 2, d==1 -> 2, w==1", "b==1, c==1 -> 2, w==2",
			index{"b@1": release("c<2"), "c@1": free, "c@2": release("d<2"), "d@1": free, "d@2": free, "w@1": free, "w@2": free},
			"found; fix d 1 2 [one]; without c [b 1 <2]"},
		"another choice for a pin that moved": {"base:d==1, a==1 -> 3", "base:d==1, b==1, c==2",
			index{"a@3": release("b>=3", "d>=2"), "d@1": free, "d@2": free, "d@3": release("b<3"), "b@1": free, "b@3": free, "c@2": release("d>=3"), "c@3": free},
			"found; fix a 1 3 [one]; needed c 2 3 [two]; needed d 1 2 [base]"},
		// The nearest release of a needs a change in the second file, which cannot be installed on this Python.
		"another release of the fix": {"base:s==1, a==1 -> 2", "base:s==1, a==5, t==1",
			index{"a@2": release("s>=2"), "a@3": free, "a@5": free, "s@1": free, "s@2": free, "t@1": with(free, func(r *model.PythonRelease) { r.Python = ">=3.13" })},
			"found; fix a 1 3 [one]"},
	} {
		one, two := read("one", tc.one), read("two", tc.two)
		for _, files := range [][]Problem{{one, two}, {two, one}} {
			got := FindApart(files, tc.index, Share)
			parts := []string{strings.TrimSpace(got.Status + " " + got.Reason)}
			for _, c := range got.Changes {
				var at []string
				for _, line := range c.At {
					at = append(at, line.File)
				}
				parts = append(parts, fmt.Sprint(c.Why, " ", c.Package, " ", c.From, " ", c.To, " ", at))
			}
			if left := short(model.PinSet{LeftOut: got.LeftOut}); left != "" {
				parts = append(parts, strings.TrimPrefix(left, "; "))
			}
			if text := strings.Join(parts, "; "); text != tc.want {
				t.Errorf("%s: %s", name, text)
			}
		}
	}
}

// A search without a fix has nothing to find, also when the pins fit together. The project can have a fix that
// does not count on the Python of the search.
func TestFindWithoutAFix(t *testing.T) {
	set := Find(on("3.12", Pin{Name: "a", Version: "1"}), index{"a@1": release()}, Share)
	if got := short(set); got != "none no_fix_fits" {
		t.Error(got)
	}
}
