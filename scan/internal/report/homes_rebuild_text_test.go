package report

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The text output, rebuilt record by record: every record
// writes its own values on its own lines, and none is compared with
// another. Only the summary of a reason is written once in a problem and
// named by number.

var (
	txTitle      = regexp.MustCompile(`^([a-z_]+): (.*) \[([a-z_]+)\] id=(\S+)(?: summary=(\d+))?$`)
	txSummary    = regexp.MustCompile(`^summary (\d+):(?: (.*))?$`)
	txGroup      = regexp.MustCompile(`^group \[[a-z_]+\] check=\S* origin=".*" records=(\d+)$`)
	txUse        = regexp.MustCompile(`^entry=(\S*) context=(\S*) (\S*) (.*):(\d+) sources=(\d+) gaps=(\d+) judge=(\S*)$`)
	txAssessment = regexp.MustCompile(`^assessment=(\S*) \((.*)\) blocking=(\d+) linked=(\d+)$`)
	txResolved   = regexp.MustCompile(`^model-resolved=([^/]*)/(.*) versions=(\S*) cited=(.*)$`)
	txCheck      = regexp.MustCompile(`^check=(\S*) finding=(\S*) protection=(\S*) blockers=(\d+)$`)
)

// textRebuilt is what the text gives one record.
type textRebuilt struct {
	recordType, title, status string
	// summary is the numbered summary a record in a problem names, or the
	// summary a record at an entry writes; saved is a saved fold's text,
	// stale its note that the counts are not current.
	summary *string
	saved   *string
	stale   bool
	// values are the record's value lines; group and problem the records
	// of its group and problem part, by finding ID, at an entry none.
	values         []string
	group, problem *[]string
	inProblem      bool
}

// rebuildFromText reads every record of a text report, with the
// differences in its structure: a record written twice, a group whose
// count is not the records under it, a summary named before it is written.
func rebuildFromText(text string) (map[string]*textRebuilt, []string) {
	out := map[string]*textRebuilt{}
	var diffs []string
	lines := strings.Split(text, "\n")
	var problem *[]string
	var group *[]string
	want := 0
	summaries := map[string]string{}
	closeGroup := func() {
		if group != nil && len(*group) != want {
			diffs = append(diffs, fmt.Sprintf("a group of %d records has %d under it: %v", want, len(*group), *group))
		}
		group = nil
	}
	for n := 0; n < len(lines); n++ {
		line := lines[n]
		switch {
		case strings.HasPrefix(line, "problem ") || strings.HasPrefix(line, "setting ") || strings.HasPrefix(line, "settings group ") ||
			strings.HasPrefix(line, "place ") || strings.HasPrefix(line, "caller ") || strings.HasPrefix(line, "entry ") || strings.HasPrefix(line, "check "):
			closeGroup()
			if strings.HasPrefix(line, "problem ") || strings.HasPrefix(line, "setting ") {
				problem, summaries = &[]string{}, map[string]string{}
			} else {
				problem = nil
			}
			continue
		}
		if m := txGroup.FindStringSubmatch(line); m != nil {
			closeGroup()
			group = &[]string{}
			want, _ = strconv.Atoi(m[1])
			continue
		}
		m := txTitle.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		rec := &textRebuilt{recordType: m[1], title: m[2], status: m[3]}
		if out[m[4]] != nil {
			diffs = append(diffs, m[4]+": written twice")
		}
		out[m[4]] = rec
		// The record's lines of text, up to its values.
		var body []string
		for n++; n < len(lines) && !strings.HasPrefix(lines[n], "entry="); n++ {
			body = append(body, lines[n])
		}
		if m[5] != "" {
			if group == nil || problem == nil {
				diffs = append(diffs, m[4]+": a numbered summary outside a group")
				continue
			}
			rec.inProblem = true
			*group, *problem = append(*group, m[4]), append(*problem, m[4])
			rec.group, rec.problem = group, problem
			if len(body) > 0 {
				if s := txSummary.FindStringSubmatch(body[0]); s != nil && s[1] == m[5] {
					text := []string{s[2]}
					for body = body[1:]; len(body) > 0 && !strings.HasPrefix(body[0], savedTextHead); body = body[1:] {
						text = append(text, body[0])
					}
					if _, seen := summaries[m[5]]; seen {
						diffs = append(diffs, fmt.Sprintf("%s: summary %s written again", m[4], m[5]))
					}
					summaries[m[5]] = strings.Join(text, "\n")
				}
			}
			s, ok := summaries[m[5]]
			if !ok {
				diffs = append(diffs, fmt.Sprintf("%s: names summary %s, which its problem does not write before", m[4], m[5]))
			}
			rec.summary = &s
		} else {
			problem = nil
		}
		if len(body) > 0 && strings.HasPrefix(body[0], savedTextHead) {
			rec.stale = body[0] == savedTextHead+": "+savedTextNote
			saved := strings.Join(body[1:], "\n")
			rec.saved = &saved
		} else if !rec.inProblem {
			text := strings.Join(body, "\n")
			rec.summary = &text
		} else if len(body) > 0 {
			diffs = append(diffs, fmt.Sprintf("%s: lines %q that are neither its summary nor its saved text", m[4], body))
		}
		for ; n < len(lines) && lines[n] != "" && (strings.HasPrefix(lines[n], "entry=") || strings.HasPrefix(lines[n], "assessment=") ||
			strings.HasPrefix(lines[n], "sensitive-field-entries=") || strings.HasPrefix(lines[n], "model-resolved=") || strings.HasPrefix(lines[n], "check=")); n++ {
			rec.values = append(rec.values, lines[n])
		}
		n--
	}
	closeGroup()
	return out, diffs
}

// textValueDiffs compares the value lines of a record with the saved record.
func textValueDiffs(f *analysis.Finding, u *analysis.CandidateUse, values []string) []string {
	var diffs []string
	got := map[string][]string{}
	for _, v := range values {
		for name, re := range map[string]*regexp.Regexp{"use": txUse, "assessment": txAssessment, "resolved": txResolved, "check": txCheck} {
			if m := re.FindStringSubmatch(v); m != nil {
				got[name] = m[1:]
			}
		}
		if s, ok := strings.CutPrefix(v, "sensitive-field-entries="); ok {
			got["sensitive"] = strings.Split(s, ",")
		}
	}
	want := map[string][]string{
		"use": {u.EntryID, u.InvocationContextID, u.Kind, u.Sink.Span.File, strconv.Itoa(u.Sink.Span.StartLine), strconv.Itoa(len(u.Dependencies)),
			strconv.Itoa(len(u.Gaps)), u.Assessment.Status},
		"assessment": {f.AssessmentState, assessmentLabel(f.AssessmentState), strconv.Itoa(len(f.BlockingEvidence)), strconv.Itoa(len(f.LinkedUseIDs))},
	}
	if len(u.SensitiveFieldEntries) > 0 {
		want["sensitive"] = u.SensitiveFieldEntries
	}
	if m := f.ModelResolved; m != nil {
		want["resolved"] = []string{m.Provider, m.Model, strings.Join(m.QuestionVersions, ","), strings.Join(m.CitedIDs, "; ")}
	}
	if c := u.Check; c != nil {
		want["check"] = []string{c.ID, u.Assessment.FindingStatus, u.Assessment.Protection, strconv.Itoa(len(u.Assessment.BlockingGaps))}
	}
	for _, name := range []string{"use", "assessment", "sensitive", "resolved", "check"} {
		if !slices.Equal(got[name], want[name]) {
			diffs = append(diffs, fmt.Sprintf("%s: %s in the text %q, saved %q", f.ID, name, got[name], want[name]))
		}
	}
	if len(values) != len(got) {
		diffs = append(diffs, fmt.Sprintf("%s: value lines %q", f.ID, values))
	}
	return diffs
}

// textRebuildDiffs compares every record of a text report with the saved
// record of r, whose records are final, and returns the differences with
// the number of records compared.
func textRebuildDiffs(text string, r *analysis.AnalysisReport) (int, []string) {
	h, err := analysis.BuildHomes(r)
	if err != nil {
		return 0, []string{err.Error()}
	}
	got, diffs := rebuildFromText(text)
	index := map[string]int{}
	for i := range r.Findings {
		index[r.Findings[i].ID] = i
	}
	indices := func(ids []string) []int {
		var out []int
		for _, id := range ids {
			out = append(out, index[id])
		}
		return out
	}
	for id := range got {
		if _, ok := index[id]; !ok {
			diffs = append(diffs, id+": in the text, not saved")
		}
	}
	for i := range r.Findings {
		f, u := &r.Findings[i], &r.Uses[h.Use[i]]
		rec := got[f.ID]
		if rec == nil {
			diffs = append(diffs, f.ID+": not in the text")
			continue
		}
		if rec.recordType != f.RecordType || rec.title != f.Title || rec.status != f.Status {
			diffs = append(diffs, fmt.Sprintf("%s: %s %q [%s] in the text, saved %s %q [%s]", f.ID, rec.recordType, rec.title, rec.status, f.RecordType, f.Title, f.Status))
		}
		diffs = append(diffs, textValueDiffs(f, u, rec.values)...)
		if k := h.Of[i].Kind; rec.inProblem != (k == analysis.HomeCard || k == analysis.HomeSetting) {
			diffs = append(diffs, fmt.Sprintf("%s: in a problem %v, home %s", f.ID, rec.inProblem, k))
		}
		summary := ""
		if rec.summary != nil {
			summary = *rec.summary
		}
		if !foldRepresentative(f) {
			if summary != f.Summary || rec.saved != nil {
				diffs = append(diffs, fmt.Sprintf("%s: summary in the text %q (saved text %v), saved %q", f.ID, summary, rec.saved != nil, f.Summary))
			}
			continue
		}
		// A saved fold's first record: in a problem its numbered summary is
		// its reason's, and its saved text stands on it, labelled; at an
		// entry it writes its saved text as its summary, labelled when its
		// members there are not its fold.
		var group []int
		if rec.inProblem {
			group = indices(*rec.group)
		} else {
			group = []int{i}
			for j := range r.Findings {
				if r.Findings[j].GroupedInto == f.ID && h.Of[j] == h.Of[i] {
					group = append(group, j)
				}
			}
		}
		stale := foldStale(r, h, i, group)
		if !rec.inProblem && rec.saved != nil {
			summary = *rec.saved
		}
		switch {
		case rec.inProblem && (rec.saved == nil || *rec.saved != f.Summary):
			diffs = append(diffs, f.ID+": its saved text is not on the record")
		case !rec.inProblem && (summary != f.Summary || (rec.saved != nil) != stale):
			diffs = append(diffs, fmt.Sprintf("%s: at its entry it writes %q (labelled %v), saved %q", f.ID, summary, rec.saved != nil, f.Summary))
		case rec.stale != stale:
			diffs = append(diffs, fmt.Sprintf("%s: its saved text says its counts are not current: %v, they hold: %v", f.ID, rec.stale, !stale))
		}
		if rec.inProblem {
			if d := foldReasonDiff(r, i, group, indices(*rec.problem), summary); d != "" {
				diffs = append(diffs, d)
			}
		}
	}
	return len(r.Findings), diffs
}

// TestTextRebuiltRecords: every record of the text output,
// rebuilt from the text alone, equals its saved record, on the fixtures of
// the page's rebuild, written as saved and, through Text, as a fresh scan.
// No group writes "with" another record.
func TestTextRebuiltRecords(t *testing.T) {
	for name, r := range map[string]*analysis.AnalysisReport{"origin": originReport(), "reasons": rockReport(), "lists": listsReport(),
		"fold": foldReasonReport(false), "stale fold": foldReasonReport(true), "blocks": blocksReport()} {
		t.Run(name, func(t *testing.T) {
			for _, fresh := range []bool{false, true} {
				var b strings.Builder
				if fresh {
					Text(&b, r)
				} else {
					textSaved(&b, r)
				}
				checked, diffs := textRebuildDiffs(b.String(), r)
				if checked == 0 || strings.Contains(b.String(), " with=") || strings.Contains(b.String(), "\ngrouped ") {
					t.Errorf("fresh %v: %d records; a record written with another", fresh, checked)
				}
				for _, d := range diffs {
					t.Errorf("fresh %v: %s", fresh, d)
				}
			}
		})
	}
	// The stale fold's first record writes its saved text, labelled as not
	// current, and its reason's summary, record 9's, once in the problem.
	r := foldReasonReport(true)
	var b strings.Builder
	textSaved(&b, r)
	text := b.String()
	if !strings.Contains(text, "id="+r.Findings[1].ID+" summary=") || strings.Count(text, r.Findings[2*9+1].Summary+"\n") != 1 ||
		!strings.Contains(text, savedTextHead+": "+savedTextNote+"\n"+r.Findings[1].Summary+"\n") {
		t.Errorf("the stale fold's first record is not written with its own text:\n%s", text)
	}
}

// textSaved writes the text of a report read as saved, without Enrich.
func textSaved(w *strings.Builder, r *analysis.AnalysisReport) {
	p, _ := PrepareSaved(r)
	TextPrepared(w, p)
}
