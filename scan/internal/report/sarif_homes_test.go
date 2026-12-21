package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// sarifTestResult is what these tests read of one SARIF result.
type sarifTestResult struct {
	RuleID       string            `json:"ruleId"`
	Kind         string            `json:"kind"`
	Level        string            `json:"level"`
	Fingerprints map[string]string `json:"partialFingerprints"`
	Message      struct {
		Text string `json:"text"`
	} `json:"message"`
	Properties struct {
		UseID     string          `json:"scan.useId"`
		Home      string          `json:"scan.home"`
		CardID    string          `json:"scan.cardId"`
		Owner     string          `json:"scan.ownerEntryId"`
		Direct    string          `json:"scan.directEntryId"`
		Members   []SARIFMember   `json:"scan.members"`
		Previous  json.RawMessage `json:"scan.previousFingerprints"`
		Grouped   json.RawMessage `json:"scan.groupedUseIds"`
		OldKeys   json.RawMessage `json:"scan.previousProblemKeys"`
		EntryKeys map[string]any  `json:"scan.entry"`
	} `json:"properties"`
	CodeFlows []struct {
		Properties map[string]string `json:"properties"`
	} `json:"codeFlows"`
}

func sarifTestResults(t *testing.T, r *analysis.AnalysisReport) ([]sarifTestResult, map[string]json.RawMessage) {
	t.Helper()
	raw, err := json.Marshal(SARIF(r))
	if err != nil {
		t.Fatal(err)
	}
	var log struct {
		Runs []struct {
			Results    []sarifTestResult          `json:"results"`
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(raw, &log); err != nil {
		t.Fatal(err)
	}
	return log.Runs[0].Results, log.Runs[0].Properties
}

func readCardsCapture(t *testing.T) *analysis.AnalysisReport {
	t.Helper()
	raw, err := os.ReadFile("../../cli/testdata/shared-code-capture/rule3/cards/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// checkSARIFCoverage: the finding IDs of all members are the report's
// records, each once; no result is empty; a result whose members are not one
// record of no saved fold says its own member count; no message is a saved
// fold summary; every flow names a member; no result keeps the old fold list
// or any key but its problem key.
func checkSARIFCoverage(t *testing.T, r *analysis.AnalysisReport, results []sarifTestResult) {
	t.Helper()
	var got, want []string
	for _, f := range r.Findings {
		want = append(want, f.ID)
	}
	for _, res := range results {
		if len(res.Properties.Members) == 0 {
			t.Fatalf("result %s has no member", res.Properties.UseID)
		}
		uses := map[string]bool{}
		for _, m := range res.Properties.Members {
			got = append(got, m.FindingID)
			uses[m.UseID] = true
		}
		if res.Properties.Grouped != nil || res.Properties.OldKeys != nil || res.Properties.Previous != nil {
			t.Fatalf("result %s keeps scan.groupedUseIds, scan.previousProblemKeys or scan.previousFingerprints", res.Properties.UseID)
		}
		for name := range res.Fingerprints {
			if name != sarifProblemKey {
				t.Fatalf("result %s has the partial fingerprint %s", res.Properties.UseID, name)
			}
		}
		if strings.Contains(res.Message.Text, "This row stands for") {
			t.Fatalf("a saved fold summary is a message: %s", res.Message.Text)
		}
		if n := len(res.Properties.Members); n > 1 && !strings.Contains(res.Message.Text, fmt.Sprintf(" %d records from ", n)) {
			t.Fatalf("message does not count its %d members: %s", n, res.Message.Text)
		}
		if len(res.Properties.Members) > 1 {
			checkMessageEntries(t, r, res)
		}
		for _, flow := range res.CodeFlows {
			if !uses[flow.Properties["scan.useId"]] {
				t.Fatalf("a flow of result %s names %q, no member", res.Properties.UseID, flow.Properties["scan.useId"])
			}
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("members %d, records %d", len(got), len(want))
	}
}

// checkMessageEntries: for each outcome, the entries a message names and the
// "N more" after them are the distinct entries of the members with that
// outcome, also when two entries have one label.
func checkMessageEntries(t *testing.T, r *analysis.AnalysisReport, res sarifTestResult) {
	t.Helper()
	index := map[string]int{}
	for i, f := range r.Findings {
		index[f.ID] = i
	}
	want := map[string]map[string]bool{}
	for _, m := range res.Properties.Members {
		words := analysis.OutcomeOf(r.Findings[index[m.FindingID]]).Words()
		if want[words] == nil {
			want[words] = map[string]bool{}
		}
		want[words][m.EntryID] = true
	}
	text := strings.TrimSuffix(res.Message.Text[strings.Index(res.Message.Text, " entries: ")+len(" entries: "):], ".")
	for _, part := range strings.Split(text, "; ") {
		words, names, _ := strings.Cut(part, " on ")
		n := len(strings.Split(names, ", "))
		if head, more, ok := strings.Cut(names, " and "); ok && strings.HasSuffix(more, " more") {
			extra, err := strconv.Atoi(strings.TrimSuffix(more, " more"))
			if err != nil {
				t.Fatalf("message %q", res.Message.Text)
			}
			n = len(strings.Split(head, ", ")) + extra
		}
		if n != len(want[words]) {
			t.Fatalf("%s names %d entries, members have %d: %s", words, n, len(want[words]), res.Message.Text)
		}
	}
}

// TestSARIFHomeCoverage gives one result for each problem and reads it
// against the page's homes.
func TestSARIFHomeCoverage(t *testing.T) {
	r := homePageReport()
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	results, _ := sarifTestResults(t, r)
	checkSARIFCoverage(t, r, results)
	if len(results) != len(h.Problems) {
		t.Fatalf("%d results, %d problems", len(results), len(h.Problems))
	}
	homes := map[string]int{}
	for _, res := range results {
		homes[res.Properties.Home]++
		// The query with a Confirmed vulnerability and a Protected caller is one result,
		// failing, and each member keeps its own status and rule.
		if len(res.Properties.Members) == 2 && res.Properties.Members[0].Status != res.Properties.Members[1].Status {
			if res.Kind != "fail" || res.Level != "error" || res.Properties.Home != "shared" || h.CardOf(res.Properties.CardID) == nil ||
				res.Properties.Members[0].RuleID != "scan/sql-input-protection" || res.Properties.Members[1].RuleID != "scan/sql-input-protection" {
				t.Fatalf("mixed result: %+v", res)
			}
			homes["mixed"]++
		}
	}
	settings, shared := 0, 0
	for _, p := range h.Problems {
		switch p.Home.Kind {
		case analysis.HomeSetting:
			settings++
		case analysis.HomeCard:
			shared++
		}
	}
	if homes["settings"] != settings || homes["shared"] != shared || homes["route"] != len(h.Problems)-settings-shared || homes["mixed"] != 1 {
		t.Fatalf("homes %v, settings %d, shared %d", homes, settings, shared)
	}

	// The cards capture: Confirmed vulnerability, Poor practice and Review of three
	// callers at one line are one result of the worst kind; the included
	// page's result names its owner and direct entry as the page does.
	r = readCardsCapture(t)
	if h, err = analysis.BuildHomes(r); err != nil {
		t.Fatal(err)
	}
	results, property := sarifTestResults(t, r)
	checkSARIFCoverage(t, r, results)
	pages := 0
	for _, res := range results {
		statuses := map[string]bool{}
		for _, m := range res.Properties.Members {
			statuses[m.Status] = true
		}
		if len(statuses) == 3 && (res.Kind != "fail" || res.Properties.Members[0].Status == "" || res.Fingerprints[sarifProblemKey] == "") {
			t.Fatalf("mixed line: %+v", res)
		}
		if res.Properties.Direct != "" {
			pages++
			if p := h.Pages[0]; res.Properties.Home != "route" || res.Properties.Owner != p.Owner || res.Properties.Direct != p.Direct {
				t.Fatalf("included page: %+v, page %+v", res.Properties, p)
			}
		}
	}
	if pages != len(h.Pages[0].Problems) {
		t.Fatalf("page results %d", pages)
	}
	if got := strings.Join(strings.Fields(string(property["zazzles_shared_code"])), ""); !strings.Contains(got, `"counts":{"cards":3,"included_pages":1}`) {
		t.Fatalf("run property %s", got)
	}
	checkAssessmentNotes(t, r, results)
}

// sarifAssessmentNotes are the assessment notes of a report's SARIF log and
// its executionSuccessful.
func sarifAssessmentNotes(t *testing.T, r *analysis.AnalysisReport) ([]string, bool) {
	t.Helper()
	raw, err := json.Marshal(SARIF(r))
	if err != nil {
		t.Fatal(err)
	}
	var log struct {
		Runs []struct {
			Invocations []struct {
				Successful    bool `json:"executionSuccessful"`
				Notifications []struct {
					Message struct {
						Text string `json:"text"`
					} `json:"message"`
				} `json:"toolExecutionNotifications"`
			} `json:"invocations"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(raw, &log); err != nil {
		t.Fatal(err)
	}
	var notes []string
	for _, n := range log.Runs[0].Invocations[0].Notifications {
		if strings.Contains(n.Message.Text, ": semantic assessment ") {
			notes = append(notes, n.Message.Text)
		}
	}
	return notes, log.Runs[0].Invocations[0].Successful
}

// checkAssessmentNotes: each member carries the assessment status of its own
// saved use, found by use ID, when that assessment did not complete, and none
// when it did. Each result has one note for each such status, which counts
// the members with it and, for a result of several records, names the
// problem as the message does.
func checkAssessmentNotes(t *testing.T, r *analysis.AnalysisReport, results []sarifTestResult) {
	t.Helper()
	got, _ := sarifAssessmentNotes(t, r)
	statuses := map[string]string{}
	for _, u := range r.Uses {
		statuses[u.ID] = u.Assessment.Status
	}
	var want, gotCounts, named []string
	others := 0
	for _, res := range results {
		counts := map[string]int{}
		for _, m := range res.Properties.Members {
			status := statuses[m.UseID]
			if status == "completed" {
				status = ""
			}
			if m.AssessmentStatus != status {
				t.Fatalf("member %s: assessmentStatus %q, saved use %q", m.UseID, m.AssessmentStatus, statuses[m.UseID])
			}
			if status == "" {
				continue
			}
			counts[status]++
			// A member that is not the worst record: at lib/store.php:9 the
			// worst record of /c.php was assessed and that of /a.php was not.
			if m.UseID != res.Properties.UseID {
				others++
			}
		}
		total := plural(len(res.Properties.Members), "record")
		for status, n := range counts {
			count := fmt.Sprintf("semantic assessment %s on %d of %s", status, n, total)
			want = append(want, count)
			if len(res.Properties.Members) > 1 {
				name, _, _ := strings.Cut(res.Message.Text, fmt.Sprintf(": %s from ", total))
				named = append(named, name+": "+count)
			}
		}
	}
	for _, note := range got {
		gotCounts = append(gotCounts, note[strings.Index(note, "semantic assessment "):])
	}
	slices.Sort(gotCounts)
	slices.Sort(want)
	if !slices.Equal(gotCounts, want) || others == 0 {
		t.Fatalf("assessment notes %q, want %q (%d members of another record)", got, want, others)
	}
	for _, note := range named {
		if !slices.Contains(got, note) {
			t.Fatalf("no note %q in %q", note, got)
		}
	}
}

// TestSARIFAssessmentNotes: two entries with one label whose records were not
// assessed are two members, each with its own assessmentStatus, and one note
// that counts both; a failed member has a note of its own and makes the run
// unsuccessful; a completed member has no field and no note.
func TestSARIFAssessmentNotes(t *testing.T) {
	r := migrationReport(true, [3]string{"u1", "e1", "input"}, [3]string{"u2", "e2", "input"}, [3]string{"u3", "e3", ""}, [3]string{"u4", "e4", ""})
	for i, status := range []string{"not_run", "not_run", "failed", "completed"} {
		r.Uses[i].Assessment.Status = status
	}
	r.Entries[1].HTTP.Path = r.Entries[0].HTTP.Path
	Enrich(r)
	if EntryLabel(r.Entries[0]) != EntryLabel(r.Entries[1]) {
		t.Fatal("entries e1 and e2 must share one label")
	}
	results, _ := sarifTestResults(t, r)
	if len(results) != 1 || len(results[0].Properties.Members) != 4 {
		t.Fatalf("results %+v", results)
	}
	want := map[string]string{"u1": "not_run", "u2": "not_run", "u3": "failed", "u4": ""}
	for _, m := range results[0].Properties.Members {
		if m.AssessmentStatus != want[m.UseID] {
			t.Fatalf("member %s: assessmentStatus %q, want %q", m.UseID, m.AssessmentStatus, want[m.UseID])
		}
	}
	name, _, _ := strings.Cut(results[0].Message.Text, ": 4 records from ")
	notes, successful := sarifAssessmentNotes(t, r)
	wantNotes := []string{name + ": semantic assessment failed on 1 of 4 records", name + ": semantic assessment not_run on 2 of 4 records"}
	if !slices.Equal(notes, wantNotes) || successful || !strings.HasSuffix(name, " at lib/q.php:3") {
		t.Fatalf("notes %q, want %q; executionSuccessful %v", notes, wantNotes, successful)
	}
	checkAssessmentNotes(t, r, results)
}

// TestSARIFEntryShape writes an entry in SARIF with the members and order of
// analysis.EntryPoint today: the bytes are equal and the key set is pinned.
func TestSARIFEntryShape(t *testing.T) {
	r := homePageReport()
	r.Entries[0].Name = "named"
	r.Entries[0].Transports = []analysis.TransportAssociation{{}}
	r.Entries[0].Gaps = []analysis.Gap{{Kind: "unknown"}}
	r.Entries[0].Access = &analysis.EntryAccess{}
	r.Entries[0].StateChanges = []analysis.StateChange{{}}
	r.Entries[0].UnknownMetadata = json.RawMessage(`{"x":1}`)
	for _, e := range r.Entries {
		want, _ := json.Marshal(e)
		got, _ := json.Marshal(sarifEntryOf(e))
		if !bytes.Equal(want, got) {
			t.Fatalf("entry %s: %s, want %s", e.ID, got, want)
		}
	}
	var keys []string
	raw, _ := json.Marshal(sarifEntryOf(r.Entries[0]))
	var m map[string]json.RawMessage
	_ = json.Unmarshal(raw, &m)
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if want := []string{"access", "gaps", "http", "id", "instance_id", "kind", "location", "name", "state_changes", "transports", "unknown_metadata"}; !slices.Equal(keys, want) {
		t.Fatalf("scan.entry keys %v, want %v", keys, want)
	}
}

// migrationReport is a report of SQL records at one line of lib/q.php,
// enriched as a scan writes it; digest makes the line a place that entries
// share.
func migrationReport(digest bool, uses ...[3]string) *analysis.AnalysisReport {
	r := &analysis.AnalysisReport{}
	seen := map[string]bool{}
	for n, u := range uses {
		id, entry, status := u[0], u[1], u[2]
		if !seen[entry] {
			seen[entry] = true
			r.Entries = append(r.Entries, testHTTPEntry(analysis.Route{ID: entry, Method: "GET", PathPattern: "/" + entry, Registration: analysis.Span{File: "routes/" + entry + ".php", StartLine: 1}}))
		}
		sink := analysis.Evidence{Kind: "sql_query_candidate", Text: "query($q)", Span: analysis.Span{File: "lib/q.php", StartLine: 3, EndLine: 3, StartByte: 40, EndByte: 51}}
		if digest {
			sink.SHA256 = strings.Repeat("a", 64)
		}
		use := analysis.CandidateUse{ID: id, EntryID: entry, Kind: "sql_query_candidate", Sink: sink, Gaps: []analysis.Gap{{Kind: "query_text_interpolated"}}}
		if status == "input" {
			use.Dependencies = []analysis.Dependency{{Source: analysis.Evidence{Kind: "input_source", Text: "v", Span: analysis.Span{File: "routes/" + entry + ".php", StartLine: 1 + n}}}}
		}
		r.Uses = append(r.Uses, use)
	}
	Enrich(r)
	return r
}

// TestSARIFProblemMigration: the problem key holds through a new caller, a
// changed status and a new representative, and changes with the file, the
// span, the type or the setting target. No key of an earlier build is
// carried.
func TestSARIFProblemMigration(t *testing.T) {
	keyOf := func(r *analysis.AnalysisReport, file string) string {
		results, _ := sarifTestResults(t, r)
		index := map[string]int{}
		for i, f := range r.Findings {
			index[f.ID] = i
		}
		for _, res := range results {
			for _, m := range res.Properties.Members {
				if r.Uses[index[m.FindingID]].Sink.Span.File == file {
					return res.Fingerprints[sarifProblemKey]
				}
			}
		}
		t.Fatalf("no result at %s", file)
		return ""
	}
	// Records 23 and 24 are the query of lib/q.js, Confirmed vulnerability at r00 and
	// Protected at r01.
	base := keyOf(homePageReport(), "lib/q.js")
	edits := map[string]func(r *analysis.AnalysisReport){
		"a new caller": func(r *analysis.AnalysisReport) {
			u, f := r.Uses[24], r.Findings[24]
			u.ID, u.EntryID, f.ID, f.UseID, f.EntryID = "use-new", "r07", "finding-use-new", "use-new", "r07"
			r.Uses, r.Findings = append(r.Uses, u), append(r.Findings, f)
		},
		"a changed status": func(r *analysis.AnalysisReport) {
			r.Findings[24].Status, r.Findings[24].RecordType = "needs_review", "analysis"
		},
		"a new representative": func(r *analysis.AnalysisReport) {
			r.Findings[23].Status, r.Findings[23].RecordType = "protected_for_claim", "protection"
			r.Findings[24].Status, r.Findings[24].RecordType = "confirmed_vulnerability", "finding"
		},
	}
	for name, edit := range edits {
		r := homePageReport()
		edit(r)
		r.SharedCode = analysis.SharedCode(r)
		if got := keyOf(r, "lib/q.js"); got != base || got == "" {
			t.Errorf("%s changed the problem key", name)
		}
	}
	moves := map[string]func(r *analysis.AnalysisReport){
		"another file": func(r *analysis.AnalysisReport) {
			r.Uses[23].Sink.Span.File, r.Uses[24].Sink.Span.File = "lib/q2.js", "lib/q2.js"
		},
		"another span": func(r *analysis.AnalysisReport) {
			r.Uses[23].Sink.Span.StartByte, r.Uses[24].Sink.Span.StartByte = 11, 11
		},
		"another type": func(r *analysis.AnalysisReport) {
			r.Findings[23].TypeIDs, r.Findings[24].TypeIDs = []string{"nosql-injection"}, []string{"nosql-injection"}
		},
	}
	for name, move := range moves {
		r := homePageReport()
		move(r)
		r.SharedCode = analysis.SharedCode(r)
		file := r.Uses[23].Sink.Span.File
		if got := keyOf(r, file); got == base || got == "" {
			t.Errorf("%s kept the problem key", name)
		}
	}
	// Another setting target: the setting's application changes.
	settingKeys := func(r *analysis.AnalysisReport) []string {
		results, _ := sarifTestResults(t, r)
		var out []string
		for _, res := range results {
			if res.Properties.Home == "settings" {
				out = append(out, res.Fingerprints[sarifProblemKey])
			}
		}
		slices.Sort(out)
		return out
	}
	before := settingKeys(homePageReport())
	r := homePageReport()
	r.Applications = append(r.Applications, analysis.Application{ID: "app2", Root: "other", EntryIDs: []string{"r00", "r01", "r02"}})
	for i := range r.Uses {
		if r.Uses[i].SettingScope != nil {
			r.Uses[i].SettingScope.ApplicationID = "app2"
		}
	}
	r.SharedCode = analysis.SharedCode(r)
	if after := settingKeys(r); len(after) != len(before) || slices.ContainsFunc(after, func(k string) bool { return slices.Contains(before, k) }) {
		t.Errorf("setting keys kept across targets: %v %v", before, after)
	}
	// A record without a range has no problem key.
	r = homePageReport()
	r.Uses[0].Sink.Span = analysis.Span{}
	r.SharedCode = analysis.SharedCode(r)
	results, _ := sarifTestResults(t, r)
	for _, res := range results {
		if res.Properties.UseID == r.Uses[0].ID && res.Fingerprints[sarifProblemKey] != "" {
			t.Error("a record without a range has a problem key")
		}
	}

	// No key of an earlier build: a saved fold of two entries at a shared
	// line, the same fold where the line is no shared place, and two folds
	// of two statuses at one shared line carry the problem key only.
	for name, r := range map[string]*analysis.AnalysisReport{
		"fold at a shared line":      migrationReport(true, [3]string{"a", "e1", "input"}, [3]string{"b", "e2", "input"}),
		"fold at no shared line":     migrationReport(false, [3]string{"a", "e1", "input"}, [3]string{"b", "e2", "input"}),
		"two folds at a shared line": migrationReport(true, [3]string{"a", "e1", "input"}, [3]string{"b", "e2", "input"}, [3]string{"c", "e3", ""}, [3]string{"d", "e4", ""}),
	} {
		results, _ = sarifTestResults(t, r)
		checkSARIFCoverage(t, r, results)
		for _, res := range results {
			if res.Fingerprints[sarifProblemKey] == "" {
				t.Fatalf("%s: a result without its problem key", name)
			}
		}
	}
}

// TestSARIFUnjoinedRecords: a report whose records cannot be joined to their
// uses has no homes, and SARIF writes no result for it: one error
// notification gives the reason, as the page returns it. The readers of a
// saved report refuse such a file before this.
func TestSARIFUnjoinedRecords(t *testing.T) {
	r := homePageReport()
	r.Findings[0].UseID = "no-such-use"
	p, err := PrepareSaved(r)
	if err == nil || p.Homes != nil {
		t.Fatalf("prepared: %v", err)
	}
	raw, err := json.Marshal(SARIFPrepared(p))
	if err != nil {
		t.Fatal(err)
	}
	var log struct {
		Runs []struct {
			Results     []any `json:"results"`
			Invocations []struct {
				Successful    bool `json:"executionSuccessful"`
				Notifications []struct {
					Level   string `json:"level"`
					Message struct {
						Text string `json:"text"`
					} `json:"message"`
				} `json:"toolExecutionNotifications"`
			} `json:"invocations"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(raw, &log); err != nil {
		t.Fatal(err)
	}
	run := log.Runs[0]
	if len(run.Results) != 0 || run.Invocations[0].Successful || len(run.Invocations[0].Notifications) != 1 ||
		run.Invocations[0].Notifications[0].Level != "error" || run.Invocations[0].Notifications[0].Message.Text != p.HomesErr.Error() {
		t.Fatalf("SARIF: %s", raw)
	}
}

// TestSARIFLevels is 350.9. A result has the kind and level of its worst
// member: a confirmed vulnerability and a confirmed data exposure are errors,
// alone and beside every other outcome, in both orders of the records. The
// message names each outcome by its result word, and the members and the
// problem key do not depend on the level.
func TestSARIFLevels(t *testing.T) {
	const sink = "lib/send.js"
	build := func(statuses ...string) *analysis.AnalysisReport {
		r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, PresentationVersion: 7}
		for n, status := range statuses {
			entry := string(rune('a' + n))
			r.Entries = append(r.Entries, testHTTPEntry(analysis.Route{ID: entry, Method: "GET", PathPattern: "/" + entry}))
			u := analysis.CandidateUse{ID: "use-" + entry, EntryID: entry, Kind: "log_sink_candidate", Assessment: analysis.Assessment{Status: "completed"},
				Sink: analysis.Evidence{Kind: "operation", Text: "log(token)", SHA256: homeTestDigest,
					Span: analysis.Span{File: sink, StartLine: 3, EndLine: 3, StartByte: 30, EndByte: 40}}}
			_, kind, _ := scanmeaning.FinalStatus(status)
			r.Uses = append(r.Uses, u)
			r.Findings = append(r.Findings, analysis.Finding{ID: "finding-" + entry, UseID: u.ID, EntryID: entry, Status: status, RecordType: kind,
				TypeIDs: []string{"sensitive-data-logging"}, Title: "Token in a log", AssessmentState: "completed"})
		}
		r.SharedCode = analysis.SharedCode(r)
		return r
	}
	key := ""
	one := func(r *analysis.AnalysisReport) sarifTestResult {
		t.Helper()
		results, _ := sarifTestResults(t, r)
		if len(results) != 1 {
			t.Fatalf("%d results", len(results))
		}
		return results[0]
	}
	levels := map[string]string{"confirmed_vulnerability": "fail error", "confirmed_data_exposure": "fail error", "poor_practice": "fail warning", "needs_review": "review note",
		"needs_evidence": "review note", "supported_potential": "review note", "protected_for_claim": "pass none", "not_applicable": "notApplicable none"}
	for _, status := range scanmeaning.FinalStatuses() {
		res := one(build(status))
		if got := res.Kind + " " + res.Level; got != levels[status] {
			t.Errorf("%s is %s, want %s", status, got, levels[status])
		}
		// One record keeps its raw status in the message: a wire name.
		if !strings.Contains(res.Message.Text, "["+status+"]") {
			t.Errorf("%s: the message reads %q", status, res.Message.Text)
		}
	}
	for _, tc := range []struct {
		statuses      []string
		kind, message string
	}{
		{[]string{"confirmed_vulnerability", "confirmed_data_exposure", "poor_practice"}, "fail error",
			"3 records from 3 entries: Confirmed vulnerability on GET /a; Confirmed data exposure on GET /b; Poor practice on GET /c."},
		{[]string{"poor_practice", "confirmed_data_exposure", "needs_review"}, "fail error",
			"3 records from 3 entries: Confirmed data exposure on GET /b; Poor practice on GET /a; Review on GET /c."},
		{[]string{"protected_for_claim", "not_applicable", "confirmed_data_exposure"}, "fail error",
			"3 records from 3 entries: Confirmed data exposure on GET /c; Protected on GET /a; Not applicable on GET /b."},
		{[]string{"poor_practice", "needs_review"}, "fail warning", "2 records from 2 entries: Poor practice on GET /a; Review on GET /b."},
	} {
		for _, reversed := range []bool{false, true} {
			r := build(tc.statuses...)
			if reversed {
				slices.Reverse(r.Uses)
				slices.Reverse(r.Findings)
				r.SharedCode = analysis.SharedCode(r)
			}
			res := one(r)
			if got := res.Kind + " " + res.Level; got != tc.kind || !strings.HasSuffix(res.Message.Text, tc.message) {
				t.Errorf("%v reversed %v: %s, %q", tc.statuses, reversed, got, res.Message.Text)
			}
			var members []string
			for _, m := range res.Properties.Members {
				members = append(members, m.Status)
			}
			if !slices.Equal(members, tc.statuses) {
				t.Errorf("%v reversed %v: the members are %v", tc.statuses, reversed, members)
			}
			if key == "" {
				key = res.Fingerprints[sarifProblemKey]
			}
			if key == "" || res.Fingerprints[sarifProblemKey] != key {
				t.Errorf("%v reversed %v: the problem key moved", tc.statuses, reversed)
			}
		}
	}
}
