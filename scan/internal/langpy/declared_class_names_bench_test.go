package langpy

import "testing"

func BenchmarkPythonClassNames(b *testing.B) {
	for _, tc := range []struct {
		name, mark string
		keep       bool
	}{
		{"raw", "staticmethod", true},
		{"qualified", "memo", true},
		{"module", "abc.abstractmethod", true},
		{"miss", "other", false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			s := pythonHTTPVerbSet(b, "from functools import cache as memo\nimport abc\n@"+tc.mark+"\ndef f(): pass\n")
			m := s.modules["app.py"]
			d := pythonDefinition{m, m.funcs["f"]}
			if s.keepsCode(d) != tc.keep {
				b.Fatal("wrong decorator result")
			}
			b.ReportAllocs()
			for b.Loop() {
				s.keepsCode(d)
			}
		})
	}
	for _, tc := range []struct {
		name, base string
		kind       baseKind
	}{
		{"plain", "abc.ABC", harmlessBase},
		{"called", "abc.ABC()", packageBase},
		{"other", "other.make()", unknownBase},
	} {
		b.Run(tc.name, func(b *testing.B) {
			s := pythonHTTPVerbSet(b, "import abc\nimport other\nclass C("+tc.base+"): pass\n")
			c := classNamed(b, s, "C")
			n := c.node.ChildByFieldName("superclasses").NamedChild(0)
			if s.baseOf(c.module, n).kind != tc.kind {
				b.Fatal("wrong base kind")
			}
			b.ReportAllocs()
			for b.Loop() {
				s.baseOf(c.module, n)
			}
		})
	}
	b.Run("owner", func(b *testing.B) {
		s := pythonHTTPVerbSet(b, "import typing\nclass Base: pass\nclass C(typing.Protocol, Base): pass\n")
		c := classNamed(b, s, "C")
		if o := s.owner(c); o.outside || len(o.classes) != 2 {
			b.Fatal("wrong bases")
		}
		b.ReportAllocs()
		for b.Loop() {
			s.owner(c)
		}
	})
}
