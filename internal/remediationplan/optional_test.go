package remediationplan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// optionalRecord has a value of every key that is left out when there is nothing to say. Its first project
// has a forced version and leaves a copy open, and its second has pins without an order.
func optionalRecord(t *testing.T) Record {
	t.Helper()
	in := project(step("plain"), step("pressed", forced))
	in.Dir, in.Affected, in.Plan.Cleared = "a", judged(3), judged(2)
	pins := ProjectInput{Dir: "b", Ecosystem: "any", Source: SourceNone, Affected: judged(2),
		NoPlan: &Open{About: AboutPlan, Reason: NoPlanPinsWithoutOrder, Look: "the groups"}}
	r := build(t, in, pins)
	p := r.Projects[0]
	b := besideOf(p, openCopy{"red", "high", nil}, openCopy{"blue", "high", nil}, openCopy{"gray", "high", []string{p.Ends[0].Place}})
	b.StaysOpen[0].NoFix = &Note{Code: "no_clearing_release", Text: "No release."}
	b.AskedBy = []AskedBy{{Place: PlaceCommon, Step: "pressed", Library: "old", Range: "^1"}}
	b.StaysOpen[0].Release = &ReleaseEffect{Version: "2", Removes: 1, Of: 2, NamedBy: []NamedAdvisory{{Advisory: Advisory{ID: "A-2"}, Severity: "high", Today: true}}}
	move := p.Steps[0].Moves[0]
	b.Undecided = []UndecidedRelease{{Package: move.Name, Version: move.To, Advisory: Advisory{ID: "A-3"}, Severity: "low"}}
	b.Following = "How the others follow."
	r.Projects[0] = p.WithBeside(b)
	p = r.Projects[1]
	b = besideOf(p, openCopy{"red", "high", nil}, openCopy{"blue", "high", nil})
	b.Pins = []Pin{{Package: "a", Today: "1", Fixed: "2"}}
	b.PinsOpen = []PinOpen{{Package: "c", Today: "1", Release: ptr("2"), Advisories: []Advisory{{ID: "A-1"}}, Reason: Note{Code: PinFixIncomplete, Text: "Not all."}}}
	b.PinNeeds = []PinNeeds{{Package: "a", Today: "1", Release: "2", Open: []Note{}, Moves: []PinMove{{Package: "d", Range: ">=2", Open: &Note{Code: "why", Text: "Why."}}}}}
	r.Projects[1] = p.WithBeside(b)
	for _, p := range r.Projects {
		if p.Beside == nil {
			t.Fatalf("the values do not fit: %+v", p.Open)
		}
	}
	return r
}

// A key that is left out when there is nothing to say is never written as null or as an empty list, and
// the reader refuses a record that does. Without the key the record is read, as one from before it.
func TestOptionalKeyIsWrittenOrLeftOut(t *testing.T) {
	r := optionalRecord(t)
	data := encoded(t, r)
	if read, err := Decode([]byte(data)); err != nil || !reflect.DeepEqual(read, r) {
		t.Fatalf("it is not read back: %v", err)
	}
	var saved map[string]any
	if err := json.Unmarshal([]byte(data), &saved); err != nil {
		t.Fatal(err)
	}
	beside := func(i int) map[string]any {
		return saved["projects"].([]any)[i].(map[string]any)["beside"].(map[string]any)
	}
	first := func(of map[string]any, list string) map[string]any { return of[list].([]any)[0].(map[string]any) }
	for _, tc := range []struct {
		in  map[string]any
		key string
	}{
		{beside(0), "asked_by"}, {beside(0), "undecided"}, {beside(1), "pins_open"}, {beside(1), "pin_needs"},
		{first(beside(0), "stays_open"), "no_fix"}, {first(first(beside(1), "pin_needs"), "moves"), "open"},
	} {
		was, there := tc.in[tc.key]
		if !there {
			t.Fatalf("the record has no %s", tc.key)
		}
		for _, empty := range []any{nil, []any{}, map[string]any{}} {
			tc.in[tc.key] = empty
			if _, err := Decode([]byte(inJSON(t, saved))); err == nil {
				t.Errorf("%s as %v is read", tc.key, empty)
			}
		}
		delete(tc.in, tc.key)
		read, err := Decode([]byte(inJSON(t, saved)))
		if err != nil {
			t.Errorf("without %s: %v", tc.key, err)
		} else if again := encoded(t, read); strings.Contains(again, `"`+tc.key+`":null`) {
			t.Errorf("%s is written as null", tc.key)
		}
		tc.in[tc.key] = was
	}
	// The same key in another case is no key.
	beside(0)["Asked_by"] = []any{}
	if _, err := Decode([]byte(inJSON(t, saved))); err == nil {
		t.Error("a key in another case is read")
	}
}

// The schema refuses an empty list where the reader does: at each list that is left out when it is empty.
func TestSchemaRefusesAnEmptyOptionalList(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "zazzles.audit.remediation-plan.v1.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs map[string]struct {
			Properties map[string]struct {
				MinItems int `json:"minItems"`
			} `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	lists := 0
	for _, typ := range []reflect.Type{reflect.TypeFor[Beside](), reflect.TypeFor[StaysOpen](), reflect.TypeFor[PinOpen](), reflect.TypeFor[PinNeeds](),
		reflect.TypeFor[PinMove](), reflect.TypeFor[AskedBy](), reflect.TypeFor[ReleaseEffect]()} {
		for i := range typ.NumField() {
			name, option, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
			left := typ.Field(i).Type.Kind() == reflect.Slice && option == "omitempty"
			if got := schema.Defs[typ.Name()].Properties[name].MinItems; (got == 1) != left {
				t.Errorf("%s.%s: minItems %d, left out when empty %v", typ.Name(), name, got, left)
			}
			if left {
				lists++
			}
		}
	}
	if lists != 4 {
		t.Errorf("%d lists were compared", lists)
	}
}

// Values that do not fit the plan cost what stands beside it and not the plan.
func TestNewFactsFitThePlan(t *testing.T) {
	for name, tc := range map[string]struct {
		project int
		change  func(*Beside)
		look    string
	}{
		"a step that is not there":         {0, func(b *Beside) { b.AskedBy[0].Step = "gone" }, "asked_by: the plan forces no version with step gone at common"},
		"a place without the step":         {0, func(b *Beside) { b.AskedBy[0].Place = PlaceOptionB }, "asked_by: the plan forces no version with step pressed at option_b"},
		"a step that is no forced version": {0, func(b *Beside) { b.AskedBy[0].Step = "plain" }, "asked_by: the plan forces no version with step plain at common"},
		"open pins beside a plan": {0, func(b *Beside) {
			b.PinsOpen = []PinOpen{{Package: "c", Today: "1", Advisories: []Advisory{}, Reason: Note{Code: PinNoFixFound}}}
		}, "pins: the project has an order"},
		"needs beside a plan":                   {0, func(b *Beside) { b.PinNeeds = []PinNeeds{{Moves: []PinMove{}, Open: []Note{}}} }, "pins: the project has an order"},
		"a package in both lists":               {1, func(b *Beside) { b.PinsOpen[0].Package = "a" }, "pins_open: a 1 stands twice"},
		"a package that is open twice":          {1, func(b *Beside) { b.PinsOpen = append(b.PinsOpen, b.PinsOpen[0]) }, "pins_open: c 1 stands twice"},
		"a reason that nobody placed":           {1, func(b *Beside) { b.PinsOpen[0].Reason.Code = "bad_luck" }, `pins_open: the reason of c is "bad_luck"`},
		"a release that is missing":             {1, func(b *Beside) { b.PinsOpen[0].Release = nil }, `pins_open: the reason of c is "fix_incomplete", and a release is named: false`},
		"a release that nobody found":           {1, func(b *Beside) { b.PinsOpen[0].Reason.Code = PinNoFixFound }, `pins_open: the reason of c is "no_fix_found", and a release is named: true`},
		"a list that is null":                   {1, func(b *Beside) { b.PinNeeds[0].Moves = nil }, "/pin_needs/0/moves is no list"},
		"another version of the package":        {1, func(b *Beside) { b.PinsOpen[0].Package, b.PinsOpen[0].Today = "a", "0" }, ""},
		"a release that is too young, and none": {1, func(b *Beside) { b.PinsOpen[0].Reason.Code, b.PinsOpen[0].Release = PinFixTooYoung, nil }, ""},
		"a release that is too young, and one":  {1, func(b *Beside) { b.PinsOpen[0].Reason.Code = PinFixTooYoung }, ""},
	} {
		p := optionalRecord(t).Projects[tc.project]
		b := clone(t, *p.Beside)
		tc.change(&b)
		got := p.WithBeside(b)
		if tc.look == "" {
			if got.Beside == nil {
				t.Errorf("%s is refused: %+v", name, got.Open)
			}
			continue
		}
		if got.Beside != nil || !slices.ContainsFunc(got.Open, func(o Open) bool {
			return o.Reason == ReasonBesideNotBalanced && strings.HasSuffix(o.Look, ", "+tc.look)
		}) {
			t.Errorf("%s: open %+v, want %q", name, got.Open, tc.look)
		}
		if kept(t, got) != kept(t, p) {
			t.Errorf("%s changes the plan", name)
		}
	}
}
