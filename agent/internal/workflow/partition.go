package workflow

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io/fs"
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
	raw, err := objectiveBytes(path)
	if err != nil {
		return objectiveIdentity{}, err
	}
	o, err := parseObjective(raw)
	if err != nil {
		return objectiveIdentity{}, err
	}
	pin, _ := o.identity()
	return pin, nil
}

func objectiveBytes(path string) ([]byte, error) {
	return readDocumentBytes(os.DirFS(filepath.Dir(path)), filepath.Base(path), 1<<20)
}

func parseObjective(raw []byte) (boundedObjective, error) {
	o, err := Decode[boundedObjective](raw)
	if err != nil {
		return o, err
	}
	if o.Schema != "zazzles.audit.comparison-objective/v1" || o.Kind != "bounded" || !taggedDigest(o.Before, "s-") || len(o.Projects) == 0 || len(o.Targets) == 0 || (o.Scope != "all" && o.Scope != "prod") {
		return o, errors.New("expected bounded Audit v1 objective")
	}
	validPath := func(v string) bool { return fs.ValidPath(v) && !strings.ContainsAny(v, "\\\x00") }
	projects := make(map[string]bool, len(o.Projects))
	for _, p := range o.Projects {
		key := p.Ecosystem + ":" + p.Dir
		if projects[key] || !validPath(p.Dir) || p.Ecosystem == "" || len(p.Members) == 0 {
			return o, errors.New("invalid or duplicate objective project")
		}
		projects[key] = true
		slices.Sort(p.Members)
		for i, m := range p.Members {
			if !validPath(m) || (i > 0 && m == p.Members[i-1]) {
				return o, errors.New("invalid or duplicate objective member")
			}
		}
	}
	slices.SortFunc(o.Projects, func(a, b auditSelection) int { return cmp.Compare(a.Ecosystem+":"+a.Dir, b.Ecosystem+":"+b.Dir) })
	sortTargets(o.Targets)
	for i, t := range o.Targets {
		if !projects[t.Ecosystem+":"+t.Dir] || (t.Unit != "copy" && t.Unit != "record") || t.ID == "" || t.Advisory == "" {
			return o, errors.New("invalid or unselected objective target")
		}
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

func pinnedObjective(raw []byte, r CompareRequest) (boundedObjective, error) {
	o, err := parseObjective(raw)
	if err != nil {
		return o, err
	}
	pin, _ := o.identity()
	expected := slices.Clone(r.Targets)
	slices.Sort(expected)
	if pin.ID != r.ObjectiveID || o.Before != r.BeforeID || !slices.Equal(pin.Keys, expected) {
		return o, errors.New("objective differs from pinned identity or target set")
	}
	return o, nil
}

func compareObjective(r CompareRequest, compare func(string, string, string) ([]byte, error)) (ComparisonReceipt, error) {
	// The overflow diagnostic carries no objective ID. Give Audit the same
	// immutable input we will use to reconstruct the parent pin on overflow.
	raw, err := objectiveBytes(r.Objective)
	if err != nil {
		return ComparisonReceipt{}, err
	}
	dir, err := os.MkdirTemp("", "audit-objective-")
	if err != nil {
		return ComparisonReceipt{}, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "part.json")
	parent := filepath.Join(dir, "parent.json")
	if err := os.WriteFile(parent, raw, 0600); err != nil {
		return ComparisonReceipt{}, err
	}
	// Legacy small requests avoid copying the bundles. An overflow here
	// is only a signal to retry on a stable pair, never permission to split.
	if r.Manifest == "" {
		data, err := compare(r.Before, r.After, parent)
		if err == nil {
			return qualifyComparison(r, data)
		}
		if !errors.Is(err, nativecandidate.ErrSummaryOverflow) {
			return ComparisonReceipt{}, err
		}
	}
	o, err := pinnedObjective(raw, r)
	if err != nil {
		return ComparisonReceipt{}, err
	}
	before, after := filepath.Join(dir, "before"), filepath.Join(dir, "after")
	if err := nativecandidate.SnapshotBundle(r.Before, before); err != nil {
		return ComparisonReceipt{}, err
	}
	if err := nativecandidate.SnapshotBundle(r.After, after); err != nil {
		return ComparisonReceipt{}, err
	}
	r.Before, r.After = before, after
	data, err := compare(before, after, parent)
	splitNeeded := errors.Is(err, nativecandidate.ErrSummaryOverflow)
	var result ComparisonReceipt
	if !splitNeeded {
		if err != nil {
			return ComparisonReceipt{}, err
		}
		result, err = qualifyComparison(r, data)
		if err != nil || r.Manifest == "" {
			return result, err
		}
	}
	graph, digest, err := savedRelationships(r, o)
	if err != nil && r.Manifest != "" {
		return ComparisonReceipt{}, err
	}
	if err == nil {
		result.Relationships = graph.describe(r, o, digest)
	}
	if !splitNeeded {
		result.Relationships.evaluate(o, result.Targets)
		return result, nil
	}
	result.Before, result.After, result.Objective = r.BeforeID, r.AfterID, r.ObjectiveID
	// Depth-first traversal retains only one detail stream at a time.
	var split func([]auditTarget) error
	split = func(targets []auditTarget) error {
		if len(targets) < 2 {
			return errors.New("single target exceeds Audit summary limit; retain evidence and request a larger Audit output format")
		}
		for _, group := range graph.divide(targets) {
			part := o
			part.Targets = group
			child, raw := part.identity()
			if err := os.WriteFile(path, raw, 0600); err != nil {
				return err
			}
			stream, err := compare(r.Before, r.After, path)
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
	slices.Sort(result.Targets)
	expected := slices.Clone(r.Targets)
	slices.Sort(expected)
	if !slices.Equal(result.Targets, expected) {
		return ComparisonReceipt{}, errors.New("incomplete objective partition")
	}
	result.Relationships.evaluate(o, result.Targets)
	manifest, _ := json.Marshal(result)
	result.Evidence = hash(manifest)
	result.Comparison = "agent-partition-v1-" + result.Evidence
	return result, nil
}
