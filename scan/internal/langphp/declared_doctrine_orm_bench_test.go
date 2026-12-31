package langphp

import (
	"strings"
	"testing"
)

// BenchmarkDoctrineORMParameters measures the shared parameter decision
// without any argument available to bind.
func BenchmarkDoctrineORMParameters(b *testing.B) {
	for _, tc := range []struct {
		method string
		ok     bool
	}{{"setparameter", true}, {"setparameters", true}, {"setparametex", false}, {"getquery", false}} {
		b.Run(tc.method, func(b *testing.B) {
			f := phpFlow{}
			v := phpValue{objectID: 1}
			method := strings.Clone(tc.method)
			var got phpValue
			var ok bool
			b.ReportAllocs()
			for b.Loop() {
				got, ok = f.doctrineORMParameters(nil, v, doctrineORMOperation(method), nil)
			}
			if ok != tc.ok || (got.objectID == 1) != tc.ok {
				b.Fatal("unexpected parameter answer")
			}
		})
	}
}

// BenchmarkDoctrineORMCall includes calls that miss one decision but
// continue into an existing builder text, fluent or finder check.
func BenchmarkDoctrineORMCall(b *testing.B) {
	for _, tc := range []struct {
		name, kind, method, result string
		ok                         bool
	}{
		{"wrong", "registry", "getentitymanager", "", false},
		{"finder", "repository", "findx", "", false},
		{"manager", "manager", "createquery", "", false},
		{"convert", "builder", "getQuery", "doctrine_query", true},
		{"text", "builder", "where", "doctrine_builder", true},
		{"bound", "builder", "setparameter", "doctrine_builder", true},
		{"fluent", "builder", "setmaxresults", "doctrine_builder", true},
		{"terminal", "query", "getresult", "", true},
		{"unknown", "query", "setmaxresultx", "doctrine_query", false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f := phpFlow{set: &phpSet{}, module: &phpModule{}, symfony: &symfonyProject{}}
			v := phpValue{binding: "doctrine_" + tc.kind}
			method := strings.Clone(tc.method)
			var got phpValue
			var ok bool
			b.ReportAllocs()
			for b.Loop() {
				f.set.objects = 0
				got, ok = f.doctrineSQLCall(nil, v, method, nil, nil)
			}
			if ok != tc.ok || got.binding != tc.result || len(f.gaps) != 0 {
				b.Fatal("unexpected dispatch")
			}
		})
	}
}
