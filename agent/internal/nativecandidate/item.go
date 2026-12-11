package nativecandidate

import (
	"errors"
	"io"
	"os"
	"path"
	"slices"
)

// Receipt identifies a private artifact under the approved run.
type Receipt struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// Change names an existing regular input and both exact byte digests.
type Change struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Before string `json:"before_sha256"`
	After  string `json:"after_sha256"`
}

type Item struct {
	Schema        string    `json:"schema"`
	Run           string    `json:"run"`
	ID            string    `json:"item_id"`
	RequestID     string    `json:"request_id"`
	CandidateID   string    `json:"candidate_id"`
	Parent        string    `json:"parent"`
	PolicyID      string    `json:"policy_id"`
	Plan          Receipt   `json:"plan"`
	Spec          Receipt   `json:"spec"`
	Approval      Receipt   `json:"approval"`
	Objective     Receipt   `json:"objective"`
	BeforeID      string    `json:"before_id"`
	AfterID       string    `json:"after_id"`
	ComparisonID  string    `json:"comparison_id"`
	Inputs        []Input   `json:"inputs"`
	Changes       []Change  `json:"changes"`
	Prerequisites []Receipt `json:"prerequisites"`
	Checks        []string  `json:"deciding_checks"`
	Rollback      Receipt   `json:"rollback"`
	Qualification *Receipt  `json:"qualification,omitempty"`
}

// DecodeItem checks document consistency. A decoded item alone has no write
// authority. Apply must independently validate the review and comparison.
func DecodeItem(reader io.Reader) (Item, error) {
	var i Item
	if err := decodeDocument(reader, &i); err != nil {
		return Item{}, err
	}
	if i.Schema != "zazzles.native.item/v1" || !label.MatchString(i.Run) || !label.MatchString(i.ID) || !hasDigest(i.RequestID, "q-") || !hasDigest(i.CandidateID, "n-") || !parentID.MatchString(i.Parent) || !hasDigest(i.PolicyID, "") || !hasDigest(i.BeforeID, "s-") || !hasDigest(i.AfterID, "s-") || i.BeforeID == i.AfterID || !hasDigest(i.ComparisonID, "x-") {
		return Item{}, errors.New("invalid item identity")
	}
	if len(i.Changes) == 0 || len(i.Changes) > len(i.Inputs) || len(i.Inputs) > 2048 || len(i.Checks) == 0 || i.Prerequisites == nil {
		return Item{}, errors.New("incomplete item inventory")
	}
	seen := map[string]bool{}
	for _, receipt := range i.receipts() {
		if !validPath(receipt.Path) || receipt.Path == "." || !hasDigest(receipt.SHA256, "") || seen[receipt.Path] {
			return Item{}, errors.New("invalid or repeated item receipt")
		}
		seen[receipt.Path] = true
	}
	for _, check := range i.Checks {
		if !label.MatchString(check) {
			return Item{}, errors.New("invalid deciding check ID")
		}
	}
	return i, i.checkChanges()
}

func (i Item) receipts() []Receipt {
	refs := []Receipt{i.Plan, i.Spec, i.Approval, i.Objective, i.Rollback}
	if i.Qualification != nil {
		refs = append(refs, *i.Qualification)
	}
	return append(refs, i.Prerequisites...)
}

// verifyReceipts checks artifact bytes only. Approval semantics and candidate
// eligibility must still be verified before the target can be opened for writes.
func (i Item) verifyReceipts(root *os.Root) error {
	remaining := int64(maxTrialArchiveBytes)
	for _, receipt := range i.receipts() {
		data, err := readAt(root, receipt.Path, min(remaining, maxFileBytes))
		if err != nil || digest(data) != receipt.SHA256 {
			return errors.New("item receipt missing or changed")
		}
		remaining -= int64(len(data))
	}
	return nil
}

func (i Item) checkChanges() error {
	pre := map[string]Input{}
	for _, in := range i.Inputs {
		if !validPath(in.Path) || in.Path == "." || pre[in.Path].Path != "" || !hasDigest(in.SHA256, "") {
			return errors.New("invalid item preimage inventory")
		}
		if !slices.ContainsFunc([]string{"npm", "pnpm", "python", "php"}, func(eco string) bool { return inputKind(eco, path.Base(in.Path), in.Kind) }) {
			return errors.New("unrecognized item input")
		}
		pre[in.Path] = in
	}
	for _, c := range i.Changes {
		in, ok := pre[c.Path]
		if !ok || c.Kind != in.Kind || (c.Kind != "lock" && c.Kind != "pins") || in.SHA256 != c.Before || !hasDigest(c.After, "") || c.After == c.Before {
			return errors.New("replacement does not match unique eligible input")
		}
		delete(pre, c.Path)
	}
	return nil
}

func readReceipt(root *os.Root, receipt Receipt, limit int64) ([]byte, error) {
	data, err := readAt(root, receipt.Path, limit)
	if err != nil || digest(data) != receipt.SHA256 {
		return nil, errors.New("receipt bytes differ from the reviewed digest")
	}
	return data, nil
}
