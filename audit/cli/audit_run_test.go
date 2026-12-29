package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/mavenprobe"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// numbered gives env a maker of IDs whose IDs end with 1, 2 and so on.
func numbered(env Env) Env {
	n := 0
	env.NewID = func() string {
		n++
		return runNumber(n)
	}
	return env
}

func runNumber(n int) string { return fmt.Sprintf("0198f2a0-5c1e-7a3b-8c4d-%012d", n) }

// laterWithoutID is env on another day, with a maker of IDs that no command may ask.
func laterWithoutID(t *testing.T, env Env) Env {
	env.Now = func() time.Time { return fixedTime.AddDate(0, 7, 3) }
	env.NewID = func() string {
		t.Error("a command that collects no data made an ID")
		return runNumber(99)
	}
	return env
}

// namedRun is the run that a bundle's findings, manifest and plan name. They must agree.
func namedRun(t *testing.T, out string) remediationplan.AuditRun {
	t.Helper()
	f := findings(t, out).Run
	got := remediationplan.AuditRun{ID: f.ID, GeneratedAt: f.GeneratedAt, Worktree: f.Worktree}
	if fileExists(filepath.Join(out, "raw", "run.json")) {
		m := runManifest(t, out).Run
		if m.ID != f.ID || m.GeneratedAt != f.GeneratedAt || m.Worktree != f.Worktree {
			t.Errorf("run.json names %s, %s, %s, and findings.json %+v", m.ID, m.GeneratedAt, m.Worktree, got)
		}
	}
	if fileExists(filepath.Join(out, planName)) {
		saved := savedPlan(t, out).Identity.AuditRun
		if saved == nil {
			t.Fatal("the plan names no run")
		}
		got.DataSHA256 = saved.DataSHA256
		if *saved != got {
			t.Errorf("the plan names %+v, and findings.json %+v", *saved, got)
		}
	}
	return got
}

func hashOf(t *testing.T, data []byte) string {
	t.Helper()
	sum, err := dataSHA256(data)
	if err != nil {
		t.Fatal(err)
	}
	return sum
}

// A run and an ingest of tool files make an ID. Every command that works on their data keeps it.
func TestAuditRunIsKept(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	env = numbered(env)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out)
	first := namedRun(t, out)
	if first.ID != runNumber(1) || first.GeneratedAt != fixedTime.UTC().Format(time.RFC3339Nano) || first.Worktree != model.WorktreeNoGit ||
		first.DataSHA256 != hashOf(t, get(t, filepath.Join(out, "findings.json"))) {
		t.Fatalf("the run is %+v", first)
	}
	again := filepath.Join(dir, "again")
	recommendationRun(t, env, target, again)
	if second := namedRun(t, again); second.ID != runNumber(2) || second.DataSHA256 == first.DataSHA256 {
		t.Errorf("another run of the target is %+v", second)
	}

	later := laterWithoutID(t, env)
	for _, tc := range []struct {
		name     string
		args     []string // after the folder, or for a replay before it
		replay   bool
		sameData bool
	}{
		{"replay", []string{"ingest", "--raw", out}, true, true},
		{"replay that evaluates again", []string{"ingest", "--reevaluate", "--raw", out}, true, true},
		{"report", []string{"report"}, false, true},
		{"enrich", []string{"enrich", "--sources", "osv"}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			folder := filepath.Join(t.TempDir(), "folder")
			if !tc.replay {
				copyTree(t, out, folder)
			}
			expect(t, 0, later, append(tc.args, "--out", folder)...)
			got := namedRun(t, folder)
			if (got.DataSHA256 == first.DataSHA256) != tc.sameData {
				t.Errorf("the hash is %s, and was %s", got.DataSHA256, first.DataSHA256)
			}
			if got.DataSHA256 = first.DataSHA256; got != first {
				t.Errorf("the run is %+v, want %+v", got, first)
			}
			if tc.sameData && !bytes.Equal(get(t, filepath.Join(folder, planName)), get(t, filepath.Join(out, planName))) {
				t.Error("the plan has other bytes")
			}
			if tc.replay && bytes.Equal(get(t, filepath.Join(folder, "findings.json")), get(t, filepath.Join(out, "findings.json"))) {
				t.Error("findings.json is equal, so the replay shows nothing")
			}
			if got := validatedPlan(t, later, folder, 0); got != "" {
				t.Errorf("validate says %s", got)
			}
		})
	}

	t.Run("enrich without raw", func(t *testing.T) {
		folder := filepath.Join(t.TempDir(), "folder")
		put(t, filepath.Join(folder, "findings.json"), get(t, filepath.Join(out, "findings.json")))
		expect(t, 0, later, "enrich", "--sources", "osv", "--out", folder)
		if got := namedRun(t, folder); got.ID != first.ID || got.GeneratedAt != first.GeneratedAt || got.Worktree != first.Worktree {
			t.Errorf("the run is %+v, want %+v", got, first)
		}
		showsRun(t, folder, "report.html")
	})
	t.Run("ingest of tool files", func(t *testing.T) {
		dir := t.TempDir()
		args, env := mixedRepository(t, dir, "c-php")
		folder := filepath.Join(dir, "out")
		expect(t, 0, numbered(env), append(args, "--out", folder)...)
		if got := namedRun(t, folder); got.ID != runNumber(1) || got.Worktree != model.WorktreeNoGit {
			t.Errorf("the run is %+v", got)
		}
	})
}

// changedAlone calls visit with the bytes of doc after each change of one value, and puts it back. A value is
// changed to another of its kind, and a list or an object loses one entry.
func changedAlone(t *testing.T, at string, value any, set func(any), visit func(at string)) {
	t.Helper()
	try := func(other any) {
		set(other)
		visit(at)
		set(value)
	}
	switch value := value.(type) {
	case map[string]any:
		for key, member := range value {
			changedAlone(t, at+"/"+key, member, func(v any) { value[key] = v }, visit)
			delete(value, key)
			visit(at + "/" + key + " (gone)")
			value[key] = member
		}
	case []any:
		for i, member := range value {
			changedAlone(t, fmt.Sprintf("%s/%d", at, i), member, func(v any) { value[i] = v }, visit)
		}
		if len(value) > 0 {
			try(value[1:])
		}
	case string:
		try(value + "x")
	case json.Number:
		if value == "0" {
			try(json.Number("1"))
		} else {
			try(value + "1")
		}
	case bool:
		try(!value)
	default:
		try("x")
	}
}

// Each value of findings.json that is changed alone changes the hash, except the time of the file. Spaces change nothing.
func TestDataHashSeesEachValue(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	args, env := mixedRepository(t, dir, "c-php")
	out := filepath.Join(dir, "out")
	expect(t, 0, numbered(env), append(args, "--out", out)...)
	data := get(t, filepath.Join(out, "findings.json"))
	var indented bytes.Buffer
	if err := json.Indent(&indented, data, "", "  "); err != nil {
		t.Fatal(err)
	}
	if hashOf(t, indented.Bytes()) != hashOf(t, data) {
		t.Error("the indented file has another hash")
	}

	var doc any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&doc); err != nil {
		t.Fatal(err)
	}
	encode := func() string {
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return hashOf(t, data)
	}
	want, changes := encode(), 0
	var unseen []string
	changedAlone(t, "", doc, func(any) {}, func(at string) {
		changes++
		if encode() == want {
			unseen = append(unseen, at)
		}
	})
	if encode() != want {
		t.Fatal("a value was not put back")
	}
	if got := strings.Join(unseen, " "); len(unseen) != 2 || !strings.Contains(got, "/generated_at") || strings.Contains(got, "/run/") || changes < 500 {
		t.Errorf("of %d changes the hash does not see %q", changes, unseen)
	}
	t.Logf("%d changes", changes)
}

// What validate says of a plan that is not the one of its folder.
func TestPlanOfAnotherRun(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	env := numbered(testEnv())
	source, second, none := filepath.Join(dir, "source"), filepath.Join(dir, "second"), filepath.Join(dir, "none")
	expect(t, 0, env, "run", "--target", target, "--out", source)
	expect(t, 0, env, "run", "--target", target, "--out", second)
	expect(t, 0, testEnv(), "run", "--target", target, "--out", none)
	plan := get(t, filepath.Join(source, planName))
	named := namedRun(t, source)
	var identity map[string]json.RawMessage
	var record struct {
		Identity json.RawMessage `json:"identity"`
	}
	if err := json.Unmarshal(plan, &record); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(record.Identity, &identity); err != nil {
		t.Fatal(err)
	}
	inPlan := func(pairs ...string) func(*testing.T, string) {
		return func(t *testing.T, out string) { put(t, filepath.Join(out, planName), swapped(t, plan, pairs...)) }
	}
	inFindings := func(pairs ...string) func(*testing.T, string) {
		return func(t *testing.T, out string) {
			name := filepath.Join(out, "findings.json")
			put(t, name, swapped(t, get(t, name), pairs...))
		}
	}
	title := `"title":"`
	other := planInvalid("plan_other_run", "remediation-plan.json belongs to another audit run")
	for _, tc := range []struct {
		name, from string
		change     func(t *testing.T, out string)
		line       string
		exit       int
	}{
		{"its own", source, func(*testing.T, string) {}, "", 0},
		{"of another run of the same files", source, func(t *testing.T, out string) {
			put(t, filepath.Join(out, planName), get(t, filepath.Join(second, planName)))
		}, other, 3},
		{"another ID in the plan", source, inPlan(named.ID, runNumber(7)), other, 3},
		{"no run in the plan", source, inPlan(`"audit_run":`+string(identity["audit_run"])+`,`, ""), other, 3},
		{"a run in the plan, and none in the folder", none, inPlan(), other, 3},
		{"a value of the findings that the plan does not read", source, inFindings(title, title+"x"), planNotice("plan_stale"), 0},
		{"another hash in the plan", source, inPlan(named.DataSHA256, strings.Repeat("0", 64)), planNotice("plan_stale"), 0},
		{"only the time of the findings", source, func(t *testing.T, out string) {
			name := filepath.Join(out, "findings.json")
			at := fixedTime.UTC().Format(time.RFC3339Nano)
			put(t, name, swapped(t, get(t, name), `"generated_at":"`+at, `"generated_at":"`+strings.Replace(at, "20", "21", 1)))
		}, "", 0},
		{"the state in the plan", source, inPlan(`"worktree":"no_git"`, `"worktree":"clean"`),
			planInvalid("plan_mismatch", "remediation-plan.json differs from what this build writes from the same evidence"), 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			copyTree(t, tc.from, out)
			tc.change(t, out)
			if got := validatedPlan(t, env, out, tc.exit); got != tc.line {
				t.Errorf("validate says\n%s\nwant\n%s", got, tc.line)
			}
			expect(t, 0, env, "report", "--out", out)
			if got := validatedPlan(t, env, out, 0); got != "" {
				t.Errorf("after report: %s", got)
			}
		})
	}
}

// A folder of an earlier build has no ID. No command gives it one, and nothing speaks of the run.
func TestFolderWithoutRunID(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out)
	later := laterWithoutID(t, env)
	replay, enriched := filepath.Join(dir, "replay"), filepath.Join(dir, "enriched")
	copyTree(t, out, enriched)
	expect(t, 0, later, "ingest", "--raw", out, "--out", replay)
	expect(t, 0, later, "enrich", "--sources", "osv", "--out", enriched)
	expect(t, 0, later, "report", "--out", out)
	for name, folder := range map[string]string{"report": out, "replay": replay, "enrich": enriched} {
		if got := validatedPlan(t, later, folder, 0); got != "" {
			t.Errorf("%s: validate says %s", name, got)
		}
		if r := findings(t, folder).Run; r.ID != "" || r.GeneratedAt != "" || r.Worktree != "" {
			t.Errorf("%s: the run is %+v", name, r)
		}
		for file, texts := range map[string][]string{planName: {"audit_run", "data_sha256"}, planPageName: {"Audit run", "Data hash"}, "report.html": {"Audit run", "Data hash"}} {
			for _, text := range texts {
				if bytes.Contains(get(t, filepath.Join(folder, file)), []byte(text)) {
					t.Errorf("%s: %s has %q", name, file, text)
				}
			}
		}
	}
}

// showsRun checks that a page has the ID, the time, the state and the hash of the saved data, each once where it belongs.
func showsRun(t *testing.T, out string, pages ...string) {
	t.Helper()
	f := findings(t, out)
	state := map[string]string{
		model.WorktreeClean:   "no uncommitted changes",
		model.WorktreeDirty:   "with uncommitted changes, so the revision is not all that was audited",
		model.WorktreeNoGit:   "the folder has no Git",
		model.WorktreeUnknown: "not known whether there were uncommitted changes",
	}[f.Run.Worktree]
	at, err := time.Parse(time.RFC3339Nano, f.Run.GeneratedAt)
	if err != nil {
		t.Fatal(err)
	}
	line := `Audit run <code>` + f.Run.ID + "</code> · made " + at.UTC().Format("2006-01-02 15:04 UTC") + " · " + state + "</p>"
	hash := "<code>" + hashOf(t, get(t, filepath.Join(out, "findings.json"))) + "</code>"
	for _, page := range pages {
		doc := string(get(t, filepath.Join(out, page)))
		header, rest, _ := strings.Cut(doc, "</header>")
		if strings.Count(doc, line) != 1 || !strings.Contains(header, line) {
			t.Errorf("%s does not have once, in its header: %s", page, line)
		}
		if strings.Count(rest, hash) != 1 || strings.Count(doc, "Data hash") != 1 {
			t.Errorf("%s does not have once: Data hash, %s", page, hash)
		}
	}
}

// Both pages name the run as it is saved, in each state of the checkout.
func TestPagesNameTheRun(t *testing.T) {
	parallel(t)
	tools := func(t *testing.T, git bool) {
		dirs := fakeToolDir(t, []string{"npm"})
		if git {
			dirs += string(os.PathListSeparator) + "/usr/bin"
		}
		setenv(t, "PATH", dirs)
	}
	for _, tc := range []struct {
		state, ignored string
		commit, git    bool
	}{
		{state: model.WorktreeNoGit, git: true},
		{state: model.WorktreeUnknown, commit: true},
		{state: model.WorktreeClean, commit: true, git: true},
		{state: model.WorktreeDirty, commit: true, git: true, ignored: "package-lock.json\n"},
	} {
		t.Run(tc.state, func(t *testing.T) {
			dir := t.TempDir()
			target, env := recommendationFixture(t, dir)
			tools(t, tc.git)
			if tc.ignored != "" {
				put(t, filepath.Join(target, ".gitignore"), []byte(tc.ignored))
			}
			revision := ""
			if tc.commit {
				revision = mavenprobe.Commit(t, target)
			}
			// The output of an earlier run in the project is no change of it.
			out := filepath.Join(target, "reports", "audit")
			for range 2 {
				recommendationRun(t, numbered(env), target, out, "--replace")
			}
			if f := findings(t, out); f.Run.Worktree != tc.state || f.TargetRevision != revision {
				t.Fatalf("the state is %s, the revision %q; want %s, %q", f.Run.Worktree, f.TargetRevision, tc.state, revision)
			}
			showsRun(t, out, "report.html", planPageName)
		})
	}

	// A project can fix its versions with several files. Each of them is asked.
	t.Run("a requirements file that Git ignores", func(t *testing.T) {
		tools(t, true)
		target := t.TempDir()
		put(t, filepath.Join(target, ".gitignore"), []byte("dev.txt\n"))
		put(t, filepath.Join(target, "app", "requirements.txt"), []byte("a==1\n"))
		put(t, filepath.Join(target, "app", "dev.txt"), []byte("b==1\n"))
		revision := mavenprobe.Commit(t, target)
		for _, tc := range []struct {
			inputs []model.PythonInput
			want   string
		}{
			{[]model.PythonInput{{Source: "requirements.txt"}}, model.WorktreeClean},
			{[]model.PythonInput{{Source: "requirements.txt"}, {Source: "dev.txt"}}, model.WorktreeDirty},
		} {
			b := bundle{Manifest: manifest{GeneratedAt: "2026-12-29T15:38:00Z", Run: &model.RunRecord{}}}
			f := model.Findings{TargetRevision: revision, Projects: []model.Project{{Dir: "app", PythonInputs: tc.inputs}}}
			env := ownEnv(t, testEnv())
			env.Context = t.Context()
			b.nameRun(f, target, filepath.Join(t.TempDir(), "out"), env, &runContext{id: runNumber(1)})
			if got := b.Manifest.Run.Worktree; got != tc.want {
				t.Errorf("with %d files the state is %s, want %s", len(tc.inputs), got, tc.want)
			}
		}
	})
}

// A reader merges two values of one key and the hash has only the last, so findings.json of a run with an ID
// must not have a key twice, at any depth. A folder without an ID is read as before.
func TestFindingsOfARunHaveNoKeyTwice(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	named, none := filepath.Join(dir, "named"), filepath.Join(dir, "none")
	expect(t, 0, numbered(testEnv()), "run", "--target", target, "--out", named)
	expect(t, 0, testEnv(), "run", "--target", target, "--out", none)
	for _, tc := range []struct{ name, before, doubled, place string }{
		{"at the top", `"totals":{`, `"totals":{"records":99},"totals":{`, "/totals"},
		{"the time of the file", `"generated_at":"`, `"generated_at":"2020-01-01T00:00:00Z","generated_at":"`, "/generated_at"},
		{"in a nested object", `"totals":{`, `"totals":{"records":99,`, "/totals/records"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, from := range []string{named, none} {
				out := filepath.Join(t.TempDir(), "out")
				copyTree(t, from, out)
				name := filepath.Join(out, "findings.json")
				data := get(t, name)
				put(t, name, bytes.Replace(data, []byte(tc.before), []byte(tc.doubled), 1))
				if bytes.Equal(get(t, name), data) {
					t.Fatal("nothing is doubled")
				}
				if from == none {
					expect(t, 0, testEnv(), "query", "validate", "--bundle", out)
					expect(t, 0, testEnv(), "report", "--out", out)
					continue
				}
				refused := fmt.Sprintf("findings.json: %q is given twice", tc.place)
				// validate gives the error as JSON inside JSON.
				plain := func(text string) string { return strings.ReplaceAll(text, `\`, "") }
				if got := expect(t, 3, testEnv(), "query", "validate", "--bundle", out); !strings.Contains(plain(got.stderr), refused) {
					t.Errorf("validate says %s", got.stderr)
				}
				before := get(t, filepath.Join(out, "report.html"))
				if got := expect(t, 3, testEnv(), "report", "--out", out); !strings.Contains(plain(got.stderr), refused) {
					t.Errorf("report says %s", got.stderr)
				}
				if !bytes.Equal(get(t, filepath.Join(out, "report.html")), before) {
					t.Error("report wrote the page of a file that it refused")
				}
			}
		})
	}
}
