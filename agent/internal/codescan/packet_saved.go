package codescan

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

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
		doc, err = readSavedPacketV2(raw)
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
		EntryID         string `json:"entry_id"`
		AssessmentState string `json:"assessment_state"`
		Operation       struct {
			Name     *string `json:"name"`
			Location *int    `json:"location"`
		} `json:"operation"`
	} `json:"packets"`
	Entries   []descriptorEntry `json:"entries"`
	Locations []location        `json:"locations"`
	Members   []struct {
		packetCheckAnswer
		WorkID   string `json:"work_id"`
		EntryID  string `json:"entry_id"`
		Status   string `json:"status"`
		Selected bool   `json:"selected"`
	} `json:"members"`
	Protections []packetProtection `json:"protections"`
}

// readSavedPacketV2 resolves the entry and the operation of each item and
// returns the items as packet v1 holds them. It refuses a response whose
// tables and items do not agree.
func readSavedPacketV2(raw []byte) (savedPacketV1, error) {
	var doc savedPacketV2
	if err := decodeSavedPacket(raw, &doc); err != nil {
		return savedPacketV1{}, err
	}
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

// savedOutcome is the outcome of a saved status. A packet holds no record
// type; the reader of a report requires the one that belongs to the status.
func savedOutcome(status string) scanmeaning.Outcome {
	record := "analysis"
	switch status {
	case "confirmed_vulnerability", "poor_practice":
		record = "finding"
	case "protected_for_claim":
		record = "protection"
	}
	return scanmeaning.OutcomeOf(record, status)
}
