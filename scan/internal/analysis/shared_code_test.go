package analysis_test

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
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
	if strings.HasSuffix(name, "hostile") {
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

// newerMiddlewarePlace turns a report into one of rule version 99 with an
// added middleware place, a role this build does not know.
func newerMiddlewarePlace(report map[string]any) {
	shared := report["shared_code"].(map[string]any)
	shared["version"] = 99.0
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
// reader accepts the scanner's report and an older report without shared
// code, refuses a newer rule version, also one with a role it does not know,
// with the one message that asks for a rescan, and rejects every edit of a
// place of its own rule version.
func TestSavedSharedCode(t *testing.T) {
	raw := sharedCodeCapture(t, "rule2/js")
	saved, err := analysis.ReadSaved(raw)
	if err != nil || saved.SharedCode == nil || len(saved.SharedCode.Places) == 0 {
		t.Fatalf("capture: %v", err)
	}
	if _, err := analysis.ReadSaved(sharedCodeCapture(t, "rule2/next")); err != nil {
		t.Fatalf("wrapper capture: %v", err)
	}
	if _, err := analysis.ReadSaved(sharedCodeCapture(t, "rule2/hostile")); err != nil {
		t.Fatalf("capture of source with hostile text: %v", err)
	}
	if _, err := analysis.ReadSaved(editSharedCode(t, raw, func(r map[string]any) { delete(r, "shared_code") })); err != nil {
		t.Errorf("older report rejected: %v", err)
	}
	for name, input := range map[string][]byte{
		"newer rule version":    editSharedCode(t, raw, func(r map[string]any) { r["shared_code"].(map[string]any)["version"] = 99.0 }),
		"newer role middleware": editSharedCode(t, raw, newerMiddlewarePlace),
	} {
		var other *analysis.OtherRuleError
		if _, err := analysis.ReadSaved(input); !errors.As(err, &other) || other.Version != 99 {
			t.Errorf("%s: %v, want the message of rule 99", name, err)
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
				r["shared_code"].(map[string]any)["version"] = 99.0
			}
		})
		if _, err := analysis.ReadSaved(input); err == nil && tc.name != "unknown role of this rule version" {
			t.Errorf("version 99, %s accepted", tc.name)
		}
	}
	wrappers := sharedCodeCapture(t, "rule2/next")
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
	saved, err := analysis.ReadSaved(sharedCodeCapture(t, "rule2/js"))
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
	// Optional members: the index arrays, required by the version, and a
	// card's function.
	optional := map[string]bool{"cards": true, "included_pages": true, "function_id": true}
	for def, ty := range map[string]reflect.Type{
		"sharedCode":         reflect.TypeFor[analysis.SharedCodeReport](),
		"sharedPlace":        reflect.TypeFor[analysis.SharedPlace](),
		"sharedCounts":       reflect.TypeFor[analysis.SharedPlaceCounts](),
		"sharedEntry":        reflect.TypeFor[analysis.SharedPlaceEntry](),
		"sharedCard":         reflect.TypeFor[analysis.SharedCard](),
		"sharedIncludedPage": reflect.TypeFor[analysis.SharedIncludedPage](),
	} {
		var names, mandatory []string
		for i := range ty.NumField() {
			name, _, _ := strings.Cut(ty.Field(i).Tag.Get("json"), ",")
			names = append(names, name)
			if !optional[name] {
				mandatory = append(mandatory, name)
			}
		}
		var properties, required []string
		for name := range defs[def].(map[string]any)["properties"].(map[string]any) {
			properties = append(properties, name)
		}
		for _, name := range defs[def].(map[string]any)["required"].([]any) {
			required = append(required, name.(string))
		}
		slices.Sort(names)
		slices.Sort(mandatory)
		slices.Sort(properties)
		slices.Sort(required)
		if !slices.Equal(names, properties) || !slices.Equal(mandatory, required) {
			t.Errorf("%s: Go fields %v, schema properties %v, required %v", def, names, properties, required)
		}
	}
	for _, input := range [][]byte{sharedCodeCapture(t, "rule2/js"), sharedCodeCapture(t, "rule2/next"), editSharedCode(t, sharedCodeCapture(t, "rule2/js"), newerMiddlewarePlace)} {
		var value any
		if err := json.Unmarshal(input, &value); err != nil {
			t.Fatal(err)
		}
		if err := checkSchemaValue(schema, value, defs, "$"); err != nil {
			t.Fatal(err)
		}
	}
	bad := editSharedCode(t, sharedCodeCapture(t, "rule2/js"), func(r map[string]any) {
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
	raw := sharedCodeCapture(t, "rule2/js")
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

// cardCase is one case of the shared card corpus (cardCorpusPath), as the
// scanner's TestCardCorpusPinned writes it.
type cardCase struct {
	Name    string         `json:"name"`
	Capture string         `json:"capture"`
	Strip   bool           `json:"strip"`
	Set     map[string]any `json:"set"`
	Delete  []string       `json:"delete"`
	Budget  bool           `json:"budget"`
}

const cardCorpusPath = "../../cli/testdata/shared-code-capture/rule2/cards/mutations.json"

func readCardCorpus(t *testing.T) (valid, invalid []cardCase) {
	t.Helper()
	raw, err := os.ReadFile(cardCorpusPath)
	if err != nil {
		t.Fatal(err)
	}
	var corpus struct{ Valid, Invalid []cardCase }
	if err := json.Unmarshal(raw, &corpus); err != nil {
		t.Fatal(err)
	}
	if len(corpus.Valid) == 0 || len(corpus.Invalid) == 0 {
		t.Fatal("empty card corpus")
	}
	return corpus.Valid, corpus.Invalid
}

// applyCardCase returns the findings bytes of a case: its capture with the
// members of shared_code set or deleted.
func applyCardCase(t *testing.T, c cardCase) []byte {
	t.Helper()
	return editSharedCode(t, sharedCodeCapture(t, c.Capture), func(r map[string]any) {
		if c.Strip {
			delete(r, "shared_code")
			return
		}
		s := r["shared_code"].(map[string]any)
		for _, key := range c.Delete {
			delete(s, key)
		}
		for key, value := range c.Set {
			s[key] = value
		}
		if c.Budget {
			card := s["cards"].([]any)[0].(map[string]any)
			ids := make([]any, 1_000_001)
			for i := range ids {
				ids[i] = card["place_ids"].([]any)[0]
			}
			card["place_ids"] = ids
		}
	})
}

// TestCardMutationCorpus is the scanner half of the shared card corpus: the
// saved reader accepts each valid case and refuses each invalid one, on an
// unpaired copy, with an error that names a field and holds no source text.
// The Agent's codescan and command tests read the same corpus.
func TestCardMutationCorpus(t *testing.T) {
	valid, invalid := readCardCorpus(t)
	for _, c := range valid {
		if _, err := analysis.ReadSaved(applyCardCase(t, c)); err != nil {
			t.Errorf("%s refused: %v", c.Name, err)
		}
	}
	for _, c := range invalid {
		_, err := analysis.ReadSaved(applyCardCase(t, c))
		switch {
		case err == nil:
			t.Errorf("%s accepted", c.Name)
		case strings.Contains(err.Error(), "$_") || strings.Contains(err.Error(), "lookup") || !strings.Contains(err.Error(), ":"):
			t.Errorf("%s: error holds source text or names no field: %v", c.Name, err)
		}
	}
}

// TestCardRoundTrip reads the cards capture: the saved reader accepts it,
// its homes come from the saved index, and every non-setting record at an
// eligible place stands on one card or one included page: the lookup lines
// on one function card, the quiet line on its own card, the top-level line on
// a card without a function and the footer on the page that includes it.
func TestCardRoundTrip(t *testing.T) {
	r, err := analysis.ReadSaved(sharedCodeCapture(t, "rule2/cards"))
	if err != nil {
		t.Fatal(err)
	}
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatalf("homes: %v", err)
	}
	files := map[string][]string{}
	for _, c := range h.Cards {
		for _, op := range c.Operations {
			files[c.ID] = append(files[c.ID], fmt.Sprintf("%s:%d", op.File, op.StartLine))
		}
		if (c.FunctionID == "") != (len(c.Operations) == 1 && c.Operations[0].File == "lib/banner.php") {
			t.Errorf("card %v: function %q", files[c.ID], c.FunctionID)
		}
	}
	var got []string
	for _, f := range files {
		got = append(got, strings.Join(f, ","))
	}
	slices.Sort(got)
	if want := []string{"lib/banner.php:2", "lib/count.php:4", "lib/store.php:8,lib/store.php:9"}; !slices.Equal(got, want) {
		t.Fatalf("cards %v, want %v", got, want)
	}
	if len(h.Pages) != 1 || h.Pages[0].Operation.File != "lib/footer.php" {
		t.Fatalf("included pages: %+v", h.Pages)
	}
	// One line holds Confirmed, Poor practice and Review of three callers.
	statuses := map[string]bool{}
	for _, c := range h.Cards {
		for _, p := range c.Problems {
			if pr := h.Problems[p]; pr.File == "lib/store.php" && pr.StartLine == 8 {
				for _, i := range pr.Records {
					statuses[r.Findings[i].Status] = true
				}
			}
		}
	}
	if !statuses["confirmed_vulnerability"] || !statuses["poor_practice"] || !statuses["needs_review"] {
		t.Fatalf("statuses at lookup line 8: %v", statuses)
	}
	// The records in lib/ stand on a card or the page, the two settings of
	// php.ini in one setting group, every other record at its entry.
	for i, home := range h.Of {
		u := r.Uses[h.Use[i]]
		want := analysis.HomeEntry
		switch {
		case u.Configuration != nil:
			want = analysis.HomeSetting
		case strings.HasPrefix(u.Sink.Span.File, "lib/"):
			want = home.Kind
			if home.Kind == analysis.HomeEntry || home.Kind == analysis.HomeSetting {
				want = analysis.HomeCard
			}
		}
		if home.Kind != want {
			t.Errorf("record %s at %s: home %v", r.Findings[i].ID, u.Sink.Span.File, home)
		}
	}
	if len(h.Settings) != 1 || len(h.Settings[0].Problems) != 2 {
		t.Fatalf("settings: %+v", h.Settings)
	}
}

// TestCardSavedEqualsComputed: for every rule 2 capture, the homes read from
// the saved index equal the homes computed from the same report without it.
func TestCardSavedEqualsComputed(t *testing.T) {
	for _, name := range []string{"js", "py", "php", "next", "js-kind", "js-route", "cards", "hostile"} {
		saved, err := analysis.ReadSaved(sharedCodeCapture(t, "rule2/"+name))
		if err != nil {
			t.Fatal(err)
		}
		a, err := analysis.BuildHomes(saved)
		if err != nil {
			t.Fatal(err)
		}
		saved.SharedCode = nil
		b, err := analysis.BuildHomes(saved)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(a, b) {
			t.Errorf("%s: homes from the saved index differ from the computed ones", name)
		}
	}
}
