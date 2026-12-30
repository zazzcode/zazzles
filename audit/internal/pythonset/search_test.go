package pythonset

import (
	"fmt"
	"math/rand/v2"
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

func (x index) Affected(name, version string) (bool, string) {
	tags := x[name+"@"+version].Wheels
	if slices.Contains(tags, notComparedMark) {
		return false, "advisories_unavailable"
	}
	return slices.Contains(tags, affectedMark), ""
}

// These stand among the wheel tags of a release that has an advisory, and of one that was not compared.
const (
	affectedMark    = "affected"
	notComparedMark = "not compared"
)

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
		text := c.Package + " " + c.To
		if !c.Clear {
			text += " (" + c.Reason + ")"
		}
		parts = append(parts, text+by(c.By))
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
	for _, tc := range []struct {
		name  string
		p     Problem
		index index
		share *Limits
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
			index{"a@2": release(), "b@1": release("a<2")}, &Limits{Tries: 1, Reads: 9}, "not_known set_tries; without a set_tries"},
		{"the limit of reads", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release(), "b@1": release()}, &Limits{Tries: 9, Reads: 1}, "found; a 2"},
		{"the needs of the fix are unknown", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}), index{"a@2": unread(model.NeedsNotStated)}, nil, "not_known requirements_not_stated; without a requirements_not_stated"},
		{"a failed request", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"}),
			index{"a@2": release("b>=2"), "b@1": release(), "b@2": unread("metadata_unavailable")}, nil, "not_known metadata_unavailable; without a metadata_unavailable"},
		{"a wrong SHA-256", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}), index{"a@2": unread(model.PinDigest)}, nil, "not_known metadata_digest; without a metadata_digest"},
		{"the time ends", on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1", Fix: "2"}),
			index{"a@1": release(), "a@2": release(), "b@1": release(), "b@2": unread(model.PinTime)}, nil, "found; a 2; without b set_time"},
	} {
		share := Share
		if tc.share != nil {
			share = *tc.share
		}
		for key, r := range tc.index {
			if r.Needs == nil && r.Reason != model.PinNoWheel && strings.HasPrefix(key, "b@") {
				r.Wheels = []string{"py3-none"}
				tc.index[key] = r
			}
		}
		got := Find(tc.p, tc.index, share)
		if short(got) != tc.want {
			t.Errorf("%s:\ngot  %s\nwant %s", tc.name, short(got), tc.want)
		}
	}
}

// Lines without an exact version, constraints and lines with an address limit the set as pip reads them.
// A fix is compared with the advisories like every other release. The next one without an advisory takes its
// place, and without one the fix is left out for that reason. A fix that was not compared stays, and says so.
func TestFindComparesTheFix(t *testing.T) {
	marked := func(mark string, needs ...string) model.PythonRelease {
		return with(release(needs...), func(r *model.PythonRelease) { r.Wheels = append(r.Wheels, mark) })
	}
	a, c := Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "c", Version: "1", Fix: "2"}
	for _, tc := range []struct {
		name  string
		p     Problem
		index index
		want  string
	}{
		{"a later release has none", on("3.12", a, c), index{"a@2": marked(affectedMark), "a@3": marked(affectedMark), "a@4": release(), "c@2": release()},
			"found; a 4 [a 2 known_advisory]; c 2"},
		{"every later release has one", on("3.12", a, c), index{"a@2": marked(affectedMark), "a@3": marked(affectedMark), "a@1": release(), "c@2": release()},
			"found; c 2; without a [a 2 known_advisory]"},
		{"the only fix", on("3.12", a), index{"a@2": marked(affectedMark)}, "none no_fix_fits; without a [a 2 known_advisory]"},
		{"the later release does not fit", on("3.12", a, Pin{Name: "b", Version: "1"}), index{"a@2": marked(affectedMark), "a@3": release("b>=2"), "b@1": release()},
			"none no_fix_fits; without a [a 2 known_advisory] [a 3 b >=2]"},
		{"the fix was not compared", on("3.12", a, c), index{"a@2": marked(notComparedMark), "a@3": release(), "c@2": release()}, "found; a 2 (advisories_unavailable); c 2"},
		// A pin does not move to such a fix for another package either.
		{"another package needs it", on("3.12", a, c), index{"a@1": release(), "a@2": marked(affectedMark), "c@2": release("a>=2")},
			"none no_fix_fits; without a [a 2 known_advisory]; without c [c 2 a >=2] [a 2 known_advisory]"},
	} {
		if got := short(Find(tc.p, tc.index, Share)); got != tc.want {
			t.Errorf("%s:\ngot  %s\nwant %s", tc.name, got, tc.want)
		}
	}
}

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
		"an address of the package itself": {func(p *Problem) { p.Elsewhere = []string{"a"} }, "not_known address; without a address"},
		"such an address beside another fix": {func(p *Problem) {
			p.Pins, p.Elsewhere = append(p.Pins, Pin{Name: "c", Version: "1", Fix: "2"}), []string{"a"}
		}, "found; c 2; without a address"},
		"a pin under a condition": {func(p *Problem) {
			p.Pins = append(p.Pins, Pin{Name: "d", Version: "1", Condition: "sys_platform == 'win32'"}, Pin{Name: "b", Version: "3"})
		}, "not_known condition_unknown; without a condition_unknown [d 1 b <3]"},
	} {
		p := on("3.12", fix)
		tc.change(&p)
		if got := short(Find(p, facts, Share)); got != tc.want {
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
		p := on(python, Pin{Name: "gevent", Version: "22.10.2", Fix: "23.9.0"}, Pin{Name: "greenlet", Version: "2.0.1"}, Pin{Name: "requests", Version: "2.32.3", Fix: "2.33.0"})
		if got := short(Find(p, facts, Share)); got != want {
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
		"known_advisory":      func(r *model.PythonRelease) { r.Wheels = append(r.Wheels, affectedMark) },
	} {
		// b moves over the release to the next one.
		p := on("3.12", Pin{Name: "a", Version: "1", Fix: "2"}, Pin{Name: "b", Version: "1"})
		p.MinAge, p.Now = 7*24*time.Hour, now
		same := func(*model.PythonRelease) {}
		needs := old(func(r *model.PythonRelease) { r.Needs = &[]string{"b>=2"} })
		if got := short(Find(p, index{"a@2": needs, "b@1": old(same), "b@2": old(change), "b@3": old(same)}, Share)); got != "found; a 2; b 3 [a 2 >=2]" {
			t.Errorf("%s, a pin: %s", problem, got)
		}
		want := "found; a 3 [a 2 " + problem + "]"
		if got := short(Find(p, index{"a@2": old(change), "a@3": old(same), "b@1": old(same)}, Share)); got != want {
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

// stepping has u with the fix 2, which no release of y accepts. Each release of x takes other releases
// of y, so the search tries them all with each other.
func stepping(releases int) (Problem, index) {
	facts := index{"a@1": release(), "a@2": release(), "u@1": release(), "u@2": release()}
	for v := 1; v <= releases; v++ {
		facts[fmt.Sprintf("x@%d", v)] = release(fmt.Sprintf("y<=%d", v))
		facts[fmt.Sprintf("y@%d", v)] = release("u<2")
	}
	return on("3.12", Pin{Name: "a", Version: "1", Fix: "2", Rank: 1}, Pin{Name: "u", Version: "1", Fix: "2"}, Pin{Name: "x", Version: "1"}, Pin{Name: "y", Version: "1"}), facts
}

// A limit costs the fix that reached it. The other fixes have a share of their own.
func TestFindLimitCostsOneFix(t *testing.T) {
	p, facts := stepping(120)
	if got := short(Find(p, facts, Share)); got != "found; a 2; without u set_tries" {
		t.Error(got)
	}
	if got := short(Find(p, facts, Limits{Tries: Share.Tries, Reads: 30})); got != "found; a 2; without u set_limit" {
		t.Error(got)
	}
	p, facts = stepping(20)
	if got := short(Find(p, facts, Share)); !strings.HasPrefix(got, "found; a 2; without u [") {
		t.Error(got)
	}
}

// With facts missing or a smaller share, the search takes every fix that it takes with all facts, or
// leaves one out because of what is missing. Such an answer is as right as the others, and never "none".
func TestFindWithoutAllFacts(t *testing.T) {
	seen := map[string]int{}
	for seed := range uint64(4000) {
		r := rand.New(rand.NewPCG(seed, 14))
		w := makeWorld(r)
		p := w.problem()
		full := Find(p, w, Share)
		var hidden []string
		for _, name := range []string{"a", "b", "c", "d"} {
			for _, key := range []string{name, name + "@1", name + "@2", name + "@3", name + "@4"} {
				if r.IntN(12) == 0 {
					hidden = append(hidden, key)
				}
			}
		}
		for kind, got := range map[string]model.PinSet{
			"facts": Find(p, partial{w, func(key string) bool { return slices.Contains(hidden, key) }}, Share),
			"tries": Find(p, w, Limits{Tries: 1 + r.IntN(12), Reads: Share.Reads}),
			"reads": Find(p, w, Limits{Tries: Share.Tries, Reads: 1 + r.IntN(8)}),
		} {
			limited := slices.ContainsFunc(got.LeftOut, func(l model.PinLeftOut) bool { return slices.Contains(madeUnknown, l.Reason) })
			if message := w.check(p, got, false); message != "" || !limited && !slices.EqualFunc(got.LeftOut, full.LeftOut, func(a, b model.PinLeftOut) bool { return a.Package == b.Package }) {
				t.Fatalf("seed %d, %s, hidden %v: %s\n%+v\n%+v\n%+v", seed, kind, hidden, message, got, full, w)
			}
			seen[fmt.Sprintf("%s %s, limited %v", kind, got.Status, limited)]++
		}
	}
	for _, kind := range []string{"facts", "tries", "reads"} {
		for _, end := range []string{"found, limited true", "not_known, limited true", "found, limited false", "none, limited false"} {
			if seen[kind+" "+end] < 50 {
				t.Errorf("%s %s: only %d of the made-up projects", kind, end, seen[kind+" "+end])
			}
		}
	}
}
