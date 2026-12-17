package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Lists, loops and mounts multiply: 100 loops over 128 rows on a router that is mounted 128
// times are more than a million routes. Each limit that is reached leaves a note.

// maxDerivedRoutes ends the multiplication of routes in one scan. The first route of each
// call is always made, so an application with many calls does not get there.
var maxDerivedRoutes = 2000

type routeLimits struct {
	derived int // routes beyond the first one of their call
	notes   []analysis.Gap
}

// another counts one more route of a call and reports whether it can be made. made is how
// many routes the call has.
func (l *routeLimits) another(made int) bool {
	if made == 0 {
		return true
	}
	l.derived++
	return l.derived <= maxDerivedRoutes
}

func (l *routeLimits) note(file string, n *sitter.Node, detail string) {
	l.notes = append(l.notes, analysis.Gap{Kind: "dynamic_registration_unresolved", Detail: detail, At: parse.Span(file, n)})
}

// routeLimitGap says that a call makes more routes than are read.
func routeLimitGap(at analysis.Span) analysis.Gap {
	return analysis.Gap{Kind: "dynamic_registration_unresolved", Detail: "Finite registration limit reached (128/site or 2000 derived routes/scan); remainder unexpanded", At: at}
}
