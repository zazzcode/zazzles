package pythonset

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Files that are not installed together get a set each. What they share changes once, and the order of the files
// decides nothing.
func TestFindApart(t *testing.T) {
	pin := func(name, version, fix, file string) Pin {
		return Pin{Name: name, Version: version, Fix: fix, At: []model.PinLine{{File: file, Line: 1}}}
	}
	shared := pin("s", "1", "2", "base")
	for name, tc := range map[string]struct {
		files [][]Pin
		index index
		want  string
		at    string // the files of the change of s
	}{
		"a shared pin": {[][]Pin{{shared, pin("a", "1", "2", "one")}, {shared, pin("a", "2", "", "two")}},
			index{"s@2": release(), "a@2": release()}, "found; a 2; s 2", "base"},
		"one version in both files": {[][]Pin{{pin("s", "1", "2", "one"), pin("a", "1", "", "one")}, {pin("s", "1", "2", "two"), pin("a", "2", "", "two")}},
			index{"s@2": release(), "a@1": release(), "a@2": release()}, "found; s 2", "one two"},
		"two versions, each with a fix": {[][]Pin{{pin("a", "1", "3", "one")}, {pin("a", "2", "4", "two")}},
			index{"a@3": release(), "a@4": release()}, "found; a 3; a 4", ""},
		// The pins of the second file do not even fit together. Nothing in it has a fix, so nobody asks.
		"a file without a fix": {[][]Pin{{pin("a", "1", "2", "one")}, {pin("a", "2", "", "two"), pin("b", "1", "", "two")}},
			index{"a@2": release(), "b@1": release("a>=9")}, "found; a 2", ""},
		"a fix that one file cannot take": {[][]Pin{{shared, pin("a", "1", "2", "one")}, {shared, pin("a", "2", "", "two"), pin("b", "1", "", "two")}},
			index{"s@1": release(), "s@2": release(), "a@2": release(), "b@1": release("s<2")}, "found; a 2; without s [b 1 <2]", ""},
		"no fix at all": {[][]Pin{{shared, pin("a", "1", "", "one")}, {shared, pin("a", "2", "", "two")}},
			index{"s@1": release(), "s@2": with(release(), func(r *model.PythonRelease) { r.Withdrawn = true }), "a@1": release(), "a@2": release()}, "none no_fix_fits; without s [s 2 withdrawn]", ""},
		"an answer that is missing": {[][]Pin{{shared, pin("a", "1", "", "one")}, {shared, pin("a", "2", "", "two")}},
			index{"s@1": release(), "s@2": unread("metadata_limit"), "a@1": release(), "a@2": release()}, "not_known metadata_limit; without s metadata_limit", ""},
		// The fix of a needs s 2, and that of b needs s 3.
		"the later of two moves": {[][]Pin{{pin("s", "1", "", "base"), pin("a", "1", "2", "one")}, {pin("s", "1", "", "base"), pin("a", "3", "", "two"), pin("b", "1", "2", "two")}},
			index{"s@1": release(), "s@2": release(), "s@3": release(), "a@2": release("s>=2"), "a@3": release(), "b@2": release("s>=3")}, "found; a 2; b 2; s 3 (needed)", "base"},
		"moves that exclude each other": {[][]Pin{{pin("s", "1", "", "base"), pin("a", "1", "2", "one")}, {pin("s", "1", "", "base"), pin("a", "3", "", "two"), pin("b", "1", "", "two")}},
			index{"s@1": release(), "s@2": release(), "a@2": release("s>=2"), "a@3": release(), "b@1": release("s<2")}, "not_known files_disagree", ""},
	} {
		for range 2 {
			var problems []Problem
			for _, pins := range tc.files {
				problems = append(problems, on("3.12", pins...))
			}
			got := FindApart(problems, tc.index, Share)
			text := short(model.PinSet{Status: got.Status, Reason: got.Reason, LeftOut: got.LeftOut, NotChecked: got.NotChecked, Changes: brief(got.Changes)})
			if text != tc.want {
				t.Errorf("%s: %s", name, text)
			}
			at := ""
			for _, c := range got.Changes {
				if c.Package == "s" {
					var files []string
					for _, line := range c.At {
						files = append(files, line.File)
					}
					slices.Sort(files)
					for i, file := range files {
						at += map[bool]string{true: "", false: " "}[i == 0] + file
					}
				}
			}
			if at != tc.at {
				t.Errorf("%s: s changes in %q", name, at)
			}
			slices.Reverse(tc.files)
		}
	}
}

// brief leaves out why a package moves, which other tests compare, and marks a move without a fix.
func brief(changes []model.PinChange) []model.PinChange {
	out := slices.Clone(changes)
	for i := range out {
		out[i].By, out[i].Clear, out[i].Reason = nil, out[i].Why == model.PinFix, out[i].Why
	}
	return out
}

// Pins without a fix are a set when they fit together.
func TestFindWithoutAFix(t *testing.T) {
	pins := []Pin{{Name: "a", Version: "1"}, {Name: "b", Version: "1"}}
	for want, x := range map[string]index{
		"found":               {"a@1": release("b"), "b@1": release()},
		"none no_fix_fits":    {"a@1": release("b>=2"), "b@1": release()},
		"not_known set_limit": {"a@1": unread("set_limit"), "b@1": release()},
		"found; b 2 (needed)": {"a@1": release("b>=2"), "b@1": release(), "b@2": release()},
	} {
		set := Find(on("3.12", pins...), x, Share)
		set.Changes = brief(set.Changes)
		if got := short(set); got != want {
			t.Errorf("%s: %s", want, got)
		}
	}
}
