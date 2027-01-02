package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/mavenprobe"
	"github.com/zazzcode/zazzles/internal/planpage"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// plannedRun is an application and a run of it, whose plan has pull requests.
func plannedRun(t *testing.T) (target, out string, env Env) {
	t.Helper()
	dir := t.TempDir()
	target, env = recommendationFixture(t, dir)
	env, out = numbered(env), filepath.Join(dir, "run")
	recommendationRun(t, env, target, out)
	return target, out, env
}

// cleanRun is a run of the same application after its last finding is gone.
func cleanRun(t *testing.T, target string, env Env) string {
	t.Helper()
	dir := t.TempDir()
	clean, out := filepath.Join(dir, "clean.json"), filepath.Join(dir, "run")
	put(t, clean, []byte(cleanNPM))
	expect(t, 0, env, "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0",
		"--npm-all", clean, "--npm-prod", clean)
	return out
}

func filesIn(t *testing.T, folder string) []string {
	t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

func savedWorkIn(t *testing.T, folder string) remediationplan.Work {
	t.Helper()
	work, err := remediationplan.DecodeWork(get(t, filepath.Join(folder, planWorkName)))
	if err != nil {
		t.Fatal(err)
	}
	return work
}

// Each way to name the folder, and what is no folder for a plan.
func TestPlansFolder(t *testing.T) {
	parallel(t)
	_, run, env := plannedRun(t)
	home, full := t.TempDir(), filepath.Join(t.TempDir(), "plans")
	setenv(t, "HOME", home)
	setenv(t, "USERPROFILE", home)
	for _, tc := range []struct {
		name, setting, option string
		want                  string // from the application, or a full path
		refused               string
	}{
		{name: "without a setting", want: ".zazzles/plans/audit"},
		{name: "in the application", setting: "docs/plans", want: "docs/plans"},
		{name: "beside it", setting: "../plans", want: "../plans/shop"},
		{name: "in the home directory", setting: "~/plans", want: filepath.Join(home, "plans/shop")},
		{name: "a full path", setting: full, want: filepath.Join(full, "shop")},
		{name: "the option wins", setting: "docs/plans", option: filepath.Join(full, "mine"), want: filepath.Join(full, "mine")},
		{name: "the option wins over a setting that is refused", setting: ".", option: filepath.Join(full, "other"), want: filepath.Join(full, "other")},
		{name: "the application", setting: ".", refused: "it is the application itself, or holds it"},
		{name: "the application by its name", setting: "..", refused: "it is the application itself, or holds it"},
		{name: "a file", setting: "package.json/plans", refused: "non-directory"},
		{name: "a link", setting: "link/plans", refused: "symlink"},
		{name: "no folder", setting: "~", refused: "invalid .zazzles/settings.yaml"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "shop")
			put(t, filepath.Join(target, "package.json"), []byte("{}"))
			if err := os.Symlink(t.TempDir(), filepath.Join(target, "link")); err != nil {
				t.Skip(err)
			}
			if tc.setting != "" {
				put(t, filepath.Join(target, ".zazzles/settings.yaml"), []byte("version: 1\nplans:\n  audit_folder: '"+tc.setting+"'\n"))
			}
			before := treeDigest(t, filepath.Dir(target))
			args := []string{"--target", target}
			if tc.option != "" {
				args = append(args, "--plans", tc.option)
			}
			save := append([]string{"plan", "save", "--bundle", run}, args...)
			if tc.refused != "" {
				if got := expect(t, exitNotClean, env, save...); got.stdout != "" || !strings.Contains(got.stderr, tc.refused) {
					t.Errorf("%s%s, want %s", got.stdout, got.stderr, tc.refused)
				}
				expect(t, exitNotClean, env, append([]string{"plan", "draw"}, args...)...)
				expect(t, exitUsage, env, append([]string{"query", "plan"}, args...)...)
				if treeDigest(t, filepath.Dir(target)) != before {
					t.Error("a refused folder was written")
				}
				return
			}
			expect(t, 0, env, save...)
			folder := tc.want
			if !filepath.IsAbs(folder) {
				folder = filepath.Join(target, folder)
			}
			if got := filesIn(t, folder); !slices.Equal(got, []string{planPageName, planName, planWorkName}) {
				t.Errorf("%s has %v", folder, got)
			}
			// Every command finds the same folder.
			expect(t, 0, env, append([]string{"plan", "draw"}, args...)...)
			expect(t, 0, env, append([]string{"query", "plan"}, args...)...)
		})
	}
}

// What save writes, what it refuses, and what it does with the progress that is there.
func TestSavePlan(t *testing.T) {
	parallel(t)
	target, run, env := plannedRun(t)
	plan, folder := get(t, filepath.Join(run, planName)), filepath.Join(target, defaultPlans)
	save := func(run string) []string { return []string{"plan", "save", "--bundle", run, "--target", target} }
	before := treeDigest(t, run)

	got := expect(t, 0, env, save(run)...)
	if !strings.HasSuffix(got.stdout, filepath.Join(defaultPlans, planPageName)+"\n") || got.stderr != "" {
		t.Errorf("save prints %q and %q", got.stdout, got.stderr)
	}
	if treeDigest(t, run) != before {
		t.Error("save changed the run")
	}
	if !bytes.Equal(get(t, filepath.Join(folder, planName)), plan) {
		t.Error("the plan has other bytes than that of the run")
	}
	work := savedWorkIn(t, folder)
	if work.PlanSHA256 != digest(plan) || work.Projects == nil || len(work.Projects) != 0 || work.ReadAt != fixedTime.UTC().Format("2006-01-02T15:04:05Z") {
		t.Errorf("the new work file is %+v", work)
	}
	record, _ := workOn(t, plan)
	var page bytes.Buffer
	if err := planpage.WriteWork(&page, record, work); err != nil || !bytes.Equal(get(t, filepath.Join(folder, planPageName)), page.Bytes()) {
		t.Errorf("the page is not that of both files: %v", err)
	}

	other := filepath.Join(t.TempDir(), "other")
	recommendationRun(t, env, target, other)
	t.Run("refused", func(t *testing.T) {
		prod, failed := filepath.Join(t.TempDir(), "prod"), filepath.Join(t.TempDir(), "failed")
		recommendationRun(t, env, target, prod, "--scope", "prod")
		expect(t, exitNotClean, env, "run", "--target", target, "--out", failed, "--ecosystems", "php")
		changed := copyBundle(t, other)
		put(t, filepath.Join(changed, planName), swapped(t, plan, `"target":"1.1.0"`, `"target":"9.9.9"`))
		withoutPlan, withoutRun := copyBundle(t, other), copyBundle(t, other)
		remove(t, withoutPlan, planName)
		remove(t, withoutRun, "raw")
		was := treeDigest(t, folder)
		for _, tc := range []struct{ run, want string }{
			{prod, "--scope prod"},
			{failed, "no project of the audit run has an order of pull requests, and none is clean (project_not_audited)"},
			{changed, "not proven"},
			{withoutPlan, "has no " + planName},
			{withoutRun, "cannot be proven"},
			{filepath.Join(t.TempDir(), "nothing"), "cannot be opened"},
		} {
			if got := expect(t, exitNotClean, env, save(tc.run)...); got.stdout != "" || !strings.Contains(got.stderr, tc.want) {
				t.Errorf("%s%s, want %s", got.stdout, got.stderr, tc.want)
			}
		}
		if got := expect(t, exitNotClean, env, "plan", "save", "--bundle", run, "--plans", filepath.Join(run, "raw")); !strings.Contains(got.stderr, "keeps its own plan") {
			t.Error(got.stderr)
		}
		// Another run keeps its own plan too, and its raw folder belongs to it.
		for _, folder := range []string{other, filepath.Join(other, "raw")} {
			was := treeDigest(t, other)
			if got := expect(t, exitNotClean, env, "plan", "save", "--bundle", run, "--plans", folder); !strings.Contains(got.stderr, "keeps its own plan") || treeDigest(t, other) != was {
				t.Errorf("into another run: %s", got.stderr)
			}
		}
		// What cannot be read can be the work of somebody.
		broken := filepath.Join(t.TempDir(), "plans")
		put(t, filepath.Join(broken, planWorkName), []byte(`{"schema":"zazzles.remediation.plan-work/v9"}`))
		if got := expect(t, exitNotClean, env, "plan", "save", "--bundle", run, "--plans", broken); !strings.Contains(got.stderr, "cannot be read") || len(filesIn(t, broken)) != 1 {
			t.Errorf("%s, and the folder has %v", got.stderr, filesIn(t, broken))
		}
		if treeDigest(t, folder) != was || treeDigest(t, run) != before {
			t.Error("a refused save changed a file")
		}
	})

	// Nobody began: the plan of a later run takes the place of the first one.
	expect(t, 0, env, save(other)...)
	second := get(t, filepath.Join(other, planName))
	if work := savedWorkIn(t, folder); bytes.Equal(second, plan) || work.PlanSHA256 != digest(second) {
		t.Fatalf("the work is about %s", work.PlanSHA256)
	}

	t.Run("somebody began", func(t *testing.T) {
		mine := filepath.Join(t.TempDir(), "plans")
		into := func(run string) cliResult {
			return expect(t, 0, env, "plan", "save", "--bundle", run, "--plans", mine)
		}
		into(run)
		_, work := workOn(t, plan)
		put(t, filepath.Join(mine, planWorkName), encodedWork(t, work))
		// The same plan again: the work stays, and the page shows it.
		into(run)
		if !bytes.Equal(get(t, filepath.Join(mine, planWorkName)), encodedWork(t, work)) || !bytes.Contains(get(t, filepath.Join(mine, planPageName)), []byte("PR #41")) {
			t.Error("the work on the same plan is lost")
		}
		// The plan of another run does the same: the work goes on with it, and nothing else of it changes.
		got := into(other)
		if !strings.HasSuffix(got.stdout, planPageName+"\n") || !strings.Contains(got.stderr, "audit: the work on an earlier plan was carried over. Entries that still fit: "+fmt.Sprint(len(work.Projects[0].Requests))+". Entries listed as earlier: 0\n") {
			t.Errorf("save prints %q and %q", got.stdout, got.stderr)
		}
		work.PlanSHA256 = digest(second)
		if now := savedWorkIn(t, mine); !bytes.Equal(encodedWork(t, now), encodedWork(t, work)) {
			t.Errorf("the work is %+v, want %+v", now, work)
		}
		if names := filesIn(t, mine); !slices.Equal(names, []string{planPageName, planName, planWorkName}) || !bytes.Equal(get(t, filepath.Join(mine, planName)), second) {
			t.Errorf("the folder has %v", names)
		}
		// The plan that is followed was edited. Another run is refused, and saving its run again puts it back.
		put(t, filepath.Join(mine, planName), swapped(t, second, `"target":"1.1.0"`, `"target":"9.9.9"`))
		was := treeDigests(t, mine)
		if got := expect(t, exitNotClean, env, "plan", "save", "--bundle", run, "--plans", mine); got.stdout != "" || !strings.Contains(got.stderr, "Put that plan back first") {
			t.Errorf("over an edited plan save prints %q and %q", got.stdout, got.stderr)
		}
		if now := treeDigests(t, mine); !maps.Equal(now, was) {
			t.Errorf("a refused save changed the folder: %v", filesIn(t, mine))
		}
		into(other)
		if now := treeDigests(t, mine); !bytes.Equal(get(t, filepath.Join(mine, planName)), second) || now[planWorkName] != was[planWorkName] {
			t.Errorf("after the same run again the folder has %v", filesIn(t, mine))
		}
	})

	t.Run("the project became clean", func(t *testing.T) {
		clean := cleanRun(t, target, env)
		expect(t, 0, env, save(clean)...)
		if names := filesIn(t, folder); !slices.Equal(names, []string{planPageName, planName}) {
			t.Errorf("the folder has %v", names)
		}
		var page bytes.Buffer
		if err := planPageOf(get(t, filepath.Join(clean, planName)), &page); err != nil || !bytes.Equal(get(t, filepath.Join(folder, planPageName)), page.Bytes()) {
			t.Errorf("the page is not that of the clean project: %v", err)
		}
	})
}

// What a person writes is not moved away and back: a save that is stopped in between would hide it.
func TestSaveLeavesTheWorkInPlace(t *testing.T) {
	parallel(t)
	target, run, env := plannedRun(t)
	folder := filepath.Join(target, defaultPlans)
	save := []string{"plan", "save", "--bundle", run, "--target", target}
	expect(t, 0, env, save...)
	done, gone := make(chan struct{}), make(chan bool)
	go func() {
		missed := false
		for {
			select {
			case <-done:
				gone <- missed
				return
			default:
				missed = missed || absent(folder, planWorkName)
			}
		}
	}()
	for range 20 {
		expect(t, 0, env, save...)
	}
	close(done)
	if <-gone {
		t.Error("the work file was away for a moment")
	}
}

// A save that was stopped leaves a folder behind. Each command says so and changes nothing. Who then does what the message
// says has every file again, and keeps what somebody wrote after the stop.
func TestInterruptedSave(t *testing.T) {
	parallel(t)
	target, run, env := plannedRun(t)
	other := filepath.Join(t.TempDir(), "other")
	recommendationRun(t, env, target, other)
	_, begun := workOn(t, get(t, filepath.Join(other, planName)))
	for _, tc := range []struct {
		name string
		away []string // what was moved away, and not yet replaced
		work []byte   // what somebody wrote after the new files were in place
	}{
		{"before the new files", []string{planName, planPageName}, nil},
		{"after the new files", nil, encodedWork(t, begun)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			folder := filepath.Join(t.TempDir(), "plans")
			save := []string{"plan", "save", "--bundle", other, "--plans", folder}
			expect(t, 0, env, "plan", "save", "--bundle", run, "--plans", folder)
			old := map[string][]byte{}
			for _, name := range filesIn(t, folder) {
				old[name] = get(t, filepath.Join(folder, name))
			}
			expect(t, 0, env, save...)
			for name, data := range old {
				put(t, filepath.Join(folder, stageName, "previous", name), data)
			}
			for _, name := range tc.away {
				remove(t, folder, name)
			}
			if tc.work != nil {
				put(t, filepath.Join(folder, planWorkName), tc.work)
			}
			was := treeDigest(t, folder)
			for _, args := range [][]string{save, {"plan", "draw", "--plans", folder}, {"query", "plan", "--plans", folder}} {
				if got := expect(t, exitNotClean, env, args...); got.stdout != "" || !strings.Contains(got.stderr, "delete "+stageName+" and run that command again") {
					t.Errorf("%v: %s%s", args[:2], got.stdout, got.stderr)
				}
			}
			if treeDigest(t, folder) != was {
				t.Error("a command changed the folder of a save that was stopped")
			}
			remove(t, folder, stageName)
			expect(t, 0, env, save...)
			if names := filesIn(t, folder); !slices.Equal(names, []string{planPageName, planName, planWorkName}) {
				t.Errorf("the folder has %v", names)
			}
			if tc.work != nil && !bytes.Equal(get(t, filepath.Join(folder, planWorkName)), tc.work) {
				t.Error("what somebody wrote after the stop is lost")
			}
			expect(t, 0, env, "query", "plan", "--plans", folder)
		})
	}
}

// Both tools can be set to one folder, and their plans have the same name. The plan of the other one stays, in the folder
// of the settings and in that of --plans, and no command gives the advice to replace it.
func TestPlanOfAnotherTool(t *testing.T) {
	parallel(t)
	target, run, env := plannedRun(t)
	plan := get(t, filepath.Join(run, planName))
	scan := []byte(`{"schema":"zazzles.scan.remediation-plan/v1","parts":[]}`)
	put(t, filepath.Join(target, ".zazzles/settings.yaml"), []byte("version: 1\nplans:\n  audit_folder: docs/plans\n  scan_folder: docs/plans\n"))
	private := filepath.Join(t.TempDir(), "private")
	for folder, where := range map[string][]string{
		filepath.Join(target, "docs/plans"): {"--target", target},
		private:                             {"--plans", private},
	} {
		put(t, filepath.Join(folder, planName), scan)
		save := append([]string{"plan", "save", "--bundle", run}, where...)
		for _, args := range [][]string{save, append([]string{"plan", "draw"}, where...), append([]string{"query", "plan"}, where...)} {
			got := expect(t, exitNotClean, env, args...)
			if got.stdout != "" || !strings.Contains(got.stderr, "is the plan of another tool") || strings.Contains(got.stderr, "put the plan back") {
				t.Errorf("%v: %s%s", args[:2], got.stdout, got.stderr)
			}
		}
		if names := filesIn(t, folder); !slices.Equal(names, []string{planName}) || !bytes.Equal(get(t, filepath.Join(folder, planName)), scan) {
			t.Errorf("the plan of the other tool was changed, and the folder has %v", names)
		}
		// A plan of Audit can be put back in each state: of another version, without its schema, and no JSON any more.
		for _, old := range [][]byte{
			swapped(t, plan, remediationplan.Schema, "zazzles.audit.remediation-plan/v9"), []byte("{}"), plan[:len(plan)/2], nil,
		} {
			put(t, filepath.Join(folder, planName), old)
			expect(t, 0, env, save...)
			if !bytes.Equal(get(t, filepath.Join(folder, planName)), plan) {
				t.Errorf("the plan was not put back over %.60q", old)
			}
		}
	}
}

// Nobody can say whose plan it is when it cannot be read. So every command refuses it, and the query does not advise save.
func TestPlanThatCannotBeRead(t *testing.T) {
	parallel(t)
	_, run, env := plannedRun(t)
	folder := filepath.Join(t.TempDir(), "plans")
	expect(t, 0, env, "plan", "save", "--bundle", run, "--plans", folder)
	put(t, filepath.Join(folder, planName), make([]byte, remediationplan.FileLimit+1))
	was := treeDigest(t, folder)
	for _, args := range [][]string{{"plan", "save", "--bundle", run}, {"plan", "draw"}, {"query", "plan"}} {
		got := expect(t, exitNotClean, env, append(args, "--plans", folder)...)
		if got.stdout != "" || !strings.Contains(got.stderr, planName+" in the plans folder cannot be read: ") || strings.Contains(got.stderr, "put the plan back") {
			t.Errorf("%v: %s%s", args[:2], got.stdout, got.stderr)
		}
	}
	if treeDigest(t, folder) != was {
		t.Error("a command changed the folder")
	}
}

// What nobody may look into is not called a stopped save: the advice would be to delete a file that is not there.
func TestPlansFolderThatCannotBeRead(t *testing.T) {
	parallel(t)
	_, run, env := plannedRun(t)
	folder := filepath.Join(t.TempDir(), "plans")
	expect(t, 0, env, "plan", "save", "--bundle", run, "--plans", folder)
	if err := os.Chmod(folder, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(folder, 0o700) })
	if _, err := os.ReadDir(folder); err == nil {
		t.Skip("this user reads every folder")
	}
	for _, args := range [][]string{{"plan", "save", "--bundle", run}, {"plan", "draw"}, {"query", "plan"}} {
		got := expect(t, exitNotClean, env, append(args, "--plans", folder)...)
		if got.stdout != "" || !strings.Contains(got.stderr, "the plans folder cannot be read: ") || strings.Contains(got.stderr, stageName) || strings.Contains(got.stderr, "put the plan back") {
			t.Errorf("%v: %s%s", args[:2], got.stdout, got.stderr)
		}
	}
}

// The Agent reads the plan where the run is not, such as in a fresh clone.
func TestQueryFromThePlansFolder(t *testing.T) {
	parallel(t)
	target, run, env := plannedRun(t)
	folder := filepath.Join(target, defaultPlans)
	query := func(more ...string) []string { return append([]string{"query", "plan", "--target", target}, more...) }
	if got := expect(t, exitNotClean, env, query()...); !strings.HasPrefix(got.stderr, `{"error":"plan_absent","fix":"audit plan save`) {
		t.Error(got.stderr)
	}
	expect(t, 0, env, "plan", "save", "--bundle", run, "--target", target)
	plan, work := get(t, filepath.Join(folder, planName)), get(t, filepath.Join(folder, planWorkName))
	record, _ := workOn(t, plan)
	unit := record.Projects[0].Units[0].ID
	source := `{"kind":"source","proven":false,"run":"` + runNumber(1) + `"}` + "\n"
	asked := [][]string{{}, {"--unit", unit}, {"--project", "."}, {"--project", ".", "--unit", unit}}
	var want []string
	for _, more := range asked {
		want = append(want, source+expect(t, 0, env, append([]string{"query", "plan", "--bundle", run}, more...)...).stdout)
	}
	remove(t, run, "")
	for i, more := range asked {
		if got := expect(t, 0, env, query(more...)...); got.stdout != want[i] || got.stderr != "" {
			t.Errorf("%v:\n%s%s\nwant\n%s", more, got.stdout, got.stderr, want[i])
		}
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{query("--unit", "nothing"), `{"error":"unknown_unit","unit":"nothing"}`},
		{query("--project", "elsewhere"), `{"error":"unknown_project","project":"elsewhere"}`},
		{query("--plans", ""), "--plans requires a directory"},
		{query("--bundle", folder), "--target and --plans read the one of the plans folder"},
		// A caller with an empty variable must not get another plan than the one it asked for.
		{[]string{"query", "plan", "--bundle", ""}, "--bundle is required"},
		{[]string{"query", "deps", "--target", target}, "--target does not apply to deps"},
		{[]string{"query", "deps"}, "--bundle is required"},
	} {
		if got := expect(t, exitUsage, env, tc.args...); got.stdout != "" || !strings.Contains(got.stderr, tc.want) {
			t.Errorf("%v: %s%s, want %s", tc.args, got.stdout, got.stderr, tc.want)
		}
	}

	other := strings.Replace(string(work), digest(plan), strings.Repeat("0", 64), 1)
	for _, tc := range []struct {
		name, want string
		plan, work []byte
	}{
		{"an edited plan", "it is about plan " + digest(plan)[:12], swapped(t, plan, `"target":"1.1.0"`, `"target":"9.9.9"`), work},
		{"the work on another plan", planWorkName + ": it is about plan 000000000000", plan, []byte(other)},
		{"a comma too many in the work", planWorkName + ": it is not one JSON document", plan, swapped(t, work, `"projects": []`, `"projects": [],`)},
		{"no work file", planWorkName + " is missing", plan, nil},
		{"work that the plan does not have", "is not in the plan", plan,
			swapped(t, work, `"projects": []`, `"projects": [{"dir":"elsewhere","ecosystem":"npm","requests":[]}]`)},
		{"a unit on one that the plan does not have", "are not those that its steps give", swapped(t, plan, `"parent":"tests"`, `"parent":"nowhere"`), nil},
		{"a plan of other rules", "Run Audit again and save the new plan: the progress stays", swapped(t, plan, algorithmIs(remediationplan.Algorithm), algorithmIs(remediationplan.Algorithm+1)), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mine := t.TempDir()
			put(t, filepath.Join(mine, planName), tc.plan)
			if tc.work != nil {
				put(t, filepath.Join(mine, planWorkName), tc.work)
			}
			got := expect(t, exitNotClean, env, "query", "plan", "--plans", mine)
			var said struct{ Error, Message, Fix string }
			if err := json.Unmarshal([]byte(got.stderr), &said); err != nil || said.Error != "plan_not_usable" || !strings.Contains(said.Message, tc.want) || said.Fix == "" || got.stdout != "" {
				t.Errorf("%s%s, want %s", got.stdout, got.stderr, tc.want)
			}
			if other := tc.name == "a plan of other rules"; strings.HasPrefix(said.Fix, "audit run, and audit plan save with that new run") != other || other && !strings.HasSuffix(said.Message, "the version that saved it") {
				t.Errorf("the way on: %s", got.stderr)
			}
			if got := expect(t, exitNotClean, env, "plan", "draw", "--plans", mine); !strings.Contains(got.stderr, tc.want) || fileExists(filepath.Join(mine, planPageName)) {
				t.Errorf("draw: %s", got.stderr)
			}
		})
	}

	t.Run("a clean project", func(t *testing.T) {
		mine := filepath.Join(t.TempDir(), "plans")
		expect(t, 0, env, "plan", "save", "--bundle", cleanRun(t, target, env), "--plans", mine)
		got := expect(t, 0, env, "query", "plan", "--plans", mine)
		if !strings.HasPrefix(got.stdout, `{"kind":"source","proven":false`) || !strings.Contains(got.stdout, `"reason":"nothing_affected"`) {
			t.Error(got.stdout)
		}
		expect(t, 0, env, "plan", "draw", "--plans", mine)
	})
}

// The page shows a state that was just written, and draw changes no other file.
func TestDrawAfterTheWork(t *testing.T) {
	parallel(t)
	target, run, env := plannedRun(t)
	folder := filepath.Join(target, defaultPlans)
	expect(t, 0, env, "plan", "save", "--bundle", run, "--target", target)
	plan := get(t, filepath.Join(folder, planName))
	record, work := workOn(t, plan)
	for _, state := range []string{remediationplan.WorkReady, remediationplan.WorkMerged} {
		work.Projects[0].Requests[0].State = state
		put(t, filepath.Join(folder, planWorkName), encodedWork(t, work))
		before := treeDigests(t, folder)
		got := expect(t, 0, env, "plan", "draw", "--target", target)
		if !strings.HasSuffix(got.stdout, planPageName+"\n") {
			t.Error(got.stdout)
		}
		var page bytes.Buffer
		if err := planpage.WriteWork(&page, record, work); err != nil || !bytes.Equal(get(t, filepath.Join(folder, planPageName)), page.Bytes()) {
			t.Errorf("%s: the page is not that of both files: %v", state, err)
		}
		after := treeDigests(t, folder)
		delete(before, planPageName)
		delete(after, planPageName)
		if len(before) != len(after) || before[planName] != after[planName] || before[planWorkName] != after[planWorkName] {
			t.Errorf("%s: draw changed another file", state)
		}
	}
}

// A saved plan is no change of the checkout and no use of a package, wherever it lies in the application. Another file
// beside it is a change.
func TestPlansFolderIsNoChange(t *testing.T) {
	parallel(t)
	for _, folder := range []string{defaultPlans, "docs/plans"} {
		t.Run(folder, func(t *testing.T) {
			dir := t.TempDir()
			target, env := usageFixture(t, dir)
			setenv(t, "PATH", fakeToolDir(t, []string{"npm"})+string(os.PathListSeparator)+"/usr/bin")
			put(t, filepath.Join(target, ".zazzles/settings.yaml"), []byte("version: 1\nplans:\n  audit_folder: "+folder+"\n"))
			mavenprobe.Commit(t, target)
			audited := func(name string) (string, []byte) {
				out := filepath.Join(dir, name)
				recommendationRun(t, numbered(env), target, out)
				return findings(t, out).Run.Worktree, get(t, filepath.Join(out, "raw/projects/1/usage.json"))
			}
			state, used := audited("first")
			if state != model.WorktreeClean {
				t.Fatalf("the checkout is %s before the plan is saved", state)
			}
			expect(t, 0, env, "plan", "save", "--bundle", filepath.Join(dir, "first"), "--target", target)
			if state, now := audited("second"); state != model.WorktreeClean || !bytes.Equal(now, used) {
				t.Errorf("after save the checkout is %s, and the use of the packages is the same: %t", state, bytes.Equal(now, used))
			}
			ingested := func(name string) string {
				out := filepath.Join(dir, name)
				expect(t, 0, numbered(env), "ingest", "--target", target, "--out", out, "--sources", "osv", "--min-release-age=0",
					"--npm-all", filepath.Join(dir, "reports/all.json"), "--npm-prod", filepath.Join(dir, "reports/prod.json"))
				return findings(t, out).Run.Worktree
			}
			if state := ingested("saved reports"); state != model.WorktreeClean {
				t.Errorf("for audit ingest the checkout is %s", state)
			}
			put(t, filepath.Join(target, folder, "notes.txt"), []byte("mine\n"))
			if state, _ := audited("third"); state != model.WorktreeDirty {
				t.Errorf("with another file in the folder the checkout is %s", state)
			}
		})
	}
}

// Only the settings tell the next audit where the plan lies. So save says it for each folder of --plans, from wherever it is
// called, and does not guess which application is meant.
func TestSaveSaysWhatTheNextAuditCounts(t *testing.T) {
	parallel(t)
	target, run, env := plannedRun(t)
	const counted = "the next audit counts the plan as a change"
	for _, args := range [][]string{{}, {"--target", target}} {
		got := expect(t, 0, env, append([]string{"plan", "save", "--bundle", run, "--plans", filepath.Join(target, "docs/plans")}, args...)...)
		if strings.Count(got.stderr, counted) != 1 || strings.Count(got.stderr, "\n") != 1 {
			t.Errorf("%v: %q", args, got.stderr)
		}
	}
	if got := expect(t, 0, env, "plan", "save", "--bundle", run, "--target", target); got.stderr != "" {
		t.Error(got.stderr)
	}
}

// A run that succeeds writes nothing into the application either: only audit plan save does.
func TestRunWithAPlanLeavesTargetUnchanged(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	before := treeDigest(t, target)
	recommendationRun(t, env, target, filepath.Join(dir, "run"))
	if treeDigest(t, target) != before {
		t.Error("the run changed the application")
	}
}

func TestPlanCommandUsage(t *testing.T) {
	parallel(t)
	for _, args := range [][]string{{}, {"show"}, {"save"}, {"save", "--bundle", ""}, {"draw", "--bundle", "run"}, {"draw", "more"}, {"draw", "--plans", ""}} {
		if got := expect(t, exitUsage, testEnv(), append([]string{"plan"}, args...)...); got.stdout != "" || got.stderr == "" {
			t.Errorf("%v: %q, %q", args, got.stdout, got.stderr)
		}
	}
	if got := expect(t, 0, testEnv(), "plan", "--help"); got.stdout != planUsage {
		t.Error(got.stdout)
	}
}
