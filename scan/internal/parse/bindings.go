package parse

import (
	"sort"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// Bindings holds the occurrences of the names of a file that do more than read
// the name, or that the adapter does not know to be a plain read. A name with one
// of them has one value. It does not say which forms bind a name: a form that is
// not known as a read counts, so a missed form can only make a name unknown.
type Bindings struct {
	// open is the place of the last statement that can bind names it does not show.
	open      uint
	functions [][2]uint
	names     map[string][]Binding
}

// Binding is one such occurrence.
type Binding struct {
	At uint
	// Parent is the node that holds the occurrence, at Field.
	Parent *sitter.Node
	Field  string
	// Scope is the kind of the innermost scope around it, From and To its range.
	Scope    string
	From, To uint
	// inner marks an occurrence that binds a name of the function around it only.
	inner bool
}

// BindingForms names the node kinds of a language.
type BindingForms struct {
	Names, Functions, Scopes, Open map[string]bool
	// Through are the kinds that only group: (n) and [n] are used like n, so the
	// place that counts is the one around them.
	Through map[string]bool
	// Reads reports whether a name at this field of a node of this kind is only read.
	Reads func(parent, field string) bool
	// Inner reports whether a name at this field, in a function, is a name of that
	// function for sure, such as a parameter. It says nothing about the file.
	Inner func(parent, field string) bool
}

// NewBindings walks a file once.
func NewBindings(root *sitter.Node, src []byte, forms BindingForms) *Bindings {
	b := &Bindings{names: map[string][]Binding{}}
	cursor := root.Walk()
	defer cursor.Close()
	var walk func(parent *sitter.Node, holder, place string, scope Binding, inFunction bool)
	walk = func(parent *sitter.Node, holder, place string, scope Binding, inFunction bool) {
		if !cursor.GotoFirstChild() {
			return
		}
		through := forms.Through[parent.Kind()]
		for more := true; more; more = cursor.GotoNextSibling() {
			n := cursor.Node()
			if !n.IsNamed() {
				continue
			}
			kind, field, inner, inside := n.Kind(), place, scope, inFunction
			if !through {
				field = cursor.FieldName()
			}
			if forms.Names[kind] && !forms.Reads(holder, field) {
				scope.At, scope.Parent, scope.Field, scope.inner = n.StartByte(), parent, field, inFunction && forms.Inner(holder, field)
				name := n.Utf8Text(src)
				b.names[name] = append(b.names[name], scope)
			}
			if forms.Functions[kind] && !inFunction {
				b.functions, inside = append(b.functions, [2]uint{n.StartByte(), n.EndByte()}), true
			}
			if forms.Scopes[kind] || forms.Functions[kind] {
				inner = Binding{Scope: kind, From: n.StartByte(), To: n.EndByte()}
			}
			if forms.Open[kind] {
				b.open = n.EndByte()
			}
			if forms.Through[kind] {
				walk(n, holder, field, inner, inside)
			} else {
				walk(n, kind, "", inner, inside)
			}
		}
		cursor.GotoParent()
	}
	walk(root, root.Kind(), "", Binding{Scope: root.Kind(), From: root.StartByte(), To: root.EndByte()}, false)
	return b
}

// Once returns the binding of a name that is read at a place, when it is the only
// one: in the outermost function around the place or, when that does not bind
// the name, in the file without the names of other functions. The place has to be
// in the scope of the binding.
func (b *Bindings) Once(name string, at uint) *Binding {
	all := b.names[name]
	var local []Binding
	i := sort.Search(len(b.functions), func(i int) bool { return b.functions[i][1] > at })
	if i < len(b.functions) && b.functions[i][0] <= at {
		for _, x := range all {
			if b.functions[i][0] <= x.At && x.At < b.functions[i][1] {
				local = append(local, x)
			}
		}
	}
	one := b.InFile(name)
	if len(local) == 1 && local[0].At >= b.open {
		one = &local[0]
	} else if len(local) > 0 {
		return nil
	}
	if one == nil || at < one.From || at >= one.To {
		return nil
	}
	return one
}

// InFile returns the binding of a name outside the functions, when it is the only
// one that is not a name of a function alone.
func (b *Bindings) InFile(name string) *Binding {
	var one *Binding
	for i, x := range b.names[name] {
		if x.inner {
			continue
		}
		if one != nil || x.At < b.open {
			return nil
		}
		one = &b.names[name][i]
	}
	return one
}

// Bound reports whether the file binds the name anywhere in sight.
func (b *Bindings) Bound(name string) bool { return len(b.names[name]) > 0 }
