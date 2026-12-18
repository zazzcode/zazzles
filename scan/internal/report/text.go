package report

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Text renders entry coverage and the same contextual finding statuses as
// other exports. Its parts and counts are those of the HTML page: the
// settings, the shared code cards, then each entry with its own problems and
// the problems it reaches that are shown elsewhere.
func Text(w io.Writer, r *analysis.AnalysisReport) {
	Enrich(r)
	fmt.Fprintf(w, "entries: %d result records: %d\n", len(r.Entries), len(r.Uses))
	for _, line := range sensitiveFieldLines(r.SensitiveFields) {
		fmt.Fprintf(w, "sensitive fields: %s\n", line)
	}
	h, err := analysis.BuildHomes(r)
	if err != nil {
		fmt.Fprintf(w, "homes: %v\n", err)
		return
	}
	words := newHomeWords(r, h)
	t := h.Totals
	fmt.Fprintf(w, "problems to check: %d (settings %d, shared code %d at %s, single entries %d) records %d\n",
		t.Settings.Active()+t.Shared.Active()+t.Entries.Active(), t.Settings.Active(), t.Shared.Active(), plural(t.Places, "place"), t.Entries.Active(), t.Records)
	if p := h.Start(); p >= 0 {
		fmt.Fprintf(w, "start here: %s\n", words.startWords(&h.Problems[p]))
	}
	tw := &textWriter{w: w, r: r, h: h, words: words}
	tw.settings()
	tw.shared()
	entries := append([]analysis.EntryPoint(nil), r.Entries...)
	sort.Slice(entries, func(i, j int) bool {
		a, b := EntryLabel(entries[i]), EntryLabel(entries[j])
		if a != b {
			return a < b
		}
		return entries[i].ID < entries[j].ID
	})
	seen := map[string]bool{}
	for _, e := range entries {
		seen[e.ID] = true
		v := entryDetails(r, e)
		fmt.Fprintf(w, "entry %s %s [%s] %s:%d\n", e.ID, v.Label, e.Kind, e.Location.Span.File, e.Location.Span.StartLine)
		tw.entryHomes(e.ID)
		for _, d := range v.Details {
			fmt.Fprintf(w, "  %s: %s\n", d.Label, d.Value)
		}
		for _, g := range r.EntryGaps(e.ID) {
			fmt.Fprintf(w, "  gap %s: %s\n", g.Kind, g.Detail)
		}
	}
	// Records at one entry or page. A saved fold groups records only within
	// one home: a member whose representative is shown elsewhere is written.
	first := make(map[string]int, len(r.Findings))
	for i, f := range r.Findings {
		if _, ok := first[f.ID]; !ok {
			first[f.ID] = i
		}
	}
	members := map[int][]int{}
	for i, f := range r.Findings {
		if o, ok := first[f.GroupedInto]; f.GroupedInto != "" && ok && h.Of[o] == h.Of[i] {
			members[o] = append(members[o], i)
		}
	}
	for i, f := range r.Findings {
		u := r.Uses[h.Use[i]]
		if !seen[u.EntryID] {
			fmt.Fprintf(w, "entry %s: unresolved entry association\n", u.EntryID)
			tw.entryHomes(u.EntryID)
			seen[u.EntryID] = true
		}
		if home := h.Of[i]; home.Kind != analysis.HomeEntry && home.Kind != analysis.HomePage {
			continue
		}
		if o, ok := first[f.GroupedInto]; f.GroupedInto != "" && ok && h.Of[o] == h.Of[i] {
			continue
		}
		tw.record(i, savedText(r, h, i, append([]int{i}, members[i]...)))
	}
	for _, m := range r.CheckMatches {
		fmt.Fprintf(w, "check %s entry=%s context=%s uses=%d\n", m.CheckID, m.EntryID, m.InvocationContextID, m.UseCount)
	}
	for _, p := range r.Practice {
		at := ""
		if len(p.Evidence) > 0 {
			at = fmt.Sprintf("%s:%d", p.Evidence[0].Span.File, p.Evidence[0].Span.StartLine)
		}
		fmt.Fprintf(w, "practice %s [%s] %s %s: %s\n", p.Check, p.Status, at, p.Title, p.Detail)
	}
	for _, g := range r.Gaps {
		fmt.Fprintf(w, "gap %s %s:%d %s\n", g.Kind, g.At.File, g.At.StartLine, g.Detail)
	}
}

// textWriter writes the parts of the text report from the home index.
type textWriter struct {
	w     io.Writer
	r     *analysis.AnalysisReport
	h     *analysis.Homes
	words *homeWords
}

func (t *textWriter) printf(format string, args ...any) { fmt.Fprintf(t.w, format, args...) }

// groups writes the evidence groups of a problem: for each its line with
// result, check, value origin and records, the full lines of its first
// record and one line for each other record. Each record keeps its own
// summary: a later record writes it when the problem has not shown that
// text yet. A saved fold's summary, as in HTML, is written while its
// counts hold for the records of its group, and not at all otherwise.
func (t *textWriter) groups(p *analysis.Problem) {
	shown := map[string]bool{}
	for _, g := range p.Groups {
		rep := g.Records[0]
		u := t.r.Uses[t.h.Use[rep]]
		t.printf("group [%s] check=%s origin=%q records=%d\n", g.Status, g.Check, originWords(&u), len(g.Records))
		f := t.r.Findings[rep]
		if savedText(t.r, t.h, rep, g.Records) {
			f.Summary = ""
		}
		textRecord(t.w, u, f, false)
		t.note(rep)
		shown[f.Summary] = true
		for _, i := range g.Records[1:] {
			f, u := t.r.Findings[i], t.r.Uses[t.h.Use[i]]
			t.printf("grouped %s [%s] check=%s entry=%s finding=%s with=%s\n", f.Title, f.Status, g.Check, u.EntryID, f.ID, t.r.Findings[rep].ID)
			if f.Summary != "" && !shown[f.Summary] && !savedText(t.r, t.h, i, g.Records) {
				t.printf("summary: %s\n", f.Summary)
			}
			shown[f.Summary] = true
			t.note(i)
		}
	}
}

// record writes the lines of one record, its saved summary labelled as the
// HTML labels it when it was written for another group, and its note.
func (t *textWriter) record(i int, saved bool) {
	textRecord(t.w, t.r.Uses[t.h.Use[i]], t.r.Findings[i], saved)
	t.note(i)
}

// note writes the line of a record that the home index keeps at its entry
// for a reason.
func (t *textWriter) note(i int) {
	if words := homeNoteWords(t.h.NoteOf(i)); words != "" {
		t.printf("note: %s\n", words)
	}
}

// settings writes the settings part: its groups in the setting order of
// repair_rank, each row one setting problem.
func (t *textWriter) settings() {
	scoped := sharedEntryScoped(t.r)
	if len(t.h.Settings) == 0 {
		if scoped {
			t.printf("settings: 0\nNo settings recorded in this selection.\n")
		}
		return
	}
	homes := analysis.PartitionSettings(t.r)
	apps, roots := map[string]analysis.Application{}, map[string]string{}
	for _, a := range t.r.Applications {
		apps[a.ID], roots[a.ID] = a, a.Root
	}
	var app, scope, unknown int
	for _, g := range t.h.Settings {
		for _, p := range g.Problems {
			switch homes[t.r.Uses[t.h.Use[t.h.Problems[p].Records[0]]].ID].Kind {
			case analysis.SettingApplication:
				app++
			case analysis.SettingGroup:
				scope++
			default:
				unknown++
			}
		}
	}
	t.printf("settings: %d (application %d, for a scope %d, scope not recorded %d)\n", app+scope+unknown, app, scope, unknown)
	if scoped {
		t.printf("This run analyzed only selected entries; settings recorded on other entries are not shown.\n")
	}
	for gi := range t.h.Settings {
		g := &t.h.Settings[gi]
		members := "not recorded"
		if g.MembersKnown {
			members = applicationMembers(len(g.Members), scoped, "")
		}
		t.printf("settings group %s members=%q problems=%d findings=%d review=%d protected=%d\n", t.words.settingGroupWords(g), members, len(g.Problems),
			g.Counts.Findings, g.Counts.Review, g.Counts.Protected)
		for _, p := range g.Problems {
			pr := &t.h.Problems[p]
			first := t.r.Uses[t.h.Use[pr.Records[0]]]
			home := homes[first.ID]
			part := map[string]string{analysis.SettingApplication: "application", analysis.SettingGroup: "scope"}[home.Kind]
			if part == "" {
				part = "not recorded"
			}
			where := ""
			switch {
			case home.Kind == analysis.SettingApplication && roots[home.ApplicationID] != "":
				where = " application=" + roots[home.ApplicationID]
			case home.Kind == analysis.SettingApplication:
				where = " application=not identified"
			case len(home.EntryIDs) > 0:
				where = " entries=" + strings.Join(home.EntryIDs, ",")
			}
			var carriers []string
			for _, i := range pr.Records {
				if id := t.r.Uses[t.h.Use[i]].EntryID; !slices.Contains(carriers, id) {
					carriers = append(carriers, id)
				}
			}
			t.printf("setting %s %s %s:%d scope=%q%s behind=%q carriers=%s worst=%q problem=%s\n", part, strings.Join(t.words.problemChecks(pr), ","), first.Sink.Span.File, first.Sink.Span.StartLine,
				home.Qualifier, where, settingBehind(home, apps, scoped), strings.Join(carriers, ","), pr.Worst.Words(), pr.Key)
			t.groups(pr)
		}
	}
}

// shared writes the shared code part: each card in repair order with its
// problems, their records and the list of its callers.
func (t *textWriter) shared() {
	h, w := t.h, t.words
	s := h.Totals.Shared
	t.printf("shared code: %s on %s (findings %d, review %d, protected %d)\n", plural(h.Totals.Places, "place"), plural(h.Totals.Cards, "card"), s.Findings, s.Review, s.Protected)
	if !h.Functions && len(h.Cards) > 0 {
		t.printf("This report does not record the function around each line: each shared line is its own card.\n")
	}
	if sharedEntryScoped(t.r) {
		t.printf("This run analyzed only selected entries; callers outside them are not shown.\n")
	}
	for ci := range h.Cards {
		c := &h.Cards[ci]
		file, lines := cardLines(c)
		open := ""
		if o := cardOpen(c); o != "" {
			open = fmt.Sprintf(" open=%q", o)
		}
		t.printf("place %s %q card=%s %s:%s findings=%d review=%d protected=%d behind=%q%s\n", cardKind(c), w.cardPlace(c), c.ID, file, lines,
			c.Counts.Findings, c.Counts.Review, c.Counts.Protected, w.entriesWords(c.Entries), open)
		for _, p := range c.Problems {
			pr := &h.Problems[p]
			var ids []string
			for _, caller := range pr.Callers {
				ids = append(ids, caller.EntryID)
			}
			chips, _ := w.problemChips(pr)
			var parts []string
			for _, chip := range chips {
				parts = append(parts, chip.Outcome.Words()+" · "+w.entriesWords(chip.Entries))
			}
			t.printf("problem %s %s type=%s worst=%q affects=%q outcomes=%q\n", pr.Key, problemLine(pr), pr.Type, pr.Worst.Words(), w.entriesWords(ids), strings.Join(parts, "; "))
			t.groups(pr)
		}
		for _, id := range c.Entries {
			var results []string
			for _, p := range c.Problems {
				pr := &h.Problems[p]
				if caller, ok := pr.CallerOf(id); ok {
					results = append(results, problemLine(pr)+" "+typeLabel(pr.Type)+": "+caller.Worst.Words())
				}
			}
			t.printf("caller %s %q %s\n", id, w.label(id), strings.Join(results, "; "))
		}
	}
}

// entryHomes writes an entry's own counts and its links to problems shown
// elsewhere.
func (t *textWriter) entryHomes(id string) {
	e := t.h.Entries[id]
	if e == nil {
		return
	}
	t.printf("  own: findings=%d review=%d protected=%d not-applicable=%d\n", e.Counts.Findings, e.Counts.Review, e.Counts.Protected, e.Counts.NotApplicable)
	t.printf("  elsewhere: %d\n", e.ElsewhereCount)
	for _, l := range e.Elsewhere {
		var items []string
		for _, p := range l.Problems {
			pr := &t.h.Problems[p]
			items = append(items, t.words.problemWords(pr)+": "+elsewhereResult(pr, id).Words()+" here")
		}
		t.printf("  elsewhere %s %s: %s\n", l.Home.Kind, t.words.elsewhereHead(l), strings.Join(items, " · "))
	}
}

// textRecord writes the lines of one displayed record; saved labels a
// summary written for another group, before it.
func textRecord(w io.Writer, u analysis.CandidateUse, f analysis.Finding, saved bool) {
	label := ""
	if saved {
		label = savedTextHead + ": " + savedTextNote + "\n"
	}
	fmt.Fprintf(w, "%s: %s [%s]\n%s%s\nentry=%s context=%s %s %s:%d sources=%d gaps=%d judge=%s\n", f.RecordType, f.Title, f.Status, label, f.Summary, u.EntryID, u.InvocationContextID, u.Kind, u.Sink.Span.File, u.Sink.Span.StartLine, len(u.Dependencies), len(u.Gaps), u.Assessment.Status)
	fmt.Fprintf(w, "assessment=%s (%s) blocking=%d linked=%d\n", f.AssessmentState, assessmentLabel(f.AssessmentState), len(f.BlockingEvidence), len(f.LinkedUseIDs))
	if len(u.SensitiveFieldEntries) > 0 {
		fmt.Fprintf(w, "sensitive-field-entries=%s\n", strings.Join(u.SensitiveFieldEntries, ","))
	}
	if m := f.ModelResolved; m != nil {
		fmt.Fprintf(w, "model-resolved=%s/%s versions=%s cited=%s\n", m.Provider, m.Model, strings.Join(m.QuestionVersions, ","), strings.Join(m.CitedIDs, "; "))
	}
	if u.Check != nil {
		fmt.Fprintf(w, "check=%s finding=%s protection=%s blockers=%d\n", u.Check.ID, u.Assessment.FindingStatus, u.Assessment.Protection, len(u.Assessment.BlockingGaps))
	}
}
