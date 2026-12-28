package analysis

import "slices"

// AroundHandler reports a limit that says: the code around the handler was not read.
// framework_unknown is a route that is known by its shape only, unresolved_wrapper a
// handler inside a function that is not read, function_origin_unread a function that the
// project does not call. operation_from_name is an operation that is known by its name only,
// import_uncertain a called function that another import can replace, or a name that a file also
// binds in a way that is not read.
func AroundHandler(g Gap) bool {
	return g.Kind == "framework_unknown" || g.Kind == "unresolved_wrapper" || g.Kind == FunctionOriginGap || g.Kind == OperationFromName || g.Kind == ImportUncertain
}

// ImportUncertain is the kind of the limit of an entry that runs a function of the last import
// of a name, when another import of that name can apply and gives other code. An entry has it
// also when a function that it runs has a name in its text that a file binds a second time in a
// way that is not read.
const ImportUncertain = "import_uncertain"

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

// KeepUnreadAround gives each record the limits around the handler of its entry. The
// families assemble their claims in different ways, and the policy reads the limit here.
func KeepUnreadAround(out *AnalysisReport) {
	limits := map[string][]Gap{}
	for _, e := range out.Entries {
		for _, g := range e.Gaps {
			if AroundHandler(g) {
				limits[e.ID] = append(limits[e.ID], g)
			}
		}
	}
	for i := range out.Uses {
		u := &out.Uses[i]
		have := UnreadAround(*u)
		for _, g := range limits[u.EntryID] {
			if !slices.Contains(have, g) {
				u.Gaps = append(slices.Clip(u.Gaps), g)
			}
		}
	}
}
