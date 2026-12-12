package workflow

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/nativecandidate"
)

// Field order and length prefixes are part of the public v1 objective ID.
// Audit remains authoritative for interpreting and resolving these selections.
type boundedObjective struct {
	Schema   string           `json:"schema"`
	Kind     string           `json:"kind"`
	Before   string           `json:"before_id"`
	Projects []auditSelection `json:"projects"`
	Scope    string           `json:"scope"`
	Targets  []auditTarget    `json:"targets"`
}

type auditSelection struct {
	Dir       string   `json:"dir"`
	Ecosystem string   `json:"ecosystem"`
	Members   []string `json:"members"`
}

type auditTarget struct {
	Dir       string `json:"dir"`
	Ecosystem string `json:"ecosystem"`
	Unit      string `json:"unit"`
	ID        string `json:"id"`
	Advisory  string `json:"advisory"`
}

func (t auditTarget) key() string {
	return strings.Join([]string{t.Unit, t.Ecosystem + ":" + t.Dir, t.ID, t.Advisory}, "|")
}

type objectiveIdentity struct {
	ID   string   `json:"objective_id"`
	Keys []string `json:"expected_targets"`
}

func objectivePin(path string) (objectiveIdentity, error) {
	o, err := loadObjective(path)
	if err != nil {
		return objectiveIdentity{}, err
	}
	pin, _ := o.identity()
	return pin, nil
}

func loadObjective(path string) (boundedObjective, error) {
	o, err := readFile[boundedObjective](path)
	if err != nil {
		return o, err
	}
	if o.Schema != "zazzles.audit.comparison-objective/v1" || o.Kind != "bounded" || !taggedDigest(o.Before, "s-") || len(o.Projects) == 0 || len(o.Targets) == 0 || (o.Scope != "all" && o.Scope != "prod") {
		return o, errors.New("expected bounded Audit v1 objective")
	}
	for _, p := range o.Projects {
		slices.Sort(p.Members)
	}
	slices.SortFunc(o.Projects, func(a, b auditSelection) int { return cmp.Compare(a.Ecosystem+":"+a.Dir, b.Ecosystem+":"+b.Dir) })
	slices.SortFunc(o.Targets, func(a, b auditTarget) int { return cmp.Compare(a.key(), b.key()) })
	for i, t := range o.Targets {
		if i > 0 && t.key() == o.Targets[i-1].key() {
			return o, errors.New("duplicate objective target")
		}
	}
	return o, nil
}

func (o boundedObjective) identity() (objectiveIdentity, []byte) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(o) // Only strings and slices of strings or structs.
	raw := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	var framed []byte
	for _, part := range [][]byte{[]byte(comparisonSchema + " objective"), raw} {
		framed = binary.BigEndian.AppendUint64(framed, uint64(len(part)))
		framed = append(framed, part...)
	}
	pin := objectiveIdentity{ID: "o-" + hash(framed)}
	for _, t := range o.Targets {
		pin.Keys = append(pin.Keys, t.key())
	}
	return pin, raw
}

func compareObjective(r CompareRequest, compare func(string) ([]byte, error)) (ComparisonReceipt, error) {
	data, err := compare(r.Objective)
	if err == nil {
		return qualifyComparison(r, data)
	}
	if !errors.Is(err, nativecandidate.ErrSummaryOverflow) {
		return ComparisonReceipt{}, err
	}
	o, err := loadObjective(r.Objective)
	if err != nil {
		return ComparisonReceipt{}, err
	}
	pin, _ := o.identity()
	expected := slices.Clone(r.Targets)
	slices.Sort(expected)
	if pin.ID != r.ObjectiveID || o.Before != r.BeforeID || !slices.Equal(pin.Keys, expected) {
		return ComparisonReceipt{}, errors.New("overflowed objective differs from pinned identity or target set")
	}
	dir, err := os.MkdirTemp("", "audit-objective-")
	if err != nil {
		return ComparisonReceipt{}, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "part.json")
	result := ComparisonReceipt{Before: r.BeforeID, After: r.AfterID, Objective: r.ObjectiveID}
	// Depth-first traversal keeps the canonical order and only one detail stream live.
	var split func([]auditTarget) error
	split = func(targets []auditTarget) error {
		if len(targets) < 2 {
			return errors.New("single target exceeds Audit summary limit; retain evidence and request a larger Audit output format")
		}
		mid := len(targets) / 2
		for _, group := range [][]auditTarget{targets[:mid], targets[mid:]} {
			part := o
			part.Targets = group
			child, raw := part.identity()
			if err := os.WriteFile(path, raw, 0600); err != nil {
				return err
			}
			stream, err := compare(path)
			if errors.Is(err, nativecandidate.ErrSummaryOverflow) {
				if err := split(group); err != nil {
					return err
				}
				continue
			}
			if err != nil {
				return err
			}
			req := r
			req.ObjectiveID, req.Targets = child.ID, child.Keys
			proof, err := qualifyComparison(req, stream)
			if err != nil {
				return err
			}
			if result.whole != "" && result.whole != proof.whole {
				return errors.New("whole comparison changed across objective parts")
			}
			result.whole = proof.whole
			result.Parts = append(result.Parts, proof)
			result.Targets = append(result.Targets, proof.Targets...)
		}
		return nil
	}
	if err := split(o.Targets); err != nil {
		return ComparisonReceipt{}, err
	}
	if !slices.Equal(result.Targets, expected) {
		return ComparisonReceipt{}, errors.New("incomplete objective partition")
	}
	manifest, _ := json.Marshal(result)
	result.Evidence = hash(manifest)
	result.Comparison = "agent-partition-v1-" + result.Evidence
	return result, nil
}
