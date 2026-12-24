package codescan

// This file keeps two facts apart: what a record's own check answer says
// for its claim, read by internal/scanmeaning, and which access lines are
// recorded for an entry. No line is ever named as the cause of an answer.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// packetCheckAnswer is the saved answer of a record's check, for the
// record's own claim. WithStatus says that the answer must be read with the
// record's status and reason.
type packetCheckAnswer struct {
	Answer     string  `json:"protection_answer"`
	Source     *string `json:"answer_source"`
	WithStatus bool    `json:"answer_with_status"`
	Saved      *string `json:"saved_protection"`
}

func checkAnswer(a assessment, outcome scanmeaning.Outcome) packetCheckAnswer {
	answer, source := scanmeaning.ProtectionAnswer(a.Status, a.Protection, outcome)
	_, withStatus := scanmeaning.AnswerWords(answer, outcome)
	return packetCheckAnswer{Answer: answer, Source: nonempty(source), WithStatus: withStatus, Saved: nonempty(a.Protection)}
}

// packetAccess is the recorded access of an entry. Roles and gaps are null
// when none are saved; RejectsAll is true or null.
type packetAccess struct {
	Authentication string   `json:"authentication"`
	Roles          []string `json:"roles"`
	Gaps           []string `json:"gaps"`
	RejectsAll     *bool    `json:"rejects_all"`
	ProtectionIDs  []string `json:"protection_ids"`
	// SourcesUnlocated counts saved sources without a usable range, which
	// have no line to list.
	SourcesUnlocated int `json:"sources_unlocated"`
}

// packetProtection is one line recorded as an access source, with the
// entries it runs for.
type packetProtection struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Kind   string `json:"kind"`
	// OtherKinds holds further kinds saved for the same line.
	OtherKinds []string                `json:"other_kinds"`
	Path       string                  `json:"path"`
	SHA256     string                  `json:"sha256"`
	StartByte  int                     `json:"start_byte"`
	EndByte    int                     `json:"end_byte"`
	StartLine  int                     `json:"start_line"`
	Label      *string                 `json:"label"`
	Entries    []packetProtectionEntry `json:"entries"`
	WorkIDs    []string                `json:"work_ids"`
	// A requested line counts its entries over the whole report; any other leaves the counts
	// out. For an entry that has an access source without a usable range, and not this line,
	// it is not established whether the line runs: it is counted, never selected.
	EntriesTotal          *int `json:"entries_total,omitempty"`
	EntriesOmitted        *int `json:"entries_omitted,omitempty"`
	EntriesNotEstablished *int `json:"entries_not_established,omitempty"`
}

// accessLine is one access line of the report with the entries that record it.
type accessLine struct {
	entries        map[string]bool
	notEstablished int
}

const accessLineNote = "The items stand on the entries for which the scan recorded a requested access line. The scan can miss an entry, and the same check can stand on further lines. " +
	"A line does not say that it protects something: each item has the saved answer of its own check, for its own claim."

type packetProtectionEntry struct {
	EntryID string `json:"entry_id"`
	Runs    string `json:"runs"`
}

// protectionID is "prot:v1:" and the SHA-256 of the compact JSON array
// ["protection", file, file digest, start byte, end byte].
func protectionID(path, sha string, start, end int) string {
	raw, _ := json.Marshal([]any{"protection", path, sha, start, end})
	sum := sha256.Sum256(raw)
	return "prot:v1:" + hex.EncodeToString(sum[:])
}

// accessLineID is the ID of the line of an access source. It is false for a source without a
// usable range, which names no line.
func accessLineID(e evidence) (string, bool) {
	s := e.Span
	if !scanmeaning.Located(s.File, s.StartByte, s.EndByte) || !safePath(s.File) || !isHex(e.SHA256, 64) {
		return "", false
	}
	return protectionID(s.File, e.SHA256, s.StartByte, s.EndByte), true
}

// takeAccessLines selects the records of every entry for which a named access line is
// recorded, and nothing for an entry where that is not established.
func (s *packetSelection) takeAccessLines(c capture, ids []string) error {
	lines := map[string]*accessLine{}
	var unlocated []string
	for id, e := range c.index.entries {
		if e.Access == nil {
			continue
		}
		whole := true
		for _, source := range e.Access.Sources {
			line, ok := accessLineID(source)
			if !ok {
				whole = false
				continue
			}
			if lines[line] == nil {
				lines[line] = &accessLine{entries: map[string]bool{}}
			}
			lines[line].entries[id] = true
		}
		if !whole {
			unlocated = append(unlocated, id)
		}
	}
	if len(lines) == 0 {
		return errors.New("invalid_schema: protection_ids: this report records no access lines")
	}
	s.access = map[string]*accessLine{}
	wanted := map[string]bool{}
	for n, id := range ids {
		line := lines[id]
		if line == nil {
			return fmt.Errorf("invalid_schema: protection_ids: unknown access line at index %d", n)
		}
		for _, entry := range unlocated {
			if !line.entries[entry] {
				line.notEstablished++
			}
		}
		s.access[id] = line
		maps.Copy(wanted, line.entries)
	}
	s.takeEntries(c, wanted)
	s.cutEmpty()
	return nil
}

// cutEmpty cuts the entries without a record to as many as a request can name, and counts the
// others. Each requested line that has such an entry keeps its first one, so that it has a row
// in the response: a request holds no more lines than the cut leaves entries.
func (s *packetSelection) cutEmpty() {
	kept := map[string]bool{}
	if len(s.empty) > maxPacketItems {
		for _, line := range s.access {
			if n := slices.IndexFunc(s.empty, func(id string) bool { return line.entries[id] }); n >= 0 {
				kept[s.empty[n]] = true
			}
		}
	}
	for _, id := range s.empty {
		if len(kept) == maxPacketItems {
			break
		}
		kept[id] = true
	}
	omitted := len(s.empty) - len(kept)
	s.empty, s.emptyOmitted = slices.AppendSeq([]string{}, maps.Keys(kept)), &omitted
	slices.Sort(s.empty)
}

// protectionLines collects the access lines of the entries of a response.
type protectionLines struct {
	byID  map[string]*packetProtection
	kinds map[string]map[string]bool
}

func newProtectionLines() *protectionLines {
	return &protectionLines{byID: map[string]*packetProtection{}, kinds: map[string]map[string]bool{}}
}

// access returns the recorded access of an entry and adds its lines.
func (l *protectionLines) access(entry string, saved *entryAccess, detail entryAccessDetail) *packetAccess {
	if saved == nil {
		return nil
	}
	out := &packetAccess{Authentication: saved.Authentication, Roles: proseList(detail.Roles), ProtectionIDs: []string{}}
	var gaps []struct {
		Kind string `json:"kind"`
	}
	if json.Unmarshal(detail.Gaps, &gaps) == nil {
		for _, g := range gaps {
			out.Gaps = append(out.Gaps, g.Kind)
		}
	}
	if string(detail.RejectsAll) == "true" {
		rejects := true
		out.RejectsAll = &rejects
	}
	for _, e := range saved.Sources {
		s := e.Span
		id, ok := accessLineID(e)
		if !ok {
			out.SourcesUnlocated++
			continue
		}
		row := l.byID[id]
		if row == nil {
			row = &packetProtection{ID: id, Source: "access", Path: s.File, SHA256: e.SHA256, StartByte: s.StartByte, EndByte: s.EndByte,
				StartLine: s.StartLine, Label: firstLineLabel(e.Text)}
			l.byID[id], l.kinds[id] = row, map[string]bool{}
		}
		l.kinds[id][e.Kind] = true
		if !slices.Contains(out.ProtectionIDs, id) {
			out.ProtectionIDs = append(out.ProtectionIDs, id)
			row.Entries = append(row.Entries, packetProtectionEntry{EntryID: entry, Runs: "runs_here"})
		}
	}
	slices.Sort(out.ProtectionIDs)
	return out
}

// rows returns the lines in ID order. work holds the records of each entry
// in the response.
func (l *protectionLines) rows(work map[string][]string) []packetProtection {
	out := make([]packetProtection, 0, len(l.byID))
	for _, id := range slices.Sorted(maps.Keys(l.byID)) {
		row := *l.byID[id]
		kinds := slices.Sorted(maps.Keys(l.kinds[id]))
		row.Kind, row.OtherKinds, row.WorkIDs = kinds[0], kinds[1:], []string{}
		for _, e := range row.Entries {
			row.WorkIDs = append(row.WorkIDs, work[e.EntryID]...)
		}
		slices.Sort(row.WorkIDs)
		out = append(out, row)
	}
	return out
}

// firstLineLabel is the first line of a saved source text as a label of at
// most 120 characters, or nil when it is not one. The text is data.
func firstLineLabel(text string) *string {
	line, _, _ := strings.Cut(text, "\n")
	line = strings.TrimSpace(line)
	if runes := []rune(line); len(runes) > 120 {
		line = string(runes[:120])
	}
	if !settingLabel(line) {
		return nil
	}
	return &line
}
