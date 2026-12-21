package codescan

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// SavedItem is what the review log copies from one item of a saved
// scan-packet response (spec 04, 4.3). Fields the packet does not hold are nil.
type SavedItem struct {
	WorkID         string
	FindingID      string
	Status         string
	Kind           string
	FindingsSHA256 string
	ScannerSHA256  *string
	EntryKind      *string
	EntryMethod    *string
	EntryPath      *string
	EntrySource    *string
	OperationName  *string
	OperationPath  *string
	OperationStart int
	OperationEnd   int
	OperationSHA   *string
	Strategy       json.RawMessage
	ModelAnswers   json.RawMessage
	Title          *string
}

// ReadSavedPacket reads one scan-packet response that an agent saved and
// returns the named items in request order, or every item when ids is empty.
// It changes nothing and accepts this build's two packet schemas. Only packets
// holds items; the context of a v2 response is never one.
func ReadSavedPacket(path string, ids []string) ([]SavedItem, error) {
	raw, err := readBoundedRequest(path, maxResponse)
	if err != nil {
		return nil, err
	}
	if err := uniqueJSON(raw, new(budget)); err != nil {
		return nil, err
	}
	var doc savedPacketV1
	if requestSchema(raw) == packetSchemaV2 {
		doc, _, err = readSavedPacketV2(raw)
	} else {
		err = decodeSavedPacket(raw, &doc)
	}
	if err != nil {
		return nil, err
	}
	if !oneOf(doc.Schema, packetSchema, packetSchemaV2) || doc.Kind != "packet" || !isHex(doc.Pins.FindingsSHA256, 64) {
		return nil, errors.New("invalid_schema: not a saved scan-packet response")
	}
	byWork := map[string]SavedItem{}
	var all []SavedItem
	for _, p := range doc.Packets {
		if p.WorkID == "" || p.FindingID == "" || p.Kind == "" || p.Status == "" {
			return nil, errors.New("invalid_schema: saved packet item without IDs, kind or status")
		}
		if _, dup := byWork[p.WorkID]; dup {
			return nil, errors.New("invalid_schema: duplicate work ID in saved packet")
		}
		item := savedItem(p, doc.Pins)
		byWork[p.WorkID] = item
		all = append(all, item)
	}
	if len(ids) == 0 {
		return all, nil
	}
	out := make([]SavedItem, 0, len(ids))
	for _, id := range ids {
		item, ok := byWork[id]
		if !ok {
			return nil, errors.New("invalid_schema: work ID not in saved packet")
		}
		out = append(out, item)
	}
	return out, nil
}

type savedPacketV1 struct {
	Schema  string        `json:"schema"`
	Kind    string        `json:"kind"`
	Pins    Pins          `json:"pins"`
	Packets []savedPacket `json:"packets"`
}

func decodeSavedPacket(raw []byte, doc any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	if err := d.Decode(doc); err != nil {
		return errors.New("invalid_schema: saved packet fields or types are invalid")
	}
	if _, err := d.Token(); err != io.EOF {
		return errors.New("invalid_schema: trailing data after saved packet")
	}
	return nil
}

// savedPacket reads only what the log copies. Other members are ignored, so
// the reader follows additive packet changes.
type savedPacket struct {
	WorkID    string          `json:"work_id"`
	FindingID string          `json:"finding_id"`
	Status    string          `json:"status"`
	Kind      string          `json:"kind"`
	Entry     descriptorEntry `json:"entry"`
	Operation struct {
		Name     *string   `json:"name"`
		Location *location `json:"location"`
	} `json:"operation"`
	Finding struct {
		Title    *string `json:"title"`
		Strategy *struct {
			Primary *string           `json:"primary"`
			Also    []string          `json:"also"`
			Basis   *string           `json:"basis"`
			Matched map[string]string `json:"matched"`
		} `json:"strategy"`
	} `json:"finding"`
	ModelAnswers []struct {
		Question string `json:"question"`
		Answer   string `json:"answer"`
	} `json:"model_answers"`
}

func savedItem(p savedPacket, pins Pins) SavedItem {
	s := SavedItem{WorkID: p.WorkID, FindingID: p.FindingID, Status: p.Status, Kind: p.Kind,
		FindingsSHA256: pins.FindingsSHA256, ScannerSHA256: pins.ScannerSHA256,
		EntryKind: p.Entry.Kind, EntryMethod: p.Entry.Method, EntryPath: p.Entry.Path, EntrySource: p.Entry.SourcePath,
		OperationName: p.Operation.Name, Title: p.Finding.Title}
	if l := p.Operation.Location; l != nil {
		s.OperationPath, s.OperationStart, s.OperationEnd, s.OperationSHA = &l.Path, l.StartLine, l.EndLine, l.SHA256
	}
	if p.Finding.Strategy != nil {
		s.Strategy, _ = json.Marshal(p.Finding.Strategy)
	}
	s.ModelAnswers = json.RawMessage("[]")
	if len(p.ModelAnswers) > 0 {
		s.ModelAnswers, _ = json.Marshal(p.ModelAnswers)
	}
	return s
}

// savedPacketV2 reads what the log copies and what the response says about
// those items in its other tables.
type savedPacketV2 struct {
	savedPacketV1
	Packets []struct {
		savedPacket
		packetCheckAnswer
		EntryID         string    `json:"entry_id"`
		AssessmentState string    `json:"assessment_state"`
		Home            savedHome `json:"home"`
		Operation       struct {
			Name     *string `json:"name"`
			Location *int    `json:"location"`
		} `json:"operation"`
		// Holds and Triggers are pointers, so a missing or null list stays
		// apart from an empty one: the writer always writes both.
		Holds *[]struct {
			Triggers *[]json.RawMessage `json:"triggers"`
		} `json:"holds"`
	} `json:"packets"`
	// HoldTriggers keeps each row raw: a response of an older build has no
	// table, and its rows are checked, not read.
	HoldTriggers *[]json.RawMessage `json:"hold_triggers"`
	Entries      []descriptorEntry  `json:"entries"`
	Locations    []location         `json:"locations"`
	Members      []struct {
		packetCheckAnswer
		WorkID   string `json:"work_id"`
		EntryID  string `json:"entry_id"`
		Status   string `json:"status"`
		Selected bool   `json:"selected"`
	} `json:"members"`
	Protections []packetProtection `json:"protections"`
	RepairOrder *[]savedRepairRow  `json:"repair_order"`
}

// savedRepairRow is one row of a saved repair_order. ImpactEntries keeps
// the raw value, so an absent key, null and a number stay apart.
type savedRepairRow struct {
	Kind          string          `json:"kind"`
	ID            string          `json:"id"`
	Rank          int             `json:"repair_rank"`
	Worst         string          `json:"worst"`
	EntriesActive *int            `json:"entries_active"`
	EntriesTotal  *int            `json:"entries_total"`
	ImpactEntries json.RawMessage `json:"impact_entries"`
	EntryID       *string         `json:"entry_id"`
	WorkIDs       []string        `json:"work_ids"`
}

// SavedRepair is one row of the repair order of a saved packet v2
// response, as planning reads it: the whole item's rank, worst outcome and
// impact, and the work IDs of the item that the response holds.
type SavedRepair struct {
	Kind, ID      string
	Rank          int
	Worst         string
	EntriesActive *int
	EntriesTotal  *int
	ImpactEntries *int
	WorkIDs       []string
}

var errSavedImpact = errors.New("invalid_schema: a saved repair row has an invalid impact_entries")

// ReadSavedRepairOrder reads the repair order of one saved scan-packet v2
// response for planning. It checks what a standalone response can show
// (checkRepairOrder: the rows against the one order of repair, their own
// counts and impacts, and the records they hold): no rank or impact is
// guessed. A response of an older build is refused before that, for its
// missing hold_triggers (checkHoldTriggers). Omitted members and the exact rank over the whole report need the bound
// capture. No command calls it yet; the review log applies the same row
// checks through ReadSavedPacket.
func ReadSavedRepairOrder(path string) ([]SavedRepair, error) {
	raw, err := readBoundedRequest(path, maxResponse)
	if err != nil {
		return nil, err
	}
	if err := uniqueJSON(raw, new(budget)); err != nil {
		return nil, err
	}
	if requestSchema(raw) != packetSchemaV2 {
		return nil, errors.New("invalid_schema: not a saved scan-packet v2 response")
	}
	doc, rows, err := readSavedPacketV2(raw)
	if err != nil {
		return nil, err
	}
	if doc.Kind != "packet" || !isHex(doc.Pins.FindingsSHA256, 64) {
		return nil, errors.New("invalid_schema: not a saved scan-packet response")
	}
	return rows, nil
}

// The refusals of a saved repair_order, each with its own words.
var (
	errSavedRowKind    = errors.New("invalid_schema: a saved repair row has an unknown kind")
	errSavedRowID      = errors.New("invalid_schema: a saved repair row has no ID")
	errSavedRowRank    = errors.New("invalid_schema: a saved repair row has a rank below 1")
	errSavedRowOutcome = errors.New("invalid_schema: a saved repair row has an unknown outcome")
	errSavedRowTwice   = errors.New("invalid_schema: a home stands in two saved repair rows")
	errSavedRowRanks   = errors.New("invalid_schema: saved repair rows are not in ascending rank order")
	errSavedRowOrder   = errors.New("invalid_schema: saved repair rows are not in the order of repair")
	errSavedRowRoute   = errors.New("invalid_schema: a saved route row is not the row of its one entry")
	errSavedRowCounts  = errors.New("invalid_schema: a saved repair row has invalid entry counts")
	errSavedRowEmpty   = errors.New("invalid_schema: a saved repair row holds no work ID")
	errSavedRowWork    = errors.New("invalid_schema: a work ID stands in two saved repair rows")
	errSavedRowMember  = errors.New("invalid_schema: a saved repair row holds a work ID that is no member")
	errSavedRowBelow   = errors.New("invalid_schema: a saved repair row's worst outcome is below one of its records")
	errSavedNoRow      = errors.New("invalid_schema: a saved member stands in no repair row")
	errSavedHome       = errors.New("invalid_schema: a saved packet item's home is not its repair row")
)

// checkRepairOrder checks the saved repair_order against itself, the one
// order of repair and the response. A row carries all the comparator reads
// (kind, ID, worst outcome and impact), and a partial response keeps the
// order of the whole report, so neighbouring rows must stand in the order
// of scanmeaning.CompareRepairHomes, with strictly ascending ranks (a
// partial response may skip ranks). Each row has possible entry counts and
// an impact inside its bound (scanmeaning.CheckImpact); only a setting has
// an unrecorded reach. The rows and the members hold the same work IDs,
// each once; a row's worst outcome is no lower than a record it holds, and
// each item's home is its row. A response without repair_order and a row
// without impact_entries are refused: the writer always writes both, and
// an older build's response never comes this far (checkHoldTriggers).
func (doc *savedPacketV2) checkRepairOrder() ([]SavedRepair, error) {
	if doc.RepairOrder == nil || *doc.RepairOrder == nil {
		return nil, errSavedNoRepairOrder
	}
	rows := []SavedRepair{}
	rowOf := map[string]int{}
	type home struct{ kind, id string }
	homes := map[home]bool{}
	worst := make([]scanmeaning.Outcome, len(*doc.RepairOrder))
	ranked := make([]scanmeaning.RepairHome, len(*doc.RepairOrder))
	for n, r := range *doc.RepairOrder {
		o, known := scanmeaning.OutcomeByKey(r.Worst)
		switch {
		case !oneOf(r.Kind, repairSetting, repairCard, repairRoute):
			return nil, errSavedRowKind
		case r.ID == "":
			return nil, errSavedRowID
		case r.Rank < 1:
			return nil, errSavedRowRank
		case !known:
			return nil, errSavedRowOutcome
		case homes[home{r.Kind, r.ID}]:
			return nil, errSavedRowTwice
		case n > 0 && r.Rank <= (*doc.RepairOrder)[n-1].Rank:
			return nil, errSavedRowRanks
		case len(r.WorkIDs) == 0:
			return nil, errSavedRowEmpty
		}
		if err := checkSavedReach(r); err != nil {
			return nil, err
		}
		homes[home{r.Kind, r.ID}], worst[n] = true, o
		for _, w := range r.WorkIDs {
			if _, dup := rowOf[w]; dup {
				return nil, errSavedRowWork
			}
			rowOf[w] = n
		}
		var impact *int
		switch {
		case r.ImpactEntries == nil:
			return nil, errSavedImpact
		case string(r.ImpactEntries) == "null":
		default:
			var v int
			if json.Unmarshal(r.ImpactEntries, &v) != nil {
				return nil, errSavedImpact
			}
			impact = &v
		}
		if scanmeaning.CheckImpact(o, impact, r.EntriesActive, r.EntriesTotal) != nil {
			return nil, errSavedImpact
		}
		ranked[n] = scanmeaning.RepairHome{Kind: r.Kind, ID: r.ID, Worst: o, ImpactKnown: impact != nil}
		if impact != nil {
			ranked[n].Impact = *impact
		}
		rows = append(rows, SavedRepair{Kind: r.Kind, ID: r.ID, Rank: r.Rank, Worst: r.Worst, EntriesActive: r.EntriesActive,
			EntriesTotal: r.EntriesTotal, ImpactEntries: impact, WorkIDs: r.WorkIDs})
	}
	for n := 1; n < len(ranked); n++ {
		if scanmeaning.CompareRepairHomes(ranked[n-1], ranked[n]) >= 0 {
			return nil, errSavedRowOrder
		}
	}
	for _, m := range doc.Members {
		n, ok := rowOf[m.WorkID]
		if !ok {
			return nil, errSavedNoRow
		}
		if o := savedOutcome(m.Status); scanmeaning.Worst(worst[n], o) != worst[n] {
			return nil, errSavedRowBelow
		}
	}
	if len(rowOf) != len(doc.Members) {
		return nil, errSavedRowMember
	}
	// Every item is a member (items), so it has a row.
	for _, p := range doc.Packets {
		r := (*doc.RepairOrder)[rowOf[p.WorkID]]
		if kind, id := p.Home.item(); kind != r.Kind || id != r.ID {
			return nil, errSavedHome
		}
	}
	return rows, nil
}

// checkSavedReach checks the entry counts of a saved repair row: both or
// neither, never negative, no more active entries than entries. A reach
// that is not recorded (neither count) belongs to a setting only, and a
// route row is the row of its one entry.
func checkSavedReach(r savedRepairRow) error {
	active, total := r.EntriesActive, r.EntriesTotal
	switch {
	case (active == nil) != (total == nil), active == nil && r.Kind != repairSetting:
		return errSavedRowCounts
	case active != nil && (*active < 0 || *active > *total):
		return errSavedRowCounts
	case r.Kind == repairRoute && (r.EntryID == nil || *r.EntryID != r.ID || *total != 1):
		return errSavedRowRoute
	}
	return nil
}

// savedHome is the home of a saved packet item.
type savedHome struct {
	Kind      string `json:"kind"`
	SettingID string `json:"setting_id"`
	CardID    string `json:"card_id"`
	EntryID   string `json:"entry_id"`
}

// item is the kind and ID of the repair row of a home.
func (h savedHome) item() (string, string) {
	switch h.Kind {
	case "settings":
		return repairSetting, h.SettingID
	case "shared":
		return repairCard, h.CardID
	}
	return repairRoute, h.EntryID
}

// readSavedPacketV2 resolves the entry and the operation of each item and
// returns the items as packet v1 holds them, with the checked repair
// order. It refuses a response of an older build (checkHoldTriggers, first)
// and one whose tables and items do not agree.
func readSavedPacketV2(raw []byte) (savedPacketV1, []SavedRepair, error) {
	var doc savedPacketV2
	if err := decodeSavedPacket(raw, &doc); err != nil {
		return savedPacketV1{}, nil, err
	}
	if err := doc.checkHoldTriggers(); err != nil {
		return savedPacketV1{}, nil, err
	}
	out, err := doc.items()
	if err != nil {
		return out, nil, err
	}
	rows, err := doc.checkRepairOrder()
	return out, rows, err
}

// items resolves the items of a saved v2 response.
func (doc *savedPacketV2) items() (savedPacketV1, error) {
	out := savedPacketV1{Schema: doc.Schema, Kind: doc.Kind, Pins: doc.Pins}
	entries := make(map[string]descriptorEntry, len(doc.Entries))
	for _, e := range doc.Entries {
		if _, dup := entries[e.ID]; dup || e.ID == "" {
			return out, errors.New("invalid_schema: duplicate or empty entry ID in saved packet")
		}
		entries[e.ID] = e
	}
	members := make(map[string]int, len(doc.Members))
	selected := 0
	for n, m := range doc.Members {
		if _, dup := members[m.WorkID]; dup {
			return out, errors.New("invalid_schema: duplicate work ID in saved packet")
		}
		if _, known := entries[m.EntryID]; !known {
			return out, errors.New("invalid_schema: saved packet names an entry that it does not hold")
		}
		if _, with := scanmeaning.AnswerWords(m.Answer, savedOutcome(m.Status)); with != m.WithStatus {
			return out, errSavedAnswer
		}
		members[m.WorkID] = n
		if m.Selected {
			selected++
		}
	}
	for _, p := range doc.Packets {
		item := p.savedPacket
		entry, known := entries[p.EntryID]
		if !known {
			return out, errors.New("invalid_schema: saved packet names an entry that it does not hold")
		}
		n, listed := members[p.WorkID]
		if !listed || !doc.Members[n].Selected || doc.Members[n].EntryID != p.EntryID || doc.Members[n].Status != p.Status {
			return out, errors.New("invalid_schema: a saved packet item and its member row differ")
		}
		if !reflect.DeepEqual(doc.Members[n].packetCheckAnswer, p.packetCheckAnswer) {
			return out, errSavedAnswer
		}
		answer, source := scanmeaning.ProtectionAnswer(p.AssessmentState, str(p.Saved), savedOutcome(p.Status))
		if _, with := scanmeaning.AnswerWords(answer, savedOutcome(p.Status)); answer != p.Answer || source != str(p.Source) || with != p.WithStatus {
			return out, errSavedAnswer
		}
		item.Entry, item.Operation.Name, item.Operation.Location = entry, p.Operation.Name, nil
		if at := p.Operation.Location; at != nil {
			if *at < 0 || *at >= len(doc.Locations) {
				return out, errors.New("invalid_schema: saved packet names a location that it does not hold")
			}
			item.Operation.Location = &doc.Locations[*at]
		}
		out.Packets = append(out.Packets, item)
	}
	if selected > len(doc.Packets) {
		return out, errors.New("invalid_schema: saved packet selects a member without its item")
	}
	for _, p := range doc.Protections {
		if p.ID != protectionID(p.Path, p.SHA256, p.StartByte, p.EndByte) {
			return out, errors.New("invalid_schema: a saved protection ID differs from its line")
		}
	}
	return out, nil
}

var errSavedAnswer = errors.New("invalid_schema: a saved check answer differs from its saved word")

// The refusals of a saved hold_triggers table, each with its own words.
var (
	errSavedNoRepairOrder  = errors.New("invalid_schema: a saved packet has no repair_order")
	errSavedNoHoldTriggers = errors.New("invalid_schema: this saved packet has no hold_triggers; request scan-packet again from its bound capture")
	errSavedHoldList       = errors.New("invalid_schema: a saved packet item has no list of holds, or a hold no list of triggers")
	errSavedHoldPosition   = errors.New("invalid_schema: a saved hold names a trigger that the packet does not hold")
	errSavedHoldUnused     = errors.New("invalid_schema: a saved hold trigger belongs to no hold")
	errSavedHoldTwice      = errors.New("invalid_schema: a hold trigger stands twice in the saved packet")
	errSavedHoldIncomplete = errors.New("invalid_schema: a saved hold trigger is incomplete")
)

// checkHoldTriggers checks the one table of hold triggers before any other
// table: a response without it is of an older build and is not read. Each
// item has its list of holds and each hold its list of triggers. Each
// position of a hold is a whole number that names a row, every row is named,
// is an object with a trigger, a meaning and a to_verify list, and stands
// once. Rows are equal when their values are, whatever the order of keys.
// The review log copies no hold field, so nothing else is read.
func (doc *savedPacketV2) checkHoldTriggers() error {
	if doc.HoldTriggers == nil || *doc.HoldTriggers == nil {
		return errSavedNoHoldTriggers
	}
	rows := *doc.HoldTriggers
	named := make([]bool, len(rows))
	for _, p := range doc.Packets {
		if p.Holds == nil || *p.Holds == nil {
			return errSavedHoldList
		}
		for _, h := range *p.Holds {
			if h.Triggers == nil || *h.Triggers == nil {
				return errSavedHoldList
			}
			for _, raw := range *h.Triggers {
				var at int
				if json.Unmarshal(raw, &at) != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) || at < 0 || at >= len(rows) {
					return errSavedHoldPosition
				}
				named[at] = true
			}
		}
	}
	seen := make(map[string]bool, len(rows))
	for n, raw := range rows {
		var row struct {
			Trigger  *string   `json:"trigger"`
			Meaning  *string   `json:"meaning"`
			ToVerify *[]string `json:"to_verify"`
		}
		var value any
		if json.Unmarshal(raw, &row) != nil || row.Trigger == nil || row.Meaning == nil || row.ToVerify == nil ||
			json.Unmarshal(raw, &value) != nil {
			return errSavedHoldIncomplete
		}
		key, err := canonical(value)
		if err != nil {
			return errSavedHoldIncomplete
		}
		if seen[string(key)] {
			return errSavedHoldTwice
		}
		seen[string(key)] = true
		if !named[n] {
			return errSavedHoldUnused
		}
	}
	return nil
}

// savedOutcome is the outcome of a saved status. A packet holds no record
// type; the reader of a report requires the one that belongs to the status.
func savedOutcome(status string) scanmeaning.Outcome {
	o, _, _ := scanmeaning.FinalStatus(status)
	return o
}
