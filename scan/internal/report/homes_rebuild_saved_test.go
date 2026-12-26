package report

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// savedEvidence is the evidence a saved record holds, as the page prints
// it.
func savedEvidence(u *analysis.CandidateUse) *rebuiltRecord {
	rec := &rebuiltRecord{inputCount: len(u.Dependencies)}
	text := func(head string, e analysis.Evidence) string { return head + "\x00" + printedText(e) }
	if f := u.InputFacts; f != nil {
		rec.facts, rec.factHead = true, f.Acquisition
		if f.Framework != "" {
			rec.factHead += " / " + f.Framework
		}
		for _, v := range f.Values {
			rec.values = append(rec.values, strings.Join([]string{v.Origin, v.InitialType, v.SinkType, fmt.Sprintf("%s:%d", v.Source.Span.File, v.Source.Span.StartLine)}, "\x00"))
		}
		for _, c := range f.Controls {
			rec.controls = append(rec.controls, text(controlHead(c), c))
		}
		for _, g := range f.Gaps {
			rec.gaps = append(rec.gaps, g.Kind+": "+g.Detail)
		}
	}
	type place struct {
		file       string
		start, end int
		text       string
	}
	at := func(e analysis.Evidence) place {
		return place{e.Span.File, e.Span.StartByte, e.Span.EndByte, printedText(e)}
	}
	shown := map[place]bool{at(u.Sink): true}
	for _, d := range u.Dependencies {
		in := []string{text(spanWords(d.Source.Span), d.Source)}
		shown[at(d.Source)] = true
		for _, t := range d.Transfers {
			in = append(in, text(controlHead(t), t))
			shown[at(t)] = true
		}
		rec.inputs = append(rec.inputs, strings.Join(in, "\x01"))
	}
	if u.InputFacts != nil {
		for _, c := range u.InputFacts.Controls {
			shown[at(c)] = true
		}
	}
	if u.Completeness != nil {
		for _, e := range u.Completeness.Evidence["conditional_value"] {
			rec.cond = append(rec.cond, text(spanWords(e.Span), e))
			shown[at(e)] = true
		}
	}
	// Additional context lists each place once, and no place the record
	// shows otherwise.
	for _, e := range u.Context {
		if !shown[at(e)] {
			shown[at(e)] = true
			rec.ctx = append(rec.ctx, text(spanWords(e.Span), e))
		}
	}
	rec.observed = text("Observed operation · "+spanWords(u.Sink.Span), u.Sink)
	return rec
}

// rebuildDiffs compares every record on a card or settings row of page with
// the saved record of r, and the run manifest the page was rendered with
// (nil for none), and returns the differences, with the number of records
// compared.
func rebuildDiffs(page string, r *analysis.AnalysisReport, run *analysis.RunManifest) (int, []string) {
	h, err := analysis.BuildHomes(r)
	if err != nil {
		return 0, []string{err.Error()}
	}
	got := rebuildFromPage(page)
	saved, err := savedOneValue(r, run)
	if err != nil {
		return 0, []string{err.Error()}
	}
	problemOf := map[int][]int{}
	for p := range h.Problems {
		for _, i := range h.Problems[p].Records {
			problemOf[i] = h.Problems[p].Records
		}
	}
	units := map[string][]int{}
	var diffs []string
	checked := 0
	bag := func(l []string) []string { l = slices.Clone(l); slices.Sort(l); return l }
	for i := range r.Findings {
		f := &r.Findings[i]
		if k := h.Of[i].Kind; k != analysis.HomeCard && k != analysis.HomeSetting {
			continue
		}
		rec := got[f.ID]
		if rec == nil {
			diffs = append(diffs, f.ID+": not on its card or row")
			continue
		}
		checked++
		units[rec.unit] = append(units[rec.unit], i)
		want := savedEvidence(&r.Uses[h.Use[i]])
		for _, c := range []struct {
			name      string
			got, want []string
		}{{"input values", rec.values, want.values}, {"controls", rec.controls, want.controls}, {"gaps", rec.gaps, want.gaps},
			{"inputs", rec.inputs, want.inputs}, {"conditional paths", rec.cond, want.cond}, {"context places", rec.ctx, want.ctx}} {
			if !slices.Equal(bag(c.got), bag(c.want)) {
				diffs = append(diffs, fmt.Sprintf("%s: %s on the page %q, saved %q", f.ID, c.name, bag(c.got), bag(c.want)))
			}
		}
		if rec.facts != want.facts || rec.factHead != want.factHead {
			diffs = append(diffs, fmt.Sprintf("%s: input facts on the page %v %q, saved %v %q", f.ID, rec.facts, rec.factHead, want.facts, want.factHead))
		}
		if rec.inputCount != want.inputCount {
			diffs = append(diffs, fmt.Sprintf("%s: %d inputs on the page, saved %d", f.ID, rec.inputCount, want.inputCount))
		}
		if rec.observed != want.observed {
			diffs = append(diffs, fmt.Sprintf("%s: observed operation on the page %q, saved %q", f.ID, rec.observed, want.observed))
		}
		// Each block that is one value: its own, or the first record's when
		// its "same as" line names it, equals the block of its own data.
		for _, name := range rbOneValueNames {
			if rec.blocks[name] != saved[f.ID][name] {
				diffs = append(diffs, fmt.Sprintf("%s: %s on the page %q, saved %q", f.ID, name, rec.blocks[name], saved[f.ID][name]))
			}
		}
		// The reason and repair it links to are its own.
		if rec.reason == nil {
			diffs = append(diffs, f.ID+": links to no reason")
			continue
		}
		for name, value := range map[string]string{"title": f.Title, "input validation": f.Validation, "protection at this use": f.Protection} {
			if rec.reason[name] != value {
				diffs = append(diffs, fmt.Sprintf("%s: %s on the page %q, saved %q", f.ID, name, rec.reason[name], value))
			}
		}
		if remains := f.Uncertainty; f.Status != "not_applicable" && rec.reason["what remains"] != remains || f.Status == "not_applicable" && rec.reason["what remains"] != "" {
			diffs = append(diffs, fmt.Sprintf("%s: what remains on the page %q, saved %q", f.ID, rec.reason["what remains"], remains))
		}
		if got := rbRepairOnPage(rec.reason["repair"]); got != rbRepair(f) {
			diffs = append(diffs, fmt.Sprintf("%s: repair on the page %q, saved %q", f.ID, got, rbRepair(f)))
		}
		if !foldRepresentative(f) {
			if rec.reason["summary"] != f.Summary {
				diffs = append(diffs, fmt.Sprintf("%s: summary on the page %q, saved %q", f.ID, rec.reason["summary"], f.Summary))
			}
			if rec.savedText != nil {
				diffs = append(diffs, f.ID+": labelled saved text on a record that holds no fold")
			}
		}
	}
	// A saved fold's first record: its reason prints no text of the fold,
	// only the summary of another record that its own begins with and whose
	// other parts are equal, of its group or a member of its fold in the
	// problem, when there is one; its saved text stands on it, labelled,
	// with the note that its counts are not current exactly when they do not
	// hold for the records of its group.
	for _, members := range units {
		for _, i := range members {
			f := &r.Findings[i]
			if !foldRepresentative(f) {
				continue
			}
			rec := got[f.ID]
			if d := foldReasonDiff(r, i, members, problemOf[i], rec.reason["summary"]); d != "" {
				diffs = append(diffs, d)
			}
			switch stale := foldStale(r, h, i, members); {
			case rec.savedText == nil || *rec.savedText != f.Summary:
				diffs = append(diffs, f.ID+": its saved text is not on the record")
			case rec.savedNote != stale:
				diffs = append(diffs, fmt.Sprintf("%s: its saved text says its counts are not current: %v, they hold: %v", f.ID, rec.savedNote, !stale))
			}
		}
	}
	return checked, diffs
}

// foldStale reports a saved fold's first record i whose fold is not the
// other records of its group.
func foldStale(r *analysis.AnalysisReport, h *analysis.Homes, i int, group []int) bool {
	var others []string
	for _, j := range group {
		if j != i {
			others = append(others, r.Uses[h.Use[j]].ID)
		}
	}
	fold := slices.Clone(r.Findings[i].GroupedUseIDs)
	slices.Sort(fold)
	slices.Sort(others)
	return !slices.Equal(fold, others)
}

// foldReasonDiff checks the summary a saved fold's first record i gives as
// its reason: the summary of a record of its group, or else of a member of
// its fold in the problem, that is no fold's first record, that its own
// summary begins with, and whose other reason parts equal its own; "" when
// there is none. It returns the difference, or "".
func foldReasonDiff(r *analysis.AnalysisReport, i int, group, problem []int, got string) string {
	f := &r.Findings[i]
	var bases []string
	for _, j := range append(slices.Clone(group), problem...) {
		o := &r.Findings[j]
		member := slices.Contains(group, j) || slices.Contains(f.GroupedUseIDs, o.UseID)
		if j != i && member && !foldRepresentative(o) && o.Summary != "" && strings.HasPrefix(f.Summary, o.Summary) && reasonKey(f, o.Summary) == reasonKey(o, o.Summary) {
			bases = append(bases, o.Summary)
		}
	}
	if len(bases) == 0 && got != "" || len(bases) > 0 && !slices.Contains(bases, got) {
		return fmt.Sprintf("%s: its reason prints %q, the record's own summary among others is one of %q", f.ID, got, bases)
	}
	return ""
}

// listsReport is homePageReport whose eleven records of notify() line 40,
// one origin group with one reason, have input facts: every record the
// control
// validate(req.body); the first record also requireUser(req), a gap and a
// context place of its own; record 2 also audit(req).
func listsReport() *analysis.AnalysisReport {
	r := homePageReport()
	ev := func(kind, text string, line, start int) analysis.Evidence {
		return analysis.Evidence{Kind: kind, Text: text, SHA256: homeTestDigest, Span: analysis.Span{File: "lib/notify.js", StartLine: line, EndLine: line, StartByte: start, EndByte: start + len(text)}}
	}
	validate, user, audit := ev("validation", "validate(req.body)", 30, 700), ev("authorization_context", "requireUser(req)", 31, 730), ev("logging", "audit(req)", 32, 760)
	for n := range 11 {
		r.Findings[2*n+1].Title = "Log line built from request input"
		u := &r.Uses[2*n+1]
		u.InputFacts = &analysis.InputFacts{Version: 1, Acquisition: "http", Framework: "express", Controls: []analysis.Evidence{validate}}
		u.Context = []analysis.Evidence{ev("function", "function notify(q) {}", 16, 300)}
		switch n {
		case 0:
			u.InputFacts.Controls = append(u.InputFacts.Controls, user)
			u.InputFacts.Gaps = []analysis.Gap{{Kind: "unresolved_call", Detail: "requireUser is not resolved"}}
			u.Context = append(u.Context, ev("function", "function requireUser(req) {}", 50, 1200))
		case 2:
			u.InputFacts.Controls = append(u.InputFacts.Controls, audit)
		}
	}
	return r
}

// blocksReport is homePageReport whose eleven records of notify() line 18,
// one origin group with one reason, have input facts and differ from the
// group's first record in one block each: record 4 in the input facts head
// (koa, not express), record 5 in its model answer, record 6 in its gaps
// and judgment, record 7 in its model-resolved provenance, record 8 in its
// rendering, record 9 in its decision answers, and records 2 and 3 in their
// shared code links (a wrapper of entries r02 and r03). The setting
// csrf_disabled is carried by r00 and by r01, whose record has a gap: a
// settings row of two records. At the entry r05 a saved fold of two records
// names a third record, at another home: its counts do not hold there.
func blocksReport() *analysis.AnalysisReport {
	r := homePageReport()
	confidence := 0.75
	for n := range 11 {
		u, f := &r.Uses[2*n], &r.Findings[2*n]
		f.Title = "Query built from request input"
		u.InputFacts = &analysis.InputFacts{Version: 1, Acquisition: "http", Framework: "express"}
		switch n {
		case 4:
			u.InputFacts.Framework = "koa"
		case 5:
			u.Assessment.Status = "completed"
			u.Assessment.Answers = map[string]string{"exposure": "reachable"}
		case 6:
			u.Gaps = []analysis.Gap{{Kind: "unresolved_call", Detail: "q is built by an unresolved call"}}
			u.Assessment.Reason = "the policy of this record"
		case 7:
			f.ModelResolved = &analysis.ModelResolvedMark{Provider: "gemini", Model: "gemini-decision-1", QuestionVersions: []string{"v1"}, Questions: []string{"exposure"}, CitedIDs: []string{"e1"}}
		case 8:
			u.XSS = &analysis.XSSFacts{Type: "reflected", OutputContext: "html", Protection: "none"}
		case 9:
			u.Assessment.AnswerDetails = map[string]analysis.AnswerDetail{"exposure": {Choice: "reachable", Confidence: &confidence}}
		}
	}
	wrapper := analysis.Evidence{Kind: "wrapper_definition", Text: "function wrap(h) {}", SHA256: homeTestDigest, Span: analysis.Span{File: "lib/wrap.js", StartLine: 1, EndLine: 1, StartByte: 0, EndByte: 19}}
	for _, entry := range []string{"r02", "r03"} {
		r.Registrations = append(r.Registrations, analysis.EntryRegistration{ID: "reg-" + entry, EntryID: entry, DerivedFrom: []analysis.Evidence{wrapper}})
	}
	n := len(r.Uses)
	setting := r.Uses[n-4]
	setting.ID, setting.EntryID, setting.InvocationContextID = fmt.Sprintf("use-%03d", n), "r01", "ctx-r01"
	setting.Gaps = []analysis.Gap{{Kind: "unresolved_value", Detail: "the setting is read from the environment"}}
	finding := r.Findings[n-4]
	finding.ID, finding.UseID, finding.EntryID = "finding-"+setting.ID, setting.ID, "r01"
	r.Uses, r.Findings = append(r.Uses, setting), append(r.Findings, finding)
	for i := range r.Uses {
		if r.Uses[i].Sink.Span.File != "routes/r05.js" {
			continue
		}
		member := r.Uses[i]
		member.ID = fmt.Sprintf("use-%03d", len(r.Uses))
		f := r.Findings[i]
		f.ID, f.UseID, f.GroupedInto, f.Summary = "finding-"+member.ID, member.ID, r.Findings[i].ID, "The second query of this route."
		rep := &r.Findings[i]
		rep.Summary, rep.GroupedUseIDs = "This row stands for 3 records.", []string{member.ID, r.Uses[0].ID}
		r.Uses, r.Findings = append(r.Uses, member), append(r.Findings, f)
		break
	}
	r.SharedCode = analysis.SharedCode(r)
	return r
}

// foldReasonReport is rockReport whose first record of line 40 is a saved
// fold of the ten others: its summary is that of record 9, which gives the
// same reason, followed by the fold's sentence. stale gives records 6 to 10
// another value origin, so the fold spans two origin groups and its counts
// no longer hold; record 9 is then in the other group.
func foldReasonReport(stale bool) *analysis.AnalysisReport {
	r := rockReport()
	first := &r.Findings[1]
	first.Uncertainty = r.Findings[2*9+1].Uncertainty
	first.Summary = r.Findings[2*9+1].Summary + " This row stands for 11 records from 11 entries."
	for n := 1; n < 11; n++ {
		f := &r.Findings[2*n+1]
		f.GroupedInto = first.ID
		first.GroupedUseIDs = append(first.GroupedUseIDs, f.UseID)
		if stale && n > 5 {
			source := analysis.Evidence{Kind: "request_body", Text: "req.body.m", SHA256: homeTestDigest, Span: analysis.Span{File: "routes/m.js", StartLine: 5, EndLine: 5, StartByte: 50, EndByte: 60}}
			r.Uses[2*n+1].Dependencies = []analysis.Dependency{{SinkSlot: "arg0", Source: source}}
		}
	}
	return r
}
