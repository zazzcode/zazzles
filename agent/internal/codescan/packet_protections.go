package codescan

// This file keeps two facts apart: what a record's own check answer says
// for its claim, read by internal/scanmeaning, and which access lines are
// recorded for an entry. No line is ever named as the cause of an answer.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
}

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
		if !scanmeaning.Located(s.File, s.StartByte, s.EndByte) || !safePath(s.File) || !isHex(e.SHA256, 64) {
			out.SourcesUnlocated++
			continue
		}
		id := protectionID(s.File, e.SHA256, s.StartByte, s.EndByte)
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
