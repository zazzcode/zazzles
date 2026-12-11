package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"time"
)

func cliError(out io.Writer, code int, reason string) int {
	_ = json.NewEncoder(out).Encode(struct {
		Error string `json:"error"`
	}{reason})
	return code
}

// Run exposes only built-in operations. All diagnostics are bounded reason
// codes; target paths and detector diagnostics remain private.
func Run(ctx context.Context, client AuditClient, args []string, out io.Writer) int {
	if len(args) == 0 {
		return cliError(out, 2, "invalid_usage")
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	switch args[0] {
	case "propose":
		request := fs.String("request", "", "")
		dest := fs.String("out", "", "")
		if fs.Parse(args[1:]) != nil || fs.NArg() != 0 || *request == "" || *dest == "" {
			return cliError(out, 2, "invalid_usage")
		}
		abs, err := filepath.Abs(*request)
		if err != nil {
			return cliError(out, 2, "invalid_request")
		}
		root, err := os.OpenRoot(filepath.Dir(abs))
		if err != nil {
			return cliError(out, 2, "invalid_request")
		}
		defer root.Close()
		data, err := readAt(root, filepath.Base(abs), documentLimit)
		if err != nil {
			return cliError(out, 2, "invalid_request")
		}
		req, err := DecodeRequest(bytes.NewReader(data))
		if err != nil {
			return cliError(out, 2, "invalid_request")
		}
		res, err := propose(ctx, client, filepath.Dir(abs), *dest, req)
		if err != nil {
			return cliError(out, 3, "proposal_integrity_or_capability_failure")
		}
		if err := json.NewEncoder(out).Encode(res); err != nil {
			return 3
		}
	case "inspect":
		dir := fs.String("result", "", "")
		id := fs.String("candidate", "", "")
		if fs.Parse(args[1:]) != nil || fs.NArg() != 0 || *dir == "" {
			return cliError(out, 2, "invalid_usage")
		}
		res, err := inspectProposal(ctx, client, *dir)
		if err != nil {
			return cliError(out, 3, "invalid_result")
		}
		if *id != "" {
			return cliError(out, 3, "candidate_unavailable")
		}
		if err := json.NewEncoder(out).Encode(res); err != nil {
			return 3
		}
	case "apply":
		item := fs.String("item", "", "")
		target := fs.String("target", "", "")
		if fs.Parse(args[1:]) != nil || fs.NArg() != 0 || *item == "" || *target == "" {
			return cliError(out, 2, "invalid_usage")
		}
		path, err := outputPath(*item)
		if err != nil {
			return cliError(out, 2, "invalid_item")
		}
		root, err := os.OpenRoot(filepath.Dir(path))
		if err != nil {
			return cliError(out, 2, "invalid_item")
		}
		defer root.Close()
		data, err := readAt(root, filepath.Base(path), documentLimit)
		if err != nil {
			return cliError(out, 2, "invalid_item")
		}
		decoded, err := DecodeItem(bytes.NewReader(data))
		if err != nil {
			return cliError(out, 2, "invalid_item")
		}
		if err := decoded.verifyReceipts(root); err != nil {
			return cliError(out, 3, "item_evidence_mismatch")
		}
		if decoded.Qualification == nil {
			return cliError(out, 3, "qualified_item_unavailable")
		}
		if err := applyReviewedCandidate(ctx, client, root, filepath.Dir(path), *target, decoded, digest(data)); err != nil {
			if errors.Is(err, errFlexEquivalence) {
				return cliError(out, 3, "flex_equivalence_unknown")
			}
			return cliError(out, 3, "reviewed_apply_refused")
		}
		if err := json.NewEncoder(out).Encode(map[string]string{"status": "applied", "item_id": decoded.ID}); err != nil {
			return 3
		}
	default:
		return cliError(out, 2, "invalid_usage")
	}
	return 0
}

func checkedHandle(dir, handle string) (string, error) {
	base, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	p := filepath.Join(base, handle)
	actual, err := filepath.EvalSymlinks(p)
	if err != nil || actual != p {
		return "", errors.New("missing or linked handle")
	}
	return actual, nil
}

func propose(ctx context.Context, client AuditClient, dir, dest string, req Request) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(req.Budget.TotalSeconds)*time.Second)
	defer cancel()
	src, err := checkedHandle(dir, req.InputRoot)
	if err != nil {
		return Result{}, err
	}
	before, err := checkedHandle(dir, req.Baseline)
	if err != nil {
		return Result{}, err
	}
	objective, err := checkedHandle(dir, req.Objective)
	if err != nil {
		return Result{}, err
	}
	dest, err = outputPath(dest)
	if err != nil {
		return Result{}, err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(dest))
	if err != nil {
		return Result{}, err
	}
	dest = filepath.Join(parent, filepath.Base(dest))
	if inside(src, before) || inside(before, src) || inside(src, objective) || inside(before, objective) || inside(src, dest) || inside(dest, src) || inside(before, dest) || inside(dest, before) || inside(dest, objective) {
		return Result{}, errors.New("overlapping proposal handles")
	}
	work, err := os.MkdirTemp(parent, ".native-preflight-")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(work)
	if err := sealSnapshot(src, filepath.Join(work, "snapshot"), req.Inputs, int64(req.Budget.ScratchMiB)<<20); err != nil {
		return Result{}, err
	}
	base, err := os.OpenRoot(dir)
	if err != nil {
		return Result{}, err
	}
	defer base.Close()
	obj, err := readAt(base, req.Objective, documentLimit)
	if err != nil || digest(obj) != req.ObjectiveSHA256 {
		return Result{}, errors.New("objective changed")
	}
	if err := objectiveScope(obj, req); err != nil {
		return Result{}, err
	}
	if err := writePrivate(work, "objective.json", obj); err != nil {
		return Result{}, err
	}
	if err := checkBaselineCapture(before, req); err != nil {
		return Result{}, err
	}
	pair := AuditPair{before, before, filepath.Join(work, "objective.json")}
	client, err = client.trusted(src, before, dest, work)
	if err != nil {
		return Result{}, err
	}
	hash, err := client.binaryDigest()
	if err != nil {
		return Result{}, err
	}
	ref, err := client.Compare(ctx, pair, req.BeforeID)
	if err != nil || ref.AfterID != req.BeforeID || (ref.Result != "open" && ref.Result != "inconclusive") {
		return Result{}, errors.New("unbound or inapplicable baseline objective")
	}
	res, err := expectedHeldResult(req, &ref, hash)
	if err != nil {
		return Result{}, err
	}
	created, err := publishHeldResult(dest, req, res, func(tmp string) error {
		store := filepath.Join(tmp, "evidence")
		if err := copyBundle(before, filepath.Join(store, "before")); err != nil {
			return err
		}
		planned, err := json.Marshal(preparedAttempts(req))
		if err != nil {
			return err
		}
		if err := writePrivate(store, "attempts.json", planned); err != nil {
			return err
		}
		if err := writePrivate(store, "objective.json", obj); err != nil {
			return err
		}
		_, err = inspectProposal(ctx, client, tmp)
		return err
	})
	if err != nil {
		return Result{}, err
	}
	if created {
		return res, nil
	}
	return inspectProposal(ctx, client, dest)
}
