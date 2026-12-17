package langjs

import "github.com/zazzcode/zazzles/scan/internal/analysis"

// pathChainEvidence uses the resolved invocation's stage, so handlers that run
// after this operation cannot become its validators or unresolved predecessors.
func (s *moduleSet) pathChainEvidence(report *analysis.AnalysisReport, check analysis.Check, u *analysis.CandidateUse) ([]analysis.Evidence, []analysis.Gap) {
	c := s.nodeHTTP[u.EntryID]
	if c == nil || !c.pathOnly {
		return s.chainEvidence(report, check)
	}
	m := c.registration
	r := c.entry.HTTPRoute()
	context, gaps := s.middlewareContext(m, r, c.route)
	for _, reg := range append(c.route.earlier(m.src), c.route) {
		context = append(append(context, m.routeCallEvidence(reg)...), m.registrationEvidence("route_registration", reg))
	}
	for _, at := range s.stagesBefore(m, c.route, uint(c.pathIndex)+1) {
		m, arg := at.m, at.n
		if adapter := pathUploadAdapter(m, arg); len(adapter) > 0 {
			context = append(context, adapter...)
			continue
		}
		if adapter := s.authenticationAdapter(m, arg); len(adapter) > 0 {
			context = append(context, adapter...)
			continue
		}
		if s.verifiedMiddlewareCall(m, arg) {
			continue
		}
		if transportMiddleware(m, arg) {
			continue
		}
		hm, node := s.pathHandler(m, arg)
		if hm == nil {
			_, _, _, missing := s.handler(m, arg)
			gaps = append(gaps, missing...)
			continue
		}
		_, body, req, missing := s.handler(hm, node)
		if body == nil {
			gaps = append(gaps, missing...)
			continue
		}
		if req == "" {
			parts, rest := requestParts(hm, body, missing)
			_, missing = pathRequestParts(hm, body, parts, rest)
		}
		gaps = append(gaps, missing...)
		context = append(context, hm.evidence("invoked_callable", body))
		gaps = append(gaps, s.inputHelperGaps(hm, body, req, check.Fields)...)
	}
	return context, gaps
}
