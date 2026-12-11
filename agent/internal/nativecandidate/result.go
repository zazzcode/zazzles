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
	Schema    string          `json:"schema"`
	RequestID string          `json:"request_id"`
	Attempts  []AttemptResult `json:"attempts"`
	Ranked    []string        `json:"ranked_eligible_ids"`
}

type AttemptResult struct {
	Recipe      string `json:"recipe"`
	Revision    string `json:"recipe_revision"`
	Row         string `json:"target_row,omitempty"`
	Disposition string `json:"disposition"`
	Reason      string `json:"reason"`
	Invocations int    `json:"invocations"`
}

// No native recipe can execute until its isolated pin has a qualification
// receipt. Skipped recipes retain their place in the deterministic schedule.
func heldResult(req Request, planned []Attempt, reason string) (Result, error) {
	if err := req.validate(); err != nil {
		return Result{}, err
	}
	if !slices.Equal(planned, PlanAttempts(req)) || reason != "pin_unqualified" {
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

func writePrivate(dir, name string, data []byte) error {
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	syncErr := f.Sync()
	return errors.Join(writeErr, syncErr, f.Close())
}

func inspectHeldResult(dir string) (Result, error) {
	st, err := os.Lstat(dir)
	if err != nil || !st.IsDir() {
		return Result{}, errors.New("invalid result directory")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Result{}, err
	}
	defer root.Close()
	actual, err := root.Stat(".")
	if err != nil || !os.SameFile(actual, st) {
		return Result{}, errors.New("result directory changed")
	}
	raw, err := readAt(root, "request.json", documentLimit)
	if err != nil {
		return Result{}, err
	}
	req, err := DecodeRequest(bytes.NewReader(raw))
	if err != nil {
		return Result{}, err
	}
	raw, err = readAt(root, "result.json", documentLimit)
	if err != nil {
		return Result{}, err
	}
	var res Result
	if err := decodeDocument(bytes.NewReader(raw), &res); err != nil {
		return Result{}, err
	}
	want, err := heldResult(req, PlanAttempts(req), "pin_unqualified")
	if err != nil || !reflect.DeepEqual(res, want) {
		return Result{}, errors.New("result does not match its request and qualification policy")
	}
	return res, nil
}

// A successful rename exposes all files at once. A concurrent winner already
// has a nonempty directory; verify its contents before treating it as a retry.
func publishHeldResult(dir string, req Request, res Result) error {
	want, err := heldResult(req, PlanAttempts(req), "pin_unqualified")
	if err != nil || !reflect.DeepEqual(res, want) {
		return errors.New("invalid proposed result")
	}
	validateExisting := func() error {
		saved, err := inspectHeldResult(dir)
		if err != nil || !reflect.DeepEqual(saved, res) {
			return errors.New("existing result incomplete or conflicting")
		}
		return nil
	}
	if _, err := os.Lstat(dir); err == nil {
		return validateExisting()
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".native-result-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for _, file := range []struct {
		name     string
		document any
	}{{"request.json", req}, {"result.json", res}} {
		data, err := json.Marshal(file.document)
		if err != nil {
			return err
		}
		if err := writePrivate(tmp, file.name, data); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp, dir); err != nil {
		return validateExisting()
	}
	return nil
}
