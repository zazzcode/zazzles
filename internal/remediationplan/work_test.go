package remediationplan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// workedPlan has two projects in one directory, with the same units.
func workedPlan(t *testing.T) Record {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "records", "F1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	second := r.Projects[0]
	second.Ecosystem = "clay"
	r.Projects = []Project{r.Projects[0], second}
	return r
}

// TestWorkRecord changes one thing of a sound record at a time. Each is refused, for its own reason.
func TestWorkRecord(t *testing.T) {
	plan := workedPlan(t)
	dir, ecosystem := plan.Projects[0].Dir, plan.Projects[0].Ecosystem
	units := plan.Projects[0].Units
	entry := func(unit, rest string) string { return `{"unit":"` + unit + `",` + rest + `}` }
	merged := entry(units[0].ID, `"state":"merged","number":123,"url":"https://git.example/bakery/pull/123","tests":"passed"`)
	notMade := entry(units[1].ID, `"state":"not_made","reason":"The application does not start on the new oven."`)
	project := func(ecosystem string, requests ...string) string {
		return `{"dir":"` + dir + `","ecosystem":"` + ecosystem + `","requests":[` + strings.Join(requests, ",") + `]}`
	}
	record := func(projects ...string) string {
		return `{"schema":"` + WorkSchema + `","plan_sha256":"` + strings.Repeat("ab", 32) + `","read_at":"2026-12-29T10:59:00Z","projects":[` + strings.Join(projects, ",") + `]}`
	}
	first := func(rest string) string { return record(project(ecosystem, entry(units[0].ID, rest))) }
	whole := record(project(ecosystem, merged, notMade), project("clay", entry(units[0].ID, `"state":"open","number":7,"tests":"not_run"`)))
	read := func(text string, plan Record) error {
		w, err := DecodeWork([]byte(text))
		if err == nil {
			err = w.Check(plan)
		}
		return err
	}

	w, err := DecodeWork([]byte(whole))
	if err != nil || w.Check(plan) != nil {
		t.Fatalf("a sound record is refused: %v, %v", err, w.Check(plan))
	}
	if got := w.Projects[0].Requests; got[0].Number != 123 || got[0].Tests != TestsPassed || got[0].Gone() || !got[1].Gone() || !strings.HasPrefix(got[1].Reason, "The application") {
		t.Errorf("read %+v", got)
	}
	for name, text := range map[string]string{
		"nothing was begun":            record(),
		"a reason of the length":       first(`"state":"not_made","reason":"` + strings.Repeat("ö", ReasonLimit) + `"`),
		"closed with tests that fail":  first(`"state":"closed","number":1,"tests":"failed"`),
		"UTC written as a difference":  strings.Replace(whole, "10:59:00Z", "10:59:00+00:00", 1),
		"numbers in another order":     record(project("clay", merged), project(ecosystem, notMade)),
		"a record of the largest size": whole + strings.Repeat(" ", WorkLimit-len(whole)),
	} {
		if err := read(text, plan); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}

	made := func(rest string) string { return first(`"state":"merged","number":5,"tests":"passed"` + rest) }
	for name, c := range map[string]struct{ text, says string }{
		"too large":                 {whole + strings.Repeat(" ", WorkLimit), "byte limit"},
		"two documents":             {whole + whole, "not one JSON document"},
		"a key twice":               {strings.Replace(whole, `"number":123`, `"number":1,"number":123`, 1), `"/projects/0/requests/0/number" is given twice`},
		"an unknown key":            {strings.Replace(whole, `"number"`, `"merged_by":"a person","number"`, 1), "merged_by"},
		"a key in another case":     {strings.Replace(whole, `"number"`, `"Number"`, 1), "is no field of"},
		"another schema":            {strings.Replace(whole, "work/v1", "work/v2", 1), "another schema"},
		"no projects":               {strings.Replace(whole, `"projects"`, `"project"`, 1), "project"},
		"projects without a value":  {record()[:strings.Index(record(), "[")] + "null}", "projects has no value"},
		"no time":                   {strings.Replace(whole, "2026-12-29T10:59:00Z", "today", 1), "read_at"},
		"a time that is not UTC":    {strings.Replace(whole, "10:59:00Z", "10:59:00+02:00", 1), "read_at"},
		"an unknown project":        {record(project("glass", merged)), "is not in the plan"},
		"an unknown unit":           {strings.Replace(whole, `"unit":"`+units[1].ID, `"unit":"nobody`, 1), "it is not in the plan"},
		"a project twice":           {record(project(ecosystem), project(ecosystem)), "is given twice"},
		"a unit twice":              {record(project(ecosystem, merged, entry(units[0].ID, `"state":"open","number":9,"tests":"not_run"`))), "it is given twice"},
		"one number for two":        {record(project(ecosystem, merged), project("clay", entry(units[0].ID, `"state":"open","number":123,"tests":"not_run"`))), "another unit has its number 123"},
		"one address for two":       {strings.Replace(whole, `"number":7`, `"number":7,"url":"https://git.example/bakery/pull/123"`, 1), "another unit has its address"},
		"an unknown state":          {first(`"state":"done","number":1,"tests":"passed"`), `state is "done"`},
		"an unknown result":         {first(`"state":"open","number":1,"tests":"green"`), `tests is "green"`},
		"not made without a reason": {first(`"state":"not_made"`), "no reason says why"},
		"not made for a blank":      {first(`"state":"not_made","reason":" "`), "no reason says why"},
		"not made with a number":    {first(`"state":"not_made","reason":"It broke.","number":1`), "it was not made, and it has"},
		"not made with an address":  {first(`"state":"not_made","reason":"It broke.","url":"https://git.example/1"`), "it was not made, and it has"},
		"not made with tests":       {first(`"state":"not_made","reason":"It broke.","tests":"failed"`), "it was not made, and it has"},
		"merged with a reason":      {made(`,"reason":"It is good."`), "it has a reason"},
		"open without a number":     {first(`"state":"open","tests":"not_run"`), "it has no number"},
		"a number below one":        {first(`"state":"open","number":-4,"tests":"not_run"`), "it has no number"},
		"closed without tests":      {first(`"state":"closed","number":1`), "tests is"},
		"ready and failed":          {first(`"state":"ready","number":1,"tests":"failed"`), "its tests did not pass"},
		"ready and not run":         {first(`"state":"ready","number":1,"tests":"not_run"`), "its tests did not pass"},
		"plain HTTP":                {made(`,"url":"http://git.example/1"`), "not plain HTTPS"},
		"a script":                  {made(`,"url":"javascript:alert(1)"`), "not plain HTTPS"},
		"an address with a user":    {made(`,"url":"https://name@git.example/1"`), "not plain HTTPS"},
		"an address with a query":   {made(`,"url":"https://git.example/1?token=2"`), "not plain HTTPS"},
		"an address with a place":   {made(`,"url":"https://git.example/1#2"`), "not plain HTTPS"},
		"an address without a host": {made(`,"url":"https:///1"`), "not plain HTTPS"},
		"a reason of two lines":     {first(`"state":"not_made","reason":"It broke.\nTwice."`), "control character"},
		"the mark of the page":      {first(`"state":"not_made","reason":"It \u0001broke\u0001."`), "control character"},
		"a reason that is too long": {first(`"state":"not_made","reason":"` + strings.Repeat("ö", ReasonLimit+1) + `"`), "more than 500 characters"},
	} {
		if err := read(c.text, plan); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: error %v, want %q", name, err, c.says)
		}
	}
	empty := Record{Projects: []Project{{Dir: dir, Ecosystem: ecosystem}}}
	if err := read(record(), empty); err == nil || !strings.Contains(err.Error(), "the plan has no pull request") {
		t.Errorf("a plan without a pull request: %v", err)
	}
}

func TestWorkFollowsOnePlan(t *testing.T) {
	const sum = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" // of "abc"
	if err := (Work{PlanSHA256: sum}).Follows([]byte("abc")); err != nil {
		t.Error(err)
	}
	for digest, says := range map[string]string{sum: "it is about plan ba7816bf8f01, and remediation-plan.json is 88d4266fd4e6",
		strings.ToUpper(sum): "no SHA-256", "": "no SHA-256", sum + "0": "no SHA-256"} {
		if err := (Work{PlanSHA256: digest}).Follows([]byte("abcd")); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%q: %v, want %q", digest, err, says)
		}
	}
}
