package mavenplan

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"example.test/resolver/maven"
	"example.test/resolver/mavenproject"
	"example.test/resolver/mavenversion"
)

// table is ReleaseFacts and AdvisoryFacts written by hand.
type table struct {
	releases map[string]string // the versions of a package, from the oldest, one day apart
	affected map[string]string // a range for each affected package
	unread   map[string]bool   // name@version, or a name, whose advisories are not known
	dates    map[string]string // name@version to a day, where the order of the list is not the order in time
	asked    int
}

var firstDay = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

var errOffline = errors.New("no answer")

func (f *table) Releases(_ context.Context, name string) ([]string, error) {
	f.asked++
	if f.releases[name] == "unreadable" {
		return nil, errOffline
	}
	return strings.Fields(f.releases[name]), nil
}

func (f *table) Published(_ context.Context, name, version string) (time.Time, bool, error) {
	f.asked++
	if day, ok := f.dates[name+"@"+version]; ok {
		at, err := time.Parse(time.DateOnly, day)
		return at, err == nil, nil
	}
	i := slices.Index(strings.Fields(f.releases[name]), version)
	return firstDay.AddDate(0, 0, max(i, 0)), true, nil
}

func (f *table) Affecting(_ context.Context, name, version string) ([]string, bool, error) {
	f.asked++
	if f.unread[name] || f.unread[name+"@"+version] {
		return nil, false, nil
	}
	if f.affected[name] == "" {
		return nil, true, nil
	}
	matched, understood := mavenversion.MatchRange(version, f.affected[name])
	if !understood {
		return nil, false, fmt.Errorf("range %q", f.affected[name])
	}
	if matched {
		return []string{"CVE-" + name[strings.Index(name, ":")+1:]}, true, nil
	}
	return nil, true, nil
}

// setup is one project with everything that a plan of it needs.
type setup struct {
	files    map[string][]byte
	registry maven.Registry
	facts    *table
	policy   Policy
	budget   Budget
}

func newSetup(files map[string][]byte, registry maven.Registry, facts *table) *setup {
	return &setup{files, registry, facts, Policy{Now: firstDay.AddDate(5, 0, 0), MinimumAge: 24 * time.Hour}, Budget{Trials: 200, Time: time.Minute}}
}

func (s *setup) project(t *testing.T) mavenproject.Project {
	t.Helper()
	projects, unread := mavenproject.Discover(s.files)
	if len(projects) != 1 || len(unread) > 0 {
		t.Fatalf("projects %+v, unread %v", projects, unread)
	}
	return projects[0]
}

// plan makes the plan and checks what holds for every plan.
func (s *setup) plan(t *testing.T) Result {
	t.Helper()
	r, err := Plan(t.Context(), s.registry, s.files, s.project(t), Facts{s.facts, s.facts}, s.policy, s.budget)
	if err != nil {
		t.Fatal(err)
	}
	s.holds(t, r)
	return r
}

// holds checks the promises of a plan: a replay from the encoded record gives the same bytes and
// asks nothing, the changes give in the files what the plan says, and every cleared copy is clear
// in the resolution of the whole.
func (s *setup) holds(t *testing.T, r Result) {
	t.Helper()
	data := encoded(t, r)
	var saved Result
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	before := s.facts.asked
	again, err := Replay(t.Context(), saved.Asked)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !bytes.Equal(encoded(t, again), data) {
		t.Errorf("the replay gives another plan\n%s\nand not\n%s", encoded(t, again), data)
	}
	if s.facts.asked != before {
		t.Error("the replay asked for facts")
	}
	if r.Spent.Trials > s.budget.Trials {
		t.Errorf("%d trials of %d", r.Spent.Trials, s.budget.Trials)
	}
	if c := r.Counts; c.Inside+c.OnlyAcross+c.Left != c.Aims || c.Inside != len(clearedBy(r.Inside.Changes)) {
		t.Errorf("the counts do not add up: %+v", c)
	}
	// No step of the first part leaves a major line.
	for _, c := range r.Inside.Changes {
		if len(c.Crosses) > 0 || c.Breaking {
			t.Errorf("a step of the first part crosses a major line: %+v", c.Crosses)
		}
	}
	s.partHolds(t, r, r.Inside)
	if r.Across != nil {
		if sameRows(r.Inside.Changes, r.Across.Changes) {
			t.Error("the second part is the first part again")
		}
		s.partHolds(t, r, *r.Across)
	}
}

func sameRows(a, b []Change) bool {
	return slices.EqualFunc(a, b, func(a, b Change) bool { return reflect.DeepEqual(a.Edits(), b.Edits()) })
}

// partHolds checks one part: its rows alone give the project of its look, every copy that it
// clears is clear there, and every affected aim that it does not clear is named as open.
func (s *setup) partHolds(t *testing.T, r Result, part Part) {
	t.Helper()
	if len(part.Changes) == 0 && len(part.Forced) == 0 {
		return
	}
	look := r.Asked.Looks[part.Look]
	if !look.Whole || look.Failed != "" || len(look.Moved) != 0 {
		t.Fatalf("the look of the part is not the whole part: %+v", look)
	}
	installed := s.installed(t, part, false)
	end, err := End(r.Asked, part.Look)
	if err != nil {
		t.Fatal(err)
	}
	for _, versions := range installed {
		slices.Sort(versions)
	}
	for _, versions := range end {
		slices.Sort(versions)
	}
	if !maps.EqualFunc(installed, end, func(a, b []string) bool { return slices.Equal(a, b) }) {
		t.Errorf("the rows give %v and the look of the part has %v", installed, end)
	}
	// No row of a step with companions changes nothing: without it the project resolves to
	// something else.
	var before []Edit
	for _, c := range part.Changes {
		step := c.Edits()
		with := s.resolved(t, false, slices.Concat(before, step)...)
		for i := range step {
			if len(step) == 1 {
				break
			}
			without := s.resolved(t, false, slices.Concat(before, step[:i], step[i+1:])...)
			if maps.EqualFunc(with, without, func(a, b []string) bool { return slices.Equal(a, b) }) {
				t.Errorf("the row %s %s > %s changes nothing", step[i].Section, step[i].Name, step[i].To)
			}
		}
		before = append(before, step...)
	}
	open := map[Copy]bool{}
	for _, o := range part.Open {
		open[o.Copy] = true
	}
	cleared := map[Copy]bool{}
	for _, c := range slices.Concat(part.Changes, part.Forced) {
		for _, k := range c.Clears {
			cleared[k.Copy] = true
			if open[k.Copy] {
				t.Errorf("%v is cleared and open", k.Copy)
			}
		}
	}
	for c, versions := range installed {
		for _, version := range versions {
			ids, known, _ := s.facts.Affecting(t.Context(), c.Package, version)
			if s.policy.Aims != nil && !slices.Contains(s.policy.Aims, c) {
				continue // affected and no aim
			}
			if len(ids) > 0 && !open[c] || !known && cleared[c] {
				t.Errorf("%v has %s with %v, known %v", c, version, ids, known)
			}
		}
	}
}

// installed applies a part and resolves every module without the planner. modules says that the
// modules of the project are listed among the packages; they are no copies of a plan.
func (s *setup) installed(t *testing.T, part Part, modules bool) map[Copy][]string {
	t.Helper()
	return s.resolved(t, modules, part.Edits()...)
}

// resolved makes changes from their rows and resolves every module without the planner.
func (s *setup) resolved(t *testing.T, modules bool, edits ...Edit) map[Copy][]string {
	t.Helper()
	files, err := ApplyEdits(s.files, edits...)
	if err != nil {
		t.Fatal(err)
	}
	inventory, outcome := mavenproject.Resolve(t.Context(), s.registry, files, s.project(t))
	if !outcome.KeepsLibraries() {
		t.Fatal(outcome.Reason)
	}
	own := map[string]bool{}
	for _, m := range inventory.Modules {
		own[m.Name+"@"+m.Version] = true
	}
	found := map[Copy][]string{}
	for _, m := range inventory.Modules {
		for _, p := range m.Packages {
			if c := (Copy{m.Path, p.Name}); modules || !own[p.Name+"@"+p.Version] {
				found[c] = append(found[c], p.Version)
			}
		}
	}
	return found
}

func encoded(t *testing.T, r Result) []byte {
	t.Helper()
	data, err := Encode(r)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// lines writes the rows of a plan in short: the change, then the copies that it clears. The rows
// of the second part begin with "across:".
func lines(r Result) []string {
	result := partLines(r.Inside, "")
	if r.Across != nil {
		result = append(result, partLines(*r.Across, "across: ")...)
	}
	return result
}

func partLines(part Part, prefix string) []string {
	short := func(c Copy) string { return c.Module + " " + c.Package[strings.Index(c.Package, ":")+1:] }
	result := []string{}
	for _, c := range part.Changes {
		var clears []string
		for _, k := range c.Clears {
			clears = append(clears, short(k.Copy))
		}
		from := ""
		if c.From != "" {
			from = c.From + " "
		}
		with := ""
		for _, e := range c.Companions {
			with += fmt.Sprintf(" with %s > %s (%s)", e.Name, e.To, e.Companion)
		}
		result = append(result, fmt.Sprintf("%s%s %s %s %s %s> %s%s: %s", prefix, c.Action, c.Manifest, c.Section, c.Name, from, c.To, with, strings.Join(clears, ", ")))
	}
	for _, c := range part.Forced {
		result = append(result, fmt.Sprintf("%sforced %s %s %s > %s: %d misfits", prefix, c.Action, c.Section, c.Name, c.To, len(c.Misfits)))
	}
	for _, o := range part.Open {
		result = append(result, prefix+"open "+short(o.Copy)+": "+o.Reason)
	}
	return result
}

func wantLines(t *testing.T, r Result, want ...string) {
	t.Helper()
	if got := lines(r); !slices.Equal(got, want) {
		t.Errorf("the plan is\n%s\nand not\n%s\ntried %+v", strings.Join(got, "\n"), strings.Join(want, "\n"), r.Tried)
	}
}

// mavenCase reads a project whose changes real Maven resolved.
func mavenCase(t *testing.T, name string, facts *table) *setup {
	t.Helper()
	files := map[string][]byte{}
	project := os.DirFS(filepath.Join(editsDir, name, "before", "project"))
	err := fs.WalkDir(project, ".", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			files[path], err = fs.ReadFile(project, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	saved, err := os.Open(filepath.Join("..", "maven", "testdata", "cases", "documents.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer saved.Close()
	registry, err := maven.ReadSavedRegistry(saved)
	if err != nil {
		t.Fatal(err)
	}
	return newSetup(files, registry, facts)
}

var editsDir = filepath.Join("..", "maven", "testdata", "edits")

// library is a registry written by hand: "g.a:a:1" to the packages it needs, "g.b:b:2 g.c:c:1". A name
// with an exclamation mark is a POM whose needs are managed versions: a parent or a BOM.
func library(packages map[string]string) maven.SavedRegistry {
	saved := maven.SavedRegistry{}
	for id, needs := range packages {
		id, bom := strings.CutSuffix(id, "!")
		var body strings.Builder
		for need := range strings.FieldsSeq(needs) {
			body.WriteString(dependency(need))
		}
		deps := "<dependencies>" + body.String() + "</dependencies>"
		if bom {
			deps = "<packaging>pom</packaging><dependencyManagement>" + deps + "</dependencyManagement>"
		}
		p := strings.Split(id, ":")
		text := "<project><modelVersion>4.0.0</modelVersion>" + coordinates(id) + deps + "</project>"
		saved[maven.ReleaseDocument(p[0]+":"+p[1], p[2])] = &text
	}
	return saved
}

func coordinates(id string) string {
	p := strings.Split(id, ":")
	text := "<groupId>" + p[0] + "</groupId><artifactId>" + p[1] + "</artifactId>"
	if len(p) > 2 {
		text += "<version>" + p[2] + "</version>"
	}
	return text
}

func dependency(id string) string { return "<dependency>" + coordinates(id) + "</dependency>" }

// app is a pom.xml of the project with these sections.
func app(sections ...string) map[string][]byte {
	return map[string][]byte{"pom.xml": []byte("<project>\n<modelVersion>4.0.0</modelVersion>\n<groupId>t</groupId>\n<artifactId>app</artifactId>\n<version>1</version>\n" +
		strings.Join(sections, "\n") + "\n</project>\n")}
}

func needs(ids ...string) string {
	text := "<dependencies>"
	for _, id := range ids {
		text += dependency(id)
	}
	return text + "</dependencies>"
}

func parent(id string) string { return "<parent>" + coordinates(id) + "<relativePath/></parent>" }

func manages(ids ...string) string {
	return "<dependencyManagement>" + needs(ids...) + "</dependencyManagement>"
}
