package langpy

import (
	"slices"
	"strings"
	"testing"
)

// The module walk and the static reader have different method lists.
// Check both even when the first reader finds no change.
func TestPythonCollectionWriteMethods(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		changes, invalidates bool
	}{
		{"add", true, false}, {"update", true, true}, {"append", true, true},
		{"extend", true, true}, {"insert", true, true}, {"pop", true, true},
		{"remove", true, true}, {"discard", true, false}, {"clear", true, true},
		{"setdefault", true, true}, {"sort", false, true}, {"reverse", false, true},
		{"push", false, false}, {"Append", false, false}, {"copy", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := pythonHTTPVerbSet(t, "items=['a']\ndef f(x):\n    items."+tc.name+"(x)\n")
			m := s.modules["app.py"]
			if got := pythonCollectionMutated(m, "items"); got != tc.changes {
				t.Errorf("collection changed = %t, want %t", got, tc.changes)
			}
			if got := pyConstantCollection(m, " items "); got == tc.changes {
				t.Errorf("constant collection = %t", got)
			}
			s.indexStaticMutations()
			if got := s.staticInvalid[m.file+":items"]; got != tc.invalidates {
				t.Errorf("static invalidation = %t, want %t", got, tc.invalidates)
			}
		})
	}
}

func TestPythonCollectionWriteSyntax(t *testing.T) {
	for _, tc := range []struct {
		name, body        string
		changed, constant bool
	}{
		{"other", "other.append(x)", false, true},
		{"attribute", "obj.items.append(x)", false, true},
		{"bare", "append(x)", false, true},
		{"reference", "items.append", false, true},
		{"repeated", "items.copy(); items.pop(); items.pop(); items.copy()", true, false},
		{"assignment", "items[0]=x", true, false},
		{"augmented", "items[0]+=x", true, false},
		{"other target", "other[0]=x", false, true},
		{"rebound", "items=['b']", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := pythonHTTPVerbSet(t, "items=['a']\n"+tc.body+"\n").modules["app.py"]
			if got := pythonCollectionMutated(m, "items"); got != tc.changed {
				t.Errorf("changed = %t, want %t", got, tc.changed)
			}
			if got := pyConstantCollection(m, "items"); got != tc.constant {
				t.Errorf("constant = %t, want %t", got, tc.constant)
			}
		})
	}
}

func TestPythonCollectionWriteArguments(t *testing.T) {
	for _, tc := range []struct {
		name, setup, expr, stored string
	}{
		{"append", "items=[]", "items.append(a)", "a"},
		{"extend", "items=[]", "items.extend(a)", "a"},
		{"insert", "items=[]", "items.insert(a,b)", "b"},
		{"unknown", "items=[]", "items.push(a)", ""},
		{"other write", "items=[]", "items.add(a)", ""},
		{"short", "items=[]", "items.insert(a)", ""},
		{"long", "items=[]", "items.extend(a,b)", ""},
		{"empty", "items=[]", "items.append()", ""},
		{"attribute", "items=[]", "obj.items.append(a)", ""},
		{"alias", "items=[]; alias=items", "items.append(a)", ""},
		{"reassigned", "items=[]; items=[]", "items.append(a)", ""},
		{"tuple", "items=()", "items.append(a)", ""},
		{"nonlocal", "items=[]", "items.append(a)", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, "def f(x):\n    "+tc.setup+"\n    "+tc.expr+"\n")
			call := finalNameCalls(t, m.funcs["f"], 1)[0]
			fn := call.ChildByFieldName("function")
			f := pythonWitnessTestFlow(s, m, new(int))
			f.late = true
			receiver := pythonValue{deps: []pythonDep{{key: "items"}}}
			if tc.name != "nonlocal" {
				f.env["items"] = receiver
			}
			var values []pythonValue
			for _, arg := range pyArgs(call) {
				values = append(values, pythonValue{deps: []pythonDep{{key: pyText(m, arg)}}})
			}
			result, ok := f.containerWrite(call, fn.ChildByFieldName("object"), pyText(m, fn.ChildByFieldName("attribute")), receiver, values)
			if ok != (tc.stored != "") || !pyEmpty(result) {
				t.Errorf("handled = %t, empty result = %t", ok, pyEmpty(result))
			}
			got, exists := f.env["items"]
			if tc.name == "nonlocal" {
				if exists {
					t.Error("created a local list")
				}
				return
			}
			deps := got.deps
			if len(deps) == 0 || deps[0].key != "items" || deps[0].late {
				t.Fatalf("lost original receiver: %+v", deps)
			}
			if tc.stored == "" {
				if len(deps) != 1 {
					t.Errorf("unexpected write: %+v", deps)
				}
			} else if len(deps) != 2 || deps[1].key != tc.stored || !deps[1].late {
				t.Errorf("stored %+v, want late %q after receiver", deps, tc.stored)
			}
			for _, v := range values {
				if v.deps[0].late {
					t.Error("changed the caller's argument")
				}
			}
		})
	}
}

func TestPythonCollectionWriteStatic(t *testing.T) {
	f := &pythonStatic{}
	dict := &pythonStaticValue{fields: map[string]*pythonStaticValue{}}
	key, value := staticText("k"), staticText("first")
	for _, arg := range []*pythonStaticValue{value, staticText("second")} {
		got, ok := f.method(nil, dict, "setdefault", []*pythonStaticValue{key, arg})
		if !ok || got != value || dict.fields["k"] != value {
			t.Errorf("setdefault returned %v, fields %v", got, dict.fields)
		}
	}
	list := &pythonStaticValue{items: []*pythonStaticValue{}}
	for _, name := range []string{"extend", "append", "append"} {
		got, ok := f.method(nil, list, name, []*pythonStaticValue{value})
		if ok != (name == "append") || ok && (got == nil || got.text != "None") {
			t.Errorf("%s returned %v, %t", name, got, ok)
		}
	}
	if !slices.Equal(list.items, []*pythonStaticValue{value, value}) {
		t.Errorf("items = %v", list.items)
	}
}

// Repeated values have distinct source positions. The insert step has no
// recorded value. The label for += is independent of a call named add.
func TestPythonCollectionWriteSteps(t *testing.T) {
	const src = "def f(x):\n    items=['a']\n    items.append(x)\n    items.extend(['b'])\n    items+=['c']\n    items.add(x)\n    items.insert(0,x)\n    items.append(x)\n    use(items)\n    items.append(y)\n"
	s, m, _, _ := pythonWitnessTestFixture(t, src)
	f := pythonWitnessTestFlow(s, m, new(int))
	f.sqlAssign = map[sqlAssignKey][]sqlAssignStep{}
	fn := m.funcs["f"]
	steps := f.sqlCollectListSteps(fn, "items")
	var ops []string
	for _, step := range steps {
		ops = append(ops, step.op)
	}
	if !slices.Equal(ops, []string{"set", "append", "extend", "add", "insert", "append", "append"}) {
		t.Errorf("steps = %v", ops)
	}
	id := pyArgs(finalNameCalls(t, fn, 7)[5])[0]
	for pass := 0; pass < 2; pass++ {
		got := f.sqlListVariable(id, 0, 0)
		want := []string{"'a'", "x", "'b'", "'c'", "", "x"}
		if len(got) != len(want) {
			t.Fatalf("pass %d got %d parts, want %d", pass, len(got), len(want))
		}
		for i, n := range got {
			if n == nil && want[i] == "" {
				continue
			}
			if n == nil || pyText(m, n) != want[i] {
				t.Fatalf("part %d, want %q", i, want[i])
			}
			pos := strings.Index(src, want[i])
			if i == 1 {
				pos = strings.Index(src, "append(x)") + len("append(")
			}
			if i == 5 {
				pos = strings.LastIndex(src, "append(x)") + len("append(")
			}
			if int(n.StartByte()) != pos || int(n.EndByte()) != pos+len(want[i]) {
				t.Errorf("part %d at %d..%d, want %d..%d", i, n.StartByte(), n.EndByte(), pos, pos+len(want[i]))
			}
		}
	}
}

func TestPythonCollectionWriteWSGI(t *testing.T) {
	for _, tc := range []struct {
		name, expr                 string
		path, raw, chosen, advance bool
	}{
		{"environment pop", "env.pop('PATH_INFO')", true, true, false, false},
		{"environment default", "env.setdefault('PATH_INFO','')", true, true, false, false},
		{"other key", "env.pop('OTHER')", false, false, false, false},
		{"path part", "parts.pop(1)", true, false, false, true},
		{"path miss", "parts.peek(1)", true, true, false, false},
		{"item", "items.pop('k')", false, false, true, false},
		{"item miss", "items.setdefault('k',0)", false, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, "def f(env):\n    "+tc.expr+"\n")
			fn := m.funcs["f"]
			c := &wsgiCallback{set: s, module: m, fn: fn, followed: map[string]bool{}, named: map[string]bool{}, wrapped: map[string]bool{}, results: map[string]wsgiResult{}, variables: map[string]*wsgiTable{}, ids: map[string]string{}}
			f := &wsgiFrame{module: m, env: map[string]wsgiMark{"env": {environ: true}, "parts": {path: true, raw: true}, "items": {chosen: true}}}
			got := c.eval(f, finalNameCalls(t, fn, 1)[0])
			if got.path != tc.path || got.raw != tc.raw || got.chosen != tc.chosen || f.env["parts"].raw == tc.advance {
				t.Errorf("path %t, raw %t, chosen %t, parts raw %t", got.path, got.raw, got.chosen, f.env["parts"].raw)
			}
		})
	}
}
