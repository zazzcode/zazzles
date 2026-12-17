package langjs

import (
	"sync"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// scopeCaches holds, while functionRoots reads the files of a scan, what each scope of a
// file declares, by the first byte of the file's source. shadowed, definitionAt and
// localInitializer ask for it at every call, and a large file has thousands of
// statements in one scope: lodash.js took seven seconds without it.
var scopeCaches sync.Map

type scopeCache struct {
	mu     sync.Mutex
	names  map[uintptr]map[string]bool
	blocks map[uintptr][]blockDeclaration
}

// blockDeclaration is one name that a statement of a block declares, in source order.
type blockDeclaration struct {
	name            string
	ident, exported bool
	start           uint // of the declaration
	value           *sitter.Node
}

// cacheScopes keeps what the scopes of the loaded files declare until the returned
// function is called.
func (s *moduleSet) cacheScopes() func() {
	var keys []*byte
	for _, m := range s.modules {
		if m != nil && len(m.src) > 0 {
			c := &scopeCache{names: map[uintptr]map[string]bool{}, blocks: map[uintptr][]blockDeclaration{}}
			if _, loaded := scopeCaches.LoadOrStore(&m.src[0], c); !loaded {
				keys = append(keys, &m.src[0])
			}
		}
	}
	return func() {
		for _, k := range keys {
			scopeCaches.Delete(k)
		}
	}
}

func cachedScopes(src []byte) *scopeCache {
	if len(src) == 0 {
		return nil
	}
	if c, ok := scopeCaches.Load(&src[0]); ok {
		return c.(*scopeCache)
	}
	return nil
}

// block lists the declarations of a statement block. The lock is held.
func (c *scopeCache) block(p *sitter.Node, src []byte) []blockDeclaration {
	if out, ok := c.blocks[p.Id()]; ok {
		return out
	}
	var out []blockDeclaration
	for i := uint(0); i < p.NamedChildCount(); i++ {
		d, exported := p.NamedChild(i), false
		if d.Kind() == "export_statement" {
			d, exported = d.ChildByFieldName("declaration"), true
		}
		if d == nil || d.Kind() != "lexical_declaration" && d.Kind() != "variable_declaration" {
			continue
		}
		for j := uint(0); j < d.NamedChildCount(); j++ {
			decl := d.NamedChild(j)
			if id := decl.ChildByFieldName("name"); id != nil {
				out = append(out, blockDeclaration{name: id.Utf8Text(src), ident: id.Kind() == "identifier", exported: exported, start: d.StartByte(), value: decl.ChildByFieldName("value")})
			}
		}
	}
	c.blocks[p.Id()] = out
	return out
}

// shadowed is the function shadowed with what each scope declares read once.
func (c *scopeCache) shadowed(call *sitter.Node, name string, src []byte) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for p := call.Parent(); p != nil; p = p.Parent() {
		names, ok := c.names[p.Id()]
		if !ok {
			names = c.declaredIn(p, src)
			c.names[p.Id()] = names
		}
		if names[name] {
			return true
		}
	}
	return false
}

// declaredIn lists the names that shadowed finds in one node: its parameters, and the
// declarations of a block that are not exported.
func (c *scopeCache) declaredIn(p *sitter.Node, src []byte) map[string]bool {
	var out map[string]bool
	add := func(name string) {
		if out == nil {
			out = map[string]bool{}
		}
		out[name] = true
	}
	if params := p.ChildByFieldName("parameters"); params != nil {
		for i := uint(0); i < params.NamedChildCount(); i++ {
			param := params.NamedChild(i)
			if param.Kind() == "required_parameter" || param.Kind() == "optional_parameter" {
				param = param.ChildByFieldName("pattern")
			}
			if param != nil && param.Kind() == "identifier" {
				add(param.Utf8Text(src))
			}
		}
	}
	if p.Kind() == "statement_block" {
		for _, d := range c.block(p, src) {
			if !d.exported {
				add(d.name)
			}
		}
	}
	return out
}

// declaredBefore is the value of the first declaration of name in a block that starts
// before at, as definitionAt reads a block.
func (c *scopeCache) declaredBefore(p *sitter.Node, name string, at uint, src []byte) (*sitter.Node, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, d := range c.block(p, src) {
		if d.start < at && d.name == name {
			return d.value, true
		}
	}
	return nil, false
}

// declaredIdentifier is the value of the first declaration of name as an identifier in a
// block, as localInitializer reads a block.
func (c *scopeCache) declaredIdentifier(p *sitter.Node, name string, src []byte) (*sitter.Node, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, d := range c.block(p, src) {
		if d.ident && d.name == name {
			return d.value, true
		}
	}
	return nil, false
}
