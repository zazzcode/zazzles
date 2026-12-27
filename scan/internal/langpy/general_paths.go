package langpy

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// relativePaths names the calls whose path has no slash at the start, and mounts the
// calls that read the routes of another file below a path. A path is told from another
// text by its slash, so the general rule cannot know these.
var (
	relativePaths = map[string]bool{"django.urls.path": true, "django.urls.re_path": true, "django.conf.urls.url": true}
	mounts        = map[string]bool{"django.urls.include": true, "django.conf.urls.include": true}
)

// paths returns the paths among the operands of a registration.
func (g *generalReader) paths(m *pythonModule, at *sitter.Node, items []*sitter.Node) []string {
	relative := g.relativeCall(m, at)
	var out []string
	for i, n := range items {
		text, ok := g.set.textOf(m, n)
		if !ok {
			continue
		}
		// A decorator runs before entering its handler. Keep a gap when
		// the only path we found would take a hidden value from the file.
		if d := at.Parent(); d != nil && d.Kind() == "decorator" && (relative && i == 0 || isPath(text)) && m.pathUsesLocal(n) {
			g.shadowed = append(g.shadowed, parse.Span(m.file, d))
			continue
		}
		if relative {
			if i == 0 {
				for _, prefix := range g.prefixesAt(m, at, 0) {
					out = append(out, "/"+strings.TrimLeft(prefix+plainPath(text), "/"))
				}
			}
		} else if isPath(text) {
			out = append(out, plainPath(text))
		}
	}
	return out
}

// pathUsesLocal checks references in a decorator operand, including
// interpolation, lookup keys and the object of an attribute access.
func (m *pythonModule) pathUsesLocal(n *sitter.Node) bool {
	around := scopeAround(n)
	if around == nil {
		return false
	}
	found := false
	pyWalk(n, func(id *sitter.Node) {
		if found || id.Kind() != "identifier" {
			return
		}
		if p := id.Parent(); p != nil && p.Kind() == "attribute" && sameNode(pyField(p, "attribute"), id) {
			return
		}
		name := pyText(m, id)
		for p := around; p != nil; p = scopeAround(p) {
			if p != around && p.Kind() == "class_definition" {
				continue // A class supplies names to its body only.
			}
			bound, global := m.boundIn(p, name)
			if global {
				return
			}
			if len(bound) == 0 {
				continue
			}
			if p.Kind() == "class_definition" {
				// A class namespace fills as its body runs. A later
				// binding or a bare annotation leaves a lookup of this
				// class-local name to the module at this point.
				for _, at := range bound {
					if at.StartByte() < n.StartByte() && !declaresOnly(at) {
						found = true
						break
					}
				}
				return
			}
			found = true
			return
		}
	})
	return found
}

// relativeCall reports path('a/', f): its path has no slash at the start, and it is always
// a route.
func (g *generalReader) relativeCall(m *pythonModule, n *sitter.Node) bool {
	return n.Kind() == "call" && relativePaths[g.set.qualified(m, pyText(m, n.ChildByFieldName("function")))]
}

func isPath(text string) bool {
	return strings.HasPrefix(strings.TrimPrefix(text, "^"), "/") && len(text) < 256 && !strings.ContainsAny(text, " \n\t")
}

// plainPath drops the anchors of a path that is a regular expression.
func plainPath(text string) string {
	return strings.TrimSuffix(strings.TrimPrefix(text, "^"), "$")
}

// textOf reads a text: a literal, a constant of the project, and both joined with + or in
// an f-string.
func (s *pythonSet) textOf(m *pythonModule, n *sitter.Node) (string, bool) {
	if n == nil {
		return "", false
	}
	switch n.Kind() {
	case "string":
		if text, ok := pyLiteral(m, n); ok {
			return text, true
		}
		out := ""
		for i := uint(0); i < n.NamedChildCount(); i++ {
			switch c := n.NamedChild(i); c.Kind() {
			case "string_content":
				out += pyText(m, c)
			case "interpolation":
				text, ok := s.textOf(m, c.NamedChild(0))
				if !ok || c.NamedChildCount() != 1 {
					return "", false
				}
				out += text
			}
		}
		return out, true
	case "binary_operator", "identifier", "attribute", "subscript":
		work, gaps := 0, len(s.gaps)
		f := &pythonStatic{set: s, module: m, env: map[string]*pythonStaticValue{}, stack: map[string]bool{}, work: &work}
		v := f.eval(n)
		s.gaps = s.gaps[:gaps]
		return v.text, v.known && v.proofString
	}
	return "", false
}

// pathMount is a call that reads the routes of a file, or of one list in it, below a path.
type pathMount struct {
	file, list string
	in         *pythonModule
	outer      *sitter.Node
}

func (g *generalReader) mountCall(m *pythonModule, n *sitter.Node) bool {
	return n != nil && n.Kind() == "call" && mounts[g.set.qualified(m, pyText(m, n.ChildByFieldName("function")))]
}

// findMounts reads the mounts of the whole project once.
func (g *generalReader) findMounts() {
	if g.mountsSet {
		return
	}
	g.mountsSet = true
	for _, file := range g.set.files {
		m := g.set.modules[file]
		if m == nil || testCode(file) || m.tree.RootNode().HasError() {
			continue
		}
		g.set.walkModule("finding mounted routes", m, func(n *sitter.Node) {
			args := pyArgs(n)
			if n.Kind() != "call" || len(args) == 0 || !g.mountCall(m, n) {
				return
			}
			what, outer := args[0], enclosingCall(n)
			if what.Kind() == "tuple" && what.NamedChildCount() > 0 {
				what = what.NamedChild(0) // include((routes, 'name'))
			}
			if outer == nil || len(pyArgs(outer)) == 0 {
				return
			}
			if name, ok := pyLiteral(m, what); ok {
				if target := g.set.importModule(m, name); target != nil {
					g.mounts = append(g.mounts, pathMount{target.file, "", m, outer})
				}
			} else if what.Kind() == "identifier" || what.Kind() == "attribute" {
				if target, key := g.set.resolve(m, pyText(m, what), 0); target != nil {
					g.mounts = append(g.mounts, pathMount{target.file, key, m, outer})
				}
			}
		})
	}
}

// prefixesAt returns the paths below which a route call is mounted.
func (g *generalReader) prefixesAt(m *pythonModule, route *sitter.Node, depth int) []string {
	if depth > 4 {
		return []string{""}
	}
	g.findMounts()
	below := func(in *pythonModule, outer *sitter.Node) (out []string) {
		if text, ok := g.set.textOf(in, pyArgs(outer)[0]); ok {
			for _, prefix := range g.prefixesAt(in, outer, depth+1) {
				out = append(out, prefix+plainPath(text))
			}
		}
		return out
	}
	list := ""
	for p := route.Parent(); p != nil; p = p.Parent() {
		if outer := enclosingCall(p); g.mountCall(m, p) && outer != nil && len(pyArgs(outer)) > 0 {
			return below(m, outer) // include([path(...)])
		}
		if p.Kind() == "assignment" {
			list = pyText(m, p.ChildByFieldName("left"))
		}
	}
	for _, name := range []string{list, ""} {
		var out []string
		for _, mount := range g.mounts {
			if mount.file == m.file && mount.list == name {
				out = append(out, below(mount.in, mount.outer)...)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return []string{""}
}
