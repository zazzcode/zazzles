package scanmeaning

import (
	"cmp"
	"crypto/sha256"
	"fmt"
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
		words, column, key string
		repair, active     bool
	}{
		{"confirmed_vulnerability", "finding", OutcomeConfirmed, "Confirmed vulnerability", "Vulnerable", "vulnerable", true, true},
		{"confirmed_data_exposure", "finding", OutcomeExposed, "Confirmed data exposure", "Exposed", "exposed", true, true},
		{"poor_practice", "finding", OutcomePoorPractice, "Poor practice", "Poor practice", "poor_practice", true, true},
		{"needs_review", "analysis", OutcomeReview, "Review", "Review", "review", false, true},
		{"needs_evidence", "analysis", OutcomeReview, "Review", "Review", "review", false, true},
		{"supported_potential", "analysis", OutcomeReview, "Review", "Review", "review", false, true},
		{"protected_for_claim", "protection", OutcomeProtected, "Protected", "Protected", "protected", false, false},
		{"not_applicable", "analysis", OutcomeNotApplicable, "Not applicable", "Not applicable", "not_applicable", false, false},
	}
	var names []string
	for _, tc := range statuses {
		names = append(names, tc.status)
		o, recordType, ok := FinalStatus(tc.status)
		if o != tc.want || recordType != tc.recordType || !ok || OutcomeOf(tc.recordType, tc.status) != tc.want {
			t.Errorf("%s: outcome %q beside %q, listed %v", tc.status, o.Words(), recordType, ok)
		}
		if o.Words() != tc.words || o.Column() != tc.column || o.Key() != tc.key || o.Repair() != tc.repair || o.Active() != tc.active || RepairStatus(tc.status) != tc.repair {
			t.Errorf("%s: %q %q %q repair %v active %v", tc.status, o.Words(), o.Column(), o.Key(), o.Repair(), o.Active())
		}
		for _, recordType := range []string{"finding", "analysis", "protection", "candidate", ""} {
			want := OutcomeReview
			if recordType == tc.recordType || tc.want == OutcomeNotApplicable {
				want = tc.want
			}
			if got := OutcomeOf(recordType, tc.status); got != want || ValidRecord(recordType, tc.status) != (recordType == tc.recordType) {
				t.Errorf("%s beside %q: outcome %q, valid %v", tc.status, recordType, got.Words(), ValidRecord(recordType, tc.status))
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
				t.Errorf("%q beside %q: outcome %q, valid %v", status, recordType, got.Words(), ValidRecord(recordType, status))
			}
		}
	}

	columns := []Outcome{OutcomeConfirmed, OutcomeExposed, OutcomePoorPractice, OutcomeReview, OutcomeProtected, OutcomeNotApplicable}
	if !slices.Equal(Outcomes(), columns) {
		t.Errorf("the columns are %v", Outcomes())
	}
	var keys []string
	for _, o := range Outcomes() {
		keys = append(keys, o.Key())
	}
	if !slices.Equal(keys, []string{"vulnerable", "exposed", "poor_practice", "review", "protected", "not_applicable"}) {
		t.Errorf("keys %q", keys)
	}
	if (Outcome{}) != OutcomeConfirmed {
		t.Error("the zero value is not Vulnerable")
	}
	for _, o := range []Outcome{{6}, {255}} {
		if o.Key() != "" || o.Words() != "" || o.Column() != "" || o.Repair() || o.Active() {
			t.Errorf("outcome %v has the key %q and the words %q and %q", o, o.Key(), o.Words(), o.Column())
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
	// One total order: the columns, then every value outside the six.
	all := append(Outcomes(), Outcome{6}, Outcome{7})
	for i, a := range all {
		for j, b := range all {
			got, first := Worst(a, b), all[min(i, j)]
			if got != first || got != Worst(b, a) {
				t.Errorf("worst of %v and %v is %v", a, b, got)
			}
			if order := CompareOutcomes(a, b); order != cmp.Compare(i, j) || order != -CompareOutcomes(b, a) {
				t.Errorf("%v and %v compare as %d", a, b, order)
			}
		}
		if i < 6 && (Worst(OutcomeNotApplicable, a) != a || Outcome{6}.Priority() <= a.Priority()) {
			t.Errorf("Not applicable changes %s, or an unknown outcome comes before it", a.Words())
		}
	}
	// Only the two outcomes of the first place are the highest.
	for n, o := range append(Outcomes(), Outcome{6}) {
		if got := o.Highest(); got != (n < 2) {
			t.Errorf("%v is the highest: %v", o, got)
		}
	}
	// The one tie: equal priority, and Vulnerable stands for the pair.
	if OutcomeConfirmed.Priority() != OutcomeExposed.Priority() || Worst(OutcomeExposed, OutcomeConfirmed) != OutcomeConfirmed ||
		CompareOutcomes(OutcomeConfirmed, OutcomeExposed) >= 0 {
		t.Error("Vulnerable does not stand for the tie with Exposed")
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

// TestOutcomeNotOrdinal: an outcome is a struct, so the compiler refuses an
// order operator, min, max, a sort, a conversion to a number and an index on
// one, in every package and in every form. Nobody orders or reduces outcomes
// by their place in the columns; Priority, Worst and CompareOutcomes do that.
func TestOutcomeNotOrdinal(t *testing.T) {
	if kind := reflect.TypeFor[Outcome]().Kind(); kind != reflect.Struct {
		t.Fatalf("Outcome is a %s: the compiler would accept an ordered use", kind)
	}
}

// TestStatusFromAssessment: the answers of a completed assessment set a
// status that the assessment says itself, and a confirmed data exposure when
// the assessment established a confirmed vulnerability or a poor practice
// without a blocking gap. A scanner rule set every other status.
func TestStatusFromAssessment(t *testing.T) {
	const exposure = "confirmed_data_exposure"
	for _, tc := range []struct {
		status, state, said string
		blocked, want       bool
	}{
		{exposure, "completed", "confirmed_vulnerability", false, true},
		{exposure, "completed", "poor_practice", false, true},
		{exposure, "completed", "confirmed_vulnerability", true, false},
		{exposure, "completed", "poor_practice", true, false},
		// Only the recorded support of a scanner rule can hold these.
		{exposure, "completed", "needs_evidence", false, false},
		{exposure, "completed", "supported_potential", false, false},
		{exposure, "completed", "protected_for_claim", false, false},
		{exposure, "not_run", "", false, false},
		{exposure, "failed", "confirmed_vulnerability", false, false},
		// Equal words, as before the sixth outcome; a blocking gap does not
		// change who set the status.
		{"confirmed_vulnerability", "completed", "confirmed_vulnerability", false, true},
		{"needs_evidence", "completed", "needs_evidence", true, true},
		{"poor_practice", "completed", "needs_evidence", false, false},
		{"poor_practice", "completed", "confirmed_vulnerability", false, false},
		{"needs_evidence", "failed", "needs_evidence", false, false},
	} {
		if got := StatusFromAssessment(tc.status, tc.state, tc.said, tc.blocked); got != tc.want {
			t.Errorf("%q beside a %q assessment that says %q, blocked %v: %v", tc.status, tc.state, tc.said, tc.blocked, got)
		}
	}
}

// TestValidationSetsStatus: the settled answer of a validation question sets
// Protected (sufficient) or Poor practice (insufficient), and nothing else. A
// request that was not answered, a blocking gap, another answer or another
// final status leaves the validation open.
func TestValidationSetsStatus(t *testing.T) {
	for _, tc := range []struct {
		final, state, answer string
		blocked, want        bool
	}{
		{"protected_for_claim", "completed", "sufficient", false, true},
		{"poor_practice", "completed", "insufficient", false, true},
		{"protected_for_claim", "completed", "insufficient", false, false},
		{"poor_practice", "completed", "sufficient", false, false},
		{"protected_for_claim", "completed", "sufficient", true, false},
		{"poor_practice", "completed", "insufficient", true, false},
		{"protected_for_claim", "not_run", "sufficient", false, false},
		{"poor_practice", "failed", "insufficient", false, false},
		{"confirmed_vulnerability", "completed", "insufficient", false, false},
		{"confirmed_data_exposure", "completed", "insufficient", false, false},
		{"needs_evidence", "completed", "sufficient", false, false},
		{"protected_for_claim", "completed", "uncertain", false, false},
		{"protected_for_claim", "completed", "", false, false},
	} {
		if got := ValidationSetsStatus(tc.final, tc.state, tc.answer, tc.blocked); got != tc.want {
			t.Errorf("%q beside a %q validation answer %q, blocked %v: %v", tc.final, tc.state, tc.answer, tc.blocked, got)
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

// TestAssessmentStatuses: the raw words are the final statuses without the
// exposure, which no assessment says, in the same order.
func TestAssessmentStatuses(t *testing.T) {
	want := slices.DeleteFunc(FinalStatuses(), func(s string) bool { return s == "confirmed_data_exposure" })
	if got := AssessmentStatuses(); !slices.Equal(got, want) || len(got) != 7 {
		t.Fatalf("AssessmentStatuses() = %q, want %q", got, want)
	}
	for _, s := range append(FinalStatuses(), "", "confirmed", "Needs_review", "protected", "completed") {
		if got := AssessmentStatus(s); got != slices.Contains(want, s) {
			t.Errorf("AssessmentStatus(%q) = %v", s, got)
		}
	}
}

// TestPracticeRuleStatus: a practice rule sets only Poor practice or a
// Confirmed data exposure.
func TestPracticeRuleStatus(t *testing.T) {
	for _, s := range append(FinalStatuses(), "", "practice_rule", "Poor_practice") {
		want := s == "poor_practice" || s == "confirmed_data_exposure"
		if got := PracticeRuleStatus(s); got != want {
			t.Errorf("PracticeRuleStatus(%q) = %v", s, got)
		}
	}
}

// TestAnsweredPathGroup: the first completed group that says
// confirmed_vulnerability, else the first completed one, else none. The raw
// word decides, not the outcome: a poor_practice group does not win.
func TestAnsweredPathGroup(t *testing.T) {
	c := func(word string) PathGroup { return PathGroup{SavedStatus: "completed", SavedFindingStatus: word} }
	g := func(state, word string) PathGroup { return PathGroup{SavedStatus: state, SavedFindingStatus: word} }
	for _, tc := range []struct {
		name   string
		groups []PathGroup
		want   int
	}{
		{"no group", nil, -1},
		{"none completed", []PathGroup{g("failed", "confirmed_vulnerability"), g("not_run", "")}, -1},
		{"first completed", []PathGroup{g("failed", ""), c("needs_review"), c("protected_for_claim")}, 1},
		{"a later confirmed group wins", []PathGroup{c("needs_review"), c("poor_practice"), c("confirmed_vulnerability")}, 2},
		{"two confirmed: the first", []PathGroup{c("needs_evidence"), c("confirmed_vulnerability"), c("confirmed_vulnerability")}, 1},
		{"a failed confirmed group is skipped", []PathGroup{g("failed", "confirmed_vulnerability"), c("needs_review")}, 1},
		{"poor practice is no confirmation", []PathGroup{c("needs_review"), c("poor_practice")}, 0},
		{"the two saved words are not interchangeable", []PathGroup{g("confirmed_vulnerability", "completed")}, -1},
	} {
		if got := AnsweredPathGroup(tc.groups); got != tc.want {
			t.Errorf("%s: %d, want %d", tc.name, got, tc.want)
		}
	}
}

// basisCases is every combination of the inputs of the pairing rules: each
// final status and one unknown, each assessment state, each raw word and
// none, and each fact. Both readers refuse a raw word outside
// AssessmentStatuses before they ask a rule, so three such words stand in
// for the rest: the rules are the same function of them too, and no report
// reaches them.
func basisCases() (finals []string, bases []Basis) {
	finals = append(FinalStatuses(), "a_new_status")
	for _, state := range []string{"not_run", "failed", "completed"} {
		for _, word := range append(AssessmentStatuses(), "", "confirmed_data_exposure", "a_new_word", "completed") {
			for n := range 8 {
				bases = append(bases, Basis{SavedStatus: state, SavedFindingStatus: word, Blocked: n&1 != 0, Practice: n&2 != 0, RuledOut: n&4 != 0})
			}
		}
	}
	return finals, bases
}

// TestFinalSupport holds the pairing rule against the two readers' own
// copies as they stood before 350 C moved them here: the scanner's test
// order with its messages (analysis.validateSavedResult) and the Agent's
// (codescan.validSavedResult).
func TestFinalSupport(t *testing.T) {
	scanner := func(final string, b Basis) Support {
		settled := func(status string) bool {
			return b.SavedStatus == "completed" && b.SavedFindingStatus == status && !b.Blocked
		}
		switch final {
		case "confirmed_vulnerability", "supported_potential":
			if b.SavedStatus != "completed" || b.SavedFindingStatus != final || b.Blocked && final == "confirmed_vulnerability" {
				return UnsupportedByAssessment
			}
		case "poor_practice":
			if !settled(final) && !b.Practice {
				return NoPracticeBasis
			}
		case "confirmed_data_exposure":
			if !StatusFromAssessment(final, b.SavedStatus, b.SavedFindingStatus, b.Blocked) && !b.Practice {
				return NoExposureBasis
			}
		case "not_applicable":
			if b.SavedFindingStatus != final && !b.RuledOut {
				return NoRuledOutBasis
			}
		}
		if settled("confirmed_vulnerability") && final != b.SavedFindingStatus && final != "confirmed_data_exposure" {
			return ConflictsWithConfirmation
		}
		return Supported
	}
	agent := func(final string, b Basis) bool {
		settled := func(status string) bool {
			return b.SavedStatus == "completed" && b.SavedFindingStatus == status && !b.Blocked
		}
		switch final {
		case "confirmed_vulnerability", "supported_potential":
			if b.SavedStatus != "completed" || b.SavedFindingStatus != final || final == "confirmed_vulnerability" && b.Blocked {
				return false
			}
		case "poor_practice":
			if !settled(final) && !b.Practice {
				return false
			}
		case "confirmed_data_exposure":
			if !StatusFromAssessment(final, b.SavedStatus, b.SavedFindingStatus, b.Blocked) && !b.Practice {
				return false
			}
		case "not_applicable":
			if b.SavedFindingStatus != final && !b.RuledOut {
				return false
			}
		}
		return !settled("confirmed_vulnerability") || final == b.SavedFindingStatus || final == "confirmed_data_exposure"
	}
	finals, bases := basisCases()
	seen := map[Support]bool{}
	for _, final := range finals {
		for _, b := range bases {
			got := FinalSupport(final, b)
			seen[got] = true
			if want := scanner(final, b); got != want {
				t.Errorf("%q %+v: %d, scanner %d", final, b, got, want)
			}
			if want := agent(final, b); (got == Supported) != want {
				t.Errorf("%q %+v: %d, Agent %v", final, b, got, want)
			}
		}
	}
	if len(seen) != 6 || seen[Support(0)] {
		t.Errorf("the cases reach %d of the six answers; the zero value is none of them: %v", len(seen), seen)
	}
}

// TestProtectedClaimHolds holds the rule of a Protected word against the two
// readers' own copies as they stood before 350 C moved them here.
func TestProtectedClaimHolds(t *testing.T) {
	const protected = "protected_for_claim"
	scanner := func(final string, b Basis, supported, wouldPresent, downgraded bool) bool {
		return !(!supported && (final == protected ||
			b.SavedFindingStatus == protected && (final != "needs_evidence" || !downgraded) ||
			wouldPresent && !downgraded))
	}
	agent := func(final string, b Basis, supported, wouldPresent, downgraded bool) bool {
		if final == protected || b.SavedFindingStatus == protected || wouldPresent {
			if !supported && (final == protected || b.SavedFindingStatus == protected && final != "needs_evidence" || !downgraded) {
				return false
			}
		}
		return true
	}
	finals, bases := basisCases()
	held, refused := 0, 0
	for _, final := range finals {
		for _, b := range bases {
			for n := range 8 {
				supported, wouldPresent, downgraded := n&1 != 0, n&2 != 0, n&4 != 0
				got := ProtectedClaimHolds(final, b, ProtectionFacts{Supported: supported, WouldPresent: wouldPresent, Downgraded: downgraded})
				if want := scanner(final, b, supported, wouldPresent, downgraded); got != want {
					t.Errorf("%q %+v supported %v would present %v downgraded %v: %v, scanner %v", final, b, supported, wouldPresent, downgraded, got, want)
				}
				if want := agent(final, b, supported, wouldPresent, downgraded); got != want {
					t.Errorf("%q %+v supported %v would present %v downgraded %v: %v, Agent %v", final, b, supported, wouldPresent, downgraded, got, want)
				}
				if got {
					held++
				} else {
					refused++
				}
			}
		}
	}
	if held == 0 || refused == 0 {
		t.Errorf("held %d, refused %d", held, refused)
	}
}
