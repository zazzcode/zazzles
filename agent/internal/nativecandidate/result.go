package nativecandidate

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
)

// Result is the bounded, publishable index. The source request is retained
// privately in the run directory for identity and policy verification.
type Result struct {
	EvidenceFormat string          `json:"evidence_format,omitempty"`
	AttemptsSHA256 string          `json:"attempts_sha256,omitempty"`
	TrialsSHA256   string          `json:"trials_sha256,omitempty"`
	AuditSHA256    string          `json:"audit_sha256,omitempty"`
	Comparison     *ComparisonRef  `json:"baseline_comparison,omitempty"`
	Schema         string          `json:"schema"`
	RequestID      string          `json:"request_id"`
	Attempts       []AttemptResult `json:"attempts"`
	Ranked         []string        `json:"ranked_eligible_ids"`
}

type AttemptResult struct {
	Recipe       string `json:"recipe"`
	Revision     string `json:"recipe_revision"`
	Row          string `json:"target_row,omitempty"`
	Disposition  string `json:"disposition"`
	Reason       string `json:"reason"`
	Invocations  int    `json:"invocations"`
	CandidateID  string `json:"candidate_id,omitempty"`
	ComparisonID string `json:"comparison_id,omitempty"`
	ChangedFiles int    `json:"changed_files,omitempty"`
}

// No native recipe can execute until its isolated pin has a qualification
// receipt. Skipped recipes retain their place in the deterministic schedule.
func heldResult(req Request, planned []Attempt, reason string) (Result, error) {
	if err := req.validate(); err != nil {
		return Result{}, err
	}
	if !slices.Equal(planned, PlanAttempts(req)) || !slices.Contains([]string{"pin_unqualified", "baseline_inconclusive"}, reason) {
		return Result{}, errors.New("invalid held attempt plan")
	}
	b, err := json.Marshal(req)
	if err != nil {
		return Result{}, err
	}
	res := Result{Schema: "zazzles.native.result/v1", RequestID: "q-" + digest(b), Attempts: []AttemptResult{}, Ranked: []string{}}
	for _, attempt := range planned {
		res.Attempts = append(res.Attempts, AttemptResult{Recipe: attempt.Recipe, Revision: "1", Row: attempt.Row, Disposition: "held", Reason: reason})
	}
	return res, nil
}

func expectedHeldResult(req Request, ref *ComparisonRef, hash string) (Result, error) {
	reason := "pin_unqualified"
	if ref != nil && (ref.Result == "inconclusive" || ref.Inconclusive > 0 || ref.Binding != "bound") {
		reason = "baseline_inconclusive"
	}
	res, err := heldResult(req, PlanAttempts(req), reason)
	if ref != nil && len(ref.Rows) == 0 && reason == "baseline_inconclusive" {
		for i := range res.Attempts {
			res.Attempts[i].Row = ""
		}
	}
	if ref != nil {
		data, err := json.Marshal(preparedAttempts(req))
		if err != nil {
			return Result{}, err
		}
		res.EvidenceFormat = "command-manifest/v1"
		res.AttemptsSHA256 = digest(data)
	}
	res.Comparison = ref
	res.AuditSHA256 = hash
	return res, err
}

func writePrivate(dir, name string, data []byte) error {
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	syncErr := f.Sync()
	return errors.Join(writeErr, syncErr, f.Close())
}

func readResult(dir string) (Request, Result, error) {
	st, err := os.Lstat(dir)
	if err != nil || !st.IsDir() {
		return Request{}, Result{}, errors.New("invalid result directory")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Request{}, Result{}, err
	}
	defer root.Close()
	actual, err := root.Stat(".")
	if err != nil || !os.SameFile(actual, st) {
		return Request{}, Result{}, errors.New("result directory changed")
	}
	raw, err := readAt(root, "request.json", documentLimit)
	if err != nil {
		return Request{}, Result{}, err
	}
	req, err := DecodeRequest(bytes.NewReader(raw))
	if err != nil {
		return Request{}, Result{}, err
	}
	raw, err = readAt(root, "result.json", documentLimit)
	if err != nil {
		return Request{}, Result{}, err
	}
	var res Result
	if err := decodeDocument(bytes.NewReader(raw), &res); err != nil {
		return Request{}, Result{}, err
	}
	return req, res, nil
}

func inspectHeldResult(dir string) (Result, error) {
	req, res, err := readResult(dir)
	if err != nil {
		return Result{}, err
	}
	return res, verifyHeldResult(req, res)
}

func verifyHeldResult(req Request, res Result) error {
	want, err := expectedHeldResult(req, res.Comparison, res.AuditSHA256)
	// Results published before manifest binding have no digest. Inspection
	// still replays their retained baseline and verifies any command file.
	if res.EvidenceFormat == "" && res.AttemptsSHA256 == "" {
		want.EvidenceFormat = ""
		want.AttemptsSHA256 = ""
	}
	if err != nil || !reflect.DeepEqual(res, want) {
		return errors.New("result does not match its request and qualification policy")
	}
	return nil
}

// A successful rename exposes all files at once. A concurrent winner already
// has a nonempty directory; verify its contents before treating it as a retry.
func publishHeldResult(dir string, req Request, res Result, retain ...func(string) error) (created bool, err error) {
	want, err := expectedHeldResult(req, res.Comparison, res.AuditSHA256)
	if err != nil || !reflect.DeepEqual(res, want) {
		return false, errors.New("invalid proposed result")
	}
	validateExisting := func() error {
		saved, err := inspectHeldResult(dir)
		expected := res
		if saved.EvidenceFormat == "" && saved.AttemptsSHA256 == "" {
			expected.EvidenceFormat, expected.AttemptsSHA256 = "", ""
		}
		if err != nil || !reflect.DeepEqual(saved, expected) {
			return errors.New("existing result incomplete or conflicting")
		}
		return nil
	}
	if _, err := os.Lstat(dir); err == nil {
		return false, validateExisting()
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".native-result-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(tmp)
	for _, file := range []struct {
		name     string
		document any
	}{{"request.json", req}, {"result.json", res}} {
		data, err := json.Marshal(file.document)
		if err != nil {
			return false, err
		}
		if err := writePrivate(tmp, file.name, data); err != nil {
			return false, err
		}
	}
	if len(retain) > 0 {
		if err := retain[0](tmp); err != nil {
			return false, err
		}
	}
	if err := os.Rename(tmp, dir); err != nil {
		return false, validateExisting()
	}
	return true, nil
}
