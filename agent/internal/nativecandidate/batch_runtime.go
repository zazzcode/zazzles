package nativecandidate

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const batchDriver = "/opt/zazzles/batch-driver"
const batchSnapshotLimit = 32 << 20

var errBatchRuntimeUnavailable = errors.New("offline batch runtime unavailable")

// The pinned image provides the driver and all offline npm and behavior inputs.
// No checkout command, credential or host mount is passed into the container.
type batchRuntime struct {
	plan    batchPlan
	scratch string
	output  string
	oci     ociExecutor
}

type batchDriverInput struct {
	Schema    string   `json:"schema"`
	Stage     string   `json:"stage"`
	Selectors []string `json:"selectors"`
}

func runBatchPlan(parent context.Context, client AuditClient, planPath, pin, dest string) (batchResult, error) {
	plan, dir, err := loadBatchPlan(planPath, pin)
	if err != nil {
		return batchResult{}, err
	}
	out, err := outputPath(dest)
	if err != nil || inside(dir, out) || inside(out, dir) {
		return batchResult{}, errors.New("batch output overlaps approved inputs")
	}
	client, err = client.trusted(dir, out)
	if err != nil {
		return batchResult{}, err
	}
	if got, err := client.binaryDigest(); err != nil || got != plan.AuditSHA {
		return batchResult{}, errors.New("batch Audit binary mismatch")
	}
	if err := os.Mkdir(out, 0700); err != nil {
		return batchResult{}, err
	}
	if err := writeDocument(out, "authorization.json", map[string]string{
		"plan_sha256": pin, "audit_sha256": plan.AuditSHA, "snapshot_sha256": plan.Snapshot.SHA256,
		"baseline_revision": plan.Revision, "image": plan.Image, "driver_sha256": plan.DriverSHA,
	}); err != nil {
		return batchResult{}, err
	}
	ctx, cancel := context.WithTimeout(parent, time.Duration(plan.Budget.TotalSeconds)*time.Second)
	defer cancel()
	runtime, ops, initial, prior, err := prepareBatch(ctx, plan, dir, out, client)
	if err != nil {
		result := batchResult{Stop: "baseline_unverified", Remaining: ops.Remaining}
		if errors.Is(err, errBatchRuntimeUnavailable) {
			result.Stop = "runtime_unavailable"
			for i := range result.Remaining {
				result.Remaining[i].Reason = result.Stop
			}
			return result, batchOutput(out, result)
		}
		return result, errors.Join(err, batchOutput(out, result))
	}
	defer os.RemoveAll(runtime.scratch)
	if deadline, ok := ctx.Deadline(); ok {
		plan.Budget.TotalSeconds = int(time.Until(deadline).Seconds())
	}
	if plan.Budget.TotalSeconds <= plan.Budget.FullSeconds {
		result := batchResult{Stop: "time_budget_exhausted", Remaining: ops.Remaining}
		return result, batchOutput(out, result)
	}
	result, err := runBatches(ctx, initial, plan.Groups, plan.Budget, prior, ops)
	return result, errors.Join(err, batchOutput(out, result))
}

func prepareBatch(ctx context.Context, plan batchPlan, dir, out string, client AuditClient) (runtime batchRuntime,
	ops batchOps, initial batchState, prior []batchLedgerEntry, err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return runtime, ops, initial, nil, err
	}
	defer root.Close()
	source, err := checkedHandle(dir, plan.Tree)
	if err != nil {
		return runtime, ops, initial, nil, err
	}
	original, err := checkedHandle(dir, plan.StartBundle)
	if err != nil || inside(source, original) || inside(original, source) {
		return runtime, ops, initial, nil, errors.New("original Audit bundle must be separate from the sealed tree")
	}

	scratch, err := os.MkdirTemp(out, ".batch-")
	if err != nil {
		return runtime, ops, initial, nil, err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(scratch)
		}
	}()
	runtime = batchRuntime{plan: plan, scratch: scratch, output: out}
	contextFile, startID, assessedAt, err := sealBatchAuditInputs(root, scratch, plan)
	if err != nil {
		return runtime, ops, initial, nil, err
	}
	runtime.plan.assessedAt = assessedAt
	start := filepath.Join(scratch, filepath.Base(source))
	if err := sealSnapshot(source, start, plan.Inputs, maxTrialArchiveBytes); err != nil {
		return runtime, ops, initial, nil, err
	}

	audit := batchAuditor{client: client, binarySHA256: plan.AuditSHA, contextFile: contextFile,
		output: out, startID: startID}
	initial, residuals, err := audit.baseline(ctx, batchState{Tree: start, Bundle: original, ID: plan.BaselineID})
	if err != nil {
		return runtime, ops, initial, nil, err
	}
	ops.Remaining = residuals
	if err := validateBatchTargets(plan.Groups, residuals); err != nil {
		return runtime, ops, initial, nil, err
	}
	if os.Getenv("ZAZZLES_BATCH_IMAGE_ID") != plan.Image {
		return runtime, ops, initial, nil, errBatchRuntimeUnavailable
	}
	docker, err := exec.LookPath("docker")
	if err != nil {
		return runtime, ops, initial, nil, errors.Join(errBatchRuntimeUnavailable, err)
	}
	if _, err := localSocket(); err != nil {
		return runtime, ops, initial, nil, errors.Join(errBatchRuntimeUnavailable, err)
	}
	trustedDocker, err := (AuditClient{Binary: docker}).trusted(dir, out)
	if err != nil {
		return runtime, ops, initial, nil, err
	}
	budget := DefaultBudget()
	budget.TotalSeconds = plan.Budget.TotalSeconds
	budget.CommandSeconds = plan.Budget.FullSeconds
	runtime.oci = ociExecutor{docker: trustedDocker.Binary, image: plan.Image, budget: budget}
	if err := runtime.verifyBaselineChecks(ctx, initial); err != nil {
		return runtime, ops, initial, nil, err
	}
	policy, err := json.Marshal(struct {
		Profile      string         `json:"profile"`
		Snapshot     string         `json:"snapshot"`
		AgeFloor     int            `json:"age_floor"`
		Groups       []batchGroup   `json:"groups"`
		Releases     []batchRelease `json:"releases"`
		AllowedPaths []string       `json:"allowed_paths"`
	}{"npm-offline-refresh/v1", plan.Snapshot.SHA256, plan.MinAgeHours, plan.Groups, plan.Releases, plan.AllowedPaths})
	if err != nil {
		return runtime, ops, initial, nil, err
	}
	identity := batchLedgerEntry{
		Ecosystem: "npm", Resolver: plan.Image + "/" + plan.DriverSHA, Scope: ".",
		Policy: digest(policy),
		Input:  batchInputDigest(plan.Inputs, plan.BaselineID, plan.AuditSHA, plan.Context.SHA256),
	}
	ops = batchOps{Resolve: runtime.resolve, Assess: audit.assess, Check: runtime.check,
		Retain: runtime.retain, Discard: runtime.discard, LedgerIdentity: identity, Remaining: residuals}
	prior = readBatchLedger(root, plan.PriorLedger)
	return runtime, ops, initial, prior, nil
}

func (r batchRuntime) verifyBaselineChecks(ctx context.Context, baseline batchState) (err error) {
	var checks []batchVerification
	defer func() { err = errors.Join(err, writeDocument(r.output, "baseline-checks.json", checks)) }()
	for _, tier := range []string{"fast", "full"} {
		observed, err := r.check(ctx, baseline, tier)
		checks = append(checks, batchVerification{State: baseline.ID, Tier: tier, Check: observed})
		if err != nil {
			return err
		}
		if !batchCheckPasses(observed) {
			return errors.New("starting behavior checks did not pass")
		}
	}
	return nil
}

func validateBatchTargets(groups []batchGroup, residuals []batchResidual) error {
	found := map[string]bool{}
	for _, residual := range residuals {
		found[residual.ID] = true
	}
	for _, group := range groups {
		for _, target := range group.Targets {
			if !found[target.key()] {
				return errors.New("approved target is absent from exact baseline Audit rows")
			}
		}
	}
	return nil
}

func sealBatchAuditInputs(root *os.Root, scratch string, plan batchPlan) (string, string, time.Time, error) {
	declaration, err := readReceipt(root, plan.Context, documentLimit)
	if err != nil {
		return "", "", time.Time{}, err
	}
	snapshot, err := readReceipt(root, plan.Snapshot, batchSnapshotLimit)
	if err != nil {
		return "", "", time.Time{}, err
	}
	var capture struct {
		Baseline string `json:"baseline_revision"`
		Origin   struct {
			Path   string `json:"feed_fixture_file"`
			Digest string `json:"feed_fixture_sha256"`
		} `json:"evidence_origin"`
	}
	var frozen struct {
		Schema       string `json:"schema"`
		StartID      string `json:"start_bundle_id"`
		StartCapture struct {
			Observed struct {
				AssessedAt time.Time `json:"assessed_at"`
			} `json:"observed"`
		} `json:"start_capture"`
	}
	if json.Unmarshal(declaration, &capture) != nil || json.Unmarshal(snapshot, &frozen) != nil ||
		capture.Baseline != plan.Revision || capture.Origin.Path != filepath.Base(plan.Snapshot.Path) ||
		capture.Origin.Digest != plan.Snapshot.SHA256 || frozen.Schema != "zazzles.audit.frozen-npm-input/v1" ||
		!hasDigest(frozen.StartID, "s-") || frozen.StartCapture.Observed.AssessedAt.IsZero() {
		return "", "", time.Time{}, errors.New("batch declaration differs from its start revision or snapshot")
	}
	dir := filepath.Join(scratch, "frozen-evidence")
	if err := os.Mkdir(dir, 0700); err != nil {
		return "", "", time.Time{}, err
	}
	if err := writePrivate(dir, filepath.Base(plan.Context.Path), declaration); err != nil {
		return "", "", time.Time{}, err
	}
	if err := writePrivate(dir, filepath.Base(plan.Snapshot.Path), snapshot); err != nil {
		return "", "", time.Time{}, err
	}
	return filepath.Join(dir, filepath.Base(plan.Context.Path)), frozen.StartID, frozen.StartCapture.Observed.AssessedAt, nil
}

func readBatchLedger(root *os.Root, pin *Receipt) []batchLedgerEntry {
	if pin == nil {
		return nil
	}
	// Distinguish no history (nil) from corrupt or unapproved history (empty).
	invalid := []batchLedgerEntry{}
	raw, err := readReceipt(root, *pin, documentLimit)
	if err != nil {
		return invalid
	}
	var entries []batchLedgerEntry
	scan := bufio.NewScanner(bytes.NewReader(raw))
	scan.Buffer(make([]byte, 0, 4096), documentLimit)
	for scan.Scan() {
		var entry batchLedgerEntry
		if decodeDocument(bytes.NewReader(scan.Bytes()), &entry) != nil || len(entries) >= 1024 {
			return invalid
		}
		entries = append(entries, entry)
	}
	if scan.Err() != nil || len(entries) == 0 {
		return invalid
	}
	return entries
}

func (r batchRuntime) inspectInputs(ctx context.Context, tree string) ([]Input, error) {
	root, err := os.OpenRoot(tree)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	var inputs []Input
	remaining := int64(maxTrialArchiveBytes)
	for _, original := range r.plan.Inputs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data, err := readAt(root, original.Path, min(remaining, maxFileBytes))
		if err != nil {
			return nil, err
		}
		sum := digest(data)
		if sum != original.SHA256 && !slices.Contains(r.plan.AllowedPaths, original.Path) {
			return nil, errors.New("protected batch input changed")
		}
		remaining -= int64(len(data))
		current := original
		current.SHA256 = sum
		inputs = append(inputs, current)
	}
	return inputs, nil
}

func (r batchRuntime) invoke(ctx context.Context, state batchState, stage string, selectors []string,
	allowed []string) (map[string][]byte, []byte, error) {
	inputs, err := r.inspectInputs(ctx, state.Tree)
	if err != nil {
		return nil, nil, err
	}
	if selectors == nil {
		selectors = []string{}
	}
	directive, err := json.Marshal(batchDriverInput{"zazzles.native.batch-driver/v1", stage, selectors})
	if err != nil {
		return nil, nil, err
	}
	request := Request{Inputs: inputs, AllowedPaths: allowed, Budget: r.oci.budget}
	var output []byte
	changes, err := r.oci.transferTrial(ctx, request, state.Tree, func(ctx context.Context, id string) error {
		pin, err := r.oci.command(ctx, id, []string{"/usr/bin/sha256sum", batchDriver})
		fields := strings.Fields(string(pin))
		if err != nil || len(fields) != 2 || fields[0] != r.plan.DriverSHA || fields[1] != batchDriver {
			return errors.New("batch driver differs from the approved executable")
		}
		output, err = r.oci.runExec(ctx, id, bytes.NewReader(directive), r.oci.budget.LogBytes, []string{batchDriver})
		return err
	})
	if errors.Is(err, errTrialOutput) {
		return nil, nil, errBatchRejected
	}
	return changes, output, err
}

func (r batchRuntime) resolve(ctx context.Context, state batchState, groups []batchGroup) (batchState, error) {
	var selectors []string
	for _, group := range groups {
		if group.Route != "refresh" {
			return batchState{}, errors.Join(errBatchRejected, errors.New("route has no qualified offline batch recipe"))
		}
		selectors = append(selectors, group.Selectors...)
	}
	selectors = slices.Compact(slices.Sorted(slices.Values(selectors)))
	changes, output, err := r.invoke(ctx, state, "resolve", selectors, r.plan.AllowedPaths)
	if err != nil {
		return batchState{}, err
	}
	var resolved struct {
		Exit int `json:"exit"`
	}
	if err := decodeDocument(bytes.NewReader(output), &resolved); err != nil {
		return batchState{}, errors.New("invalid resolver evidence")
	}
	if resolved.Exit != 0 {
		return batchState{}, errors.Join(errBatchRejected, errors.New("native resolver reported a failed trial"))
	}
	if len(changes) == 0 {
		return batchState{}, errors.Join(errBatchRejected, errors.New("native resolver left the lock unchanged"))
	}
	inputs, err := r.inspectInputs(ctx, state.Tree)
	if err != nil {
		return batchState{}, err
	}
	if err := checkBatchLockPolicy(r.plan, state.Tree, changes, groups); err != nil {
		return batchState{}, errors.Join(errBatchRejected, err)
	}
	dir, err := os.MkdirTemp(r.scratch, "trial-")
	if err != nil {
		return batchState{}, err
	}
	tree := filepath.Join(dir, "tree")
	if err := sealSnapshot(state.Tree, tree, inputs, maxTrialArchiveBytes); err != nil {
		os.RemoveAll(dir)
		return batchState{}, err
	}
	for name, data := range changes {
		if err := os.WriteFile(filepath.Join(tree, name), data, 0600); err != nil {
			os.RemoveAll(dir)
			return batchState{}, err
		}
	}
	return batchState{Tree: tree}, nil
}

func (r batchRuntime) check(ctx context.Context, state batchState, tier string) (batchCheck, error) {
	var observed batchCheck
	if tier != "fast" && tier != "full" {
		return observed, errors.New("invalid behavior tier")
	}
	_, output, err := r.invoke(ctx, state, tier, nil, nil)
	if err != nil {
		return observed, err
	}
	if err := decodeDocument(bytes.NewReader(output), &observed); err != nil {
		return observed, err
	}
	if observed.InputSHA256 != "" || strings.TrimSpace(observed.Command) == "" ||
		len(observed.Steps) != len(observed.StepExits) ||
		slices.ContainsFunc(observed.Steps, func(name string) bool { return strings.TrimSpace(name) == "" }) {
		return observed, errors.New("behavior evidence is missing its deciding command or step names")
	}
	inputs, err := r.inspectInputs(ctx, state.Tree)
	if err != nil {
		return observed, err
	}
	observed.InputSHA256 = batchInputDigest(inputs, state.ID, r.plan.AuditSHA, r.plan.Context.SHA256)
	return observed, nil
}

func batchInputDigest(inputs []Input, side, audit, declared string) string {
	inventory := slices.Clone(inputs)
	slices.SortFunc(inventory, func(a, b Input) int { return strings.Compare(a.Path, b.Path) })
	content, _ := json.Marshal(struct {
		Inputs               []Input
		Side, Audit, Context string
	}{inventory, side, audit, declared})
	return digest(content)
}

func (r batchRuntime) retain(ctx context.Context, state batchState, sequence int) (string, error) {
	inputs, err := r.inspectInputs(ctx, state.Tree)
	if err != nil {
		return "", err
	}
	source, err := os.OpenRoot(state.Tree)
	if err != nil {
		return "", err
	}
	defer source.Close()
	dir, err := os.MkdirTemp(r.output, "checkpoint-")
	if err != nil {
		return "", err
	}
	var receipts []Receipt
	for _, name := range r.plan.AllowedPaths {
		data, err := readAt(source, name, maxFileBytes)
		if err != nil {
			return "", err
		}
		if err := writePrivate(dir, name, data); err != nil {
			return "", err
		}
		receipts = append(receipts, Receipt{name, digest(data)})
	}
	receipt := struct {
		Sequence       int       `json:"sequence"`
		SideID         string    `json:"side_id"`
		AuditDirectory string    `json:"audit_directory"`
		Changes        []Receipt `json:"postimages"`
		Inputs         []Input   `json:"inputs"`
	}{sequence, state.ID, filepath.Base(filepath.Dir(state.Bundle)), receipts, inputs}
	return filepath.Base(dir), writeDocument(dir, "checkpoint.json", receipt)
}

func (r batchRuntime) discard(state batchState) {
	dir := filepath.Dir(state.Tree)
	if filepath.Dir(dir) == r.scratch && strings.HasPrefix(filepath.Base(dir), "trial-") {
		_ = os.RemoveAll(dir)
	}
}
