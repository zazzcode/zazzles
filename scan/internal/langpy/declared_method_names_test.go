package langpy

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestPythonClassSelection(t *testing.T) {
	const sources = "# π\nimport abc\nimport vendor\nfrom functools import cache as memo\n" +
		"class A:\n    field=3\n    @memo\n    def find(self, value): return value\n" +
		"class B:\n    def find(self, value): return 0\n" +
		"class Left(A): pass\nclass Right(A): pass\n"
	const own = "    def find(self, value): return 2\n"
	for _, tc := range []struct {
		name, mark, bases, body, want string
		outside                       bool
	}{
		{"inherited", "", "abc.ABC, A", "    pass\n", "return value", false},
		{"after", "", "A, vendor.Item", "    pass\n", "return value", true},
		{"before", "", "vendor.Item, A", "    pass\n", "", true},
		{"two", "", "A, B", "    pass\n", "", false},
		{"diamond", "", "Left, Right", "    pass\n", "return value", false},
		{"cycle", "", "Child", "    pass\n", "", false},
		{"empty", "", "abc.ABC", "    pass\n", "absent", false},
		{"own", "", "vendor.Item, A", own, "return 2", true},
		{"classMark", "@memo\n", "A", "    pass\n", "return value", false},
		{"classReject", "@other\n", "A", own, "", false},
		{"repeated", "", "A", "    @memo\n    @memo\n" + own, "return 2", false},
		{"rejectLast", "", "A", "    @memo\n    @other\n" + own, "", false},
		{"rejectFirst", "", "A", "    @other\n    @memo\n" + own, "", false},
		{"field", "", "A", "    find: object\n", "", false},
		{"conditional", "", "A", "    if ready:\n        def find(self, value): return 2\n", "", false},
		{"duplicate", "", "A", own + own, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := sources + tc.mark + "class Child(" + tc.bases + "):\n" + tc.body + "def use(): return Child.find(1)\n"
			s := pythonHTTPVerbSet(t, src)
			c := classNamed(t, s, "Child")
			m := c.module
			o := s.owner(c)
			if o.outside != tc.outside || o.doubt != nil || o.classes[0].key() != c.key() {
				t.Fatalf("unexpected owner %+v", o)
			}
			if tc.name == "diamond" || tc.name == "two" {
				var order []string
				for _, d := range o.classes {
					order = append(order, functionName(d))
				}
				want := []string{"Child", "Left", "A", "Right"}
				if tc.name == "two" {
					want = []string{"Child", "A", "B"}
				}
				if !slices.Equal(order, want) || !o.names["field"] || o.methods["find"] == nil || !strings.HasSuffix(pyText(m, o.methods["find"].fn), "return value") {
					t.Fatalf("owner order %v, names %v, methods %v", order, o.names, o.methods)
				}
			}
			call := finalNameCalls(t, m.funcs["use"], 1)[0]
			for i := range 2 {
				got := s.methodIn(c, "find")
				target := s.methodCalled(m, call)
				if tc.want == "" || tc.want == "absent" {
					if got.node != nil || got.unsure != (tc.want == "") || target != nil {
						t.Fatalf("pass %d, method %+v target %+v", i, got, target)
					}
					continue
				}
				text := "def find(self, value): " + tc.want
				start := strings.Index(src, text)
				if got.unsure || got.node == nil || got.module.file != "app.py" || int(got.node.StartByte()) != start || int(got.node.EndByte()) != start+len(text) ||
					target == nil || target.callable.module != got.module || target.callable.fn.Id() != got.node.Id() || target.bound || target.star || target.callable.open {
					t.Fatalf("pass %d, method %+v target %+v, want %q at byte %d", i, got, target, text, start)
				}
			}
		})
	}
}

func TestPythonClassBinding(t *testing.T) {
	for _, tc := range []struct {
		name, marks   string
		static, class bool
	}{
		{"instance", "", false, false},
		{"static", "    @staticmethod\n", true, false},
		{"class", "    @classmethod\n", false, true},
		{"both", "    @classmethod\n    @staticmethod\n", true, true},
		{"reverse", "    @staticmethod\n    @classmethod\n", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := pythonHTTPVerbSet(t, "class Item:\n"+tc.marks+"    def find(first, value): pass\n"+
				"def use():\n    item = Item()\n    Item.find(1)\n    item.find(2)\n")
			c := classNamed(t, s, "Item")
			m := c.module
			calls := finalNameCalls(t, m.funcs["use"], 3)
			for i, call := range calls[1:] {
				target := s.methodCalled(m, call)
				if target == nil || target.bound != (!tc.static && (tc.class || i == 1)) {
					t.Fatalf("call %q target %+v", pyText(m, call), target)
				}
			}
			fn := s.owner(c).methods["find"]
			params := fn.fn.ChildByFieldName("parameters")
			r, ok := s.receiverParameter(m, params, "first", s.boundOnce)
			if ok == tc.static || r.isClass != tc.class || !r.below || r.class.key() != c.key() {
				t.Fatalf("receiver %+v, ok %t", r, ok)
			}
			if _, ok := s.receiverParameter(m, params, "value", s.boundOnce); ok {
				t.Error("second parameter became the receiver")
			}
			f := &pythonFlow{module: m}
			self := pythonValue{binding: ownerBinding}
			args := []pythonValue{{binding: "first"}, {binding: "last"}}
			want := args
			if !tc.static {
				want = append([]pythonValue{self}, args...)
			}
			if got := f.ownArguments(self, fn, args); !reflect.DeepEqual(got, want) {
				t.Errorf("owner arguments %+v, want %+v", got, want)
			}
			if got := f.ownArguments(pythonValue{binding: "other"}, fn, args); !reflect.DeepEqual(got, append([]pythonValue{{}}, args...)) {
				t.Errorf("ordinary arguments %+v", got)
			}
		})
	}
}
