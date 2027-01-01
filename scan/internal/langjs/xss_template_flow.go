package langjs

import (
	"path/filepath"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

func definitionAt(m *sourceModule, reference *sitter.Node, name string) *sitter.Node {
	for parent := reference.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Kind() == "program" {
			for _, d := range m.topLevel().variables[name] {
				if d.statement < reference.StartByte() {
					return d.node.ChildByFieldName("value")
				}
			}
		}
		if parent.Kind() != "statement_block" {
			continue
		}
		if c := cachedScopes(m.src); c != nil {
			if value, ok := c.declaredBefore(parent, name, reference.StartByte(), m.src); ok {
				return value
			}
			continue
		}
		for i := uint(0); i < parent.NamedChildCount(); i++ {
			n := parent.NamedChild(i)
			if n.Kind() == "export_statement" {
				n = n.ChildByFieldName("declaration")
			}
			if n == nil || n.StartByte() >= reference.StartByte() || (n.Kind() != "lexical_declaration" && n.Kind() != "variable_declaration") {
				continue
			}
			for j := uint(0); j < n.NamedChildCount(); j++ {
				d := n.NamedChild(j)
				id := d.ChildByFieldName("name")
				if id != nil && id.Utf8Text(m.src) == name {
					return d.ChildByFieldName("value")
				}
			}
		}
	}
	return nil
}

func libraryObject(m *sourceModule, node *sitter.Node) string {
	if node == nil || node.Kind() != "identifier" {
		return ""
	}
	name := node.Utf8Text(m.src)
	if bindingReassigned(m, name) {
		return ""
	}
	if imp, ok := m.imports[name]; ok && !shadowed(node, name, m.src) {
		return imp.module
	}
	v := definitionAt(m, node, name)
	if v == nil {
		return ""
	}
	if path, _, ok := requireBinding(m, v); ok {
		return path
	}
	if v.Kind() == "member_expression" {
		prop := v.ChildByFieldName("property")
		if prop == nil || prop.Utf8Text(m.src) != "default" {
			return ""
		}
		v = v.ChildByFieldName("object")
	}
	for v != nil && (v.Kind() == "parenthesized_expression" || v.Kind() == "await_expression") && v.NamedChildCount() == 1 {
		v = v.NamedChild(0)
	}
	if v != nil && v.Kind() == "call_expression" {
		if loader, path, _ := loadCall(v, m.src); loader == "import" {
			return path
		}
	}
	return ""
}

// readFileValue models an fs readFile/readFileSync result: a template file for
// a literal template path, otherwise file content with a file_read origin.
func (f *flow) readFileValue(call, args *sitter.Node) value {
	path, known := stringLiteral(args.NamedChild(0), f.module.src)
	v := value{}
	if known && (filepath.Ext(path) == ".pug" || filepath.Ext(path) == ".ejs" || filepath.Ext(path) == ".hbs" || filepath.Ext(path) == ".handlebars") {
		v.templateFile = path
		f.set.readText(path)
	} else {
		key := "file:" + path
		if !known {
			key = "file:unresolved:" + f.module.file
		}
		v.deps = []analysis.Dependency{{StorageKey: key, Source: f.module.evidence("file_read", call), Transfers: []analysis.Evidence{}}}
	}
	last := args.NamedChild(args.NamedChildCount() - 1)
	if isFunction(last) {
		// No method name: the callback gets the error first and the content second.
		f.modelCallback(last, v, "")
	}
	return v
}

// fileContentCall reports a function of fs that gives the whole content of a file.
func fileContentCall(member string) bool {
	row, _ := analysispacks.NodeFSCalls.Get(member)
	return row.Content != analysispacks.NodeFSContentNone
}

func (f *flow) templateCall(call, fn, args *sitter.Node) (value, bool) {
	if fn == nil || args == nil {
		return value{}, false
	}
	if fn.Kind() == "call_expression" {
		renderer := f.eval(fn)
		if renderer.outputHTML {
			return f.transfer(renderer, "template_execution", call), true
		}
		return value{}, false
	}
	if fn.Kind() == "identifier" {
		// A named fs import (`import { readFile } from "fs/promises"`) reads the
		// same file contents as fs.readFile; its result is file content, not
		// the request-derived path.
		if b, ok := f.nodeFSBinding(call, fn); ok && fileContentCall(b.op) && args.NamedChildCount() > 0 {
			return f.readFileValue(call, args), true
		}
		name := fn.Utf8Text(f.module.src)
		if name == analysispacks.JSString && !moduleBinds(f.module, name) && args.NamedChildCount() == 1 {
			return f.transfer(f.eval(args.NamedChild(0)), "string_conversion", call), true
		}
		if renderer, ok := f.env[name]; ok && renderer.outputHTML {
			return f.transfer(renderer, "template_execution", call), true
		}
		return value{}, false
	}
	if fn.Kind() != "member_expression" {
		return value{}, false
	}
	obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
	if obj == nil || prop == nil {
		return value{}, false
	}
	method := prop.Utf8Text(f.module.src)
	library := libraryObject(f.module, obj)
	if core, _ := fsCoreModule(library); core {
		if fileContentCall(method) && args.NamedChildCount() > 0 {
			return f.readFileValue(call, args), true
		}
	}
	if compiler, _ := analysispacks.NodePageCompilers.Get(library); slices.Contains(compiler.Methods, method) && args.NamedChildCount() > 0 {
		v := f.eval(args.NamedChild(0))
		v.outputHTML = true
		v.outputContext = "template_code"
		return f.transfer(v, "template_compilation", call), true
	}
	if method != analysispacks.JSReplace && method != "toString" {
		return value{}, false
	}
	// Only inspect known locals or stored fields here. Evaluating arbitrary call
	// receivers twice would duplicate sinks and callback side effects.
	var receiver value
	if obj.Kind() == "identifier" {
		receiver = f.env[obj.Utf8Text(f.module.src)]
	} else if obj.Kind() == "member_expression" {
		receiver, _ = f.storedProperty(obj)
	}
	if method == "toString" && (receiver.templateFile != "" || len(receiver.deps) > 0) {
		return f.transfer(receiver, "string_conversion", call), true
	}
	if method == analysispacks.JSReplace && (receiver.templateFile != "" || receiver.outputHTML) && args.NamedChildCount() >= 2 {
		replacement := f.eval(args.NamedChild(1))
		v := combine(receiver, replacement)
		if receiver.templateFile != "" && !receiver.outputHTML {
			v.outputContext = "template_code"
		} else if len(replacement.deps) > 0 {
			v.outputContext = responseOutputContext(args.NamedChild(1), f.module, "html_text")
		}
		v.outputHTML = true
		return f.transfer(v, "template_replacement", call), true
	}
	return value{}, false
}
