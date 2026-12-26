package langjava

import (
	"fmt"
	"strings"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func outboundModifierScan(t testing.TB, calls, comments int) func() {
	t.Helper()
	modifiers := strings.Repeat("/**/", comments) + "public "
	raw := []byte(outboundPrefix + `@GetMapping("/one") ` + modifiers + "void route() { " +
		strings.Repeat(`client.inspect("x");`, calls) + `client.headForHeaders("fixed"); } }`)
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(parser.Close)
	return func() {
		s := &source{raw: raw, imports: map[string]importBinding{}, remaining: maxExpansion}
		out := &analysis.AnalysisReport{}
		if _, err := s.readCallables(parser, out, "C.java", nil); err != nil {
			t.Fatal(err)
		}
		// The final known call proves the walk reached the end of the handler.
		if len(out.InvocationContexts) != 1 || s.remaining != maxExpansion {
			t.Fatal(out.InvocationContexts, s.remaining)
		}
		// The longer handler exceeds the evidence excerpt limit.
		if comments >= 128 {
			if len(out.Uses) != 0 || len(out.Gaps) != 1 || out.Gaps[0].Kind != "java_outbound_unresolved" {
				t.Fatal(out.Uses, out.Gaps)
			}
			return
		}
		if len(out.Uses) != 1 || out.Uses[0].Sink.Text != `client.headForHeaders("fixed")` || len(out.Gaps) != 0 {
			t.Fatal(out.Uses, out.Gaps)
		}
	}
}

func TestJavaOutboundModifierGrowth(t *testing.T) {
	allocs := func(calls, comments int) float64 {
		return testing.AllocsPerRun(3, outboundModifierScan(t, calls, comments))
	}
	calls := allocs(128, 1)
	comments := allocs(1, 128)
	both := allocs(128, 128)
	// Allow 50% slack above the sum of the independent costs, including parsing.
	if both > 1.5*(calls+comments) {
		t.Fatalf("allocations with both dimensions large: %.0f, calls alone: %.0f, comments alone: %.0f", both, calls, comments)
	}
}

func BenchmarkJavaOutboundModifierGrowth(b *testing.B) {
	for _, calls := range []int{1, 32, 128} {
		for _, comments := range []int{1, 32, 128} {
			b.Run(fmt.Sprintf("calls=%d/comments=%d", calls, comments), func(b *testing.B) {
				scan := outboundModifierScan(b, calls, comments)
				b.ReportAllocs()
				for b.Loop() {
					scan()
				}
			})
		}
	}
}
