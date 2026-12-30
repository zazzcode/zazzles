package pythonset

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// madeFiles are files that are not installed together. Each is a made-up project with the same releases. A pin
// stands in a line of its own, or in the file that all of them include.
type madeFiles struct {
	files []madeWorld
	// line names the file with the line of each pin, and choice the line itself.
	line, choice []map[string]string
	affected     map[string]bool // the versions with an advisory
}

func makeFiles(r *rand.Rand) madeFiles {
	base := makeWorld(r)
	out := madeFiles{}
	names := slices.Sorted(maps.Keys(base.releases))
	fixes, ranks := map[string]int{}, map[string]int{}
	for _, name := range names {
		for today := 1; today <= 2; today++ {
			release := base.releases[name][today]
			release.newPython, release.source = false, r.IntN(5) == 0
			base.releases[name][today] = release
			if r.IntN(5) < 2 {
				fixes[fmt.Sprint(name, today)] = today + 1 + r.IntN(2)
			}
			ranks[fmt.Sprint(name, today)] = r.IntN(2)
		}
	}
	shared := map[string]int{}
	for _, name := range names {
		if r.IntN(3) == 0 {
			shared[name] = 1 + r.IntN(2)
		}
	}
	extras := map[string]bool{}
	for i := range 2 + r.IntN(2) {
		w := madeWorld{releases: base.releases, pins: map[string]madePin{}}
		lines, constraints := map[string]string{}, r.IntN(4) == 0 // one file can include the shared one with -c
		for _, name := range names {
			today, line := 1+r.IntN(2), fmt.Sprint("own", i)
			pin := madePin{constraint: r.IntN(8) == 0, asks: r.IntN(4) == 0, platform: r.IntN(12) == 0}
			if version, in := shared[name]; in {
				if i == 0 {
					extras[name] = pin.asks
				}
				today, line, pin = version, "shared", madePin{constraint: constraints, asks: extras[name] && !constraints}
			} else if r.IntN(2) == 0 {
				continue
			}
			pin.today, pin.rank = today, ranks[fmt.Sprint(name, today)]
			if pin.constraint {
				pin.asks = false
			} else {
				pin.fix = fixes[fmt.Sprint(name, today)]
			}
			w.pins[name], lines[name] = pin, line
		}
		if r.IntN(3) == 0 {
			w.lines = append(w.lines, madeNeed{on: names[r.IntN(len(names))], low: 1, end: 2 + r.IntN(madeVersions), asks: r.IntN(3) == 0,
				when: []string{"", "constraint", "platform"}[r.IntN(3)]})
		}
		out.files, out.line = append(out.files, w), append(out.line, lines)
	}
	out.affected = map[string]bool{}
	for key := range fixes {
		out.affected[key] = true
	}
	for i, w := range out.files {
		choices := map[string]string{}
		for name := range w.pins {
			choices[name] = name + " " + out.line[i][name]
		}
		out.choice = append(out.choice, choices)
	}
	return out
}

func (m madeFiles) problems() (out []Problem) {
	for i, w := range m.files {
		p := w.problem()
		for k := range p.Pins {
			p.Pins[k].At = []model.PinLine{{File: m.line[i][p.Pins[k].Name], Line: 1}}
			p.Pins[k].Affected = m.affected[p.Pins[k].Name+p.Pins[k].Version]
		}
		for k := range p.Lines {
			p.Lines[k].File = fmt.Sprint("own", i)
		}
		out = append(out, p)
	}
	return out
}

// any tries every version for every choice. A file has to fit when one of its lines changes. only limits the
// versions of a choice.
func (m madeFiles) any(required map[string]bool, relaxed bool, only map[string]int, held map[string]bool) bool {
	var choices []string
	today, last := map[string]int{}, make([]int, len(m.files))
	for i, w := range m.files {
		for _, name := range slices.Sorted(maps.Keys(w.pins)) {
			choice := m.choice[i][name]
			if _, known := today[choice]; !known {
				choices, today[choice] = append(choices, choice), w.pins[name].today
			}
			last[i] = max(last[i], slices.Index(choices, choice)+1)
		}
	}
	at := map[string]int{}
	fits := func(i int) bool {
		w, changed := m.files[i], false
		fixed, needed, key := map[string][]int{}, map[string]bool{}, fmt.Sprint(i, relaxed)
		for _, name := range slices.Sorted(maps.Keys(w.pins)) {
			pin, choice := w.pins[name], m.choice[i][name]
			fixed[name] = []int{at[choice]}
			if pin.constraint || pin.platform {
				fixed[name] = append(fixed[name], 0)
			}
			needed[name] = required[choice] && pin.fix != 0
			changed = changed || at[choice] != pin.today
			key += fmt.Sprint(" ", at[choice], needed[name])
		}
		if !changed {
			return true
		}
		if _, known := held[key]; !known {
			held[key] = w.any(needed, relaxed, fixed)
		}
		return held[key]
	}
	var try func(int) bool
	try = func(n int) bool {
		if n == len(choices) {
			return true
		}
		choice := choices[n]
		for v := today[choice]; v <= madeVersions; v++ {
			if version, limited := only[choice]; limited && v != version || required[choice] && v == today[choice] {
				continue
			}
			at[choice] = v
			ok := true
			for i := range m.files {
				ok = ok && (last[i] != n+1 || fits(i))
			}
			if ok && try(n+1) {
				return true
			}
		}
		return false
	}
	return try(0)
}

// check compares an answer with all combinations, and gives what is wrong.
func (m madeFiles) check(got model.PinSet) string {
	type fix struct {
		choice, name      string
		rank, today, file int
	}
	// Of one version in two files, the file whose text comes first is tried first.
	problems, order := m.problems(), []int{}
	for i := range problems {
		order = append(order, i)
	}
	slices.SortFunc(order, func(a, b int) int { return problems[a].compare(problems[b]) })
	held, fixes, today := map[string]bool{}, []fix{}, map[string]int{}
	for n, i := range order {
		for name, pin := range m.files[i].pins {
			choice := m.choice[i][name]
			if pin.fix != 0 && !slices.ContainsFunc(fixes, func(f fix) bool { return f.choice == choice }) {
				fixes = append(fixes, fix{choice, name, pin.rank, pin.today, n})
			}
			today[choice] = pin.today
		}
	}
	slices.SortFunc(fixes, func(a, b fix) int {
		return cmp.Or(a.rank-b.rank, strings.Compare(a.name, b.name), a.today-b.today, a.file-b.file)
	})
	kept, left, doubt := map[string]bool{}, map[string]string{}, false
	for _, f := range fixes {
		if kept[f.choice] = true; m.any(kept, false, nil, held) {
			continue
		}
		if left[f.choice] = ""; m.any(kept, true, nil, held) {
			left[f.choice], doubt = model.PinConditionUnknown, true
		}
		delete(kept, f.choice)
	}
	want := model.PinSetFound
	if len(kept) == 0 {
		want = model.PinSetNone
		if doubt {
			want = model.PinSetNotKnown
		}
	}
	gone, stays := map[string]string{}, map[string]bool{}
	for _, l := range got.LeftOut {
		for _, at := range l.At {
			choice := l.Package + " " + at.File
			if stays[choice] {
				return choice + " is named twice"
			}
			if stays[choice] = true; l.To != "" {
				gone[choice] = l.Reason
			}
		}
		if len(l.At) == 0 || (l.To == "") != (len(l.By) == 0) {
			return l.Package + " is left out without a line or a reason"
		}
	}
	if got.Status != want || !maps.Equal(gone, left) {
		return fmt.Sprintf("want %s without %v", want, left)
	}
	if want != model.PinSetFound {
		return ""
	}
	versions := maps.Clone(today)
	for _, c := range got.Changes {
		var to int
		_, _ = fmt.Sscan(c.To, &to)
		fixed := false
		for _, at := range c.At {
			choice := c.Package + " " + at.File
			versions[choice], fixed = to, fixed || kept[choice]
		}
		if (c.Why == model.PinFix) != fixed || c.Why == model.PinNeeded && len(c.By) == 0 {
			return c.Package + " moves without a reason"
		}
	}
	// A version with an advisory that one file changes and another one keeps is named.
	moves := map[string]bool{}
	for choice, version := range versions {
		if version != today[choice] {
			moves[fmt.Sprint(choice[:1], today[choice])] = true
		}
	}
	for choice, version := range versions {
		key, _, _ := strings.Cut(choice, " ")
		key += fmt.Sprint(today[choice])
		_, left := left[choice]
		if stays[choice] != (version == today[choice] && (left || m.affected[key] && moves[key])) {
			return choice + " keeps its version, or not, and the answer says something else"
		}
	}
	if !m.any(kept, false, versions, held) {
		return "the versions do not fit in each file with a change"
	}
	return ""
}

// renamed gives the files names that sort the other way round.
func renamed(problems []Problem) (out []Problem) {
	other := func(name string) string { return strings.NewReplacer("0", "2", "2", "0").Replace(name) }
	for _, p := range problems {
		p.Pins, p.Lines = slices.Clone(p.Pins), slices.Clone(p.Lines)
		for k, pin := range p.Pins {
			p.Pins[k].At = []model.PinLine{{File: other(pin.At[0].File), Line: 1}}
		}
		for k, line := range p.Lines {
			p.Lines[k].File = other(line.File)
		}
		out = append(out, p)
	}
	return out
}

// outcome is an answer without the names of the files.
func outcome(set model.PinSet) (out []string) {
	out = []string{set.Status}
	for _, c := range set.Changes {
		out = append(out, fmt.Sprint(c.Package, c.From, c.To, c.Why, len(c.At)))
	}
	for _, l := range set.LeftOut {
		out = append(out, fmt.Sprint(l.Package, l.From, l.Reason, len(l.By)))
	}
	return out
}

func TestFindApartAgainstAllCombinations(t *testing.T) {
	seen := map[string]int{}
	// The last one needs what a file asks for a package that another file installs. That is rare.
	for n := range uint64(4001) {
		seed := n
		if n == 4000 {
			seed = 9514
		}
		m := makeFiles(rand.New(rand.NewPCG(seed, 134)))
		problems := m.problems()
		if !slices.ContainsFunc(problems, func(p Problem) bool { return slices.ContainsFunc(p.Pins, func(pin Pin) bool { return pin.Fix != "" }) }) {
			continue
		}
		got := FindApart(problems, m.files[0], Share)
		if message := m.check(got); message != "" {
			t.Fatalf("seed %d: %s\n%+v\n%+v", seed, message, got, problems)
		}
		want, _ := json.Marshal(got)
		for k := range problems {
			turned := append(slices.Clone(problems[k:]), problems[:k]...)
			for range 2 {
				slices.Reverse(turned)
				if other, _ := json.Marshal(FindApart(turned, m.files[0], Share)); string(other) != string(want) {
					t.Fatalf("seed %d: the order of the files decides\n%s\n%s", seed, want, other)
				}
			}
		}
		if same := outcome(FindApart(renamed(problems), m.files[0], Share)); !reflect.DeepEqual(same, outcome(got)) {
			t.Fatalf("seed %d: the names of the files decide\n%+v\n%+v", seed, outcome(got), same)
		}
		seen[got.Status]++
		if len(got.LeftOut) > 0 && got.Status == model.PinSetFound {
			seen["left out"]++
		}
		if len(got.Changes) > 0 && got.Changes[len(got.Changes)-1].Why == model.PinNeeded {
			seen["needed"]++
		}
	}
	for _, kind := range []string{model.PinSetFound, model.PinSetNone, model.PinSetNotKnown, "left out", "needed"} {
		if seen[kind] < 50 {
			t.Errorf("%s: only %d of the made-up projects", kind, seen[kind])
		}
	}
}
