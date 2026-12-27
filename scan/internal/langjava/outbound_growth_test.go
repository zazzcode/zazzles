package langjava

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func outboundGrowthScan(t testing.TB, calls, comments int, helper bool) func() (*analysis.AnalysisReport, int) {
	t.Helper()
	padding := strings.Repeat("/**/", comments)
	signature := `@GetMapping("/one") ` + padding + "public void route()"
	inspect, destination := `"x"`, `"fixed"`
	if helper {
		signature = "private void relay" + padding + "(String value)"
		inspect, destination = "value", "value"
	}
	sink := "client.headForHeaders(" + destination + ")"
	body := strings.Repeat("client.inspect("+inspect+");", calls)
	method := signature + " { " + body + sink + "; }"
	src := outboundPrefix + method
	if helper {
		src += outboundHandler + ` { relay("x"); }`
	}
	raw := []byte(src + " }")
	sinkStart := strings.Index(src, sink)
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(parser.Close)
	// The straight-line walk charges only a helper visit, once for the entire declaration.
	wantSteps := 0
	if helper {
		tree := parser.Parse(raw, nil)
		defer tree.Close()
		start := uint(len(outboundPrefix))
		node := tree.RootNode().NamedDescendantForByteRange(start, start+uint(len(method)))
		if node.Kind() != "method_declaration" {
			t.Fatal(node.Kind())
		}
		wantSteps = int(node.DescendantCount())
	}
	return func() (*analysis.AnalysisReport, int) {
		s := &source{raw: raw, imports: map[string]importBinding{}, remaining: maxExpansion}
		out := &analysis.AnalysisReport{}
		if _, err := s.readCallables(parser, out, "C.java", nil); err != nil {
			t.Fatal(err)
		}
		steps := maxExpansion - s.remaining
		// The value walk visits no more nodes than the declaration has.
		if len(out.InvocationContexts) != 1 || steps < wantSteps || steps > 2*wantSteps {
			t.Fatalf("invocations %d, steps %d, want 1 and %d to twice that", len(out.InvocationContexts), steps, wantSteps)
		}
		// The final known call proves the walk reached the end of the method.
		if len(signature) > maxExcerptBytes {
			if len(out.Uses) != 0 || len(out.Gaps) != 1 || out.Gaps[0].Kind != "java_outbound_unresolved" ||
				out.Gaps[0].At.StartByte != sinkStart || out.Gaps[0].At.EndByte != sinkStart+len(sink) {
				t.Fatal(out.Uses, out.Gaps)
			}
			return out, steps
		}
		if len(out.Uses) != 1 || out.Uses[0].Sink.Text != sink || len(out.Gaps) != 0 {
			t.Fatal(out.Uses, out.Gaps)
		}
		if helper {
			checkOutboundGrowthTransfer(t, out.Uses[0].Outbound)
		}
		return out, steps
	}
}

func checkOutboundGrowthTransfer(t testing.TB, facts *analysis.OutboundFacts) {
	t.Helper()
	if facts == nil || facts.Provenance == nil || len(facts.Provenance.Origins) != 1 {
		t.Fatal(facts)
	}
	origin := facts.Provenance.Origins[0]
	if origin.Source.Text != `"x"` || len(origin.Transfers) != 2 || origin.Transfers[1].Text != "String value" {
		t.Fatal(origin)
	}
}

func TestJavaOutboundModifierGrowth(t *testing.T) {
	checkOutboundGrowth(t, false)
}

func TestJavaOutboundHelperGrowth(t *testing.T) {
	checkOutboundGrowth(t, true)
}

func checkOutboundGrowth(t *testing.T, helper bool) {
	t.Helper()
	allocs := func(calls, comments int) float64 {
		scan := outboundGrowthScan(t, calls, comments, helper)
		return testing.AllocsPerRun(3, func() { scan() })
	}
	// Exercise the smallest case as well as each large dimension in isolation.
	outboundGrowthScan(t, 1, 1, helper)()
	calls := allocs(128, 1)
	comments := allocs(1, 128)
	both := allocs(128, 128)
	// Allow 50% slack above the sum of the independent costs, including parsing.
	if both > 1.5*(calls+comments) {
		t.Fatalf("allocations with both dimensions large: %.0f, calls alone: %.0f, comments alone: %.0f", both, calls, comments)
	}
}

func BenchmarkJavaOutboundModifierGrowth(b *testing.B) {
	benchmarkOutboundGrowth(b, false)
}

func BenchmarkJavaOutboundHelperGrowth(b *testing.B) {
	benchmarkOutboundGrowth(b, true)
}

func benchmarkOutboundGrowth(b *testing.B, helper bool) {
	for _, calls := range []int{1, 32, 128} {
		for _, comments := range []int{1, 32, 128} {
			b.Run(fmt.Sprintf("calls=%d/comments=%d", calls, comments), func(b *testing.B) {
				scan := outboundGrowthScan(b, calls, comments, helper)
				b.ReportAllocs()
				var out *analysis.AnalysisReport
				var steps int
				for b.Loop() {
					out, steps = scan()
				}
				data, err := json.Marshal(out)
				if err != nil {
					b.Fatal(err)
				}
				b.ReportMetric(float64(steps), "steps/op")
				b.ReportMetric(float64(len(data)), "reportB/op")
			})
		}
	}
}
