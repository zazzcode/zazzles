package codescan

import (
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"slices"
	"strings"
)

const (
	packetSchema   = "zazzles.agent.scan-packet/v1"
	maxPacketItems = 256
)

type packetRequest struct {
	Schema   string          `json:"schema"`
	Capture  json.RawMessage `json:"capture"`
	WorkIDs  []string        `json:"work_ids,omitempty"`
	EntryIDs []string        `json:"entry_ids,omitempty"`
}

type packetResponse struct {
	Binding            string
	Pins               Pins
	PathBase           string
	Holds              []captureHold
	JudgmentLedger     string
	Unassessed         *unassessedCounts
	EntriesWithoutItem []string
	Packets            []packet
	AnswerMeanings     packetAnswerMeanings
	// Shared code (spec 06, 6.1): null places for a report without a list.
	SharedCodeRecorded bool
	SharedCodeNotes    []string
	SharedPlaces       []packetSharedPlace
}

type captureHold struct {
	Subject  string  `json:"subject"`
	Reason   string  `json:"reason"`
	ToVerify *string `json:"to_verify"`
}

type unassessedCounts struct {
	Total     int            `json:"total"`
	ByOutcome map[string]int `json:"by_outcome"`
	ByReason  map[string]int `json:"by_reason"`
}

type packet struct {
	WorkID          string           `json:"work_id"`
	FindingID       string           `json:"finding_id"`
	UseID           string           `json:"use_id"`
	Status          string           `json:"status"`
	Action          string           `json:"action"`
	AssessmentState string           `json:"assessment_state"`
	Kind            string           `json:"kind"`
	TypeIDs         []string         `json:"type_ids"`
	Finding         packetFinding    `json:"finding"`
	Entry           packetEntry      `json:"entry"`
	Caller          packetCaller     `json:"caller"`
	Operation       packetOperation  `json:"operation"`
	Evidence        []packetEvidence `json:"evidence"`
	EvidenceOmitted int              `json:"evidence_omitted"`
	Claim           packetClaim      `json:"claim"`
	Blockers        []packetBlocker  `json:"blockers"`
	Holds           []packetHold     `json:"holds"`
	Judgment        *packetJudgment  `json:"judgment"`
	// The model's saved answers, shown for reading only (spec 00).
	StatusFromAssessment bool                `json:"status_from_assessment"`
	QuestionVersion      *string             `json:"question_version"`
	ModelAnswersNote     string              `json:"model_answers_note"`
	ModelAnswersFrom     packetAnswersFrom   `json:"model_answers_from"`
	ModelAnswers         []packetModelAnswer `json:"model_answers"`
	Group                packetGroup         `json:"group"`
	Linked               []packetLink        `json:"linked"`
	SameOperation        []packetSibling     `json:"same_operation"`
	SameOmitted          int                 `json:"same_operation_omitted"`
	// SharedPlaces names the saved places this item's use is listed at; null
	// when the report records no shared code list.
	SharedPlaces []packetSharedRef `json:"shared_places"`
}

type packetEntry struct {
	descriptorEntry
	Registration *location `json:"registration"`
}

type packetCaller struct {
	InvocationID string    `json:"invocation_context_id"`
	DispatchID   *string   `json:"dispatch_binding_id"`
	CallableID   *string   `json:"callable_id"`
	Name         *string   `json:"name"`
	Language     *string   `json:"language"`
	Mechanism    *string   `json:"mechanism"`
	Resolution   *string   `json:"resolution"`
	Definition   *location `json:"definition"`
}

type packetOperation struct {
	Kind       *string   `json:"kind"`
	APIModelID *string   `json:"api_model_id"`
	Name       *string   `json:"name"`
	ContractID *string   `json:"contract_id"`
	Context    *string   `json:"context"`
	SHA256     *string   `json:"sha256"`
	Location   *location `json:"location"`
}

type packetClaim struct {
	Claim
	Operands []descriptorOperand `json:"operands"`
}

type packetBlocker struct {
	Ledger string    `json:"ledger"`
	Index  int       `json:"index"`
	Kind   string    `json:"kind"`
	Detail *string   `json:"detail"`
	At     *location `json:"at"`
}

type packetHold struct {
	Subject  string        `json:"subject"`
	Reason   string        `json:"reason"`
	Triggers []HoldTrigger `json:"triggers"`
}

type packetGroup struct {
	RepresentedBy *string        `json:"represented_by"`
	Members       []packetMember `json:"members"`
}

type packetMember struct {
	WorkID           string    `json:"work_id"`
	FindingID        string    `json:"finding_id"`
	EntryID          string    `json:"entry_id"`
	CallerDefinition *location `json:"caller_definition"`
	Status           string    `json:"status"`
}

type packetLink struct {
	WorkID    string `json:"work_id"`
	FindingID string `json:"finding_id"`
	Kind      string `json:"kind"`
	Status    string `json:"status"`
}

type packetSibling struct {
	WorkID           string    `json:"work_id"`
	FindingID        string    `json:"finding_id"`
	EntryID          string    `json:"entry_id"`
	CallerDefinition *location `json:"caller_definition"`
	Kind             string    `json:"kind"`
	Status           string    `json:"status"`
	SameGroup        bool      `json:"same_group"`
	Linked           bool      `json:"linked"`
}

// RunPacket hands selected work items of one saved pair to an implementer.
// It reads only the request and the pair, and returns held packets with exit 2.
func RunPacket(path string, out io.Writer) (int, error) {
	raw, err := readEvidenceRequest(path)
	if err != nil {
		return 1, err
	}
	if requestSchema(raw) == packetSchemaV2 {
		return runPacketV2(raw, out)
	}
	b := new(budget)
	req, capture, err := readPacketRequest(raw, b)
	if err != nil {
		return 1, err
	}
	c, prose, err := loadCaptureForPacket(capture.BundleDir, b)
	if err != nil {
		return 1, err
	}
	intake, err := intakeFromCapture(capture, c, false, b)
	if err != nil {
		return 1, err
	}
	selected, empty, err := selectPacketItems(c, req)
	if err != nil {
		return 1, err
	}
	result, judgments := packetHeader(c, intake)
	result.EntriesWithoutItem = empty
	result.Packets, err = buildPackets(c, prose, selected, intake.Holds, judgments, b)
	if err != nil {
		return 1, err
	}
	result.AnswerMeanings = responseAnswerMeanings(result.Packets)
	if err := addSharedPlaces(&result, c, b); err != nil {
		return 1, err
	}
	raw, err = encodePacket(result, maxResponse)
	if err != nil {
		return 1, err
	}
	return writePacket(raw, result.Binding, out)
}

// packetHeader is what a packet response says about the capture itself, with
// the judgments its items refer to.
func packetHeader(c capture, intake Intake) (packetResponse, []intakeJudgment) {
	result := packetResponse{Binding: intake.Binding, Pins: intake.Pins, PathBase: "scan_root", Holds: []captureHold{},
		JudgmentLedger: "absent"}
	if intake.Binding == "bound" {
		result.PathBase = "repository"
	}
	for _, h := range intake.Holds {
		if oneOf(h.Subject, "binding", "coverage") {
			hold := captureHold{Subject: h.Subject, Reason: h.Reason}
			if text, ok := captureHoldToVerify[h.Reason]; ok {
				hold.ToVerify = &text
			}
			result.Holds = append(result.Holds, hold)
		}
	}
	var judgments []intakeJudgment
	if c.manifest != nil && c.manifest.Judgment != nil {
		result.JudgmentLedger = "present"
		judgments = intakeJudgments(c.manifest.Judgment, c.index.uses)
		result.Unassessed = countUnassessed(judgments)
	}
	return result, judgments
}

// writePacket writes a complete response and gives the exit code of its
// binding.
func writePacket(raw []byte, binding string, out io.Writer) (int, error) {
	if n, err := out.Write(raw); err != nil || n != len(raw) {
		return 1, errors.New("cannot write packet response")
	}
	if binding == "held" {
		return 2, nil
	}
	return 0, nil
}

// requestSchema is the schema a request names, or "" when it cannot be read.
func requestSchema(raw []byte) string {
	var request struct {
		Schema string `json:"schema"`
	}
	if json.Unmarshal(raw, &request) != nil {
		return ""
	}
	return request.Schema
}

func readPacketRequest(raw []byte, b *budget) (packetRequest, Request, error) {
	var req packetRequest
	var capture Request
	if err := strictJSON(raw, &req, b); err != nil {
		return req, capture, err
	}
	if err := checkExactKeys(raw, reflect.TypeFor[packetRequest](), true); err != nil {
		return req, capture, err
	}
	invalid := errors.New("invalid_schema: invalid packet request")
	if req.Schema != packetSchema || (req.WorkIDs == nil) == (req.EntryIDs == nil) {
		return req, capture, invalid
	}
	for _, ids := range [][]string{req.WorkIDs, req.EntryIDs} {
		if ids != nil && (len(ids) == 0 || len(ids) > maxPacketItems || !sortedSet(ids)) {
			return req, capture, invalid
		}
	}
	capture, err := readPacketCapture(req.Capture, b)
	return req, capture, err
}

// readPacketCapture reads the capture nested in a packet or index request. It
// carries no work of an earlier run.
func readPacketCapture(raw json.RawMessage, b *budget) (Request, error) {
	var capture Request
	if err := strictJSON(raw, &capture, b); err != nil {
		return capture, err
	}
	if err := checkRequestKeys(raw); err != nil {
		return capture, err
	}
	if err := validateRequest(capture); err != nil {
		return capture, err
	}
	if capture.CarryForward != nil {
		return capture, errors.New("invalid_schema: invalid packet request")
	}
	return capture, nil
}

// selectPacketItems returns the selected items in work ID order and the
// selected entries that have none.
func selectPacketItems(c capture, req packetRequest) ([]Item, []string, error) {
	byWork := make(map[string]Item, len(c.items))
	for _, item := range c.items {
		byWork[item.WorkID] = item
	}
	if req.WorkIDs != nil {
		selected := make([]Item, 0, len(req.WorkIDs))
		for _, id := range req.WorkIDs {
			item, ok := byWork[id]
			if !ok {
				return nil, nil, errors.New("invalid_schema: unknown work ID")
			}
			selected = append(selected, item)
		}
		return selected, []string{}, nil
	}
	for _, id := range req.EntryIDs {
		if _, ok := c.index.entries[id]; !ok {
			return nil, nil, errors.New("invalid_schema: unknown entry ID")
		}
	}
	var selected []Item
	found := map[string]bool{}
	for _, item := range c.items {
		if _, ok := slices.BinarySearch(req.EntryIDs, item.EntryID); ok {
			selected = append(selected, item)
			found[item.EntryID] = true
		}
	}
	if len(selected) > maxPacketItems {
		return nil, nil, errors.New("size_limit: packet selection exceeds 256 items")
	}
	empty := []string{}
	for _, id := range req.EntryIDs {
		if !found[id] {
			empty = append(empty, id)
		}
	}
	return selected, empty, nil
}

func countUnassessed(rows []intakeJudgment) *unassessedCounts {
	counts := &unassessedCounts{ByOutcome: map[string]int{}, ByReason: map[string]int{}}
	for _, row := range rows {
		if oneOf(row.Outcome, "completed", "reused") {
			continue
		}
		counts.Total++
		counts.ByOutcome[row.Outcome]++
		if row.Reason != nil {
			counts.ByReason[*row.Reason]++
		}
	}
	return counts
}

// packetIndex holds the joins every packet of one capture shares.
type packetIndex struct {
	c        capture
	byFind   map[string]Item
	bySite   map[sinkKey][]Item
	claims   map[string]scanClaim
	measured map[string]bool
	holds    map[string][]Hold
	judgment map[string]*intakeJudgment
}

func newPacketIndex(c capture, holds []Hold, judgments []intakeJudgment) packetIndex {
	x := packetIndex{c: c, byFind: map[string]Item{}, bySite: map[sinkKey][]Item{}, claims: map[string]scanClaim{},
		measured: map[string]bool{}, holds: map[string][]Hold{}, judgment: map[string]*intakeJudgment{}}
	for _, item := range c.items {
		x.byFind[item.FindingID] = item
		if key, ok := operationSite(c.index.uses[item.UseID]); ok {
			x.bySite[key] = append(x.bySite[key], item)
		}
	}
	if m := c.manifest; m != nil {
		for _, claim := range m.Claims {
			x.claims[claim.FindingID] = claim
		}
		if m.Coverage != nil {
			for _, row := range m.Coverage.Rows {
				x.measured[row.ID] = measuredCoverageRow(row)
			}
		}
	}
	for _, h := range holds {
		x.holds[h.Subject] = append(x.holds[h.Subject], h)
	}
	for n := range judgments {
		x.judgment[judgments[n].UseID] = &judgments[n]
	}
	return x
}

func buildPackets(c capture, prose map[string]packetProse, sel []Item, holds []Hold, judgments []intakeJudgment, b *budget) ([]packet, error) {
	x := newPacketIndex(c, holds, judgments)
	packets := make([]packet, 0, len(sel))
	for _, item := range sel {
		p := x.packet(item, prose[item.FindingID])
		if err := b.add(1 + len(p.Evidence) + len(p.ModelAnswers) + len(p.Holds) + len(p.Group.Members) + len(p.Linked) + len(p.SameOperation)); err != nil {
			return nil, err
		}
		packets = append(packets, p)
	}
	return packets, nil
}

func (x packetIndex) callerDefinition(item Item) *location {
	i := x.c.index
	return evidenceLocation(i.callables[i.dispatch[item.DispatchBindingID].CallableID].Definition)
}

func (x packetIndex) packet(item Item, prose packetProse) packet {
	p := x.facts(item, prose)
	i := x.c.index
	u, f := i.uses[item.UseID], i.findings[item.FindingID]
	for _, id := range f.GroupedUseIDs {
		m := x.byFind[i.byUse[id].ID]
		p.Group.Members = append(p.Group.Members, packetMember{m.WorkID, m.FindingID, m.EntryID, x.callerDefinition(m), m.Status})
	}
	slices.SortFunc(p.Group.Members, func(a, b packetMember) int { return cmp.Compare(a.WorkID, b.WorkID) })
	for _, id := range item.LinkedFindingIDs {
		l := x.byFind[id]
		p.Linked = append(p.Linked, packetLink{l.WorkID, l.FindingID, l.Kind, l.Status})
	}
	slices.SortFunc(p.Linked, func(a, b packetLink) int { return cmp.Compare(a.WorkID, b.WorkID) })
	p.SameOperation, p.SameOmitted = x.sameOperation(item, u)
	return p
}

// facts is the packet of one item without its peers: the members of its
// group, the linked items and the other items at its operation.
func (x packetIndex) facts(item Item, prose packetProse) packet {
	i := x.c.index
	u, f := i.uses[item.UseID], i.findings[item.FindingID]
	d := i.dispatch[item.DispatchBindingID]
	call := i.callables[d.CallableID]
	op := deriveDescriptorOperation(u)
	p := packet{
		WorkID: item.WorkID, FindingID: item.FindingID, UseID: item.UseID, Status: item.Status, Action: item.Action,
		AssessmentState: item.AssessmentState, Kind: item.Kind, TypeIDs: proseList(prose.TypeIDs), Finding: prose.finding(),
		Entry: packetEntry{deriveDescriptorEntry(i.entries[item.EntryID], item.EntryID), evidenceLocation(i.registrations[d.RegistrationID].Origin)},
		Caller: packetCaller{InvocationID: item.InvocationContextID, DispatchID: nonempty(d.ID), CallableID: nonempty(call.ID), Name: nonempty(call.Name),
			Language: nonempty(call.Language), Mechanism: nonempty(d.Mechanism), Resolution: nonempty(d.Resolution), Definition: evidenceLocation(call.Definition)},
		Operation: packetOperation{Kind: op.Kind, APIModelID: op.APIModelID, Name: op.Name, ContractID: op.ContractID, Context: op.Context,
			SHA256: op.SHA256, Location: evidenceLocation(u.Sink)},
		Claim:    packetClaim{item.Claim, deriveDescriptorOperands(u)},
		Blockers: []packetBlocker{}, Holds: []packetHold{}, Linked: []packetLink{},
		Group: packetGroup{Members: []packetMember{}},
	}
	p.Finding.Strategy = packetStrategyOf(f.Strategy)
	p.Evidence, p.EvidenceOmitted = useEvidence(u)
	answers := packetAnswers(u.Assessment, item.Status)
	p.StatusFromAssessment, p.ModelAnswersFrom, p.ModelAnswers = answers.StatusFromAssessment, answers.From, answers.Rows
	p.QuestionVersion, p.ModelAnswersNote = answers.Version, modelAnswersNote
	for _, blocker := range item.Blockers {
		g, _ := claimGap(x.c.report, u, f, claimRef{blocker.Ledger, blocker.Index})
		p.Blockers = append(p.Blockers, packetBlocker{blocker.Ledger, blocker.Index, blocker.Kind, nonempty(g.Detail), spanLocation(g.At, "")})
	}
	p.Holds = x.itemHolds(item)
	if x.c.manifest != nil && x.c.manifest.Judgment != nil {
		p.Judgment = judgmentView(x.judgment[item.UseID])
	}
	if item.GroupedInto != nil {
		p.Group.RepresentedBy = nonempty(workID(x.c.findingsDigest, *item.GroupedInto))
	}
	return p
}

func (x packetIndex) itemHolds(item Item) []packetHold {
	out := []packetHold{}
	claim, ok := x.claims[item.FindingID]
	if !ok {
		return out
	}
	subjects := append([]string{item.WorkID}, claim.Rows...)
	for _, subject := range subjects {
		for _, h := range x.holds[subject] {
			hold := packetHold{Subject: h.Subject, Reason: h.Reason, Triggers: []HoldTrigger{}}
			if subject == item.WorkID {
				hold.Triggers = claimHoldTriggers(x.c, claim, x.measured)
			} else if !x.measured[subject] {
				hold.Triggers = []HoldTrigger{rowTrigger(x.c.coverageRow(subject))}
			}
			out = append(out, hold)
		}
	}
	slices.SortFunc(out, func(a, b packetHold) int {
		return cmp.Or(cmp.Compare(a.Subject, b.Subject), cmp.Compare(a.Reason, b.Reason))
	})
	return slices.CompactFunc(out, func(a, b packetHold) bool { return a.Subject == b.Subject && a.Reason == b.Reason })
}

func (x packetIndex) sameOperation(item Item, u scanUse) ([]packetSibling, int) {
	key, ok := operationSite(u)
	if !ok {
		return keepFirst([]packetSibling(nil), maxSameOperation)
	}
	representative := func(it Item) string {
		if it.GroupedInto != nil {
			return *it.GroupedInto
		}
		return it.FindingID
	}
	var rows []packetSibling
	for _, other := range x.bySite[key] {
		if other.WorkID == item.WorkID {
			continue
		}
		rows = append(rows, packetSibling{WorkID: other.WorkID, FindingID: other.FindingID, EntryID: other.EntryID,
			CallerDefinition: x.callerDefinition(other), Kind: other.Kind, Status: other.Status,
			SameGroup: representative(other) == representative(item), Linked: slices.Contains(item.LinkedFindingIDs, other.FindingID)})
	}
	slices.SortFunc(rows, func(a, b packetSibling) int { return cmp.Compare(a.WorkID, b.WorkID) })
	return keepFirst(rows, maxSameOperation)
}

func encodePacket(result packetResponse, limit int) ([]byte, error) {
	b := &responseBuffer{limit: limit}
	b.add(`{"answer_meanings":`)
	b.value(result.AnswerMeanings)
	b.add(`,"binding":`)
	b.value(result.Binding)
	b.add(`,"entries_without_items":`)
	responseRows(b, result.EntriesWithoutItem)
	b.add(`,"holds":`)
	responseRows(b, result.Holds)
	b.add(`,"judgment_ledger":`)
	b.value(result.JudgmentLedger)
	b.add(`,"kind":"packet","packets":`)
	responseRows(b, result.Packets)
	b.add(`,"path_base":`)
	b.value(result.PathBase)
	b.add(`,"pins":`)
	b.value(result.Pins)
	b.add(`,"schema":`)
	b.value(packetSchema)
	b.add(`,"shared_code_notes":`)
	b.value(result.SharedCodeNotes)
	b.add(`,"shared_code_recorded":`)
	b.value(result.SharedCodeRecorded)
	b.add(`,"shared_places":`)
	if result.SharedPlaces == nil {
		b.add("null")
	} else {
		responseRows(b, result.SharedPlaces)
	}
	b.add(`,"unassessed":`)
	b.value(result.Unassessed)
	b.add("}\n")
	if b.err != nil && strings.HasPrefix(b.err.Error(), "size_limit:") {
		return nil, errors.New("size_limit: packet response exceeds limit")
	}
	if b.err != nil {
		return nil, errors.New("invalid_schema: cannot encode packet")
	}
	return b.body.Bytes(), nil
}
