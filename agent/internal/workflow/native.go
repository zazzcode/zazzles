package workflow

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/zazzcode/zazzles/agent/internal/nativecandidate"
)

type NativeApplyRequest struct {
	Recover  bool
	Run      string
	Pin      string
	Head     string
	Target   string
	ItemFile string
	Event    Event
}

func nativeItemMatches(finding *Item, intent Execution, item nativecandidate.Item, itemDigest string) error {
	if intent.NativeItem != itemDigest || intent.Spec != item.Spec.SHA256 || finding.Plan.Digest != item.Plan.SHA256 {
		return errors.New("native item differs from the intent, reviewed plan or specification")
	}
	for _, change := range item.Changes {
		if !slices.Contains(finding.Paths, change.Path) {
			return errors.New("native patch writes outside finding scope")
		}
	}
	return nil
}

// DispatchNative accepts one durable claim before invoking the existing
// qualified native apply. Once claimed, only observed effects can resolve it.
func DispatchNative(ctx context.Context, r NativeApplyRequest, audit AuditTool) (Report, error) {
	if !nativeDispatchSupported {
		return Report{}, errors.New("qualified native dispatch is unavailable on this platform")
	}
	root, err := os.OpenRoot(r.Run)
	if err != nil {
		return Report{}, err
	}
	defer root.Close()
	unlock, err := lockNative(root, r.Event.Finding)
	if err != nil {
		return Report{}, err
	}
	defer unlock()
	state, err := load(root, r.Pin)
	if err != nil {
		return Report{}, err
	}
	if state.Head != r.Head || r.Event.Action != "dispatch" {
		return Report{}, errors.New("native dispatch requires the exact current head and signed claim")
	}
	target, err := filepath.EvalSymlinks(r.Target)
	if err != nil || target != state.Input.TargetRoot || r.Target != target {
		return Report{}, errors.New("native target differs from the operator-pinned physical root")
	}
	fileInfo, err := os.Lstat(r.ItemFile)
	if err != nil || !fileInfo.Mode().IsRegular() || !filepath.IsAbs(r.ItemFile) || fileInfo.Size() > maxDocument {
		return Report{}, errors.New("native apply requires an absolute regular item file")
	}
	file, err := os.Open(r.ItemFile)
	if err != nil {
		return Report{}, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxDocument+1))
	if err != nil || len(data) > maxDocument {
		return Report{}, errors.New("cannot read bounded native item")
	}
	item, err := nativecandidate.DecodeItem(bytes.NewReader(data))
	if err != nil {
		return Report{}, err
	}
	digest := hash(data)
	if digest != os.Getenv("ZAZZLES_NATIVE_APPROVED_ITEM_SHA256") || DigestRevision(item.Parent) != state.Base {
		return Report{}, errors.New("native item lacks exact approved bytes or current Git parent")
	}
	finding := state.Items[r.Event.Finding]
	if finding == nil || finding.execution == nil {
		return Report{}, errors.New("native dispatch has no finding execution intent")
	}
	if err := nativeItemMatches(finding, *finding.execution, item, digest); err != nil {
		return Report{}, err
	}
	client, err := (nativecandidate.AuditClient{Binary: audit.Path}).VerifyBinary(audit.Digest, target, filepath.Dir(r.ItemFile))
	if err != nil {
		return Report{}, err
	}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	claimed, err := claimNative(state, r, finding)
	if err != nil {
		return Report{}, err
	}
	if code := nativecandidate.Run(ctx, client, []string{"apply", "--item", r.ItemFile, "--target", target}, io.Discard); code != 0 {
		return Report{}, errors.New("native apply did not report success; inspect and reconcile the recorded claim")
	}
	return claimed.Report(), nil
}

// claimNative allows recovery only for the exact unresolved claim. The
// existing write transaction reconciles mixed images or reads its receipt.
// The caller holds the per-finding native lock.
func claimNative(state *State, r NativeApplyRequest, finding *Item) (*State, error) {
	if !r.Recover {
		if r.Event.Previous != r.Head {
			return nil, errors.New("native claim is stale")
		}
		return appendEvent(r.Run, r.Pin, r.Event, true)
	}
	digest, err := eventDigest(r.Event)
	claimed, found := state.eventIDs[r.Event.ID]
	if err != nil || !found || claimed != digest || finding.dispatchClaim != r.Event.ID || finding.applied {
		return nil, errors.New("recovery requires the exact recorded unresolved native claim")
	}
	execution, err := Decode[Execution](r.Event.Data)
	if err != nil || finding.execution == nil || execution != *finding.execution {
		return nil, errors.New("recovery intent changed")
	}
	if err := state.beginPrerequisites(finding); err != nil {
		return nil, err
	}
	return state, nil
}
