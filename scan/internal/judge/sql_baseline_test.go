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
			r.Functions = nil // the function around an operation has its own tests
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
			want := map[string]string{"string-flow": "ece583d7f243f16ec059f15b6cc29ab573b006c47206cd55a78bb6ba3b068adb", "javascript/grpc": "e1b5c20a5a131553bf21258b588c3fdd96a6e0818214aa1e50f5c689b352a82a", "typescript/grpc": "aed83cb3f37c02c15052498fd51917f9a54fe87e9f23a75b74bf43a678e9d47f", "javascript/graphql": "5f7c0593e6cfc1f5d70239eee93e52fd99a9b788257d220393227d6d8613b32a", "typescript/graphql": "359c0410c2cf9ab556a42119ae5bb7972e60ce0951334edf613578da9b9a4a1f", "javascript/dynamic-dispatch": "ff800745d360474bfdff07c4bf8288c4bbf1ee41efafa648f6031015d53e7da7", "typescript/dynamic-dispatch": "5b9ab3733804724f7a5de37b1fac5132f6d1432ccecbad4414beef7fa2027466", "python/routes": "094519f4a8548a937a2642ca6c97d4a7c18828f039d1965e5d7c26a316a5805f", "python/dynamic-vulnpy": "66352c0cea06b6e7f3eea2cb6134f39826f32e125de59ca4ed64f3698ecd1bf9"}[fixture]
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
