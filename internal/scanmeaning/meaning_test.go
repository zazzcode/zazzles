package scanmeaning

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func sum(text string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(text))) }

// TestImportsNeitherTool: both tools call the package, so it imports the
// standard library only.
func TestImportsNeitherTool(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) < 2 {
		t.Fatalf("package files: %v %v", files, err)
	}
	for _, name := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, raw, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range f.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			if first, _, _ := strings.Cut(path, "/"); strings.Contains(first, ".") {
				t.Errorf("%s imports %s", name, path)
			}
		}
	}
}

// TestOutcomeCountsSixColumns is 350.1: each of the eight final statuses has
// one outcome, one record type and one of six keys, only the first three
// columns ask for a repair, and no other value reads as a repair.
func TestOutcomeCountsSixColumns(t *testing.T) {
	statuses := []struct {
		status, recordType string
		want               Outcome
		words, key         string
		repair, active     bool
	}{
		{"confirmed_vulnerability", "finding", OutcomeConfirmed, "Confirmed", "vulnerable", true, true},
		{"confirmed_data_exposure", "finding", OutcomeExposed, "Exposed", "exposed", true, true},
		{"poor_practice", "finding", OutcomePoorPractice, "Poor practice", "poor_practice", true, true},
		{"needs_review", "analysis", OutcomeReview, "Review", "review", false, true},
		{"needs_evidence", "analysis", OutcomeReview, "Review", "review", false, true},
		{"supported_potential", "analysis", OutcomeReview, "Review", "review", false, true},
		{"protected_for_claim", "protection", OutcomeProtected, "Protected", "protected", false, false},
		{"not_applicable", "analysis", OutcomeNotApplicable, "Not applicable", "not_applicable", false, false},
	}
	var names []string
	for _, tc := range statuses {
		names = append(names, tc.status)
		o, recordType, ok := FinalStatus(tc.status)
		if o != tc.want || recordType != tc.recordType || !ok || OutcomeOf(tc.recordType, tc.status) != tc.want {
			t.Errorf("%s: outcome %d beside %q, listed %v", tc.status, o, recordType, ok)
		}
		if o.Words() != tc.words || o.Key() != tc.key || o.Repair() != tc.repair || o.Active() != tc.active || RepairStatus(tc.status) != tc.repair {
			t.Errorf("%s: %q %q repair %v active %v", tc.status, o.Words(), o.Key(), o.Repair(), o.Active())
		}
		for _, recordType := range []string{"finding", "analysis", "protection", "candidate", ""} {
			want := OutcomeReview
			if recordType == tc.recordType || tc.want == OutcomeNotApplicable {
				want = tc.want
			}
			if got := OutcomeOf(recordType, tc.status); got != want || ValidRecord(recordType, tc.status) != (recordType == tc.recordType) {
				t.Errorf("%s beside %q: outcome %d, valid %v", tc.status, recordType, got, ValidRecord(recordType, tc.status))
			}
		}
	}
	if !slices.Equal(FinalStatuses(), names) {
		t.Errorf("final statuses %q", FinalStatuses())
	}
	for _, status := range []string{"", "vulnerable", "exposed", "confirmed", "completed", "Confirmed_data_exposure", "a_new_status"} {
		if _, _, ok := FinalStatus(status); ok || RepairStatus(status) {
			t.Errorf("%q is a final status", status)
		}
		for _, recordType := range []string{"finding", "analysis", "protection", ""} {
			if got := OutcomeOf(recordType, status); got != OutcomeReview || ValidRecord(recordType, status) {
				t.Errorf("%q beside %q: outcome %d, valid %v", status, recordType, got, ValidRecord(recordType, status))
			}
		}
	}

	var keys []string
	for n, o := range Outcomes() {
		if int(o) != n {
			t.Errorf("outcome %d stands at %d", o, n)
		}
		keys = append(keys, o.Key())
	}
	if !slices.Equal(keys, []string{"vulnerable", "exposed", "poor_practice", "review", "protected", "not_applicable"}) {
		t.Errorf("keys %q", keys)
	}
	for _, o := range []Outcome{-1, 6} {
		if o.Key() != "" || o.Words() != "" || o.Repair() || o.Active() {
			t.Errorf("outcome %d has the key %q and the words %q", o, o.Key(), o.Words())
		}
	}
}

// TestOutcomePriority is 350.5: Vulnerable and Exposed share the first place,
// and members reduce to one outcome whatever their order.
func TestOutcomePriority(t *testing.T) {
	for n, want := range []int{0, 0, 1, 2, 3, 4} {
		if got := Outcomes()[n].Priority(); got != want {
			t.Errorf("%s has the priority %d, not %d", Outcomes()[n].Words(), got, want)
		}
	}
	for _, a := range Outcomes() {
		for _, b := range Outcomes() {
			got := Worst(a, b)
			if got != Worst(b, a) || got != a && got != b || got.Priority() != min(a.Priority(), b.Priority()) {
				t.Errorf("worst of %s and %s is %s", a.Words(), b.Words(), got.Words())
			}
			// Every pair but the tie of the first two follows the columns.
			if want := min(int(a), int(b)); int(got) != want {
				t.Errorf("worst of %s and %s is %s", a.Words(), b.Words(), got.Words())
			}
			order := CompareOutcomes(a, b)
			if order != -CompareOutcomes(b, a) || (order == 0) != (a == b) || order < 0 && got != a || order > 0 && got != b {
				t.Errorf("%s and %s compare as %d", a.Words(), b.Words(), order)
			}
		}
		if Worst(OutcomeNotApplicable, a) != a {
			t.Errorf("Not applicable changes %s", a.Words())
		}
		if Outcome(6).Priority() <= a.Priority() || Worst(Outcome(6), a) != a {
			t.Errorf("an unknown outcome comes before %s", a.Words())
		}
	}
	members := []Outcome{OutcomePoorPractice, OutcomeExposed, OutcomeReview, OutcomeConfirmed, OutcomeExposed, OutcomeProtected}
	for seed := range uint64(20) {
		rand.New(rand.NewPCG(seed, seed)).Shuffle(len(members), func(i, j int) { members[i], members[j] = members[j], members[i] })
		worst := OutcomeNotApplicable
		for _, o := range members {
			worst = Worst(worst, o)
		}
		if worst != OutcomeConfirmed {
			t.Fatalf("%v reduce to %s", members, worst.Words())
		}
	}
}

// ordinalUses lists the lines of Go code that take the place of an outcome in
// the enum for its urgency: an order operator, min, max, int or cmp.Compare on
// an outcome itself. By name, an outcome is a constant of this package, a
// value called worst and the result of OutcomeOf.
func ordinalUses(t *testing.T, name string, src any) (lines []int) {
	t.Helper()
	files := token.NewFileSet()
	f, err := parser.ParseFile(files, name, src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	last := func(e ast.Expr) string {
		switch x := e.(type) {
		case *ast.Ident:
			return x.Name
		case *ast.SelectorExpr:
			return x.Sel.Name
		}
		return ""
	}
	constants := []string{"OutcomeConfirmed", "OutcomeExposed", "OutcomePoorPractice", "OutcomeReview", "OutcomeProtected", "OutcomeNotApplicable"}
	outcome := func(e ast.Expr) bool {
		if call, ok := e.(*ast.CallExpr); ok {
			return last(call.Fun) == "OutcomeOf"
		}
		return strings.EqualFold(last(e), "worst") || slices.Contains(constants, last(e))
	}
	ast.Inspect(f, func(n ast.Node) bool {
		found := false
		switch x := n.(type) {
		case *ast.BinaryExpr:
			found = slices.Contains([]token.Token{token.LSS, token.LEQ, token.GTR, token.GEQ}, x.Op) && (outcome(x.X) || outcome(x.Y))
		case *ast.CallExpr:
			found = slices.Contains([]string{"min", "max", "int", "Compare"}, last(x.Fun)) && slices.ContainsFunc(x.Args, outcome)
		}
		if found {
			lines = append(lines, files.Position(n.Pos()).Line)
		}
		return true
	})
	return lines
}

// TestOutcomeNotOrdinal: no reader orders or reduces outcomes by their place
// in the enum. Priority, Worst and CompareOutcomes do that.
func TestOutcomeNotOrdinal(t *testing.T) {
	for code, want := range map[string]int{
		"_ = o <= OutcomePoorPractice": 1,
		"for o := analysis.OutcomeConfirmed; o <= analysis.OutcomeNotApplicable; o++ {}": 1,
		"c.Worst = min(c.Worst, pr.Worst)":                                               1,
		"_ = cmp.Compare(x.Worst, y.Worst)":                                              1,
		"_ = cmp.Compare(analysis.OutcomeOf(a), OutcomeOf(b))":                           1,
		"_ = int(a.worst) - int(b.worst)":                                                2,
		"_ = !ok || o < worst":                                                           1,
		"_ = cmp.Compare(a.Worst.Priority(), b.Worst.Priority())":                        0,
		"c.Worst = scanmeaning.Worst(c.Worst, pr.Worst)":                                 0,
		"_ = card{Worst: c.Worst.Priority()}":                                            0,
		"_ = o == OutcomeReview && v.OutcomeSeq < 1 && a.Worst == o":                     0,
	} {
		if got := ordinalUses(t, "example.go", "package p\nfunc f() {\n"+code+"\n}"); len(got) != want {
			t.Errorf("the guard finds %d ordinal uses in %q, not %d", len(got), code, want)
		}
	}
	files := 0
	for _, root := range []string{"../../scan", "../../agent"} {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "testdata" {
				return filepath.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			files++
			for _, line := range ordinalUses(t, path, nil) {
				t.Errorf("%s:%d orders outcomes by their place; use Priority, Worst or CompareOutcomes", path, line)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if files < 50 {
		t.Fatalf("only %d files read", files)
	}
}

func TestPrimaryType(t *testing.T) {
	for _, tc := range []struct {
		types      []string
		check, use string
		want       string
	}{
		{[]string{"sql-injection", "nosql"}, "declared", "candidate", "sql-injection"},
		{nil, "declared", "candidate", "declared"},
		{[]string{}, "", "candidate", "candidate"},
	} {
		if got := PrimaryType(tc.types, tc.check, tc.use); got != tc.want {
			t.Errorf("%v %q %q: %q, want %q", tc.types, tc.check, tc.use, got, tc.want)
		}
	}
}

func TestProblemKey(t *testing.T) {
	setting := SettingTarget(SettingHome{Kind: SettingGroup, Qualifier: "public", EntryIDs: []string{"e2", "e1"}})
	for _, tc := range []struct {
		target any
		want   string
	}{
		{nil, `["lib/a.js",10,20,"xss"]`},
		{"e1", `["lib/a.js",10,20,"xss","e1"]`},
		{setting, `["lib/a.js",10,20,"xss",["group",null,"public",["e1","e2"]]]`},
	} {
		if got := ProblemKey("lib/a.js", 10, 20, "xss", tc.target); got != sum(tc.want) {
			t.Errorf("target %v: key is not the hash of %s", tc.target, tc.want)
		}
	}
	for _, tc := range []struct {
		file       string
		start, end int
		want       bool
	}{{"a.js", 0, 1, true}, {"a.js", 5, 9, true}, {"", 5, 9, false}, {"a.js", 5, 5, false}, {"a.js", 9, 5, false}, {"a.js", -1, 5, false}, {"a.js", 0, 0, false}} {
		if got := Located(tc.file, tc.start, tc.end); got != tc.want {
			t.Errorf("Located(%q, %d, %d) = %v", tc.file, tc.start, tc.end, got)
		}
	}
}

func TestSettingHomeOf(t *testing.T) {
	for _, tc := range []struct {
		name  string
		scope *SettingScope
		raw   string
		want  SettingHome
	}{
		{"application", &SettingScope{Kind: SettingApplication, ApplicationID: "app:v1:a"}, "deployment",
			SettingHome{Kind: SettingApplication, ApplicationID: "app:v1:a", Qualifier: "deployment", Recorded: true}},
		{"own qualifier", &SettingScope{Kind: SettingApplication, Qualifier: "when@prod"}, "project",
			SettingHome{Kind: SettingApplication, Qualifier: "when@prod", Recorded: true}},
		{"group", &SettingScope{Kind: SettingGroup, EntryIDs: []string{"e1", "e2"}}, "public",
			SettingHome{Kind: SettingGroup, Qualifier: "public", EntryIDs: []string{"e1", "e2"}, Recorded: true}},
		{"entry", &SettingScope{Kind: SettingEntry, EntryIDs: []string{"e1"}}, "/files",
			SettingHome{Kind: SettingEntry, Qualifier: "/files", EntryIDs: []string{"e1"}, Recorded: true}},
		{"recorded as unknown", &SettingScope{Kind: SettingUnknown}, "web", SettingHome{Kind: SettingUnknown, Qualifier: "web", Recorded: true}},
		// Nothing is read out of the scope text.
		{"not recorded", nil, "project", SettingHome{Kind: SettingUnknown, Qualifier: "project"}},
	} {
		if got := SettingHomeOf(tc.scope, tc.raw); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestSettingGroupKey(t *testing.T) {
	for _, tc := range []struct {
		name string
		home SettingHome
		want string
	}{
		{"application, whatever the qualifier", SettingHome{Kind: SettingApplication, ApplicationID: "app:v1:a", Qualifier: "project"}, `["application","app:v1:a"]`},
		{"the same application", SettingHome{Kind: SettingApplication, ApplicationID: "app:v1:a", Qualifier: "when@prod"}, `["application","app:v1:a"]`},
		{"application not identified", SettingHome{Kind: SettingApplication, Qualifier: "project"}, `["application",""]`},
		{"group with members", SettingHome{Kind: SettingGroup, Qualifier: "public", EntryIDs: []string{"e2", "e1"}}, `["group","public",["e1","e2"]]`},
		{"group without members", SettingHome{Kind: SettingGroup, Qualifier: "docs"}, `["group","docs",null]`},
		{"reach not recorded", SettingHome{Kind: SettingUnknown, Qualifier: "web"}, `["unknown","problem-1"]`},
	} {
		if got := SettingGroupKey(tc.home, "problem-1"); got != "setting:"+sum(tc.want) {
			t.Errorf("%s: key is not the hash of %s", tc.name, tc.want)
		}
	}
	home := SettingHome{Kind: SettingGroup, EntryIDs: []string{"e2", "e1"}}
	if SettingTarget(home); !slices.Equal(home.EntryIDs, []string{"e2", "e1"}) {
		t.Error("the caller's members were reordered")
	}
}

// TestSettingRecordName: the occurrence counts within one finding ID in the
// order of the records' own fields, and the names come back in the order of
// the records given.
func TestSettingRecordName(t *testing.T) {
	base := SettingRecord{FindingID: "f1", UseID: "u1", EntryID: "e1", InvocationContextID: "i1", File: "a.yaml", StartLine: 3, SinkText: "a"}
	for name, later := range map[string]func(*SettingRecord){
		"use ID":                func(r *SettingRecord) { r.UseID = "u2" },
		"entry ID":              func(r *SettingRecord) { r.EntryID = "e2" },
		"invocation context ID": func(r *SettingRecord) { r.InvocationContextID = "i2" },
		"file":                  func(r *SettingRecord) { r.File = "b.yaml" },
		"start line":            func(r *SettingRecord) { r.StartLine = 10 },
		"sink text":             func(r *SettingRecord) { r.SinkText = "b" },
	} {
		second := base
		later(&second)
		if got := SettingRecordName([]SettingRecord{second, base}); !slices.Equal(got, []string{"record f1 1", "record f1 0"}) {
			t.Errorf("%s: names %q", name, got)
		}
	}
	// An earlier field decides before a later one.
	first, second := base, base
	first.SinkText, second.UseID = "z", "u2"
	if got := SettingRecordName([]SettingRecord{second, first}); !slices.Equal(got, []string{"record f1 1", "record f1 0"}) {
		t.Errorf("field order: names %q", got)
	}
	other := base
	other.FindingID = "f2"
	if got := SettingRecordName([]SettingRecord{other, base}); !slices.Equal(got, []string{"record f2 0", "record f1 0"}) {
		t.Errorf("two finding IDs: names %q", got)
	}
	if got := SettingRecordName(nil); len(got) != 0 {
		t.Errorf("no record: names %q", got)
	}
}

// TestProtectionAnswer is the reference of what a saved check answer means:
// the assessment status first, then the saved word.
func TestProtectionAnswer(t *testing.T) {
	outcomes := Outcomes()
	words := []string{"sufficient", "protected", "insufficient", "vulnerable", "uncertain", "not_applicable", "", "unsafe", "partial", "needs_evidence", "partly"}
	for _, tc := range []struct {
		status         string
		words          []string
		outcomes       []Outcome
		answer, source string
	}{
		{"not_run", words, []Outcome{OutcomeProtected}, "protects", "without_model_request"},
		{"not_run", words, []Outcome{OutcomeConfirmed, OutcomeExposed, OutcomePoorPractice, OutcomeReview, OutcomeNotApplicable}, "not_judged", ""},
		{"completed", []string{"sufficient", "protected"}, outcomes, "protects", "model"},
		{"completed", []string{"insufficient", "vulnerable"}, outcomes, "does_not_protect", "model"},
		{"completed", []string{"uncertain", "not_applicable", "", "unsafe", "partial", "needs_evidence", "partly"}, outcomes, "not_judged", "model"},
		{"failed", words, outcomes, "not_judged", ""},
		{"a_new_status", words, outcomes, "not_judged", ""},
		{"", words, outcomes, "not_judged", ""},
	} {
		for _, word := range tc.words {
			for _, o := range tc.outcomes {
				if answer, source := ProtectionAnswer(tc.status, word, o); answer != tc.answer || source != tc.source {
					t.Errorf("%q %q %s: %q %q, want %q %q", tc.status, word, o.Words(), answer, source, tc.answer, tc.source)
				}
			}
		}
	}
}

// TestAnswerWords holds each answer beside each outcome.
func TestAnswerWords(t *testing.T) {
	for _, tc := range []struct {
		answer, words string
		withStatus    map[Outcome]bool
	}{
		{"protects", "protects", map[Outcome]bool{OutcomeConfirmed: true, OutcomeExposed: true, OutcomePoorPractice: true, OutcomeReview: true, OutcomeProtected: false, OutcomeNotApplicable: true}},
		{"does_not_protect", "does not protect", map[Outcome]bool{OutcomeConfirmed: false, OutcomeExposed: false, OutcomePoorPractice: false, OutcomeReview: false, OutcomeProtected: true, OutcomeNotApplicable: true}},
		{"not_judged", "not judged", map[Outcome]bool{OutcomeConfirmed: false, OutcomeExposed: false, OutcomePoorPractice: false, OutcomeReview: false, OutcomeProtected: false, OutcomeNotApplicable: false}},
	} {
		if len(tc.withStatus) != len(Outcomes()) {
			t.Errorf("%s is held beside %d outcomes", tc.answer, len(tc.withStatus))
		}
		for o, want := range tc.withStatus {
			if words, withStatus := AnswerWords(tc.answer, o); words != tc.words || withStatus != want {
				t.Errorf("%s beside %s: %q with status %v", tc.answer, o.Words(), words, withStatus)
			}
		}
	}
}
