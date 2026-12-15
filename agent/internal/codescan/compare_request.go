package codescan

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
)

// ComparisonSchema identifies a read-only revision comparison request or receipt.
const ComparisonSchema = "zazzles.agent.scan-comparison/v1"

const comparisonAlgorithm = "claim/v1"

// RequestPair specifies two independent bindings and an optional work selection.
type RequestPair struct {
	Schema             string              `json:"schema"`
	Before             Request             `json:"before"`
	After              Request             `json:"after"`
	WorkIDs            []string            `json:"work_ids,omitempty"`
	Relationships      []Relationship      `json:"relationships,omitempty"`
	RelationshipReview *RelationshipReview `json:"relationship_review,omitempty"`
}

func readComparisonRequest(path string, b *budget) (RequestPair, error) {
	raw, err := readEvidenceRequest(path)
	if err != nil {
		return RequestPair{}, err
	}
	return decodeComparisonRequest(raw, b)
}

func readEvidenceRequest(path string) ([]byte, error) {
	return readBoundedRequest(path, maxRequest)
}

func readBoundedRequest(path string, limit int) ([]byte, error) {
	dir, name := filepath.Split(filepath.Clean(path))
	if name == "" || name == "." || name == ".." {
		return nil, errors.New("invalid_schema: comparison request filename required")
	}
	if dir == "" {
		dir = "."
	}
	root, _, err := openDirectory(dir)
	if err != nil {
		return nil, errors.New("unsafe_file: comparison request directory is unavailable")
	}
	defer root.Close()
	f, err := readSibling(root, name, limit, nil)
	if err != nil {
		return nil, err
	}
	return f.data, nil
}

func decodeComparisonRequest(raw []byte, b *budget) (RequestPair, error) {
	var req RequestPair
	if err := strictJSON(raw, &req, b); err != nil {
		return req, err
	}
	if err := checkExactKeys(raw, reflect.TypeFor[RequestPair](), true); err != nil {
		return req, err
	}
	var keys struct {
		Review json.RawMessage `json:"relationship_review"`
	}
	if err := json.Unmarshal(raw, &keys); err != nil {
		return req, errors.New("invalid_schema: invalid comparison request")
	}
	if string(keys.Review) == "null" {
		return req, errors.New("invalid_schema: invalid relationship review field")
	}
	return req, nil
}

func validateComparisonRequest(req RequestPair) error {
	if req.Schema != ComparisonSchema || (req.WorkIDs != nil && (len(req.WorkIDs) == 0 || !sortedSet(req.WorkIDs))) ||
		len(req.WorkIDs) > maxReferences || len(req.Relationships) > maxReferences {
		return errors.New("invalid_schema: invalid comparison request or selection")
	}
	for _, id := range req.WorkIDs {
		if !validWorkID(id) {
			return errors.New("invalid_schema: invalid original work ID")
		}
	}
	for _, side := range []Request{req.Before, req.After} {
		if err := validateComparisonBinding(side); err != nil {
			return err
		}
	}
	return validateReviewShape(req.Relationships, req.RelationshipReview)
}

func validateComparisonBinding(req Request) error {
	if req.Mode != "bind" || strings.IndexByte(req.Repository, 0) >= 0 || strings.IndexByte(req.BundleDir, 0) >= 0 {
		return errors.New("invalid_schema: comparison sides require bind requests")
	}
	return validateRequest(req)
}

func validWorkID(id string) bool {
	return strings.HasPrefix(id, "sc-") && isHex(id[len("sc-"):], 64)
}
