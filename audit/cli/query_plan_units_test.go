package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// rawPlan is a plan file as another program reads it, with the bytes of each value.
type rawPlan struct {
	Projects []struct {
		Dir       string            `json:"dir"`
		Ecosystem string            `json:"ecosystem"`
		Shape     string            `json:"shape"`
		NoPlan    json.RawMessage   `json:"no_plan"`
		Open      json.RawMessage   `json:"open"`
		Units     []json.RawMessage `json:"units"`
		Runtimes  []json.RawMessage `json:"runtimes"`
		Steps     []json.RawMessage `json:"steps"`
		Beside    struct {
			StaysOpen []json.RawMessage `json:"stays_open"`
		} `json:"beside"`
	} `json:"projects"`
}

// planKeys are the fields by which the values of a plan name each other.
type planKeys struct {
	ID    string   `json:"id"`
	Place string   `json:"place"`
	Steps []string `json:"steps"`
	// Runtime is the ID of a runtime in a unit, and an object in a step.
	Runtime any `json:"runtime"`
}

func keysOf(t *testing.T, raw json.RawMessage) planKeys {
	t.Helper()
	var k planKeys
	if err := json.Unmarshal(raw, &k); err != nil {
		t.Fatal(err)
	}
	return k
}

// printedPlan is what the query prints of proven bytes, one text for each line.
func printedPlan(t *testing.T, data []byte, project, unit string) []string {
	t.Helper()
	record, err := remediationplan.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := writeLines(&out, provenRecord{record: record, sha256: digest(data)}.lines(project, unit), queryOptions{format: "jsonl"}); err != nil {
		t.Fatal(err)
	}
	return slices.Collect(strings.Lines(out.String()))
}

// planFiles are the plans of the published samples and the two made ones, by name.
func planFiles(t *testing.T) map[string][]byte {
	t.Helper()
	files, err := filepath.Glob("../../docs/samples/dependency-audit/*/" + planName)
	if err != nil || len(files) < 5 {
		t.Fatalf("%d samples have a plan (%v)", len(files), err)
	}
	out := map[string][]byte{planFork: madePlan(t, planFork), planWithoutOrder: madePlan(t, planWithoutOrder)}
	for _, name := range files {
		out[name] = publishedPlan(t, filepath.Base(filepath.Dir(name)))
	}
	return out
}

// In the first made plan both options have a step with the ID platform. The second has no order.
const planFork, planWithoutOrder = "F1.json", "N.json"

// madePlan is a record written by hand for the first rules, as one of today's.
func madePlan(t *testing.T, name string) []byte {
	t.Helper()
	var compact bytes.Buffer
	if err := json.Compact(&compact, get(t, filepath.Join("../../internal/remediationplan/testdata/records", name))); err != nil {
		t.Fatal(err)
	}
	return swapped(t, compact.Bytes(), algorithmIs(1), algorithmIs(remediationplan.Algorithm))
}

// publishedPlan is the plan of a published sample as one of today's. The file keeps the number of the rules that made it,
// because only the saved run, which is not published, can make it again. The reader checks everything else in it.
func publishedPlan(t *testing.T, name string) []byte {
	t.Helper()
	data := get(t, filepath.Join("../../docs/samples/dependency-audit", name, planName))
	if bytes.Contains(data, []byte(algorithmIs(remediationplan.Algorithm))) {
		return data
	}
	return swapped(t, data, algorithmIs(publishedAlgorithm), algorithmIs(remediationplan.Algorithm))
}

// publishedAlgorithm is the number in the published plans.
const publishedAlgorithm = 6

// The list has every project of the file, its units in their order and each entry that stays open. The
// hash is that of the file. Every value has the bytes that it has in the file.
func TestQueryPlanList(t *testing.T) {
	parallel(t)
	units, open, without := 0, 0, 0
	for name, data := range planFiles(t) {
		var raw rawPlan
		if err := json.Unmarshal(data, &raw); err != nil {
			t.Fatal(err)
		}
		var want []string
		for _, p := range raw.Projects {
			line := func(kind, rest string) {
				want = append(want, `{"kind":"`+kind+`","dir":"`+p.Dir+`","ecosystem":"`+p.Ecosystem+`",`+rest+"}\n")
			}
			noPlan := ""
			if p.NoPlan != nil {
				noPlan = `,"no_plan":` + string(p.NoPlan)
				without++
			}
			line("project", `"plan_sha256":"`+digest(data)+`","shape":"`+p.Shape+`"`+noPlan+`,"open":`+string(p.Open))
			for _, u := range p.Units {
				line("unit", `"unit":`+string(u))
				units++
			}
			for _, s := range p.Beside.StaysOpen {
				line("stays_open", `"stays_open":`+string(s))
				open++
			}
		}
		if got := printedPlan(t, data, "", ""); !slices.Equal(got, want) {
			t.Errorf("%s: the list is\n%s\nwant\n%s", name, strings.Join(got, ""), strings.Join(want, ""))
		}
	}
	if units == 0 || open == 0 || without == 0 {
		t.Errorf("the plans have %d units, %d open entries and %d projects without an order", units, open, without)
	}
}

// Over all units, each step of a file is printed exactly once, with the bytes that it has there. A unit
// comes first, then the runtime that it changes.
func TestQueryPlanAsSaved(t *testing.T) {
	parallel(t)
	runtimes := 0
	for name, data := range planFiles(t) {
		var raw rawPlan
		if err := json.Unmarshal(data, &raw); err != nil {
			t.Fatal(err)
		}
		for _, p := range raw.Projects {
			var steps []string
			for _, u := range p.Units {
				unit := keysOf(t, u)
				head := `"dir":"` + p.Dir + `","ecosystem":"` + p.Ecosystem + `",`
				want := []string{`{"kind":"unit",` + head + `"unit":` + string(u) + "}\n"}
				for _, r := range p.Runtimes {
					if keysOf(t, r).ID == unit.Runtime {
						want = append(want, `{"kind":"runtime",`+head+`"runtime":`+string(r)+"}\n")
						runtimes++
					}
				}
				// Another project of the file can have a unit with this ID.
				got := slices.DeleteFunc(printedPlan(t, data, p.Dir, unit.ID), func(line string) bool { return !strings.Contains(line, head) })
				if len(got) != len(want)+len(unit.Steps) || !slices.Equal(got[:len(want)], want) {
					t.Fatalf("%s: unit %s has %d steps, and is printed as\n%s", name, unit.ID, len(unit.Steps), strings.Join(got, ""))
				}
				for i, line := range got[len(want):] {
					step, found := strings.CutPrefix(line, `{"kind":"step",`+head+`"step":`)
					step = strings.TrimSuffix(step, "}\n")
					if k := keysOf(t, json.RawMessage(step)); !found || k.ID != unit.Steps[i] || k.Place != unit.Place {
						t.Errorf("%s: line %d of unit %s is %s", name, i, unit.ID, line)
					}
					steps = append(steps, step)
				}
			}
			var saved []string
			for _, s := range p.Steps {
				saved = append(saved, string(s))
			}
			slices.Sort(saved)
			slices.Sort(steps)
			if !slices.Equal(steps, saved) {
				t.Errorf("%s, %s: the units print %d steps, and the file has %d others", name, p.Dir, len(steps), len(saved))
			}
		}
	}
	if runtimes == 0 {
		t.Error("no unit changes a runtime")
	}
}

// Option A and Option B can have a step with the same ID. A unit gives that of its own place, once.
func TestQueryPlanUnit(t *testing.T) {
	parallel(t)
	data := madePlan(t, planFork)
	record, err := remediationplan.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	var places []string
	for _, u := range planOf(t, record, "billing").Units {
		if !slices.Contains(u.Steps, "platform") {
			continue
		}
		for _, line := range printedPlan(t, data, "billing", u.ID) {
			var got struct {
				Kind string   `json:"kind"`
				Step planKeys `json:"step"`
			}
			if err := json.Unmarshal([]byte(line), &got); err != nil {
				t.Fatal(err)
			}
			if got.Kind == "step" && got.Step.Place != u.Place {
				t.Errorf("unit %s of %s has a step of %s", u.ID, u.Place, got.Step.Place)
			}
			if got.Step.ID == "platform" {
				places = append(places, got.Step.Place)
			}
		}
	}
	if slices.Sort(places); !slices.Equal(places, []string{"option_a", "option_b"}) {
		t.Errorf("the step platform is printed for %v, want once for each option", places)
	}
}

// A project can have two runtimes. A unit gives only the one that it changes.
func TestQueryPlanTwoRuntimes(t *testing.T) {
	parallel(t)
	record := remediationplan.Record{Projects: []remediationplan.Project{{Dir: ".", Ecosystem: "made-up",
		Runtimes: []remediationplan.Runtime{{ID: "engine"}, {ID: "server"}},
		Units:    []remediationplan.Unit{{ID: "tests"}, {ID: "runtime:engine", Runtime: "engine"}, {ID: "runtime:server", Runtime: "server"}}}}}
	for unit, want := range map[string][]string{"tests": nil, "runtime:engine": {"engine"}, "runtime:server": {"server"}} {
		var got []string
		for _, line := range (provenRecord{record: record}).lines("", unit) {
			if line.obj.get("kind") == "runtime" {
				got = append(got, line.obj.get("runtime").(remediationplan.Runtime).ID)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("unit %s gives the runtimes %v, want %v", unit, got, want)
		}
	}
}

// One folder can hold two projects, and one ID can stand in both. Each line then says whose it is.
func TestQueryPlanSameFolder(t *testing.T) {
	parallel(t)
	record, err := remediationplan.Decode(publishedPlan(t, "vuln-symfony"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"vuln-nextjs", "juice-shop"} {
		other, err := remediationplan.Decode(publishedPlan(t, name))
		if err != nil {
			t.Fatal(err)
		}
		record.Projects = append(record.Projects, other.Projects...)
	}
	heads := func(project, unit string) []string {
		var out []string
		for _, line := range (provenRecord{record: record}).lines(project, unit) {
			if kind := line.obj.get("kind"); kind == "project" || kind == "unit" && unit != "" {
				out = append(out, line.obj.get("dir").(string)+" "+line.obj.get("ecosystem").(string))
			}
		}
		return out
	}
	for _, tc := range []struct {
		project, unit string
		want          []string
	}{
		{"", "", []string{". php", ". pnpm", ". npm", "frontend npm"}},
		{".", "", []string{". php", ". pnpm", ". npm"}},
		{"frontend", "", []string{"frontend npm"}},
		{"", "common", []string{". php", ". pnpm", ". npm", "frontend npm"}},
		{".", "common", []string{". php", ". pnpm", ". npm"}},
		{"frontend", "common", []string{"frontend npm"}},
	} {
		if got := heads(tc.project, tc.unit); !slices.Equal(got, tc.want) {
			t.Errorf("project %q, unit %q: %v, want %v", tc.project, tc.unit, got, tc.want)
		}
	}
}

// sharedPlan is the saved record of two projects that take the runtime from one file, as one of today's.
func sharedPlan(t *testing.T) []byte {
	t.Helper()
	var compact bytes.Buffer
	if err := json.Compact(&compact, get(t, "../../internal/remediationplan/testdata/shared-runtime.json")); err != nil {
		t.Fatal(err)
	}
	return append(bytes.Replace(compact.Bytes(), []byte(algorithmIs(8)), []byte(algorithmIs(remediationplan.Algorithm)), 1), '\n')
}

// A pull request that two projects share is printed once in the whole list, under the project that has it. Who asks for the
// other project gets it too, under the same name.
func TestQueryPlanSharedRuntime(t *testing.T) {
	parallel(t)
	data := sharedPlan(t)
	units := func(project, unit string) []string {
		var out []string
		for _, line := range printedPlan(t, data, project, unit) {
			var got struct {
				Kind, Dir, Ecosystem string
				Unit, Runtime, Step  struct {
					ID            string
					Parent        string
					ParentProject *remediationplan.ProjectName `json:"parent_project"`
				}
			}
			if err := json.Unmarshal([]byte(line), &got); err != nil {
				t.Fatal(err)
			}
			if got.Kind == "project" {
				continue
			}
			text := got.Kind + " " + got.Dir + " " + got.Ecosystem + " " + got.Unit.ID + got.Runtime.ID + got.Step.ID
			if got.Unit.ParentProject != nil {
				text += " on " + got.Unit.ParentProject.Dir + " " + got.Unit.Parent
			}
			out = append(out, text)
		}
		return out
	}
	first := []string{"unit . tin tests", "unit . tin common", "unit . tin runtime:engine on oven common", "unit . tin common-on-runtime"}
	second := []string{"unit oven clay tests on . common", "unit oven clay removals", "unit oven clay common", "unit oven clay option_b",
		"unit oven clay option_b-on-runtime on . runtime:engine"}
	runtime := []string{first[2], "runtime . tin engine"}
	for _, tc := range []struct {
		project, unit string
		want          []string
	}{
		{"", "", slices.Concat(first, second)},
		{".", "", first},
		{"oven", "", append(slices.Clone(second), first[2])},
		{"", "runtime:engine", runtime},
		{".", "runtime:engine", runtime},
		{"oven", "runtime:engine", runtime},
		{"oven", "common", []string{"unit oven clay common", "step oven clay timer"}},
	} {
		if got := units(tc.project, tc.unit); !slices.Equal(got, tc.want) {
			t.Errorf("--project %q --unit %q:\n%s\nwant\n%s", tc.project, tc.unit, strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
		}
	}
}

// Nothing of a plan is printed that is not proven. The refusal has the line of audit query validate.
func TestQueryPlanRefuses(t *testing.T) {
	const mine, other = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	dir := t.TempDir()
	root, env := recommendationFixture(t, dir)
	env = builtFrom(env, mine)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, root, source)
	sound := get(t, filepath.Join(source, planName))
	edit := func(data []byte) func(*testing.T, string) {
		return func(t *testing.T, out string) { put(t, filepath.Join(out, planName), data) }
	}
	notProven := func(line string) string { return `{"error":"plan_not_proven","plan":` + line + `}` }
	for _, tc := range []struct {
		name   string
		change func(t *testing.T, out string)
		want   string
	}{
		{"no plan", func(t *testing.T, out string) { remove(t, out, planName) }, `{"error":"plan_absent","fix":"audit report --out DIR"}`},
		{"no run", func(t *testing.T, out string) { remove(t, out, "raw") }, `{"error":"missing","file":"raw/run.json"}`},
		{"a changed target", edit(swapped(t, sound, `"target":"1.1.0"`, `"target":"9.9.9"`)),
			notProven(planInvalid("plan_mismatch", "remediation-plan.json differs from what this build writes from the same evidence"))},
		{"a cut file", edit(sound[:len(sound)/2]), `{"error":"plan_not_proven","plan":{"file":"remediation-plan.json",`},
		{"other rules", edit(swapped(t, sound, algorithmIs(remediationplan.Algorithm), algorithmIs(remediationplan.Algorithm+1))),
			notProven(planNotice("plan_algorithm_differs"))},
		{"another build and other bytes", edit(swapped(t, sound, mine, other, `"target":"1.1.0"`, `"target":"9.9.9"`)),
			`{"error":"plan_not_proven","plan":` + strings.TrimSuffix(planNotice("plan_other_build"), "}")},
		{"changed findings", func(t *testing.T, out string) {
			changed := swapped(t, get(t, filepath.Join(out, "findings.json")), `"target":"target"`, `"target":"target","target_revision":"`+other+`"`)
			put(t, filepath.Join(out, "findings.json"), changed)
			m := runManifest(t, out)
			m.AdvisoryEvidence.SHA256 = digest(changed)
			writeManifest(t, out, m)
		}, notProven(planNotice("plan_stale"))},
		{"a changed row", func(t *testing.T, out string) {
			rows := bytes.ReplaceAll(get(t, filepath.Join(out, dependenciesName)), []byte("1.1.0"), []byte("1.1.7"))
			put(t, filepath.Join(out, dependenciesName), rows)
			m := runManifest(t, out)
			m.Dependencies.SHA256 = digest(rows)
			writeManifest(t, out, m)
		}, notProven(planNotice("plan_stale"))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := copyBundle(t, source)
			tc.change(t, out)
			for _, args := range [][]string{{"query", "plan", "--bundle", out}, {"query", "plan", "--bundle", out, "--unit", "common"}} {
				got := expect(t, exitNotClean, env, args...)
				if got.stdout != "" || !strings.HasPrefix(got.stderr, tc.want) || strings.Count(got.stderr, "\n") != 1 {
					t.Errorf("%v:\nstdout %s\nstderr %s\nwant   %s", args[4:], got.stdout, got.stderr, tc.want)
				}
			}
		})
	}
	// Equal bytes are the proof, whichever build wrote them.
	if got := expect(t, exitOK, builtFrom(env, other), "query", "plan", "--bundle", source); !strings.Contains(got.stdout, `"plan_sha256":"`+digest(sound)+`"`) || got.stderr != "" {
		t.Errorf("another build prints\n%s\n%s", got.stdout, got.stderr)
	}
}

// What the caller got wrong is named, with exit 2. A project without an order is no error.
func TestQueryPlanUsage(t *testing.T) {
	parallel(t)
	out := nodeFixtureRun(t, "node-ordering", nil)
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"plan", "--project", "elsewhere"}, `{"error":"unknown_project","project":"elsewhere"}`},
		{[]string{"plan", "--unit", "nothing"}, `{"error":"unknown_unit","unit":"nothing"}`},
		{[]string{"plan", "--unit", ""}, `--unit requires an ID`},
		{[]string{"plan", "--unit="}, `--unit requires an ID`},
		{[]string{"deps", "--unit", "common"}, `--unit does not apply to deps`},
		{[]string{"plan", "--format", "table"}, `--format must be jsonl for plan`},
		{[]string{"plan", "--limit", "5"}, `--limit does not apply to plan`},
		{[]string{"plan", "--member", "."}, `--member does not apply to plan`},
		{[]string{"plan", "common"}, `plan takes 0 argument(s)`},
	} {
		if got := queryRun(t, append(tc.args, "--bundle", out)...); got.code != exitUsage || got.stdout != "" || !strings.Contains(got.stderr, tc.want) {
			t.Errorf("%v: exit %d, %s%s, want %s", tc.args, got.code, got.stdout, got.stderr, tc.want)
		}
	}
	if got := printedPlan(t, madePlan(t, planWithoutOrder), "", ""); len(got) != 1 || !strings.Contains(got[0], `"no_plan":{"about":"plan","reason":"evidence_incomplete"`) {
		t.Errorf("a project without an order is printed as %v", got)
	}
}

// counted is a bundle that counts how often each file is read.
type counted struct {
	schema.Files
	read map[string]int
}

func (c counted) Read(name string, limit int64) ([]byte, error) {
	c.read[name]++
	return c.Files.Read(name, limit)
}

// The query changes no file and asks no network. It answers from the bytes that it proved: a file that is
// read again can be another one.
func TestQueryPlanReadsOnly(t *testing.T) {
	parallel(t)
	out := nodeFixtureRun(t, "node-ordering", nil)
	before := treeDigest(t, out)
	env := testEnv()
	env.advisoryTransport, env.packageTransport = failingTransport(t), failingTransport(t)
	got := expect(t, exitOK, env, "query", "plan", "--bundle", out)
	if treeDigest(t, out) != before {
		t.Error("the query changed the bundle")
	}
	q, err := openQuery(out)
	if err != nil {
		t.Fatal(err)
	}
	defer q.close()
	read := map[string]int{}
	q.files = counted{q.files, read}
	build := runBuild(env)
	lines, err := q.planQuery(queryOptions{build: &build})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != strings.Count(got.stdout, "\n") || len(lines) < 2 {
		t.Errorf("%d lines, and the command prints\n%s", len(lines), got.stdout)
	}
	if read[planName] != 1 {
		t.Errorf("the plan is read %d times", read[planName])
	}
}

// The change of a runtime names the file of today's version. A release that somebody measured comes from no file, also when a
// file names the same one. So such a project shares no pull request.
func TestPlanNamesTheFileOfTheRuntime(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, file string
		flags      []string
	}{
		{"a version file", ".nvmrc", nil},
		{"the same release, measured", "", measuredFlags(t, "node", "18.19.0")},
	} {
		runtimes := savedPlan(t, nodeFixtureRun(t, "node-ordering", nil, tc.flags...)).Projects[0].Runtimes
		if len(runtimes) != 1 || runtimes[0].StatedFile != tc.file {
			t.Errorf("%s: %+v", tc.name, runtimes)
		}
	}
}
