package analysispacks

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestJavaSQLTextSelection(t *testing.T) {
	use := analysis.CandidateUse{
		Kind: "sql_query_candidate", EntryKind: "http",
		Sink:         analysis.Evidence{Span: analysis.Span{File: "Reader.java"}},
		APIModel:     SQLContract(SQLTextContract),
		Completeness: &analysis.Completeness{Evidence: map[string][]analysis.Evidence{"sink_binding": {{Kind: "sink_binding"}}}},
	}
	Attach(&use)
	if use.Components == nil || use.Components.Failure != "" || use.Components.Digest == "" {
		t.Fatalf("Java HTTP statement selection: %+v", use.Components)
	}
	selected := map[string]bool{}
	for _, v := range use.Components.Components {
		if strings.HasPrefix(v.ID, "api.") && v.ID != "api."+SQLTextContract || strings.HasPrefix(v.ID, "language.") && v.ID != "language.java" {
			t.Errorf("unexpected SQL component %s", v.ID)
		}
		selected[v.ID] = true
	}
	for _, id := range []string{"pack.sql", "entry.http", "api." + SQLTextContract, "language.java", "claim.sql", "evidence.sql"} {
		if !selected[id] {
			t.Errorf("missing %s", id)
		}
	}
	for _, id := range sqlContractIDs {
		if id == SQLTextContract {
			continue
		}
		other := use
		other.APIModel = SQLContract(id)
		if other.APIModel == nil {
			t.Fatalf("missing control %s", id)
		}
		if _, err := Select(other); err == nil {
			t.Errorf("selected foreign driver %s", id)
		}
	}
	for _, entry := range []string{"", "browser", "graphql", "grpc", analysis.FunctionEntryKind} {
		other := use
		other.EntryKind = entry
		if _, err := Select(other); err == nil {
			t.Errorf("selected Java entry %q", entry)
		}
	}
	other := use
	other.InputFacts = &analysis.InputFacts{Version: 1, Acquisition: "http"}
	if _, err := Select(other); err == nil {
		t.Error("accepted unrelated input facts")
	}
}
