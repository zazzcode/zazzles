package remediationplan

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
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
	schema, algorithm := `"schema":"`+Schema+`"`, algorithmIs(Algorithm)
	unknown := `{"surprise":true,`
	later := func(version string) string { return `"schema":"zazzles.audit.remediation-plan/` + version + `"` }

	for name, tc := range map[string]struct {
		data string
		want string
	}{
		"another version": {with(schema, later("v2")),
			"remediation-plan.json has schema zazzles.audit.remediation-plan/v2; this build reads zazzles.audit.remediation-plan/v1"},
		"another version with an unknown field and another algorithm": {
			strings.Replace(strings.Replace(with(schema, later("v13")), algorithm, algorithmIs(Algorithm+1), 1), "{", unknown, 1),
			"remediation-plan.json has schema zazzles.audit.remediation-plan/v13; this build reads zazzles.audit.remediation-plan/v1"},
		"another version with a key in another case": {strings.Replace(with(schema, later("v2")), "{", `{"Surprise":true,`, 1),
			"remediation-plan.json has schema zazzles.audit.remediation-plan/v2; this build reads zazzles.audit.remediation-plan/v1"},
	} {
		_, err := Decode([]byte(tc.data))
		var other *OtherVersionError
		if !errors.As(err, &other) || err.Error() != tc.want {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, data := range map[string]string{
		"another algorithm":                            with(algorithm, algorithmIs(Algorithm+1)),
		"another algorithm with an unknown field":      strings.Replace(with(algorithm, algorithmIs(Algorithm+1)), "{", unknown, 1),
		"another algorithm with a key in another case": strings.Replace(with(algorithm, algorithmIs(Algorithm+1)), "{", `{"Surprise":true,`, 1),
	} {
		_, err := Decode([]byte(data))
		var other *OtherAlgorithmError
		if !errors.As(err, &other) || other.Found != Algorithm+1 || !strings.Contains(err.Error(), fmt.Sprint("algorithm ", Algorithm+1)) {
			t.Errorf("%s: %v", name, err)
		}
	}

	for name, data := range map[string]string{"nothing": "", "no JSON": "plan", "half a document": sound[:len(sound)/2],
		"two documents": sound + sound, "text after the document": sound + "x"} {
		if _, err := Decode([]byte(data)); err == nil || err.Error() != "remediation-plan.json is not one JSON document" {
			t.Errorf("%s: %v", name, err)
		}
	}

	// Of two equal keys the types merge the objects, and any other reader takes the first or the last.
	// The place is that of the second one, also in a file of another version or algorithm.
	last := func(field string) string { return strings.TrimSuffix(sound, "}\n") + "," + field + "}\n" }
	for name, tc := range map[string]struct{ data, place string }{
		"a value under a key in another case":   {with(`"identity":`, `"identity":{"build":{"VCS_revision":"leaked"}},"identity":`), "/identity"},
		"a list that the next one replaces":     {with(`"projects":`, `"projects":[{"Dir":"x"}],"projects":`), "/projects"},
		"another algorithm first":               {with(algorithm, algorithmIs(Algorithm+1)+","+algorithm), "/algorithm"},
		"another algorithm last":                {last(algorithmIs(Algorithm + 1)), "/algorithm"},
		"another version last":                  {last(later("v2")), "/schema"},
		"the same value":                        {with(algorithm, algorithm+","+algorithm), "/algorithm"},
		"written with an escape":                {last(`"\u0061lgorithm":2`), "/algorithm"},
		"an unknown key":                        {last(`"new":1,"new":2`), "/new"},
		"in the build":                          {with(`"build":{`, `"build":{"audit_version":"x",`), "/identity/build/audit_version"},
		"in an edit":                            {strings.Replace(encoded(t, handRecord(t, "M1")), `"edits":[{`, `"edits":[{"target":"9.9.9",`, 1), "/projects/0/steps/0/edits/0/target"},
		"in a file of another version":          {strings.Replace(with(schema, later("v2")), algorithm, algorithm+","+algorithm, 1), "/algorithm"},
		"behind a number that no float64 holds": {with(algorithm, `"new":1e999,`+algorithm+","+algorithm), "/algorithm"},
	} {
		r, err := Decode([]byte(tc.data))
		var doubled *DoubledKeyError
		if !errors.As(err, &doubled) || err.Error() != `remediation-plan.json: "`+tc.place+`" is given twice` || !reflect.DeepEqual(r, Record{}) {
			t.Errorf("a key given twice, %s: %v, want the place %s", name, err, tc.place)
		}
	}

	big := with(`"target":"`, `"target":"`+strings.Repeat("a", FileLimit))
	for name, data := range map[string]string{
		"no version":                              with(schema+",", ""),
		"a text that is no version":               with(schema, later("v2 see http://x.example")),
		"a text in front of a version":            with(schema, `"schema":"see http://x.example zazzles.audit.remediation-plan/v2"`),
		"a version zero":                          with(schema, later("v0")),
		"a version with a long number":            with(schema, later("v"+strings.Repeat("9", 40))),
		"another schema":                          with(schema, `"schema":"other.example/v2"`),
		"no algorithm":                            with(algorithm+",", ""),
		"algorithm zero":                          with(algorithm, `"algorithm":0`),
		"a negative algorithm":                    with(algorithm, `"algorithm":-1`),
		"an algorithm that is a text":             with(algorithm, `"algorithm":"1"`),
		"an unknown field":                        strings.Replace(sound, "{", unknown, 1),
		"an unknown field of a project":           with(`"projects":[{`, `"projects":[{"surprise":1,`),
		"the algorithm in another case behind it": strings.TrimSuffix(sound, "}\n") + `,"Algorithm":2}`,
		"the version in another case behind it":   strings.TrimSuffix(sound, "}\n") + "," + strings.Replace(later("v2"), "schema", "SCHEMA", 1) + "}",
		"a letter that folds to one of a key":     strings.TrimSuffix(sound, "}\n") + `,"project\u017f":[]}`,
		"a value of another type":                 with(`"shape":"`, `"shape":7,"dir":"`),
		"over the limit":                          big,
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

// A key counts only as it is written. Go's decoder also takes one in another case for the field, so
// each key of a record, at every depth, is given in another case: in its place, and beside it.
func TestDecodeReadsExactKeys(t *testing.T) {
	depths := map[int]bool{}
	for _, name := range handRecords {
		sound := encoded(t, handRecord(t, name))
		for _, at := range regexp.MustCompile(`"([a-z0-9_]+)":`).FindAllStringSubmatchIndex(sound, -1) {
			key := sound[at[2]:at[3]]
			other := strings.ToUpper(key[:1]) + key[1:]
			depth := strings.Count(sound[:at[0]], "{") - strings.Count(sound[:at[0]], "}")
			depths[depth] = true
			for how, data := range map[string]string{
				"in its place": sound[:at[2]] + other + sound[at[3]:],
				"beside it":    sound[:at[0]] + `"` + other + `":null,` + sound[at[0]:],
			} {
				r, err := Decode([]byte(data))
				if err == nil || !reflect.DeepEqual(r, Record{}) {
					t.Fatalf("%s: %q %s, %d deep, was taken for %q: %v", name, other, how, depth, key, err)
				}
				var version *OtherVersionError
				var algorithm *OtherAlgorithmError
				if errors.As(err, &version) || errors.As(err, &algorithm) {
					t.Errorf("%s: %q %s: %v", name, other, how, err)
				}
				// The version and the algorithm are asked first, and are then missing.
				if head := depth == 1 && how == "in its place" && (key == "schema" || key == "algorithm"); !head && !strings.Contains(err.Error(), "/"+other+`" is no field`) {
					t.Errorf("%s: %q %s: the error names no place: %v", name, other, how, err)
				}
			}
		}
	}
	// Of several such keys the first one in the file is named.
	sound := encoded(t, handRecord(t, "N"))
	several := strings.Replace(strings.Replace(sound, `"build":{`, `"Zed":1,"build":{`, 1), `"projects":`, `"Abc":1,"projects":`, 1)
	if _, err := Decode([]byte(several)); err == nil || !strings.Contains(err.Error(), `"/identity/Zed" is no field`) {
		t.Errorf("several keys in another case: %v", err)
	}
	// The record, a project, a step and an edit.
	for depth := 1; depth <= 4; depth++ {
		if !depths[depth] {
			t.Errorf("no key stands %d deep", depth)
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

func algorithmIs(n int) string { return fmt.Sprintf(`"algorithm":%d`, n) }
