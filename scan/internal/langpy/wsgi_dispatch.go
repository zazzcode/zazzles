package langpy

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The bindings of a value that is read from the path table of a WSGI entry: the
// table, a value of a table of two levels, and the function of this entry.
const (
	wsgiTableBinding = "wsgi_table"
	wsgiGroupBinding = "wsgi_group"
	wsgiItemBinding  = "wsgi_item"
	// What the path selects from another table. That item has its own entry, or the
	// application has a gap.
	wsgiOtherBinding = "wsgi_other"
)

// wsgiInput reports an environment key that is read as a request value.
func wsgiInput(key string) bool { return key == "QUERY_STRING" || key == "PATH_INFO" }

func fromRequestPath(v pythonValue) bool {
	for _, d := range v.deps {
		if d.container == "environ" && d.key == "PATH_INFO" {
			return true
		}
	}
	return false
}

// wsgiTableName returns wsgiTableBinding when n names the path table of this entry.
func (f *pythonFlow) wsgiTableName(n *sitter.Node) string {
	table := f.route.table
	if table == nil {
		return ""
	}
	name := pyText(f.module, n)
	root := strings.Split(name, ".")[0]
	if _, local := f.env[root]; local {
		return ""
	}
	if _, local := f.imports[root]; local {
		return ""
	}
	if m, key, ok := f.set.moduleVariable(f.module, name); ok && m == table.module && key == table.name {
		return wsgiTableBinding
	}
	return ""
}

// wsgiSelect reads the path table. In the entry of one item, an index from the
// request path gives that item. Another index selects an unknown item.
func (f *pythonFlow) wsgiSelect(base, index pythonValue, n *sitter.Node) (pythonValue, bool) {
	if base.binding != wsgiTableBinding && base.binding != wsgiGroupBinding {
		return pythonValue{}, false
	}
	if !fromRequestPath(index) {
		f.gaps = append(f.gaps, f.gap("python_dispatch_unresolved", "The item of the path table is not selected by the request path", n))
		return pythonValue{unknown: true}, true
	}
	return f.wsgiItem(base, n), true
}

func (f *pythonFlow) wsgiItem(base pythonValue, n *sitter.Node) pythonValue {
	v := pythonValue{binding: wsgiGroupBinding, others: base.others, replaced: base.replaced}
	if base.binding != wsgiTableBinding || !f.route.table.nested {
		item := *f.route.dispatch
		item.evidence = append(append([]analysis.Evidence{}, item.evidence...), f.module.evidence("registry_dispatch", n))
		v.binding, v.callable = wsgiItemBinding, &item
	}
	return v
}

// wsgiLoop binds the value of `for key, value in table.items()` and of
// `for value in table.values()`: this entry needs only the pass of its own item.
func (f *pythonFlow) wsgiLoop(n *sitter.Node) {
	target, right := pyField(n, "left"), pyField(n, "right")
	if f.route.table == nil || target == nil || right == nil || right.Kind() != "call" {
		return
	}
	fn := pyField(right, "function")
	switch pyText(f.module, pyField(fn, "attribute")) {
	case "items":
		if target.NamedChildCount() != 2 {
			return
		}
		target = target.NamedChild(1)
	case "values":
	default:
		return
	}
	if base := f.eval(pyField(fn, "object")); target.Kind() == "identifier" && (base.binding == wsgiTableBinding || base.binding == wsgiGroupBinding) {
		f.env[pyText(f.module, target)] = f.wsgiItem(base, right)
	}
}

// wsgiCombine returns the binding and the functions of a value that is one of two.
// When one holds what the path selected, the value keeps it: the entry stands for
// a request that selects it. The function of the other one stays beside it.
func wsgiCombine(a, b *pythonValue) (out pythonValue) {
	out.others, out.replaced = a.others, a.replaced || b.replaced
	for _, other := range b.others {
		out.others = addFunction(out.others, other)
	}
	other := b
	if b.binding == wsgiItemBinding || b.binding == wsgiGroupBinding {
		a, other = b, a
	}
	if a.binding != wsgiItemBinding && a.binding != wsgiGroupBinding {
		return out
	}
	out.binding, out.callable = a.binding, a.callable
	switch {
	case other.binding == a.binding || other.binding == wsgiOtherBinding:
	case other.callable != nil:
		out.others = addFunction(out.others, other.callable)
	case len(other.others) == 0 && other.unknown && len(other.gaps) > 0 && !fromRequestPath(*other):
		out.replaced = true
	}
	return out
}

func sameFunction(a, b *pythonBoundCallable) bool {
	return a.module == b.module && a.fn.Id() == b.fn.Id()
}

func addFunction(list []*pythonBoundCallable, fn *pythonBoundCallable) []*pythonBoundCallable {
	for _, old := range list {
		if sameFunction(old, fn) {
			return list
		}
	}
	return append(list[:len(list):len(list)], fn)
}

// wsgiFunction adds to a value what it can be as a function: the project function
// that a name stands for, a lambda, or an item of another table.
func (f *pythonFlow) wsgiFunction(v pythonValue, n *sitter.Node) pythonValue {
	if n == nil || v.binding != "" || v.callable != nil {
		return v
	}
	switch n.Kind() {
	case "lambda":
		v.unknown = true
		v.gaps = append(v.gaps, f.gap("python_value_unresolved", "The function of a lambda is not followed", n))
	case "subscript":
		if f.route.table != nil && len(v.deps) == 0 && fromRequestPath(f.quiet(n.ChildByFieldName("subscript"))) {
			v.binding = wsgiOtherBinding
		}
	case "identifier", "attribute":
		name := pyText(f.module, n)
		root := strings.Split(name, ".")[0]
		_, local := f.env[root]
		_, imported := f.imports[root]
		if local || imported || f.set.staticInvalid[f.module.file+":"+root] {
			return v
		}
		if m, key := f.set.resolve(f.module, name, 0); m != nil && m.funcs[key] != nil && !f.set.staticInvalid[m.file+":"+key] {
			v.others = []*pythonBoundCallable{{module: m, fn: m.funcs[key]}}
		}
	}
	return v
}

// wsgiCall runs the function of a value, and each other function that the value
// can be instead. One that is not run leaves a gap.
func (f *pythonFlow) wsgiCall(n *sitter.Node, v pythonValue, values []pythonValue) pythonValue {
	var out pythonValue
	if v.callable != nil {
		out = f.boundHelper(n, v.callable, values)
	}
	for _, other := range v.others {
		if v.callable != nil && sameFunction(other, v.callable) {
			continue
		}
		branch, work := f.clone(), *f.work
		out = pyJoin(out, branch.boundHelper(n, other, values), 0)
		f.mergeGuards(branch)
		f.gaps = pythonMergeGaps(f.gaps, branch.gaps)
		v.replaced = v.replaced || *f.work == work
	}
	if v.replaced {
		f.gaps = append(f.gaps, f.gap("python_dispatch_unresolved", "Another function can replace the one that the request path selects; it is not followed", n))
	}
	return out
}
