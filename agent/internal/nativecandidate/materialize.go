package nativecandidate

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type materialization struct {
	target, snapshot, work, before, objective, dest string
	comparisons                                     map[string]qualificationComparison
}

type fixtureJob struct {
	ToolSHA     string          `json:"tool_sha256"`
	Declaration json.RawMessage `json:"declaration"`
	Commands    RecipeCommands  `json:"commands"`
	LogBytes    int             `json:"log_bytes"`
}

var errUnsupportedFixture = errors.New("inputs do not match the frozen fixture")

type fixtureObservation struct {
	WriteRejected int                 `json:"write_rejected,omitempty"`
	Unsupported   bool                `json:"unsupported,omitempty"`
	Exit          int                 `json:"exit"`
	Preview       *commandObservation `json:"preview,omitempty"`
}

// Only the single-root npm fixture driver is connected to dispatch. Other
// qualified tool outputs can still enter through the trusted manifest path.
func materializeProposal(ctx context.Context, client AuditClient, job materialization, req Request, held Result) (string, string, error) {
	if req.Ecosystem != "npm" || req.Tool.Version != "12.2.0" || req.Project != "." || len(req.Parent) != 40 ||
		!slices.Equal(req.Members, []string{"."}) || !slices.Equal(req.AllowedPaths, []string{"package-lock.json"}) ||
		held.Comparison.Binding != "bound" || held.Comparison.Status != "complete" || held.Comparison.Result != "open" {
		return "", "", nil
	}
	names := make([]string, len(req.Inputs))
	for i, input := range req.Inputs {
		names[i] = input.Path
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{".npmrc", "package-lock.json", "package.json"}) {
		return "", "", nil
	}
	if os.Getenv("ZAZZLES_NATIVE_OCI_IMAGE_ID") != req.Image {
		return "", "", errors.New("independently approved fixture image required")
	}
	if _, err := os.Lstat(job.dest); !errors.Is(err, os.ErrNotExist) {
		return "", "", errors.New("materialization result already exists or is unavailable")
	}
	tree, err := checkMaterializationParent(ctx, req, job.target)
	if err != nil {
		return "", "", err
	}
	docker, err := exec.LookPath("docker")
	if err != nil {
		return "", "", err
	}
	dockerClient, err := (AuditClient{Binary: docker}).trusted(job.target, job.work)
	if err != nil {
		return "", "", err
	}
	corpus, declaration, err := fixturePolicy(job.before)
	if err != nil {
		return "", "", err
	}
	pair := AuditPair{job.before, job.before, job.objective}
	if err := client.checkBaselineTargets(ctx, pair, req, *held.Comparison); err != nil {
		return "", "", err
	}
	executor := ociExecutor{docker: dockerClient.Binary, image: req.Image, budget: req.Budget}
	trials := filepath.Join(job.work, "supervised")
	if err := os.Mkdir(trials, 0700); err != nil {
		return "", "", err
	}
	manifest := trialManifest{Schema: "zazzles.native.trials/v1", RequestID: held.RequestID, ParentTree: tree}
	for i, attempt := range PlanAttempts(req) {
		commands, reason := recipeCommands(req, attempt)
		if reason != "" {
			continue
		}
		slot, err := executeFixtureSlot(ctx, executor, client, job, req, held.RequestID, corpus,
			attempt, fixtureJob{req.Tool.SHA256, declaration, commands, req.Budget.LogBytes}, filepath.Join(trials, fmt.Sprintf("trial-%d", i)))
		if err == errUnsupportedFixture {
			return "", "", nil
		}
		if err != nil {
			return "", "", err
		}
		slot.Slot = i
		manifest.Attempts = append(manifest.Attempts, slot)
	}
	if len(manifest.Attempts) == 0 {
		return "", "", nil
	}
	if _, err := checkMaterializationParent(ctx, req, job.target); err != nil {
		return "", "", err
	}
	raw, err := json.Marshal(manifest)
	if err != nil {
		return "", "", err
	}
	if err := writePrivate(trials, "trials.json", raw); err != nil {
		return "", "", err
	}
	return filepath.Join(trials, "trials.json"), digest(raw), nil
}

func checkMaterializationParent(ctx context.Context, req Request, target string) (string, error) {
	git, err := newGitCommand(ctx, target)
	if err != nil {
		return "", err
	}
	top, err := git("rev-parse", "--show-toplevel")
	if err != nil || strings.TrimSuffix(top, "\n") != target {
		return "", errors.New("materialization target must be a worktree root")
	}
	head, err := git("rev-parse", "--verify", "HEAD")
	if err != nil || strings.TrimSuffix(head, "\n") != req.Parent {
		return "", errors.New("materialization target has a different Git parent")
	}
	tree, err := git("rev-parse", "--verify", "HEAD^{tree}")
	if err != nil || !parentID.MatchString(strings.TrimSuffix(tree, "\n")) {
		return "", errors.New("materialization target tree unavailable")
	}
	tree = strings.TrimSuffix(tree, "\n")
	names := make([]string, len(req.Inputs))
	for i, input := range req.Inputs {
		names[i] = input.Path
	}
	blobs, err := trackedGitInputs(git, tree, names)
	if err != nil {
		return "", err
	}
	for _, name := range names {
		raw, err := git("hash-object", "--no-filters", "--", name)
		if err != nil || strings.TrimSuffix(raw, "\n") != blobs[name] {
			return "", errors.New("trial input bytes differ from the reviewed Git tree")
		}
	}
	status, err := safeGitStatus(git)
	if err != nil || status != "" {
		return "", errors.New("materialization target is not clean")
	}
	if _, err := packTrialInputs(target, req); err != nil {
		return "", err
	}
	return tree, nil
}

func fixturePolicy(before string) (string, json.RawMessage, error) {
	corpus, err := frozenCaptureHash(before)
	if err != nil {
		return "", nil, err
	}
	root, err := os.OpenRoot(before)
	if err != nil {
		return "", nil, err
	}
	defer root.Close()
	data, err := readAt(root, "raw/comparison-context.json", 4<<20)
	var saved struct {
		Declared json.RawMessage `json:"declared"`
	}
	if err != nil || json.Unmarshal(data, &saved) != nil || len(saved.Declared) == 0 {
		return "", nil, errors.New("frozen comparison declaration unavailable")
	}
	return corpus, saved.Declared, nil
}

func executeFixtureSlot(ctx context.Context, executor ociExecutor, client AuditClient, job materialization, req Request, requestID, corpus string, attempt Attempt, input fixtureJob, dir string) (trialSlot, error) {
	encoded, err := json.Marshal(input)
	if err != nil {
		return trialSlot{}, err
	}
	execution := isolatedExecutionReceipt{
		Schema: "zazzles.native.execution/v1", RequestID: requestID, Recipe: attempt.Recipe, Target: attempt.Target,
		Profile: req.Profile, Image: req.Image, Tool: req.Tool, BeforeID: req.BeforeID, CorpusSHA: corpus,
		Argv: input.Commands.Materialize, Executed: true, Inputs: req.Inputs, Changes: []Change{},
	}
	observed := fixtureObservation{}
	var bundle []byte
	changes, err := executor.transferTrial(ctx, req, job.snapshot, func(ctx context.Context, id string) error {
		raw, err := executor.runExec(ctx, id, bytes.NewReader(encoded), req.Budget.LogBytes,
			[]string{"node", "/opt/fixture/qualify.mjs", "--materialize", req.Parent})
		if err != nil {
			return err
		}
		if err := decodeDocument(bytes.NewReader(raw), &observed); err != nil {
			return err
		}
		if observed.Unsupported {
			return errUnsupportedFixture
		}
		execution.Exit, execution.Preview = observed.Exit, observed.Preview
		if observed.WriteRejected != 0 {
			return errTrialOutput
		}
		if materialized(execution) {
			bundle, err = executor.runExec(ctx, id, nil, min(maxTrialArchiveBytes, req.Budget.ScratchMiB<<20),
				[]string{"/bin/tar", "-cf", "-", "-C", "/trial/.tmp/after", "."})
		}
		return err
	})
	if err == errTrialOutput || (err == nil && !materialized(execution) && len(changes) != 0) {
		invocations := observed.WriteRejected
		if invocations == 0 {
			invocations = 1
			if execution.Preview != nil {
				invocations++
			}
		}
		return trialSlot{Hold: trialWriteHold, Invocations: invocations}, nil
	}
	if err != nil {
		return trialSlot{}, err
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		return trialSlot{}, err
	}
	slot := trialSlot{}
	var comparison qualificationComparison
	if materialized(execution) {
		slot.Assessed, comparison, execution.Changes, err = saveMaterialization(ctx, client, job, dir, req, bundle, changes)
		if err != nil {
			return trialSlot{}, err
		}
		execution.AfterID = comparison.ref.AfterID
	}
	raw, err := json.Marshal(execution)
	if err != nil {
		return trialSlot{}, err
	}
	if err := writePrivate(dir, "execution.json", raw); err != nil {
		return trialSlot{}, err
	}
	slot.ExecutionSHA = digest(raw)
	if materialized(execution) {
		job.comparisons[slot.ExecutionSHA] = comparison
	}
	return slot, nil
}

func saveMaterialization(ctx context.Context, client AuditClient, job materialization, dir string, req Request, bundle []byte, changes map[string][]byte) (string, qualificationComparison, []Change, error) {
	after := filepath.Join(dir, "after")
	if err := unpackMaterializedBundle(after, bundle); err != nil {
		return "", qualificationComparison{}, nil, err
	}
	root, err := os.OpenRoot(after)
	if err != nil {
		return "", qualificationComparison{}, nil, err
	}
	defer root.Close()
	data, err := readAt(root, "raw/comparison-context.json", 4<<20)
	var capture struct {
		Observed struct {
			Assessed string `json:"assessed_at"`
		}
	}
	if err != nil || json.Unmarshal(data, &capture) != nil {
		return "", qualificationComparison{}, nil, errors.New("materialized Audit capture unavailable")
	}
	ref, details, err := client.readQualificationComparison(ctx, AuditPair{job.before, after, job.objective}, req.BeforeID)
	if err != nil && !errors.Is(err, errAuditMovement) {
		return "", qualificationComparison{}, nil, err
	}
	comparison := qualificationComparison{ref, details, err}
	if err := os.Mkdir(filepath.Join(dir, "postimages"), 0700); err != nil {
		return "", qualificationComparison{}, nil, err
	}
	ordered := make([]Change, 0, len(changes))
	for _, in := range req.Inputs {
		if replacement, ok := changes[in.Path]; ok {
			if err := writePrivate(dir, fmt.Sprintf("postimages/%d", len(ordered)), replacement); err != nil {
				return "", qualificationComparison{}, nil, err
			}
			ordered = append(ordered, Change{in.Path, in.Kind, in.SHA256, digest(replacement)})
		}
	}
	return capture.Observed.Assessed, comparison, ordered, nil
}

func unpackMaterializedBundle(dir string, data []byte) error {
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	reader := tar.NewReader(bytes.NewReader(data))
	for {
		entry, err := reader.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(strings.TrimPrefix(entry.Name, "./"), "/")
		if name == "" && entry.Name == "./" && entry.Typeflag == tar.TypeDir {
			continue
		}
		if !validPath(name) || name == "." {
			return errors.New("invalid bundle archive path")
		}
		if entry.Typeflag == tar.TypeDir {
			if err := os.MkdirAll(filepath.Join(dir, name), 0700); err != nil {
				return err
			}
			continue
		}
		if entry.Typeflag != tar.TypeReg || entry.Size < 0 || entry.Size > maxTrialArchiveBytes {
			return errors.New("invalid bundle archive entry")
		}
		raw, err := io.ReadAll(reader)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0700); err != nil {
			return err
		}
		if err := writePrivate(dir, name, raw); err != nil {
			return err
		}
	}
}
