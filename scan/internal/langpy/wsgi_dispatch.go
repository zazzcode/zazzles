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
	if base.binding == wsgiTableBinding && f.route.table.nested {
		return pythonValue{binding: wsgiGroupBinding}
	}
	item := *f.route.dispatch
	item.evidence = append(append([]analysis.Evidence{}, item.evidence...), f.module.evidence("registry_dispatch", n))
	return pythonValue{binding: wsgiItemBinding, callable: &item}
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

// wsgiSelected returns what the path selected when one operand holds it. The entry
// stands for a request that selects it, so the other alternative, such as a
// function for unknown paths, does not replace it.
func wsgiSelected(a, b *pythonValue) (string, *pythonBoundCallable) {
	if a.binding == wsgiItemBinding || a.binding == wsgiGroupBinding {
		return a.binding, a.callable
	}
	if b.binding == wsgiItemBinding || b.binding == wsgiGroupBinding {
		return b.binding, b.callable
	}
	return "", nil
}
