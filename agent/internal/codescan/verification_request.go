package codescan

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"unicode/utf8"
)

// VerificationSchema identifies a scan verification request or receipt.
const VerificationSchema = "zazzles.agent.scan-verification/v1"

// VerificationRequest binds a capture chain to private retained evidence.
type VerificationRequest struct {
	Schema           string    `json:"schema"`
	Mode             string    `json:"mode"`
	RepositoryID     string    `json:"repository_id"`
	Captures         []Request `json:"captures"`
	WorkIDs          []string  `json:"work_ids,omitempty"`
	CatalogDir       string    `json:"catalog_dir,omitempty"`
	ObjectiveRef     string    `json:"objective_ref,omitempty"`
	CaptureRefs      []string  `json:"capture_refs,omitempty"`
	RelationshipRefs []string  `json:"relationship_refs,omitempty"`
	BehaviorRefs     []string  `json:"behavior_refs,omitempty"`
	DependencyRefs   []string  `json:"dependency_refs,omitempty"`
	DispositionRefs  []string  `json:"disposition_refs,omitempty"`
	HistoryRefs      []string  `json:"history_refs,omitempty"`
}

func readVerificationRequest(path string, b *budget) (VerificationRequest, error) {
	var req VerificationRequest
	raw, err := readEvidenceRequest(path)
	if err != nil {
		return req, err
	}
	if err := scanVerificationRequest(raw, b); err != nil {
		return req, err
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&req); err != nil {
		return req, errors.New("invalid_schema: request fields or types are invalid")
	}
	if err := checkExactKeys(raw, reflect.TypeFor[VerificationRequest](), true); err != nil {
		return req, err
	}
	return req, nil
}

// Scan the envelope before decoding so an oversized captures array cannot allocate
// a typed chain. Nested members retain the shared JSON depth and relation checks.
func scanVerificationRequest(raw []byte, b *budget) error {
	if !utf8.Valid(raw) || !json.Valid(raw) || !pairedJSONSurrogates(raw) {
		return errors.New("invalid_json: malformed document")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if opening, _ := d.Token(); opening != json.Delim('{') {
		return errors.New("invalid_schema: invalid verification request")
	}
	seen := map[string]bool{}
	for d.More() {
		token, _ := d.Token()
		key := foldedKey(token.(string))
		if seen[key] {
			return errors.New("invalid_json: duplicate or aliased key")
		}
		seen[key] = true
		if key == foldedKey("captures") {
			if err := scanVerificationCaptures(d, b); err != nil {
				return err
			}
			continue
		}
		if err := jsonValue(d, b, 1); err != nil {
			return err
		}
	}
	return nil
}

func scanVerificationCaptures(d *json.Decoder, b *budget) error {
	if opening, _ := d.Token(); opening != json.Delim('[') {
		return errors.New("invalid_schema: verification captures must be an array")
	}
	for n := 0; d.More(); n++ {
		if n == maxCaptures {
			return errors.New("size_limit: verification capture chain exceeds limit")
		}
		if err := b.add(1); err != nil {
			return err
		}
		if err := jsonValue(d, b, 2); err != nil {
			return err
		}
	}
	_, err := d.Token()
	return err
}

func validateVerificationRequest(req VerificationRequest, b *budget) error {
	if req.Schema != VerificationSchema || !oneOf(req.Mode, "batch", "final", "change") || !safeLabel(req.RepositoryID, 256) ||
		len(req.Captures) < 2 || strings.IndexByte(req.CatalogDir, 0) >= 0 || req.ObjectiveRef != "" && !isHex(req.ObjectiveRef, 64) {
		return errors.New("invalid_schema: invalid verification request")
	}
	if len(req.Captures) > maxCaptures {
		return errors.New("size_limit: verification capture chain exceeds limit")
	}
	if req.CaptureRefs != nil && len(req.CaptureRefs) != len(req.Captures) {
		return errors.New("invalid_schema: verification references must match capture chain length")
	}
	if req.WorkIDs != nil && (len(req.WorkIDs) == 0 || !sortedSet(req.WorkIDs) || req.Mode != "batch") {
		return errors.New("invalid_schema: verification selection requires ordered batch work IDs")
	}
	if err := b.add(len(req.WorkIDs)); err != nil {
		return err
	}
	for _, id := range req.WorkIDs {
		if !validWorkID(id) {
			return errors.New("invalid_schema: invalid verification work ID")
		}
	}
	seenRuns := make(map[string]Pins, len(req.Captures))
	for i, capture := range req.Captures {
		if err := validateComparisonBinding(capture); err != nil {
			return err
		}
		if capture.RepositoryID != req.RepositoryID {
			return errors.New("invalid_reference: verification capture belongs to another repository")
		}
		if _, exists := seenRuns[capture.RunID]; exists {
			return errors.New("invalid_reference: duplicate verification execution")
		}
		seenRuns[capture.RunID] = requestPins(capture)
		if i > 0 {
			if err := validateComparisonRequest(verificationPair(req.Captures[i-1], capture)); err != nil {
				return err
			}
		}
	}
	for _, capture := range req.Captures {
		if err := b.add(len(capture.CarryForward)); err != nil {
			return err
		}
		for _, carry := range capture.CarryForward {
			if carry.Origin.RunID == nil {
				continue
			}
			if known, ok := seenRuns[*carry.Origin.RunID]; ok && !sameRunPins(known, carry.Origin) {
				return errors.New("invalid_reference: verification carry conflicts with retained run")
			}
			seenRuns[*carry.Origin.RunID] = carry.Origin
		}
	}
	return validateVerificationRefs(req, b)
}

func validateVerificationRefs(req VerificationRequest, b *budget) error {
	seen := map[string]bool{}
	for _, set := range []struct {
		values []string
		sorted bool
	}{
		{req.CaptureRefs, false}, {req.HistoryRefs, false}, {req.BehaviorRefs, true}, {req.DependencyRefs, true},
		{req.DispositionRefs, true}, {req.RelationshipRefs, true},
	} {
		if err := b.add(len(set.values)); err != nil {
			return err
		}
		if set.sorted && set.values != nil && !sortedSet(set.values) {
			return errors.New("invalid_reference: verification reference sets must be ordered")
		}
		for _, ref := range set.values {
			if !isHex(ref, 64) || seen[ref] {
				return errors.New("invalid_reference: malformed or duplicate verification reference")
			}
			seen[ref] = true
		}
	}
	return nil
}

func requestPins(c Request) Pins {
	return Pins{RunID: nonempty(c.RunID), RepositoryID: nonempty(c.RepositoryID), Revision: nonempty(c.Revision),
		Tree: nonempty(c.Tree), FindingsSHA256: c.FindingsSHA256, ManifestSHA256: nonempty(c.ManifestSHA256),
		ScannerSHA256: nonempty(c.ScannerSHA256), ScopeSHA256: nonempty(c.ScopeSHA256), InputsSHA256: nonempty(c.InputsSHA256),
		ObjectiveSHA256: nonempty(c.ObjectiveSHA256)}
}

func verificationPair(before, after Request) RequestPair {
	return RequestPair{Schema: ComparisonSchema, Before: before, After: after}
}

type verificationRelationship struct {
	Kind          string              `json:"kind"`
	BeforeRef     string              `json:"before_ref"`
	AfterRef      string              `json:"after_ref"`
	Relationships []Relationship      `json:"relationships"`
	Review        *RelationshipReview `json:"relationship_review"`
}

type verificationPairKey struct{ before, after int }

func verificationPairs(req VerificationRequest, c *verificationCatalog) (map[verificationPairKey]RequestPair, []Hold, error) {
	pairs := make(map[verificationPairKey]RequestPair, len(req.RelationshipRefs))
	position := make(map[string]int, len(req.CaptureRefs))
	for n, ref := range req.CaptureRefs {
		position[ref] = n
	}
	var holds []Hold
	for _, ref := range req.RelationshipRefs {
		var record verificationRelationship
		ok, err := c.read(ref, "relationship", &record)
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			holds = append(holds, Hold{ref, "relationship_review_unavailable"})
			continue
		}
		before, left := position[record.BeforeRef]
		after, right := position[record.AfterRef]
		key := verificationPairKey{before, after}
		if !left || !right || before >= after || record.Review == nil || len(record.Relationships) == 0 {
			return nil, nil, errors.New("invalid_reference: relationship refers to an invalid capture pair")
		}
		if _, exists := pairs[key]; exists {
			return nil, nil, errors.New("invalid_reference: duplicate relationship review for a capture pair")
		}
		pair := verificationPair(req.Captures[before], req.Captures[after])
		pair.Relationships, pair.RelationshipReview = record.Relationships, record.Review
		if err := validateComparisonRequest(pair); err != nil {
			return nil, nil, err
		}
		pairs[key] = pair
	}
	return pairs, holds, nil
}
