package codescan

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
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
	// PacketFindings holds the finding IDs of every item of the saved packet.
	PacketFindings map[string]bool
}

// ReadSavedPacket reads one scan-packet response that an agent saved and
// returns the named items in request order, or every item when ids is empty.
// It changes nothing and accepts only this build's packet schema.
func ReadSavedPacket(path string, ids []string) ([]SavedItem, error) {
	raw, err := readBoundedRequest(path, maxResponse)
	if err != nil {
		return nil, err
	}
	if err := uniqueJSON(raw, new(budget)); err != nil {
		return nil, err
	}
	var doc struct {
		Schema  string        `json:"schema"`
		Kind    string        `json:"kind"`
		Pins    Pins          `json:"pins"`
		Packets []savedPacket `json:"packets"`
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	if err := d.Decode(&doc); err != nil {
		return nil, errors.New("invalid_schema: saved packet fields or types are invalid")
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, errors.New("invalid_schema: trailing data after saved packet")
	}
	if doc.Schema != packetSchema || doc.Kind != "packet" || !isHex(doc.Pins.FindingsSHA256, 64) {
		return nil, errors.New("invalid_schema: not a saved scan-packet response")
	}
	byWork := map[string]SavedItem{}
	var all []SavedItem
	findings := map[string]bool{}
	for _, p := range doc.Packets {
		findings[p.FindingID] = true
	}
	for _, p := range doc.Packets {
		if p.WorkID == "" || p.FindingID == "" || p.Kind == "" || p.Status == "" {
			return nil, errors.New("invalid_schema: saved packet item without IDs, kind or status")
		}
		if _, dup := byWork[p.WorkID]; dup {
			return nil, errors.New("invalid_schema: duplicate work ID in saved packet")
		}
		item := savedItem(p, doc.Pins)
		item.PacketFindings = findings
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
		OperationName: p.Operation.Name}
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
