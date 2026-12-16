package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// maxPageClasses bounds the classes between a page and React.Component.
const maxPageClasses = 4

// pageClasses lists the class behind a page component and the project classes that it
// extends: a class, a name for one, an import, or an argument of a wrapper such as
// withRouter(Page) or connect(state)(Page). gaps says what stands in the way.
func (s *moduleSet) pageClasses(m *sourceModule, n *sitter.Node, depth int) (classes []originRef, gaps []analysis.Gap) {
	if n = unwrapTS(n); n == nil || depth > maxPageClasses {
		return nil, nil
	}
	if n.Kind() == "call_expression" {
		for _, arg := range namedArgs(n.ChildByFieldName("arguments")) {
			if classes, gaps = s.pageClasses(m, arg, depth+1); len(classes) > 0 {
				return classes, append(gaps, analysis.Gap{Kind: "unresolved_wrapper", Detail: "the page is wrapped by a function that is not read", At: parse.Span(m.file, n)})
			}
		}
		return nil, nil
	}
	if n.Kind() != "class" && n.Kind() != "class_declaration" {
		refs := s.resolveRefs(m, n, nil, 0)
		if len(refs) != 1 || len(refs[0].fields) > 0 || sameNode(refs[0].n, n) {
			return nil, nil
		}
		return s.pageClasses(refs[0].m, refs[0].n, depth+1)
	}
	classes = []originRef{{m: m, n: n}}
	base := superclass(n)
	if base == nil {
		return classes, nil
	}
	above, more := s.pageClasses(m, base, depth+1)
	if len(above) == 0 && !reactBase(m, base) {
		more = append(more, analysis.Gap{Kind: "unresolved_handler", Detail: "the class that this page extends is not read", At: parse.Span(m.file, base)})
	}
	return append(classes, above...), more
}

func superclass(class *sitter.Node) *sitter.Node {
	for i := uint(0); i < class.NamedChildCount(); i++ {
		heritage := class.NamedChild(i)
		if heritage.Kind() != "class_heritage" || heritage.NamedChildCount() == 0 {
			continue
		}
		base := heritage.NamedChild(0)
		if base.Kind() == "extends_clause" { // TypeScript
			return base.ChildByFieldName("value")
		}
		return base
	}
	return nil
}

// reactBase reports Component or PureComponent of React.
func reactBase(m *sourceModule, n *sitter.Node) bool {
	root := n
	if n.Kind() == "member_expression" {
		root = n.ChildByFieldName("object")
	}
	return m.imports[textNode(root, m.src)].module == "react"
}

// classMember returns the method or function value of a class, or of the next class above.
func classMember(classes []originRef, name string) (originRef, bool) {
	for _, c := range classes {
		for _, member := range classMembers(c.m, c.n.ChildByFieldName("body"), name) {
			if v := unwrapTS(member.n); v.Kind() == "method_definition" || isFunction(v) {
				return originRef{m: c.m, n: v}, true
			}
		}
	}
	return originRef{}, false
}

// classInitialProps reads static getInitialProps(context) of a class page.
func (s *moduleSet) classInitialProps(component *nextExport) *nextExport {
	classes, gaps := s.pageClasses(component.owner, component.value, 0)
	if len(classes) == 0 {
		return nil
	}
	if found, ok := classMember(classes, "getInitialProps"); ok {
		return &nextExport{name: "getInitialProps", decl: component.decl, value: found.n, owner: found.m, gaps: gaps}
	}
	for _, gap := range gaps {
		if gap.Kind == "unresolved_handler" { // the class above can have it
			return &nextExport{name: "getInitialProps", decl: component.decl, owner: component.owner, gaps: gaps}
		}
	}
	return nil
}

// renderClass reads render() of a class page with the props of the server.
func (f *flow) renderClass(classes []originRef, props value) {
	render, ok := classMember(classes, "render")
	if !ok || render.m != f.module {
		at := classes[0]
		f.gaps = append(f.gaps, analysis.Gap{Kind: "unresolved_handler", Detail: "render of the page component is not read", At: parse.Span(at.m.file, at.n)})
		return
	}
	f.pageClasses, f.methodThis = classes, true
	f.env["this"] = value{fields: map[string]value{"props": props}}
	f.context = append(f.context, render.m.evidence("page_component", render.n))
	f.statements(render.n.ChildByFieldName("body"))
}

// pageMethod reads this.method(...) of a class page.
func (f *flow) pageMethod(fn, args *sitter.Node) (value, bool) {
	if len(f.pageClasses) == 0 || fn.Kind() != "member_expression" || fn.ChildByFieldName("object").Kind() != "this" || f.depth >= 3 {
		return value{}, false
	}
	method, ok := classMember(f.pageClasses, textNode(fn.ChildByFieldName("property"), f.module.src))
	if !ok || method.m != f.module {
		return value{}, false
	}
	return f.runMethod(method.n, args)
}
