package langjs

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Lists, loops and mounts multiply: 100 loops over 128 rows on a router that is mounted 128
// times are more than a million routes. Each limit that is reached leaves a note.

// maxDerivedRoutes ends the multiplication of routes in one scan. The first route of each
// call is always made, so an application with many calls does not get there. Each file also
// makes its first fileRoutes routes beyond the first one of a call outside that limit, so a
// file that is read first, such as a generated one, does not take all routes of another one.
// maxScanRoutes ends both: no more routes beyond the first one of a call are made in a scan,
// however many files make them. It holds the 2,000 and the own routes of about ten files; each
// route costs memory, about 0.3 MB.
var maxDerivedRoutes, fileRoutes, maxScanRoutes = 2000, 128, 3300

type routeLimits struct {
	derived int            // routes beyond the first one of their call and the routes of their file
	all     int            // routes beyond the first one of their call
	files   map[string]int // by file, routes beyond the first one of their call
	notes   []analysis.Gap
}

// another counts one more route of a call in file and reports whether it can be made.
// made is how many routes the call has.
func (l *routeLimits) another(file string, made int) bool {
	if made == 0 {
		return true
	}
	if l.all >= maxScanRoutes {
		return false
	}
	if l.files == nil {
		l.files = map[string]int{}
	}
	if l.files[file] < fileRoutes {
		l.files[file]++
	} else if l.derived < maxDerivedRoutes {
		l.derived++
	} else {
		return false
	}
	l.all++
	return true
}

func (l *routeLimits) note(file string, n *sitter.Node, detail string) {
	l.notes = append(l.notes, analysis.Gap{Kind: "dynamic_registration_unresolved", Detail: detail, At: parse.Span(file, n)})
}

// stopped says of the entries that a call made before a limit stopped it that its other
// routes are not made. One of them, perhaps one without the login, is gone, so a login of
// these entries is never credited: required becomes unresolved.
func stopped(entries []analysis.EntryPoint, gap analysis.Gap) {
	for i := range entries {
		e := &entries[i]
		e.Gaps = append(e.Gaps, gap)
		if e.Access != nil && e.Access.Authentication == analysis.AccessRequired {
			access := *e.Access
			access.Authentication, access.RejectsAll = analysis.AccessUnresolved, false
			access.Gaps = append(slices.Clone(access.Gaps), analysis.Gap{Kind: uncertainGuard, Detail: "a limit stopped the other routes of this call; one of them perhaps has no login", At: gap.At})
			e.Access = &access
		}
	}
}

// routeLimitGap says that a call makes more routes than are read.
func routeLimitGap(at analysis.Span) analysis.Gap {
	return analysis.Gap{Kind: "dynamic_registration_unresolved", Detail: "Finite registration limit reached (128/site, or 128 derived routes/file and 2000/scan, 3300/scan in all); remainder unexpanded", At: at}
}
