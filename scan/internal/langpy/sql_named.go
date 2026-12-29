package langpy

import (
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// SQL that is known by the name of the call (the same rule as langphp sql_fragment.go).
// Text from outside with no statement of its own is still SQL when the call says so: its
// name has the word raw or execute (cursor.execute(q), Model.objects.raw(q), RawSQL(q),
// executescript(q)), or it hands the text over as a clause of a query whose text compares
// or orders (qs.extra(where=["a = " + x])). The question of sql-text-v1 lets the model say
// that the call is no database operation; the name limit keeps the record from Protected.

var sqlNamedComparison = regexp.MustCompile(`(?i)[=<>]|\b(like|in|is|between|order|by|asc|desc)\b`)

// sqlNameWords are the words a name known as SQL may have: raw, RawSQL, raw_query, execute.
var sqlNameWords = map[string]bool{"raw": true, "sql": true, "query": true, "execute": true, "executemany": true, "executescript": true, "many": true, "script": true}

var sqlClauseKeywords = map[string]bool{"where": true, "select": true, "order_by": true, "having": true, "tables": true, "group_by": true}

// pyWords splits a name into its lower-case words: RawSQL, raw_sql and rawSql give raw, sql.
func pyWords(name string) []string {
	var words []string
	cur := []rune{}
	runes := []rune(name)
	for i, r := range runes {
		upper := r >= 'A' && r <= 'Z'
		if r == '_' || upper && len(cur) > 0 && (i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z' || runes[i-1] >= 'a' && runes[i-1] <= 'z') {
			if len(cur) > 0 {
				words = append(words, strings.ToLower(string(cur)))
			}
			cur = cur[:0]
			if r == '_' {
				continue
			}
		}
		cur = append(cur, r)
	}
	if len(cur) > 0 {
		words = append(words, strings.ToLower(string(cur)))
	}
	return words
}

// sqlNamedArgument returns the argument that holds the SQL of a call known by its name.
// f.sqlWork keeps the definitions that the reading of that argument followed, and of no other.
func (f *pythonFlow) sqlNamedArgument(fn *sitter.Node, nodes []*sitter.Node, values []pythonValue, kwNodes []*sitter.Node, kwValues []pythonValue) (int, *sitter.Node, []parse.SQLTextPiece, bool) {
	name := pyText(f.module, fn)
	if i := strings.LastIndex(name, "."); i >= 0 {
		name = name[i+1:]
	}
	words := pyWords(name)
	has := func(w ...string) bool {
		return slices.ContainsFunc(words, func(x string) bool { return slices.Contains(w, x) })
	}
	pieces := func(n *sitter.Node) ([]parse.SQLTextPiece, string) {
		f.sqlWork = &sqlTextWork{module: f.module, budget: 400}
		p, _ := f.sqlPieces(n, 0)
		text := ""
		for _, x := range p {
			text += x.Text
		}
		return p, text
	}
	sqlName := len(words) > 0 && has("raw", "execute", "executemany", "executescript") && !slices.ContainsFunc(words, func(w string) bool { return !sqlNameWords[w] })
	if sqlName && len(nodes) > 0 && len(values[0].deps) > 0 && !values[0].constant {
		p, _ := pieces(nodes[0])
		return 0, nodes[0], p, true
	}
	for i, kw := range kwNodes {
		key := pyText(f.module, kw.Parent().ChildByFieldName("name"))
		if !sqlClauseKeywords[key] || len(kwValues[i].deps) == 0 {
			continue
		}
		parts := []*sitter.Node{kw}
		if kw.Kind() == "list" || kw.Kind() == "tuple" || kw.Kind() == "dictionary" {
			parts = parts[:0]
			for j := uint(0); j < kw.NamedChildCount(); j++ {
				c := kw.NamedChild(j)
				if c.Kind() == "pair" {
					c = c.ChildByFieldName("value")
				}
				parts = append(parts, c)
			}
		}
		for _, part := range parts {
			if len(f.eval(part).deps) == 0 {
				continue
			}
			if p, text := pieces(part); sqlNamedComparison.MatchString(text) || key != "tables" {
				return len(nodes) + i, part, p, true
			}
		}
	}
	f.sqlWork = nil
	return -1, nil, nil, false
}

// sqlNamedGap is the limit of a record whose SQL is known by the call's name only.
func (f *pythonFlow) sqlNamedGap(fn *sitter.Node) analysis.Gap {
	return analysis.OperationFromNameGap(pyText(f.module, fn), parse.Span(f.module.file, fn))
}
