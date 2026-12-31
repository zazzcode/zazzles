package cli

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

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
		{"a record that nobody could read", []string{"report"}, 0, unreadable, fmt.Sprint("plan: not written: remediation-plan.json was made by algorithm ", remediationplan.Algorithm+1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The two commands write into one path, one after the other, so that nothing else can differ.
			out := filepath.Join(t.TempDir(), "out")
			args := append(slices.Clone(tc.args), "--out", out)
			copyTree(t, source, out)
			buildPlan = sound
			whole := expect(t, tc.exit, env, args...)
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
				t.Fatalf("stderr %q", got.stderr)
			}
			// The streams are those of the command without the failure, and the line comes last.
			said := strings.TrimSuffix(got.stderr, planLinesOf(got.stderr)[0]+"\n")
			if got.stdout != whole.stdout || !strings.Contains(got.stdout, "report.html") || said != whole.stderr {
				t.Errorf("stdout %q, stderr %q; without the failure %q, %q", got.stdout, got.stderr, whole.stdout, whole.stderr)
			}
			delete(want, planName)
			delete(want, "remediation-plan.html") // Slice 03 adds the page: without the record there is no page.
			files := treeDigests(t, out)
			if files["report.html"] == want["report.html"] {
				t.Error("the report links a page that is not there")
			}
			delete(want, "report.html") // Without the page the report keeps its own recommendations.
			delete(files, "report.html")
			if !maps.Equal(files, want) {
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

// What the console shows, in its order: the projects and the threshold, the digest's notice, the
// lines about the plan. A missing record takes nothing from standard output.
func TestPlanLinesStandLast(t *testing.T) {
	f := model.Findings{Projects: []model.Project{{Dir: "web", Ecosystem: "npm", Status: "failed", Reason: "no lockfile"}}}
	summary := digestSummary{verdict: "a verdict", notice: "digest: not written (digest_unbalanced)",
		plan: []string{"plan: project web: not placed: input", "plan: project api: not placed: units"}}
	for _, missing := range []bool{false, true} {
		summary.planMissing = missing
		var stdout, stderr bytes.Buffer
		code := finishWith(f, "out", summary, &stdout, &stderr)
		want := "web (npm): no lockfile\naudit: completed with incomplete project coverage\n" +
			summary.notice + "\n" + strings.Join(summary.plan, "\n") + "\n"
		if code != exitNotClean || stderr.String() != want || stdout.String() != filepath.Join("out", "report.html")+"\na verdict\n" {
			t.Errorf("exit %d, stdout %q, stderr %q; want stderr %q", code, stdout.String(), stderr.String(), want)
		}
	}
}

// A record that was made and cannot be saved ends the command, as for every staged file:
// nothing was moved yet, so an older folder is whole and a new one stays empty. No part of a
// record is left, neither in the folder nor beside it.
func TestPlanWriteFails(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, target, source)
	sound := buildPlan
	half := []byte(`{"schema":"zazzles.audit.rem`)
	out := ""
	setBuildPlan(t, func(in remediationplan.Input) (remediationplan.Record, error) {
		canonical, err := canonicalOutput(out)
		if err != nil {
			t.Fatal(err)
		}
		// The name is taken in the staged folder, so the file system refuses the write.
		put(t, filepath.Join(canonical, ".audit-publish", "next", planName), half)
		return sound(in)
	})
	detail := []string{"--sources", "osv", "--remediation-facts", "--min-release-age=0"}
	for _, tc := range []struct {
		name string
		args []string
		old  bool // the command writes over an older folder
	}{
		{"run", append([]string{"run", "--target", target}, detail...), false},
		{"run --replace", append([]string{"run", "--target", target, "--replace"}, detail...), true},
		{"ingest --raw", []string{"ingest", "--raw", source}, false},
		{"ingest --raw --replace", []string{"ingest", "--raw", source, "--replace"}, true},
		{"enrich", []string{"enrich", "--sources", "osv"}, true},
		{"report", []string{"report"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out = filepath.Join(t.TempDir(), "out")
			if err := os.Mkdir(out, 0o755); err != nil {
				t.Fatal(err)
			}
			if tc.old {
				copyTree(t, source, out)
				put(t, filepath.Join(out, planName), []byte("an older record\n"))
			}
			before := treeDigests(t, out)
			got := expect(t, 3, env, append(slices.Clone(tc.args), "--out", out)...)
			if got.stdout != "" || !strings.Contains(got.stderr, "audit: operation failed: ") || !strings.Contains(got.stderr, planName) || len(planLinesOf(got.stderr)) != 0 {
				t.Errorf("stdout %q, stderr %q", got.stdout, got.stderr)
			}
			if after := treeDigests(t, out); !maps.Equal(after, before) {
				t.Errorf("the folder has\n%v\nand had\n%v", after, before)
			}
		})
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
				if got := validatedPlan(t, env, out, 0); got != "" {
					t.Errorf("%s: validate says %s", command[0], got)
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
				if got := validatedPlan(t, env, out, 0); got != "" {
					t.Errorf("%s: validate says %s", name, got)
				}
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
			// The saved limit says why there are no rows. Raw evidence that is damaged takes nothing from the
			// record then, so report writes it and does not leave what is there.
			damaged := copyBundle(t, out)
			lock := filepath.Join(damaged, "raw", "projects", "1", "package-lock.json")
			put(t, lock, append(get(t, lock), '\n'))
			put(t, filepath.Join(damaged, planName), []byte("an older record\n"))
			got = expect(t, 0, env, "report", "--out", damaged)
			if len(planLinesOf(got.stderr)) != 0 || !bytes.Equal(before, get(t, filepath.Join(damaged, planName))) {
				t.Errorf("with a damaged lockfile report did not write the record: stderr %q", got.stderr)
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
		{"no saved releases", candidateInputsPath + ": missing", remove(candidateInputsPath)},
		{"other saved releases", candidateInputsPath + ": digest_mismatch", extend(candidateInputsPath)},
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
