package langjs

import (
	"fmt"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// maxPageSteps bounds the names, wrappers and classes between the default export of a page
// and the component that renders it.
const maxPageSteps = 6

// pageComponent is what renders a page: a function, or a class and the project classes that
// it extends.
type pageComponent struct {
	fn      originRef
	classes []originRef
	gaps    []analysis.Gap // the code around the component that is not read
	base    bool           // a class above is not read, so a member can come from there
}

func (c pageComponent) found() bool { return c.fn.n != nil || len(c.classes) > 0 }

// pageComponent follows the default export of a page: a name, an import, or the argument of
// a wrapper such as withRouter(Page) or connect(state)(Page). A wrapper is not read here. It
// can change what the component gets, so it leaves the limit unresolved_wrapper, and so do a
// decorator and a class above that is not read.
func (s *moduleSet) pageComponent(m *sourceModule, n *sitter.Node, depth int) pageComponent {
	if n = unwrapTS(n); n == nil || depth > maxPageSteps {
		return pageComponent{}
	}
	around := func(at *sitter.Node, detail string) analysis.Gap {
		return analysis.Gap{Kind: "unresolved_wrapper", Detail: detail, At: parse.Span(m.file, at)}
	}
	const wrapped = "the page is wrapped by a function that is not read"
	var candidates []pageComponent
	switch {
	case isFunction(n) || n.Kind() == "function_declaration":
		return pageComponent{fn: originRef{m: m, n: n}}
	case n.Kind() == "class" || n.Kind() == "class_declaration":
		out := pageComponent{classes: []originRef{{m: m, n: n}}}
		if decorated(n) {
			out.gaps = append(out.gaps, around(n, "the decorator of the page class is not read"))
		}
		if base := superclass(n); base != nil && !reactBase(m, base) {
			above := s.pageComponent(m, base, depth+1)
			out.classes, out.gaps = append(out.classes, above.classes...), append(out.gaps, above.gaps...)
			out.base = above.base || len(above.classes) == 0
			if len(above.classes) == 0 {
				out.gaps = append(out.gaps, around(base, "the class that this page extends is not read"))
			}
		}
		return out
	case n.Kind() == "call_expression":
		for _, arg := range namedArgs(n.ChildByFieldName("arguments")) {
			if c := s.pageComponent(m, arg, depth+1); c.found() {
				candidates = append(candidates, c)
			}
		}
		if len(candidates) == 1 {
			candidates[0].gaps = append(candidates[0].gaps, around(n, wrapped))
			return candidates[0]
		}
	default:
		refs := distinct(s.resolveRefs(m, n, nil, 0))
		for _, r := range refs {
			if len(r.fields) > 0 || sameNode(r.n, n) {
				continue
			}
			c := s.pageComponent(r.m, r.n, depth+1)
			if c.found() && (len(candidates) == 0 || !sameNode(c.node(), candidates[0].node())) {
				candidates = append(candidates, c)
			}
		}
		if len(candidates) == 1 {
			if len(refs) > 1 { // Page = withRouter(Page)
				candidates[0].gaps = append(candidates[0].gaps, around(n, wrapped))
			}
			return candidates[0]
		}
	}
	return pageComponent{}
}

func (c pageComponent) node() *sitter.Node {
	if c.fn.n != nil {
		return c.fn.n
	}
	return c.classes[0].n
}

func decorated(class *sitter.Node) bool {
	for _, n := range []*sitter.Node{class, class.Parent()} {
		for i := uint(0); n != nil && n.Kind() != "program" && i < n.NamedChildCount(); i++ {
			if n.NamedChild(i).Kind() == "decorator" {
				return true
			}
		}
	}
	return false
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

// classMember returns what the first class with this member gives it. n is nil when that is
// not one value.
func classMember(classes []originRef, name string) (ref originRef, found bool) {
	for _, c := range classes {
		members := classMembers(c.m, c.n.ChildByFieldName("body"), name)
		members = slices.DeleteFunc(members, func(r originRef) bool { // this.show = this.show.bind(this)
			return strings.HasPrefix(textNode(r.n, c.m.src), "this."+name+".bind(")
		})
		if len(members) == 1 {
			return originRef{m: c.m, n: unwrapTS(members[0].n)}, true
		}
		if len(members) > 1 {
			return originRef{m: c.m}, true
		}
	}
	return originRef{}, false
}

// classMethod returns a member that is a function.
func classMethod(classes []originRef, name string) (originRef, bool) {
	ref, _ := classMember(classes, name)
	return ref, ref.n != nil && (ref.n.Kind() == "method_definition" || isFunction(ref.n))
}

// pagesInitialProps finds getInitialProps of a page, as JavaScript does: an assignment
// Page.getInitialProps = ... to the page or its component, in the file of the page m or of
// the component, and then a static member of the class. An assignment to another name is
// taken only when there is nothing else, and leaves a gap.
func (s *moduleSet) pagesInitialProps(m *sourceModule, component *nextExport, page pageComponent) *nextExport {
	if component == nil || component.value == nil {
		return nil
	}
	modules := []*sourceModule{component.owner}
	if page.found() {
		if at := page.fn.m; at != nil {
			modules = append(modules, at)
		}
		for _, c := range page.classes {
			modules = append(modules, c.m)
		}
	}
	var other *nextExport
	for _, in := range modules {
		names := pageNames(in, component, page)
		root := in.tree.RootNode()
		for j := root.NamedChildCount(); j > 0; j-- { // the last one counts
			n := root.NamedChild(j - 1)
			if n.Kind() != "expression_statement" || n.NamedChildCount() != 1 || n.NamedChild(0).Kind() != "assignment_expression" {
				continue
			}
			left, right := n.NamedChild(0).ChildByFieldName("left"), n.NamedChild(0).ChildByFieldName("right")
			name, ok := strings.CutSuffix(textNode(left, in.src), ".getInitialProps")
			if !ok || right == nil {
				continue
			}
			found := &nextExport{name: "getInitialProps", decl: n, value: right, owner: in}
			if in != m {
				found.decl = component.decl // the entry stands in the file of the page
			}
			if names[name] {
				return found
			}
			if other == nil {
				found.gaps = []analysis.Gap{{Kind: "unresolved_handler", Detail: "getInitialProps of " + name + " is read, which is not surely the page", At: parse.Span(in.file, n)}}
				other = found
			}
		}
	}
	if found, ok := classMember(page.classes, "getInitialProps"); ok {
		return &nextExport{name: "getInitialProps", decl: component.decl, value: found.n, owner: found.m}
	}
	if other == nil && page.base {
		other = &nextExport{name: "getInitialProps", decl: component.decl, owner: component.owner}
	}
	return other
}

// pageNames lists the names in module m that stand for the page: those in its default
// export, also behind const Page = wrap(View), and the name of its function or class.
func pageNames(m *sourceModule, component *nextExport, page pageComponent) map[string]bool {
	names := map[string]bool{}
	var add func(n *sitter.Node, depth int)
	add = func(n *sitter.Node, depth int) {
		switch n = unwrapTS(n); {
		case n == nil || depth > maxPageSteps:
		case n.Kind() == "identifier":
			if name := n.Utf8Text(m.src); !names[name] {
				names[name] = true
				add(topVariable(m, name), depth+1)
			}
		case n.Kind() == "call_expression":
			for _, arg := range namedArgs(n.ChildByFieldName("arguments")) {
				add(arg, depth+1)
			}
		}
	}
	if component.owner == m {
		add(component.value, 0)
	}
	for _, c := range append([]originRef{page.fn}, page.classes...) {
		if c.n == nil || c.m != m {
			continue
		}
		id := c.n.ChildByFieldName("name")
		if p := c.n.Parent(); id == nil && p != nil && p.Kind() == "variable_declarator" {
			id = p.ChildByFieldName("name")
		}
		if id != nil {
			names[id.Utf8Text(m.src)] = true
		}
	}
	return names
}

// renderPage reads the component of a page with the props of the server. What is not read
// leaves a gap.
func (f *flow) renderPage(page pageComponent, props value) {
	at := page.node()
	if page.fn.n != nil {
		if page.fn.m == f.module {
			f.renderFunction(page.fn.n, props)
			return
		}
		f.gaps = append(f.gaps, analysis.Gap{Kind: "unresolved_handler", Detail: "the page component stands in another file and is not read", At: parse.Span(page.fn.m.file, at)})
		return
	}
	render, ok := classMethod(page.classes, "render")
	if !ok || render.m != f.module {
		f.gaps = append(f.gaps, analysis.Gap{Kind: "unresolved_handler", Detail: "render of the page component is not read", At: parse.Span(page.classes[0].m.file, at)})
		return
	}
	f.pageClasses, f.methodThis = page.classes, true
	f.env["this"] = value{fields: map[string]value{"props": props}}
	f.context = append(f.context, render.m.evidence("page_component", render.n))
	f.helpers.pageMethods = map[string]originRef{}
	f.unreadThis(render.n)
	if body := render.n.ChildByFieldName("body"); body.Kind() == "statement_block" {
		f.statements(body)
	} else {
		f.eval(body)
	}
	for _, c := range page.classes {
		f.unreadMethods(c)
	}
}

// pageMethod returns a method of the page class. Each name is looked up once.
func (f *flow) pageMethod(name string) (originRef, bool) {
	ref, asked := f.helpers.pageMethods[name]
	if !asked {
		ref, _ = classMethod(f.pageClasses, name)
		f.helpers.pageMethods[name] = ref
	}
	return ref, ref.n != nil && (ref.n.Kind() == "method_definition" || isFunction(ref.n))
}

// pageCallee returns the method that this.method(...) calls in a class page.
func (f *flow) pageCallee(call *sitter.Node) (originRef, bool) {
	fn := call.ChildByFieldName("function")
	if len(f.pageClasses) == 0 || f.helpers == nil || fn == nil || fn.Kind() != "member_expression" || fn.ChildByFieldName("object").Kind() != "this" {
		return originRef{}, false
	}
	return f.pageMethod(textNode(fn.ChildByFieldName("property"), f.module.src))
}

// unreadThis notes a use of this, or of super, that is neither this.props nor a call of a
// method of the page: this.state, const self = this, rows.map(this.row), super.render(). Its
// value is not followed, and the entry says so once.
func (f *flow) unreadThis(fn *sitter.Node) {
	walkNodes(fn, func(n *sitter.Node) {
		if n.Kind() != "this" && n.Kind() != "super" {
			return
		}
		if p := n.Parent(); n.Kind() == "this" && len(f.pageClasses) > 0 && p.Kind() == "member_expression" {
			if textNode(p.ChildByFieldName("property"), f.module.src) == "props" {
				return
			}
			if call := p.Parent(); call != nil && call.Kind() == "call_expression" && sameNode(call.ChildByFieldName("function"), p) {
				if _, ok := f.pageCallee(call); ok {
					return // followed, or noted at the call
				}
			}
		}
		f.notePageLimit(n)
	})
}

// unreadMethods notes a method of the page class that render does not reach, such as
// componentDidMount, or a constructor that does more than call super.
func (f *flow) unreadMethods(class originRef) {
	body := class.n.ChildByFieldName("body")
	for i := uint(0); body != nil && i < body.NamedChildCount(); i++ {
		c := body.NamedChild(i)
		name := textNode(c.ChildByFieldName("name"), class.m.src)
		if c.Kind() != "method_definition" || name == "render" || name == "getInitialProps" || strings.HasPrefix(c.Utf8Text(class.m.src), "static ") {
			continue
		}
		if name == "constructor" {
			if b := c.ChildByFieldName("body"); b.NamedChildCount() <= 1 && strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(b.Utf8Text(class.m.src), "{")), "super(") {
				continue
			}
		}
		if f.helpers.pageLimit == nil && !f.helpers.pageEntered[fmt.Sprintf("%s:%d", class.m.file, c.StartByte())] {
			f.helpers.pageLimit = pageLimit(class.m, c)
		}
	}
}

func (f *flow) notePageLimit(n *sitter.Node) {
	if f.helpers != nil && f.helpers.pageLimit == nil {
		f.helpers.pageLimit = pageLimit(f.module, n)
	}
}

func pageLimit(m *sourceModule, n *sitter.Node) *analysis.Gap {
	return &analysis.Gap{Kind: "unknown_value", Detail: "the page class has a method or a value of this that is not read", At: parse.Span(m.file, n)}
}
