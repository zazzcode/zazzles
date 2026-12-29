package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// reportCommand is audit report as the harness runs it, for the tests that call it directly.
func reportCommand(args []string, stdout, stderr io.Writer) int {
	return reportWith(args, testEnv(), stdout, stderr)
}

// savedPlan reads the record of a bundle as another program would: against the published schema,
// and then into its types.
func savedPlan(t *testing.T, out string) remediationplan.Record {
	t.Helper()
	data := get(t, filepath.Join(out, planName))
	if err := schema.Validate(schema.RemediationPlan, data, schema.Current); err != nil {
		t.Fatalf("%s breaks its schema: %v", planName, err)
	}
	r, err := remediationplan.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// planOf is the part of one project.
func planOf(t *testing.T, r remediationplan.Record, dir string) remediationplan.Project {
	t.Helper()
	i := slices.IndexFunc(r.Projects, func(p remediationplan.Project) bool { return p.Dir == dir })
	if i < 0 {
		t.Fatalf("the record has no project %s", dir)
	}
	return r.Projects[i]
}

func noPlanReason(p remediationplan.Project) string {
	if p.NoPlan == nil {
		return ""
	}
	return p.NoPlan.Reason
}

func planLinesOf(stderr string) []string {
	var lines []string
	for line := range strings.Lines(stderr) {
		if strings.HasPrefix(line, "plan: ") {
			lines = append(lines, strings.TrimSuffix(line, "\n"))
		}
	}
	return lines
}

// setBuildPlan replaces the function that places the steps, for one test.
func setBuildPlan(t *testing.T, build func(remediationplan.Input) (remediationplan.Record, error)) {
	t.Helper()
	serial(t)
	saved := buildPlan
	t.Cleanup(func() { buildPlan = saved })
	buildPlan = build
}

// mixedRepository is a repository with two npm projects whose copies are computed and a PHP
// project whose copies are not, in the folder php, with the arguments that audit it offline from
// saved tool files.
func mixedRepository(t *testing.T, dir, php string) ([]string, Env) {
	t.Helper()
	fakeTools(t)
	target, tools := filepath.Join(dir, "target"), filepath.Join(dir, "tools")
	manifest, lock := nodeRecommendationLock(true)
	native := filepath.Join(tools, "npm.json")
	put(t, native, []byte(nodeRecommendationNative(false)))
	args := []string{"ingest", "--target", target, "--sources", "osv", "--remediation-facts", "--min-release-age=0"}
	for _, p := range [][2]string{{"a-node", "^1.0.0"}, {"b-node", "1.0.0"}} {
		project, declared := p[0], p[1]
		// The two need different steps for one package: only the first range admits its repair.
		pinned := strings.NewReplacer(`"`+recommendationDirect+`":"^1.0.0"`, `"`+recommendationDirect+`":"`+declared+`"`)
		put(t, filepath.Join(target, project, "package.json"), []byte(pinned.Replace(manifest)))
		put(t, filepath.Join(target, project, "package-lock.json"), []byte(pinned.Replace(lock)))
		args = append(args, "--npm-all", project+"="+native, "--npm-prod", project+"="+native)
	}
	manifest, lock, all, prod := phpRecommendationFixture()
	put(t, filepath.Join(target, php, "composer.json"), []byte(manifest))
	put(t, filepath.Join(target, php, "composer.lock"), []byte(lock))
	put(t, filepath.Join(tools, "all.json"), []byte(all))
	put(t, filepath.Join(tools, "prod.json"), []byte(prod))
	args = append(args, "--composer-all", php+"="+filepath.Join(tools, "all.json"), "--composer-prod", php+"="+filepath.Join(tools, "prod.json"))
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "repo.packagist.org" {
			return packagistFixtureResponse(req)
		}
		return npmRecommendationResponse(req)
	})
	return args, env
}

// A run and its replay on another day give one record, although findings.json differs. So does the
// bundle in another folder, and report.
func TestPlanRecordReplays(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, source string
		exit         int
		run          func(t *testing.T) string
	}{
		{"npm with rows and a runtime", remediationplan.SourceRows, 0, func(t *testing.T) string { return nodeFixtureRun(t, "node-ordering", nil) }},
		{"Python with plan actions", remediationplan.SourcePlanActions, 0, func(t *testing.T) string {
			return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), nil)
		}},
		{"three projects", remediationplan.SourceRows, 0, func(t *testing.T) string {
			dir := t.TempDir()
			args, env := mixedRepository(t, dir, "c-php")
			out := filepath.Join(dir, "out")
			expect(t, 0, env, append(args, "--out", out)...)
			return out
		}},
		{"npm without recommendations", remediationplan.SourceNone, 1, func(t *testing.T) string {
			fakeTools(t, "npm")
			dir := t.TempDir()
			out := filepath.Join(dir, "out")
			expect(t, 1, testEnv(), "run", "--target", cloneFixture(t, dir, "npm/mixed"), "--out", out, "--fail-on", "high")
			return out
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := tc.run(t)
			r := savedPlan(t, out)
			if r.Projects[0].Source != tc.source {
				t.Errorf("the steps come from %s, want %s", r.Projects[0].Source, tc.source)
			}
			want := get(t, filepath.Join(out, planName))
			same := func(name, dir string) {
				t.Helper()
				if got := get(t, filepath.Join(dir, planName)); !bytes.Equal(got, want) {
					t.Errorf("%s:\n got %s\nwant %s", name, got, want)
				}
			}
			later := testEnv()
			later.Now = func() time.Time { return fixedTime.AddDate(0, 7, 3) }
			later.packageTransport, later.advisoryTransport = failingTransport(t), failingTransport(t)
			replay := filepath.Join(t.TempDir(), "replay")
			expect(t, tc.exit, later, "ingest", "--raw", out, "--out", replay)
			same("a replay on another day", replay)
			if bytes.Equal(get(t, filepath.Join(out, "findings.json")), get(t, filepath.Join(replay, "findings.json"))) {
				t.Error("findings.json is equal, so the replay shows nothing")
			}
			moved := filepath.Join(t.TempDir(), "another name")
			copyTree(t, out, moved)
			if err := os.Remove(filepath.Join(moved, planName)); err != nil {
				t.Fatal(err)
			}
			expect(t, tc.exit, later, "report", "--out", moved)
			same("report in another folder", moved)
		})
	}

	// --pretty indents remediation.json, so its digest is another one. Nothing else differs.
	t.Run("pretty", func(t *testing.T) {
		dir := t.TempDir()
		target, env := recommendationFixture(t, dir)
		plain, pretty := filepath.Join(dir, "plain"), filepath.Join(dir, "pretty")
		recommendationRun(t, env, target, plain)
		recommendationRun(t, env, target, pretty, "--pretty")
		sum := func(out string) []byte { return []byte(digest(get(t, filepath.Join(out, companionName)))) }
		if bytes.Equal(sum(plain), sum(pretty)) {
			t.Fatal("--pretty changed nothing in remediation.json")
		}
		got := bytes.Replace(get(t, filepath.Join(pretty, planName)), sum(pretty), sum(plain), 1)
		if want := get(t, filepath.Join(plain, planName)); !bytes.Equal(got, want) {
			t.Errorf("--pretty changed the record:\n got %s\nwant %s", got, want)
		}
	})
}

// The record names what it was made from: the two files, with the digests of the manifest, and
// neither findings.json nor a time. Its build is the program that writes it, not that of the run.
func TestPlanIdentity(t *testing.T) {
	parallel(t)
	built := func(revision, modified string) func() (*debug.BuildInfo, bool) {
		settings := []debug.BuildSetting{{Key: "vcs.revision", Value: revision}, {Key: "vcs.modified", Value: modified}}
		return func() (*debug.BuildInfo, bool) { return &debug.BuildInfo{Settings: settings}, true }
	}
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	first, second := strings.Repeat("a", 40), strings.Repeat("b", 40)
	env.buildInfo = built(first, "false")
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out)
	r := savedPlan(t, out)
	inputs := []remediationplan.InputFile{{Path: companionName, SHA256: digest(get(t, filepath.Join(out, companionName)))},
		{Path: dependenciesName, SHA256: digest(get(t, filepath.Join(out, dependenciesName)))}}
	if !reflect.DeepEqual(r.Identity.Inputs, inputs) {
		t.Errorf("inputs %v, want %v", r.Identity.Inputs, inputs)
	}
	if r.Identity.Target != "target" || r.Identity.Revision != nil || r.Identity.Evaluator == nil || *r.Identity.Evaluator != recommendationEvaluator {
		t.Errorf("identity %+v", r.Identity)
	}
	unmodified := false
	if want := (remediationplan.ToolBuild{AuditVersion: version, VCSRevision: first, VCSModified: &unmodified}); !reflect.DeepEqual(r.Identity.Build, want) {
		t.Errorf("build %+v", r.Identity.Build)
	}

	// Each writer names itself. The manifest keeps the build of the run.
	env.buildInfo = built(second, "true")
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	expect(t, 0, env, "report", "--out", out)
	for name, folder := range map[string]string{"ingest --raw": replay, "report": out} {
		again := savedPlan(t, folder)
		if again.Identity.Build.VCSRevision != second || again.Identity.Build.VCSModified == nil || !*again.Identity.Build.VCSModified {
			t.Errorf("%s: build %+v", name, again.Identity.Build)
		}
		if saved := runManifest(t, folder).Run.Build.VCSRevision; saved != first {
			t.Errorf("%s: run.json names the build %s", name, saved)
		}
		if again.Identity.Build = r.Identity.Build; !reflect.DeepEqual(again, r) {
			t.Errorf("%s changed more than the build: %+v", name, again)
		}
	}

	// A checkout has a revision, and a run without an evaluation has neither an evaluator nor a companion.
	bare := filepath.Join(dir, "bare")
	fakeTools(t, "npm")
	expect(t, 0, testEnv(), "run", "--target", cloneFixture(t, dir, "npm/mixed"), "--out", bare)
	f := findings(t, bare)
	f.TargetRevision = first
	encoded, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	before := savedPlan(t, bare).Identity
	put(t, filepath.Join(bare, "findings.json"), append(encoded, '\n'))
	expect(t, 0, testEnv(), "report", "--out", bare)
	after := savedPlan(t, bare).Identity
	if before.Evaluator != nil || before.Revision != nil || after.Revision == nil || *after.Revision != first {
		t.Errorf("identity without a revision %+v, with one %+v", before, after)
	}
	if before.FactsSHA256 == after.FactsSHA256 || !reflect.DeepEqual(before.Inputs, after.Inputs) {
		t.Errorf("the facts changed and the files did not: %+v, %+v", before, after)
	}
}

// Every command of a bundle writes the record, after the rows and evidence.json and before the
// reports, and never leaves an older one.
func TestEveryCommandWritesThePlan(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	all, prod := filepath.Join(target, "all.json"), filepath.Join(target, "prod.json")
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, target, source)
	saved := buildPlan
	var seen []string // the staged files of each command when the record is made
	out := filepath.Join(dir, "out")
	setBuildPlan(t, func(in remediationplan.Input) (remediationplan.Record, error) {
		canonical, err := canonicalOutput(out)
		if err != nil {
			t.Fatal(err)
		}
		entries, err := os.ReadDir(filepath.Join(canonical, ".audit-publish", "next"))
		if err != nil {
			t.Fatalf("the record is not made during the publish: %v", err)
		}
		for _, e := range entries {
			seen = append(seen, e.Name())
		}
		return saved(in)
	})
	detail := []string{"--sources", "osv", "--remediation-facts", "--min-release-age=0"}
	for _, tc := range []struct {
		name   string
		args   []string
		reason string // why the record has no plan, "" when it has one
	}{
		{"run", append([]string{"run", "--target", target, "--out", out, "--replace"}, detail...), ""},
		{"ingest with tool files", append([]string{"ingest", "--target", target, "--out", out, "--replace", "--npm-all", all, "--npm-prod", prod}, detail...), ""},
		{"ingest --raw", []string{"ingest", "--raw", source, "--out", out, "--replace"}, ""},
		{"ingest --raw --reevaluate", []string{"ingest", "--raw", source, "--out", out, "--replace", "--reevaluate"}, ""},
		{"enrich", []string{"enrich", "--out", out, "--sources", "osv"}, remediationplan.NoPlanRecommendationsNotComputed},
		{"enrich --remediation-facts", append([]string{"enrich", "--out", out}, detail...), ""},
		{"report", []string{"report", "--out", out}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.RemoveAll(out); err != nil {
				t.Fatal(err)
			}
			copyTree(t, source, out)
			sound := get(t, filepath.Join(source, planName))
			changed := bytes.Replace(sound, []byte("1.1.0"), []byte("9.9.9"), 1)
			if bytes.Equal(changed, sound) {
				t.Fatal("the record was not changed")
			}
			put(t, filepath.Join(out, planName), changed)
			seen = nil
			expect(t, 0, env, tc.args...)
			r := savedPlan(t, out)
			if got := noPlanReason(r.Projects[0]); got != tc.reason || (got == "") != (len(r.Projects[0].Steps) > 0) {
				t.Errorf("no plan because of %q, %d steps; want %q", got, len(r.Projects[0].Steps), tc.reason)
			}
			// Saved tool files come without a scan for usage, so their rows are others and so is the plan.
			sameEvidence := tc.reason == "" && tc.name != "ingest with tool files"
			if sameEvidence && !bytes.Equal(get(t, filepath.Join(out, planName)), sound) {
				t.Error("the record is not that of the first run")
			}
			if bytes.Contains(get(t, filepath.Join(out, planName)), []byte("9.9.9")) {
				t.Error("the older record is still there")
			}
			// Report writes no rows of its own when the bundle has them.
			for name, before := range map[string]bool{evidenceName: true, dependenciesName: tc.name != "report", "report.html": false, "summary.md": false} {
				if slices.Contains(seen, name) != before {
					t.Errorf("%s written before the record: %v, want %v; staged were %v", name, !before, before, seen)
				}
			}
		})
	}

	t.Run("enrich without raw", func(t *testing.T) {
		if err := os.RemoveAll(filepath.Join(out, "raw")); err != nil {
			t.Fatal(err)
		}
		if !fileExists(filepath.Join(out, planName)) {
			t.Fatal("there is no older record")
		}
		got := expect(t, 0, env, "enrich", "--out", out, "--sources", "osv")
		if fileExists(filepath.Join(out, planName)) || len(planLinesOf(got.stderr)) != 0 {
			t.Errorf("the older record is still there, or the command speaks of it: %s", got.stderr)
		}
	})
}

// When the record cannot be made nothing else is lost: the older one is gone, one line says why,
// and the command ends with 3, also when a threshold is met.
func TestPlanNotWrittenIsSaid(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, target, source)
	sound := buildPlan
	fails := func(remediationplan.Input) (remediationplan.Record, error) {
		return remediationplan.Record{}, errors.New(`project "." (npm) is given twice`)
	}
	tooLarge := func(in remediationplan.Input) (remediationplan.Record, error) {
		r, err := sound(in)
		r.Identity.Target = strings.Repeat("a", remediationplan.FileLimit)
		return r, err
	}
	unreadable := func(in remediationplan.Input) (remediationplan.Record, error) {
		r, err := sound(in)
		r.Algorithm++
		return r, err
	}
	setBuildPlan(t, sound)
	detail := []string{"--sources", "osv", "--remediation-facts", "--min-release-age=0"}
	const twice = `plan: not written: project "." (npm) is given twice`
	run := append([]string{"run", "--target", target, "--replace"}, detail...)
	for _, tc := range []struct {
		name  string
		args  []string
		exit  int // without the failure
		build func(remediationplan.Input) (remediationplan.Record, error)
		text  string
	}{
		{"run", run, 0, fails, twice},
		{"run with its threshold met", append(slices.Clone(run), "--fail-on", "high"), 1, fails, twice},
		{"ingest --raw", []string{"ingest", "--raw", source, "--replace"}, 0, fails, twice},
		{"enrich", []string{"enrich", "--sources", "osv"}, 0, fails, twice},
		{"report", []string{"report"}, 0, fails, twice},
		{"over the limit", []string{"report"}, 0, tooLarge, "plan: not written: the record has "},
		{"a record that nobody could read", []string{"report"}, 0, unreadable, "plan: not written: remediation-plan.json was made by algorithm 2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The two commands write into one path, one after the other, so that nothing else can differ.
			out := filepath.Join(t.TempDir(), "out")
			args := append(slices.Clone(tc.args), "--out", out)
			copyTree(t, source, out)
			buildPlan = sound
			expect(t, tc.exit, env, args...)
			want := treeDigests(t, out)
			if want[planName] == "" {
				t.Fatal("the command without the failure wrote no record")
			}
			if err := os.RemoveAll(out); err != nil {
				t.Fatal(err)
			}
			copyTree(t, source, out)
			buildPlan = tc.build
			got := expect(t, 3, env, args...)
			if lines := planLinesOf(got.stderr); len(lines) != 1 || !strings.HasPrefix(lines[0], tc.text) {
				t.Errorf("stderr %q", got.stderr)
			}
			if !strings.Contains(got.stdout, "report.html") {
				t.Errorf("stdout %q", got.stdout)
			}
			delete(want, planName)
			if files := treeDigests(t, out); !maps.Equal(files, want) {
				t.Errorf("files\n%v\nwant\n%v", files, want)
			}
		})
	}

	// The same is said when the staged files cannot be read back.
	buildPlan = sound
	open := queryFiles
	t.Cleanup(func() { queryFiles = open })
	for _, name := range []string{"raw/run.json", dependenciesName, companionName, "findings.json"} {
		queryFiles = func(dir string) (schema.Files, func() error, error) {
			files, closer, err := open(dir)
			return without{files, name}, closer, err
		}
		out := filepath.Join(t.TempDir(), "out")
		got := expect(t, 3, env, "ingest", "--raw", source, "--out", out)
		if lines := planLinesOf(got.stderr); len(lines) != 1 || !strings.HasPrefix(lines[0], "plan: not written: "+name+": ") || fileExists(filepath.Join(out, planName)) {
			t.Errorf("without %s: stderr %q", name, got.stderr)
		}
	}
}

// without is a bundle in which one file cannot be read.
type without struct {
	schema.Files
	name string
}

func (w without) Read(name string, limit int64) ([]byte, error) {
	if name == w.name {
		return nil, errors.New("it cannot be read")
	}
	return w.Files.Read(name, limit)
}

// A project whose steps have no place says so in the record. The other projects keep the plan
// that they have alone, a line names the project, and the exit code stays.
func TestOnePlanMissingIsSaid(t *testing.T) {
	dir := t.TempDir()
	args, env := mixedRepository(t, dir, "c-php")
	sound := buildPlan
	setBuildPlan(t, sound)
	alone := filepath.Join(dir, "alone")
	expect(t, 0, env, append(args, "--out", alone)...)
	whole := savedPlan(t, alone)
	for _, p := range whole.Projects {
		if p.NoPlan != nil {
			t.Fatalf("%s has no plan: %+v", p.Dir, p.NoPlan)
		}
	}
	for _, missing := range whole.Projects {
		t.Run(missing.Dir, func(t *testing.T) {
			// The steps of the project need one that nobody has.
			buildPlan = func(in remediationplan.Input) (remediationplan.Record, error) {
				for i, p := range in.Projects {
					if p.Dir == missing.Dir {
						in.Projects[i].Plan.Steps = slices.Clone(p.Plan.Steps)
						in.Projects[i].Plan.Steps[0].Needs = []string{"nobody"}
					}
				}
				return sound(in)
			}
			line := []string{"plan: project " + missing.Dir + ": not placed: input"}
			out := filepath.Join(t.TempDir(), "out")
			for _, command := range [][]string{append(slices.Clone(args), "--out", out), {"ingest", "--raw", alone, "--out", out, "--replace"}, {"report", "--out", out}} {
				got := expect(t, 0, env, command...)
				if lines := planLinesOf(got.stderr); !slices.Equal(lines, line) {
					t.Errorf("%s: stderr %q", command[0], got.stderr)
				}
				for _, p := range savedPlan(t, out).Projects {
					if p.Dir == missing.Dir {
						if noPlanReason(p) != remediationplan.NoPlanNotPlaced || len(p.Steps) != 0 || p.Shape != remediationplan.ShapeNone {
							t.Errorf("%s: %+v", p.Dir, p)
						}
					} else if !reflect.DeepEqual(p, planOf(t, whole, p.Dir)) {
						t.Errorf("%s lost its plan: %+v", p.Dir, p)
					}
				}
			}
		})
	}
	// The threshold decides the exit code as without the failure.
	got := expect(t, 1, env, append(slices.Clone(args), "--out", filepath.Join(dir, "threshold"), "--fail-on", "high")...)
	if len(planLinesOf(got.stderr)) != 1 {
		t.Errorf("stderr %q", got.stderr)
	}
}

// Without its rows an npm project shows the reason and not the smaller plan of its candidates,
// whether it is the project that has no balance or one that the digest did not reach. A project
// whose copies are not computed never had rows and keeps its plan.
func TestUnwrittenDigestShowsNoSmallerPlan(t *testing.T) {
	dir := t.TempDir()
	args, env := mixedRepository(t, dir, "c-php")
	normal := filepath.Join(dir, "normal")
	expect(t, 0, env, append(args, "--out", normal)...)
	whole := savedPlan(t, normal)
	serial(t)
	saved := buildRecords
	t.Cleanup(func() { buildRecords = saved })
	for _, tc := range []struct{ name, project, limit string }{
		{"the first project", "a-node", digestUnbalanced},
		{"the second project", "b-node", digestUnbalanced},
		{"a record over its limit", "", digestOverCap},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buildRecords = func(in depdigest.Input) depdigest.Result {
				if tc.project == "" {
					r := saved(in)
					r.Unbalanced, r.Limit, r.Records = "a record exceeds its limit", depdigest.LimitOverCap, nil
					return r
				}
				in.Candidates = slices.Clone(in.Candidates)
				for i, c := range in.Candidates {
					if c.Dir == tc.project {
						plan := *c.Plan
						plan.Actions = nil // Nothing clears what the plan covers.
						in.Candidates[i].Plan = &plan
					}
				}
				return saved(in)
			}
			out := filepath.Join(t.TempDir(), "out")
			got := expect(t, 0, env, append(args, "--out", out)...)
			if !strings.Contains(got.stderr, "digest: not written ("+tc.limit+")") || len(planLinesOf(got.stderr)) != 0 {
				t.Fatalf("stderr %q", got.stderr)
			}
			check := func(name string) {
				t.Helper()
				r := savedPlan(t, out)
				for _, p := range r.Projects[:2] {
					if noPlanReason(p) != remediationplan.NoPlanDigestUnbalanced || len(p.Steps) != 0 || !strings.Contains(p.NoPlan.Look, tc.limit) {
						t.Errorf("%s, %s: %+v, %d steps", name, p.Dir, p.NoPlan, len(p.Steps))
					}
					if want := planOf(t, whole, p.Dir).Affected; !reflect.DeepEqual(p.Affected, want) {
						t.Errorf("%s, %s: affected %+v, want %+v", name, p.Dir, p.Affected, want)
					}
				}
				if php := planOf(t, r, "c-php"); !reflect.DeepEqual(php, planOf(t, whole, "c-php")) || len(php.Steps) == 0 {
					t.Errorf("%s: PHP lost its plan: %+v", name, php)
				}
				if inputs := r.Identity.Inputs; len(inputs) != 1 || inputs[0].Path != companionName {
					t.Errorf("%s: inputs %v", name, inputs)
				}
			}
			check("run")
			before := get(t, filepath.Join(out, planName))
			expect(t, 0, env, "report", "--out", out)
			check("report")
			if !bytes.Equal(before, get(t, filepath.Join(out, planName))) {
				t.Error("report gave other bytes")
			}
			// With a digest that can be written the rows and the plan are back.
			buildRecords = saved
			expect(t, 0, env, "report", "--out", out)
			if !bytes.Equal(get(t, filepath.Join(out, planName)), get(t, filepath.Join(normal, planName))) {
				t.Error("the record is not that of a run with a digest")
			}
		})
	}

	// A bundle from before the digest names neither rows nor a limit.
	t.Run("a bundle from before the digest", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "out")
		copyTree(t, normal, out)
		m := runManifest(t, out)
		m.Digest, m.Dependencies = nil, nil
		writeManifest(t, out, m)
		for _, name := range []string{digestName, dependenciesName, planName} {
			if err := os.Remove(filepath.Join(out, name)); err != nil {
				t.Fatal(err)
			}
		}
		old := filepath.Join(t.TempDir(), "old")
		copyTree(t, out, old)
		expect(t, 0, env, "report", "--out", out)
		if !bytes.Equal(get(t, filepath.Join(out, planName)), get(t, filepath.Join(normal, planName))) {
			t.Error("report did not take the rows that it built")
		}
		buildRecords = func(in depdigest.Input) depdigest.Result {
			r := saved(in)
			r.Unbalanced, r.Records = "a copy has no row", nil
			return r
		}
		expect(t, 0, env, "report", "--out", old)
		r := savedPlan(t, old)
		if noPlanReason(r.Projects[0]) != remediationplan.NoPlanDigestUnbalanced || r.Projects[2].NoPlan != nil {
			t.Errorf("a digest that report could not write: %+v", r.Projects)
		}
	})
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
			r := savedPlan(t, tc.run(t))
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

// The lockfile of a step is named when the findings have one, and stays open when a project has
// several and nothing says which one the step changes.
func TestPlanNamesTheLockfile(t *testing.T) {
	parallel(t)
	files := func(fixture string, edit func(string)) (after []string) {
		out := pythonFixtureRun(t, fixture, pythonFixtureRegistry(t, fixture, nil), edit)
		for _, s := range savedPlan(t, out).Projects[0].Steps {
			after = append(after, s.InstalledAfter.File)
			if s.InstalledAfter.File == "" && !slices.ContainsFunc(s.Open, func(o remediationplan.Open) bool { return o.About == "installed_after.file" }) {
				t.Errorf("%s does not say why it names no lockfile", s.ID)
			}
		}
		return after
	}
	single := func(target string) {
		if err := os.Remove(filepath.Join(target, "Pipfile.lock")); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name string
		edit func(string)
		want string
	}{{"two lockfiles", nil, ""}, {"one lockfile", single, "uv.lock"}} {
		after := files("python-markers", tc.edit)
		if len(after) == 0 || slices.ContainsFunc(after, func(f string) bool { return f != tc.want }) {
			t.Errorf("%s: the steps name %q, want %q", tc.name, after, tc.want)
		}
	}
	// Two projects can share a folder. Each has its own evidence and its own lockfile.
	for _, php := range []string{"c-php", "b-node"} {
		dir := t.TempDir()
		args, env := mixedRepository(t, dir, php)
		out := filepath.Join(dir, "out")
		expect(t, 0, env, append(args, "--out", out)...)
		for _, p := range savedPlan(t, out).Projects {
			lock, prefix := "package-lock.json", "zazzles-fixture-"
			if p.Ecosystem == "php" {
				lock, prefix = "composer.lock", "fixture/"
			}
			if len(p.Steps) == 0 {
				t.Errorf("%s (%s) has no plan: %+v", p.Dir, p.Ecosystem, p.NoPlan)
			}
			for _, s := range p.Steps {
				if s.InstalledAfter.File != p.Dir+"/"+lock || !strings.HasPrefix(s.Name, prefix) {
					t.Errorf("%s (%s): step %s names %q", p.Dir, p.Ecosystem, s.ID, s.InstalledAfter.File)
				}
			}
		}
	}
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
		})
	}
}

// One name chooses the typed facts of an ecosystem. An unknown one has none.
func TestPlanFacts(t *testing.T) {
	for name, want := range map[string][3]bool{"npm": {true, true, true}, "pnpm": {true, true, true}, "yarn": {true, true, true},
		"php": {true, true, true}, "python": {false, true, true}, "maven": {false, true, false}, "nobody": {}} {
		lines, versions, ranges := planFacts(name)
		if got := [3]bool{lines, versions != nil, ranges != nil}; got != want {
			t.Errorf("%s: lines, versions and ranges %v, want %v", name, got, want)
		}
	}
}

// The published schema is the one that the types are tested against.
func TestPublishedPlanSchemaIsTheDraft(t *testing.T) {
	published, err := schema.Raw(schema.RemediationPlan)
	if err != nil {
		t.Fatal(err)
	}
	draft := get(t, filepath.Join("..", "..", "internal", "remediationplan", "testdata", schema.RemediationPlan))
	if !bytes.Equal(published, draft) {
		t.Error("audit/schema/" + schema.RemediationPlan + " differs from the draft beside the types")
	}
	if name, ok := schema.ForIdentifier(remediationplan.Schema); !ok || name != schema.RemediationPlan {
		t.Errorf("%s has the schema %q", remediationplan.Schema, name)
	}
	if schema.RemediationPlanLimit != remediationplan.FileLimit {
		t.Error("the bundle's reader has another limit than the writer")
	}
}
