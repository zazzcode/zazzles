package judge

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
	"testing"
)

func TestSQLDiscoveryBaseline(t *testing.T) {
	for _, fixture := range []string{"string-flow", "javascript/grpc", "typescript/grpc", "javascript/graphql", "typescript/graphql", "javascript/dynamic-dispatch", "typescript/dynamic-dispatch", "python/routes", "python/dynamic-vulnpy"} {
		t.Run(fixture, func(t *testing.T) {
			r, err := pipeline.Analyze(fixtureRoot(fixture), "")
			if err != nil {
				t.Fatal(err)
			}
			r.SensitiveFields = nil // which list of names was used is no SQL evidence
			// Command-injection candidates are a later family: this baseline freezes the
			// predecessor families, which must be byte-identical without them.
			predecessors := r.Uses[:0:0]
			for _, u := range r.Uses {
				if u.Kind != "command_execution_candidate" {
					predecessors = append(predecessors, u)
				}
			}
			r.Uses = predecessors
			r.Functions = nil      // the function around an operation has its own tests
			r.PackageFolders = nil // package folders have their own tests
			for i := range r.Uses {
				r.Uses[i].InputFacts = nil
				r.Uses[i].Components = nil
				r.Uses[i].FunctionID = ""
			}
			b, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			// E4 phase-2 Python file APIs retarget dynamic-vulnpy discovery bytes.
			// Phase 3B: fixtures moved to internal/langpy and internal/langjs; only the embedded root changed.
			// The limitation text about Express routes changed (2026-12-15, 2026-12-16).
			// The report carries this build's schema version (352 PR 1b); with 3
			// in its place each digest is the earlier one.
			// The SQL text records of string-flow and dynamic-vulnpy save a slice of
			// source (evidence wire version 9), so their context and IDs changed. string-flow no longer has the
			// place of a value in its SQL text (2026-12-28).
			want := map[string]string{"string-flow": "3b6511ee9d7dda47a1210af837cee976f78bd078488d759138e9dedeca8cdb53", "javascript/grpc": "48ae353e342d731aee7f2e562128032acd6e0cc8e3595b541721fa9f42fdad06", "typescript/grpc": "bda457d07ffd4614e8b550aad85b424257dff3d2015708c36ae4ee8d4115a264", "javascript/graphql": "cbe53a4b90e6f7004d1188f3e1bcbd2317ce3ce179d3ca3a8fe3374aeb3b8772", "typescript/graphql": "d415565bafcfeae1f8e58c1fd07a1aff54999aa9869eaddc7d4ea45837a9f615", "javascript/dynamic-dispatch": "7cd2ab3ae2caa2e54be3b24c9723a8e02f680df152455732d748cbe1e2cf83df", "typescript/dynamic-dispatch": "7bf7bfd95e0213981177a0fe0e63a3f4dfe459c8249b0a6316bc1f7b714ccc45", "python/routes": "ecccc6d1ea2ad59347a6221263c92e2e79a27d99efc9253af025d6905d328cf7", "python/dynamic-vulnpy": "11bdb6f6995c505e70597dffe0bfa5efc8d12cd0b3ab622a0014a5d130c25172"}[fixture]
			if got := fmt.Sprintf("%x", sha256.Sum256(b)); got != want {
				t.Fatalf("source/evidence/outcome baseline drift: got %s want %s", got, want)
			}
			for i := range r.Uses {
				analysispacks.Attach(&r.Uses[i])
			}
			c, _ := New("openai", "fixture-model", "test-key")
			for _, u := range r.Uses {
				if u.Kind == "sql_query_candidate" {
					p, e := c.payload(u)
					if e != nil {
						if u.Components == nil || u.Components.Failure == "" {
							t.Fatal(e)
						}
						continue
					}
					fmt.Printf("PAYLOAD %s %s %d\n", fixture, u.ID, len(p))
				}
			}
		})
	}
}
