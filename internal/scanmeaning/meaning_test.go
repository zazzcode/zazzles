package scanmeaning

import (
	"crypto/sha256"
	"fmt"
	"go/parser"
	"go/token"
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

func TestOutcomeOf(t *testing.T) {
	for _, tc := range []struct {
		recordType, status string
		want               Outcome
		words              string
		active             bool
	}{
		{"finding", "confirmed_vulnerability", OutcomeConfirmed, "Confirmed", true},
		{"finding", "poor_practice", OutcomePoorPractice, "Poor practice", true},
		{"candidate", "needs_review", OutcomeReview, "Review", true},
		{"candidate", "needs_evidence", OutcomeReview, "Review", true},
		{"candidate", "supported_potential", OutcomeReview, "Review", true},
		{"candidate", "a_new_status", OutcomeReview, "Review", true},
		{"protection", "protected_for_claim", OutcomeProtected, "Protected", false},
		{"candidate", "not_applicable", OutcomeNotApplicable, "Not applicable", false},
		{"finding", "not_applicable", OutcomeNotApplicable, "Not applicable", false},
	} {
		got := OutcomeOf(tc.recordType, tc.status)
		if got != tc.want || got.Words() != tc.words || got.Active() != tc.active {
			t.Errorf("%s %s: %v %q active %v", tc.recordType, tc.status, got, got.Words(), got.Active())
		}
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
