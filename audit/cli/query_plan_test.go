package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// validatedPlan is the line of audit query validate for the record, "" when it prints none. The other
// lines must say that their files are sound.
func validatedPlan(t *testing.T, env Env, out string, exit int) string {
	t.Helper()
	got := expect(t, exit, env, "query", "validate", "--bundle", out)
	report, other := got.stdout, got.stderr
	if exit != 0 {
		report, other = other, report
	}
	if other != "" {
		t.Errorf("both streams have text:\n%s\n%s", got.stdout, got.stderr)
	}
	found := ""
	for line := range strings.Lines(report) {
		switch {
		case strings.HasPrefix(line, `{"file":"`+planName+`"`):
			if found != "" {
				t.Errorf("two lines for the record:\n%s", report)
			}
			found = strings.TrimSuffix(line, "\n")
		case strings.Contains(line, `"result":"invalid"`):
			t.Errorf("another file is wrong: %s", line)
		}
	}
	return found
}

// planLineOf is the line that validate prints for a record in one state.
func planLineOf(rest string) string {
	return `{"file":"remediation-plan.json","schema":"zazzles.audit.remediation-plan/v1","mode":"current",` + rest + `}`
}

func planNotice(name string) string {
	return planLineOf(`"result":"valid","notice":"` + name + `","fix":"audit report writes it again"`)
}

func planInvalid(reason, text string) string {
	return planLineOf(`"result":"invalid","reason":"` + reason + `","error":"` + text + `"`)
}

// builtFrom is testEnv's program built from a revision.
func builtFrom(env Env, revision string) Env {
	settings := []debug.BuildSetting{{Key: "vcs.revision", Value: revision}, {Key: "vcs.modified", Value: "false"}}
	env.buildInfo = func() (*debug.BuildInfo, bool) { return &debug.BuildInfo{Settings: settings}, true }
	return env
}

// swapped replaces one text of a record, wherever it stands first.
func swapped(t *testing.T, data []byte, pairs ...string) []byte {
	t.Helper()
	for i := 0; i < len(pairs); i += 2 {
		after := bytes.Replace(data, []byte(pairs[i]), []byte(pairs[i+1]), 1)
		if bytes.Equal(after, data) {
			t.Fatalf("the record has no %s", pairs[i])
		}
		data = after
	}
	return data
}

// Every state in which a reader can find the record: what audit query validate says, its exit
// code, and what audit report makes of it.
func TestPlanStates(t *testing.T) {
	const mine, other = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	const (
		mismatch = "remediation-plan.json differs from what this build writes from the same evidence"
		target   = `"target":"1.1.0"`
		moved    = `"target":"9.9.9"`
	)
	dir := t.TempDir()
	root, env := recommendationFixture(t, dir)
	env = builtFrom(env, mine)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, root, source)
	sound := get(t, filepath.Join(source, planName))
	companion := digest(get(t, filepath.Join(source, companionName)))
	zeros := strings.Repeat("0", 64)
	otherBuild := strings.TrimSuffix(planNotice("plan_other_build"), "}") + `,"written_by":{"audit_version":"dev","vcs_revision":"` + other + `"}}`

	edit := func(pairs ...string) func(*testing.T, string) {
		return func(t *testing.T, out string) { put(t, filepath.Join(out, planName), swapped(t, sound, pairs...)) }
	}
	write := func(data []byte) func(*testing.T, string) {
		return func(t *testing.T, out string) { put(t, filepath.Join(out, planName), data) }
	}
	// The same project, with a revision that the record does not know. No file that it names changes.
	newFacts := func(t *testing.T, out string) {
		changed := swapped(t, get(t, filepath.Join(out, "findings.json")), `"target":"target"`, `"target":"target","target_revision":"`+other+`"`)
		put(t, filepath.Join(out, "findings.json"), changed)
		m := runManifest(t, out)
		m.AdvisoryEvidence.SHA256 = digest(changed)
		writeManifest(t, out, m)
	}
	both := func(changes ...func(*testing.T, string)) func(*testing.T, string) {
		return func(t *testing.T, out string) {
			for _, change := range changes {
				change(t, out)
			}
		}
	}
	// What report leaves, when it is not the record of the first run.
	const (
		othersFacts = "a record of the new facts"
		gone        = "no record"
		untouched   = "what was there"
	)
	cases := []struct {
		name   string
		change func(t *testing.T, out string)
		line   string
		exit   int
		report string
	}{
		{"current", func(*testing.T, string) {}, "", 0, ""},
		{"absent", func(t *testing.T, out string) { remove(t, out, planName) }, "", 0, ""},
		{"damaged", write(sound[:len(sound)/2]), planInvalid("plan_invalid", "remediation-plan.json is not one JSON document"), 3, ""},
		{"damaged: empty", write(nil), planInvalid("plan_invalid", "remediation-plan.json is not one JSON document"), 3, ""},
		{"damaged: two documents", write(slices.Concat(sound, sound)), planInvalid("plan_invalid", "remediation-plan.json is not one JSON document"), 3, ""},
		{"too large", func(t *testing.T, out string) {
			if err := os.Truncate(filepath.Join(out, planName), remediationplan.FileLimit+1); err != nil {
				t.Fatal(err)
			}
		}, planInvalid("plan_invalid", "remediation-plan.json exceeds its 16777216-byte limit"), 3, ""},
		{"link", func(t *testing.T, out string) {
			remove(t, out, planName)
			if err := os.Symlink(filepath.Join(source, planName), filepath.Join(out, planName)); err != nil {
				t.Fatal(err)
			}
		}, planInvalid("plan_invalid", "remediation-plan.json is not a regular file inside the bundle"), 3, untouched},
		{"breaks the schema", edit(`"shape":"one_stack"`, `"shape":"spiral"`), planInvalid("plan_invalid", `/projects/0/shape: value \"spiral\" is not one of \"fork\", \"migration_on_top\", \"migration_alone\", \"one_stack\", \"none\"`), 3, ""},
		{"breaks the schema: unknown field", edit(`"shape":`, `"extra":1,"shape":`), planInvalid("plan_invalid", "/projects/0/extra: unknown property"), 3, ""},
		{"breaks the schema: no version", edit(`remediation-plan/v1`, `remediation-plan/\u001b[31mv2`), planInvalid("plan_invalid", `/schema: expected the constant \"zazzles.audit.remediation-plan/v1\"`), 3, ""},
		{"breaks the schema: no algorithm", edit(`"algorithm":1`, `"algorithm":0`), planInvalid("plan_invalid", "/algorithm: value is below the minimum 1"), 3, ""},
		// The schema counts 1.0 as an integer, and the types do not.
		{"breaks the schema: types", edit(`"algorithm":1`, `"algorithm":1.0`), planInvalid("plan_invalid", "remediation-plan.json names no algorithm"), 3, ""},
		{"changed", edit(target, moved), planInvalid("plan_mismatch", mismatch), 3, ""},
		{"changed: the same values in other bytes", write(append([]byte(" "), sound...)), planInvalid("plan_mismatch", mismatch), 3, ""},
		{"another build, equal bytes", edit(mine, other), "", 0, ""},
		{"another build, other bytes", edit(mine, other, target, moved), otherBuild, 0, ""},
		{"another build, other bytes: other facts", both(edit(mine, other), newFacts), otherBuild, 0, othersFacts},
		{"future version", edit(`remediation-plan/v1`, `remediation-plan/v2`, `"algorithm":1`, `"algorithm":7,"new":true`),
			planInvalid("plan_version_unsupported", "remediation-plan.json has schema zazzles.audit.remediation-plan/v2; this build reads zazzles.audit.remediation-plan/v1"), 3, ""},
		{"another algorithm", edit(`"algorithm":1`, `"algorithm":2`, `"shape":"one_stack"`, `"shape":"spiral"`), planNotice("plan_algorithm_differs"), 0, ""},
		{"stale", edit(companion, zeros), planNotice("plan_stale"), 0, ""},
		{"stale, another build", edit(companion, zeros, mine, other), planNotice("plan_stale"), 0, ""},
		{"stale facts", newFacts, planNotice("plan_stale"), 0, othersFacts},
		{"cannot be rebuilt", func(t *testing.T, _ string) {
			setBuildPlan(t, func(remediationplan.Input) (remediationplan.Record, error) {
				return remediationplan.Record{}, errors.New(`project "." (npm) is given twice`)
			})
		}, planInvalid("plan_not_rebuilt", `project \".\" (npm) is given twice`), 3, gone},
		{"cannot be rebuilt: a record that nobody could read", func(t *testing.T, _ string) {
			build := buildPlan
			setBuildPlan(t, func(in remediationplan.Input) (remediationplan.Record, error) {
				r, err := build(in)
				r.Algorithm++
				return r, err
			})
		}, planInvalid("plan_not_rebuilt", "remediation-plan.json was made by algorithm 2; this build has algorithm 1"), 3, gone},
	}

	// The states that a bundle can be in, with what shows each. A state that needs another bundle
	// has its own test.
	states := []struct {
		state string
		cases []string
		tests []func(*testing.T)
	}{
		{"written by today's code", []string{"current"}, nil},
		{"missing, in an old folder", []string{"absent"}, []func(*testing.T){TestOldBundlesGetARecord}},
		{"damaged JSON, or over the limit, or a link", []string{"damaged", "too large", "link"}, nil},
		{"JSON that fails the schema", []string{"breaks the schema"}, nil},
		{"same build, algorithm and evidence, other bytes", []string{"changed"}, nil},
		{"another build, equal but for the build that it names", []string{"another build, equal bytes"}, nil},
		{"another build, other bytes", []string{"another build, other bytes"}, nil},
		{"future version", []string{"future version"}, nil},
		{"another algorithm", []string{"another algorithm"}, nil},
		{"made from other evidence", []string{"stale", "stale, another build", "stale facts"}, nil},
		{"rebuilding gives an error", []string{"cannot be rebuilt"}, nil},
		{"one project cannot be placed", nil, []func(*testing.T){TestOnePlanMissingIsSaid}},
		{"no raw/", nil, []func(*testing.T){TestPlanWithoutRawIsNotChecked}},
		{"run without --remediation-facts", nil, []func(*testing.T){TestNoPlanIsARecord}},
		{"a project that the evaluator cannot judge", nil, []func(*testing.T){TestNoPlanIsARecord}},
		{"digest not written", nil, []func(*testing.T){TestUnwrittenDigestShowsNoSmallerPlan}},
	}
	want, have := map[string]bool{}, map[string]bool{}
	for _, s := range states {
		if len(s.cases)+len(s.tests) == 0 {
			t.Errorf("nothing shows the state %q", s.state)
		}
		for _, name := range s.cases {
			want[name] = true
		}
	}
	for _, tc := range cases {
		name, _, _ := strings.Cut(tc.name, ": ")
		have[name] = true
	}
	if !maps.Equal(want, have) {
		t.Errorf("the states need the cases %v, and the table has %v", want, have)
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			copyTree(t, source, out)
			tc.change(t, out)
			if got := validatedPlan(t, env, out, tc.exit); got != tc.line {
				t.Errorf("validate says\n%s\nwant\n%s", got, tc.line)
			}
			file := filepath.Join(out, planName)
			switch tc.report {
			case untouched:
				expect(t, 3, env, "report", "--out", out)
				if info, err := os.Lstat(file); err != nil || info.Mode().IsRegular() {
					t.Errorf("report replaced a link: %v", err)
				}
				return
			case gone:
				got := expect(t, 3, env, "report", "--out", out)
				if fileExists(file) || len(planLinesOf(got.stderr)) != 1 {
					t.Errorf("report left a record, or did not say why there is none: %s", got.stderr)
				}
				return
			}
			expect(t, 0, env, "report", "--out", out)
			if equal := bytes.Equal(get(t, file), sound); equal != (tc.report == "") {
				t.Errorf("report wrote the record of the first run: %v", equal)
			}
			if got := validatedPlan(t, env, out, 0); got != "" {
				t.Errorf("after report: %s", got)
			}
		})
	}
}

func remove(t *testing.T, out, name string) {
	t.Helper()
	if err := os.RemoveAll(filepath.Join(out, name)); err != nil {
		t.Fatal(err)
	}
}

// planFile is a bundle with other bytes for its record.
type planFile struct {
	schema.Files
	data []byte
}

func (f planFile) Read(name string, limit int64) ([]byte, error) {
	if name != planName {
		return f.Files.Read(name, limit)
	}
	if limit != remediationplan.FileLimit {
		return nil, errors.New("the record is read with another limit")
	}
	return f.data, nil
}

// Each value of a record is changed once, alone, and each list loses its first and its last
// entry. None of it is taken for the record of the bundle.
func TestPlanDamageIsSeen(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	args, env := mixedRepository(t, dir, "c-php")
	out := filepath.Join(dir, "out")
	expect(t, 0, env, append(args, "--out", out)...)
	running := runBuild(env)
	q, err := openQuery(out)
	if err != nil {
		t.Fatal(err)
	}
	defer q.close()
	files, sound := q.files, get(t, filepath.Join(out, planName))
	var record any
	if err := json.Unmarshal(sound, &record); err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	// check reads the record as it is now, with one change at the pointer.
	check := func(pointer string) {
		t.Helper()
		data, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		// The types give the order of the keys back. What they do not take stays as it is.
		var typed remediationplan.Record
		decoder := json.NewDecoder(bytes.NewReader(data))
		if decoder.Decode(&typed) == nil {
			if data, err = remediationplan.Encode(typed); err != nil {
				t.Fatal(err)
			}
		}
		q.files = planFile{files, data}
		line, _, err := q.validatePlan(running)
		if err != nil {
			t.Fatalf("%s: %v", pointer, err)
		}
		got, _ := line.get("reason").(string)
		if notice, ok := line.get("notice").(string); ok {
			got = notice
		}
		allowed := []string{"plan_mismatch", "plan_invalid"}
		switch {
		case pointer == "":
			allowed = []string{""}
		case strings.HasPrefix(pointer, "/identity/build"):
			allowed = []string{""} // The bytes are those of this build but for the name.
		case strings.HasPrefix(pointer, "/identity/inputs"), pointer == "/identity/facts_sha256":
			allowed = []string{"plan_stale"}
		case pointer == "/algorithm":
			allowed = []string{"plan_algorithm_differs"}
		}
		if !slices.Contains(allowed, got) {
			t.Errorf("%s: %q, want one of %q", pointer, got, allowed)
		}
		seen[got]++
	}
	check("")
	var walk func(pointer string, value any, set func(any))
	walk = func(pointer string, value any, set func(any)) {
		change := func(to any) {
			set(to)
			check(pointer)
			set(value)
		}
		switch v := value.(type) {
		case string:
			change(v + "x")
		case float64:
			change(v + 1)
		case bool:
			change(!v)
		case nil:
			change("x")
		case []any:
			if len(v) > 0 {
				change(v[1:])
				change(v[:len(v)-1])
			}
			for i := range v {
				walk(pointer+"/"+itoa(i), v[i], func(to any) { v[i] = to })
			}
		case map[string]any:
			for _, key := range slices.Sorted(maps.Keys(v)) {
				walk(pointer+"/"+key, v[key], func(to any) { v[key] = to })
			}
		}
	}
	walk("", record, func(any) {})
	if seen["plan_mismatch"] < 100 || seen["plan_invalid"] < 20 || seen["plan_stale"] < 5 {
		t.Errorf("the walk did not reach every part: %v", seen)
	}
}

// A record that cannot be built again is not called changed: the line names the file that failed.
func TestPlanRebuildNamesTheFile(t *testing.T) {
	parallel(t)
	out := nodeFixtureRun(t, "node-ordering", nil)
	for _, name := range []string{"findings.json", companionName, dependenciesName} {
		q, err := openQuery(out)
		if err != nil {
			t.Fatal(err)
		}
		defer q.close()
		q.files = without{q.files, name}
		line, failed, err := q.validatePlan(runBuild(testEnv()))
		if text, _ := line.get("error").(string); err != nil || !failed || line.get("reason") != "plan_not_rebuilt" || text != name+": it cannot be read" {
			t.Errorf("without %s: %v, %v", name, line, err)
		}
	}
}

// The saved rows and the saved record are two sources of one target. When they differ, validate
// says so, and names other evidence only when the record does. Report makes both agree.
func TestPlanReadersDisagree(t *testing.T) {
	parallel(t)
	source := nodeFixtureRun(t, "node-ordering", nil)
	env := builtFrom(replayEnv(t, lifecycleTime), strings.Repeat("a", 40))
	expect(t, 0, env, "report", "--out", source)
	old := digest(get(t, filepath.Join(source, dependenciesName)))
	// The target of the row, in each place where the row has it.
	changeRow := func(t *testing.T, out string) string {
		rows := bytes.ReplaceAll(get(t, filepath.Join(out, dependenciesName)), []byte("2.0.0"), []byte("2.0.7"))
		put(t, filepath.Join(out, dependenciesName), rows)
		m := runManifest(t, out)
		m.Dependencies.SHA256 = digest(rows)
		writeManifest(t, out, m)
		if digest(rows) == old {
			t.Fatal("the row was not changed")
		}
		return digest(rows)
	}
	editPlan := func(t *testing.T, out string, pairs ...string) {
		put(t, filepath.Join(out, planName), swapped(t, get(t, filepath.Join(out, planName)), pairs...))
	}
	mismatch := planInvalid("plan_mismatch", "remediation-plan.json differs from what this build writes from the same evidence")
	for _, tc := range []struct {
		name   string
		change func(t *testing.T, out string)
		line   string
		exit   int
		target string // after report
	}{
		{"the target of the record", func(t *testing.T, out string) { editPlan(t, out, `"target":"2.0.0"`, `"target":"2.0.7"`) }, mismatch, 3, "2.0.0"},
		{"the target of the row", func(t *testing.T, out string) { changeRow(t, out) }, planNotice("plan_stale"), 0, "2.0.7"},
		{"the target of the row, and another build", func(t *testing.T, out string) {
			changeRow(t, out)
			editPlan(t, out, strings.Repeat("a", 40), strings.Repeat("b", 40))
		}, planNotice("plan_stale"), 0, "2.0.7"},
		{"the target of the row, and the record names the row", func(t *testing.T, out string) { editPlan(t, out, old, changeRow(t, out)) }, mismatch, 3, "2.0.7"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := copyBundle(t, source)
			tc.change(t, out)
			if got := validatedPlan(t, env, out, tc.exit); got != tc.line {
				t.Errorf("validate says\n%s\nwant\n%s", got, tc.line)
			}
			expect(t, 0, env, "report", "--out", out)
			if got := validatedPlan(t, env, out, 0); got != "" {
				t.Errorf("after report: %s", got)
			}
			steps := savedPlan(t, out).Projects[0].Steps
			if len(steps) != 1 || len(steps[0].Edits) == 0 || steps[0].Edits[0].Target != tc.target {
				t.Errorf("after report the steps are %+v, want the target %s", steps, tc.target)
			}
		})
	}
}

// A folder of an earlier build has no record. validate says of it what it said before, and report
// gives it one that names the evaluator of the folder and the build that runs.
func TestOldBundlesGetARecord(t *testing.T) {
	parallel(t)
	revision := strings.Repeat("c", 40)
	for name, evaluator := range map[string]int{"recommendations/legacy10": 10, "runtime/pre-target/node-ordering": 11,
		"runtime/pre-target/python-eol-plan": 11, "runtime/pre-target/expired/node-ordering": 11, "runtime/pre-target/expired/python-eol-plan": 11} {
		t.Run(name, func(t *testing.T) {
			env := builtFrom(replayEnv(t, lifecycleTime), revision)
			out := copyBundle(t, filepath.Join("..", "testdata", filepath.FromSlash(name)))
			rows := get(t, filepath.Join(out, dependenciesName))
			before := expect(t, 0, env, "query", "validate", "--bundle", out)
			// Without the build of the program validate does not look for a record at all.
			q, err := openQuery(out)
			if err != nil {
				t.Fatal(err)
			}
			defer q.close()
			lines, err := q.validate(queryOptions{})
			if err != nil {
				t.Fatal(err)
			}
			var want bytes.Buffer
			if err := writeLines(&want, lines, queryOptions{}); err != nil {
				t.Fatal(err)
			}
			if before.stdout != want.String() || before.stderr != "" || strings.Contains(before.stdout, planName) {
				t.Errorf("validate says\n%s%s\nwant\n%s", before.stdout, before.stderr, want.String())
			}
			expect(t, 0, env, "report", "--out", out)
			r := savedPlan(t, out)
			if r.Identity.Evaluator == nil || *r.Identity.Evaluator != evaluator || r.Identity.Build.VCSRevision != revision {
				t.Errorf("identity %+v", r.Identity)
			}
			if !bytes.Equal(get(t, filepath.Join(out, dependenciesName)), rows) {
				t.Error("report changed the rows")
			}
			after := expect(t, 0, env, "query", "validate", "--bundle", out)
			if strings.Contains(after.stdout, planName) {
				t.Errorf("the new record is not proven:\n%s", after.stdout)
			}
		})
	}
}

// One wrong file does not hide the other: evidence.json and the record each have their line.
func TestPlanAndEvidenceAreBothChecked(t *testing.T) {
	parallel(t)
	out := nodeFixtureRun(t, "node-ordering", nil)
	put(t, filepath.Join(out, evidenceName), swapped(t, get(t, filepath.Join(out, evidenceName)), `"complete":true`, `"complete":false`))
	got := queryRun(t, "validate", "--bundle", out)
	if got.code != 3 || !strings.Contains(got.stderr, "evidence_mismatch") || strings.Contains(got.stderr, planName) {
		t.Errorf("exit %d\n%s", got.code, got.stderr)
	}
	put(t, filepath.Join(out, planName), swapped(t, get(t, filepath.Join(out, planName)), `"target":"2.0.0"`, `"target":"3.0.0"`))
	got = queryRun(t, "validate", "--bundle", out)
	if got.code != 3 || got.stdout != "" || !strings.Contains(got.stderr, "evidence_mismatch") || !strings.Contains(got.stderr, "plan_mismatch") {
		t.Errorf("exit %d\n%s", got.code, got.stderr)
	}
}

// A comparison and a linked bundle use what a bundle found. A wrong plan does not stop them.
func TestPlanIsReadByValidateOnly(t *testing.T) {
	parallel(t)
	source := nodeFixtureRun(t, "node-ordering", nil)
	out := copyBundle(t, source)
	compare := []string{"compare", "--before", out, "--after", out}
	link := []string{"query", "evidence", "--bundle", source, "--link", out}
	wantCompare, wantLink := invoke(ownEnv(t, testEnv()), compare...), expect(t, 0, testEnv(), link...)
	put(t, filepath.Join(out, planName), []byte("{"))
	validatedPlan(t, testEnv(), out, 3)
	if got := invoke(ownEnv(t, testEnv()), compare...); got != wantCompare || got.stdout == "" {
		t.Errorf("compare: %+v, want %+v", got, wantCompare)
	}
	if got := expect(t, 0, testEnv(), link...); got != wantLink {
		t.Errorf("link: %+v, want %+v", got, wantLink)
	}
}

// The notice for another build shows two texts of the file. A version is cleaned as every text of
// a saved file is, and a revision is shown in its form only.
func TestPlanNoticeShowsNoOtherText(t *testing.T) {
	for _, tc := range []struct {
		name  string
		build remediationplan.ToolBuild
		want  string
	}{
		{"a release", remediationplan.ToolBuild{AuditVersion: "1.0.0", VCSRevision: strings.Repeat("a", 40)},
			`{"audit_version":"1.0.0","vcs_revision":"` + strings.Repeat("a", 40) + `"}`},
		{"no revision", remediationplan.ToolBuild{AuditVersion: "dev"}, `{"audit_version":"dev"}`},
		{"texts of another kind", remediationplan.ToolBuild{AuditVersion: "\x1b[31m /srv/of/somebody", VCSRevision: "\x1b[31mred"},
			`{"audit_version":"[31m [local path]"}`},
	} {
		got, err := writtenBy(tc.build).MarshalJSON()
		if err != nil || string(got) != tc.want {
			t.Errorf("%s: %s, want %s (%v)", tc.name, got, tc.want, err)
		}
	}
}

// audit query schema prints the published schema, and names it to who asks for another one.
func TestQueryPlanSchema(t *testing.T) {
	parallel(t)
	want, err := schema.Raw(schema.RemediationPlan)
	if err != nil {
		t.Fatal(err)
	}
	if got := queryOK(t, "schema", "remediation-plan"); got != string(want) {
		t.Error("schema remediation-plan is not the embedded file byte for byte")
	}
	if r := queryRun(t, "schema", "nothing"); r.code != exitUsage || !strings.Contains(r.stderr, "runtime-evidence, remediation-plan\"") {
		t.Errorf("exit %d, %s", r.code, r.stderr)
	}
}

// Each reason that comes from the findings, on bundles of real commands.
func TestNoPlanIsARecord(t *testing.T) {
	parallel(t)
	mixed := func(exit int, tools []string, args ...string) func(t *testing.T) string {
		return func(t *testing.T) string {
			fakeTools(t, tools...)
			dir := t.TempDir()
			out := filepath.Join(dir, "out")
			expect(t, exit, testEnv(), append([]string{"run", "--target", cloneFixture(t, dir, "npm/mixed"), "--out", out}, args...)...)
			return out
		}
	}
	for _, tc := range []struct {
		name, reason, look, of string
		affected               int
		run                    func(t *testing.T) string
	}{
		{"without --remediation-facts", remediationplan.NoPlanRecommendationsNotComputed, "remediation.json", remediationplan.OfAffectedCopies, 3,
			mixed(0, []string{"npm"})},
		{"excluded", remediationplan.NoPlanProjectNotAudited, "findings.json", remediationplan.OfPackages, 0, mixed(3, []string{"npm"}, "--ecosystems", "php")},
		{"failed without a finding", remediationplan.NoPlanProjectNotAudited, "findings.json", remediationplan.OfPackages, 0, mixed(3, nil)},
		{"an ecosystem that the evaluator cannot judge", remediationplan.NoPlanEvaluationUnsupported, "ecosystem", remediationplan.OfPackages, 10,
			func(t *testing.T) string {
				_, out, _ := runProbe(t, "--remediation-facts", "--sources", "osv")
				return out
			}},
		// The findings have the package, but an abandoned one is not an affected one.
		{"an abandoned package alone", remediationplan.NoPlanNothingAffected, "findings.json", remediationplan.OfPackages, 0, func(t *testing.T) string {
			fakeTools(t)
			dir := t.TempDir()
			target, out := filepath.Join(dir, "target"), filepath.Join(dir, "out")
			put(t, filepath.Join(target, "composer.json"), []byte("{}"))
			put(t, filepath.Join(target, "composer.lock"), []byte(`{"packages":[{"name":"sensio/framework-extra-bundle","version":"v6.2.10"}],"packages-dev":[]}`))
			saved := filepath.Join(composerFixture, "outputs", "abandoned.json")
			expect(t, 0, testEnv(), "ingest", "--target", target, "--out", out, "--composer-all", saved, "--composer-prod", saved)
			if len(findings(t, out).Projects[0].Libraries) != 1 {
				t.Fatal("the findings lost the abandoned package")
			}
			return out
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := tc.run(t)
			r := savedPlan(t, out)
			p := r.Projects[0]
			if noPlanReason(p) != tc.reason || p.Affected.Of != tc.of || *p.Affected.Value != tc.affected || p.Source != remediationplan.SourceNone {
				t.Errorf("%+v, affected %d %s", p.NoPlan, *p.Affected.Value, p.Affected.Of)
			}
			if !strings.Contains(p.NoPlan.Look, tc.look) {
				t.Errorf("look %q has no %q", p.NoPlan.Look, tc.look)
			}
			if slices.ContainsFunc(r.Identity.Inputs, func(f remediationplan.InputFile) bool { return f.Path == "" || f.SHA256 == "" }) {
				t.Errorf("a file that was not saved is named: %v", r.Identity.Inputs)
			}
			before := get(t, filepath.Join(out, planName))
			if got := validatedPlan(t, testEnv(), out, 0); got != "" {
				t.Errorf("validate says %s", got)
			}
			if got := invoke(ownEnv(t, testEnv()), "report", "--out", out); len(planLinesOf(got.stderr)) != 0 || !bytes.Equal(get(t, filepath.Join(out, planName)), before) {
				t.Errorf("report wrote another record: %s", got.stderr)
			}
		})
	}

	// A project fails when one of its lockfiles could not be audited. The findings of the other one stay.
	t.Run("failed with findings", func(t *testing.T) {
		fakeTools(t)
		root := t.TempDir()
		target := filepath.Join(root, "target")
		put(t, filepath.Join(target, "uv.lock"), fixture(t, "osv-scanner/uv", "uv.lock"))
		put(t, filepath.Join(target, "poetry.lock"), fixture(t, "osv-scanner/poetry", "poetry.lock"))
		put(t, filepath.Join(root, "uv.json"), fixture(t, "osv-scanner/uv", "audit.json"))
		put(t, filepath.Join(root, "bad.json"), []byte("{bad"))
		out := filepath.Join(root, "out")
		expect(t, 3, testEnv(), "ingest", "--target", target, "--out", out,
			"--osv-python", ".::uv.lock="+filepath.Join(root, "uv.json"), "--osv-python", ".::poetry.lock="+filepath.Join(root, "bad.json"))
		f, p := findings(t, out).Projects[0], savedPlan(t, out).Projects[0]
		if f.Status != "failed" || noPlanReason(p) != remediationplan.NoPlanRecommendationsNotComputed || *p.Affected.Value == 0 {
			t.Errorf("status %s, %+v, affected %+v", f.Status, p.NoPlan, p.Affected)
		}
	})
}

// Report leaves the record of a folder whose files it cannot tie to the evidence, and says so once.
// Without a record it says nothing. The exit code stays.
func TestPlanWithoutRawIsNotChecked(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, target, source)
	remove := func(name string) func(t *testing.T, out string) {
		return func(t *testing.T, out string) {
			if err := os.RemoveAll(filepath.Join(out, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	extend := func(name string) func(t *testing.T, out string) {
		return func(t *testing.T, out string) {
			put(t, filepath.Join(out, name), append(get(t, filepath.Join(out, name)), '\n'))
		}
	}
	for _, tc := range []struct {
		name, reason string
		damage       func(t *testing.T, out string)
	}{
		{"no raw/", "raw/run.json is missing", remove("raw")},
		{"no run.json", "raw/run.json is missing", remove("raw/run.json")},
		{"a manifest that cannot be read", "raw/run.json: invalid or unsupported run manifest", func(t *testing.T, out string) {
			put(t, filepath.Join(out, "raw", "run.json"), []byte("{}\n"))
		}},
		{"other findings", "findings.json: digest_mismatch", extend("findings.json")},
		{"another companion", "remediation.json: digest_mismatch", extend(companionName)},
		{"other rows", "dependencies.jsonl: digest_mismatch", extend(dependenciesName)},
		{"no rows", "dependencies.jsonl: ", remove(dependenciesName)},
		{"another companion beside rows that were not written", "remediation.json: digest_mismatch", func(t *testing.T, out string) {
			m := runManifest(t, out)
			m.Digest, m.Dependencies, m.Limits = nil, nil, append(m.Limits, digestUnbalanced)
			writeManifest(t, out, m)
			extend(companionName)(t, out)
		}},
		{"no rows named, and raw evidence that is damaged", "the rows cannot be built: ", func(t *testing.T, out string) {
			m := runManifest(t, out)
			m.Digest, m.Dependencies = nil, nil
			writeManifest(t, out, m)
			extend("raw/projects/1/package-lock.json")(t, out)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, without := filepath.Join(t.TempDir(), "out"), filepath.Join(t.TempDir(), "without")
			copyTree(t, source, out)
			tc.damage(t, out)
			copyTree(t, out, without)
			if err := os.Remove(filepath.Join(without, planName)); err != nil {
				t.Fatal(err)
			}
			before := []byte("whatever somebody wrote here\n")
			put(t, filepath.Join(out, planName), before)
			got, bare := invoke(ownEnv(t, env), "report", "--out", out), invoke(ownEnv(t, env), "report", "--out", without)
			want := "plan: remediation-plan.json was not checked against the evidence: " + tc.reason
			if lines := planLinesOf(got.stderr); len(lines) != 1 || !strings.HasPrefix(lines[0], want) {
				t.Errorf("stderr %q, want %q", got.stderr, want)
			}
			if !bytes.Equal(get(t, filepath.Join(out, planName)), before) {
				t.Error("the record was changed")
			}
			if len(planLinesOf(bare.stderr)) != 0 || fileExists(filepath.Join(without, planName)) {
				t.Errorf("without a record: stderr %q", bare.stderr)
			}
			if got.code != 0 || bare.code != 0 {
				t.Errorf("exit %d with a record, %d without; want 0", got.code, bare.code)
			}
			// Without its manifest nobody can prove the record, and validate says what is missing.
			if tc.reason == "raw/run.json is missing" {
				got := expect(t, 3, env, "query", "validate", "--bundle", out)
				if want := `{"error":"missing","file":"raw/run.json"}` + "\n"; got.stderr != want || got.stdout != "" {
					t.Errorf("validate says %s%s, want %s", got.stdout, got.stderr, want)
				}
			}
		})
	}
}
