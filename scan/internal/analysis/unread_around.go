package analysis

import "slices"

// AroundHandler reports a limit that says: the code around the handler was not read.
// framework_unknown is a route that is known by its shape only, unresolved_wrapper a
// handler inside a function that is not read, function_origin_unread a function that the
// project does not call. operation_from_name is an operation that is known by its name only,
// returned_text_unread a text that such a function returns.
func AroundHandler(g Gap) bool {
	return g.Kind == "framework_unknown" || g.Kind == "unresolved_wrapper" || g.Kind == FunctionOriginGap || g.Kind == OperationFromName || g.Kind == ReturnedTextUnread
}

// OperationFromName is the kind of the gap of OperationFromNameGap.
const OperationFromName = "operation_from_name"

// OperationFromNameGap is the limit of a record whose operation belongs to a package and
// is known by its name only, as client.get(url) and redirect(url) are.
func OperationFromNameGap(operation string, at Span) Gap {
	return Gap{Kind: OperationFromName, Detail: "what " + operation + " does is taken from its name; the code of the package was not read", At: at}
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
