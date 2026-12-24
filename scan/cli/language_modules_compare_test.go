package cli

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

type moduleFact struct{ key, value string }

func TestLanguageModuleComparator(t *testing.T) {
	want := []moduleFact{
		{"one app.py:4 control", "app.py:3"}, {"one app.py:4 outcome", "Protected"},
		{"two app.py:9 control", "none"}, {"two app.py:9 outcome", "Review"},
		{"three app.py:15 reach", "unresolved"}, {"one app.py:4 request", "body"},
	}
	for _, tc := range []struct {
		name   string
		change func([]moduleFact) []moduleFact
		count  int
	}{
		{"swap callers", func(f []moduleFact) []moduleFact {
			f[0].value, f[2].value = f[2].value, f[0].value
			f[1].value, f[3].value = f[3].value, f[1].value
			return f
		}, 4},
		{"missing", func(f []moduleFact) []moduleFact { return f[1:] }, 1},
		{"duplicate", func(f []moduleFact) []moduleFact { return append(f, f[2]) }, 1},
		{"unexpected", func(f []moduleFact) []moduleFact { return append(f, moduleFact{"invented", "yes"}) }, 1},
		{"dispatch", func(f []moduleFact) []moduleFact { f[4].value = "absent"; return f }, 1},
		{"request byte", func(f []moduleFact) []moduleFact { f[5].value += " "; return f }, 1},
		{"order", func(f []moduleFact) []moduleFact { slices.Reverse(f); return f }, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diff := moduleDifferences(want, tc.change(slices.Clone(want)))
			if len(diff) != tc.count {
				t.Fatalf("want %d differences, got %v", tc.count, diff)
			}
			if tc.name == "swap callers" {
				for _, f := range want[:4] {
					if !strings.Contains(strings.Join(diff, "\n"), f.key) {
						t.Errorf("missing %s", f.key)
					}
				}
			}
		})
	}
}

// Group on source identity before comparing. Retain multiplicity even when a
// reader repeats an identical row. Never join on an ID the scanner can lose.
func moduleDifferences(want, got []moduleFact) []string {
	rows := map[string][2][]string{}
	for i, list := range [][]moduleFact{want, got} {
		for _, f := range list {
			pair := rows[f.key]
			pair[i] = append(pair[i], f.value)
			rows[f.key] = pair
		}
	}
	var diff []string
	for _, key := range slices.Sorted(maps.Keys(rows)) {
		pair := rows[key]
		slices.Sort(pair[0])
		slices.Sort(pair[1])
		if !slices.Equal(pair[0], pair[1]) {
			diff = append(diff, fmt.Sprintf("%s want %q got %q", key, pair[0], pair[1]))
		}
	}
	return diff
}
