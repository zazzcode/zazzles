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
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// Size limits of the bundle files a reader accepts, the same the audit's own readers apply.
const (
	RunLimit      = 16 << 20
	FindingsLimit = 64 << 20
	// RemediationLimit admits an indented companion whose compact form is within 64 MiB.
	RemediationLimit = 256 << 20
	// InputsLimit bounds the candidate inputs, compressed and decompressed.
	InputsLimit       = 256 << 20
	DependenciesLimit = 16 << 20
	UsageLimit        = 1 << 20
	// ContextLimit bounds the saved comparison capture.
	ContextLimit = 4 << 20
	// InventoryLimit bounds a project's inventory.
	InventoryLimit = inventory.MaxSize
	// RemediationPlanLimit bounds remediation-plan.json.
	RemediationPlanLimit = remediationplan.FileLimit
)

// Results of a file check.
const (
	ResultValid   = "valid"
	ResultLegacy  = "valid-legacy"
	ResultInvalid = "invalid"
	ResultAbsent  = "absent"
)

// Files reads the files of one bundle directory, named by slash paths relative to it.
type Files interface {
	// Read returns a regular file's bytes, or an error when the file is missing (wrapping
	// fs.ErrNotExist), is not a regular file inside the bundle, or exceeds limit bytes.
	Read(name string, limit int64) ([]byte, error)
	// Exists reports whether the bundle has an entry of that name, of any type, so that a
	// link or special file in a file's place is read, and reported, rather than skipped.
	Exists(name string) bool
}

// RootFiles reads a bundle directory through os.Root: no path or symbolic link leads outside
// the directory, a symbolic link is never read, and every read is bounded.
type RootFiles struct{ root *os.Root }

// OpenRoot opens a bundle directory for bounded reading.
func OpenRoot(dir string) (*RootFiles, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &RootFiles{root: root}, nil
}

// Close releases the directory.
func (r *RootFiles) Close() error { return r.root.Close() }

// Read implements Files.
func (r *RootFiles) Read(name string, limit int64) ([]byte, error) {
	local := filepath.FromSlash(name)
	info, err := r.root.Lstat(local)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%s is missing: %w", name, fs.ErrNotExist)
		}
		return nil, fmt.Errorf("%s cannot be read inside the bundle", name)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file inside the bundle", name)
	}
	if info.Size() > limit {
		return nil, fmt.Errorf("%s exceeds its %d-byte limit", name, limit)
	}
	f, err := r.root.Open(local)
	if err != nil {
		return nil, fmt.Errorf("%s cannot be read inside the bundle", name)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, fmt.Errorf("%s cannot be read inside the bundle", name)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s exceeds its %d-byte limit", name, limit)
	}
	return data, nil
}

// Exists implements Files.
func (r *RootFiles) Exists(name string) bool {
	_, err := r.root.Lstat(filepath.FromSlash(name))
	return err == nil
}

// BundleBase returns the bundle directory for a directory that is the bundle or its raw/
// child, and whether a raw/run.json was found.
func BundleBase(dir string) (string, bool) {
	if info, err := os.Lstat(filepath.Join(dir, "raw", "run.json")); err == nil && info.Mode().IsRegular() {
		return dir, true
	}
	if info, err := os.Lstat(filepath.Join(dir, "run.json")); err == nil && info.Mode().IsRegular() && filepath.Base(dir) == "raw" {
		return filepath.Dir(dir), true
	}
	return dir, false
}

// FileResult is the check of one bundle file, or of one dependencies.jsonl line.
type FileResult struct {
	File   string
	Schema string
	Mode   Mode
	Result string
	// Line is the 1-based dependencies.jsonl line of an invalid record, else 0.
	Line int
	// Reason is the code of a record-line rule beyond the schema: record_over_cap,
	// duplicate_id or invalid_utf8.
	Reason string
	Err    error
}

// Reasons a dependencies.jsonl line breaks a rule the schema cannot express.
const (
	ReasonOverCap     = "record_over_cap"
	ReasonDuplicateID = "duplicate_id"
	ReasonInvalidUTF8 = "invalid_utf8"
)

// RecordLines splits dependencies.jsonl into its lines.
func RecordLines(data []byte) [][]byte {
	if len(data) == 0 {
		return nil
	}
	return bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n"))
}

// RecordProblems names, by 1-based line, each record line that holds invalid UTF-8, exceeds
// the dependency record size limits or repeats the ID of an earlier line.
func RecordProblems(lines [][]byte) map[int]string {
	problems := map[int]string{}
	seen := map[string]bool{}
	for i, line := range lines {
		var record struct {
			ID string `json:"id"`
		}
		switch {
		case !utf8.Valid(line):
			problems[i+1] = ReasonInvalidUTF8
		case DependencyRecordOverCap(line):
			problems[i+1] = ReasonOverCap
		case json.Unmarshal(line, &record) == nil && record.ID != "":
			if seen[record.ID] {
				problems[i+1] = ReasonDuplicateID
			}
			seen[record.ID] = true
		}
	}
	return problems
}

// ProblemText describes a record-line reason code.
func ProblemText(reason string) string {
	switch reason {
	case ReasonOverCap:
		return "record exceeds the dependency record size limits"
	case ReasonDuplicateID:
		return "record repeats the ID of an earlier line"
	}
	return "record is not valid UTF-8"
}

// ValidateBundle validates every JSON document of a bundle directory (or its raw/ child) in
// the mode its run.json selects, and returns that mode and the first failure.
func ValidateBundle(dir string, evaluator int) (Mode, error) {
	base, found := BundleBase(dir)
	if !found {
		return Current, errors.New("no raw/run.json in the bundle")
	}
	files, err := OpenRoot(base)
	if err != nil {
		return Current, err
	}
	defer files.Close()
	mode, results, err := CheckBundle(files, evaluator)
	if err != nil {
		return mode, err
	}
	for _, r := range results {
		if r.Result == ResultInvalid {
			label := r.File
			if r.Line > 0 {
				label += " line " + strconv.Itoa(r.Line)
			}
			return mode, fmt.Errorf("%s: %w", label, r.Err)
		}
	}
	return mode, nil
}

// CheckBundle checks raw/run.json, the findings, the remediation companion, the decompressed
// candidate inputs, every inventory.json and usage.json, the runtime schedule snapshot run.json holds inline and
// every dependencies.jsonl line in the mode run.json selects. A file the bundle does not record
// and does not hold is absent. The error is set only when raw/run.json cannot be read.
func CheckBundle(files Files, evaluator int) (Mode, []FileResult, error) {
	run, err := files.Read("raw/run.json", RunLimit)
	if err != nil {
		return Current, nil, err
	}
	mode := ModeFor(run, evaluator)
	if files.Exists("raw/remediation.json") {
		mode = Legacy
	}
	var shape runShape
	_ = json.Unmarshal(run, &shape)
	var results []FileResult
	check := func(name, file string, data []byte, line int) FileResult {
		r := FileResult{File: file, Schema: name, Mode: mode, Result: ResultValid, Line: line}
		if mode == Legacy {
			r.Result = ResultLegacy
		}
		if err := Validate(name, data, mode); err != nil {
			r.Result, r.Err = ResultInvalid, err
		}
		return r
	}
	failed := func(name, file string, err error) FileResult {
		return FileResult{File: file, Schema: name, Mode: mode, Result: ResultInvalid, Err: err}
	}
	absent := func(name, file string) FileResult {
		return FileResult{File: file, Schema: name, Mode: mode, Result: ResultAbsent}
	}
	readChecked := func(name, file string, limit int64) {
		data, err := files.Read(file, limit)
		if err != nil {
			results = append(results, failed(name, file, err))
			return
		}
		results = append(results, check(name, file, data, 0))
	}
	runResult := check(Run, "raw/run.json", run, 0)
	if r := shape.RuntimeSchedules; r != nil && runResult.Result != ResultInvalid && len(r.Snapshot) > 0 {
		// The inline runtime schedule snapshot follows its own schema, reported with run.json.
		if err := Validate(RuntimeSchedules, r.Snapshot, mode); err != nil {
			var at *Error
			if errors.As(err, &at) {
				err = &Error{"/runtime_schedules/snapshot" + at.Pointer, at.Message}
			}
			runResult.Result, runResult.Err = ResultInvalid, err
		}
	}
	if r := shape.SupportDates; r != nil && runResult.Result != ResultInvalid && len(r.Snapshot) > 0 {
		// The inline support date snapshot follows its own schema, reported with run.json.
		if err := Validate(SupportDates, r.Snapshot, mode); err != nil {
			var at *Error
			if errors.As(err, &at) {
				err = &Error{"/support_dates/snapshot" + at.Pointer, at.Message}
			}
			runResult.Result, runResult.Err = ResultInvalid, err
		}
	}
	if r := shape.RuntimeLifecycle; len(r) > 0 && runResult.Result != ResultInvalid {
		// The inline runtime lifecycle object follows its own schema, reported with run.json.
		if err := Validate(RuntimeLifecycle, r, mode); err != nil {
			var at *Error
			if errors.As(err, &at) {
				err = &Error{"/runtime_lifecycle" + at.Pointer, at.Message}
			}
			runResult.Result, runResult.Err = ResultInvalid, err
		}
	}
	results = append(results, runResult)

	findings := firstExisting(files, "findings.json", "raw/enrichment.json")
	if shape.AdvisoryEvidence != nil {
		findings = firstExisting(files, "findings.json", shape.AdvisoryEvidence.Path)
	}
	if findings == "" {
		results = append(results, absent(Findings, "findings.json"))
	} else {
		readChecked(Findings, findings, FindingsLimit)
	}

	if shape.Remediation != nil && shape.Remediation.Path != "" {
		file := firstExisting(files, shape.Remediation.Path, path.Join("raw", shape.Remediation.Path))
		if file == "" {
			results = append(results, failed(Remediation, shape.Remediation.Path, errors.New("remediation companion is missing")))
		} else {
			readChecked(Remediation, file, RemediationLimit)
		}
	} else {
		results = append(results, absent(Remediation, "remediation.json"))
	}

	if input := shape.CandidateInputs; input != nil {
		data, err := files.Read(input.Path, InputsLimit)
		if err == nil && strings.HasSuffix(input.Path, ".gz") {
			data, err = DecompressInputs(data)
		}
		if err != nil {
			results = append(results, failed(CandidateInputs, input.Path, err))
		} else {
			results = append(results, check(CandidateInputs, input.Path, data, 0))
		}
	} else {
		results = append(results, absent(CandidateInputs, "raw/remediation-inputs.json.gz"))
	}

	for _, p := range shape.Projects {
		if p.Inventory != nil {
			readChecked(Inventory, p.Inventory.Path, InventoryLimit)
		}
		if p.UsageEvidence != nil {
			readChecked(Usage, p.UsageEvidence.Path, UsageLimit)
		}
	}
	if c := shape.ComparisonContext; c != nil {
		readChecked(ComparisonContext, c.Path, ContextLimit)
	}

	records := "dependencies.jsonl"
	if shape.Dependencies != nil {
		records = shape.Dependencies.Path
	}
	if shape.Dependencies == nil && !files.Exists(records) {
		results = append(results, absent(Dependency, records))
		return mode, results, nil
	}
	data, err := files.Read(records, DependenciesLimit)
	if err != nil {
		return mode, append(results, failed(Dependency, records, err)), nil
	}
	invalid := false
	lines := RecordLines(data)
	problems := RecordProblems(lines)
	for i, line := range lines {
		if reason := problems[i+1]; reason != "" {
			results = append(results, FileResult{File: records, Schema: Dependency, Mode: mode, Result: ResultInvalid, Line: i + 1,
				Reason: reason, Err: errors.New(ProblemText(reason))})
			invalid = true
			continue
		}
		if r := check(Dependency, records, line, i+1); r.Result == ResultInvalid {
			results, invalid = append(results, r), true
		}
	}
	if !invalid {
		r := FileResult{File: records, Schema: Dependency, Mode: mode, Result: ResultValid}
		if mode == Legacy {
			r.Result = ResultLegacy
		}
		results = append(results, r)
	}
	return mode, results, nil
}

// DecompressInputs decompresses gzip-compressed candidate inputs within InputsLimit.
func DecompressInputs(data []byte) ([]byte, error) {
	plain, err := Gunzip(data, InputsLimit, false)
	if err != nil {
		return nil, errors.New("candidate inputs are unreadable or exceed their limit")
	}
	return plain, nil
}

// Gunzip decompresses data within limit bytes. A first pass counts the decompressed bytes
// through a reader that stops at limit+1 and buffers nothing, so a stream past the limit is
// refused before any of it is held; a second pass fills one buffer of the exact size. single
// accepts one gzip member and refuses trailing data.
func Gunzip(data []byte, limit int64, single bool) ([]byte, error) {
	open := func() (*gzip.Reader, *bytes.Reader, error) {
		source := bytes.NewReader(data)
		reader, err := gzip.NewReader(source)
		if err != nil {
			return nil, nil, err
		}
		reader.Multistream(!single)
		return reader, source, nil
	}
	reader, source, err := open()
	if err != nil {
		return nil, err
	}
	n, err := io.Copy(io.Discard, io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, err
	}
	if n > limit {
		return nil, errors.New("compressed evidence exceeds its size limit")
	}
	// bytes.Reader is a ByteReader, so gzip reads no further than the member's end.
	if single && source.Len() != 0 {
		return nil, errors.New("compressed evidence has trailing data")
	}
	if err := reader.Close(); err != nil {
		return nil, err
	}
	if reader, _, err = open(); err != nil {
		return nil, err
	}
	plain := make([]byte, n)
	if _, err := io.ReadFull(reader, plain); err != nil {
		return nil, err
	}
	return plain, reader.Close()
}

func firstExisting(files Files, names ...string) string {
	for _, name := range names {
		if files.Exists(name) {
			return name
		}
	}
	return ""
}
