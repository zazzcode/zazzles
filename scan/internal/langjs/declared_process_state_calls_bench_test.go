package langjs

import "testing"

// BenchmarkNodeProcessState keeps parsing outside the loop to isolate the two callers.
func BenchmarkNodeProcessState(b *testing.B) {
	for _, tc := range []struct {
		name, expr string
		want       bool
	}{
		{"memory", "process.memoryUsage()", true},
		{"cpu", "process.cpuUsage()", true},
		{"resource", "process.resourceUsage()", true},
		{"unknown", "process.other()", false},
		{"receiver", "other.cpuUsage()", false},
		{"property", "process.versions", true},
	} {
		b.Run("response/"+tc.name, func(b *testing.B) {
			f, call := processStateCall(b, "state.ts", "function handler(req,res){res.json("+tc.expr+")}", "res.json")
			if got := len(f.set.exposureOps(f.module, call)) == 1; got != tc.want {
				b.Fatalf("response result = %t, want %t", got, tc.want)
			}
			b.ReportAllocs()
			for b.Loop() {
				f.set.exposureOps(f.module, call)
			}
		})
		b.Run("document/"+tc.name, func(b *testing.B) {
			f, call := processStateCall(b, "state.ts", "read({openapi:'3.0.0',info:{},paths:{},value:"+tc.expr+"})", "read")
			root := call.ChildByFieldName("arguments").NamedChild(0)
			if _, got := f.set.inlineDocumentation(f.module, root); got != tc.want {
				b.Fatalf("document result = %t, want %t", got, tc.want)
			}
			b.ReportAllocs()
			for b.Loop() {
				f.set.inlineDocumentation(f.module, root)
			}
		})
	}
}
