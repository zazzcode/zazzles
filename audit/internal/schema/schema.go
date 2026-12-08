// Package schema loads the embedded JSON Schemas of the audit bundle files and validates
// documents against them with a validator for a fixed keyword subset.
package schema

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	files "github.com/zazzcode/zazzles/audit/schema"
)

// The schema files, one per JSON document a bundle holds.
const (
	Findings        = "zazzles.audit.v1.schema.json"
	Remediation     = "zazzles.audit.remediation.v1.schema.json"
	Run             = "zazzles.audit.run.v1.schema.json"
	CandidateInputs = "zazzles.audit.candidate-inputs.v1.schema.json"
	Dependency      = "zazzles.audit.dependency.v1.schema.json"
	Usage           = "zazzles.audit.usage.v1.schema.json"
)

// identifiers maps each document's `schema` value to its schema file.
var identifiers = map[string]string{
	"zazzles.audit/v1":                  Findings,
	"zazzles.audit.remediation/v1":      Remediation,
	"zazzles.audit.run/v1":              Run,
	"zazzles.audit.candidate-inputs/v1": CandidateInputs,
	"zazzles.audit.dependency/v1":       Dependency,
	"zazzles.audit.usage/v1":            Usage,
}

// inputLimit bounds the decompressed candidate inputs, as the audit itself does.
const inputLimit = 256 << 20

// ForIdentifier returns the schema file of a document's `schema` value.
func ForIdentifier(identifier string) (string, bool) {
	name, ok := identifiers[identifier]
	return name, ok
}

// Names lists the embedded schema files in byte order.
func Names() []string {
	entries, _ := fs.ReadDir(files.Files, ".")
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	slices.Sort(names)
	return names
}

// Raw returns the bytes of an embedded schema file.
func Raw(name string) ([]byte, error) { return fs.ReadFile(files.Files, name) }

var (
	compiled   = map[string]*Schema{}
	compiledMu sync.Mutex
)

// Load compiles an embedded schema once.
func Load(name string) (*Schema, error) {
	compiledMu.Lock()
	defer compiledMu.Unlock()
	if s := compiled[name]; s != nil {
		return s, nil
	}
	data, err := Raw(name)
	if err != nil {
		return nil, err
	}
	s, err := Compile(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	compiled[name] = s
	return s, nil
}

// Validate checks a document against the named embedded schema.
func Validate(name string, document []byte, mode Mode) error {
	s, err := Load(name)
	if err != nil {
		return err
	}
	return s.Validate(document, mode)
}

// runShape is the part of raw/run.json that selects the validation mode and the files.
type runShape struct {
	AdvisoryEvidence *struct {
		Path string `json:"path"`
	} `json:"advisory_evidence"`
	CandidateInputs *struct {
		Path string `json:"path"`
	} `json:"candidate_inputs"`
	Remediation *struct {
		Path string `json:"path"`
	} `json:"remediation"`
	CandidateEvaluationVersion *int `json:"candidate_evaluation_version"`
	Dependencies               *struct {
		Path string `json:"path"`
	} `json:"dependencies"`
	Projects []struct {
		UsageEvidence *struct {
			Path string `json:"path"`
		} `json:"usage_evidence"`
	} `json:"projects"`
}

// ModeFor chooses the mode from a bundle's own run.json: current when the layout is the
// single-copy one and the evaluator is the given one or absent, else legacy.
func ModeFor(run []byte, evaluator int) Mode {
	var shape runShape
	if json.Unmarshal(run, &shape) != nil || oldLayout(shape) {
		return Legacy
	}
	if v := shape.CandidateEvaluationVersion; v != nil && *v != evaluator {
		return Legacy
	}
	return Current
}

func oldLayout(shape runShape) bool {
	return shape.AdvisoryEvidence != nil && shape.AdvisoryEvidence.Path == "raw/enrichment.json" ||
		shape.CandidateInputs != nil && !strings.HasSuffix(shape.CandidateInputs.Path, ".gz")
}

// ValidateBundle validates every JSON document of a bundle directory (or its raw/ child) in
// the mode its run.json selects, and returns that mode.
func ValidateBundle(dir string, evaluator int) (Mode, error) {
	base := dir
	if _, err := os.Stat(filepath.Join(dir, "raw", "run.json")); err != nil {
		if _, rawErr := os.Stat(filepath.Join(dir, "run.json")); rawErr != nil {
			return Current, errors.New("no raw/run.json in the bundle")
		}
		base = filepath.Dir(dir)
	}
	run, err := os.ReadFile(filepath.Join(base, "raw", "run.json"))
	if err != nil {
		return Current, err
	}
	mode := ModeFor(run, evaluator)
	if _, err := os.Stat(filepath.Join(base, "raw", "remediation.json")); err == nil {
		mode = Legacy
	}
	var shape runShape
	_ = json.Unmarshal(run, &shape)
	check := func(name, file string, data []byte) error {
		if err := Validate(name, data, mode); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		return nil
	}
	if err := check(Run, "raw/run.json", run); err != nil {
		return mode, err
	}
	findings := firstExisting(base, "findings.json", "raw/enrichment.json")
	if shape.AdvisoryEvidence != nil {
		findings = firstExisting(base, "findings.json", shape.AdvisoryEvidence.Path)
	}
	if findings != "" {
		data, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(findings)))
		if err != nil {
			return mode, err
		}
		if err := check(Findings, findings, data); err != nil {
			return mode, err
		}
	}
	if shape.Remediation != nil && shape.Remediation.Path != "" {
		file := firstExisting(base, shape.Remediation.Path, path.Join("raw", shape.Remediation.Path))
		if file == "" {
			return mode, errors.New("remediation companion is missing")
		}
		data, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(file)))
		if err != nil {
			return mode, err
		}
		if err := check(Remediation, file, data); err != nil {
			return mode, err
		}
	}
	if input := shape.CandidateInputs; input != nil {
		data, err := ReadInputs(filepath.Join(base, filepath.FromSlash(input.Path)))
		if err != nil {
			return mode, err
		}
		if err := check(CandidateInputs, input.Path, data); err != nil {
			return mode, err
		}
	}
	if records := shape.Dependencies; records != nil {
		data, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(records.Path)))
		if err != nil {
			return mode, err
		}
		for i, line := range bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n")) {
			if err := check(Dependency, records.Path+" line "+strconv.Itoa(i+1), line); err != nil {
				return mode, err
			}
		}
	}
	for _, p := range shape.Projects {
		if p.UsageEvidence == nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(p.UsageEvidence.Path)))
		if err != nil {
			return mode, err
		}
		if err := check(Usage, p.UsageEvidence.Path, data); err != nil {
			return mode, err
		}
	}
	return mode, nil
}

// ReadInputs reads candidate inputs, decompressing a .gz file within the evidence limit.
func ReadInputs(file string) ([]byte, error) {
	data, err := os.ReadFile(file)
	if err != nil || !strings.HasSuffix(file, ".gz") {
		return data, err
	}
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	plain, err := io.ReadAll(io.LimitReader(reader, inputLimit+1))
	if err != nil || len(plain) > inputLimit {
		return nil, errors.New("candidate inputs are unreadable or exceed their limit")
	}
	return plain, nil
}

func firstExisting(base string, names ...string) string {
	for _, name := range names {
		if info, err := os.Stat(filepath.Join(base, filepath.FromSlash(name))); err == nil && info.Mode().IsRegular() {
			return name
		}
	}
	return ""
}
