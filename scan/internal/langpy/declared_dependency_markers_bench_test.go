package langpy

import "testing"

// BenchmarkPythonDependencyMarkers isolates the reader walk from parsing
// to compare the cost of a match, a miss and nested calls.
func BenchmarkPythonDependencyMarkers(b *testing.B) {
	const imports = "import fastapi as api\nfrom typing import Annotated"
	for _, tc := range []struct {
		name, param, field string
		want               bool
	}{
		{"hit", "q = api.Depends(load)", "value", true},
		{"miss", "q = api.Query(load)", "value", false},
		{"nested", "q = wrap(other(), api.Security(load))", "value", true},
		{"type", "q: Annotated[str, api.params.Depends(load)]", "type", true},
		{"plain", "q: str", "type", false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f, param := dependencyMarkerFlow(b, imports, tc.param)
			node := param.ChildByFieldName(tc.field)
			if node == nil || f.pythonDependencyBinding(node) != tc.want {
				b.Fatal(tc.param)
			}
			b.ReportAllocs()
			for b.Loop() {
				f.pythonDependencyBinding(node)
			}
		})
	}
}
