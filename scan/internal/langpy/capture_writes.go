package langpy

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// derivedCapture keeps the registration value for route discovery. Only
// the values used to compute this result can make the capture uncertain.
// A selected member can be another collection shared by several callers.
func derivedCapture(result *pythonStaticValue, inputs ...*pythonStaticValue) *pythonStaticValue {
	for _, input := range inputs {
		if input.rebound != nil {
			return result.captureView(&captureWindow{})
		}
	}
	return result
}

func (v *pythonStaticValue) captureView(window *captureWindow) *pythonStaticValue {
	copy := *v
	copy.rebound = window
	if v.items != nil && v.listOwner == nil {
		copy.listOwner = v
	}
	return &copy
}

type captureName struct {
	scope uintptr
	name  string
}

// A captured name can change after the decorator. A scalar copied before
// the next possible write, in the same execution, keeps its original value.
// An empty window means that even the read may already see a different value.
type captureWindow struct {
	module      *pythonModule
	scope       *sitter.Node
	from, until uint
}

func (w *captureWindow) atRead(m *pythonModule, n *sitter.Node) *captureWindow {
	if m == w.module && w.from < n.StartByte() && n.StartByte() < w.until {
		if scope := scopeAround(n); scope == nil && w.scope == nil || sameNode(scope, w.scope) {
			// A later write in this loop may already have run on a
			// previous iteration, before the current read.
			for p := n.Parent(); p != nil && !sameNode(p, scope); p = p.Parent() {
				if (p.Kind() == "for_statement" || p.Kind() == "while_statement") && w.from < p.StartByte() && w.until < p.EndByte() {
					return &captureWindow{}
				}
			}
			return nil
		}
	}
	return &captureWindow{}
}

// reboundAfter returns nil for a stable binding. The next iteration can
// execute the very same write, even when it is the only one in the source.
func (m *pythonModule) reboundAfter(n *sitter.Node, name string) *captureWindow {
	if n == nil {
		return &captureWindow{}
	}
	scope := scopeAround(n)
	key := captureName{name: name}
	if scope != nil {
		key.scope = scope.Id()
	}
	writes, ok := m.captureWrites[key]
	if !ok {
		if m.captureWrites == nil {
			m.captureWrites = map[captureName][]uint{}
		}
		writes = m.possibleWrites(scope, name)
		m.captureWrites[key] = writes
	}
	if writes == nil {
		return &captureWindow{}
	}
	var until uint
	if i, _ := slices.BinarySearch(writes, n.StartByte()+1); i < len(writes) {
		until = writes[i]
	}
	for p := n.Parent(); p != nil && !sameNode(p, scope); p = p.Parent() {
		if p.Kind() == "for_statement" || p.Kind() == "while_statement" {
			if until == 0 || p.EndByte() < until {
				until = p.EndByte()
			}
			break
		}
	}
	if until == 0 {
		return nil
	}
	return &captureWindow{module: m, scope: scope, from: n.StartByte(), until: until}
}

// Index each scope and name once. A write from another function has no
// reliable source order relative to this one, so nil means an empty window.
func (m *pythonModule) possibleWrites(scope *sitter.Node, name string) []uint {
	var writes []*sitter.Node
	if scope == nil {
		keys := m.bindingIndex().dynamicKeys
		if keys[""] || keys[name] {
			return nil
		}
		// A nonlocal declaration always refers to an enclosing function.
		// Only global declarations can redirect a nested write here.
		places := m.bindingsByScope(name)
		for _, at := range places.anywhere {
			if at.Kind() == "global_statement" && places.writesThrough(at) {
				return nil
			}
		}
		writes = places.in[0]
	} else {
		var global bool
		writes, global = m.boundIn(scope, name)
		if global || m.nonlocalWrite(scope, name) {
			return nil
		}
	}
	positions := make([]uint, 0, len(writes))
	for _, at := range writes {
		if at.Kind() == "global_statement" || at.Kind() == "nonlocal_statement" {
			continue // Declarations were checked against writes in their own scope.
		}
		positions = append(positions, at.StartByte())
	}
	slices.Sort(positions)
	return positions
}

// A global or nonlocal declaration changes lookup, not the stored value.
func (s *scopedBindings) writesThrough(declaration *sitter.Node) bool {
	scope := scopeAround(declaration)
	return scope != nil && slices.ContainsFunc(s.in[scope.Id()], func(at *sitter.Node) bool {
		return !inComprehension(at)
	})
}

// A nonlocal declaration can skip any number of enclosing functions without
// a binding of their own. Classes do not bind a name for nested functions.
func (m *pythonModule) nonlocalWrite(scope *sitter.Node, name string) bool {
	places := m.scoped[name] // populated by boundIn
	for _, at := range places.anywhere {
		if at.Kind() != "nonlocal_statement" || !places.writesThrough(at) {
			continue
		}
		inner := scopeAround(at)
		if inner == nil {
			continue
		}
		for p := scopeAround(inner); p != nil; p = scopeAround(p) {
			if sameNode(p, scope) {
				return true
			}
			if p.Kind() == "class_definition" {
				continue
			}
			if len(places.in[p.Id()]) > 0 {
				break
			}
		}
	}
	return false
}

// Assignments already have lexical write records. Returns and changes made
// through collection methods also affect the result after the branch, even
// if discovery follows the other arm. Inspect syntax without executing it.
func (f *pythonStatic) branchEffects(n *sitter.Node) {
	if n == nil || !f.tick(n) {
		return
	}
	switch n.Kind() {
	case "function_definition", "lambda", "class_definition":
		return
	case "return_statement":
		f.alternativeReturn = true
	case "call":
		fn := pyField(n, "function")
		if obj := pyField(fn, "object"); obj != nil {
			if v := f.env[pyText(f.module, obj)]; v != nil && (v.fields != nil || v.items != nil) {
				switch pyText(f.module, pyField(fn, "attribute")) {
				case "items", "keys", "values", "get", "copy":
				default:
					v.rebound = &captureWindow{}
				}
			}
		}
	}
	for i := uint(0); i < n.NamedChildCount() && *f.work <= staticWorkLimit; i++ {
		f.branchEffects(n.NamedChild(i))
	}
}
