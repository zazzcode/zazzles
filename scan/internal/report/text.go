package report

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Text renders entry coverage and the same contextual finding statuses as
// other exports. Its parts and counts are those of the HTML page: the
// settings, the shared code cards, then each entry with its own problems and
// the problems it reaches that are shown elsewhere.
// Text prepares the report as a report of this run, in place; a scan that
// has prepared its report passes it to TextPrepared.
func Text(w io.Writer, r *analysis.AnalysisReport) {
	TextPrepared(w, PrepareFresh(r))
}

// TextPrepared writes the text report of a prepared report.
func TextPrepared(w io.Writer, p *Prepared) {
	r := p.Report
	fmt.Fprintf(w, "entries: %d result records: %d\n", len(r.Entries), len(r.Uses))
	for _, line := range sensitiveFieldLines(r.SensitiveFields) {
		fmt.Fprintf(w, "sensitive fields: %s\n", line)
	}
	h, err := p.Homes, p.HomesErr
	if err != nil {
		fmt.Fprintf(w, "homes: %v\n", err)
		return
	}
	words := newHomeWords(r, h)
	t := h.Totals
	fmt.Fprintf(w, "problems to check: %d (settings %d, shared code %d at %s, single entries %d) records %d\n",
		t.Settings.Active()+t.Shared.Active()+t.Entries.Active(), t.Settings.Active(), t.Shared.Active(), plural(t.Places, "place"), t.Entries.Active(), t.Records)
	all := t.Settings.Plus(t.Shared).Plus(t.Entries)
	fmt.Fprintf(w, "repair problems: %d (%s)\n", all.Vulnerable+all.Exposed+all.PoorPractice, repairCounts(all))
	if it := h.First(); it != nil {
		fmt.Fprintf(w, "start here: %s\n", words.startWords(it))
	}
	tw := &textWriter{w: w, r: r, h: h, words: words, reg: newRegistered(words)}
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
	// Records at one entry or page, each with its own lines: a saved fold's
	// members too. Its first record's saved summary is labelled when it was
	// written for other records than its members at the same home.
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
	for i := range r.Findings {
		u := r.Uses[h.Use[i]]
		if !seen[u.EntryID] {
			fmt.Fprintf(w, "entry %s: unresolved entry association\n", u.EntryID)
			tw.entryHomes(u.EntryID)
			seen[u.EntryID] = true
		}
		if home := h.Of[i]; home.Kind != analysis.HomeEntry && home.Kind != analysis.HomePage {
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
	reg   *registered
}

func (t *textWriter) printf(format string, args ...any) { fmt.Fprintf(t.w, format, args...) }

// groups writes the evidence groups of a problem: for each its line with
// result, check, value origin and records, then every record of the group
// with its own lines (textRecord). No record stands for another, and no
// record is compared with another. Only the summary of a reason is written
// once in the problem: the first record that gives it writes "summary <n>:
// <text>", and each record names it on its title line. It is the summary of
// the record's own reason (recordReason), so a saved fold's sentence is
// never one: a saved fold's first record writes its saved text on its own
// record, labelled as in HTML, with the note that its counts are not
// current when they do not hold for the records of its group.
func (t *textWriter) groups(p *analysis.Problem) {
	summaries := map[string]int{}
	for _, g := range p.Groups {
		u := t.r.Uses[t.h.Use[g.Records[0]]]
		t.printf("group [%s] check=%s origin=%q records=%d\n", g.Status, g.Check, originWords(&u), len(g.Records))
		for _, i := range g.Records {
			f := t.r.Findings[i]
			_, summary, own := recordReason(t.r, i, g.Records, p.Records)
			n, given := summaries[summary]
			if !given {
				n = len(summaries) + 1
				summaries[summary] = n
			}
			var text strings.Builder
			if !given {
				fmt.Fprintf(&text, "summary %d:%s\n", n, prefixed(" ", summary))
			}
			if own {
				text.WriteString(savedLines(f.Summary, savedText(t.r, t.h, i, g.Records), true))
			}
			textRecord(t.w, t.r.Uses[t.h.Use[i]], f, fmt.Sprintf(" summary=%d", n), text.String())
			t.note(i)
		}
	}
}

// prefixed is s with p before it, or "" for an empty s.
func prefixed(p, s string) string {
	if s == "" {
		return ""
	}
	return p + s
}

// savedLines are the lines of a record's summary. A saved fold's summary
// written for other records (stale) is labelled with the note that its
// counts are not current, as HTML labels it; head labels it as saved text
// without that note.
func savedLines(summary string, stale, head bool) string {
	switch {
	case stale:
		return savedTextHead + ": " + savedTextNote + "\n" + summary + "\n"
	case head:
		return savedTextHead + "\n" + summary + "\n"
	}
	return summary + "\n"
}

// record writes the lines of one record at an entry or page, its saved
// summary labelled as the HTML labels it when it was written for other
// records, and its note.
func (t *textWriter) record(i int, saved bool) {
	textRecord(t.w, t.r.Uses[t.h.Use[i]], t.r.Findings[i], "", savedLines(t.r.Findings[i].Summary, saved, false))
	t.note(i)
}

// note writes the line of a record that the home index keeps at its entry
// for a reason, and what is known of the registered function that holds its
// operation.
func (t *textWriter) note(i int) {
	if words := homeNoteWords(t.h.NoteOf(i)); words != "" {
		t.printf("note: %s\n", words)
	}
	if home := t.h.Of[i].Kind; home == analysis.HomeEntry || home == analysis.HomePage {
		if words := t.reg.atEntry(i); words != nil {
			t.printf("registered: %s\n", words)
		}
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
		t.printf("settings group %s members=%q problems=%d %s review=%d protected=%d%s\n", t.words.settingGroupWords(g), members, len(g.Problems),
			repairCounts(g.Counts), g.Counts.Review, g.Counts.Protected, rankWords(t.h.RankOf(scanmeaning.HomeSetting, g.Key)))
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
	t.printf("shared code: %s on %s (%s review=%d protected=%d)\n", plural(h.Totals.Places, "place"), plural(h.Totals.Cards, "card"), repairCounts(s), s.Review, s.Protected)
	if !h.Functions && len(h.Cards) > 0 {
		t.printf("This report does not record the function around each line: each shared line is its own card.\n")
	}
	if sharedEntryScoped(t.r) {
		t.printf("This run analyzed only selected entries; callers outside them are not shown.\n")
	}
	for ci := range h.Cards {
		c := &h.Cards[ci]
		defs := t.reg.ofCard(c)
		file, lines := cardLines(c)
		open := ""
		if o := cardOpen(c); o != "" {
			open = fmt.Sprintf(" open=%q", o)
		}
		t.printf("place %s %q card=%s %s:%s %s review=%d protected=%d behind=%q%s%s\n", cardKind(c, len(defs) > 0), w.cardPlace(c), c.ID, file, lines,
			repairCounts(c.Counts), c.Counts.Review, c.Counts.Protected, w.entriesWords(c.Entries), open, rankWords(h.RankOf(scanmeaning.HomeCard, c.ID)))
		for _, d := range defs {
			t.printf("registered: %s\n", joinFacts(t.reg.facts(d, false)))
			for _, n := range t.reg.similar(d, c.Entries) {
				t.printf("similar: %s: %s\n", n.words(t.reg), t.labels(n.entries))
			}
		}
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
	t.registered()
}

// labels names entries on one line: ten, and how many more there are.
func (t *textWriter) labels(ids []string) string {
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = t.words.label(id)
	}
	return listWords(names, registeredEntryLimit)
}

// registered writes the registered functions: each object with what its
// lines hand to it, and the sentences about the whole scan.
func (t *textWriter) registered() {
	rosters := t.reg.rosters()
	if len(rosters) > 0 {
		t.printf("registered functions: %d\n", len(t.reg.v.Definitions))
	}
	for _, r := range rosters {
		name := factLine{r.Object}.String()
		if r.Object.Text == "" {
			name = "handed over without an object"
		}
		t.printf("object %s · %s\n", name, r.Head)
		for _, n := range r.Notes {
			t.printf("  %s\n", n)
		}
		if len(r.Entries) > 0 {
			t.printf("  entries: %s\n", t.labels(r.Entries))
		}
		lines := func(head string, all []rosterLine) {
			if len(all) > 0 && head != "" {
				t.printf("  %s\n", head)
			}
			for _, l := range all {
				t.printf("  - %s\n", l.Line)
			}
		}
		lines("", r.Tied)
		lines(r.UntiedWords, r.Untied)
		lines(fmt.Sprintf("Not run for requests (model answer): %d", len(r.NotRequests)), r.NotRequests)
		if r.PackageWords != nil {
			t.printf("  %s. %s\n", r.PackageWords, r.PackageAt)
		}
	}
	for _, l := range t.reg.scanWords() {
		t.printf("%s\n", l)
	}
}

// entryHomes writes an entry's own counts and its links to problems shown
// elsewhere.
func (t *textWriter) entryHomes(id string) {
	e := t.h.Entries[id]
	if e == nil {
		return
	}
	t.printf("  own: %s review=%d protected=%d not-applicable=%d%s\n", repairCounts(e.Counts), e.Counts.Review, e.Counts.Protected, e.Counts.NotApplicable,
		rankWords(t.h.RankOf(scanmeaning.HomeRoute, id)))
	named, counts := t.reg.routeFacts(id)
	for _, l := range append(named, counts...) {
		t.printf("  %s\n", l)
	}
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

// rankWords are the repair rank and impact of an item in text: " rank=1
// impact=10"; the impact is "unknown" for a repair whose reach is not
// recorded and "none" without repair work. An unranked item has none.
func rankWords(it *analysis.RankedHome) string {
	switch {
	case it == nil:
		return ""
	case it.Impact != nil:
		return fmt.Sprintf(" rank=%d impact=%d", it.Rank, *it.Impact)
	case it.Worst.Repair():
		return fmt.Sprintf(" rank=%d impact=unknown", it.Rank)
	}
	return fmt.Sprintf(" rank=%d impact=none", it.Rank)
}

// textRecord writes the lines of one record, all its own: its title line
// with its finding ID and suffix, the lines of text (its summary, or its
// numbered summary and saved text), then its values.
func textRecord(w io.Writer, u analysis.CandidateUse, f analysis.Finding, suffix, text string) {
	fmt.Fprintf(w, "%s: %s [%s] id=%s%s\n%sentry=%s context=%s %s %s:%d sources=%d gaps=%d judge=%s\n", f.RecordType, f.Title, f.Status, f.ID, suffix, text, u.EntryID, u.InvocationContextID, u.Kind, u.Sink.Span.File, u.Sink.Span.StartLine, len(u.Dependencies), len(u.Gaps), u.Assessment.Status)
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
