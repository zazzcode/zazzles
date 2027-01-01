package langpy

import "testing"

func BenchmarkPythonCollectionWrite(b *testing.B) {
	for _, tc := range []struct {
		name, body string
		changed    bool
	}{
		{"first", "items.append(x); items.copy(); items.pop()", true},
		{"late", "items.copy(); other.append(x); items.pop()", true},
		{"miss", "items.copy(); items.sort(); items.reverse()", false},
		{"other", "other.append(x); other.pop()", false},
		{"assign", "items[0]=x", true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			m := pythonHTTPVerbSet(b, "items=['a']\n"+tc.body+"\n").modules["app.py"]
			if pythonCollectionMutated(m, "items") != tc.changed {
				b.Fatal(tc.body)
			}
			b.ReportAllocs()
			for b.Loop() {
				pythonCollectionMutated(m, "items")
			}
		})
	}
	for _, tc := range []struct {
		name, expr string
		stored     bool
	}{
		{"zero", "items.extend(x)", true},
		{"one", "items.insert(0,x)", true},
		{"absent", "items.add(x)", false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			s := pythonHTTPVerbSet(b, "def f(x):\n    items=[]\n    "+tc.expr+"\n")
			m := s.modules["app.py"]
			call := finalNameCalls(b, m.funcs["f"], 1)[0]
			fn := call.ChildByFieldName("function")
			obj, method := fn.ChildByFieldName("object"), pyText(m, fn.ChildByFieldName("attribute"))
			args := make([]pythonValue, len(pyArgs(call)))
			args[len(args)-1] = pythonValue{deps: []pythonDep{{key: "x"}}}
			f := pythonWitnessTestFlow(s, m, new(int))
			f.env["items"] = pythonValue{}
			if _, ok := f.containerWrite(call, obj, method, pythonValue{}, args); ok != tc.stored {
				b.Fatal(tc.expr)
			}
			b.ReportAllocs()
			for b.Loop() {
				f.containerWrite(call, obj, method, pythonValue{}, args)
			}
		})
	}
}
