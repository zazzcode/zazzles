package analysis

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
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
	object := RegistrationObject{ID: ObjectID(at(1), sha), SHA256: sha, Span: at(1), EntryIDs: []string{"e1", "e2", "f3"},
		HandedTo: []ObjectHandedTo{}, PackageValues: PackageValues{Lines: []SourceLine{}}}
	row := func(line int, entries []string, onObject bool, tie string, untied bool) Registration {
		g := Registration{Site: RegistrationSite{Kind: RegistrationSiteValue, SHA256: sha, Span: at(line)}, EntryIDs: entries,
			Definition: &RegisteredDefinition{SHA256: sha, Span: at(100 + line)}, ObjectTie: tie, Limits: []string{}}
		if onObject {
			g.ObjectID = &object.ID
		}
		g.ID = RegistrationID(g.Site.Kind, g.Site.Span, sha, &g.Definition.Span, false, g.ObjectID)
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
		r.ID = RegistrationID(r.Site.Kind, r.Site.Span, r.Site.SHA256, &r.Definition.Span, false, r.ObjectID)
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
	if !slices.IsSortedFunc(g.Registrations, func(x, y Registration) int { return strings.Compare(x.ID, y.ID) }) {
		t.Error("rows not sorted by ID")
	}
}

// TestRegistrationScanBudget: a report keeps at most 512 untied rows, 64 in a file.
func TestRegistrationScanBudget(t *testing.T) {
	for _, n := range []int{512, 513} {
		g := &RegisteredFunctions{Objects: []RegistrationObject{}}
		for i := range n {
			at := Span{File: fmt.Sprintf("budget/%d.ts", i/64), StartLine: 1, EndLine: 1, StartByte: i, EndByte: i + 1}
			sha := strings.Repeat("ef", 32)
			g.Registrations = append(g.Registrations, Registration{ID: RegistrationID("value", at, sha, &at, false, nil), Site: RegistrationSite{Kind: "value", SHA256: sha, Span: at},
				Definition: &RegisteredDefinition{SHA256: sha, Span: at}, ObjectTie: ObjectTieNone, EntryIDs: []string{}, Limits: []string{}})
		}
		g.Canonical()
		rows, objects, left, without := registeredReport(g)
		s := &SharedCodeReport{Registrations: rows, Objects: objects, UntiedLeftOut: left, UntiedWithoutObject: without}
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
		object := RegistrationObject{SHA256: sha, Span: Span{File: dir + "/bus", StartLine: 1, EndLine: 1, StartByte: 0, EndByte: 3}, EntryIDs: []string{},
			HandedTo: []ObjectHandedTo{}, PackageValues: PackageValues{Lines: []SourceLine{}}}
		object.ID = ObjectID(object.Span, sha)
		g.Objects = []RegistrationObject{object}
		for i := range 400 {
			at := Span{File: fmt.Sprintf("%s/%d", dir, i/50), StartLine: 1, EndLine: 1, StartByte: i, EndByte: i + 1}
			row := Registration{Site: RegistrationSite{Kind: RegistrationSiteValue, SHA256: sha, Span: at},
				Definition: &RegisteredDefinition{SHA256: sha, Span: at}, ObjectTie: ObjectTieNone, EntryIDs: []string{}, Limits: []string{}}
			if i < 400-text {
				row.ObjectID = &object.ID
			} else {
				row.Site.Kind = RegistrationSiteText
			}
			row.ID = RegistrationID(row.Site.Kind, at, sha, &at, false, row.ObjectID)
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
		kept[row.Site.Span.File[:1]+row.Site.Kind]++
	}
	// The 790 rows with an object come first: a 390, then b 122; no full name is kept.
	if want := map[string]int{"avalue": 390, "bvalue": 122}; fmt.Sprint(kept) != fmt.Sprint(want) {
		t.Errorf("kept %v, want %v", kept, want)
	}
	if g.UntiedLeftOut != 2+288 {
		t.Errorf("untied_left_out %d, want the 2 of the languages and 288", g.UntiedLeftOut)
	}
	rows, objects, left, without := registeredReport(g)
	if err := validateSavedRegistrations(&AnalysisReport{}, &SharedCodeReport{Registrations: rows, Objects: objects, UntiedLeftOut: left, UntiedWithoutObject: without}); err != nil {
		t.Error(err)
	}
}
