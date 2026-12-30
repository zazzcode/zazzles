package remediationplan

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const lookAfter = "the difference after the step"

func ptr[T any](v T) *T { return &v }

func credit(n int) Count { return Count{Value: &n, Of: OfAffectedCopies, Basis: BasisCredited} }

func judged(n int) Count { return Count{Value: &n, Of: OfAffectedCopies, Basis: BasisEvaluated} }

func openCount(look string) Count {
	return Count{Of: OfAffectedCopies, Basis: BasisNotKnown,
		Open: &Open{About: "clears", Reason: ReasonCountNotWorkedOut, Look: look}}
}

// step is an ordinary step inside its line that writes the value with its own
// name and is credited with one copy.
func step(id string, change ...func(*Step)) Step {
	s := Step{
		ID: id, Source: "row of " + id, Kind: KindChange, Name: id, Forced: ForcedNo, Line: LineInside,
		Edits:          []Edit{{File: "wanted.txt", Value: id, Before: "1.0.0", After: "1.0.1", Target: "1.0.1"}},
		Moves:          []Move{{Name: id, From: "1.0.0", To: "1.0.1", Line: LineInside}},
		InstalledAfter: InstalledAfter{Form: InstalledPackageDigest, Digest: "d-" + id},
		Runtime:        StepRuntime{State: RuntimeMet},
		Clears:         credit(1),
	}
	for _, c := range change {
		c(&s)
	}
	return s
}

func needs(ids ...string) func(*Step) { return func(s *Step) { s.Needs = ids } }

func leaves(s *Step) { s.Line = LineLeaves }

// forced makes a step a forced version. All its edits are of entries that force one.
func forced(s *Step) {
	s.Forced = ForcedYes
	for i := range s.Edits {
		s.Edits[i].Forces = true
	}
}

// notRead makes it one of which nobody knows whether a library accepts it, and says so.
func notRead(s *Step) {
	forced(s)
	s.Forced = ForcedNotKnown
	says("forced", ReasonRangeNotRead)(s)
}

func removes(s *Step) {
	s.Kind, s.Line = KindRemove, LineNoValue
	s.Edits = []Edit{{File: "wanted.txt", Value: s.ID, Removes: true, Before: "1.0.0"}}
}

func waits(s *Step) { s.Runtime = StepRuntime{State: RuntimeNeeded, Runtime: "engine", Requires: "17"} }

func writes(edits ...Edit) func(*Step) { return func(s *Step) { s.Edits = edits } }

func says(about, reason string) func(*Step) {
	return func(s *Step) { s.Open = append(s.Open, Open{About: about, Reason: reason, Look: "row of " + s.ID}) }
}

func plan(steps ...Step) PlanInput {
	sum := 0
	for _, s := range steps {
		if s.Clears.Value != nil {
			sum += *s.Clears.Value
		}
	}
	return PlanInput{Steps: steps, Cleared: credit(sum)}
}

func engine() Runtime {
	return Runtime{ID: "engine", Name: "engine", Change: ChangeRaise, Line: "11", LineStatus: StatusEOL, TargetLine: "17",
		PublisherStatus: StatusUnknown, Source: "row of engine",
		Open: []Open{{About: "publisher", Reason: ReasonPublisherNotRead, Look: "the images of the project"}}}
}

// project has one plan whose versions state lines, so Option A is read off it.
func project(steps ...Step) ProjectInput {
	return ProjectInput{Dir: ".", Ecosystem: "made-up", Source: SourceRows, VersionsStateLines: true,
		Affected: judged(20), Plan: plan(steps...)}
}

func withEngine(in ProjectInput) ProjectInput {
	in.Runtimes = append(in.Runtimes, engine())
	return in
}

func withOptionA(in ProjectInput, steps ...Step) ProjectInput {
	in.Source, in.OptionA = SourcePlanner, ptr(plan(steps...))
	return in
}

// build gives the record of the projects.
func build(t *testing.T, projects ...ProjectInput) Record {
	t.Helper()
	return built(t, Input{Projects: projects})
}

// built holds for every record that a test makes: the table of shapes and
// places, the counts worked out a second time, and that Build leaves the
// caller's input as it was.
func built(t *testing.T, in Input) Record {
	t.Helper()
	before := inJSON(t, in)
	r, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	if after := inJSON(t, in); after != before {
		t.Errorf("Build changed its input\nbefore %s\nafter  %s", before, after)
	}
	for _, p := range r.Projects {
		checkShapeTable(t, p)
		from := slices.IndexFunc(in.Projects, func(i ProjectInput) bool { return i.Dir == p.Dir && i.Ecosystem == p.Ecosystem })
		checkCounts(t, in.Projects[from], p)
	}
	return r
}

func inJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func planned(t *testing.T, in ProjectInput) Project {
	t.Helper()
	p := build(t, in).Projects[0]
	if p.NoPlan != nil {
		t.Fatalf("no plan: %+v", *p.NoPlan)
	}
	return p
}

// refused builds a project that a rule refuses, and checks that nothing of its
// plan is left.
func refused(t *testing.T, in ProjectInput, check, look string) {
	t.Helper()
	p := build(t, in).Projects[0]
	if p.NoPlan == nil {
		t.Fatalf("not refused, units %v", tree(p))
	}
	if p.NoPlan.About != check || p.NoPlan.Reason != NoPlanNotPlaced || !strings.Contains(p.NoPlan.Look, look) {
		t.Errorf("refused with %+v, want about %q and a look that names %q", *p.NoPlan, check, look)
	}
	if !strings.HasPrefix(p.NoPlan.Look, "project "+in.Dir+", ") {
		t.Errorf("look %q does not name the project", p.NoPlan.Look)
	}
	if len(p.Steps)+len(p.Parts)+len(p.Units)+len(p.Ends)+len(p.WrittenByBoth) != 0 || p.Shape != ShapeNone || p.OptionA != "" {
		t.Errorf("a refused project still has a plan: %+v", p)
	}
}

// tree gives a line for each unit: its ID, what it stands on, its steps, its marks.
func tree(p Project) []string {
	var lines []string
	for _, u := range p.Units {
		line := u.ID
		if u.Parent != "" {
			line += " on " + u.Parent
		}
		if len(u.Steps) > 0 {
			line += ": " + strings.Join(u.Steps, " ")
		}
		if len(u.Marks) > 0 {
			line += " [" + strings.Join(u.Marks, " ") + "]"
		}
		lines = append(lines, line)
	}
	return lines
}

func wantTree(t *testing.T, p Project, want ...string) {
	t.Helper()
	if got := tree(p); !slices.Equal(got, want) {
		t.Errorf("units\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

// places gives "id place" for each step, in the order of the record.
func places(p Project) []string {
	var out []string
	for _, s := range p.Steps {
		out = append(out, s.ID+" "+s.Place)
	}
	return out
}

func wantPlaces(t *testing.T, p Project, want ...string) {
	t.Helper()
	if got := places(p); !slices.Equal(got, want) {
		t.Errorf("places %v, want %v", got, want)
	}
}

// checkShapeTable holds the table that says in which places the ordinary steps
// and the forced versions of each shape stand.
func checkShapeTable(t *testing.T, p Project) {
	t.Helper()
	ordinary, forced := map[string]bool{}, map[string]bool{}
	for _, s := range p.Steps {
		if s.Forced == ForcedNo {
			ordinary[s.Place] = true
		} else {
			forced[s.Place] = true
		}
	}
	common, a, b := ordinary[PlaceCommon], ordinary[PlaceOptionA], ordinary[PlaceOptionB]
	holds := false
	switch p.Shape {
	case ShapeOneStack:
		holds = !a && !b && !forced[PlaceOptionA] && !forced[PlaceOptionB] && len(p.Steps) > 0
	case ShapeMigrationOnTop:
		holds = common && !a && b
	case ShapeMigrationAlone:
		holds = !common && !a && b
	case ShapeFork:
		holds = a && b
	case ShapeNone:
		holds = len(p.Steps) == 0 && p.NoPlan != nil
	}
	if forced[PlaceOptionA] && p.OptionA != OptionAEvaluated {
		holds = false
	}
	if !holds {
		t.Errorf("shape %s (%s) with ordinary steps in %v and forced versions in %v", p.Shape, p.OptionA, ordinary, forced)
	}
}

var handRecords = []string{"F1", "F2", "M1", "M2", "N"}

func encoded(t *testing.T, r Record) string {
	t.Helper()
	data, err := Encode(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// handRecord reads a record that a person wrote. It is refused when it has a
// field that the types do not have, or leaves out one that is always written.
func handRecord(t *testing.T, name string) Record {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "records", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var r Record
	if err := decoder.Decode(&r); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		t.Fatalf("%s has more than one document", name)
	}
	var file bytes.Buffer
	if err := json.Compact(&file, data); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSuffix(encoded(t, r), "\n"); got != file.String() {
		t.Fatalf("%s does not have the saved form\nfile    %s\nencoded %s", name, file.String(), got)
	}
	r.Algorithm = Algorithm // The files keep the number under which they were written.
	return r
}

// takenApart gives the input that a record was made from: its facts and steps,
// without places, units, shape, parts, ends and written_by_both.
func takenApart(r Record) Input {
	in := Input{Identity: r.Identity}
	for _, p := range r.Projects {
		project := ProjectInput{Dir: p.Dir, Ecosystem: p.Ecosystem, Source: p.Source, VersionsStateLines: p.VersionsStateLines,
			NoPlan: p.NoPlan, Affected: p.Affected, Runtimes: p.Runtimes, Open: p.Open}
		var a []Step
		for _, s := range p.Steps {
			place := s.Place
			s.Place = ""
			if place != PlaceOptionA {
				project.Plan.Steps = append(project.Plan.Steps, s)
			}
			if place != PlaceOptionB {
				a = append(a, s)
			}
		}
		if len(p.Ends) > 0 {
			project.Plan.Cleared = p.Ends[len(p.Ends)-1].Cleared
		}
		if p.OptionA == OptionAEvaluated {
			project.OptionA = &PlanInput{Steps: a, Cleared: p.Ends[0].Cleared}
		}
		in.Projects = append(in.Projects, project)
	}
	return in
}

func rebuilt(t *testing.T, name string) Record {
	t.Helper()
	return built(t, takenApart(handRecord(t, name)))
}

func TestRecordsWrittenByHand(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "records", "*.json"))
	if err != nil || len(files) != len(handRecords) {
		t.Fatalf("records %v, %v", files, err)
	}
	for _, name := range handRecords {
		want, got := handRecord(t, name), rebuilt(t, name)
		if got.Algorithm != Algorithm {
			t.Errorf("%s: algorithm %d", name, got.Algorithm)
		}
		// The number of the rules goes up with later fields. The files stay as they were written.
		want.Algorithm = Algorithm
		if w, g := encoded(t, want), encoded(t, got); w != g {
			t.Errorf("%s\nwant %s\ngot  %s", name, w, g)
		}
	}
}

func TestSwappingTheEcosystemLabelChangesNoResult(t *testing.T) {
	for _, name := range handRecords {
		in := takenApart(handRecord(t, name))
		want := encoded(t, rebuilt(t, name))
		for _, label := range []string{"npm", "composer", "in-no-table", ""} {
			for i := range in.Projects {
				in.Projects[i].Ecosystem = label
			}
			r, err := Build(in)
			if err != nil {
				t.Fatal(err)
			}
			for i := range r.Projects {
				if r.Projects[i].Ecosystem != label {
					t.Errorf("%s: label %q", name, r.Projects[i].Ecosystem)
				}
				r.Projects[i].Ecosystem = "made-up"
			}
			if got := encoded(t, r); got != want {
				t.Errorf("%s with the label %q\nwant %s\ngot  %s", name, label, want, got)
			}
		}
	}
	// The control: the fact that the label must not stand for does change the result.
	in := takenApart(handRecord(t, "M1")).Projects[1]
	if p := planned(t, in); p.Shape != ShapeMigrationOnTop || p.OptionA != OptionADerived {
		t.Errorf("with lines: %s, %s", p.Shape, p.OptionA)
	}
	in.VersionsStateLines = false
	p := planned(t, in)
	if p.Shape != ShapeOneStack || p.OptionA != OptionANotStated {
		t.Errorf("without lines: %s, %s", p.Shape, p.OptionA)
	}
	for _, s := range p.Steps {
		if s.Place != PlaceCommon {
			t.Errorf("without lines step %s stands in %s", s.ID, s.Place)
		}
	}
}

func TestStepSaysWhatItMoves(t *testing.T) {
	p := rebuilt(t, "F2").Projects[0]
	b, a := p.Steps[0], p.Steps[1]
	if len(a.Edits) != 1 || len(a.Moves) != 6 || len(a.Open) != 0 {
		t.Errorf("one value and what it moves: %+v", a)
	}
	if len(b.Moves) != 0 || !slices.Contains(b.Open, Open{"moves", ReasonPackageManagerDecides, lookAfter}) {
		t.Errorf("one value, and what it moves is open: %+v", b)
	}
	none := func(s *Step) { s.Moves = nil }
	refused(t, project(step("a", none)), CheckInput, "step a")
	planned(t, project(step("a", none, says("moves", ReasonPackageManagerDecides))))
}

func TestWhatIsInstalledAfter(t *testing.T) {
	r := rebuilt(t, "F2")
	for _, s := range r.Projects[0].Steps {
		if s.InstalledAfter.Form != InstalledPackageDigest || s.InstalledAfter.File != "" {
			t.Errorf("%s %s: %+v", s.ID, s.Place, s.InstalledAfter)
		}
	}
	if strings.Contains(encoded(t, r), "lock") {
		t.Error("the record names a lockfile")
	}
	for name, after := range map[string]InstalledAfter{
		"a lockfile without a path":   {Form: InstalledLockfile, Digest: "d"},
		"a lockfile without a digest": {Form: InstalledLockfile, File: "installed.lock"},
		"no digest":                   {Form: InstalledPackageDigest},
	} {
		about := "installed_after.digest"
		if after.File == "" && after.Digest != "" {
			about = "installed_after.file"
		}
		set := func(s *Step) { s.InstalledAfter = after }
		t.Log(name)
		refused(t, project(step("a", set)), CheckInput, about)
		planned(t, project(step("a", set, says(about, ReasonPackageManagerDecides))))
	}
}

func TestEqualInputGivesEqualBytes(t *testing.T) {
	var in Input
	for _, name := range handRecords {
		hand := takenApart(handRecord(t, name))
		in.Identity = hand.Identity
		in.Projects = append(in.Projects, hand.Projects...)
	}
	other := in.Projects[0]
	other.Ecosystem = "another"
	in.Projects = append(in.Projects, other)
	// The projects are not in the order of the record, so built also sees that the caller's list stays.
	r := built(t, in)
	want := encoded(t, r)
	for range 20 {
		slices.Reverse(in.Projects)
		in.Projects = append(in.Projects[1:], in.Projects[0])
		again, err := Build(in)
		if err != nil || encoded(t, again) != want {
			t.Fatalf("another order gave other bytes, %v", err)
		}
	}
	var order []string
	for _, p := range r.Projects {
		order = append(order, p.Dir+" "+p.Ecosystem)
	}
	if !slices.Equal(order, []string{". made-up", "billing another", "billing made-up", "jobs made-up", "parcels made-up", "tides made-up", "web made-up"}) {
		t.Errorf("projects %v", order)
	}

	// Empty lists are written, nothing is escaped for HTML, and one line feed ends the file.
	noMoves := step("b", func(s *Step) { s.Moves = nil }, says("moves", ReasonPackageManagerDecides))
	empty := encoded(t, build(t, project(step("a", func(s *Step) { s.Name = "a<b>&c" }), noMoves)))
	for _, want := range []string{`"inputs":[]`, `"needs":[]`, `"commands":[]`, `"moves":[]`, `"open":[]`, `"runtimes":[]`, `"written_by_both":[]`,
		`"steps":[]`, `"marks":[]`, `"revision":null`, `"evaluator":null`, `"a<b>&c"`} {
		if !strings.Contains(empty, want) {
			t.Errorf("no %s in %s", want, empty)
		}
	}
	if strings.Contains(empty, ":null,\"ends") || strings.Count(empty, "\n") != 1 || !strings.HasSuffix(empty, "}\n") {
		t.Errorf("form of %s", empty)
	}
	// Also in a runtime with nothing open.
	read := engine()
	read.Publisher, read.Open = "p", nil
	one := project(step("a"))
	one.Runtimes = []Runtime{read}
	if r = build(t, one); strings.Contains(encoded(t, r), `"open":null`) || r.Projects[0].NoPlan != nil {
		t.Errorf("a runtime with nothing open: %s", encoded(t, r))
	}
	if none, err := Build(Input{}); err != nil || !strings.Contains(encoded(t, none), `"projects":[]`) {
		t.Errorf("a record without projects: %v, %v", none, err)
	}
}

func TestOneProjectCostsNoOther(t *testing.T) {
	other := Runtime{ID: "motor", Name: "motor", Change: ChangeRaise, Line: "1", LineStatus: StatusEOL, TargetLine: "2",
		Publisher: "p", PublisherStatus: StatusSupported, Source: "row of motor"}
	twoRuntimes := withEngine(project(step("a", waits), step("b", func(s *Step) { waits(s); s.Runtime.Runtime = "motor" })))
	twoRuntimes.Runtimes = append(twoRuntimes.Runtimes, other)
	unbalanced := project(step("a"))
	unbalanced.Plan.Cleared = credit(9)
	sound := withEngine(project(step("a"), step("b", leaves, waits), step("f", forced)))
	sound.Dir = "sound"
	alone := encoded(t, Record{Projects: build(t, sound).Projects})

	for check, tc := range map[string]struct {
		in   ProjectInput
		look string
	}{
		CheckInput:   {project(step("a", func(s *Step) { s.Name = "" })), "step a of row of a (wanted.txt): "},
		CheckRuntime: {twoRuntimes, "step b of row of b (wanted.txt) "},
		CheckUnits:   {project(step("f", forced), step("g", forced), step("h", forced, needs("f", "g"))), "step h of row of h (wanted.txt) "},
		CheckNeeds:   {project(step("f", forced), step("a", needs("f"))), "step a of row of a (wanted.txt): step f of row of f (wanted.txt), "},
		CheckBalance: {unbalanced, "the plan with 9"},
	} {
		tc.in.Dir = "broken"
		refused(t, tc.in, check, tc.look)
		r := build(t, sound, tc.in)
		if r.Projects[0].NoPlan == nil || r.Projects[0].NoPlan.About != check || *r.Projects[0].Affected.Value != 20 {
			t.Errorf("%s: %+v", check, r.Projects[0])
		}
		if got := encoded(t, Record{Projects: r.Projects[1:]}); got != alone {
			t.Errorf("%s changed the other project\nwant %s\ngot  %s", check, alone, got)
		}
	}

	// The file is that of the first edit that has one. A step without any is found by its project and its source.
	unread := Edit{Value: "a", Before: "1.0.0", After: "1.0.1", Target: "1.0.1"}
	second := unread
	second.File = "second.txt"
	refused(t, project(step("a", writes(unread, second))), CheckInput, "project ., step a of row of a (second.txt): edits.file")
	refused(t, project(step("a", writes())), CheckInput, "project ., step a of row of a: it has no edit")

	r, err := Build(Input{Projects: []ProjectInput{sound, project(step("a")), sound}})
	if err == nil || !strings.Contains(err.Error(), "sound") || !reflect.DeepEqual(r, Record{}) {
		t.Errorf("the same project twice: %+v, %v", r, err)
	}
}

// The schema of the record is a draft until it is published. It says exactly
// what the types say.
// schemaNode is what the draft schema says of one value.
type schemaNode struct {
	Ref         string                 `json:"$ref"`
	Description string                 `json:"description"`
	Type        any                    `json:"type"`
	Properties  map[string]*schemaNode `json:"properties"`
	Required    []string               `json:"required"`
	Additional  *bool                  `json:"additionalProperties"`
	Items       *schemaNode            `json:"items"`
	Enum        []string               `json:"enum"`
	Const       string                 `json:"const"`
}

type draftSchema struct {
	schemaNode
	Defs map[string]*schemaNode `json:"$defs"`
}

func readDraftSchema(t *testing.T) draftSchema {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "zazzles.audit.remediation-plan.v1.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema draftSchema
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	return schema
}

func TestDraftSchemaHasTheFieldsOfTheTypes(t *testing.T) {
	schema := readDraftSchema(t)
	sets := map[string][]string{
		"Project.source": sources, "Project.option_a": {OptionADerived, OptionAEvaluated, OptionANotStated},
		"Project.shape": {ShapeFork, ShapeMigrationOnTop, ShapeMigrationAlone, ShapeOneStack, ShapeNone},
		"Open.reason":   reasons, "NoPlan.reason": noPlanReasons, "NoPlan.about": append([]string{AboutPlan}, checks...),
		"Count.of": countable, "Count.basis": bases, "End.place": planPlaces, "Part.place": planPlaces,
		"Step.place": planPlaces, "Step.kind": kinds, "Step.forced": forcings, "Step.line": lines, "Move.line": lines,
		"InstalledAfter.form": forms, "StepRuntime.state": states, "Runtime.change": changes,
		"Runtime.line_status": statuses, "Runtime.upgrade": {UpgradeEnded, UpgradeWithinLimit, UpgradeNeededByStep}, "Runtime.publisher_status": statuses, "Unit.place": planPlaces,
		"Unit.kind":  {UnitTests, UnitRemovals, UnitRuntime, UnitSteps, UnitForced},
		"Unit.marks": {MarkRuntime, MarkForcedVersion, MarkMigration},
		"Run.scope":  scopes, "SeverityRow.at": append([]string{AtToday}, planPlaces...), "StaysOpen.severity": Severities,
		"StaysOpen.open_at": planPlaces, "Way.action": ways, "Exploited.list": listStates, "StateAt.place": planPlaces,
		"StateAt.state": exploitedStates, "PlannerLimits.state": limitStates, "JudgedOn.is_today": todayStates,
		"SupportLine.status": statuses, "ReleaseAge.state": ageStates, "TargetRelease.place": planPlaces,
		"NamedAdvisory.severity": Severities, "UndecidedRelease.severity": Severities,
	}
	used := map[string]bool{}
	names := map[reflect.Kind]string{reflect.String: "string", reflect.Int: "integer", reflect.Bool: "boolean",
		reflect.Slice: "array", reflect.Struct: "object"}
	var check func(at string, n *schemaNode, typ reflect.Type, nullable bool)
	check = func(at string, n *schemaNode, typ reflect.Type, nullable bool) {
		if n != nil && n.Ref != "" {
			at = strings.TrimPrefix(n.Ref, "#/$defs/")
			used[at] = true
			n = schema.Defs[at]
		}
		var want any = names[typ.Kind()]
		if nullable {
			want = []any{want, "null"}
		}
		if n == nil || !reflect.DeepEqual(n.Type, want) {
			t.Errorf("%s: %+v, want type %v", at, n, want)
			return
		}
		if set, ok := sets[at]; typ.Kind() == reflect.String && (ok || n.Enum != nil) {
			used[at] = true
			if !slices.Equal(n.Enum, set) {
				t.Errorf("%s: words %v, want %v", at, n.Enum, set)
			}
		}
		switch typ.Kind() {
		case reflect.Slice:
			check(at, n.Items, typ.Elem(), false)
		case reflect.Struct:
			var fields, required []string
			for i := range typ.NumField() {
				field := typ.Field(i)
				name, option, _ := strings.Cut(field.Tag.Get("json"), ",")
				fields = append(fields, name)
				if option != "omitempty" {
					required = append(required, name)
				}
				property := n.Properties[name]
				if property == nil || property.Description == "" {
					t.Errorf("%s.%s is not in the schema, or has no description", at, name)
					continue
				}
				inner, pointer := field.Type, field.Type.Kind() == reflect.Pointer
				if pointer {
					inner = inner.Elem()
				}
				check(at+"."+name, property, inner, pointer && option != "omitempty")
			}
			if len(n.Properties) != len(fields) || !slices.Equal(n.Required, required) || n.Additional == nil || *n.Additional {
				t.Errorf("%s: %d fields for %v, required %v, want %v, open %v", at, len(n.Properties), fields, n.Required, required, n.Additional)
			}
		}
	}
	check("Record", &schema.schemaNode, reflect.TypeFor[Record](), false)
	if got := schema.Properties["schema"].Const; got != Schema {
		t.Errorf("schema %q", got)
	}
	for name := range schema.Defs {
		if !used[name] {
			t.Errorf("definition %s is used by no type", name)
		}
	}
	for at := range sets {
		if !used[at] {
			t.Errorf("no words were compared at %s", at)
		}
	}
}
