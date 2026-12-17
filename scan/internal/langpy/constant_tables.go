package langpy

import (
	"regexp"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A lookup in a table of the module whose values are all constants gives one of those
// constants, whatever the key is: RANK_COLUMNS.get(request.GET['sort'], 'votes') is one
// of the column names of the table or the default. That is a fact of the code, not a
// judgment of safety, so the value has no request data. A table that the module changes
// (TABLE[k] = v, TABLE.update(...)) or a name that a function binds again is no such table.

// constantTable reports the first value of the table that n names, when it is one.
func (f *pythonFlow) constantTable(n *sitter.Node) (string, bool) {
	m := f.module
	if n == nil || n.Kind() != "identifier" {
		return "", false
	}
	name := pyText(m, n)
	if _, local := f.env[name]; local {
		return "", false
	}
	table := m.vars[name]
	if table == nil || table.Kind() != "dictionary" || table.NamedChildCount() == 0 {
		return "", false
	}
	first, ok := "", true
	for i := uint(0); i < table.NamedChildCount() && ok; i++ {
		pair := table.NamedChild(i)
		if pair.Kind() != "pair" {
			return "", false // **other, or a comment
		}
		text, isConst := pyConstantText(m, pair.ChildByFieldName("value"))
		if i == 0 {
			first = text
		}
		ok = isConst
	}
	if !ok || tableChanged(m, name) {
		return "", false
	}
	return first, true
}

func pyConstantText(m *pythonModule, n *sitter.Node) (string, bool) {
	if text, ok := pyStaticString(m, n); ok {
		return text, true
	}
	if n != nil {
		switch n.Kind() {
		case "integer", "float", "true", "false", "none":
			return pyText(m, n), true
		}
	}
	return "", false
}

// tableChanged reports a write into the table anywhere in its module.
func tableChanged(m *pythonModule, name string) bool {
	q := regexp.QuoteMeta(name)
	return regexp.MustCompile(`\b` + q + `\s*\[[^\]]*\]\s*(=[^=]|\|=|\+=)|\b` + q + `\s*\.\s*(update|setdefault|pop|popitem|clear|__setitem__)\s*\(|\bglobal\s+[^\n]*\b` + q + `\b`).Match(m.src)
}

// constantLookup is the value of TABLE.get(key[, default]) or TABLE[key] for a constant
// table; ok is false for any other expression.
func (f *pythonFlow) constantLookup(n *sitter.Node) (pythonValue, bool) {
	m := f.module
	var table, fallback *sitter.Node
	switch n.Kind() {
	case "subscript":
		table = n.ChildByFieldName("value")
	case "call":
		fn := n.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "attribute" || pyText(m, fn.ChildByFieldName("attribute")) != "get" {
			return pythonValue{}, false
		}
		table = fn.ChildByFieldName("object")
		args := pyArgs(n)
		if len(args) == 0 || len(args) > 2 {
			return pythonValue{}, false
		}
		if len(args) == 2 {
			fallback = args[1]
		}
	default:
		return pythonValue{}, false
	}
	first, ok := f.constantTable(table)
	if !ok {
		return pythonValue{}, false
	}
	v := pythonValue{literal: first, constant: true, evidence: []analysis.Evidence{m.evidence("constant_binding", table)}}
	if fallback != nil {
		if d := f.eval(fallback); !d.constant {
			return pyCombine(v, d), true
		}
	}
	return v, true
}
