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
			r.SchemaVersion = 3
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
			for i := range r.Uses {
				r.Uses[i].InputFacts = nil
				r.Uses[i].Components = nil
			}
			b, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			// E4 phase-2 Python file APIs retarget dynamic-vulnpy discovery bytes.
			// Phase 3B: fixtures moved to internal/langpy and internal/langjs; only the embedded root changed.
			// The limitation text about Express route chains changed (2026-12-15).
			want := map[string]string{"string-flow": "6ad6795835922060d93c4c8ff69824936919faadb24e8caa9be39d59b3b9a309", "javascript/grpc": "b10ef102249a786f43233a73f73c2d7446f2e74e48cd3e81a70a5a036306cc69", "typescript/grpc": "3cb88fa0202ec6afb0b5f1e1aa43f669af9608b205289bc5cf2242e815a98190", "javascript/graphql": "f201f6cb58f0d649085a08685cec6f508f6d0a03eb45c52f98128f5e89cd4958", "typescript/graphql": "6739fb87db3f2bc7313ca000b990997d24f9725140f51da0585ea7d68cb4c56b", "javascript/dynamic-dispatch": "7b9cd97ae821412710d8a0724f89ae024bb6a52b7f819d8a7eefebe710fc2002", "typescript/dynamic-dispatch": "64829c0acb93870dbb520ed304eaa1175c79e8c890729091c5bf52dc0cd68bd6", "python/routes": "3cc45de37c649c0bcad8da4d602ba35c4a90305cc9d33af1e6a1b0c13c96276b", "python/dynamic-vulnpy": "3fc8006914b70e719085e8ea900d4f992230ac17d7a18995ca063bffcf94ac99"}[fixture]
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
