package langpy

import (
	"slices"
	"strings"
	"testing"
)

func BenchmarkPythonHTTPVerbCalls(b *testing.B) {
	const source = `app.get('/a')
app.add_options('/b')
app.trace('/c')
app.route('/d', 'post', methods=['head', 'put', 'patch', 'delete', 'get', 'miss'])
bind({'get':'read', 'post':'write', 'trace':'unknown', 'head':'peek'})
`
	m := pythonHTTPVerbSet(b, source).modules["app.py"]
	calls := finalNameCalls(b, m.tree.RootNode(), 5)
	for i, tc := range []struct{ label, want string }{
		{"first", "GET"},
		{"last", "OPTIONS"},
		{"miss", ""},
		{"operands", "POST HEAD PUT PATCH DELETE GET"},
	} {
		b.Run(tc.label, func(b *testing.B) {
			call := calls[i]
			if got := methodsOfCall(m, call); !slices.Equal(got, strings.Fields(tc.want)) {
				b.Fatal(got)
			}
			b.ReportAllocs()
			for b.Loop() {
				methodsOfCall(m, call)
			}
		})
	}
	b.Run("table", func(b *testing.B) {
		call := calls[4]
		if got := verbTable(m, call); len(got) != 3 || got["HEAD"] != "peek" {
			b.Fatal(got)
		}
		b.ReportAllocs()
		for b.Loop() {
			verbTable(m, call)
		}
	})
	b.Run("handlers", func(b *testing.B) {
		s := pythonHTTPVerbSet(b, httpVerbClass)
		m := s.modules["app.py"]
		d := pythonDefinition{m, m.tree.RootNode().NamedChild(0)}
		g := generalReader{set: s}
		if got := g.handlers(d, nil); len(got) != 12 || got[11].verb != "OPTIONS" {
			b.Fatalf("got %d handlers", len(got))
		}
		b.ReportAllocs()
		for b.Loop() {
			g.handlers(d, nil)
		}
	})
}

func BenchmarkPythonHTTPVerbRoutes(b *testing.B) {
	s := pythonHTTPVerbSet(b, httpVerbResources)
	if got := s.routeEntries(); len(got) != 12 || got[0].route.Method != "OPTIONS" {
		b.Fatalf("got %d routes", len(got))
	}
	b.ReportAllocs()
	for b.Loop() {
		s.routeEntries()
	}
}
