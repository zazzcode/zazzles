package nativecandidate

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	trialManifestPath = "evidence/trials.json"
	trialWriteHold    = "trial_write_rejected"
)

type trialManifest struct {
	Schema     string      `json:"schema"`
	RequestID  string      `json:"request_id"`
	ParentTree string      `json:"parent_tree"`
	Attempts   []trialSlot `json:"attempts"`
}

type trialSlot struct {
	Slot         int    `json:"slot"`
	ExecutionSHA string `json:"execution_sha256"`
	Assessed     string `json:"after_assessment_time"`
	Hold         string `json:"hold,omitempty"`
	Invocations  int    `json:"invocations,omitempty"`
}

type candidatePacket struct {
	ID            string   `json:"candidate_id"`
	ComparisonID  string   `json:"comparison_id"`
	Parent        string   `json:"parent"`
	Precision     string   `json:"precision"`
	Qualification Receipt  `json:"qualification"`
	ExecutionSHA  string   `json:"execution_sha256"`
	Objective     Receipt  `json:"objective"`
	Changes       []Change `json:"changes"`
	Rows          []string `json:"rows"`
}

type rankEntry struct {
	packet      candidatePacket
	bands       [6]int
	bases       [2]int
	bytes       int
	invocations int
}

func writeDocument(dir, name string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return writePrivate(dir, name, data)
}

func readTrialManifest(root *os.Root, name, requestID, pin string, req Request) (trialManifest, []byte, error) {
	var manifest trialManifest
	raw, err := readAt(root, name, documentLimit)
	if err != nil || digest(raw) != pin ||
		decodeDocument(bytes.NewReader(raw), &manifest) != nil ||
		manifest.Schema != "zazzles.native.trials/v1" || manifest.RequestID != requestID ||
		!parentID.MatchString(manifest.ParentTree) || len(manifest.ParentTree) != len(req.Parent) ||
		len(manifest.Attempts) == 0 {
		return manifest, nil, errors.New("trusted trial manifest does not match request")
	}
	previous := -1
	planned := PlanAttempts(req)
	for _, attempt := range manifest.Attempts {
		if attempt.Slot <= previous || attempt.Slot >= len(planned) {
			return manifest, nil, errors.New("trial manifest does not follow the planned attempt order")
		}
		if attempt.Hold == trialWriteHold {
			commands, reason := recipeCommands(req, planned[attempt.Slot])
			expected := 1
			if len(commands.Observe) != 0 {
				expected++
			}
			if reason != "" || attempt.ExecutionSHA != "" || attempt.Assessed != "" || attempt.Invocations < 1 || attempt.Invocations > expected {
				return manifest, nil, errors.New("invalid trial write hold")
			}
		} else if attempt.Hold != "" || attempt.Invocations != 0 || !hasDigest(attempt.ExecutionSHA, "") {
			return manifest, nil, errors.New("invalid trial observation")
		}
		if attempt.Assessed != "" {
			if _, err := time.Parse(time.RFC3339, attempt.Assessed); err != nil {
				return manifest, nil, errors.New("invalid trial assessment time")
			}
		}
		previous = attempt.Slot
	}
	return manifest, raw, nil
}

// Retain only named postimages and public Audit bundle artifacts from the
// supervisor. Slots have a fixed layout and cannot supply another command.
func retainTrials(source *os.Root, sourceDir, result string, manifest trialManifest, raw []byte) error {
	if err := writePrivate(result, trialManifestPath, raw); err != nil {
		return err
	}
	for _, slot := range manifest.Attempts {
		if slot.Hold == trialWriteHold {
			continue
		}
		src := fmt.Sprintf("trial-%d", slot.Slot)
		dst := path.Join("evidence", src)
		local := filepath.Join(result, dst)
		if err := os.MkdirAll(filepath.Join(local, "postimages"), 0700); err != nil {
			return err
		}
		execution, executionBytes, err := readTrialExecution(source, src, slot.ExecutionSHA)
		if err != nil {
			return err
		}
		if err := writePrivate(local, "execution.json", executionBytes); err != nil {
			return err
		}
		if !materialized(execution) {
			if err := checkFailedExecution(source, src, execution, slot); err != nil {
				return err
			}
			continue
		}
		if err := retainPostimages(source, src, local, execution.Changes); err != nil {
			return err
		}
		after, err := checkedHandle(sourceDir, path.Join(src, "after"))
		if err != nil {
			return err
		}
		if err := copyBundle(after, filepath.Join(local, "after")); err != nil {
			return err
		}
	}
	return nil
}

func checkFailedExecution(root *os.Root, prefix string, execution isolatedExecutionReceipt, slot trialSlot) error {
	if execution.AfterID != "" || len(execution.Changes) != 0 || slot.Assessed != "" {
		return errors.New("failed resolver supplied materialized evidence")
	}
	if _, err := root.Lstat(path.Join(prefix, "after")); !errors.Is(err, os.ErrNotExist) {
		return errors.New("failed resolver supplied an after bundle")
	}
	return nil
}

func retainPostimages(source *os.Root, src, dest string, changes []Change) error {
	remaining := int64(maxTrialArchiveBytes)
	for i, change := range changes {
		name := path.Join("postimages", strconv.Itoa(i))
		data, err := readReceipt(source, Receipt{path.Join(src, name), change.After}, min(remaining, maxFileBytes))
		if err != nil {
			return err
		}
		remaining -= int64(len(data))
		if err := writePrivate(dest, name, data); err != nil {
			return err
		}
	}
	return nil
}

func readTrialExecution(root *os.Root, slot, hash string) (isolatedExecutionReceipt, []byte, error) {
	var execution isolatedExecutionReceipt
	data, err := readReceipt(root, Receipt{path.Join(slot, "execution.json"), hash}, documentLimit)
	if err != nil || decodeDocument(bytes.NewReader(data), &execution) != nil || len(execution.Changes) > 2048 {
		return execution, nil, errors.New("invalid trusted execution receipt")
	}
	return execution, data, nil
}

func proposeTrialResult(ctx context.Context, client AuditClient, src, before, dest, work, trialFile, trialPin string, req Request, held Result, retain func(string) error, comparisons map[string]qualificationComparison) (Result, error) {
	file, err := outputPath(trialFile)
	if err != nil {
		return Result{}, err
	}
	source := filepath.Dir(file)
	if inside(src, source) || inside(source, src) || inside(before, source) || inside(source, before) ||
		inside(dest, source) || inside(source, dest) {
		return Result{}, errors.New("overlapping trial manifest directory")
	}
	client, err = client.trusted(source)
	if err != nil {
		return Result{}, err
	}
	origin, err := os.OpenRoot(source)
	if err != nil {
		return Result{}, err
	}
	defer origin.Close()
	manifest, raw, err := readTrialManifest(origin, filepath.Base(file), held.RequestID, trialPin, req)
	if err != nil {
		return Result{}, err
	}
	stage := filepath.Join(work, "result")
	if err := retain(stage); err != nil {
		return Result{}, err
	}
	if err := retainTrials(origin, source, stage, manifest, raw); err != nil {
		return Result{}, err
	}
	if err := writeDocument(stage, "request.json", req); err != nil {
		return Result{}, err
	}
	root, err := os.OpenRoot(stage)
	if err != nil {
		return Result{}, err
	}
	defer root.Close()

	pair := AuditPair{Before: filepath.Join(stage, "evidence/before"), After: filepath.Join(stage, "evidence/before"), Objective: filepath.Join(stage, "evidence/objective.json")}
	if err := client.Verify(ctx, pair, *held.Comparison); err != nil {
		return Result{}, err
	}
	if err := client.checkBaselineTargets(ctx, pair, req, *held.Comparison); err != nil {
		return Result{}, err
	}
	res, _, err := evaluateTrialResult(ctx, client, root, stage, req, held, manifest, true, comparisons)
	if err != nil {
		return Result{}, err
	}
	res.TrialsSHA256 = digest(raw)
	if err := writeDocument(stage, "result.json", res); err != nil {
		return Result{}, err
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	// The complete directory becomes visible in one rename. Never replace a
	// preexisting, empty or incomplete output.
	if _, statErr := os.Lstat(dest); errors.Is(statErr, os.ErrNotExist) {
		if err := os.Rename(stage, dest); err == nil {
			return res, nil
		}
	} else if statErr != nil {
		return Result{}, statErr
	}
	var verified []candidatePacket
	saved, err := inspectProposal(ctx, client, dest, &verified)
	if err != nil || !reflect.DeepEqual(saved, res) {
		return Result{}, errors.New("existing result incomplete or conflicting")
	}
	return saved, nil
}

func inspectTrialResult(ctx context.Context, client AuditClient, root *os.Root, dir string, req Request, saved Result, packets *[]candidatePacket) (Result, error) {
	held, err := expectedHeldResult(req, saved.Comparison, saved.AuditSHA256)
	if err != nil {
		return Result{}, err
	}
	manifest, raw, err := readTrialManifest(root, trialManifestPath, held.RequestID, os.Getenv("ZAZZLES_NATIVE_TRIALS_SHA256"), req)
	if err != nil {
		return Result{}, err
	}
	res, candidates, err := evaluateTrialResult(ctx, client, root, dir, req, held, manifest, false, nil)
	res.TrialsSHA256 = digest(raw)
	if err != nil || !reflect.DeepEqual(res, saved) {
		return Result{}, errors.New("saved trial result differs from verified evidence")
	}
	if packets != nil {
		*packets = candidates
	}
	return res, nil
}

func evaluateTrialResult(ctx context.Context, client AuditClient, root *os.Root, dir string, req Request, result Result, manifest trialManifest, publish bool, comparisons map[string]qualificationComparison) (Result, []candidatePacket, error) {
	attempts := PlanAttempts(req)
	var eligible []rankEntry
	for _, slot := range manifest.Attempts {
		record := &result.Attempts[slot.Slot]
		if slot.Hold == trialWriteHold {
			record.Invocations, record.Reason = slot.Invocations, slot.Hold
			continue
		}
		var replay *qualificationComparison
		if captured, ok := comparisons[slot.ExecutionSHA]; ok {
			replay = &captured
		}
		entry, reason, err := evaluateTrial(ctx, client, root, dir, req, manifest, slot, attempts[slot.Slot], *result.Comparison, result.AuditSHA256, publish, replay)
		if err != nil {
			return Result{}, nil, err
		}
		record.Invocations = entry.invocations
		record.Reason = reason
		if entry.packet.ID != "" {
			record.Disposition, record.CandidateID = "eligible", entry.packet.ID
			record.ComparisonID, record.ChangedFiles = entry.packet.ComparisonID, len(entry.packet.Changes)
			eligible = append(eligible, entry)
		}
	}
	slices.SortFunc(eligible, compareCandidates)
	packets := make([]candidatePacket, 0, len(eligible))
	for _, entry := range eligible {
		result.Ranked = append(result.Ranked, entry.packet.ID)
		packets = append(packets, entry.packet)
	}
	return result, packets, nil
}

func evaluateTrial(ctx context.Context, client AuditClient, root *os.Root, dir string, req Request, manifest trialManifest, slot trialSlot, attempt Attempt, baseline ComparisonRef, auditSHA string, publish bool, comparison *qualificationComparison) (rankEntry, string, error) {
	prefix := fmt.Sprintf("evidence/trial-%d", slot.Slot)
	execution, _, err := readTrialExecution(root, prefix, slot.ExecutionSHA)
	if err != nil {
		return rankEntry{}, "", err
	}
	if err := validateExecution(execution, req, attempt, manifest.RequestID); err != nil {
		return rankEntry{}, "", err
	}
	observed := rankEntry{invocations: 1}
	if execution.Preview != nil {
		observed.invocations++
	}
	if !materialized(execution) {
		if err := checkFailedExecution(root, prefix, execution, slot); err != nil {
			return rankEntry{}, "", err
		}
		corpus, err := frozenCaptureHash(filepath.Join(dir, "evidence/before"))
		if err != nil || corpus != execution.CorpusSHA {
			return rankEntry{}, "", errors.New("failed attempt used a different corpus")
		}
		return observed, "resolver_failed", nil
	}
	item := Item{RequestID: manifest.RequestID, Parent: req.Parent, PolicyID: req.PolicyID,
		BeforeID: req.BeforeID, AfterID: execution.AfterID,
		Objective: Receipt{"evidence/objective.json", req.ObjectiveSHA256}, Inputs: req.Inputs, Changes: execution.Changes}
	if err := item.checkChanges(); err != nil {
		return rankEntry{}, "", err
	}
	replacements := make([]Receipt, 0, len(item.Changes))
	for i, change := range item.Changes {
		replacements = append(replacements, Receipt{path.Join(prefix, "postimages", strconv.Itoa(i)), change.After})
	}
	patch := qualifiedPatch{
		Schema: "zazzles.native.qualification/v1", Request: Receipt{"request.json", strings.TrimPrefix(manifest.RequestID, "q-")},
		Execution: Receipt{path.Join(prefix, "execution.json"), slot.ExecutionSHA},
		Recipe:    attempt.Recipe, Target: attempt.Target, ParentTree: manifest.ParentTree, AuditSHA256: auditSHA,
		Before: "evidence/before", After: path.Join(prefix, "after"), AfterAssessed: slot.Assessed, Replacements: replacements,
	}
	verified, err := verifyQualification(ctx, client, root, dir, patch, req, item, slot.ExecutionSHA, &baseline, comparison)
	switch {
	case errors.Is(err, errCandidateIneligible):
		if len(item.Changes) == 0 {
			return observed, "unchanged", nil
		}
		return observed, "comparison_held", nil
	case errors.Is(err, errFlexEquivalence):
		return observed, "flex_equivalence_unknown", nil
	case errors.Is(err, errComposerPlugin):
		return observed, "composer_plugin_unqualified", nil
	case err != nil:
		return rankEntry{}, "", err
	case len(item.Changes) == 0:
		return rankEntry{}, "", errors.New("unchanged inputs cannot support an eligible clear")
	}
	cmd, _ := recipeCommands(req, attempt)
	if len(cmd.Observe) > 0 && execution.Preview == nil {
		return observed, "preview_unobserved", nil
	}
	patch.Comparison = verified.Reference
	id := patch.candidateID(item, req)
	encoded, err := json.Marshal(patch)
	if err != nil {
		return rankEntry{}, "", err
	}
	handle := path.Join(prefix, "qualification.json")
	if publish {
		err = writePrivate(dir, handle, encoded)
	} else {
		var stored []byte
		stored, err = readAt(root, handle, documentLimit)
		if err == nil && !bytes.Equal(stored, encoded) {
			err = errors.New("qualification receipt changed")
		}
	}
	if err != nil {
		return rankEntry{}, "", err
	}
	packet := candidatePacket{ID: id, ComparisonID: patch.Comparison.ComparisonID, Parent: req.Parent,
		Qualification: Receipt{handle, digest(encoded)}, ExecutionSHA: slot.ExecutionSHA,
		Objective: item.Objective, Changes: item.Changes, Rows: patch.Comparison.Rows}
	entry := rankCandidate(packet, verified)
	entry.invocations = observed.invocations
	return entry, "qualified", nil
}

func rankCandidate(packet candidatePacket, observation qualifiedObservation) rankEntry {
	entry := rankEntry{packet: packet}
	for _, row := range observation.Rows {
		band := slices.Index([]string{"critical", "high", "moderate", "low", "info", "unknown"}, row.Advisory.Before.Band)
		if band < 0 {
			band = len(entry.bands) - 1
		}
		entry.bands[band]++
		if strings.HasSuffix(row.MatchBasis, "+common_predicate") {
			entry.bases[0]++
		} else {
			entry.bases[1]++
		}
		if entry.packet.Precision == "" {
			entry.packet.Precision = row.Precision
		} else if entry.packet.Precision != row.Precision {
			entry.packet.Precision = "mixed"
		}
	}
	for _, data := range observation.Replacements {
		entry.bytes += len(data)
	}
	return entry
}

func compareCandidates(a, b rankEntry) int {
	return cmp.Or(slices.Compare(b.bands[:], a.bands[:]), slices.Compare(b.bases[:], a.bases[:]),
		cmp.Compare(a.bytes, b.bytes), strings.Compare(a.packet.ID, b.packet.ID))
}
