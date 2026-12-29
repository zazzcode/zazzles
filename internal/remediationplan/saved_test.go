package remediationplan

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// The saved form is compact, without HTML escaping, with [] for an empty list and one line feed at
// the end. What is written is read back as the same record.
func TestSavedForm(t *testing.T) {
	records := map[string]Record{}
	for _, name := range handRecords {
		records[name] = handRecord(t, name)
	}
	made, err := Build(Input{
		Identity: Identity{Target: "a <b> & c", FactsSHA256: "f"},
		Projects: []ProjectInput{
			project(step("one"), step("two", leaves)),
			{Dir: "clean", Ecosystem: "any", Source: SourceNone, Affected: judged(0),
				NoPlan: &Open{About: AboutPlan, Reason: NoPlanNothingAffected, Look: "the findings"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	records["made"] = made
	for name, r := range records {
		data := encoded(t, r)
		if strings.Count(data, "\n") != 1 || !strings.HasSuffix(data, "}\n") {
			t.Errorf("%s is not one line with one line feed at the end", name)
		}
		if strings.Contains(data, `": `) || strings.Contains(data, `, "`) {
			t.Errorf("%s is not compact", name)
		}
		if strings.Contains(data, `\u00`) {
			t.Errorf("%s has an HTML escape", name)
		}
		read, err := Decode([]byte(data))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(read, r) {
			t.Errorf("%s is read back as\n%+v\nwant\n%+v", name, read, r)
		}
		if again := encoded(t, read); again != data {
			t.Errorf("%s has other bytes when it is written again", name)
		}
	}
	data := encoded(t, made)
	if !strings.Contains(data, `"target":"a <b> & c"`) {
		t.Errorf("the target was escaped: %s", data)
	}
	// Every list of the record, of a project with a plan and of one without, is written.
	if !strings.Contains(data, `"revision":null,"evaluator":null,`) || !strings.Contains(data, `"inputs":[]`) {
		t.Errorf("identity: %s", data)
	}
	for _, list := range []string{"ends", "parts", "written_by_both", "steps", "runtimes", "units", "open"} {
		if !strings.Contains(data, `"`+list+`":[]`) {
			t.Errorf("no empty %s in %s", list, data)
		}
	}
	for _, list := range []string{"inputs", "projects", "ends", "parts", "written_by_both", "steps", "runtimes", "units", "open", "needs", "edits", "commands", "moves", "marks"} {
		if strings.Contains(data, `"`+list+`":null`) {
			t.Errorf("%s is null in %s", list, data)
		}
	}
}

// The version is read first, then the algorithm, then the record. So a file of a later build is
// named as such, whatever else it holds, and a text that is no version is never repeated.
func TestDecodeRefuses(t *testing.T) {
	sound := encoded(t, handRecord(t, "N"))
	with := func(old, new string) string {
		t.Helper()
		if strings.Count(sound, old) == 0 {
			t.Fatalf("the record has no %s", old)
		}
		return strings.Replace(sound, old, new, 1)
	}
	schema, algorithm := `"schema":"`+Schema+`"`, `"algorithm":1`
	unknown := `{"surprise":true,`
	later := func(version string) string { return `"schema":"zazzles.audit.remediation-plan/` + version + `"` }

	for name, tc := range map[string]struct {
		data string
		want string
	}{
		"another version": {with(schema, later("v2")),
			"remediation-plan.json has schema zazzles.audit.remediation-plan/v2; this build reads zazzles.audit.remediation-plan/v1"},
		"another version with an unknown field and another algorithm": {
			strings.Replace(strings.Replace(with(schema, later("v13")), algorithm, `"algorithm":2`, 1), "{", unknown, 1),
			"remediation-plan.json has schema zazzles.audit.remediation-plan/v13; this build reads zazzles.audit.remediation-plan/v1"},
	} {
		_, err := Decode([]byte(tc.data))
		var other *OtherVersionError
		if !errors.As(err, &other) || err.Error() != tc.want {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, data := range map[string]string{
		"another algorithm":                       with(algorithm, `"algorithm":2`),
		"another algorithm with an unknown field": strings.Replace(with(algorithm, `"algorithm":2`), "{", unknown, 1),
	} {
		_, err := Decode([]byte(data))
		var other *OtherAlgorithmError
		if !errors.As(err, &other) || other.Found != 2 || !strings.Contains(err.Error(), "algorithm 2") {
			t.Errorf("%s: %v", name, err)
		}
	}

	for name, data := range map[string]string{"nothing": "", "no JSON": "plan", "half a document": sound[:len(sound)/2],
		"two documents": sound + sound, "text after the document": sound + "x"} {
		if _, err := Decode([]byte(data)); err == nil || err.Error() != "remediation-plan.json is not one JSON document" {
			t.Errorf("%s: %v", name, err)
		}
	}

	big := with(`"target":"`, `"target":"`+strings.Repeat("a", FileLimit))
	for name, data := range map[string]string{
		"no version":                    with(schema+",", ""),
		"a text that is no version":     with(schema, later("v2 see http://x.example")),
		"a version zero":                with(schema, later("v0")),
		"a version with a long number":  with(schema, later("v"+strings.Repeat("9", 40))),
		"another schema":                with(schema, `"schema":"other.example/v2"`),
		"no algorithm":                  with(algorithm+",", ""),
		"algorithm zero":                with(algorithm, `"algorithm":0`),
		"a negative algorithm":          with(algorithm, `"algorithm":-1`),
		"an algorithm that is a text":   with(algorithm, `"algorithm":"1"`),
		"an unknown field":              strings.Replace(sound, "{", unknown, 1),
		"an unknown field of a project": with(`"projects":[{`, `"projects":[{"surprise":1,`),
		"a value of another type":       with(`"shape":"`, `"shape":7,"dir":"`),
		"over the limit":                big,
	} {
		r, err := Decode([]byte(data))
		var version *OtherVersionError
		var algorithm *OtherAlgorithmError
		if err == nil || errors.As(err, &version) || errors.As(err, &algorithm) {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !reflect.DeepEqual(r, Record{}) {
			t.Errorf("%s: a part of the record was returned with the error", name)
		}
		for _, text := range []string{"example", "9999"} {
			if strings.Contains(err.Error(), text) {
				t.Errorf("%s: the error repeats the file: %v", name, err)
			}
		}
	}
}

// Writer and reader have one limit: what is over it is not written, and what is written is read.
func TestSavedFormHasOneLimit(t *testing.T) {
	r := handRecord(t, "N")
	r.Identity.Target = ""
	room := FileLimit - len(encoded(t, r))
	r.Identity.Target = strings.Repeat("a", room)
	if _, err := Decode([]byte(encoded(t, r))); err != nil {
		t.Errorf("a record of the largest size: %v", err)
	}
	r.Identity.Target += "a"
	data, err := Encode(r)
	if err == nil || data != nil || !strings.Contains(err.Error(), "16777216") {
		t.Errorf("a record over the limit: %d bytes, %v", len(data), err)
	}
}
