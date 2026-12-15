package analysis_test

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// sharedCodeCapture reads a judged report of the scanner, pinned by
// TestSharedCodeCapture in scan/cli.
func sharedCodeCapture(t *testing.T, name string) []byte {
	t.Helper()
	path := "../../cli/testdata/shared-code-capture/" + name + "/findings.json"
	if name == "hostile" {
		// Stored compressed: its strings hold control characters on purpose.
		path += ".gz"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(path, ".gz") {
		r, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if raw, err = io.ReadAll(r); err != nil {
			t.Fatal(err)
		}
	}
	return raw
}

func editSharedCode(t *testing.T, raw []byte, change func(report map[string]any)) []byte {
	t.Helper()
	var report map[string]any
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	change(report)
	out, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sharedPlacesOf(report map[string]any) []any {
	return report["shared_code"].(map[string]any)["places"].([]any)
}

// sharedPlaceOfRole returns the first saved place of a role.
func sharedPlaceOfRole(report map[string]any, role string) map[string]any {
	for _, p := range sharedPlacesOf(report) {
		if p.(map[string]any)["role"] == role {
			return p.(map[string]any)
		}
	}
	return nil
}

// resortSharedPlaces restores the saved order after an edit.
func resortSharedPlaces(report map[string]any) {
	places := sharedPlacesOf(report)
	count := func(p any, key string) float64 {
		return p.(map[string]any)["counts"].(map[string]any)[key].(float64)
	}
	sort.SliceStable(places, func(i, j int) bool {
		for _, key := range []string{"findings", "review", "entries"} {
			if a, b := count(places[i], key), count(places[j], key); a != b {
				return a > b
			}
		}
		return places[i].(map[string]any)["id"].(string) < places[j].(map[string]any)["id"].(string)
	})
}

// newerMiddlewarePlace turns a report into one of rule version 2 with an
// added middleware place, a role this build does not know.
func newerMiddlewarePlace(report map[string]any) {
	shared := report["shared_code"].(map[string]any)
	shared["version"] = 2.0
	base := sharedPlaceOfRole(report, "operation")
	place := map[string]any{}
	for k, v := range base {
		place[k] = v
	}
	place["id"] = "place:v2:" + strings.Repeat("ab", 32)
	place["role"], place["evidence_kind"] = "middleware", "middleware_definition"
	shared["places"] = append(sharedPlacesOf(report), place)
	resortSharedPlaces(report)
}

// sharedCodeMalformed lists the edits of the JavaScript capture's shared code
// that the shape checks of both readers reject. The Agent's TestReadSharedCode
// applies the same edits.
var sharedCodeMalformed = []struct {
	name string
	edit func(report map[string]any)
}{
	{"version zero", func(r map[string]any) { r["shared_code"].(map[string]any)["version"] = 0.0 }},
	{"null places", func(r map[string]any) { r["shared_code"].(map[string]any)["places"] = nil }},
	{"malformed ID", func(r map[string]any) { sharedPlaceOfRole(r, "operation")["id"] = "place:v1:xyz" }},
	{"duplicate ID", func(r map[string]any) {
		p := sharedPlacesOf(r)
		p[1].(map[string]any)["id"] = p[0].(map[string]any)["id"]
	}},
	{"places out of order", func(r map[string]any) {
		p := sharedPlacesOf(r)
		p[0], p[1] = p[1], p[0]
	}},
	{"edited count", func(r map[string]any) {
		c := sharedPlaceOfRole(r, "operation")["counts"].(map[string]any)
		c["protected"] = c["protected"].(float64) + 1
	}},
	{"unknown use", func(r map[string]any) {
		e := sharedPlaceOfRole(r, "operation")["entries"].([]any)[0].(map[string]any)
		e["use_ids"] = []any{"candidate:v1:unknown"}
	}},
	{"use under another entry", func(r map[string]any) {
		entries := sharedPlaceOfRole(r, "operation")["entries"].([]any)
		a, b := entries[0].(map[string]any), entries[1].(map[string]any)
		a["use_ids"], b["use_ids"] = b["use_ids"], a["use_ids"]
	}},
	{"unknown entry", func(r map[string]any) {
		sharedPlaceOfRole(r, "operation")["entries"].([]any)[0].(map[string]any)["entry_id"] = "entry:v1:unknown"
	}},
	{"unsorted entries", func(r map[string]any) {
		entries := sharedPlaceOfRole(r, "operation")["entries"].([]any)
		entries[0], entries[1] = entries[1], entries[0]
	}},
	{"edited statuses", func(r map[string]any) {
		sharedPlaceOfRole(r, "operation")["entries"].([]any)[0].(map[string]any)["statuses"] = []any{"confirmed_vulnerability"}
	}},
	{"unknown input_source_here", func(r map[string]any) {
		sharedPlaceOfRole(r, "value_step")["entries"].([]any)[0].(map[string]any)["input_source_here"] = "here"
	}},
	{"value step without input_source_here", func(r map[string]any) {
		sharedPlaceOfRole(r, "value_step")["entries"].([]any)[0].(map[string]any)["input_source_here"] = nil
	}},
	{"missing input_source_here", func(r map[string]any) {
		delete(sharedPlaceOfRole(r, "value_step")["entries"].([]any)[0].(map[string]any), "input_source_here")
	}},
	{"operation with input_source_here", func(r map[string]any) {
		sharedPlaceOfRole(r, "operation")["entries"].([]any)[0].(map[string]any)["input_source_here"] = "inside"
	}},
	{"siblings on an operation", func(r map[string]any) {
		sharedPlaceOfRole(r, "operation")["siblings_without"] = []any{r["entries"].([]any)[0].(map[string]any)["id"]}
	}},
	{"title on two lines", func(r map[string]any) { sharedPlaceOfRole(r, "operation")["title"] = "first\nsecond" }},
	{"title with a carriage return", func(r map[string]any) { sharedPlaceOfRole(r, "operation")["title"] = "first\rsecond" }},
	{"title with a tab", func(r map[string]any) { sharedPlaceOfRole(r, "operation")["title"] = "first\tsecond" }},
	{"title with a line separator", func(r map[string]any) { sharedPlaceOfRole(r, "operation")["title"] = "first\u2028second" }},
	{"bad digest", func(r map[string]any) { sharedPlaceOfRole(r, "operation")["sha256"] = "123" }},
	{"one entry", func(r map[string]any) {
		p := sharedPlaceOfRole(r, "value_step")
		p["entries"] = p["entries"].([]any)[:1]
		c := p["counts"].(map[string]any)
		c["entries"], c["entries_with_finding"], c["findings"] = 1.0, 1.0, 1.0
		resortSharedPlaces(r)
	}},
	{"unknown role of this rule version", func(r map[string]any) {
		sharedPlaceOfRole(r, "operation")["role"] = "middleware"
	}},
}

// sharedCodeRecomputed lists edits that keep the shape valid. The scanner
// recomputes a report of its own rule version and rejects them; the Agent,
// which cannot recompute, accepts them.
var sharedCodeRecomputed = []struct {
	name string
	edit func(report map[string]any)
}{
	{"edited title", func(r map[string]any) { sharedPlaceOfRole(r, "operation")["title"] = "function other() {" }},
	{"edited ID", func(r map[string]any) {
		sharedPlaceOfRole(r, "value_step")["id"] = "place:v1:" + strings.Repeat("0", 64)
		resortSharedPlaces(r)
	}},
	{"edited line", func(r map[string]any) {
		sharedPlaceOfRole(r, "operation")["location"].(map[string]any)["start_line"] = 1.0
	}},
	{"place removed", func(r map[string]any) {
		shared := r["shared_code"].(map[string]any)
		shared["places"] = sharedPlacesOf(r)[1:]
	}},
}

// TestSavedSharedCode is the scanner half of the reader checks: the saved
// reader accepts the scanner's report, an older report without shared code
// and a newer rule version with a role it does not know, and rejects every
// edit of a place of its own rule version.
func TestSavedSharedCode(t *testing.T) {
	raw := sharedCodeCapture(t, "js")
	saved, err := analysis.ReadSaved(raw)
	if err != nil || saved.SharedCode == nil || len(saved.SharedCode.Places) == 0 {
		t.Fatalf("capture: %v", err)
	}
	if _, err := analysis.ReadSaved(sharedCodeCapture(t, "next")); err != nil {
		t.Fatalf("wrapper capture: %v", err)
	}
	if _, err := analysis.ReadSaved(sharedCodeCapture(t, "hostile")); err != nil {
		t.Fatalf("capture of source with hostile text: %v", err)
	}
	accepted := map[string][]byte{
		"older report":          editSharedCode(t, raw, func(r map[string]any) { delete(r, "shared_code") }),
		"newer rule version":    editSharedCode(t, raw, func(r map[string]any) { r["shared_code"].(map[string]any)["version"] = 2.0 }),
		"newer role middleware": editSharedCode(t, raw, newerMiddlewarePlace),
	}
	for name, input := range accepted {
		if _, err := analysis.ReadSaved(input); err != nil {
			t.Errorf("%s rejected: %v", name, err)
		}
	}
	for _, tc := range append(append([]struct {
		name string
		edit func(report map[string]any)
	}{}, sharedCodeMalformed...), sharedCodeRecomputed...) {
		if _, err := analysis.ReadSaved(editSharedCode(t, raw, tc.edit)); err == nil {
			t.Errorf("%s accepted", tc.name)
		}
	}
	null := editSharedCode(t, raw, func(r map[string]any) { r["shared_code"] = nil })
	if _, err := analysis.ReadSaved(null); err == nil {
		t.Error("null shared_code accepted")
	}
	// A newer rule version still gets every shape check.
	for _, tc := range sharedCodeMalformed {
		input := editSharedCode(t, raw, func(r map[string]any) {
			tc.edit(r)
			if tc.name != "version zero" {
				r["shared_code"].(map[string]any)["version"] = 2.0
			}
		})
		if _, err := analysis.ReadSaved(input); err == nil && tc.name != "unknown role of this rule version" {
			t.Errorf("version 2, %s accepted", tc.name)
		}
	}
	wrappers := sharedCodeCapture(t, "next")
	listedSibling := editSharedCode(t, wrappers, func(r map[string]any) {
		p := sharedPlaceOfRole(r, "wrapper")
		p["siblings_without"] = []any{p["entries"].([]any)[0].(map[string]any)["entry_id"]}
	})
	if _, err := analysis.ReadSaved(listedSibling); err == nil {
		t.Error("a sibling that is also listed was accepted")
	}
}

// TestSharedCodeIsPure recomputes the list of a saved report and leaves the
// report itself unchanged.
func TestSharedCodeIsPure(t *testing.T) {
	saved, err := analysis.ReadSaved(sharedCodeCapture(t, "js"))
	if err != nil {
		t.Fatal(err)
	}
	before, _ := json.Marshal(saved)
	first, _ := json.Marshal(analysis.SharedCode(saved))
	second, _ := json.Marshal(analysis.SharedCode(saved))
	after, _ := json.Marshal(saved)
	if string(before) != string(after) || string(first) != string(second) {
		t.Fatal("the rule changed the report or gave two answers")
	}
}

// TestSharedCodeSchema holds the published schema to the Go types of the
// saved object, and validates the scanner's captures and a newer rule version
// against it.
func TestSharedCodeSchema(t *testing.T) {
	schema := readSchemaJSON(t, "../../../docs/scan/schema/zazzles.scan.findings.v4.schema.json").(map[string]any)
	defs := schema["$defs"].(map[string]any)
	if ref := schema["properties"].(map[string]any)["shared_code"].(map[string]any)["$ref"]; ref != "#/$defs/sharedCode" {
		t.Fatalf("shared_code property: %v", ref)
	}
	for def, ty := range map[string]reflect.Type{
		"sharedCode":   reflect.TypeFor[analysis.SharedCodeReport](),
		"sharedPlace":  reflect.TypeFor[analysis.SharedPlace](),
		"sharedCounts": reflect.TypeFor[analysis.SharedPlaceCounts](),
		"sharedEntry":  reflect.TypeFor[analysis.SharedPlaceEntry](),
	} {
		var names []string
		for i := range ty.NumField() {
			name, _, _ := strings.Cut(ty.Field(i).Tag.Get("json"), ",")
			names = append(names, name)
		}
		var properties, required []string
		for name := range defs[def].(map[string]any)["properties"].(map[string]any) {
			properties = append(properties, name)
		}
		for _, name := range defs[def].(map[string]any)["required"].([]any) {
			required = append(required, name.(string))
		}
		slices.Sort(names)
		slices.Sort(properties)
		slices.Sort(required)
		if !slices.Equal(names, properties) || !slices.Equal(names, required) {
			t.Errorf("%s: Go fields %v, schema properties %v, required %v", def, names, properties, required)
		}
	}
	for _, input := range [][]byte{sharedCodeCapture(t, "js"), sharedCodeCapture(t, "next"), editSharedCode(t, sharedCodeCapture(t, "js"), newerMiddlewarePlace)} {
		var value any
		if err := json.Unmarshal(input, &value); err != nil {
			t.Fatal(err)
		}
		if err := checkSchemaValue(schema, value, defs, "$"); err != nil {
			t.Fatal(err)
		}
	}
	bad := editSharedCode(t, sharedCodeCapture(t, "js"), func(r map[string]any) {
		sharedPlaceOfRole(r, "value_step")["entries"].([]any)[0].(map[string]any)["input_source_here"] = "here"
	})
	var value any
	_ = json.Unmarshal(bad, &value)
	if err := checkSchemaValue(schema, value, defs, "$"); err == nil {
		t.Fatal("schema accepted an unknown input_source_here")
	}
}

// TestSavedReasonWording: the policy reason of a protected SQL record changed
// from "Every request value reaches the database call as data." to "The
// request can only supply a value to the database call." Both wordings are
// saved values and this reader accepts a report with either.
func TestSavedReasonWording(t *testing.T) {
	raw := sharedCodeCapture(t, "js")
	const current, older = "The request can only supply a value to the database call.", "Every request value reaches the database call as data."
	if !bytes.Contains(raw, []byte(current)) {
		t.Fatal("the capture does not hold the current reason")
	}
	for _, input := range [][]byte{raw, bytes.ReplaceAll(raw, []byte(current), []byte(older))} {
		if _, err := analysis.ReadSaved(input); err != nil {
			t.Fatal(err)
		}
	}
}
