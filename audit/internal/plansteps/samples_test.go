package plansteps

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

var update = flag.Bool("update", false, "write the saved samples again")

// bundlesVariable names a folder of bundles from which -update cuts the samples.
const bundlesVariable = "AUDIT_PLAN_BUNDLES"

// madeUp is a sample whose bundle stands in this repository.
const madeUp = "python-eol-plan"

var sampleNames = []string{"capital", "juice-shop", madeUp, "vuln-nextjs", "vuln-symfony", "vuln-yarn-berry", "vuln-yarn-classic"}

// savedSource has the facts of a project that stand in findings.json.
type savedSource struct {
	Dir            string `json:"dir"`
	Ecosystem      string `json:"ecosystem"`
	Manifest       string `json:"manifest"`
	Lockfile       string `json:"lockfile"`
	Audited        bool   `json:"audited"`
	CopiesComputed bool   `json:"copies_computed"`
	Affected       int    `json:"affected"`
}

// ofEcosystem fills the typed facts of a source. It is the one lookup by an ecosystem's name.
func ofEcosystem(s Source, name string) Source {
	s.VersionsStateLines = model.EcosystemOf(name).VersionLine
	s.Versions = model.VersionsOf(name)
	s.Ranges = map[string]model.RangeMatcher{
		"npm": npm.MatchRange, "pnpm": npm.MatchRange, "yarn": npm.MatchRange,
		"php": model.MatchComposerConstraint, "python": model.MatchPythonSpecifier,
	}[name]
	return s
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func decode[T any](t *testing.T, data []byte) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// lines writes one compact JSON value for each line, so that a difference is easy to read.
func lines[T any](t *testing.T, values ...T) []byte {
	t.Helper()
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	for _, v := range values {
		if err := encoder.Encode(v); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

// cut writes the inputs of a sample from a bundle: the rows, and of each project's candidates only
// the plan, the runtime, the groups and the reasons.
func cut(t *testing.T, bundle, dir string) {
	t.Helper()
	findings := decode[model.Findings](t, read(t, filepath.Join(bundle, "findings.json")))
	companion := decode[struct {
		Projects   []facts.ProjectCopies     `json:"projects"`
		Candidates []facts.ProjectCandidates `json:"candidates"`
	}](t, read(t, filepath.Join(bundle, "remediation.json")))
	var sources []savedSource
	for _, project := range findings.Projects {
		s := savedSource{Dir: project.Dir, Ecosystem: project.Ecosystem, Audited: project.Status == "audited"}
		s.Manifest = filepath.ToSlash(filepath.Join(project.Dir, model.EcosystemOf(project.Ecosystem).Manifest))
		if project.Lockfile != nil {
			s.Lockfile = project.Lockfile.Path
		} else if len(project.PythonInputs) > 0 {
			s.Lockfile = filepath.ToSlash(filepath.Join(project.Dir, project.PythonInputs[0].Source))
		}
		for _, copies := range companion.Projects {
			if copies.Dir != project.Dir || copies.Ecosystem != project.Ecosystem || copies.Status != "computed" {
				continue
			}
			s.CopiesComputed = true
			for _, c := range copies.Copies {
				if c.Status == "affected" {
					s.Affected++
				}
			}
		}
		for _, library := range project.Libraries {
			if !s.CopiesComputed && len(library.Advisories) > 0 {
				s.Affected++
			}
		}
		sources = append(sources, s)
	}
	var candidates []facts.ProjectCandidates
	for _, c := range companion.Candidates {
		candidates = append(candidates, facts.ProjectCandidates{Dir: c.Dir, Ecosystem: c.Ecosystem, Status: c.Status, Reasons: c.Reasons,
			Groups: c.Groups, Plan: c.Plan, Runtime: c.Runtime})
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "source.jsonl"), lines(t, sources...))
	write(t, filepath.Join(dir, "candidates.jsonl"), lines(t, candidates...))
	if rows := read(t, filepath.Join(bundle, "dependencies.jsonl")); len(rows) > 0 {
		write(t, filepath.Join(dir, "rows.jsonl"), rows)
	}
}

func jsonLines[T any](t *testing.T, data []byte) []T {
	t.Helper()
	var out []T
	for line := range bytes.Lines(data) {
		out = append(out, decode[T](t, line))
	}
	return out
}

// sample gives the sources of a saved sample, one for each project.
func sample(t *testing.T, name string) []Source {
	t.Helper()
	dir := filepath.Join("testdata", name)
	candidates := jsonLines[facts.ProjectCandidates](t, read(t, filepath.Join(dir, "candidates.jsonl")))
	var rows []digest.Record
	if data, err := os.ReadFile(filepath.Join(dir, "rows.jsonl")); err == nil {
		if rows, err = digest.Decode(data); err != nil {
			t.Fatal(err)
		}
	}
	var out []Source
	for _, saved := range jsonLines[savedSource](t, read(t, filepath.Join(dir, "source.jsonl"))) {
		s := Source{Dir: saved.Dir, Ecosystem: saved.Ecosystem, Manifest: saved.Manifest, Lockfile: saved.Lockfile, Audited: saved.Audited,
			CopiesComputed: saved.CopiesComputed, Affected: saved.Affected}
		for _, r := range rows {
			if r.Project.Dir == s.Dir && r.Project.Ecosystem == s.Ecosystem {
				s.Records = append(s.Records, r)
			}
		}
		for i, c := range candidates {
			if c.Dir == s.Dir && c.Ecosystem == s.Ecosystem {
				s.Candidates = &candidates[i]
			}
		}
		out = append(out, ofEcosystem(s, s.Ecosystem))
	}
	return out
}

// recordOf builds the record of the sources, as a caller does.
func recordOf(t *testing.T, sources ...Source) remediationplan.Record {
	t.Helper()
	var in remediationplan.Input
	for _, s := range sources {
		in.Projects = append(in.Projects, Project(s))
	}
	r, err := remediationplan.Build(in)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// planLines writes a record as a line for each project, step and unit.
func planLines(t *testing.T, r remediationplan.Record) []byte {
	t.Helper()
	var out []byte
	for _, p := range r.Projects {
		steps, units := p.Steps, p.Units
		p.Steps, p.Units = []remediationplan.Step{}, []remediationplan.Unit{}
		out = slices.Concat(out, lines(t, p), lines(t, steps...), lines(t, units...))
	}
	return out
}

func bundleOf(name string) string {
	if name == madeUp {
		return filepath.Join("..", "..", "testdata", "agent-intake", madeUp)
	}
	return filepath.Join(os.Getenv(bundlesVariable), name)
}

func TestSamplePlans(t *testing.T) {
	for _, name := range sampleNames {
		t.Run(name, func(t *testing.T) {
			if *update && os.Getenv(bundlesVariable) != "" {
				cut(t, bundleOf(name), filepath.Join("testdata", name))
			}
			got := planLines(t, recordOf(t, sample(t, name)...))
			saved := filepath.Join("testdata", name, "plan.jsonl")
			if *update {
				write(t, saved, got)
			}
			if want := read(t, saved); !bytes.Equal(got, want) {
				g, w := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
				for i := range min(len(g), len(w)) {
					if g[i] != w[i] {
						t.Fatalf("line %d\n got %s\nwant %s", i+1, g[i], w[i])
					}
				}
				t.Fatalf("%d lines, want %d", len(g), len(w))
			}
		})
	}
}

// savedPlan gives the plan of one project of a sample, by its folder.
func savedPlan(t *testing.T, name, dir string) remediationplan.Project {
	t.Helper()
	for _, s := range sample(t, name) {
		if s.Dir == dir {
			return recordOf(t, s).Projects[0]
		}
	}
	t.Fatalf("%s has no project %s", name, dir)
	return remediationplan.Project{}
}

// waiting lists the steps with a state of the runtime.
func waiting(p remediationplan.Project, state string) []string {
	var out []string
	for _, s := range p.Steps {
		if s.Runtime.State == state {
			out = append(out, s.ID)
		}
	}
	return out
}

func unit(t *testing.T, p remediationplan.Project, id string) remediationplan.Unit {
	t.Helper()
	i := slices.IndexFunc(p.Units, func(u remediationplan.Unit) bool { return u.ID == id })
	if i < 0 {
		t.Fatalf("no unit %s", id)
	}
	return p.Units[i]
}

// beside checks that a raise stands on the unit of the tests and nothing stands on it.
func beside(t *testing.T, p remediationplan.Project, id string) {
	t.Helper()
	if u := unit(t, p, id); u.Parent != remediationplan.UnitTests || slices.ContainsFunc(p.Units, func(o remediationplan.Unit) bool { return o.Parent == id }) {
		t.Errorf("%s does not stand beside: %+v", id, p.Units)
	}
}

func same(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

// counted gives what a place clears: by ordinary steps, and by forced versions.
func counted(p remediationplan.Project, place string) string {
	for _, part := range p.Parts {
		if part.Place == place {
			return value(part.Clears) + "+" + value(part.ForcedClears)
		}
	}
	return ""
}

// The facts for which each sample was chosen, in words. They were read off the bundles and not off
// the saved plans.
func TestSamplesShowTheirFacts(t *testing.T) {
	const common, optionB = remediationplan.PlaceCommon, remediationplan.PlaceOptionB
	t.Run("juice-shop", func(t *testing.T) {
		p := savedPlan(t, "juice-shop", ".")
		same(t, "shape", p.Shape, remediationplan.ShapeMigrationOnTop)
		same(t, "waits for the raise", waiting(p, remediationplan.RuntimeNeeded), []string{"dep:package.json:sanitize-html"})
		same(t, "on the raise", unitOf(t, p, "dep:package.json:sanitize-html").Parent, "runtime:node")
		same(t, "the raise stands on", unit(t, p, "runtime:node").Parent, optionB)
		same(t, "common clears", counted(p, common), "33+3")
		same(t, "Option B clears", counted(p, optionB), "5+10")

		p = savedPlan(t, "juice-shop", "frontend")
		same(t, "shape", p.Shape, remediationplan.ShapeMigrationOnTop)
		same(t, "ws needs", stepOf(t, p, "pkg:frontend:refresh:ws").Needs, []string{"dep:frontend/package.json:ethers"})
		same(t, "Option B", unit(t, p, optionB).Steps, []string{"dep:frontend/package.json:ethers", "pkg:frontend:refresh:ws"})
		same(t, "waits for the raise", len(waiting(p, remediationplan.RuntimeNeeded)), 0)
		beside(t, p, "runtime:node")
		same(t, "common clears", counted(p, common), "5+3")
		same(t, "Option B clears", counted(p, optionB), "1+1")
	})
	t.Run("vuln-nextjs", func(t *testing.T) {
		p := savedPlan(t, "vuln-nextjs", ".")
		same(t, "next in one manifest", stepOf(t, p, "dep:targets/react2shell/package.json:next").Place, common)
		same(t, "next in the other", stepOf(t, p, "dep:package.json:next").Place, optionB)
		postcss, minimatch := stepOf(t, p, "pkg:.:override:postcss"), stepOf(t, p, "pkg:.:override:minimatch")
		same(t, "postcss", []string{postcss.Forced, postcss.Place}, []string{remediationplan.ForcedYes, common})
		same(t, "minimatch", []string{minimatch.Forced, minimatch.Place}, []string{remediationplan.ForcedYes, optionB})
		same(t, "sharp", stepOf(t, p, "dep:targets/react2shell/package.json:next").Moves[1],
			remediationplan.Move{Name: "sharp", From: "0.33.5", To: "0.35.5", Line: remediationplan.LineLeaves})
		for _, s := range p.Steps {
			same(t, "commands of "+s.ID, len(s.Commands), 0)
		}
		same(t, "common clears", counted(p, common), "4+2")
		same(t, "Option B clears", counted(p, optionB), "3+1")
	})
	t.Run("capital", func(t *testing.T) {
		p := savedPlan(t, "capital", "frontend")
		beside(t, p, "runtime:node")
		same(t, "steps", len(p.Steps), 74)
		same(t, "not verified", len(waiting(p, remediationplan.RuntimeNotVerified)), 67)
		same(t, "cleared", value(p.Ends[0].Cleared), "90")
		p = savedPlan(t, "capital", ".")
		same(t, "no plan", p.NoPlan.Reason, remediationplan.NoPlanPinsWithoutOrder)
		same(t, "affected", value(p.Affected)+" "+p.Affected.Of, "3 packages")
	})
	t.Run("vuln-symfony", func(t *testing.T) {
		p := savedPlan(t, "vuln-symfony", ".")
		same(t, "source and shape", []string{p.Source, p.Shape}, []string{remediationplan.SourcePlanActions, remediationplan.ShapeOneStack})
		for _, s := range p.Steps {
			same(t, "count of "+s.ID, value(s.Clears), "open")
		}
		same(t, "the part", value(p.Parts[0].Clears)+" "+p.Parts[0].Clears.Of+" "+p.Parts[0].Clears.Basis, "23 packages evaluated")
		same(t, "affected", value(p.Affected), "30")
		beside(t, p, "runtime:php")
		same(t, "not verified", waiting(p, remediationplan.RuntimeNotVerified),
			[]string{"child-refresh:egulias/email-validator", "child-refresh:symfony/polyfill-intl-idn"})
		same(t, "waits for the raise", len(waiting(p, remediationplan.RuntimeNeeded)), 0)
	})
	for _, name := range []string{"vuln-yarn-berry", "vuln-yarn-classic"} {
		t.Run(name, func(t *testing.T) {
			p := savedPlan(t, name, ".")
			same(t, "removals", unit(t, p, remediationplan.UnitRemovals).Steps, []string{"dep:packages/web/package.json:node-serialize"})
			parser := stepOf(t, p, "dep:packages/shared/package.json:cookie-parser")
			same(t, "cookie-parser", []string{parser.Place, parser.Line}, []string{common, remediationplan.LineInside})
			same(t, "cookie", parser.Moves[1], remediationplan.Move{Name: "cookie", From: "0.4.1", To: "0.7.2", Line: remediationplan.LineLeaves})
			var files []string
			for _, e := range stepOf(t, p, "dep:packages/web/package.json:json5").Edits {
				files = append(files, e.File)
			}
			same(t, "manifests of json5", files, []string{"packages/web/package.json", "packages/api/package.json"})
		})
	}
	t.Run(madeUp, func(t *testing.T) {
		p := savedPlan(t, madeUp, ".")
		same(t, "option and shape", []string{p.OptionA, p.Shape}, []string{remediationplan.OptionANotStated, remediationplan.ShapeOneStack})
		same(t, "above the raise", len(unit(t, p, "common-on-runtime").Steps), 2)
		same(t, "on what", unit(t, p, "common-on-runtime").Parent, "runtime:python")
		same(t, "below it", unit(t, p, unit(t, p, "runtime:python").Parent).Steps, []string{"range-refresh:uv.lock#zz-easy@1.0.0:2"})
	})
}

func TestSwappingTheEcosystemLabelChangesNoResult(t *testing.T) {
	made := &project{}
	made.do(upgrade("big", "2.0.0", "r"), refresh("child", "1.0.0@child", "1.2.0", "r"))
	made.leave("override", "pressed", "1.0.0@pressed", "2.0.0", library("x", "^1.0.0"))
	made.set(digest.ClassRefresh, member("child", "1.2.0", "1.0.0@child"))
	made.add(row("small", digest.ClassBump, "1.0.1", "patch"), row("big", digest.ClassMajor, "2.0.0", "major"))
	made.set(digest.ClassOverride, member("pressed", "2.0.0", "1.0.0@pressed"))
	sources := []Source{made.source(), made.withoutRows()}
	for _, name := range sampleNames {
		sources = append(sources, sample(t, name)...)
	}
	labels := []string{"npm", "python", "php", "in-no-table", ""}
	for _, s := range sources {
		want := recordOf(t, s)
		for _, label := range labels {
			other := s
			other.Ecosystem, other.Records = label, slices.Clone(s.Records)
			for i := range other.Records {
				other.Records[i].Project.Ecosystem = label
			}
			candidates := s.Candidates
			if candidates != nil {
				copied := *candidates
				copied.Ecosystem = label
				other.Candidates = &copied
			}
			got := recordOf(t, other)
			if got.Projects[0].Ecosystem != label {
				t.Errorf("label %q", got.Projects[0].Ecosystem)
			}
			got.Projects[0].Ecosystem = s.Ecosystem
			if string(planLines(t, got)) != string(planLines(t, want)) {
				t.Errorf("project %s of %s changes with the label %q", s.Dir, s.Ecosystem, label)
			}
		}
	}
	// The control: the fact that the label must not stand for does change the result.
	if p := planned(t, made.source()); p.Shape != remediationplan.ShapeMigrationOnTop || p.OptionA != remediationplan.OptionADerived {
		t.Errorf("with lines: %s, %s", p.Shape, p.OptionA)
	}
	switched := made.source()
	switched.VersionsStateLines = false
	p := planned(t, switched)
	if p.Shape != remediationplan.ShapeOneStack || p.OptionA != remediationplan.OptionANotStated {
		t.Errorf("without lines: %s, %s", p.Shape, p.OptionA)
	}
}

func TestStepSaysWhatItMoves(t *testing.T) {
	s := stepOf(t, planned(t, sample(t, "vuln-nextjs")[0]), "dep:targets/react2shell/package.json:next")
	var names []string
	for _, m := range s.Moves {
		names = append(names, m.Name)
	}
	if !slices.Equal(names, []string{"next", "sharp"}) || !says(s, "moves", remediationplan.ReasonPackageManagerDecides) {
		t.Errorf("moves %v, open %+v", names, s.Open)
	}
}

func TestWhatIsInstalledAfter(t *testing.T) {
	for _, name := range sampleNames {
		for _, s := range sample(t, name) {
			for _, step := range recordOf(t, s).Projects[0].Steps {
				after := step.InstalledAfter
				if after.Form != remediationplan.InstalledLockfile || after.File == "" || after.File != s.Lockfile || after.Digest != "" ||
					!says(step, "installed_after.digest", remediationplan.ReasonPackageManagerDecides) {
					t.Errorf("%s, step %s: %+v, open %+v", name, step.ID, after, step.Open)
				}
			}
		}
	}
	p := &project{}
	p.add(row("x", digest.ClassBump, "1.0.1", "patch"))
	s := p.source()
	s.Lockfile = ""
	if step := planned(t, s).Steps[0]; !says(step, "installed_after.file", remediationplan.ReasonValueNotRead) {
		t.Errorf("open %+v", step.Open)
	}
}

// The schema is a draft until it is published, so it stands with the package that owns the record.
func TestRecordFitsTheDraftSchema(t *testing.T) {
	shared := filepath.Join("..", "..", "..", "internal", "remediationplan", "testdata")
	draft, err := schema.Compile(read(t, filepath.Join(shared, "zazzles.audit.remediation-plan.v1.schema.json")))
	if err != nil {
		t.Fatal(err)
	}
	valid := func(name string, document []byte) {
		t.Helper()
		if err := draft.Validate(document, schema.Current); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	records, err := filepath.Glob(filepath.Join(shared, "records", "*.json"))
	if err != nil || len(records) != 5 {
		t.Fatalf("records %v, %v", records, err)
	}
	for _, path := range records {
		valid(path, read(t, path))
	}
	for _, name := range sampleNames {
		encoded, err := remediationplan.Encode(recordOf(t, sample(t, name)...))
		if err != nil {
			t.Fatal(err)
		}
		valid(name, encoded)
		// The control: a word that is in no closed set is refused.
		if draft.Validate(bytes.Replace(encoded, []byte(`"shape":"`), []byte(`"shape":"no_`), 1), schema.Current) == nil {
			t.Errorf("%s: a shape that is not known is accepted", name)
		}
	}
}

// The samples are public. Nothing in them may come from the machine on which they were made.
func TestSamplesNameNoLocalPath(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "*", "*"))
	if err != nil || len(files) < len(sampleNames) {
		t.Fatalf("samples %v, %v", files, err)
	}
	for _, path := range files {
		for _, local := range []string{"/Users/", "/home/", `\\Users\\`, "/private/", "/tmp/"} {
			if bytes.Contains(read(t, path), []byte(local)) {
				t.Errorf("%s names a path with %s", path, local)
			}
		}
	}
}
