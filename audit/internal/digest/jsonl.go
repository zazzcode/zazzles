package digest

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// FileLimit bounds the bytes of dependencies.jsonl a reader accepts.
const FileLimit = 16 << 20

// Encode writes one compact JSON object per record, each followed by a newline.
func Encode(records []Record) ([]byte, error) {
	var out bytes.Buffer
	for _, r := range records {
		line, err := EncodeRecord(r)
		if err != nil {
			return nil, err
		}
		out.Write(line)
		out.WriteByte('\n')
	}
	return out.Bytes(), nil
}

// EncodeRecord writes one record compactly, without HTML escaping and without the newline.
func EncodeRecord(r Record) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(r); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// Decode reads dependencies.jsonl: every line one record of this schema, no unknown field.
func Decode(data []byte) ([]Record, error) {
	if len(data) > FileLimit {
		return nil, errors.New("dependencies.jsonl exceeds its size limit")
	}
	var records []Record
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), schema.MemberRecordLimit+schema.SupportRecordLimit+1)
	for n := 1; scanner.Scan(); n++ {
		line := scanner.Bytes()
		if schema.DependencyRecordOverCap(line) {
			return nil, fmt.Errorf("dependencies.jsonl line %d exceeds the dependency record size limits", n)
		}
		decoder := json.NewDecoder(bytes.NewReader(line))
		decoder.DisallowUnknownFields()
		var r Record
		if err := decoder.Decode(&r); err != nil || decoder.Decode(new(any)) != io.EOF || r.Schema != Schema {
			return nil, fmt.Errorf("dependencies.jsonl line %d is not a %s record", n, Schema)
		}
		records = append(records, r)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(data) > 0 && data[len(data)-1] != '\n' {
		return nil, errors.New("dependencies.jsonl does not end with a newline")
	}
	return records, nil
}
