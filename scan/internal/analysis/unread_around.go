package analysis

import "slices"

// AroundHandler reports a limit that says: the code around the handler was not read.
// framework_unknown is a route that is known by its shape only, unresolved_wrapper a
// handler inside a function that is not read, function_origin_unread a function that the
// project does not call.
func AroundHandler(g Gap) bool {
	return g.Kind == "framework_unknown" || g.Kind == "unresolved_wrapper" || g.Kind == FunctionOriginGap
}

// UnreadAround returns these limits of a record. The request shows the handler, so the
// model is asked and an unsafe answer stands. A record with such a limit is never Protected.
func UnreadAround(u CandidateUse) []Gap {
	var out []Gap
	add := func(gaps []Gap) {
		for _, g := range gaps {
			if AroundHandler(g) && !slices.Contains(out, g) {
				out = append(out, g)
			}
		}
	}
	add(u.Gaps)
	if c := u.Completeness; c != nil {
		add(c.Blockers)
		add(c.Judged)
		add(c.Coverage)
	}
	return out
}
