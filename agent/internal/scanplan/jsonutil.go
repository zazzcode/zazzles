package scanplan

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const maxPlanFileBytes = 32 << 20

// decodeStrictJSON decodes a single JSON object into dst while rejecting
// duplicate object keys, trailing tokens, and unknown fields.
func decodeStrictJSON(data []byte, dst any) error {
	if len(data) > maxPlanFileBytes {
		return fmt.Errorf("JSON file exceeds %d-byte limit", maxPlanFileBytes)
	}
	if !json.Valid(data) {
		return errors.New("not a valid JSON document")
	}
	if err := checkDuplicateKeys(data); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("unexpected trailing JSON data")
	}
	return nil
}

func checkDuplicateKeys(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	return scanJSONValue(dec, "")
}

func scanJSONValue(dec *json.Decoder, place string) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	d, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	switch d {
	case '{':
		seen := map[string]bool{}
		for dec.More() {
			kTok, err := dec.Token()
			if err != nil {
				return err
			}
			key, ok := kTok.(string)
			if !ok {
				return errors.New("expected string key in JSON object")
			}
			child := key
			if place != "" {
				child = place + "/" + key
			}
			if seen[key] {
				return fmt.Errorf("%q is given twice", child)
			}
			seen[key] = true
			if err := scanJSONValue(dec, child); err != nil {
				return err
			}
		}
		_, err := dec.Token()
		return err
	case '[':
		for i := 0; dec.More(); i++ {
			if err := scanJSONValue(dec, fmt.Sprintf("%s/%d", place, i)); err != nil {
				return err
			}
		}
		_, err := dec.Token()
		return err
	}
	return nil
}

func marshalIndentedJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// writeAtomicReplace writes data to a temp file beside dest and atomically
// renames it over dest so interrupted writes never corrupt the existing file.
func writeAtomicReplace(dest string, data []byte) error {
	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".scanplan-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dest); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// LoadPlan reads and strictly decodes remediation-plan.json from plansDir,
// returning both the parsed Plan and its exact raw bytes for SHA-256 checks.
func LoadPlan(plansDir string) (Plan, []byte, error) {
	path := filepath.Join(plansDir, PlanFileName)
	data, err := readRegularFile(path)
	if err != nil {
		return Plan{}, nil, err
	}
	var p Plan
	if err := decodeStrictJSON(data, &p); err != nil {
		return Plan{}, nil, fmt.Errorf("invalid %s: %w", PlanFileName, err)
	}
	if p.Schema != PlanSchema {
		return Plan{}, nil, fmt.Errorf("%s has schema %q, want %q", PlanFileName, p.Schema, PlanSchema)
	}
	return p, data, nil
}

func readRegularFile(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%s is a symlink", filepath.Base(path))
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", filepath.Base(path))
	}
	return os.ReadFile(path)
}
