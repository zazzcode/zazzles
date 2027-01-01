// Package cli wires the target-local remediation command.
package cli

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/agent/internal/comparison"
	"github.com/zazzcode/zazzles/agent/internal/control"
	"github.com/zazzcode/zazzles/agent/internal/input"
	"github.com/zazzcode/zazzles/agent/internal/installed"
	"github.com/zazzcode/zazzles/agent/internal/intake"
	"github.com/zazzcode/zazzles/agent/internal/review"
)

const usage = `remediate commands
  logging-check REPOSITORY REQUEST.json
  scan-inspect [--evidence] REQUEST.json
  scan-packet REQUEST.json
  scan-index REQUEST.json
  scan-locate REQUEST.json
  scan-compare REQUEST.json
  scan-verify REQUEST.json
  scan-plan make --findings FILE [--target DIR] [--plans DIR] [--name APP]
  retain DIR FILE
  inventory REPOSITORY REVISION BUNDLE
  coverage [--require-recommendations] REPOSITORY REVISION BUNDLE
  inspect [--require-recommendations] REQUEST.json [REPOSITORY]
    --require-recommendations returns JSON and exits 2 on a planning hold
    REPOSITORY lets a Yarn project be admitted from its committed settings
  stack REPOSITORY PLAN.json
  trials REPOSITORY PLAN.json
  ci PLAN.json OBSERVED.json
  outcome REPOSITORY BEFORE.json AFTER.json [INSTALLED.json ...]
  installed REPOSITORY REVISION CHECKOUT INSTALL.json
    lists the packages that a finished install of the revision put on disk
  discover BEFORE_BUNDLE AFTER_BUNDLE
  objective REQUEST.json BEFORE_ID
  pin OBJECTIVE.json
  relations REQUEST.json
  compare REQUEST.json
  keygen NEW_PRIVATE_FILE
  init RUN CONFIG.json
  status RUN [HEAD]
  act RUN HEAD ACTION.json < PRIVATE_FILE
  check RUN HEAD EVIDENCE.json < VERIFIER_PRIVATE_FILE
  preflight RUN HEAD HOST.json
` + review.Usage

// Run emits a JSON result on success. A strict recommendation check also
// emits the diagnostic JSON on a planning hold (exit 2). Errors exit 1.
func Run(args []string, in io.Reader, out, diag io.Writer) int {
	if len(args) == 1 && (args[0] == "help" || args[0] == "--help") {
		fmt.Fprintln(out, usage)
		return 0
	}
	if len(args) > 0 {
		switch args[0] {
		case "scan-inspect":
			if len(args) >= 2 && args[1] == "--evidence" {
				return runScanEvidence(append([]string{"scan-inspect --evidence"}, args[2:]...), out, diag, codescan.RunWithEvidence)
			}
			return runScanEvidence(args, out, diag, codescan.Run)
		case "scan-packet":
			return runScanEvidence(args, out, diag, codescan.RunPacket)
		case "scan-index":
			return runScanEvidence(args, out, diag, codescan.RunIndex)
		case "scan-locate":
			return runScanEvidence(args, out, diag, codescan.RunLocation)
		case "scan-compare":
			return runScanEvidence(args, out, diag, codescan.RunComparison)
		case "scan-verify":
			return runScanEvidence(args, out, diag, codescan.RunVerification)
		case "scan-plan":
			return runScanPlan(args[1:], out, diag)
		case "review":
			return review.Run(args[1:], out, diag, time.Now)
		}
	}
	strict := len(args) >= 2 && (args[0] == "coverage" || args[0] == "inspect") && args[1] == "--require-recommendations"
	if strict {
		args = append([]string{args[0]}, args[2:]...)
	}
	result, err := execute(args, in)
	if err == nil {
		if j, ok := result.(*control.Journal); ok {
			compact(j)
		}
		err = json.NewEncoder(out).Encode(result)
	}
	if err != nil {
		fmt.Fprintln(diag, err)
		return 1
	}
	if strict {
		var available bool
		switch r := result.(type) {
		case intake.Result:
			available = r.RecommendationsAvailable
		case intake.CoverageDiagnostic:
			available = r.RecommendationsAvailable
		}
		if !available {
			return 2
		}
	}
	return 0
}
func execute(args []string, in io.Reader) (any, error) {
	if len(args) < 2 {
		return nil, errors.New(usage)
	}
	cmd, f := args[0], args[1]
	if cmd == "outcome" && len(args) > 3 {
		return outcome(f, args[2], args[3], args[4:]...)
	}
	switch len(args) {
	case 2:
		switch cmd {
		case "keygen":
			return keygen(f)
		case "status":
			return control.Read(f, "")
		case "inspect":
			return request(f, intake.Inspect)
		case "pin":
			return comparison.PinObjective(f)
		case "relations":
			return request(f, comparison.Relations)
		case "compare":
			return request(f, comparison.Compare)
		}
	case 3:
		switch cmd {
		case "logging-check":
			return codescan.LoggingCheck(f, args[2])
		case "retain":
			file, err := os.Open(args[2])
			if err != nil {
				return nil, err
			}
			defer file.Close()
			info, err := file.Stat()
			if err != nil || !info.Mode().IsRegular() {
				return nil, errors.New("regular sanitized file required")
			}
			return control.Retain(f, file)
		case "inspect":
			return request(f, func(r intake.Request) (intake.Result, error) { return intake.InspectCommitted(args[2], r) })
		case "init":
			return initialize(f, args[2])
		case "status":
			return control.Read(f, args[2])
		case "stack":
			return request(args[2], func(p intake.StackPlan) (intake.StackReport, error) { return intake.CheckStack(f, p) })
		case "trials":
			return trials(f, args[2])
		case "ci":
			return ci(f, args[2])
		case "discover":
			before, after, err := comparison.Discover(f, args[2])
			return map[string]string{"before_id": before, "after_id": after}, err
		case "objective":
			var req intake.Request
			if err := read(f, &req); err != nil {
				return nil, err
			}
			r, err := intake.Inspect(req)
			if err != nil {
				return nil, err
			}
			if !r.Qualified {
				return nil, fmt.Errorf("intake held: %v", r.Reasons)
			}
			return comparison.Bounded(req.Projects, args[2], r.Keys)
		}
	case 4:
		if cmd == "inventory" {
			return inventory(f, args[2], args[3])
		}
		if cmd == "coverage" {
			return intake.ReadCoverage(f, args[2], args[3])
		}
		if cmd == "act" || cmd == "check" || cmd == "preflight" {
			return advance(cmd, f, args[2], args[3], in)
		}
	case 5:
		if cmd == "installed" {
			var statement installed.Statement
			if err := read(args[4], &statement); err != nil {
				return nil, err
			}
			return installed.Read(f, args[2], args[3], statement)
		}
	}
	return nil, errors.New(usage)
}

func request[I, O any](file string, fn func(I) (O, error)) (any, error) {
	var req I
	if err := read(file, &req); err != nil {
		return nil, err
	}
	return fn(req)
}

func read(file string, v any) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	const limit = 32 << 20
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit {
		return errors.New("unreadable or oversized request")
	}
	if err := input.Unique(json.NewDecoder(bytes.NewReader(data)), 0); err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return errors.New("trailing data")
	}
	return nil
}
func fileSum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func framework() (string, error) {
	name, err := os.Executable()
	if err != nil {
		return "", err
	}
	return fileSum(name)
}
func keygen(name string) (any, error) {
	pub, k, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, err
	}
	if _, err = f.WriteString(hex.EncodeToString(k.Seed()) + "\n"); err != nil {
		f.Close()
		return nil, err
	}
	return hex.EncodeToString(pub), f.Close()
}
func advance(cmd, dir, head, file string, in io.Reader) (any, error) {
	if head == "" {
		return nil, errors.New("expected head required")
	}
	build, err := framework()
	if err != nil {
		return nil, err
	}
	if cmd == "preflight" {
		j, err := control.Read(dir, head)
		if err != nil {
			return nil, err
		}
		if build != j.State.Genesis.Framework {
			return nil, errors.New("framework changed, start a fresh run")
		}
		var h control.Host
		if err = read(file, &h); err != nil {
			return nil, err
		}
		return j.State.Preflight(h), nil
	}
	var a control.Action
	if cmd != "check" {
		if err = read(file, &a); err != nil {
			return nil, err
		}
		if a.Kind == "verify" || a.Kind == "finish" || a.Proof != nil {
			return nil, errors.New("verification requires check and fresh Audit evidence")
		}
	}
	raw, err := io.ReadAll(io.LimitReader(in, 67))
	if err != nil || len(raw) > 66 {
		return nil, errors.New("unreadable key")
	}
	seed, err := hex.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("private seed on stdin required")
	}
	return control.Record(dir, head, build, ed25519.NewKeyFromSeed(seed), func(g control.Genesis) (control.Action, error) {
		if cmd == "check" {
			return verification(g, file)
		}
		return a, nil
	})
}

// Shared plans and verification receipts appear once, under the first group ID.
// This projection is used only for output. Replay always reads the signed records.
func compact(j *control.Journal) {
	for id, w := range j.State.Items {
		if len(w.Group) > 1 && w.Group[0] != id {
			w.Group = w.Group[:1]
			w.Plan, w.Design, w.Checks, w.Blocker, w.Verified = nil, nil, nil, nil, nil
		}
	}
}

func runScanEvidence(args []string, out, diag io.Writer, run func(string, io.Writer) (int, error)) int {
	if len(args) != 2 {
		fmt.Fprintf(diag, "usage: %s REQUEST.json\n", args[0])
		return 1
	}
	code, err := run(args[1], out)
	if err != nil {
		fmt.Fprintln(diag, err)
	}
	return code
}
