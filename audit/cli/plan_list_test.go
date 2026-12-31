package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/planpage"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// inList gives a page whose list says that its first pull request was merged.
func inList(t *testing.T, page []byte) []byte {
	t.Helper()
	out := bytes.Replace(page, []byte(`"state": "planned",
          "url": "not created yet",
          "tests": "not_run",
          "note": ""`), []byte(`"state": "merged",
          "url": "https://git.example/app/pull/41",
          "tests": "passed",
          "note": "Merged on Friday."`), 1)
	if bytes.Equal(out, page) {
		t.Fatal("the page has no list with a planned pull request")
	}
	return out
}

// TestReportKeepsTheList: what somebody wrote into the list of the page stands there after audit report too, and the plan
// that it is about is not written again. A list that cannot be kept costs one line and the exit code, and is not lost.
func TestReportKeepsTheList(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, target, source)
	plan, page := get(t, filepath.Join(source, planName)), get(t, filepath.Join(source, planPageName))

	list, err := planpage.ReadList(page)
	if err != nil || list == nil || len(list.Projects) == 0 {
		t.Fatalf("the page of a run has no list: %v", err)
	}
	if err := list.Follows(plan); err != nil {
		t.Errorf("the list names another file than %s: %v", planName, err)
	}

	// The plan of another build has another hash, and its page follows it.
	other := bytes.Replace(plan, []byte(`"build":{"audit_version":"`), []byte(`"build":{"audit_version":"9.`), 1)
	if bytes.Equal(other, plan) {
		t.Fatal("the plan names no build")
	}
	for name, plan := range map[string][]byte{"a plan of this build": plan, "a plan of another build": other} {
		for _, raw := range []bool{true, false} {
			out := copyBundle(t, source)
			if !raw {
				if err := os.RemoveAll(filepath.Join(out, "raw")); err != nil {
					t.Fatal(err)
				}
			}
			edited := inList(t, pageOf(t, plan))
			put(t, filepath.Join(out, planName), plan)
			put(t, filepath.Join(out, planPageName), edited)
			for range 2 {
				got := expect(t, 0, env, "report", "--out", out)
				if strings.Contains(got.stderr, "list: ") || !bytes.Equal(get(t, filepath.Join(out, planName)), plan) || !bytes.Equal(get(t, filepath.Join(out, planPageName)), edited) {
					t.Errorf("%s, raw/ %v: the plan or the page changed, or stderr is %q", name, raw, got.stderr)
				}
			}
		}
	}

	// A page whose text is behind gets the text of today, and keeps its values.
	t.Run("an older page", func(t *testing.T) {
		out := copyBundle(t, source)
		put(t, filepath.Join(out, planPageName), bytes.Replace(inList(t, page), []byte("The path, step by step"), []byte("The way"), 1))
		expect(t, 0, env, "report", "--out", out)
		if !bytes.Equal(get(t, filepath.Join(out, planPageName)), inList(t, page)) {
			t.Error("the page was not drawn again with its list")
		}
	})

	// Only a note was written, on a pull request that nobody began.
	t.Run("a note alone", func(t *testing.T) {
		out := copyBundle(t, source)
		noted := bytes.Replace(page, []byte(`"note": ""`), []byte(`"note": "Next week."`), 1)
		put(t, filepath.Join(out, planPageName), noted)
		expect(t, 0, env, "report", "--out", out)
		if bytes.Equal(noted, page) || !bytes.Equal(get(t, filepath.Join(out, planPageName)), noted) {
			t.Error("the note was lost")
		}
	})

	t.Run("the record of the work decides", func(t *testing.T) {
		out := copyBundle(t, source)
		_, work := workOn(t, plan)
		put(t, filepath.Join(out, planPageName), inList(t, page))
		put(t, filepath.Join(out, planWorkName), encodedWork(t, work))
		expect(t, 0, env, "report", "--out", out)
		list, err := planpage.ReadList(get(t, filepath.Join(out, planPageName)))
		if err != nil || list.Projects[0].Requests[0].State != remediationplan.WorkReady || list.Projects[0].Requests[0].PR() != 41 {
			t.Errorf("the list is %+v, error %v", list, err)
		}
	})

	edited := inList(t, page)
	for name, c := range map[string]struct {
		plan, page []byte
		says       string
	}{
		"another plan":         {other, edited, "it is about plan " + list.PlanSHA256[:12] + ", and remediation-plan.json is "},
		"no plan":              {nil, edited, planName},
		"no JSON":              {plan, bytes.Replace(edited, []byte(`"state": "merged",`), []byte(`"state": "merged"`), 1), "it is not one JSON document"},
		"a mistake alone":      {plan, bytes.Replace(page, []byte(`"note": ""`), []byte(`"note": `), 1), "it is not one JSON document"},
		"another pull request": {plan, bytes.Replace(edited, []byte(`"unit": "`), []byte(`"unit": "no-`), 1), `it is not in the plan`},
		"a page over its size": {plan, append(bytes.Clone(edited), bytes.Repeat([]byte(" "), remediationplan.FileLimit)...), "size limit"},
		"a state with a slip":  {plan, bytes.Replace(edited, []byte(`"state": "merged"`), []byte(`"state": "Merged"`), 1), `state is "Merged"`},
		"another tag":          {plan, bytes.Replace(edited, []byte(`id="pull-requests">`), []byte(`id="pull-requests" >`), 1), "its list cannot be read. Write what became of the pull requests into remediation-work.json"},
		"a key in capitals":    {plan, bytes.Replace(edited, []byte(`"note": "Merged on Friday."`), []byte(`"Note": "Merged on Friday."`), 1), `"projects/0/requests/0/Note" is no field of`},
		"an unknown key":       {plan, bytes.Replace(edited, []byte(`"note": "Merged on Friday."`), []byte(`"who": "nobody"`), 1), "unknown field"},
	} {
		t.Run(name, func(t *testing.T) {
			out := copyBundle(t, source)
			put(t, filepath.Join(out, planPageName), c.page)
			if c.plan != nil {
				put(t, filepath.Join(out, planName), c.plan)
			} else if err := os.Remove(filepath.Join(out, planName)); err != nil {
				t.Fatal(err)
			}
			before := treeDigests(t, out)
			got := expect(t, 3, env, "report", "--out", out)
			after := treeDigests(t, out)
			for _, file := range []string{planName, planPageName} {
				if before[file] != after[file] {
					t.Errorf("%s changed", file)
				}
			}
			if !strings.HasPrefix(got.stderr, "list: the pull requests in "+planPageName+" were not carried over, and the page stays as it is: ") || !strings.Contains(got.stderr, c.says) || strings.Count(got.stderr, "\n") != 1 {
				t.Errorf("stderr %q", got.stderr)
			}
			if !fileExists(filepath.Join(out, "report.html")) {
				t.Error("the report was not written")
			}
		})
	}
}
