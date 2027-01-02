package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// The work on the plan in the folder goes on with the plan of a new audit. What the new plan does not have stands in earlier, in
// the file and on the page, also when the page is drawn again.
func TestWorkIsCarriedOver(t *testing.T) {
	parallel(t)
	target, run, env := plannedRun(t)
	plan, clean := get(t, filepath.Join(run, planName)), cleanRun(t, target, env)
	// The plan in the folder asked for another release. An earlier build with other rules made it.
	old := swapped(t, swapped(t, plan, `"target":"1.1.0"`, `"target":"1.0.9"`), algorithmIs(remediationplan.Algorithm), algorithmIs(remediationplan.Algorithm-1))
	_, work := workOn(t, plan)
	work.PlanSHA256 = digest(old)
	requests := work.Projects[0].Requests
	last := len(requests) - 1
	requests[last].Note, requests[last].URL = "Waits <b>for</b> a review.", "https://git.example/shop/pull/43"
	before := func(t *testing.T, work []byte) string {
		folder := filepath.Join(t.TempDir(), "plans")
		put(t, filepath.Join(folder, planName), old)
		put(t, filepath.Join(folder, planWorkName), work)
		return folder
	}
	save := func(run, folder string) []string {
		return []string{"plan", "save", "--bundle", run, "--plans", folder}
	}
	earlier := func(t *testing.T, folder string) []string {
		var out []string
		for _, p := range savedWorkIn(t, folder).Projects {
			for _, e := range p.Earlier {
				out = append(out, e.Unit+" "+e.State+" "+e.Reason)
			}
		}
		return out
	}
	gone := requests[last].Unit + " ready "

	t.Run("another release", func(t *testing.T) {
		// A file of the schema before is read as one without earlier.
		folder := before(t, bytes.Replace(encodedWork(t, work), []byte(remediationplan.WorkSchema), []byte("zazzles.remediation.plan-work/v2"), 1))
		got := expect(t, 0, env, save(run, folder)...)
		if !strings.Contains(got.stderr, "Entries that still fit: 2. Entries listed as earlier: 1\n") {
			t.Error(got.stderr)
		}
		now := savedWorkIn(t, folder)
		if at := earlier(t, folder); !slices.Equal(at, []string{gone + "replaced"}) || now.PlanSHA256 != digest(plan) || now.ReadAt != work.ReadAt || now.Projects[0].Requests[0].Unit != "tests" {
			t.Errorf("earlier has %v, and the work is %+v", at, now)
		}
		file := get(t, filepath.Join(folder, planWorkName))
		if err := schema.Validate(schema.RemediationWork, file, schema.Current); err != nil {
			t.Errorf("the file does not fit its schema: %v", err)
		}
		if schema.Validate(schema.RemediationWork, bytes.Replace(file, []byte(`"replaced"`), []byte(`"lost"`), 1), schema.Current) == nil {
			t.Error("the schema takes an unknown reason")
		}
		page := get(t, filepath.Join(folder, planPageName))
		for _, want := range []string{"Pull requests of an earlier plan", `href="https://git.example/shop/pull/43">PR #43</a>`, "The plan below has other changes in its place.", "Waits &lt;b&gt;for&lt;/b&gt; a review."} {
			if !bytes.Contains(page, []byte(want)) {
				t.Errorf("the page does not have %s", want)
			}
		}
		was := treeDigests(t, folder)
		expect(t, 0, env, "plan", "draw", "--plans", folder)
		if got := expect(t, 0, env, save(run, folder)...); strings.Contains(got.stderr, "carried over") {
			t.Error(got.stderr)
		}
		if !maps.Equal(treeDigests(t, folder), was) {
			t.Error("the same plan again changed a file")
		}
		expect(t, 0, env, "query", "plan", "--plans", folder)

		// Nothing is left to fix. The page still has what is open.
		expect(t, 0, env, save(clean, folder)...)
		if at := earlier(t, folder); !slices.Equal(at, []string{"tests ready not_needed", "removals ready not_needed", gone + "not_needed"}) {
			t.Errorf("after the clean audit earlier has %v", at)
		}
		was = treeDigests(t, folder)
		expect(t, 0, env, "plan", "draw", "--plans", folder)
		expect(t, 0, env, "query", "plan", "--plans", folder)
		page = get(t, filepath.Join(folder, planPageName))
		if !maps.Equal(treeDigests(t, folder), was) || !bytes.Contains(page, []byte(">PR #43</a>")) || bytes.Contains(page, []byte("no pull request exists yet")) {
			t.Error("the page of the clean audit does not show the open pull request")
		}
		// The next audit finds the same again.
		expect(t, 0, env, save(run, folder)...)
		if at := earlier(t, folder); !slices.Equal(at, []string{gone + "replaced"}) {
			t.Errorf("after the others are back earlier has %v", at)
		}
	})

	// The work has ended, one of them with nothing to do. A clean audit follows, and then the same fixes are needed again.
	t.Run("needed again", func(t *testing.T) {
		merged, was := work, work.Projects[0]
		was.Requests = slices.Clone(requests)
		for i := range was.Requests {
			r := &was.Requests[i]
			r.State, r.URL, r.Tests = remediationplan.WorkMerged, fmt.Sprintf("https://git.example/shop/pull/%d", 50+i), remediationplan.TestsPassed
			if r.Unit == "removals" {
				r.State, r.Number, r.URL, r.Tests, r.Note = remediationplan.WorkNotMade, 0, remediationplan.NoAddress, remediationplan.TestsNotRun, "Nothing to do: another one removes it."
			}
		}
		merged.Projects, merged.PlanSHA256 = []remediationplan.WorkProject{was}, digest(plan)
		folder := before(t, encodedWork(t, merged))
		put(t, filepath.Join(folder, planName), plan)
		expect(t, 0, env, save(clean, folder)...)
		if got := expect(t, 0, env, save(run, folder)...); !strings.Contains(got.stderr, "Entries that still fit: 1.") {
			t.Error(got.stderr)
		}
		if page := get(t, filepath.Join(folder, planPageName)); bytes.Contains(page, []byte("Each of them is decided.")) {
			t.Error("the page says that all is decided")
		}
		// Without the clean audit nobody knows whether the audit had the merges, so save names them.
		folder = before(t, bytes.ReplaceAll(encodedWork(t, merged), []byte(digest(plan)), []byte(digest(old))))
		if got := expect(t, 0, env, save(run, folder)...); !strings.Contains(got.stderr, "Work that ended, but the new plan still asks for it: project \".\" (npm), unit \"removals\" (not_made). See whether the audited commit has the merge, and whether the note still holds\n") {
			t.Error(got.stderr)
		}
	})

	t.Run("refused", func(t *testing.T) {
		wrong := work
		wrong.Projects = []remediationplan.WorkProject{{Dir: ".", Ecosystem: work.Projects[0].Ecosystem, Requests: slices.Clone(requests)}}
		wrong.Projects[0].Requests[0].Unit = "nobody"
		about := func(plan []byte) remediationplan.Work {
			w := work
			w.PlanSHA256 = digest(plan)
			return w
		}
		torn := swapped(t, old, `"parent":"tests"`, `"parent":"nobody"`)
		circle := swapped(t, old, `"parent":"tests"`, `"parent":"removals"`)
		stepless := swapped(t, old, `"steps":[{`, `"steps":[],"left":[{`)
		const back = "Put that plan back first, from Git or with audit plan save and the run that it came from. If somebody changed plan_sha256 in remediation-work.json, put the SHA-256 of that plan back before"
		long := work
		long.Projects = []remediationplan.WorkProject{work.Projects[0]}
		for i := range 1400 { // without the spaces of the form in which Audit writes it, it is under the limit
			e := remediationplan.Earlier{Request: requests[last], Reason: remediationplan.EarlierNotNeeded, Does: strings.Repeat("ab", 32)}
			e.Title = "Upgrade of something else"
			e.URL, e.Note = fmt.Sprintf("https://git.example/shop/pull/%d", 1000+i), strings.Repeat("n", 450)
			long.Projects[0].Earlier = append(long.Projects[0].Earlier, e)
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, encodedWork(t, long)); err != nil {
			t.Fatal(err)
		}
		for name, c := range map[string]struct {
			plan, work []byte
			says       string
		}{
			"no plan":                       {nil, encodedWork(t, work), "the plans folder has no " + planName + ". Put that plan back first"},
			"an edited plan":                {swapped(t, old, `"target":"1.0.9"`, `"target":"1.0.8"`), encodedWork(t, work), "it is about plan " + digest(old)[:12]},
			"a plan whose parts do not fit": {torn, encodedWork(t, about(torn)), "its parts do not fit together. " + back},
			"a plan in a circle":            {circle, encodedWork(t, about(circle)), "its parts do not fit together. " + back},
			"a step that is gone":           {stepless, encodedWork(t, about(stepless)), "its parts do not fit together. " + back},
			"too much written":              {old, compact.Bytes(), "would be over its limit of 1048576 bytes. Take entries of earlier plans out of it"},
			"no JSON":                       {old[:len(old)/2], encodedWork(t, about(old[:len(old)/2])), "unexpected end of JSON input. " + back},
			"an entry of no unit ":          {old, encodedWork(t, wrong), `unit "nobody": it is not in the plan. Correct it first`},
		} {
			folder := before(t, c.work)
			if c.plan == nil {
				remove(t, folder, planName)
			} else {
				put(t, filepath.Join(folder, planName), c.plan)
			}
			was := treeDigests(t, folder)
			if got := expect(t, exitNotClean, env, save(run, folder)...); got.stdout != "" || !strings.Contains(got.stderr, c.says) {
				t.Errorf("%s: %s%s, want %s", name, got.stdout, got.stderr, c.says)
			}
			if !maps.Equal(treeDigests(t, folder), was) {
				t.Errorf("%s: a refused save changed a file", name)
			}
		}
	})

	// The new work file is in place, and the command was stopped before the plan and the page were.
	t.Run("stopped", func(t *testing.T) {
		folder := before(t, encodedWork(t, work))
		expect(t, 0, env, save(run, folder)...)
		carried := get(t, filepath.Join(folder, planWorkName))
		put(t, filepath.Join(folder, planName), old)
		remove(t, folder, planPageName)
		put(t, filepath.Join(folder, stageName, "previous", planName), old)
		if got := expect(t, exitNotClean, env, save(run, folder)...); !strings.Contains(got.stderr, "delete "+stageName+" and run that command again") {
			t.Error(got.stderr)
		}
		remove(t, folder, stageName)
		expect(t, 0, env, save(run, folder)...)
		if !bytes.Equal(get(t, filepath.Join(folder, planWorkName)), carried) || !bytes.Equal(get(t, filepath.Join(folder, planName)), plan) {
			t.Error("the same command again does not finish the save")
		}
	})
}

// A save that carries the work over replaces its file at once: whoever looks always finds it.
func TestCarriedWorkIsNeverAway(t *testing.T) {
	parallel(t)
	target, run, env := plannedRun(t)
	other, folder := filepath.Join(t.TempDir(), "other"), filepath.Join(t.TempDir(), "plans")
	recommendationRun(t, env, target, other)
	_, work := workOn(t, get(t, filepath.Join(run, planName)))
	expect(t, 0, env, "plan", "save", "--bundle", run, "--plans", folder)
	put(t, filepath.Join(folder, planWorkName), encodedWork(t, work))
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
	for range 10 {
		expect(t, 0, env, "plan", "save", "--bundle", other, "--plans", folder)
		expect(t, 0, env, "plan", "save", "--bundle", run, "--plans", folder)
	}
	close(done)
	if <-gone {
		t.Error("the work file was away for a moment")
	}
	if !bytes.Equal(encodedWork(t, savedWorkIn(t, folder)), encodedWork(t, work)) {
		t.Error("the work changed on its way")
	}
}
