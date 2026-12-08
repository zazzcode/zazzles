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
	Err  error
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
// candidate inputs, every usage.json and every dependencies.jsonl line in the mode run.json
// selects. A file the bundle does not record and does not hold is absent. The error is set
// only when raw/run.json cannot be read.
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
	results = append(results, check(Run, "raw/run.json", run, 0))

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
		if p.UsageEvidence != nil {
			readChecked(Usage, p.UsageEvidence.Path, UsageLimit)
		}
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
	for i, line := range bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n")) {
		if len(data) == 0 {
			break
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
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	plain, err := io.ReadAll(io.LimitReader(reader, InputsLimit+1))
	if err != nil || len(plain) > InputsLimit {
		return nil, errors.New("candidate inputs are unreadable or exceed their limit")
	}
	return plain, nil
}

func firstExisting(files Files, names ...string) string {
	for _, name := range names {
		if files.Exists(name) {
			return name
		}
	}
	return ""
}
