package analysis

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestRegistrationIDs: the IDs of design 2.5, written out as their compact JSON arrays.
func TestRegistrationIDs(t *testing.T) {
	sum := func(text string) string {
		s := sha256.Sum256([]byte(text))
		return hex.EncodeToString(s[:])
	}
	sha := strings.Repeat("ab", 32)
	site := Span{File: "src/app.js", StartLine: 3, EndLine: 3, StartByte: 40, EndByte: 61}
	definition := Span{File: "src/auth.js", StartLine: 1, EndLine: 4, StartByte: 0, EndByte: 90}
	object := "obj:v1:" + strings.Repeat("0", 64)
	if got, want := RegistrationID("value", site, sha, &definition, false, nil), "reg:v1:"+sum(`["registration","value","src/app.js","`+sha+`",40,61,"src/auth.js",0,90,false,null]`); got != want {
		t.Errorf("row with a definition: %s, want %s", got, want)
	}
	if got, want := RegistrationID("value", site, sha, &definition, true, &object), "reg:v1:"+sum(`["registration","value","src/app.js","`+sha+`",40,61,"src/auth.js",0,90,true,"`+object+`"]`); got != want {
		t.Errorf("row of a result handed over, on an object: %s, want %s", got, want)
	}
	// One line and one definition: the function and the result of calling it, or two
	// objects, are two rows (review pass 1, S3).
	ids := map[string]bool{RegistrationID("value", site, sha, &definition, false, nil): true, RegistrationID("value", site, sha, &definition, true, nil): true,
		RegistrationID("value", site, sha, &definition, false, &object): true}
	if len(ids) != 3 {
		t.Error("result_handed or the object does not change the ID")
	}
	if got, want := ObjectID(site, sha), "obj:v1:"+sum(`["object","src/app.js","`+sha+`",40,61]`); got != want {
		t.Errorf("object: %s, want %s", got, want)
	}
}

// registeredSample is a scan with one object of three entries, one of them a function
// entry (f3): a row tied by its own line to two entries, a row tied by the object, the row
// of the function entry, tied by the object to the entries that are no function entry,
// and an untied row.
func registeredSample() *RegisteredFunctions {
	sha := strings.Repeat("cd", 32)
	at := func(line int) Span {
		return Span{File: "app.js", StartLine: line, EndLine: line, StartByte: line * 10, EndByte: line*10 + 5}
	}
	object := RegistrationObject{ID: ObjectID(at(1), sha), Binding: Location{Span: at(1), SHA256: sha}, EntryIDs: []string{"e1", "e2", "f3"},
		HandedTo: []ObjectHandedTo{}, PackageValues: PackageValues{Lines: []Location{}}}
	row := func(line int, entries []string, onObject bool, tie string, untied bool) Registration {
		g := Registration{SiteKind: RegistrationSiteValue, Site: Location{Span: at(line), SHA256: sha}, EntryIDs: entries,
			Definition: Location{Span: at(100 + line), SHA256: sha}, ObjectTie: tie, Limits: []string{}}
		if onObject {
			g.ObjectID = &object.ID
		}
		g.ID = RegistrationID(g.SiteKind, g.Site.Span, sha, &g.Definition.Span, false, g.ObjectID)
		g.SetUntied(untied)
		return g
	}
	out := &RegisteredFunctions{Objects: []RegistrationObject{object}, Registrations: []Registration{
		row(2, []string{"e1", "e2"}, true, ObjectTieNone, false),
		row(3, []string{}, true, ObjectTieAll, false),
		row(4, []string{}, true, ObjectTieNotFunctions, true),
		row(5, []string{}, false, ObjectTieNone, true),
	}}
	out.Canonical()
	return out
}

// sampleFunction says which entries of registeredSample are function entries.
func sampleFunction(id string) bool { return id == "f3" }

func (g *RegisteredFunctions) rowAt(line int) *Registration {
	for i := range g.Registrations {
		if g.Registrations[i].Site.Span.StartLine == line {
			return &g.Registrations[i]
		}
	}
	return nil
}

// TestSelectRegistered is the selection of 06 section 4: only present entry IDs stay, each
// object counts the entries it lost, a row that loses every tie stays only when it would
// have been saved untied, and no row moves to another entry.
func TestSelectRegistered(t *testing.T) {
	g := registeredSample()
	g.selectRegistered(map[string]bool{"e1": true}, sampleFunction)
	if o := g.Objects[0]; !slices.Equal(o.EntryIDs, []string{"e1"}) || o.EntriesOutsideSelection != 2 {
		t.Errorf("object: %v, %d outside", o.EntryIDs, o.EntriesOutsideSelection)
	}
	if r := g.rowAt(2); r == nil || !slices.Equal(r.EntryIDs, []string{"e1"}) {
		t.Errorf("own line: %+v", r)
	}
	if len(g.Registrations) != 4 {
		t.Errorf("%d rows, want 4", len(g.Registrations))
	}

	// The function entry alone: the row of its own lines loses every tie, was not saved
	// untied and goes; it does not move to the object. The row tied by the object stays
	// tied to the function entry. The row of the function entry loses its tie by the object,
	// which reaches no function entry; it was saved untied and stays, untied.
	g = registeredSample()
	g.selectRegistered(map[string]bool{"f3": true}, sampleFunction)
	if g.rowAt(2) != nil {
		t.Error("the row of the lost own line stayed")
	}
	if r := g.rowAt(3); r == nil || len(r.EntryIDs) != 0 || r.ObjectTie != ObjectTieAll {
		t.Errorf("the row tied by the object is tied to the function entry: %+v", r)
	}
	if r := g.rowAt(4); r == nil || r.ObjectTie != ObjectTieNone || g.rowAt(5) == nil {
		t.Errorf("a row saved untied went, or the row of the function entry is still tied: %+v", r)
	}

	// No entry of the object: only the untied rows stay.
	g = registeredSample()
	g.selectRegistered(map[string]bool{}, sampleFunction)
	if len(g.Registrations) != 2 || g.rowAt(4) == nil || g.rowAt(5) == nil || g.Objects[0].EntriesOutsideSelection != 3 {
		t.Errorf("rows %d, outside %d", len(g.Registrations), g.Objects[0].EntriesOutsideSelection)
	}

	// An object that no row names after the selection is not saved (06, lead decision 5).
	g = registeredSample()
	g.Registrations = slices.DeleteFunc(g.Registrations, func(r Registration) bool { return r.Site.Span.StartLine == 4 })
	g.selectRegistered(map[string]bool{}, sampleFunction)
	if len(g.Registrations) != 1 || g.rowAt(5) == nil || len(g.Objects) != 0 {
		t.Errorf("rows %d, objects %d: want the untied row without an object only", len(g.Registrations), len(g.Objects))
	}
}

// TestSelectRegisteredBudget: rows that become untied by a selection count in the budget
// of untied rows of a file; the rows past it go and are counted.
func TestSelectRegisteredBudget(t *testing.T) {
	g := registeredSample()
	base := *g.rowAt(3)
	for i := range 70 {
		r := base
		r.Site.Span.StartByte, r.Site.Span.EndByte = 1000+i, 1001+i
		r.ID = RegistrationID(r.SiteKind, r.Site.Span, r.Site.SHA256, &r.Definition.Span, false, r.ObjectID)
		r.SetUntied(true)
		g.Registrations = append(g.Registrations, r)
	}
	g.Canonical()
	g.selectRegistered(map[string]bool{}, sampleFunction)
	untied := 0
	for _, r := range g.Registrations {
		if savedUntied(r) {
			untied++
		}
	}
	if untied != registrationUntiedPerFile || g.UntiedLeftOut != 71+1-registrationUntiedPerFile {
		t.Errorf("%d untied rows kept, %d left out", untied, g.UntiedLeftOut)
	}
}

// TestRegisteredCanonical: rows and objects of one ID, from two language reports, are one.
func TestRegisteredCanonical(t *testing.T) {
	a, b := registeredSample(), registeredSample()
	b.Registrations[0].Limits = append(b.Registrations[0].Limits, RegistrationLimitConditional)
	b.UntiedLeftOut, b.UntiedWithoutObject = 2, 3
	r := &AnalysisReport{Registered: a}
	r.AddRegistered(b)
	g := r.Registered
	if len(g.Registrations) != 4 || len(g.Objects) != 1 || g.UntiedLeftOut != 2 || g.UntiedWithoutObject != 3 {
		t.Fatalf("%d rows, %d objects, counts %d %d", len(g.Registrations), len(g.Objects), g.UntiedLeftOut, g.UntiedWithoutObject)
	}
	if !slices.Equal(g.Registrations[0].Limits, []string{RegistrationLimitConditional}) {
		t.Errorf("limits %v", g.Registrations[0].Limits)
	}
	if !slices.IsSortedFunc(g.Registrations, compareRegistrations) {
		t.Error("rows not in source order")
	}
}

// TestRegisteredCanonicalRuns: two rows of one ID that name two functions in runs, or one and
// none, are one row that names none; two that agree keep the function.
func TestRegisteredCanonicalRuns(t *testing.T) {
	whole := registeredSample().Registrations[0].Definition
	part := whole
	part.Span.StartByte++
	for _, tc := range []struct{ a, b, want *Location }{{&whole, &whole, &whole}, {&whole, &part, nil}, {&whole, nil, nil}, {nil, &part, nil}} {
		a, b := registeredSample(), registeredSample()
		a.Registrations[0].Runs, b.Registrations[0].Runs = tc.a, tc.b
		r := &AnalysisReport{Registered: a}
		r.AddRegistered(b)
		if got := r.Registered.Registrations[0].Runs; (got == nil) != (tc.want == nil) || got != nil && got.Span != tc.want.Span {
			t.Errorf("runs %v and %v: %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

// TestRegistrationScanBudget: a report keeps at most 512 untied rows, 64 in a file.
func TestRegistrationScanBudget(t *testing.T) {
	for _, n := range []int{512, 513} {
		g := &RegisteredFunctions{Objects: []RegistrationObject{}}
		for i := range n {
			at := Span{File: fmt.Sprintf("budget/%d.ts", i/64), StartLine: 1, EndLine: 1, StartByte: i, EndByte: i + 1}
			sha := strings.Repeat("ef", 32)
			g.Registrations = append(g.Registrations, Registration{ID: RegistrationID("value", at, sha, &at, false, nil), SiteKind: "value", Site: Location{Span: at, SHA256: sha},
				Definition: Location{Span: at, SHA256: sha}, ObjectTie: ObjectTieNone, EntryIDs: []string{}, Limits: []string{}})
		}
		g.Canonical()
		s := &SharedCodeReport{}
		registeredReport(s, g, nil)
		if err := validateSavedRegistrations(&AnalysisReport{}, s); (err == nil) != (n == 512) {
			t.Errorf("%d untied rows: %v", n, err)
		}
	}
}

// TestRegistrationScanBudgetMerged (06 section 4): the scan's budget of 512 untied rows
// holds for the languages together. Two language reports of 400 untied rows each, each
// within it, keep 512 after the merge, the rows with an object first, then the full names in
// text, each in source order; the 288 others are counted in untied_left_out and the report
// is valid.
func TestRegistrationScanBudgetMerged(t *testing.T) {
	sha := strings.Repeat("ef", 32)
	language := func(dir string, text int) *RegisteredFunctions {
		g := &RegisteredFunctions{UntiedLeftOut: 1}
		object := RegistrationObject{Binding: Location{Span: Span{File: dir + "/bus", StartLine: 1, EndLine: 1, StartByte: 0, EndByte: 3}, SHA256: sha}, EntryIDs: []string{},
			HandedTo: []ObjectHandedTo{}, PackageValues: PackageValues{Lines: []Location{}}}
		object.ID = ObjectID(object.Binding.Span, sha)
		g.Objects = []RegistrationObject{object}
		for i := range 400 {
			at := Span{File: fmt.Sprintf("%s/%d", dir, i/50), StartLine: 1, EndLine: 1, StartByte: i, EndByte: i + 1}
			row := Registration{SiteKind: RegistrationSiteValue, Site: Location{Span: at, SHA256: sha},
				Definition: Location{Span: at, SHA256: sha}, ObjectTie: ObjectTieNone, EntryIDs: []string{}, Limits: []string{}}
			if i < 400-text {
				row.ObjectID = &object.ID
			} else {
				row.SiteKind = RegistrationSiteText
			}
			row.ID = RegistrationID(row.SiteKind, at, sha, &at, false, row.ObjectID)
			g.Registrations = append(g.Registrations, row)
		}
		g.Canonical()
		return g
	}
	// "a": 390 rows with an object and 10 full names; "b": 400 with an object.
	r := &AnalysisReport{Registered: language("a", 10)}
	r.AddRegistered(language("b", 0))
	r.BudgetRegistered()
	g := r.Registered
	kept := map[string]int{}
	for _, row := range g.Registrations {
		kept[row.Site.Span.File[:1]+row.SiteKind]++
	}
	// The 790 rows with an object come first: a 390, then b 122; no full name is kept.
	if want := map[string]int{"avalue": 390, "bvalue": 122}; fmt.Sprint(kept) != fmt.Sprint(want) {
		t.Errorf("kept %v, want %v", kept, want)
	}
	if g.UntiedLeftOut != 2+288 {
		t.Errorf("untied_left_out %d, want the 2 of the languages and 288", g.UntiedLeftOut)
	}
	s := &SharedCodeReport{}
	registeredReport(s, g, nil)
	if err := validateSavedRegistrations(&AnalysisReport{}, s); err != nil {
		t.Error(err)
	}
}

// TestRegistrationSavedForm (06 section 7 point 4, the saved size): a row saves its site
// and its definition as location strings, the definition without its file when that is
// the file of the site, and saves no digest and no ID. A reader takes the digest of each
// file from files, or from file_digests for a file that files does not list, and derives
// the IDs again. Rows stand in source order.
func TestRegistrationSavedForm(t *testing.T) {
	sha, other := strings.Repeat("cd", 32), strings.Repeat("ef", 32)
	g := registeredSample()
	at := Span{File: "config/hooks.yaml", StartLine: 3, EndLine: 3, StartByte: 30, EndByte: 41}
	text := Registration{SiteKind: RegistrationSiteText, Site: Location{Span: at, SHA256: other}, Definition: Location{Span: Span{File: "app.js", StartLine: 7, EndLine: 9, StartByte: 70, EndByte: 99}, SHA256: sha},
		ObjectTie: ObjectTieNone, EntryIDs: []string{}, Limits: []string{}}
	text.ID = RegistrationID(text.SiteKind, at, other, &text.Definition.Span, false, nil)
	text.SetUntied(true)
	g.Registrations = append(g.Registrations, text)
	g.Canonical()
	r := &AnalysisReport{Files: []Evidence{{Kind: "file", Span: Span{File: "app.js", StartLine: 1, EndLine: 200, StartByte: 0, EndByte: 2000}, SHA256: sha}}, Registered: g,
		Entries: []EntryPoint{{ID: "e1", Kind: "http"}, {ID: "e2", Kind: "http"}, {ID: "f3", Kind: FunctionEntryKind}}}
	s := SharedCode(r)
	if want := []FileDigest{{File: "config/hooks.yaml", SHA256: other}}; !slices.Equal(s.FileDigests, want) {
		t.Fatalf("file_digests %v, want %v", s.FileDigests, want)
	}
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var saved struct {
		Registrations []map[string]any `json:"registrations"`
		Objects       []map[string]any `json:"objects"`
	}
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	var sites []string
	for _, row := range saved.Registrations {
		keys := slices.Sorted(maps.Keys(row))
		if want := []string{"definition", "entry_ids", "limits", "lines_left_out", "name", "object_id", "object_tie", "placement", "result_handed", "runs", "site", "site_kind"}; !slices.Equal(keys, want) {
			t.Fatalf("members %v, want %v", keys, want)
		}
		sites = append(sites, row["site"].(string)+" "+row["definition"].(string))
	}
	if want := []string{"app.js:2-2@20-25 102-102@1020-1025", "app.js:3-3@30-35 103-103@1030-1035", "app.js:4-4@40-45 104-104@1040-1045",
		"app.js:5-5@50-55 105-105@1050-1055", "config/hooks.yaml:3-3@30-41 app.js:7-9@70-99"}; !slices.Equal(sites, want) {
		t.Errorf("sites and definitions %v, want %v", sites, want)
	}
	if keys := slices.Sorted(maps.Keys(saved.Objects[0])); !slices.Equal(keys, []string{"binding", "entries_left_out", "entries_outside_selection", "entry_ids", "handed_to", "id", "label", "package_values", "unresolved_values"}) {
		t.Errorf("object members %v", keys)
	}

	// Read back: the digests and the IDs are derived again, equal to the writer's.
	var back SharedCodeReport
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if err := validateSavedRegistrations(r, &back); err != nil {
		t.Fatal(err)
	}
	for i, row := range back.Registrations {
		if want := s.Registrations[i]; row.ID != want.ID || row.Site != want.Site || row.Definition != want.Definition {
			t.Errorf("row %d read back as %+v, want %+v", i, row, want)
		}
	}
	if back.Objects[0].Binding != s.Objects[0].Binding {
		t.Errorf("object read back at %+v", back.Objects[0].Binding)
	}

	refused := map[string]func(*SharedCodeReport){
		"a file in neither files nor file_digests": func(c *SharedCodeReport) { c.FileDigests = []FileDigest{} },
		"a digest in file_digests for a file that files lists": func(c *SharedCodeReport) {
			c.FileDigests = append(c.FileDigests, FileDigest{File: "app.js", SHA256: sha})
		},
		"a digest that no location uses": func(c *SharedCodeReport) {
			c.FileDigests = append(c.FileDigests, FileDigest{File: "config/z.yaml", SHA256: other})
		},
		"rows out of source order": func(c *SharedCodeReport) {
			c.Registrations[0], c.Registrations[1] = c.Registrations[1], c.Registrations[0]
		},
	}
	for name, change := range refused {
		var c SharedCodeReport
		if err := json.Unmarshal(raw, &c); err != nil {
			t.Fatal(err)
		}
		change(&c)
		if err := validateSavedRegistrations(r, &c); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// A definition in the file of its site is saved without the file: the long form is a
	// second form of one value and is refused.
	long := strings.Replace(string(raw), `"definition":"102-102@1020-1025"`, `"definition":"app.js:102-102@1020-1025"`, 1)
	var c SharedCodeReport
	if err := json.Unmarshal([]byte(long), &c); err != nil {
		t.Fatal(err)
	}
	if err := validateSavedRegistrations(r, &c); err == nil {
		t.Error("a definition that repeats the file of its site: accepted")
	}
}

// TestRegistrationLocation: the one string of a location, read strictly.
func TestRegistrationLocation(t *testing.T) {
	for text, want := range map[string]Span{
		"src/app.js:3-4@40-61": {File: "src/app.js", StartLine: 3, EndLine: 4, StartByte: 40, EndByte: 61},
		"7-9@0-99":             {StartLine: 7, EndLine: 9, StartByte: 0, EndByte: 99},
	} {
		var l Location
		if err := json.Unmarshal([]byte(`"`+text+`"`), &l); err != nil || l.Span != want {
			t.Errorf("%s: %+v %v", text, l.Span, err)
		}
		if out, _ := json.Marshal(l); string(out) != `"`+text+`"` {
			t.Errorf("%s written as %s", text, out)
		}
	}
	for _, text := range []string{"", "app.js", "app.js:3@40-61", "app.js:03-4@40-61", "app.js:3-4@40", "app.js:0-4@40-61", "app.js:3-4@-1-61",
		"app.js:3-4@40-61 ", ":3-4@40-61", "a:b.js:3-4@40-61", "app.js:3-4@40-99999999999"} {
		var l Location
		if err := json.Unmarshal([]byte(`"`+text+`"`), &l); err == nil {
			t.Errorf("%q: read as %+v", text, l.Span)
		}
	}
	// A number of ten digits past the int of the build is refused, as the Agent's reader
	// refuses it, never clamped (review pass 3 of PR 450): shown with 32-bit numbers.
	for text, want := range map[string]bool{"app.js:3-4@40-2147483647": true, "app.js:3-4@40-2147483648": false, "app.js:3-4294967296@40-61": false} {
		if _, ok := parseLocationBits(text, 32); ok != want {
			t.Errorf("%s with 32-bit numbers: read %v, want %v", text, ok, want)
		}
	}
	if at, ok := parseLocation("app.js:3-4@40-9999999999"); strconv.IntSize == 64 && (!ok || int64(at.EndByte) != 9999999999) {
		t.Errorf("a number of ten digits on a 64-bit build: %+v %v", at, ok)
	}
}
