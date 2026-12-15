package codescan

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"reflect"
	"strings"
	"unicode"
)

type verificationCatalog struct {
	root    *os.Root
	budget  *budget
	entries map[string]struct{}
	records map[[2]string]catalogRecord
	opaque  map[string]bool
}

type catalogRecord struct {
	value reflect.Value
	kind  string
}

func openVerificationCatalog(dir string, b *budget) (*verificationCatalog, error) {
	catalog := &verificationCatalog{budget: b, entries: map[string]struct{}{},
		records: map[[2]string]catalogRecord{}, opaque: map[string]bool{}}
	root, _, err := openDirectory(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return catalog, nil
	}
	if err != nil {
		return nil, err
	}
	catalog.root = root
	if err := catalog.index(); err != nil {
		catalog.Close()
		return nil, err
	}
	return catalog, nil
}

func (c *verificationCatalog) Close() error {
	if c.root == nil {
		return nil
	}
	return c.root.Close()
}

func (c *verificationCatalog) index() error {
	dir, err := c.root.Open(".")
	if err != nil {
		return errors.New("unsafe_file: cannot list verification catalog")
	}
	defer dir.Close()
	for {
		names, err := dir.Readdirnames(128)
		if e := c.budget.add(len(names)); e != nil {
			return e
		}
		for _, name := range names {
			ref, ok := strings.CutSuffix(name, ".json")
			if ok && isHex(ref, 64) {
				c.entries[ref] = struct{}{}
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return errors.New("unsafe_file: cannot list verification catalog")
		}
	}
}

func (c *verificationCatalog) read(ref, kind string, out any) (bool, error) {
	if err := c.budget.add(1); err != nil {
		return false, err
	}
	target := reflect.ValueOf(out).Elem()
	key := [2]string{ref, kind}
	if record, known := c.records[key]; known {
		if !record.value.IsValid() || record.kind != kind || record.value.Type() != target.Type() {
			return false, nil
		}
		target.Set(record.value)
		return true, nil
	}
	var raw bytes.Buffer
	ok, err := c.readArtifact(ref, &raw, maxRequest)
	if !ok || err != nil {
		c.records[key] = catalogRecord{}
		return false, err
	}
	candidate := reflect.New(target.Type())
	if err := strictJSON(raw.Bytes(), candidate.Interface(), c.budget); err != nil {
		if strings.HasPrefix(err.Error(), "size_limit:") {
			return false, err
		}
		c.records[key] = catalogRecord{}
		return false, nil
	}
	value := candidate.Elem()
	field := value.FieldByName("Kind")
	if !field.IsValid() || field.String() != kind ||
		checkExactKeys(raw.Bytes(), target.Type(), true) != nil {
		c.records[key] = catalogRecord{}
		return false, nil
	}
	target.Set(value)
	c.records[key] = catalogRecord{value: value, kind: kind}
	return true, nil
}

func (c *verificationCatalog) artifact(ref string) (bool, error) {
	if err := c.budget.add(1); err != nil {
		return false, err
	}
	if verified, ok := c.opaque[ref]; ok {
		return verified, nil
	}
	ok, err := c.readArtifact(ref, io.Discard, maxPairBytes)
	if err == nil {
		c.opaque[ref] = ok
	}
	return ok, err
}

// Exact indexed names avoid case aliases and repeated directory scans. Hash
// opaque attachments without retaining bytes or interpreting their content.
func (c *verificationCatalog) readArtifact(ref string, dst io.Writer, limit int64) (bool, error) {
	if _, ok := c.entries[ref]; !ok {
		return false, nil
	}
	name := ref + ".json"
	info, err := c.root.Lstat(name)
	if err != nil || !safeRegular(info) {
		return false, errors.New("unsafe_file: unsafe verification catalog artifact")
	}
	if info.Size() < 0 || info.Size() > limit || info.Size() > maxPairBytes-c.budget.bytes {
		return false, errors.New("size_limit: verification catalog artifact exceeds byte limit")
	}
	file, err := openArtifact(c.root, name)
	if err != nil {
		return false, errors.New("unsafe_file: cannot open verification catalog artifact")
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !safeRegular(opened) || !sameFileSnapshot(info, opened) {
		return false, errors.New("unsafe_file: verification catalog artifact changed")
	}
	sum := sha256.New()
	if _, err := io.CopyN(io.MultiWriter(dst, sum), file, info.Size()); err != nil {
		return false, errors.New("unsafe_file: verification catalog artifact changed during read")
	}
	var probe [1]byte
	if n, err := file.Read(probe[:]); n != 0 || err != io.EOF {
		return false, errors.New("unsafe_file: verification catalog artifact grew during read")
	}
	observed, err := c.root.Lstat(name)
	if err != nil || !safeRegular(observed) || !sameFileSnapshot(opened, observed) {
		return false, errors.New("unsafe_file: verification catalog artifact changed during read")
	}
	c.budget.bytes += info.Size()
	verified := info.Size() > 0 && hex.EncodeToString(sum.Sum(nil)) == ref
	c.opaque[ref] = verified
	return verified, nil
}

type verificationCapture struct {
	Kind            string                           `json:"kind"`
	RepositoryID    string                           `json:"repository_id"`
	Revision        string                           `json:"revision"`
	Tree            string                           `json:"tree"`
	FindingsSHA256  string                           `json:"findings_sha256"`
	ManifestSHA256  string                           `json:"manifest_sha256"`
	ScannerSHA256   string                           `json:"scanner_sha256"`
	ScopeSHA256     string                           `json:"scope_sha256"`
	InputsSHA256    string                           `json:"inputs_sha256"`
	ObjectiveSHA256 string                           `json:"objective_sha256"`
	RunID           string                           `json:"run_id"`
	PriorRef        verificationCapturePredecessor   `json:"prior_ref,omitempty"`
	Purpose         verificationCapturePurpose       `json:"purpose,omitempty"`
	ReviewAt        verificationCaptureReviewInstant `json:"review_at,omitempty"`
}

type verificationCapturePredecessor string

func (p *verificationCapturePredecessor) UnmarshalJSON(raw []byte) error {
	var pin string
	if err := json.Unmarshal(raw, &pin); err != nil || !isHex(pin, 64) {
		return errors.New("invalid_reference: invalid capture predecessor")
	}
	*p = verificationCapturePredecessor(pin)
	return nil
}

type verificationCapturePurpose string

func (p *verificationCapturePurpose) UnmarshalJSON(raw []byte) error {
	var purpose string
	if err := json.Unmarshal(raw, &purpose); err != nil || !oneOf(purpose, "baseline", "batch", "change", "final") {
		return errors.New("invalid_schema: invalid capture purpose")
	}
	*p = verificationCapturePurpose(purpose)
	return nil
}

type verificationCaptureReviewInstant string

func (r *verificationCaptureReviewInstant) UnmarshalJSON(raw []byte) error {
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return err
	}
	if _, ok := parseVerificationReviewInstant(value); !ok {
		return errors.New("invalid_schema: invalid capture review instant")
	}
	*r = verificationCaptureReviewInstant(value)
	return nil
}

func (c verificationCapture) matches(req Request) bool {
	return c.RepositoryID == req.RepositoryID && c.Revision == req.Revision && c.Tree == req.Tree &&
		c.FindingsSHA256 == req.FindingsSHA256 && c.ManifestSHA256 == req.ManifestSHA256 &&
		c.ScannerSHA256 == req.ScannerSHA256 && c.ScopeSHA256 == req.ScopeSHA256 &&
		c.InputsSHA256 == req.InputsSHA256 && c.ObjectiveSHA256 == req.ObjectiveSHA256 &&
		c.RunID == req.RunID
}

type verificationObjective struct {
	Kind                string             `json:"kind"`
	RepositoryID        string             `json:"repository_id"`
	Workflow            string             `json:"workflow,omitempty"`
	BaselineRef         string             `json:"baseline_ref"`
	ObjectiveSHA256     string             `json:"objective_sha256"`
	CaptureRefs         []string           `json:"capture_refs"`
	ScopeSHA256         string             `json:"scope_sha256"`
	ExpectedHistoryHead string             `json:"expected_history_head,omitempty"`
	PredecessorRef      string             `json:"predecessor_ref,omitempty"`
	ReviewAt            string             `json:"review_at"`
	Work                []verificationWork `json:"work"`
}

type verificationWork struct {
	WorkID  string               `json:"work_id"`
	Ticket  string               `json:"ticket"`
	Callers []verificationCaller `json:"callers"`
}

type verificationCaller struct {
	Caller     string                  `json:"caller"`
	Assertions []verificationAssertion `json:"assertions"`
}

func (o verificationObjective) valid() bool {
	if !safeLabel(o.RepositoryID, 256) || !oneOf(o.Workflow, "", "combined", "source_only") ||
		!isHex(o.BaselineRef, 64) || !isHex(o.ObjectiveSHA256, 64) || !isHex(o.ScopeSHA256, 64) ||
		!optionalVerificationRef(o.ExpectedHistoryHead) || !optionalVerificationRef(o.PredecessorRef) ||
		o.Work == nil || len(o.CaptureRefs) < 2 || len(o.CaptureRefs) > maxCaptures || o.BaselineRef != o.CaptureRefs[0] {
		return false
	}
	if _, ok := parseVerificationReviewInstant(o.ReviewAt); !ok {
		return false
	}
	for _, ref := range o.CaptureRefs {
		if !isHex(ref, 64) {
			return false
		}
	}
	for i, work := range o.Work {
		if !validWorkID(work.WorkID) || i > 0 && o.Work[i-1].WorkID >= work.WorkID || !work.valid() {
			return false
		}
	}
	return true
}

func (w verificationWork) valid() bool {
	if w.Ticket != "" && (!safePath(w.Ticket) || !verificationText(w.Ticket, 256)) || w.Callers == nil {
		return false
	}
	for i, caller := range w.Callers {
		if !safeLabel(caller.Caller, 512) || i > 0 && w.Callers[i-1].Caller >= caller.Caller || caller.Assertions == nil {
			return false
		}
		for j, assertion := range caller.Assertions {
			if !assertion.valid() || j > 0 && caller.Assertions[j-1].AssertionID >= assertion.AssertionID {
				return false
			}
		}
	}
	return true
}

func optionalVerificationRef(ref string) bool { return ref == "" || isHex(ref, 64) }

func verificationText(value string, limit int) bool {
	return len(value) <= limit && strings.TrimSpace(value) != "" && !strings.ContainsFunc(value, unicode.IsControl)
}
