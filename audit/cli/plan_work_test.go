package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/planpage"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// workOn gives a record in which every planned pull request of a saved plan was made and passed its tests.
func workOn(t *testing.T, plan []byte) (remediationplan.Record, remediationplan.Work) {
	t.Helper()
	record, err := remediationplan.Decode(plan)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(plan)
	work := remediationplan.Work{Schema: remediationplan.WorkSchema, PlanSHA256: hex.EncodeToString(sum[:]), ReadAt: "2026-12-29T10:59:00Z", Projects: []remediationplan.WorkProject{}}
	number := 40
	for _, p := range record.Projects {
		of := remediationplan.WorkProject{Dir: p.Dir, Ecosystem: p.Ecosystem, Requests: []remediationplan.Request{}}
		for _, u := range p.Units {
			number++
			of.Requests = append(of.Requests, remediationplan.Request{Unit: u.ID, State: remediationplan.WorkReady, Number: number, Tests: remediationplan.TestsPassed})
		}
		work.Projects = append(work.Projects, of)
	}
	if number == 40 {
		t.Fatal("the plan has no pull request")
	}
	return record, work
}

func encodedWork(t *testing.T, work remediationplan.Work) []byte {
	t.Helper()
	data, err := json.Marshal(work)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestReportDrawsTheWork: with a record of the work, report draws the page of both records and never writes the plan.
// A record that does not fit costs one line and the exit code, and changes neither file.
func TestReportDrawsTheWork(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, target, source)
	plan := get(t, filepath.Join(source, planName))

	drawn := func(t *testing.T, name string, plan []byte, change func(out string)) {
		t.Run(name, func(t *testing.T) {
			out := copyBundle(t, source)
			put(t, filepath.Join(out, planName), plan)
			record, work := workOn(t, plan)
			put(t, filepath.Join(out, planWorkName), encodedWork(t, work))
			change(out)
			var want bytes.Buffer
			if err := planpage.WriteWork(&want, record, work); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				got := expect(t, 0, env, "report", "--out", out)
				if strings.Contains(got.stderr, "work: ") || !bytes.Equal(get(t, filepath.Join(out, planName)), plan) {
					t.Errorf("the plan changed, or stderr is %q", got.stderr)
				}
				if page := get(t, filepath.Join(out, planPageName)); !bytes.Equal(page, want.Bytes()) || !bytes.Contains(page, []byte("PR #41")) {
					t.Error("the page is not that of both records")
				}
			}
		})
	}
	other := bytes.Replace(plan, []byte(`"build":{"audit_version":"`), []byte(`"build":{"audit_version":"9.`), 1)
	if bytes.Equal(other, plan) {
		t.Fatal("the plan names no build")
	}
	drawn(t, "a plan of this build", plan, func(string) {})
	drawn(t, "a plan of another build", other, func(string) {})
	drawn(t, "without raw/", plan, func(out string) {
		if err := os.RemoveAll(filepath.Join(out, "raw")); err != nil {
			t.Fatal(err)
		}
	})

	_, sound := workOn(t, plan)
	old := bytes.Replace(plan, []byte(`"algorithm":`), []byte(`"algorithm":9`), 1)
	oldWork := sound
	sum := sha256.Sum256(old)
	oldWork.PlanSHA256 = hex.EncodeToString(sum[:])
	foreign := sound
	foreign.PlanSHA256 = strings.Repeat("1a", 32)
	unread := sound
	unread.ReadAt = "today"
	for name, c := range map[string]struct {
		plan, work []byte
		says       string
	}{
		"another plan":          {plan, encodedWork(t, foreign), "it is about plan 1a1a1a1a1a1a, and remediation-plan.json is " + sound.PlanSHA256[:12]},
		"no JSON":               {plan, []byte("{"), "it is not one JSON document"},
		"a value that is wrong": {plan, encodedWork(t, unread), "read_at"},
		// The line names the key and its entry: a person looks for it in a long list.
		"a key left out":         {plan, bytes.Replace(encodedWork(t, sound), []byte(`,"note":""`), nil, 1), ": projects/0/requests/0/note has no value"},
		"a key twice":            {plan, bytes.Replace(encodedWork(t, sound), []byte(`"note":""`), []byte(`"note":"","note":""`), 1), `"projects/0/requests/0/note" is given twice`},
		"a key in capitals":      {plan, bytes.Replace(encodedWork(t, sound), []byte(`"note":""`), []byte(`"Note":""`), 1), `"projects/0/requests/0/Note" is no field of`},
		"a plan of other rules":  {old, encodedWork(t, oldWork), "was made by algorithm"},
		"no plan":                {nil, encodedWork(t, sound), planName},
		"a record over its size": {plan, bytes.Repeat([]byte(" "), remediationplan.WorkLimit+1), "size limit"},
	} {
		t.Run(name, func(t *testing.T) {
			out := copyBundle(t, source)
			put(t, filepath.Join(out, planWorkName), c.work)
			put(t, filepath.Join(out, planPageName), []byte("the last good page\n"))
			if c.plan != nil {
				put(t, filepath.Join(out, planName), c.plan)
			} else if err := os.Remove(filepath.Join(out, planName)); err != nil {
				t.Fatal(err)
			}
			before := treeDigests(t, out)
			got := expect(t, 3, env, "report", "--out", out)
			after := treeDigests(t, out)
			for _, file := range []string{planName, planPageName, planWorkName} {
				if before[file] != after[file] {
					t.Errorf("%s changed", file)
				}
			}
			if !strings.HasPrefix(got.stderr, "work: "+planWorkName+" was not used: ") || !strings.Contains(got.stderr, c.says) || strings.Count(got.stderr, "\n") != 1 {
				t.Errorf("stderr %q", got.stderr)
			}
			if !fileExists(filepath.Join(out, "report.html")) {
				t.Error("the report was not written")
			}
		})
	}

	// Opening a named pipe waits for a writer, so neither file is opened when it is one.
	for _, name := range []string{planWorkName, planName} {
		t.Run("a named pipe as "+name, func(t *testing.T) {
			out := t.TempDir()
			put(t, filepath.Join(out, planWorkName), encodedWork(t, sound))
			if err := os.RemoveAll(filepath.Join(out, name)); err != nil {
				t.Fatal(err)
			}
			if err := syscall.Mkfifo(filepath.Join(out, name), 0o600); err != nil {
				t.Fatal(err)
			}
			got := make(chan *planWork, 1)
			go func() { got <- readPlanWork(out) }()
			select {
			case w := <-got:
				if w == nil || w.problem == nil || w.problem.Error() != name+" is not a regular file" {
					t.Errorf("got %+v", w)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("it waits for the pipe")
			}
		})
	}

	// A new audit in the same folder leaves the record, and the next report says that it is about another plan.
	t.Run("run --replace", func(t *testing.T) {
		out := copyBundle(t, source)
		_, work := workOn(t, other)
		data := encodedWork(t, work)
		put(t, filepath.Join(out, planWorkName), data)
		expect(t, 0, env, "run", "--target", target, "--sources", "osv", "--remediation-facts", "--min-release-age=0", "--out", out, "--replace")
		if !bytes.Equal(get(t, filepath.Join(out, planWorkName)), data) || bytes.Contains(get(t, filepath.Join(out, planPageName)), []byte("PR #4")) {
			t.Error("run used the record of the work")
		}
		if got := expect(t, 3, env, "report", "--out", out); !strings.Contains(got.stderr, "it is about plan ") {
			t.Errorf("stderr %q", got.stderr)
		}
	})
}

// The published sample shows the page after the work, and the record that it is drawn from.
func TestAuditPlanningGalleryAfterTheWork(t *testing.T) {
	sample := filepath.Join("..", "..", "docs", "samples", "dependency-audit", "vuln-yarn-classic")
	work := get(t, filepath.Join(sample, "after-the-work", planWorkName))
	if err := schema.Validate(schema.RemediationWork, work, schema.Current); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	// The work names the plan by its hash, and so does the page: the published one, not the copy that this test reads.
	published, read := sha256Text(get(t, filepath.Join(sample, planName))), publishedPlan(t, "vuln-yarn-classic")
	if !bytes.Contains(work, published) {
		t.Fatal("the work is not of the published plan")
	}
	work = bytes.ReplaceAll(work, published, sha256Text(read))
	for name, data := range map[string][]byte{planName: read, planWorkName: work} {
		if err := os.WriteFile(filepath.Join(out, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var page bytes.Buffer
	if err := drawPlanWork(out, &page); err != nil {
		t.Fatal(err)
	}
	sampleFile(t, filepath.Join(sample, "after-the-work", planPageName), bytes.ReplaceAll(page.Bytes(), sha256Text(read), published))
}

func sha256Text(data []byte) []byte { return fmt.Appendf(nil, "%x", sha256.Sum256(data)) }

// The schema has the fields, states and results that the reader has, and the list in every published page fits it.
func TestSchemaOfTheWork(t *testing.T) {
	if name, ok := schema.ForIdentifier(remediationplan.WorkSchema); !ok || name != schema.RemediationWork {
		t.Errorf("%s has the schema %q", remediationplan.WorkSchema, name)
	}
	request := func(change func(*remediationplan.Request)) error {
		r := remediationplan.Request{Unit: "tests", Name: "Pull request 1 of 1", Title: "Working tests", State: remediationplan.WorkOpen, Number: 7,
			URL: "https://git.example/app/pull/7", Tests: remediationplan.TestsNotRun, Note: "Begun."}
		change(&r)
		data, err := json.Marshal(remediationplan.Work{About: "For who reads it.", Schema: remediationplan.WorkSchema, PlanSHA256: strings.Repeat("a", 64), ReadAt: "2026-12-30T12:00:00Z",
			Projects: []remediationplan.WorkProject{{Dir: ".", Ecosystem: "npm", Requests: []remediationplan.Request{r}}}})
		if err != nil {
			t.Fatal(err)
		}
		return schema.Validate(schema.RemediationWork, data, schema.Current)
	}
	for _, state := range []string{remediationplan.WorkPlanned, remediationplan.WorkOpen, remediationplan.WorkReady, remediationplan.WorkMerged, remediationplan.WorkClosed, remediationplan.WorkNotMade} {
		if err := request(func(r *remediationplan.Request) { r.State = state }); err != nil {
			t.Errorf("state %s: %v", state, err)
		}
	}
	for _, result := range []string{remediationplan.TestsPassed, remediationplan.TestsFailed, remediationplan.TestsNotRun} {
		if err := request(func(r *remediationplan.Request) { r.Tests = result }); err != nil {
			t.Errorf("tests %s: %v", result, err)
		}
	}
	for name, change := range map[string]func(*remediationplan.Request){
		"state":   func(r *remediationplan.Request) { r.State = "Merged" },
		"tests":   func(r *remediationplan.Request) { r.Tests = "green" },
		"address": func(r *remediationplan.Request) { r.URL = "https://git.example/app/pull/7?token=1" },
	} {
		if request(change) == nil {
			t.Errorf("the schema takes a wrong %s", name)
		}
	}
	// The schema writes out the two forms that the reader has. "" stands for a link or a time that is not there yet.
	var document struct {
		Properties map[string]struct{ Pattern string }
		Defs       map[string]struct {
			Properties map[string]struct{ Pattern string }
		} `json:"$defs"`
	}
	if err := json.Unmarshal(get(t, filepath.Join("..", "schema", schema.RemediationWork)), &document); err != nil {
		t.Fatal(err)
	}
	inside := func(form string) string { return strings.TrimSuffix(strings.TrimPrefix(form, "^"), "$") }
	if got, want := document.Defs["Request"].Properties["url"].Pattern, "^("+remediationplan.NoAddress+"|"+inside(remediationplan.AddressForm)+")?$"; got != want {
		t.Errorf("the schema has the address form %s, want %s", got, want)
	}
	if got, want := document.Properties["read_at"].Pattern, "^("+inside(remediationplan.TimeForm)+")?$"; got != want {
		t.Errorf("the schema has the time form %s, want %s", got, want)
	}
	// An address and a time that the reader takes fit the schema, and one that it refuses does not.
	plan := publishedPlan(t, "vuln-yarn-classic")
	agrees := func(name, address, at string, taken bool) {
		record, work := workOn(t, plan)
		work.ReadAt, work.Projects[0].Requests[0].URL = at, address
		data := encodedWork(t, work)
		read, err := remediationplan.DecodeWork(data)
		if err == nil {
			err = read.Check(record)
		}
		if fits := schema.Validate(schema.RemediationWork, data, schema.Current); (err == nil) != taken || (fits == nil) != taken {
			t.Errorf("%s: the reader says %v and the schema %v, want taken %t", name, err, fits, taken)
		}
	}
	const noon = "2026-12-30T12:00:00Z"
	for _, address := range []string{"", "https://git.example/@team/app/pull/7", "https://git.example:8443/my%20app/pull/7/"} {
		agrees(address, address, noon, true)
	}
	for _, address := range []string{"HTTPS://git.example/pull/7", "http://git.example/pull/7", "https://a@git.example/pull/7", "https://git.example/my app/pull/7", "https://git.example/%zz/pull/7",
		"https://git.example/pull/7#a", "https://git.example/\\pull/7", "https://"} {
		agrees(address, address, noon, false)
	}
	for at, taken := range map[string]bool{"2026-12-30T12:00:00+00:00": true, "2026-12-30T12:00:00.25Z": true, "2026-12-30T12:00:00+01:00": false, "2026-12-30T9:00:00Z": false, "2026-12-30": false, "today": false} {
		agrees(at, "", at, taken)
	}
	pages, err := filepath.Glob(filepath.Join("..", "..", "docs", "samples", "dependency-audit", "*", planPageName))
	if err != nil || len(pages) == 0 {
		t.Fatal("no published page", err)
	}
	for _, page := range pages {
		list, err := planpage.ReadList(get(t, page))
		if err != nil || list == nil {
			t.Fatal(page, err)
		}
		data, err := json.Marshal(list)
		if err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(schema.RemediationWork, data, schema.Current); err != nil {
			t.Errorf("the list in %s: %v", page, err)
		}
	}
}
