package review

import (
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// Categories of the totals. Every selected log item, and every selected scan
// result without one, is in exactly one.
const (
	catQuestion  = "question"
	catGaveUp    = "gave_up"
	catLost      = "lost"
	catRejected  = "rejected"
	catReclaimed = "reclaimed"
	catPossible  = "possible"
	catRepaired  = "repaired"
	catUnchanged = "unchanged"
	catLeft      = "left"
	catNoResult  = "no_result"
)

var categoryWords = []struct{ key, words string }{
	{catQuestion, "Waiting for your answer: a question"},
	{catGaveUp, "Waiting for your answer: gave up after three failed attempts"},
	{catLost, "Waiting for your answer: earlier attempts unknown"},
	{catRejected, "Rejected by the verifier, to be done again"},
	{catReclaimed, "Rejected, claimed again, not yet verified"},
	{catRepaired, "Repaired"},
	{catUnchanged, "Left unchanged because the code was found safe"},
	{catLeft, "Left as it is by your decision"},
	{catNoResult, "No result yet (not started or still in progress)"},
	{catPossible, "Scan results that may be an earlier item, not yet decided"},
}

var waitingCats = []string{catQuestion, catGaveUp, catLost}

// statusOrder is the order of the items of a section. A status outside it
// comes last, as it was written.
var statusOrder = scanmeaning.FinalStatuses()

// reviewWords are the three statuses of Review in their own words, which say
// why a person must look. Every other status reads as its outcome.
var reviewWords = map[string]string{"needs_review": "needs review", "needs_evidence": "inconclusive", "supported_potential": "potential vulnerability"}

// selected is one row of the report: a log item, or a scan result that is not
// one yet. Its location, work ID, status and build all come from p.
type selected struct {
	p        codescan.SavedItem
	it       *itemState
	cat      string
	possible []*itemState
	// matched is false for a log item that no selected scan result is
	// recorded as; its facts are then from its last log entry.
	matched bool
}

func report(s *store, st *state, file string) (any, error) {
	var req struct {
		Schema  string `json:"schema"`
		Packets []struct {
			Packet  string   `json:"packet"`
			WorkIDs []string `json:"work_ids"`
		} `json:"packets"`
	}
	if err := readRequest(file, &req); err != nil {
		return nil, err
	}
	if len(req.Packets) == 0 || len(req.Packets) > 256 {
		return nil, errors.New("report names 1 to 256 packets")
	}
	// The log is the source: every log item is a row. Selected results add
	// their facts (the later packet wins) or rows of their own.
	newest := map[string]codescan.SavedItem{}
	var extra []selected
	at := map[string]int{}
	for _, ref := range req.Packets {
		ps, err := codescan.ReadSavedPacket(ref.Packet, ref.WorkIDs)
		if err != nil {
			return nil, err
		}
		for _, p := range sanitize(ps) {
			m, it, cands, _ := st.resolve(p)
			if m == matchSame {
				newest[it.ID] = p
				continue
			}
			x := selected{p: p, cat: st.category(nil, p), possible: cands, matched: true}
			if m == matchPossible {
				x.cat = catPossible
			}
			if n, ok := at[p.FindingID]; ok {
				extra[n] = x
				continue
			}
			at[p.FindingID] = len(extra)
			extra = append(extra, x)
		}
	}
	var sel []selected
	for _, id := range st.order {
		it := st.items[id]
		p, ok := newest[id]
		if !ok {
			p = savedFromEntry(it.Last)
		}
		sel = append(sel, selected{p: p, it: it, cat: st.category(it, p), matched: ok})
	}
	sel = append(sel, extra...)
	body := st.render(sel, s.now())
	if err := s.replace(reportFile, []byte(body)); err != nil {
		return nil, err
	}
	n := len(sel)
	if err := commit(s, st, line{Event: eventReported, Selected: &n}); err != nil {
		return nil, err
	}
	totals := map[string]int{}
	for _, x := range sel {
		totals[x.cat]++
	}
	return map[string]any{"report": filepath.Join(s.dir, reportFile), "selected": n, "totals": totals}, nil
}

func (st *state) category(it *itemState, p codescan.SavedItem) string {
	if it == nil {
		switch {
		case st.lost() && st.logLeaves(p.FindingsSHA256):
			return catLeft
		case st.lost() && !st.logAllows(p.FindingsSHA256):
			return catLost
		}
		return catNoResult
	}
	if it.open() != nil {
		return catNoResult
	}
	if it.left() || it.Unknown && it.Granted == 0 && st.logLeaves(it.FirstScan) {
		return catLeft
	}
	if o := it.live(); o != nil {
		if it.Reclaimed && !it.accepted() {
			return catReclaimed
		}
		return map[string]string{"repaired": catRepaired, "no_change": catUnchanged, "needs_owner": catQuestion, "attempts_used": catGaveUp}[o.Rec.Outcome]
	}
	if st.remaining(it) == 0 {
		if it.Unknown && it.Granted == 0 {
			return catLost
		}
		return catGaveUp
	}
	if it.Superseded == supersededRejected {
		return catRejected
	}
	return catNoResult
}

// code renders untrusted text as one code span, which Markdown shows as
// plain characters: no markup, link, image or HTML can start inside it.
// Hidden characters are written as escapes.
func code(s string) string {
	s = visible(strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(s))
	if s == "" {
		return "(none)"
	}
	run, longest := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", longest+1)
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") || strings.HasPrefix(s, " ") || strings.HasSuffix(s, " ") {
		s = " " + s + " "
	}
	return fence + s + fence
}

var plainText = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ,.'()/-]*$`)

// plain writes text with only letters, digits and plain punctuation as it
// is, and anything else as a code span.
func plain(s string) string {
	if plainText.MatchString(s) && !strings.Contains(s, "www.") {
		return s
	}
	return code(s)
}

func statusRank(status string) int {
	if i := slices.Index(statusOrder, status); i >= 0 {
		return i
	}
	return len(statusOrder)
}

// title is the scanner's title of the finding, or its kind in words.
func title(e entry) string {
	if e.Title != nil && *e.Title != "" {
		return plain(*e.Title)
	}
	words := strings.ReplaceAll(strings.TrimSuffix(e.Kind, "_candidate"), "_", " ")
	if words == "" {
		return "Finding"
	}
	return plain(strings.ToUpper(words[:1]) + words[1:])
}

// statusText names a scanner status in plain words. A status outside the
// list is printed as it was written.
func statusText(status string) string {
	o, _, ok := scanmeaning.FinalStatus(status)
	switch words, review := reviewWords[status]; {
	case review:
		return words
	case ok:
		return strings.ToLower(o.Words())
	}
	return plain(status)
}

// entryText names an item's entry, such as "http GET /users".
func entryText(e entry) string {
	var parts []string
	for _, p := range []*string{e.Entry.Kind, e.Entry.Method, e.Entry.Path} {
		if p != nil && *p != "" {
			parts = append(parts, *p)
		}
	}
	if len(parts) == 0 {
		return "unknown entry"
	}
	return strings.Join(parts, " ")
}

// savedFromEntry rebuilds the scan facts an earlier item last recorded.
func savedFromEntry(e entry) codescan.SavedItem {
	return codescan.SavedItem{WorkID: e.WorkID, FindingID: e.FindingID, Status: e.Status, Kind: e.Kind, FindingsSHA256: e.FindingsSHA256,
		ScannerSHA256: e.Build, Title: e.Title, EntryKind: e.Entry.Kind, EntryMethod: e.Entry.Method, EntryPath: e.Entry.Path,
		EntrySource: e.Entry.Source, OperationName: e.Operation.Name, OperationPath: e.Operation.File,
		OperationStart: e.Operation.StartLine, OperationEnd: e.Operation.EndLine, Strategy: e.Strategy, ModelAnswers: e.ModelAnswers}
}
