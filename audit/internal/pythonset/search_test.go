package pythonset

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// index holds made-up releases by "name@version".
type index map[string]model.PythonRelease

func (x index) Release(name, version string) model.PythonRelease {
	release, ok := x[name+"@"+version]
	if !ok {
		release.Reason = "metadata_unavailable"
	}
	return release
}

func (x index) Index(name string, advisories bool) Index {
	out := Index{Releases: map[string]model.PythonRelease{}, Affected: func(version string) (affected, known bool) {
		for _, tag := range x[name+"@"+version].Wheels {
			affected = affected || tag == affectedMark
		}
		return affected && advisories, true
	}}
	for key, release := range x {
		if found, version, _ := strings.Cut(key, "@"); found == name {
			release.Needs, release.Reason = nil, ""
			out.Releases[version] = release
		}
	}
	return out
}

// affectedMark stands among the wheel tags of a release that has an advisory.
const affectedMark = "affected"

// release has a wheel for every Python and the given needs.
func release(needs ...string) model.PythonRelease {
	return model.PythonRelease{Needs: &needs, Wheels: []string{"py3-none"}}
}

func with(r model.PythonRelease, change func(*model.PythonRelease)) model.PythonRelease {
	change(&r)
	return r
}

func unread(reason string) model.PythonRelease { return model.PythonRelease{Reason: reason} }

func on(python string, pins ...Pin) Problem {
	return Problem{Python: python, Pins: pins, Environment: map[string]string{"python_version": python, "python_full_version": model.LinePrefix + python}}
}

// short writes an answer in one line: the status, each move with what it is for, and what is left out.
func short(s model.PinSet) string {
	parts := []string{strings.TrimSpace(s.Status + " " + s.Reason)}
	for _, c := range s.Changes {
		parts = append(parts, c.Package+" "+c.To+by(c.By))
	}
	for _, l := range s.LeftOut {
		parts = append(parts, strings.TrimSpace("without "+l.Package+" "+l.Reason)+by(l.By))
	}
	for _, n := range s.NotChecked {
		parts = append(parts, "not checked "+n.Package+" "+n.Reason)
	}
	return strings.Join(parts, "; ")
}

func by(blocks []model.PinBlock) string {
	out := ""
	for _, b := range blocks {
		out += " [" + strings.Join(strings.Fields(fmt.Sprintln(b.Package, b.Release, b.File, b.Of, b.Range, b.Condition, b.Problem)), " ") + "]"
	}
	return strings.ReplaceAll(out, " 0]", "]")
}

func TestFind(t *testing.T) {
	limited := func(tries int) *int { return &tries }
	for _, tc := range []struct {
		name  string
		p     Problem
		index index
		tries *int
		want  string
	}{
		{"nothing else moves", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release("b>=1"), "b@1": release()}, nil, "found; a 2"},
		{"the nearest release that fits", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release("b>=2"), "b@1": release(), "b@2": release(), "b@3": release()}, nil, "found; a 2; b 2 [a 2 >=2]"},
		// databases 0.6.0 and sqlalchemy 2.0.36 in the specification.
		{"a pin refuses the fix", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release(), "b@1": release("a<2")}, nil, "none no_fix_fits; without a [b 1 <2]"},
		{"a pin that refuses the fix moves", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release(), "b@1": release("a<2"), "b@3": release("a>=2")}, nil, "found; a 2; b 3 [b 1 a <2]"},
		{"a later release than the fix", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release("b>=2"), "a@3": release("b>=1"), "b@1": release()}, nil, "found; a 3 [a 2 b >=2]"},
		{"the most severe fix comes first", on("3.12", Pin{Name: "a", Version: "1", Fix: "2", Rank: 1}, Pin{Name: "b", Version: "1", Fix: "2"}),
			index{"a@1": release(), "a@2": release("b<2"), "b@1": release(), "b@2": release()}, nil, "found; b 2; without a [a 2 b <2]"},
		{"a package that is not in the files", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release("c<3"), "b@1": release(), "c@1": release(), "c@2": release("b>=2"), "c@3": release()}, nil, "found; a 2"},
		{"its needs can move a pin", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release("c"), "b@1": release(), "b@2": release(), "c@1": release("b>=2")}, nil, "found; a 2; b 2 [c 1 >=2]"},
		{"a needed package without any wheel", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}),
			index{"a@2": release("c>=2"), "c@1": unread(model.PinNoWheel), "c@2": unread(model.PinNoWheel)}, nil, "found; a 2; not checked c no_wheel"},
		{"a release with a wheel comes first", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release("c"), "b@1": release(), "c@1": release(), "c@2": release("b>=2"), "c@3": unread(model.PinNoWheel), "c@4rc1": release("b>=2")}, nil, "found; a 2"},
		{"a release that is not stable, when no other fits", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}),
			index{"a@2": release("c==4rc1"), "c@1": release(), "c@4rc1": release()}, nil, "found; a 2"},
		{"a pin does not leave the stable releases", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release("b>1"), "b@1": release(), "b@2rc1": release()}, nil, "none no_fix_fits; without a [a 2 b >1]"},
		{"a pin that is not stable today", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1b1"}),
			index{"a@2": release("b==2b1"), "b@1b1": release(), "b@2b1": release()}, nil, "found; a 2; b 2b1 [a 2 ==2b1]"},
		{"a needed package without a release", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}), index{"a@2": release("c>5"), "c@1": release()}, nil,
			"none no_fix_fits; without a [a 2 c >5]"},
		{"an extra that the pin asks for", on("3.12", Pin{Name: "a", Version: "1", Fix: "2", Extras: []string{"all"}}, Pin{Name: "b", Version: "1"}, Pin{Name: "c", Version: "1"}),
			index{"a@2": release(`a[x]; extra == "all"`, `b>=2; extra == "x"`, `c>=2; extra == "y"`), "b@1": release(), "b@2": release(), "c@1": release()}, nil, "found; a 2; b 2 [a 2 >=2]"},
		{"an extra that a release asks for", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}, Pin{Name: "c", Version: "1"}),
			index{"a@2": release("b[x]"), "b@1": release(`c>=2; extra == "x"`), "c@1": release(), "c@2": release()}, nil, "found; a 2; c 2 [b 1 >=2]"},
		{"a pin without a wheel stays", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release("b>=1"), "b@1": unread(model.PinNoWheel)}, nil, "found; a 2; not checked b no_wheel"},
		{"a pin without a wheel moves when others need it", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release("b>=2"), "b@1": unread(model.PinNoWheel), "b@2": unread(model.PinNoWheel), "b@3": release()}, nil, "found; a 2; b 3 [a 2 >=2]"},
		{"but not to a release without one", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release("b>=2"), "b@1": unread(model.PinNoWheel), "b@2": unread(model.PinNoWheel)}, nil, "none no_fix_fits; without a [a 2 b >=2]"},
		{"today's version without a wheel for this Python", on("3.13", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release(), "b@1": with(release(), func(r *model.PythonRelease) { r.Wheels = []string{"cp310-cp310"} })}, nil, "found; a 2; not checked b no_wheel_for_python"},
		{"a condition on the platform", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release(`b>=2; sys_platform == "win32"`), "b@1": release(), "b@2": release()}, nil, `found; a 2; b 2 [a 2 >=2 sys_platform == "win32"]`},
		{"only a condition is in the way", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release(`b>=2; sys_platform == "win32"`), "b@1": release()}, nil,
			`not_known condition_unknown; without a condition_unknown [a 2 b >=2 sys_platform == "win32"]`},
		{"the limit of tries", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release(), "b@1": release("a<2")}, limited(1), "not_known set_tries"},
		{"the needs of the fix are unknown", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}), index{"a@2": unread(model.NeedsNotStated)}, nil, "not_known requirements_not_stated"},
		{"a failed request", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release("b>=2"), "b@1": release(), "b@2": unread("metadata_unavailable")}, nil, "not_known metadata_unavailable"},
		{"a wrong SHA-256", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}), index{"a@2": unread(model.PinDigest)}, nil, "not_known metadata_digest"},
		{"the limit of requests", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}), index{"a@2": unread(model.PinLookups)}, nil, "not_known set_limit"},
	} {
		tries := tc.tries
		if tries == nil {
			tries = limited(Tries)
		}
		for key, r := range tc.index {
			if r.Needs == nil && r.Reason != model.PinNoWheel && strings.HasPrefix(key, "b@") {
				r.Wheels = []string{"py3-none"}
				tc.index[key] = r
			}
		}
		got := Find(tc.p, tc.index, tries)
		if short(got) != tc.want {
			t.Errorf("%s:\ngot  %s\nwant %s", tc.name, short(got), tc.want)
		}
	}
}

// Lines without an exact version, constraints and lines with an address limit the set as pip reads them.
func TestFindLines(t *testing.T) {
	facts := index{"a@2": release("b>=2", "c"), "b@1": release(), "b@2": release(), "b@3": release(), "c@1": release(), "c@2": release(), "d@1": release("b<3")}
	fix := Pin{Name: "a", Version: "1", Fix: "2"}
	for name, tc := range map[string]struct {
		change func(*Problem)
		want   string
	}{
		"a range":                   {func(p *Problem) { p.Lines = []Line{{Name: "b", Range: "<3", File: "r.txt", Number: 2}} }, "found; a 2"},
		"a range that does not fit": {func(p *Problem) { p.Lines = []Line{{Name: "b", Range: "<2", File: "r.txt", Number: 2}} }, "none no_fix_fits; without a [r.txt b <2] [a 2 b >=2]; not checked b no_exact_version"},
		"a range on a pin that moves": {func(p *Problem) {
			p.Pins = append(p.Pins, Pin{Name: "b", Version: "1", Constraint: true})
			p.Lines = []Line{{Name: "b", Range: "!=2", File: "r.txt", Number: 2}}
		}, "found; a 2; b 3 [a 2 >=2]"},
		"a range on the fix":                 {func(p *Problem) { p.Lines = []Line{{Name: "a", Range: "<2", File: "c.txt", Constraint: true}} }, "none no_fix_fits; without a [c.txt <2]"},
		"a constraint that is unused":        {func(p *Problem) { p.Lines = []Line{{Name: "e", Range: "<2", Constraint: true}} }, "found; a 2"},
		"a package that only the line names": {func(p *Problem) { p.Lines = []Line{{Name: "e", Range: "<2", File: "r.txt"}} }, "found; a 2; not checked e no_exact_version"},
		"a pin in a constraints file":        {func(p *Problem) { p.Pins = append(p.Pins, Pin{Name: "b", Version: "1", Constraint: true}) }, "found; a 2; b 2 [a 2 >=2]"},
		"such a pin that nobody needs":       {func(p *Problem) { p.Pins = append(p.Pins, Pin{Name: "e", Version: "1", Constraint: true}) }, "found; a 2"},
		"an address that a fix needs": {func(p *Problem) { p.Elsewhere = []string{"b"} },
			"not_known condition_unknown; without a condition_unknown [a 2 b >=2]"},
		"an address that a fix needs in any version": {func(p *Problem) { p.Elsewhere = []string{"c"} }, "found; a 2"},
		"an address that a pin of today needs": {func(p *Problem) {
			p.Pins, p.Elsewhere = []Pin{{Name: "c", Version: "1", Fix: "2"}, {Name: "d", Version: "1"}}, []string{"b"}
		}, "found; c 2"},
		"a pin under a condition": {func(p *Problem) {
			p.Pins = append(p.Pins, Pin{Name: "d", Version: "1", Condition: "sys_platform == 'win32'"}, Pin{Name: "b", Version: "3"})
		}, "not_known condition_unknown; without a condition_unknown [d 1 b <3]"},
	} {
		p, tries := on("3.12", fix), Tries
		tc.change(&p)
		if got := short(Find(p, facts, &tries)); got != tc.want {
			t.Errorf("%s:\ngot  %s\nwant %s", name, got, tc.want)
		}
	}
}

// gevent 23.9.0 needs greenlet 3 only from Python 3.12 on, and has no wheel for 3.13.
func TestFindOnEachPython(t *testing.T) {
	wheels := func(r model.PythonRelease, tags ...string) model.PythonRelease {
		r.Wheels = tags
		return r
	}
	facts := index{
		"gevent@23.9.0": wheels(release(`greenlet>=2.0.0; platform_python_implementation == "CPython" and python_version < "3.12"`,
			`greenlet>=3.0rc3; platform_python_implementation == "CPython" and python_version >= "3.12"`), "cp310-cp310", "cp312-cp312"),
		"gevent@24.10.1":  wheels(release(`greenlet>=3.1.1; platform_python_implementation == "CPython"`), "cp310-cp310", "cp313-cp313"),
		"greenlet@2.0.1":  wheels(release(), "cp310-cp310"),
		"greenlet@3.0.0":  wheels(release(), "cp310-cp310", "cp312-cp312"),
		"greenlet@3.1.1":  wheels(release(), "cp310-cp310", "cp312-cp312", "cp313-cp313"),
		"requests@2.33.0": with(release(), func(r *model.PythonRelease) { r.Python = ">=3.10" }),
		"requests@2.32.3": release(),
	}
	cpython := `platform_python_implementation == "CPython"`
	for python, want := range map[string]string{
		"3.9":  `none no_fix_fits; without gevent [gevent 23.9.0 no_wheel_for_python]; without requests [requests 2.33.0 Python >=3.10]`,
		"3.10": "found; gevent 23.9.0; requests 2.33.0",
		"3.12": `found; gevent 23.9.0; requests 2.33.0; greenlet 3.0.0 [gevent 23.9.0 >=3.0rc3 ` + cpython + ` and python_version >= "3.12"]`,
		"3.13": `found; gevent 24.10.1 [gevent 23.9.0 no_wheel_for_python]; requests 2.33.0; greenlet 3.1.1 [gevent 24.10.1 >=3.1.1 ` + cpython + `]`,
	} {
		tries := Tries
		p := on(python, Pin{Name: "gevent", Version: "22.10.2", Fix: "23.9.0"}, Pin{Name: "greenlet", Version: "2.0.1"}, Pin{Name: "requests", Version: "2.32.3", Fix: "2.33.0"})
		if got := short(Find(p, facts, &tries)); got != want {
			t.Errorf("%s:\ngot  %s\nwant %s", python, got, want)
		}
	}
}

// No pin moves to a release that is withdrawn, too young, without a wheel or with an advisory.
func TestFindRefusesReleases(t *testing.T) {
	now := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	old := func(change func(*model.PythonRelease)) model.PythonRelease {
		r := release()
		r.Published = "2026-01-01T00:00:00Z"
		change(&r)
		return r
	}
	for problem, change := range map[string]func(*model.PythonRelease){
		"withdrawn":           func(r *model.PythonRelease) { r.Withdrawn = true },
		"too_new":             func(r *model.PythonRelease) { r.Published = "2026-12-29T00:00:00Z" },
		"age_unknown":         func(r *model.PythonRelease) { r.Published = "" },
		"no_wheel_for_python": func(r *model.PythonRelease) { r.Wheels = []string{"cp39-cp39"} },
		"Python >=3.13":       func(r *model.PythonRelease) { r.Python = ">=3.13" },
		"advisory":            func(r *model.PythonRelease) { r.Wheels = append(r.Wheels, affectedMark) },
	} {
		// b moves over the release to the next one.
		p, tries := on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}), Tries
		p.MinAge, p.Now = 7*24*time.Hour, now
		same := func(*model.PythonRelease) {}
		needs := old(func(r *model.PythonRelease) { r.Needs = &[]string{"b>=2"} })
		if got := short(Find(p, index{"a@2": needs, "b@1": old(same), "b@2": old(change), "b@3": old(same)}, &tries)); got != "found; a 2; b 3 [a 2 >=2]" {
			t.Errorf("%s, a pin: %s", problem, got)
		}
		if problem == "advisory" {
			continue // The evaluation names no fix with an advisory.
		}
		want := "found; a 3 [a 2 " + problem + "]"
		if got := short(Find(p, index{"a@2": old(change), "a@3": old(same), "b@1": old(same)}, &tries)); got != want {
			t.Errorf("%s, the fix: %s", problem, got)
		}
	}
}

// partial hides some facts of a made-up project.
type partial struct {
	madeWorld
	hidden func(key string) bool
}

func (w partial) Release(name, version string) model.PythonRelease {
	if w.hidden(name + "@" + version) {
		return unread("metadata_unavailable")
	}
	return w.madeWorld.Release(name, version)
}

func (w partial) Index(name string, advisories bool) Index {
	if w.hidden(name) {
		return Index{Reason: "metadata_unavailable"}
	}
	return w.madeWorld.Index(name, advisories)
}

// With facts missing, the search gives the answer of all facts or says that it does not know. So a
// missing fact never gives "none". A smaller limit of tries is the same.
func TestFindWithoutAllFacts(t *testing.T) {
	seen := map[bool]int{}
	for seed := range uint64(4000) {
		r := rand.New(rand.NewPCG(seed, 14))
		w := makeWorld(r)
		p, tries, fewer := w.problem(), Tries, 1+r.IntN(12)
		full := Find(p, w, &tries)
		var hidden []string
		for _, name := range []string{"a", "b", "c", "d"} {
			for _, key := range []string{name, name + "@1", name + "@2", name + "@3", name + "@4"} {
				if r.IntN(12) == 0 {
					hidden = append(hidden, key)
				}
			}
		}
		tries = Tries
		less := Find(p, partial{w, func(key string) bool { return slices.Contains(hidden, key) }}, &tries)
		short := Find(p, w, &fewer)
		for _, got := range []model.PinSet{less, short} {
			unknown := got.Status == model.PinSetNotKnown
			if !unknown && !reflect.DeepEqual(got, full) || unknown && len(got.Changes) > 0 {
				t.Fatalf("seed %d, hidden %v:\n%+v\n%+v", seed, hidden, got, full)
			}
			seen[unknown]++
		}
	}
	if seen[true] < 100 || seen[false] < 100 {
		t.Errorf("%v", seen)
	}
}
