package langpy

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The bindings of a value that is read from the path table of a WSGI entry: the
// table, a value of a table of two levels, the function of this entry, and an item
// that something else than the path selects.
const (
	wsgiTableBinding = "wsgi_table"
	wsgiGroupBinding = "wsgi_group"
	wsgiItemBinding  = "wsgi_item"
	wsgiOtherBinding = "wsgi_other_item"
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
	table, name := f.route.table, pyText(f.module, n)
	if table == nil || f.hidden(name) {
		return ""
	}
	if m, key, ok := f.set.moduleVariable(f.module, name); ok && m == table.module && key == table.name {
		return wsgiTableBinding
	}
	return ""
}

// hidden reports a name that this function binds or imports.
func (f *pythonFlow) hidden(name string) bool {
	root := strings.Split(name, ".")[0]
	_, local := f.env[root]
	_, imported := f.imports[root]
	return local || imported
}

// wsgiFollowed is what one entry knows of its functions: run reports that the one
// it dispatches to was run. The gaps are also kept here, because the flow drops
// those of a branch that returns.
type wsgiFollowed struct {
	run  bool
	gaps []analysis.Gap
}

// unfollowed leaves the gap of a function that can run and is not followed.
func (f *pythonFlow) unfollowed(detail string, n *sitter.Node) {
	gap := f.gap("python_dispatch_unresolved", detail, n)
	f.gaps = append(f.gaps, gap)
	f.followed.gaps = append(f.followed.gaps, gap)
}

// wsgiSelect reads the path table. In the entry of one item, an index from the
// request path gives that item. Another index selects an unknown item.
func (f *pythonFlow) wsgiSelect(base, index pythonValue, n *sitter.Node) (pythonValue, bool) {
	if base.binding != wsgiTableBinding && base.binding != wsgiGroupBinding {
		return pythonValue{}, false
	}
	if !fromRequestPath(index) {
		f.unfollowed("The item of the path table is not selected by the request path", n)
		return pythonValue{binding: wsgiOtherBinding, unknown: true, replaced: true}, true
	}
	return f.wsgiItem(base), true
}

func (f *pythonFlow) wsgiItem(base pythonValue) pythonValue {
	v := pythonValue{binding: wsgiGroupBinding, others: base.others, replaced: base.replaced}
	if base.binding != wsgiTableBinding || !f.route.table.nested {
		v.binding, v.callable = wsgiItemBinding, f.route.dispatch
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
	method := pyText(f.module, pyField(fn, "attribute"))
	if method == "items" && target.NamedChildCount() == 2 {
		target = target.NamedChild(1)
	} else if method != "values" {
		return
	}
	if base := f.eval(pyField(fn, "object")); target.Kind() == "identifier" && (base.binding == wsgiTableBinding || base.binding == wsgiGroupBinding) {
		f.env[pyText(f.module, target)] = f.wsgiItem(base)
	}
}

// wsgiCombine returns the binding and the functions of a value that is one of two.
// When one holds what the path selected, the value keeps it: the entry stands for
// a request that selects it. The functions of the other one stay beside it.
func wsgiCombine(a, b *pythonValue) (out pythonValue) {
	if b.binding == wsgiItemBinding || b.binding == wsgiGroupBinding {
		a, b = b, a
	}
	out.replaced = a.replaced || b.replaced
	others := b.others
	if a.binding == wsgiItemBinding || a.binding == wsgiGroupBinding {
		out.binding, out.callable = a.binding, a.callable
		if b.callable != nil {
			others = append([]*pythonBoundCallable{b.callable}, others...)
		}
	}
	out.others = a.others[:len(a.others):len(a.others)]
	for _, fn := range others {
		if !slices.ContainsFunc(out.others, fn.same) {
			out.others = append(out.others, fn)
		}
	}
	return out
}

func (a *pythonBoundCallable) same(b *pythonBoundCallable) bool {
	return a.module == b.module && a.fn.Id() == b.fn.Id()
}

// wsgiFunction adds to a value what it can be as a function: the project function
// that a name stands for, or one that is not known. What the path selects from
// something else is a gap of the application, and the result of a call is marked
// where the call is read.
func (f *pythonFlow) wsgiFunction(v pythonValue, n *sitter.Node) pythonValue {
	if n == nil || v.binding != "" || v.callable != nil || len(v.others) > 0 || v.constant {
		return v
	}
	switch n.Kind() {
	case "lambda":
		v.replaced = true
	case "subscript":
		v.replaced = !fromRequestPath(v) && !fromRequestPath(f.quiet(n.ChildByFieldName("subscript")))
	case "identifier", "attribute":
		name := pyText(f.module, n)
		root := strings.Split(name, ".")[0]
		if _, local := f.env[root]; local {
			v.replaced = v.replaced || n.Kind() == "attribute" && !fromRequestPath(v)
			return v
		}
		m, key := f.set.resolve(f.module, name, 0)
		known := !f.hidden(name) && m != nil && !f.set.staticInvalid[f.module.file+":"+root] && !f.set.staticInvalid[m.file+":"+key]
		if known && !f.set.certainFunction(f.module, name) {
			f.importOpen(n, n)
			known = false
		}
		if known && m.funcs[key] != nil {
			v.others, v.replaced = []*pythonBoundCallable{{module: m, fn: m.funcs[key]}}, false
		} else {
			v.replaced = !known || key != "" && (m.vars[key] == nil || !plainValue[m.vars[key].Kind()])
		}
	}
	return v
}

// plainValue holds the literals that are no function and hold none.
var plainValue = map[string]bool{"none": true, "true": true, "false": true, "integer": true, "float": true, "string": true}

// wsgiCall runs the function of a value, and each other function that the value
// can be instead. One that is not run leaves a gap.
func (f *pythonFlow) wsgiCall(n *sitter.Node, v pythonValue, values, named []pythonValue) pythonValue {
	var out pythonValue
	if v.callable != nil {
		callable := *v.callable
		if v.binding == wsgiItemBinding {
			callable.evidence = append(append([]analysis.Evidence{}, callable.evidence...), f.module.evidence("registry_dispatch", n))
		}
		out = f.boundHelper(n, &callable, values, named...)
	}
	for _, other := range v.others {
		if v.callable != nil && other.same(v.callable) {
			continue
		}
		calls, _ := f.calls()
		branch, work := f.clone(), *calls
		out = pyJoin(out, branch.boundHelper(n, other, values, named...), 0)
		f.mergeGuards(branch)
		f.gaps = pythonMergeGaps(f.gaps, branch.gaps)
		v.replaced = v.replaced || *calls == work
	}
	if v.replaced {
		f.unfollowed("Another function can replace the one that the request path selects; it is not followed", n)
	}
	return out
}
