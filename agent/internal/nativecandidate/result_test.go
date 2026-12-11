package nativecandidate

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestCandidateBudgetAndReplayPublication(t *testing.T) {
	req := fixtureRequest()
	plan := PlanAttempts(req)
	res, err := heldResult(req, plan, "pin_unqualified")
	if err != nil || len(res.Attempts) != 1 || len(res.Ranked) != 0 {
		t.Fatalf("held result = %+v, %v", res, err)
	}
	dir := filepath.Join(t.TempDir(), "run")
	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := publishHeldResult(dir, req, res)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	validated, err := inspectHeldResult(dir)
	if err != nil || validated.RequestID != res.RequestID {
		t.Fatalf("inspect = %+v, %v", validated, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "result.json"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte(req.InputRoot)) || bytes.Contains(data, []byte(req.Objective)) {
		t.Fatal("published local request handle in index")
	}
	changed := res
	changed.Attempts = append([]AttemptResult(nil), res.Attempts...)
	changed.Attempts[0].Reason = "baseline_validated"
	forged, _ := json.Marshal(changed)
	if err := os.WriteFile(filepath.Join(dir, "result.json"), forged, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := inspectHeldResult(dir); err == nil {
		t.Fatal("accepted modified result")
	}
	if _, err := publishHeldResult(dir, req, res); err == nil {
		t.Fatal("overwrote corrupt output")
	}
	if err := os.Remove(filepath.Join(dir, "result.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := publishHeldResult(dir, req, res); err == nil {
		t.Fatal("overwrote partial output")
	}
}
