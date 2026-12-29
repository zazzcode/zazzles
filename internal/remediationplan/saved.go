package remediationplan

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
)

// FileLimit bounds the bytes of a saved record. It guards a reader against a wrong file. Encode
// and Decode both keep it, so nothing is written that no reader takes.
const FileLimit = 16 << 20

// versionForm is the form of a version of the schema. Any other text is not repeated in an error,
// because it can be anything that somebody wrote into the file.
var versionForm = regexp.MustCompile(`^zazzles\.audit\.remediation-plan/v[1-9][0-9]{0,8}$`)

// OtherVersionError is returned for a record of another version of the schema.
type OtherVersionError struct{ Found string }

func (e *OtherVersionError) Error() string {
	return "remediation-plan.json has schema " + e.Found + "; this build reads " + Schema
}

// OtherAlgorithmError is returned for a record of this schema that other rules made.
type OtherAlgorithmError struct{ Found int }

func (e *OtherAlgorithmError) Error() string {
	return fmt.Sprintf("remediation-plan.json was made by algorithm %d; this build has algorithm %d", e.Found, Algorithm)
}

// Encode gives the bytes of a record: compact JSON in the order of the fields,
// without HTML escaping, with one line feed at the end.
func Encode(r Record) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(r); err != nil {
		return nil, err
	}
	if buf.Len() > FileLimit {
		return nil, fmt.Errorf("the record has %d bytes, over its limit of %d", buf.Len(), FileLimit)
	}
	return buf.Bytes(), nil
}

// Decode reads a saved record. It reads the version first, then the algorithm, then the whole
// record, so a file of a later build is named as such although it can hold fields and words that
// this build does not know. In a record of this build an unknown field is refused.
func Decode(data []byte) (Record, error) {
	if len(data) > FileLimit {
		return Record{}, fmt.Errorf("remediation-plan.json exceeds its %d-byte limit", FileLimit)
	}
	if !json.Valid(data) {
		return Record{}, errors.New("remediation-plan.json is not one JSON document")
	}
	var head struct{ Schema, Algorithm json.RawMessage }
	var schema string
	if json.Unmarshal(data, &head) != nil || json.Unmarshal(head.Schema, &schema) != nil || !versionForm.MatchString(schema) {
		return Record{}, errors.New("remediation-plan.json names no version of its schema")
	}
	if schema != Schema {
		return Record{}, &OtherVersionError{Found: schema}
	}
	var algorithm int
	if json.Unmarshal(head.Algorithm, &algorithm) != nil || algorithm < 1 {
		return Record{}, errors.New("remediation-plan.json names no algorithm")
	}
	if algorithm != Algorithm {
		return Record{}, &OtherAlgorithmError{Found: algorithm}
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var r Record
	if err := decoder.Decode(&r); err != nil {
		return Record{}, fmt.Errorf("remediation-plan.json is not a record of %s: %w", Schema, err)
	}
	return r, nil
}
