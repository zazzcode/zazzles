package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// evaluationTracePath holds the candidate ledger written with --evaluation-trace.
const evaluationTracePath = "raw/evaluation-trace.jsonl.gz"

// evaluationTrace stores each ledger entry once per project, action, package, release,
// outcome and edge results, with the copies that share it. Edges are written once each, under
// an "e-" ID, after the first row that names them.
type evaluationTrace struct {
	rows  []*traceRow
	byKey map[string]*traceRow
	// edges maps an edge's JSON to its first-appearance position.
	edges     map[string]int
	edgeOrder []string
}

type traceRow struct {
	Project   string            `json:"project"`
	Action    string            `json:"action"`
	Package   string            `json:"package"`
	Version   string            `json:"version"`
	Result    string            `json:"result"`
	Reason    string            `json:"reason,omitempty"`
	Basis     string            `json:"basis,omitempty"`
	Integrity string            `json:"integrity,omitempty"`
	Copies    []string          `json:"copies"`
	Locations []string          `json:"locations,omitempty"`
	Edges     []traceEdgeResult `json:"edges,omitempty"`
}

type traceEdgeResult struct {
	Edge   string `json:"edge"`
	Result string `json:"result"`
	Reason string `json:"reason,omitempty"`
	// key is the edge's JSON until the trace is encoded and edge IDs are known.
	key string
}

func newEvaluationTrace() *evaluationTrace {
	return &evaluationTrace{byKey: map[string]*traceRow{}, edges: map[string]int{}}
}

// collect moves every ledger entry of a project's candidates into the trace. A copy without
// an ID is listed by its location.
func (t *evaluationTrace) collect(candidates facts.ProjectCandidates, ids map[string]string) {
	for _, assessment := range candidates.Assessments {
		for _, result := range assessment.Results {
			for _, entry := range result.Ledger {
				row := traceRow{Project: candidates.Dir, Action: result.Action, Package: result.Package, Version: entry.Version,
					Result: entry.Result, Reason: entry.Reason, Basis: entry.Basis, Integrity: entry.Integrity, Copies: []string{}}
				for _, edge := range entry.Edges {
					data, _ := json.Marshal(edge.Edge)
					row.Edges = append(row.Edges, traceEdgeResult{Result: edge.Result, Reason: edge.Reason, key: string(data)})
				}
				key, _ := json.Marshal([]any{row.Project, row.Action, row.Package, row.Version, row.Result,
					row.Reason, row.Basis, row.Integrity, row.Edges, edgeKeys(row.Edges)})
				existing := t.byKey[string(key)]
				if existing == nil {
					existing = &row
					t.byKey[string(key)] = existing
					t.rows = append(t.rows, existing)
					for _, edge := range row.Edges {
						if _, seen := t.edges[edge.key]; !seen {
							t.edges[edge.key] = len(t.edgeOrder)
							t.edgeOrder = append(t.edgeOrder, edge.key)
						}
					}
				}
				if id := ids[assessment.Location]; id != "" {
					if !slices.Contains(existing.Copies, id) {
						existing.Copies = append(existing.Copies, id)
					}
				} else if !slices.Contains(existing.Locations, assessment.Location) {
					existing.Locations = append(existing.Locations, assessment.Location)
				}
			}
		}
	}
}

func edgeKeys(edges []traceEdgeResult) []string {
	keys := make([]string, 0, len(edges))
	for _, edge := range edges {
		keys = append(keys, edge.key)
	}
	return keys
}

// edgeIDs gives each edge "e-" and the first four hex digits of the SHA-256 of its JSON,
// extended one digit at a time while another edge shares the prefix.
func (t *evaluationTrace) edgeIDs() map[string]string {
	hashes := make([]string, len(t.edgeOrder))
	for i, key := range t.edgeOrder {
		sum := sha256.Sum256([]byte(key))
		hashes[i] = hex.EncodeToString(sum[:])
	}
	ids := make(map[string]string, len(t.edgeOrder))
	for i, key := range t.edgeOrder {
		length := 4
		for j := range hashes {
			for j != i && length < len(hashes[i]) && hashes[j][:length] == hashes[i][:length] {
				length++
			}
		}
		ids[key] = "e-" + hashes[i][:length]
	}
	return ids
}

// encode writes the rows in first-appearance order, each followed by the edges it is the
// first to name, as gzip-compressed JSON lines.
func (t *evaluationTrace) encode() ([]byte, error) {
	ids := t.edgeIDs()
	var out bytes.Buffer
	written := map[string]bool{}
	for _, row := range t.rows {
		for i := range row.Edges {
			row.Edges[i].Edge = ids[row.Edges[i].key]
		}
		line, err := json.Marshal(row)
		if err != nil {
			return nil, err
		}
		out.Write(line)
		out.WriteByte('\n')
		for _, edge := range row.Edges {
			if written[edge.key] {
				continue
			}
			written[edge.key] = true
			id, _ := json.Marshal(edge.Edge)
			out.WriteString(`{"edge":` + string(id))
			if edge.key != "{}" {
				out.WriteByte(',')
				out.WriteString(edge.key[1:])
			} else {
				out.WriteByte('}')
			}
			out.WriteByte('\n')
		}
	}
	return gzipBytes(out.Bytes())
}

// copyIDs maps each assessed copy's location to its ID.
func copyIDs(copies facts.ProjectCopies) map[string]string {
	ids := make(map[string]string, len(copies.Copies))
	for _, c := range copies.Copies {
		ids[c.Location] = c.ID
	}
	return ids
}

// referenceCopies writes the copy ID beside each location the recommendations and the plan
// name, and leaves the evaluator's ledger out of the companion.
func referenceCopies(candidates *facts.ProjectCandidates, ids map[string]string) {
	mark := func(list []facts.RecommendationCopy) {
		for i := range list {
			list[i].Copy = ids[list[i].Location]
		}
	}
	if candidates.Recommendations != nil {
		for i := range *candidates.Recommendations {
			r := &(*candidates.Recommendations)[i]
			mark(r.Covered)
			mark(r.Remaining)
		}
	}
	for i := range candidates.Joint {
		mark(candidates.Joint[i].Covered)
		mark(candidates.Joint[i].Remaining)
	}
	if plan := candidates.Plan; plan != nil {
		mark(plan.Remaining)
		for i := range plan.Reconciled {
			plan.Reconciled[i].Copy = ids[plan.Reconciled[i].Location]
		}
		plan.CoveredCopies = nil
		if len(plan.Covered) > 0 {
			plan.CoveredCopies = make([]string, len(plan.Covered))
			for i, location := range plan.Covered {
				plan.CoveredCopies[i] = ids[location]
			}
		}
	}
	for i := range candidates.Assessments {
		for j := range candidates.Assessments[i].Results {
			candidates.Assessments[i].Results[j].Ledger = nil
		}
	}
}
