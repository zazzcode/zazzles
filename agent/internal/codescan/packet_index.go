package codescan

// This file answers scan-index: the settings, cards and routes of a report
// as one line each, in repair order, without item bodies. It is a query: it selects
// nothing and holds no work.

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

const (
	indexSchema   = "zazzles.agent.scan-index/v1"
	maxIndexLines = 256
	// indexCursorTag marks a cursor of this build's order. The order of
	// identical bytes changed with the rank by impact, so a cursor of the
	// kind-first order (i1) is refused rather than matched by chance.
	indexCursorTag = "i2"
)

type indexRequest struct {
	Schema  string          `json:"schema"`
	Capture json.RawMessage `json:"capture"`
	Kinds   []string        `json:"kinds"`
	Cursor  *string         `json:"cursor,omitempty"`
}

// indexLine is one setting group, card or route. Rank and impact are null
// for a line that is no repair item.
type indexLine struct {
	Kind          string         `json:"kind"`
	ID            string         `json:"id"`
	Rank          *int           `json:"repair_rank"`
	Path          *string        `json:"path"`
	StartLine     *int           `json:"start_line"`
	Name          *string        `json:"name"`
	FunctionID    *string        `json:"function_id"`
	Worst         string         `json:"worst"`
	EntriesActive *int           `json:"entries_active"`
	EntriesTotal  *int           `json:"entries_total"`
	ImpactEntries *int           `json:"impact_entries"`
	Kinds         map[string]int `json:"kinds"`
	Types         []string       `json:"types"`
	Vulnerable    int            `json:"vulnerable"`
	Exposed       int            `json:"exposed"`
	PoorPractice  int            `json:"poor_practice"`
	Review        int            `json:"review"`
	Protected     int            `json:"protected"`
	NotApplicable int            `json:"not_applicable"`
	Records       int            `json:"records"`
	// WorkIDs is every record of a setting group or a route; a card names
	// one record for each of its problems instead.
	WorkIDs  []string       `json:"work_ids"`
	Problems []indexProblem `json:"problems"`
}

type indexProblem struct {
	Key       string `json:"key"`
	Type      string `json:"type"`
	StartLine int    `json:"start_line"`
	Worst     string `json:"worst"`
	Entries   int    `json:"entries"`
	Records   int    `json:"records"`
	WorkID    string `json:"work_id"`
}

type indexResponse struct {
	Schema        string        `json:"schema"`
	Kind          string        `json:"kind"`
	Binding       string        `json:"binding"`
	Pins          Pins          `json:"pins"`
	PathBase      string        `json:"path_base"`
	Holds         []captureHold `json:"holds"`
	CardsRecorded bool          `json:"cards_recorded"`
	LinesTotal    int           `json:"lines_total"`
	Lines         []indexLine   `json:"lines"`
	NextCursor    *string       `json:"next_cursor"`
}

// RunIndex lists the settings, cards and routes of one saved pair in repair
// order.
// Its exit codes are those of a packet.
func RunIndex(path string, out io.Writer) (int, error) {
	raw, err := readEvidenceRequest(path)
	if err != nil {
		return 1, err
	}
	b := new(budget)
	req, request, err := readIndexRequest(raw, b)
	if err != nil {
		return 1, err
	}
	c, prose, err := loadCaptureForPacket(request.BundleDir, b)
	if err != nil {
		return 1, err
	}
	intake, err := intakeFromCapture(request, c, false, b)
	if err != nil {
		return 1, err
	}
	header, _ := packetHeader(c, intake)
	homes, err := newHomeIndex(c, prose)
	if err != nil {
		return 1, err
	}
	lines := indexLines(c, homes, req.Kinds)
	page, cursor, err := pageOfLines(c.findingsDigest, req.Kinds, lines, req.Cursor)
	if err != nil {
		return 1, err
	}
	if err := b.add(len(page)); err != nil {
		return 1, err
	}
	response, err := canonical(indexResponse{Schema: indexSchema, Kind: "index", Binding: header.Binding, Pins: header.Pins, PathBase: header.PathBase,
		Holds: header.Holds, CardsRecorded: homes.recorded, LinesTotal: len(lines), Lines: page, NextCursor: cursor})
	if err != nil {
		return 1, errors.New("invalid_schema: cannot encode index")
	}
	if len(response) > maxResponse {
		return 1, errors.New("size_limit: index response exceeds limit")
	}
	return writePacket(response, header.Binding, out)
}

func readIndexRequest(raw []byte, b *budget) (indexRequest, Request, error) {
	var req indexRequest
	var capture Request
	if err := strictJSON(raw, &req, b); err != nil {
		return req, capture, err
	}
	if err := checkExactKeys(raw, reflect.TypeFor[indexRequest](), true); err != nil {
		return req, capture, err
	}
	if req.Schema != indexSchema {
		return req, capture, errors.New("invalid_schema: invalid index request")
	}
	if len(req.Kinds) == 0 || !sortedSet(req.Kinds) {
		return req, capture, errors.New("invalid_schema: kinds: give sorted and distinct kinds")
	}
	for n, kind := range req.Kinds {
		if !oneOf(kind, repairCard, repairRoute, repairSetting) {
			return req, capture, fmt.Errorf("invalid_schema: kinds: unknown kind at index %d", n)
		}
	}
	capture, err := readPacketCapture(req.Capture, b)
	return req, capture, err
}

func indexLines(c capture, h *homeIndex, kinds []string) []indexLine {
	functions := make(map[string]savedEnclosingFunction, len(c.report.Functions))
	for _, f := range c.report.Functions {
		functions[f.ID] = f
	}
	lines := []indexLine{}
	for n := range h.repair {
		if it := &h.repair[n]; slices.Contains(kinds, it.kind) {
			lines = append(lines, h.line(c, it, functions))
		}
	}
	slices.SortStableFunc(lines, compareIndexLines)
	return lines
}

// compareIndexLines puts ranked lines first, by rank, then the others by ID.
func compareIndexLines(a, b indexLine) int {
	if a.Rank != nil && b.Rank != nil {
		return cmp.Compare(*a.Rank, *b.Rank)
	}
	if a.Rank != nil || b.Rank != nil {
		if a.Rank != nil {
			return -1
		}
		return 1
	}
	return strings.Compare(a.ID, b.ID)
}

// line is the index line of one item. Its place is the function of a card,
// or else the first operation by file and offset. A route has one entry, so
// its kinds are null.
func (h *homeIndex) line(c capture, it *repairItem, functions map[string]savedEnclosingFunction) indexLine {
	out := indexLine{Kind: it.kind, ID: it.id, Rank: &it.rank, FunctionID: nonempty(it.functionID), Worst: it.worst.Key(),
		Kinds: entryKinds(c.index, it.entries), Records: len(it.records), ImpactEntries: it.impact}
	out.EntriesActive, out.EntriesTotal = it.reach()
	place := h.problems[it.problems[0]].at.Span
	types := map[string]bool{}
	for _, n := range it.problems {
		p := &h.problems[n]
		types[p.typ] = true
		out.count(p.worst)
		if s := p.at.Span; cmp.Or(strings.Compare(s.File, place.File), cmp.Compare(s.StartByte, place.StartByte)) < 0 {
			place = s
		}
		if it.kind == repairCard {
			out.Problems = append(out.Problems, indexProblem{Key: p.key, Type: p.typ, StartLine: p.at.Span.StartLine, Worst: p.worst.Key(),
				Entries: len(p.callers), Records: len(p.records), WorkID: c.items[p.records[0]].WorkID})
		}
	}
	if f, ok := functions[it.functionID]; ok {
		place, out.Name = f.Span, &f.Name
	}
	if place.File != "" {
		out.Path, out.StartLine = &place.File, &place.StartLine
	}
	for kind := range types {
		out.Types = append(out.Types, kind)
	}
	slices.Sort(out.Types)
	if it.kind != repairCard {
		for _, n := range it.records {
			out.WorkIDs = append(out.WorkIDs, c.items[n].WorkID)
		}
	}
	return out
}

// count adds one problem to the column of its worst outcome.
func (l *indexLine) count(o scanmeaning.Outcome) {
	switch o {
	case scanmeaning.OutcomeConfirmed:
		l.Vulnerable++
	case scanmeaning.OutcomeExposed:
		l.Exposed++
	case scanmeaning.OutcomePoorPractice:
		l.PoorPractice++
	case scanmeaning.OutcomeReview:
		l.Review++
	case scanmeaning.OutcomeProtected:
		l.Protected++
	case scanmeaning.OutcomeNotApplicable:
		l.NotApplicable++
	}
}

// pageOfLines returns the page that a cursor names, the first without one,
// and the cursor of the page after it.
func pageOfLines(findings string, kinds []string, lines []indexLine, cursor *string) ([]indexLine, *string, error) {
	selection := selectionDigest("kinds", kinds)
	start := 0
	if cursor != nil {
		var rank *int
		var id string
		at := -1
		if decodeCursor(*cursor, indexCursorTag, findings, selection, &rank, &id) {
			at = slices.IndexFunc(lines, func(l indexLine) bool { return l.ID == id && reflect.DeepEqual(l.Rank, rank) })
		}
		if at < 0 || at+1 >= len(lines) {
			return nil, nil, errForeignCursor
		}
		start = at + 1
	}
	if len(lines)-start <= maxIndexLines {
		return lines[start:], nil, nil
	}
	page := lines[start : start+maxIndexLines]
	last := page[len(page)-1]
	next := encodeCursor(indexCursorTag, findings, selection, last.Rank, last.ID)
	return page, &next, nil
}
