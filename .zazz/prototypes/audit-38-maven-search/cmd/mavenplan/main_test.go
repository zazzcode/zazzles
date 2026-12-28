package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.test/resolver/maven"
	"example.test/resolver/mavenplan"
	"example.test/resolver/mavenversion"
)

var update = flag.Bool("update", false, "write the golden plan.md")

const codec = "commons-codec:commons-codec"

// facts are made up: lists of releases, and the version from which a package is clear.
type facts struct{ releases, clearFrom map[string]string }

func (f facts) Releases(_ context.Context, name string) ([]string, error) {
	return strings.Fields(f.releases[name]), nil
}

func (f facts) Published(context.Context, string, string) (time.Time, bool, error) {
	return time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), true, nil
}

func (f facts) Affecting(_ context.Context, name, version string) ([]string, bool, error) {
	if from, ok := f.clearFrom[name]; ok && mavenversion.Compare(version, from) < 0 {
		return []string{"GHSA-made-up_1", "GHSA-made-up_2"}, true, nil
	}
	return nil, name != "org.slf4j:slf4j-api", nil
}

func planningOf(t *testing.T, f facts, stdout *bytes.Buffer) planning {
	t.Helper()
	saved, err := os.Open(filepath.Join("..", "..", "maven", "testdata", "cases", "documents.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer saved.Close()
	registry, err := maven.ReadSavedRegistry(saved)
	if err != nil {
		t.Fatal(err)
	}
	return planning{registry: registry, facts: mavenplan.Facts{Releases: f, Advisories: f}, stdout: stdout,
		policy: mavenplan.Policy{Now: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)}, budget: mavenplan.Budget{Trials: 50, Time: time.Minute}}
}

func caseDir(name string) string {
	return filepath.Join("..", "..", "maven", "testdata", "edits", name, "before", "project")
}

func read(t *testing.T, path ...string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(path...))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// The modules of this case need commons-codec in three files. One package stays open, and nothing
// is known of another.
func TestPlanOfACase(t *testing.T) {
	const core = "org.apache.httpcomponents:httpcore"
	f := facts{map[string]string{codec: "1.11 1.15", core: "4.4.13 4.4.16-beta1"}, map[string]string{codec: "1.15", core: "4.4.14"}}
	var stdout bytes.Buffer
	dir, out := t.TempDir(), t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(caseDir("modules"))); err != nil {
		t.Fatal(err)
	}
	if err := planningOf(t, f, &stdout).run(t.Context(), dir, out); err != nil {
		t.Fatal(err)
	}
	if want := "1 pom.xml: 10 vulnerable packages, 5 cleared inside the major line by 3 steps (3 changes), 5 left, 1 without an answer about advisories\n"; stdout.String() != want {
		t.Errorf("printed %q", stdout.String())
	}
	for _, name := range []string{"plan.md", "plan.json"} {
		if text := read(t, out, "1", name); strings.Contains(text, dir) || strings.Contains(text, out) {
			t.Errorf("%s names a path of this machine", name)
		}
	}
	if !strings.Contains(read(t, out, "1", "plan.json"), `"changes": [`) {
		t.Error("plan.json holds no changes")
	}
	golden(t, "modules.md", withoutSeconds(read(t, out, "1", "plan.md")))
}

// hosts answers as Maven Central and OSV do, from the saved documents.
type hosts struct {
	documents maven.Registry
	metadata  map[string]string // the releases by document
	asked     map[string]int
}

func (h hosts) RoundTrip(r *http.Request) (*http.Response, error) {
	h.asked[r.URL.Host]++
	response := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Request: r}
	text := ""
	switch path, central := strings.CutPrefix(r.URL.String(), maven.Central); {
	case central && h.metadata[path] != "":
		text = "<metadata><versioning><versions><version>" + strings.Join(strings.Fields(h.metadata[path]), "</version><version>") + "</version></versions></versioning></metadata>"
	case central:
		data, found, err := h.documents.Document(r.Context(), path)
		if err != nil {
			return nil, err
		}
		if !found {
			response.StatusCode = http.StatusNotFound
		}
		response.Header.Set("Last-Modified", "Wed, 01 Jan 2020 00:00:00 GMT")
		text = string(data)
	case r.URL.String() == "https://api.osv.dev/v1/query":
		text = `{"vulns":[{"id":"GHSA-1","aliases":["CVE-1"]},{"id":"GHSA-2","withdrawn":"2024-01-01T00:00:00Z"}]}`
	case r.URL.String() == "https://api.osv.dev/v1/querybatch":
		var body struct {
			Queries []struct {
				Package struct{ Name string }
				Version string
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			return nil, err
		}
		var results []string
		for _, q := range body.Queries {
			switch {
			case q.Package.Name == codec && q.Version == "1.11":
				results = append(results, `{"vulns":[{"id":"GHSA-1"},{"id":"GHSA-2"}]}`)
			case q.Package.Name == codec:
				results = append(results, `{"vulns":[{"id":"GHSA-2"}]}`)
			default:
				results = append(results, "{}")
			}
		}
		text = `{"results":[` + strings.Join(results, ",") + "]}"
	default:
		return nil, fmt.Errorf("%s was asked", r.URL)
	}
	response.Body = io.NopCloser(strings.NewReader(text))
	return response, nil
}

// The clients of the command together, behind a transport that is no network.
func TestConnected(t *testing.T) {
	var stdout bytes.Buffer
	saved := planningOf(t, facts{}, &stdout)
	h := hosts{saved.registry, map[string]string{"commons-codec/commons-codec/maven-metadata.xml": "1.11 1.15",
		"org/apache/httpcomponents/httpclient/maven-metadata.xml": "4.5.13 4.5.14"}, map[string]int{}}
	p := connected(h)
	p.policy, p.budget, p.stdout = mavenplan.Policy{Now: saved.policy.Now, MinimumAge: 24 * time.Hour}, saved.budget, &stdout
	out := t.TempDir()
	if err := p.run(t.Context(), caseDir("pin-transitive"), out); err != nil {
		t.Fatal(err)
	}
	if text := read(t, out, "1", "plan.md"); !strings.Contains(text, "Add `"+codec+"` with `1.15` (now `1.11`)") || !strings.Contains(text, "| GHSA-1 |") {
		t.Error(text)
	}
	if h.asked["api.osv.dev"] != 5 { // the project, httpclient, its trial, commons-codec, and one query for the records
		t.Errorf("asked %v", h.asked)
	}
}

func withoutSeconds(text string) string {
	before, after, _ := strings.Cut(text, "- Seconds: ")
	_, after, _ = strings.Cut(after, "\n")
	return before + "- Seconds: N\n" + after
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if want := read(t, path); got != want {
		t.Errorf("%s is\n%s\nand not\n%s", name, got, want)
	}
}

// Every form of a row, with texts that Markdown could read as its own.
func TestRender(t *testing.T) {
	copied := func(name string) mavenplan.Copy { return mavenplan.Copy{Module: ".", Package: name} }
	one := []string{"1.0"}
	published := time.Date(2026, 12, 25, 22, 30, 0, 0, time.UTC)
	lost := mavenplan.Setting{Value: mavenplan.Value{Name: "g:lost"}, To: "1.2", Companion: mavenplan.CompanionLostVersion}
	inside := mavenplan.Part{
		Changes: []mavenplan.Change{{
			Action: mavenplan.Raise, Manifest: "pom.xml", Section: maven.SectionDependencies, Name: "g:in", From: "1.0", To: "1.1", InUse: "1.0", Size: "minor",
			Clears:       []mavenplan.Cleared{{Copy: copied("g:in"), From: one, To: []string{"1.1"}, Advisories: []string{"I"}}},
			Alternatives: &mavenplan.Alternatives{FullCoverage: &mavenplan.Alternative{To: "2.0", Clears: 3, Refused: mavenplan.ReasonBringsAffected, Detail: "g:bad@1.0 with X"}},
			Second:       &mavenplan.Standing{Fate: mavenplan.StandsNotNeeded, Left: []mavenplan.Copy{copied("g:in")}},
		}, {
			Action: mavenplan.Raise, Manifest: "pom.xml", Section: maven.SectionParent, Name: "g:parent", From: "1.0", To: "1.9", InUse: "1.0", Size: "minor",
			Clears: []mavenplan.Cleared{{Copy: copied("g:a|b"), From: one, To: []string{"1.5"}, Advisories: []string{"A|B"}}},
			Second: &mavenplan.Standing{Fate: mavenplan.StandsWithOtherText, Step: 1, To: "2.0"},
		}, {
			Action: mavenplan.Pin, Manifest: "a|b/pom.xml", Section: maven.SectionProperties, Profile: "p", Name: "x.version", To: "r9", InUse: "r8", Size: "unknown",
			Scope: "test", Exclusions: []string{"g:y", "g:*"},
			Second: &mavenplan.Standing{Fate: mavenplan.StandsSame, Step: 2},
		}},
		Forced: []mavenplan.Change{{
			Action: mavenplan.Pin, Manifest: "pom.xml", Section: maven.SectionManagement, Name: "g:forced", To: "3.0", InUse: "1.0", Size: "major", Breaking: true,
			Crosses: []mavenplan.Crossing{{Name: "g:forced", Package: "g:forced", From: "1.0", To: "3.0"}},
			Clears:  []mavenplan.Cleared{{Copy: copied("g:forced"), From: one, To: []string{"3.0"}, Advisories: []string{"F"}}},
			Misfits: []mavenplan.Misfit{{Module: ".", From: "g:top@1.0", To: "g:forced", Kind: mavenplan.MisfitAcross, Asked: "1.0", Gets: "3.0"}},
		}},
		Misfits: mavenplan.FitCount{Start: 2, End: 3},
		Open: []mavenplan.OpenCopy{
			{Copy: copied("g:gone"), Installed: one, Planned: one, Advisories: []string{"G"}, Reason: mavenplan.ReasonNotCleared, OtherPart: 1},
			{Copy: copied("g:route"), Installed: one, Planned: one, Advisories: []string{"R"}, Reason: mavenplan.ReasonNotCleared},
		},
	}
	across := mavenplan.Part{
		Changes: []mavenplan.Change{{
			Action: mavenplan.Raise, Manifest: "pom.xml", Section: maven.SectionParent, Name: "g:parent", From: "1.0", To: "2.0", InUse: "1.0", Size: "major", Breaking: true,
			Crosses: []mavenplan.Crossing{{Name: "g:parent", Package: "g:parent", From: "1.0", To: "2.0"}, {Name: "g:pair", Package: "g:pair", From: "1.7", To: "2.0"}},
			Clears: []mavenplan.Cleared{{Copy: copied("g:a|b"), From: one, To: []string{"2.5"}, Advisories: []string{"A|B"}},
				{Copy: copied("g:gone"), From: one, To: []string{}, Advisories: []string{"G"}}},
			Moves: mavenplan.Moves{Moved: 1, Added: 2, Removed: 3,
				Breaking: []mavenplan.Move{{Copy: copied("g:far"), From: one, To: []string{"2.0"}}},
				Down:     []mavenplan.Move{{Copy: copied("g:down"), From: one, To: []string{"0.9"}}},
				Scopes:   []mavenplan.Move{{Copy: copied("g:scope"), From: one, To: one, FromScope: "test", ToScope: "compile"}}},
			Companions: []mavenplan.Edit{
				{Manifest: "pom.xml", Section: maven.SectionDependencies, Name: "g:lost", To: "1.2", Companion: mavenplan.CompanionLostVersion},
				{Manifest: "pom.xml", Section: maven.SectionProperties, Name: "held.version", From: "1.0", To: "1.4", Companion: mavenplan.CompanionHeldBelow},
				{Manifest: "pom.xml", Section: maven.SectionManagement, Name: "g:pair", To: "2.0", Companion: mavenplan.CompanionApart}},
			AddsAdvisories: []mavenplan.Worse{{Copy: copied("g:a"), Advisories: []string{"NEW-1", "NEW-2"}}},
			Alternatives:   &mavenplan.Alternatives{WithinLine: &mavenplan.Alternative{To: "1.9", Clears: 1}},
		}, {
			Action: mavenplan.Pin, Manifest: "a|b/pom.xml", Section: maven.SectionProperties, Profile: "p", Name: "x.version", To: "r9", InUse: "r8", Size: "unknown",
		}},
		Misfits: mavenplan.FitCount{Start: 2, End: 2},
		Open: []mavenplan.OpenCopy{
			{Copy: copied("g:in"), Installed: one, Planned: one, Advisories: []string{"I"}, Reason: mavenplan.ReasonFixDoesNotFit, OtherPart: 1, Release: "1.1",
				Forced: &mavenplan.ForcedRoute{Changes: []mavenplan.Setting{{Value: mavenplan.Value{Name: "g:in"}, To: "1.1"}},
					Misfits: []mavenplan.Misfit{{Module: ".", From: "g:in@1.1", To: "g:api", Kind: mavenplan.MisfitAcross, Asked: "1.1", Gets: "2.0"}}}},
			{Copy: copied("g:route"), Installed: one, Planned: one, Advisories: []string{"R"}, Reason: mavenplan.ReasonFixDoesNotFit, Release: "2.0",
				Forced: &mavenplan.ForcedRoute{Changes: []mavenplan.Setting{{Value: mavenplan.Value{Name: "g:up"}, To: "4.0"}, lost}, Clears: []mavenplan.Copy{copied("g:route"), copied("g:other")},
					Misfits: []mavenplan.Misfit{{Module: ".", From: "g:new@4.0", To: "g:api", Kind: mavenplan.MisfitBelow, Size: "major", Asked: "2.0", Gets: "1.7"}},
					Looked:  mavenplan.Looked{Releases: 40, RuledOut: 12, Tried: 6, Lowest: "3.1", Newest: "4.0"}}},
			{Copy: copied("g:many"), Installed: one, Planned: one, Advisories: []string{"M"}, Reason: mavenplan.ReasonFixManyCompanions, Detail: "g:many 1.1 with 17 companions, and a step has at most 16",
				Forced: &mavenplan.ForcedRoute{Changes: []mavenplan.Setting{{Value: mavenplan.Value{Name: "g:many"}, To: "1.1"}, lost}, Misfits: []mavenplan.Misfit{}, Clears: []mavenplan.Copy{copied("g:many")},
					Looked: mavenplan.Looked{Releases: 1, Tried: 1, Lowest: "1.1", Newest: "1.1"}}},
			{Copy: copied("g:young"), Installed: one, Planned: one, Advisories: []string{"Y"}, Reason: mavenplan.ReasonTooNew, Detail: "1.1", Published: &published, NewAdvisories: []string{"Y"}},
			{Copy: copied("g:a"), Installed: one, Planned: []string{"1.1"}, Advisories: []string{"X"}, Reason: mavenplan.ReasonBringsAffected, Detail: "<b>\n| x", Release: "1.2"},
			{Copy: copied("g:b"), Installed: one, Planned: one, Reason: mavenplan.ReasonTrialLimit},
			{Copy: copied("g:c"), Planned: one, Reason: "another_reason"},
		},
	}
	r := mavenplan.Result{
		Claim: mavenplan.Claim, Inside: inside, Across: &across, NotAimed: 4,
		Counts: mavenplan.Counts{Aims: 10, Inside: 2, OnlyAcross: 1, OnlyInside: 1, Left: 7},
		Spent:  mavenplan.Spent{Trials: 1, Documents: 1, Stopped: mavenplan.StoppedByTime, StoppedIn: "first part, pins inside the major line", Time: 1500 * time.Millisecond},
		Asked:  &mavenplan.Record{Budget: mavenplan.Budget{Time: 2 * time.Second}},
	}
	golden(t, "render.md", string(view{file: "pom.xml", gaps: "Audit could not read 1 dependency.", modules: 1, result: r, saved: 7, read: 2}.render()))
	// One part alone.
	r.Across, r.Inside.Open[0].OtherPart, r.Counts = nil, 0, mavenplan.Counts{Aims: 4, Inside: 2, Left: 2}
	golden(t, "render-one-part.md", string(view{file: "pom.xml", modules: 1, result: r}.render()))
	empty := string(view{file: "pom.xml", modules: 1}.render())
	for _, want := range []string{"**Result:** no vulnerable package.", "No change is proposed.", "## Left open\n\nNothing.", "does not say that the project compiles or runs"} {
		if !strings.Contains(empty, want) {
			t.Errorf("no %q in\n%s", want, empty)
		}
	}
}

// Each reason that the plan can give has its words.
func TestReasonsHaveWords(t *testing.T) {
	source := read(t, "..", "..", "mavenplan", "plan.go")
	found := 0
	for line := range strings.Lines(source) {
		if name, rest, ok := strings.Cut(strings.TrimSpace(line), "= \""); ok && strings.HasPrefix(name, "Reason") {
			value, _, _ := strings.Cut(rest, "\"")
			if found++; reasons[value] == "" {
				t.Errorf("no words for %s", value)
			}
		}
	}
	if found != len(reasons) {
		t.Errorf("%d reasons, %d with words", found, len(reasons))
	}
}

// One project that cannot be resolved does not hide the others, and leaves no old plan.
func TestProjectWithoutAPlan(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	if err := os.CopyFS(filepath.Join(dir, "good"), os.DirFS(caseDir("pin-transitive"))); err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string]string{
		filepath.Join(dir, "bad", "pom.xml"): "<project><artifactId>x</artifactId>", // no XML to its end
		filepath.Join(out, "1", "plan.json"): "old",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var stdout bytes.Buffer
	p := planningOf(t, facts{map[string]string{codec: "1.11 1.15"}, map[string]string{codec: "1.15"}}, &stdout)
	if err := p.run(t.Context(), dir, out); err != nil {
		t.Fatal(err)
	}
	if text := read(t, out, "1", "plan.md"); !strings.Contains(text, "There is no plan.") || !strings.Contains(text, "bad/pom.xml") {
		t.Error(text)
	}
	if _, err := os.Stat(filepath.Join(out, "1", "plan.json")); err == nil {
		t.Error("the old plan is still there")
	}
	if text := read(t, out, "2", "plan.md"); !strings.Contains(text, "1 vulnerable package, 1 cleared inside the major line by 1 step (1 change), 0 left") {
		t.Error(text)
	}
	if err := p.run(t.Context(), dir, filepath.Join(dir, "out")); err == nil {
		t.Error("the output went into the project")
	}
	if err := p.run(t.Context(), t.TempDir(), out); err == nil {
		t.Error("a directory without a pom.xml gave a plan")
	}
}

// A part of a saved plan is made from its rows alone and compared with the look of the part.
func TestApplyAPart(t *testing.T) {
	var stdout bytes.Buffer
	p := planningOf(t, facts{map[string]string{codec: "1.11 1.15"}, map[string]string{codec: "1.15"}}, &stdout)
	out := t.TempDir()
	if err := p.run(t.Context(), caseDir("pin-transitive"), out); err != nil {
		t.Fatal(err)
	}
	plan := filepath.Join(out, "1", "plan.json")
	stdout.Reset()
	applied := t.TempDir()
	if err := p.applied(t.Context(), plan, "inside", caseDir("pin-transitive"), applied); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Part inside: 1 changes of 1 steps", "every package of every module has the same version"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("no %q in %s", want, stdout.String())
		}
	}
	if text := read(t, applied, "project", "pom.xml"); !strings.Contains(text, "<version>1.15</version>") {
		t.Error(text)
	}
	// A row that was changed by hand gives another project, and the report names the package.
	edited := strings.Replace(read(t, plan), `"to": "1.15"`, `"to": "1.11"`, 1)
	other := filepath.Join(t.TempDir(), "plan.json")
	if err := os.WriteFile(other, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	if err := p.applied(t.Context(), other, "inside", caseDir("pin-transitive"), t.TempDir()); err != nil || !strings.Contains(stdout.String(), "It differs from the part's look in the record in 1 packages") ||
		!strings.Contains(stdout.String(), codec) {
		t.Errorf("%v: %s", err, stdout.String())
	}
	if err := p.applied(t.Context(), plan, "across", caseDir("pin-transitive"), t.TempDir()); err == nil || !strings.Contains(err.Error(), "no second part") {
		t.Errorf("error %v", err)
	}
	if err := p.applied(t.Context(), plan, "both", caseDir("pin-transitive"), t.TempDir()); err == nil {
		t.Error("an unknown part was applied")
	}
}
