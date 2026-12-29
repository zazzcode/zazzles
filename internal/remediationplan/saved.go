package remediationplan

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// FileLimit bounds the bytes of a saved record. It guards a reader against a wrong file. Encode
// and Decode both keep it, so nothing is written that no reader takes.
const FileLimit = 16 << 20

// versionForm is the form of a version of the schema. Any other text is not repeated in an error,
// because it can be anything that somebody wrote into the file.
var versionForm = regexp.MustCompile(`^zazzles\.audit\.remediation-plan/v[1-9][0-9]{0,8}$`)

// keyForm is the form of every key of a record. Go's decoder also takes a key in another case for a
// field. Such a key has a character that this form does not allow, so it is found without a list
// of the fields.
var keyForm = regexp.MustCompile(`^[a-z0-9_]+$`)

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

// DoubledKeyError is returned for a file in which one object has a key twice. Its readers would not
// agree on what it says: one takes the first value, one the last, and Go merges two objects.
type DoubledKeyError struct{ File, Place string }

func (e *DoubledKeyError) Error() string {
	return fmt.Sprintf("%s: %q is given twice", e.File, e.Place)
}

// RefuseDoubledKey gives a DoubledKeyError when an object of data, which is the content of file, has a
// key twice.
func RefuseDoubledKey(file string, data []byte) error {
	return newKeyReader(file, data).value()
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

// Decode reads a saved record. A file in which a key is given twice is refused first, whatever it
// is. Then Decode reads the version, then the algorithm, then the whole record, so a file of a later
// build is named as such although it can hold fields and words that this build does not know. In a
// record of this build an unknown field is refused, and so is one that differs from a field only in
// the case of its letters.
func Decode(data []byte) (Record, error) {
	if len(data) > FileLimit {
		return Record{}, fmt.Errorf("remediation-plan.json exceeds its %d-byte limit", FileLimit)
	}
	if !json.Valid(data) {
		return Record{}, errors.New("remediation-plan.json is not one JSON document")
	}
	keys := newKeyReader("remediation-plan.json", data)
	if err := keys.value(); err != nil {
		return Record{}, err
	}
	// The keys of a map are exact, those of a struct are not.
	var head map[string]json.RawMessage
	var schema string
	if json.Unmarshal(data, &head) != nil || json.Unmarshal(head["schema"], &schema) != nil || !versionForm.MatchString(schema) {
		return Record{}, errors.New("remediation-plan.json names no version of its schema")
	}
	if schema != Schema {
		return Record{}, &OtherVersionError{Found: schema}
	}
	var algorithm int
	if json.Unmarshal(head["algorithm"], &algorithm) != nil || algorithm < 1 {
		return Record{}, errors.New("remediation-plan.json names no algorithm")
	}
	if algorithm != Algorithm {
		return Record{}, &OtherAlgorithmError{Found: algorithm}
	}
	if keys.foreign != "" {
		return Record{}, fmt.Errorf("remediation-plan.json: %q is no field of %s", keys.foreign, Schema)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var r Record
	if err := cmp.Or(decoder.Decode(&r), refuseNull(data)); err != nil {
		return Record{}, fmt.Errorf("remediation-plan.json is not a record of %s: %w", Schema, err)
	}
	return r, nil
}

// keyReader reads the keys of a document from its tokens, where each one stands as it is written. A
// decoded value would not do: it keeps one of two equal keys, and hides the other with all it holds.
type keyReader struct {
	file   string // the name for an error
	tokens *json.Decoder
	at     []string // the keys and list positions that lead to the value that is read
	// foreign is the place of the first key that no field of a record can have, "" when there is none.
	foreign string
}

func newKeyReader(file string, data []byte) *keyReader {
	r := &keyReader{file: file, tokens: json.NewDecoder(bytes.NewReader(data))}
	r.tokens.UseNumber() // A number is not read here, so none is out of range.
	return r
}

// value reads one value with everything in it, and ends at a key that its object already has.
func (r *keyReader) value() error {
	token, err := r.tokens.Token()
	if err != nil {
		return err
	}
	switch token {
	case json.Delim('{'):
		seen := map[string]bool{}
		for r.tokens.More() {
			token, err := r.tokens.Token()
			if err != nil {
				return err
			}
			key, _ := token.(string)
			r.at = append(r.at, key)
			if seen[key] {
				return &DoubledKeyError{File: r.file, Place: r.place()}
			}
			seen[key] = true
			if r.foreign == "" && !keyForm.MatchString(key) {
				r.foreign = r.place()
			}
			if err := r.value(); err != nil {
				return err
			}
			r.at = r.at[:len(r.at)-1]
		}
	case json.Delim('['):
		for i := 0; r.tokens.More(); i++ {
			r.at = append(r.at, strconv.Itoa(i))
			if err := r.value(); err != nil {
				return err
			}
			r.at = r.at[:len(r.at)-1]
		}
	default:
		return nil
	}
	_, err = r.tokens.Token() // the end of the object or the list
	return err
}

func (r *keyReader) place() string { return "/" + strings.Join(r.at, "/") }
