package codescan

// This file reads a packet v2 request, selects its items and writes the
// response: the facts of each selected item as packet v1 gives them, with
// its home and its own check answer, and one table for everything that
// several items share. packet_context.go fills the tables.

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"strings"
)

const packetSchemaV2 = "zazzles.agent.scan-packet/v2"

type packetRequestV2 struct {
	Schema   string          `json:"schema"`
	Capture  json.RawMessage `json:"capture"`
	WorkIDs  []string        `json:"work_ids,omitempty"`
	EntryIDs []string        `json:"entry_ids,omitempty"`
	CardIDs  []string        `json:"card_ids,omitempty"`
	// RegistrationIDs are lines that name a function, ProtectionIDs access lines.
	RegistrationIDs []string `json:"registration_ids,omitempty"`
	ProtectionIDs   []string `json:"protection_ids,omitempty"`
	Cursor          *string  `json:"cursor,omitempty"`
}

// selector returns the key and the IDs of the one selector of a request, and how many
// selectors it has.
func (r packetRequestV2) selector() (key string, ids []string, given int) {
	for _, s := range []struct {
		key string
		ids []string
	}{{"work_ids", r.WorkIDs}, {"entry_ids", r.EntryIDs}, {"card_ids", r.CardIDs}, {"registration_ids", r.RegistrationIDs}, {"protection_ids", r.ProtectionIDs}} {
		if s.ids != nil {
			key, ids = s.key, s.ids
			given++
		}
	}
	return key, ids, given
}

// packetSelection is what a request selects: records in work ID order, entries that the
// response names without a record, and the cursor of the next page.
type packetSelection struct {
	records []int
	empty   []string
	cursor  *string
	// emptyOmitted counts the entries without a record that no page names. Only a selection
	// by access line has it.
	emptyOmitted *int
	// lines are the requested lines that name a function, by position among the saved ones,
	// and access the requested access lines.
	lines  []int
	access map[string]*accessLine
}

type packetResponseV2 struct {
	packetResponse
	contextTables
	Items               []packetItemV2
	NextCursor          *string
	WithoutItemsOmitted *int
}

// packetItemV2 is one selected item. Every location is an index into
// locations, every peer an index into members, and every trigger of a hold
// an index into hold_triggers.
type packetItemV2 struct {
	WorkID          string              `json:"work_id"`
	FindingID       string              `json:"finding_id"`
	UseID           string              `json:"use_id"`
	Status          string              `json:"status"`
	Action          string              `json:"action"`
	AssessmentState string              `json:"assessment_state"`
	Kind            string              `json:"kind"`
	TypeIDs         []string            `json:"type_ids"`
	Finding         packetFinding       `json:"finding"`
	EntryID         string              `json:"entry_id"`
	FunctionID      *string             `json:"function_id"`
	RegisteredIn    registeredIn        `json:"registered_in,omitempty"`
	Home            recordHome          `json:"home"`
	ProblemKey      *string             `json:"problem_key"`
	SettingScope    *packetSettingScope `json:"setting_scope"`
	packetCheckAnswer
	Caller               packetCallerV2      `json:"caller"`
	Operation            packetOperationV2   `json:"operation"`
	Evidence             []packetEvidenceV2  `json:"evidence"`
	EvidenceOmitted      int                 `json:"evidence_omitted"`
	Claim                packetClaim         `json:"claim"`
	Blockers             []packetBlockerV2   `json:"blockers"`
	Holds                []packetHoldV2      `json:"holds"`
	Judgment             *packetJudgment     `json:"judgment"`
	StatusFromAssessment bool                `json:"status_from_assessment"`
	QuestionVersion      *string             `json:"question_version"`
	ModelAnswersNote     string              `json:"model_answers_note"`
	ModelAnswersFrom     packetAnswersFrom   `json:"model_answers_from"`
	ModelAnswers         []packetModelAnswer `json:"model_answers"`
	// PlaceIDs names the saved places this item's use is listed at; null
	// when the report records no shared code.
	PlaceIDs      []packetSharedRef `json:"place_ids"`
	Group         packetGroupV2     `json:"group"`
	Site          *int              `json:"site"`
	SameOmitted   int               `json:"same_operation_omitted"`
	Linked        []int             `json:"linked"`
	LinkedOmitted int               `json:"linked_omitted"`
}

// packetSettingScope is how far a setting reaches, as its record says it.
// The exact members of a group stand once, in its setting_groups row.
type packetSettingScope struct {
	Kind          string  `json:"kind"`
	ApplicationID *string `json:"application_id"`
	Qualifier     *string `json:"qualifier"`
}

type packetCallerV2 struct {
	InvocationID string  `json:"invocation_context_id"`
	DispatchID   *string `json:"dispatch_binding_id"`
	CallableID   *string `json:"callable_id"`
	Name         *string `json:"name"`
	Language     *string `json:"language"`
	Mechanism    *string `json:"mechanism"`
	Resolution   *string `json:"resolution"`
	Definition   *int    `json:"definition"`
	// Registration is where the item's own dispatch is registered.
	Registration *int `json:"registration"`
}

type packetOperationV2 struct {
	Kind       *string `json:"kind"`
	APIModelID *string `json:"api_model_id"`
	Name       *string `json:"name"`
	ContractID *string `json:"contract_id"`
	Context    *string `json:"context"`
	SHA256     *string `json:"sha256"`
	Location   *int    `json:"location"`
}

type packetEvidenceV2 struct {
	Role            string `json:"role"`
	Kind            string `json:"kind"`
	DependencyIndex *int   `json:"dependency_index"`
	Location        *int   `json:"location"`
}

type packetBlockerV2 struct {
	Ledger string  `json:"ledger"`
	Index  int     `json:"index"`
	Kind   string  `json:"kind"`
	Detail *string `json:"detail"`
	At     *int    `json:"at"`
}

type packetGroupV2 struct {
	RepresentedBy *string `json:"represented_by"`
	Roster        *int    `json:"roster"`
}

func runPacketV2(raw []byte, out io.Writer) (int, error) {
	b := new(budget)
	req, request, err := readPacketRequestV2(raw, b)
	if err != nil {
		return 1, err
	}
	c, prose, access, err := loadCaptureWithAccess(request.BundleDir, b)
	if err != nil {
		return 1, err
	}
	result, err := packetV2Result(req, request, c, prose, access, b)
	if err != nil {
		return 1, err
	}
	response, err := encodePacketV2(result, maxResponse)
	if err != nil {
		return 1, err
	}
	return writePacket(response, result.Binding, out)
}

// packetV2Result selects the items of a request in a loaded capture and
// builds the response: the packet v1 facts of each item and the tables of
// its context.
func packetV2Result(req packetRequestV2, request Request, c capture, prose map[string]packetProse, access map[string]entryAccessDetail, b *budget) (packetResponseV2, error) {
	intake, err := intakeFromCapture(request, c, false, b)
	if err != nil {
		return packetResponseV2{}, err
	}
	homes, err := newHomeIndex(c, prose)
	if err != nil {
		return packetResponseV2{}, err
	}
	selection, err := selectPacketRecords(c, homes, req)
	if err != nil {
		return packetResponseV2{}, err
	}
	result := packetResponseV2{NextCursor: selection.cursor, WithoutItemsOmitted: selection.emptyOmitted}
	var judgments []intakeJudgment
	result.packetResponse, judgments = packetHeader(c, intake)
	result.EntriesWithoutItem = selection.empty
	result.SharedCodeRecorded, result.SharedCodeNotes = c.report.SharedCode != nil, sharedNotes(c.report)
	x := newPacketIndex(c, intake.Holds, judgments)
	for _, record := range selection.records {
		p := x.facts(c.items[record], prose[c.items[record].FindingID])
		if err := b.add(1 + len(p.Evidence) + len(p.ModelAnswers) + len(p.Holds)); err != nil {
			return packetResponseV2{}, err
		}
		result.Packets = append(result.Packets, p)
	}
	result.AnswerMeanings = responseAnswerMeanings(result.Packets)
	err = newPacketContext(x, homes, access, selection).fill(&result, b)
	if selection.access != nil {
		result.SharedCodeNotes = append(result.SharedCodeNotes, accessLineNote)
	}
	result.SharedCodeNotes = append(result.SharedCodeNotes, registrationNotes(result.Registrations)...)
	return result, err
}

// readPacketRequestV2 checks the form of the selector, then the capture, so
// each error names the first thing that is wrong. No text repeats a value of
// the request.
func readPacketRequestV2(raw []byte, b *budget) (packetRequestV2, Request, error) {
	var req packetRequestV2
	var capture Request
	if err := strictJSON(raw, &req, b); err != nil {
		return req, capture, err
	}
	if err := checkExactKeys(raw, reflect.TypeFor[packetRequestV2](), true); err != nil {
		return req, capture, err
	}
	key, ids, given := req.selector()
	if given != 1 {
		return req, capture, errors.New("invalid_schema: select with exactly one of work_ids, entry_ids, card_ids, registration_ids or protection_ids")
	}
	if len(ids) == 0 || len(ids) > maxPacketItems {
		return req, capture, fmt.Errorf("size_limit: %s: give 1 to %d IDs", key, maxPacketItems)
	}
	if !sortedSet(ids) {
		return req, capture, fmt.Errorf("invalid_schema: %s: IDs must be sorted and distinct", key)
	}
	capture, err := readPacketCapture(req.Capture, b)
	return req, capture, err
}

// selectPacketRecords returns what a request selects. A selection by card or by line comes
// in pages.
func selectPacketRecords(c capture, h *homeIndex, req packetRequestV2) (packetSelection, error) {
	key, ids, _ := req.selector()
	out := packetSelection{empty: []string{}}
	switch key {
	case "work_ids":
		for n, id := range ids {
			record, ok := slices.BinarySearchFunc(c.items, id, func(item Item, id string) int { return strings.Compare(item.WorkID, id) })
			if !ok {
				return out, fmt.Errorf("invalid_schema: work_ids: unknown work item at index %d", n)
			}
			out.records = append(out.records, record)
		}
	case "entry_ids":
		wanted := map[string]bool{}
		for n, id := range ids {
			if _, ok := c.index.entries[id]; !ok {
				return out, fmt.Errorf("invalid_schema: entry_ids: unknown entry at index %d", n)
			}
			wanted[id] = true
		}
		out.takeEntries(c, wanted)
	case "card_ids":
		if !h.recorded {
			return out, errors.New("invalid_schema: card_ids: this report records no cards for this build")
		}
		for n, id := range ids {
			item, ok := h.items[recordHome{item: repairCard, id: id}]
			if !ok {
				return out, fmt.Errorf("invalid_schema: card_ids: unknown card at index %d", n)
			}
			out.records = append(out.records, h.repair[item].records...)
		}
		return out.page(c, key, ids, req.Cursor)
	case "registration_ids":
		if err := out.takeRegistrations(c, ids); err != nil {
			return out, err
		}
		return out.page(c, key, ids, req.Cursor)
	case "protection_ids":
		if err := out.takeAccessLines(c, ids); err != nil {
			return out, err
		}
		if req.Cursor != nil { // the first page names the entries without a record
			out.empty = []string{}
		}
		return out.page(c, key, ids, req.Cursor)
	}
	if len(out.records) > maxPacketItems {
		return out, fmt.Errorf("size_limit: %s: the selection holds %d items; at most %d can be selected", key, len(out.records), maxPacketItems)
	}
	if req.Cursor != nil {
		return out, errors.New("invalid_schema: cursor: only card_ids, registration_ids and protection_ids are paged")
	}
	return out, nil
}

// takeEntries adds every record of the wanted entries, and names those that have none.
func (s *packetSelection) takeEntries(c capture, wanted map[string]bool) {
	found := map[string]bool{}
	for record, item := range c.items {
		if wanted[item.EntryID] {
			s.records = append(s.records, record)
			found[item.EntryID] = true
		}
	}
	for _, id := range slices.Sorted(maps.Keys(wanted)) {
		if !found[id] {
			s.empty = append(s.empty, id)
		}
	}
}

func encodePacketV2(result packetResponseV2, limit int) ([]byte, error) {
	b := &responseBuffer{limit: limit}
	b.add(`{"answer_meanings":`)
	b.value(result.AnswerMeanings)
	field := func(name string, v any) {
		b.add(`,"` + name + `":`)
		b.value(v)
	}
	responseTable(b, "applications", result.Applications)
	field("binding", result.Binding)
	responseTable(b, "cards", result.Cards)
	field("cards_recorded", result.CardsRecorded)
	field("context_complete", result.ContextComplete)
	responseTable(b, "entries", result.Entries)
	field("entries_without_items", result.EntriesWithoutItem)
	if result.WithoutItemsOmitted != nil {
		field("entries_without_items_omitted", *result.WithoutItemsOmitted)
	}
	responseTable(b, "functions", result.Functions)
	field("functions_recorded", result.FunctionsRecorded)
	responseTable(b, "groups", result.Groups)
	responseTable(b, "hold_triggers", result.HoldTriggers)
	field("holds", result.Holds)
	field("judgment_ledger", result.JudgmentLedger)
	field("kind", "packet")
	responseTable(b, "locations", result.Locations)
	responseTable(b, "members", result.Members)
	field("next_cursor", result.NextCursor)
	responseTable(b, "objects", result.Objects)
	responseTable(b, "packets", result.Items)
	field("path_base", result.PathBase)
	field("pins", result.Pins)
	responseTable(b, "places", result.Places)
	responseTable(b, "protections", result.Protections)
	responseTable(b, "registration_context", result.RegistrationContext)
	responseTable(b, "registrations", result.Registrations)
	field("registrations_omitted", result.RegistrationsOmitted)
	responseTable(b, "repair_order", result.RepairOrder)
	field("schema", packetSchemaV2)
	responseTable(b, "setting_groups", result.SettingGroups)
	field("shared_code_notes", result.SharedCodeNotes)
	field("shared_code_recorded", result.SharedCodeRecorded)
	responseTable(b, "sites", result.Sites)
	field("unassessed", result.Unassessed)
	b.add("}\n")
	if b.err != nil && strings.HasPrefix(b.err.Error(), "size_limit:") {
		return nil, errors.New("size_limit: packet response exceeds limit")
	}
	if b.err != nil {
		return nil, errors.New("invalid_schema: cannot encode packet")
	}
	return b.body.Bytes(), nil
}

// responseTable writes one table of a response, null when the report does
// not record it.
func responseTable[T any](b *responseBuffer, name string, rows []T) {
	b.add(`,"` + name + `":`)
	if rows == nil {
		b.add("null")
		return
	}
	responseRows(b, rows)
}

// page cuts a selection to the page that a cursor names, the first without one, and gives
// the cursor of the page after it.
func (s packetSelection) page(c capture, key string, ids []string, cursor *string) (packetSelection, error) {
	slices.Sort(s.records)
	selection := selectionDigest(key, ids)
	start := 0
	if cursor != nil {
		var last string
		at, found := 0, false
		if decodeCursor(*cursor, "c1", c.findingsDigest, selection, &last) {
			at, found = slices.BinarySearchFunc(s.records, last, func(n int, id string) int { return strings.Compare(c.items[n].WorkID, id) })
		}
		if !found || at+1 >= len(s.records) {
			return s, errForeignCursor
		}
		start = at + 1
	}
	if s.records = s.records[start:]; len(s.records) > maxPacketItems {
		s.records = s.records[:maxPacketItems]
		next := encodeCursor("c1", c.findingsDigest, selection, c.items[s.records[maxPacketItems-1]].WorkID)
		s.cursor = &next
	}
	return s, nil
}

var errForeignCursor = errors.New("invalid_schema: cursor belongs to another report or selection")

func selectionDigest(key string, values []string) string {
	raw, _ := json.Marshal(append([]string{key}, values...))
	return digest(raw)
}

// encodeCursor names a place in one list of one report. It holds no secret
// and no state: it is the position after the last row given.
func encodeCursor(version, findings, selection string, last ...any) string {
	raw, _ := json.Marshal(append([]any{version, findings, selection}, last...))
	return base64.RawURLEncoding.EncodeToString(raw)
}

// decodeCursor reads the position of a cursor into last. It is false for
// anything but a cursor of this report and selection as encodeCursor writes
// it.
func decodeCursor(cursor, version, findings, selection string, last ...any) bool {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return false
	}
	var parts []json.RawMessage
	if json.Unmarshal(raw, &parts) != nil || len(parts) != 3+len(last) {
		return false
	}
	values := make([]any, len(last))
	for n, v := range last {
		if json.Unmarshal(parts[3+n], v) != nil {
			return false
		}
		values[n] = reflect.ValueOf(v).Elem().Interface()
	}
	return encodeCursor(version, findings, selection, values...) == cursor
}
