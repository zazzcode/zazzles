package codescan

import (
	"encoding/json"
	"errors"
)

// packetProse holds the scanner-authored finding text. It is decoded apart
// from scanFinding so the intake reader accepts exactly what it did before.
type packetProse struct {
	TypeIDs         json.RawMessage `json:"type_ids"`
	Title           json.RawMessage `json:"title"`
	Summary         json.RawMessage `json:"summary"`
	Validation      json.RawMessage `json:"input_validation"`
	Protection      json.RawMessage `json:"use_protection"`
	Uncertainty     json.RawMessage `json:"uncertainty"`
	Recommendations json.RawMessage `json:"recommendations"`
}

type packetFinding struct {
	Title          *string               `json:"title"`
	Summary        *string               `json:"summary"`
	Validation     *string               `json:"input_validation"`
	Protection     *string               `json:"use_protection"`
	Uncertainty    *string               `json:"uncertainty"`
	Recommendation *packetRecommendation `json:"recommendation"`
	Strategy       *packetStrategy       `json:"strategy"`
}

type packetRecommendation struct {
	Title         *string  `json:"title"`
	Actions       []string `json:"actions"`
	ExampleStatus *string  `json:"example_status"`
	Example       *string  `json:"illustrative_example"`
}

// entryAccessDetail holds the recorded access facts of an entry that the
// intake reader does not type.
type entryAccessDetail struct {
	Roles      json.RawMessage `json:"roles"`
	Gaps       json.RawMessage `json:"gaps"`
	RejectsAll json.RawMessage `json:"rejects_all"`
}

// loadCaptureForPacket loads a capture and the prose of each finding from the
// same validated findings bytes.
func loadCaptureForPacket(path string, b *budget) (capture, map[string]packetProse, error) {
	c, prose, _, err := loadCaptureWithAccess(path, b)
	return c, prose, err
}

// loadCaptureWithAccess also returns the access detail of each entry, read in
// the same pass as the prose.
func loadCaptureWithAccess(path string, b *budget) (capture, map[string]packetProse, map[string]entryAccessDetail, error) {
	c, raw, err := loadCaptureBytes(path, b)
	if err != nil {
		return c, nil, nil, err
	}
	var doc struct {
		Findings []struct {
			ID string `json:"id"`
			packetProse
		} `json:"findings"`
		Entries []struct {
			ID     string            `json:"id"`
			Access entryAccessDetail `json:"access"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return c, nil, nil, errors.New("invalid_schema: findings fields are malformed")
	}
	prose := make(map[string]packetProse, len(doc.Findings))
	for _, f := range doc.Findings {
		prose[f.ID] = f.packetProse
	}
	access := make(map[string]entryAccessDetail, len(doc.Entries))
	for _, e := range doc.Entries {
		access[e.ID] = e.Access
	}
	return c, prose, access, nil
}

func proseText(raw json.RawMessage) *string {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	if s, ok := v.(string); ok {
		return &s
	}
	return nil
}

// proseList is nil unless the saved value is an array of strings.
func proseList(raw json.RawMessage) []string {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	values, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		s, ok := value.(string)
		if !ok {
			return nil
		}
		out = append(out, s)
	}
	return out
}

func (p packetProse) finding() packetFinding {
	f := packetFinding{Title: proseText(p.Title), Summary: proseText(p.Summary), Validation: proseText(p.Validation),
		Protection: proseText(p.Protection), Uncertainty: proseText(p.Uncertainty)}
	var object map[string]json.RawMessage
	if json.Unmarshal(p.Recommendations, &object) == nil && object != nil {
		f.Recommendation = &packetRecommendation{Title: proseText(object["title"]), Actions: proseList(object["actions"]),
			ExampleStatus: proseText(object["example_status"]), Example: proseText(object["illustrative_example"])}
	}
	return f
}
