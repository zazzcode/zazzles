package langjs

import (
	"fmt"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// expressRoute is one route of an Express registration.
type expressRoute struct {
	analysis.Route
	reg routeRegistration
}

// computedRegistration reads app[verb](path, ...handlers).
func computedRegistration(m *sourceModule, call *sitter.Node) (routeRegistration, bool) {
	fn := unwrapTS(call.ChildByFieldName("function"))
	if fn == nil || fn.Kind() != "subscript_expression" || fn.ChildByFieldName("index") == nil || fn.ChildByFieldName("object") == nil {
		return routeRegistration{}, false
	}
	reg := routeRegistration{call: call, verb: fn.ChildByFieldName("index"), receiver: registrationReceiver(m.src, fn.ChildByFieldName("object")), first: 1}
	if args := reg.arguments(); len(args) > 1 {
		reg.path = args[0]
		return reg, true
	}
	return routeRegistration{}, false
}

// expressModule reads the Express registrations of one module. With mounted, only those
// of a router that another module mounts.
func (s *moduleSet) expressModule(out *analysis.AnalysisReport, m *sourceModule, mounted bool) {
	locals := m.registrations().functions
	expanded := map[uintptr]bool{}
	read := false
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		reg, verb := registrationMethod(m.src, call)
		if verb == "" {
			var ok bool
			if reg, ok = computedRegistration(m, call); !ok || reg.receiver.Kind() != "identifier" {
				return
			}
		}
		if reg.receiver.Kind() != "identifier" {
			if !mounted {
				s.registrationGap(out, m, reg)
			}
			return
		}
		receiver := reg.receiver.Utf8Text(m.src)
		if !m.receivers[receiver] {
			return
		}
		places := s.placesOf(m, reg.receiver)
		if mounted && len(places[0].mounts) == 0 {
			return
		}
		read = true
		made, start := 0, len(out.Entries)
		routes, cut := s.expressRoutes(out, m, reg, verb, locals, expanded)
		for _, r := range routes {
			seeds := s.seedsOf(m, r.reg.row)
			for _, place := range places {
				if !s.routeLimits.another(m.file, made) {
					addGap(out, routeLimitGap(reg.span(m.file)))
					stopped(out.Entries[start:], routeLimitGap(reg.span(m.file)))
					return
				}
				made++
				before := len(out.Entries)
				s.analyzeRoute(out, m, place.owner(m), place.mounted(r.Route, s.isPattern(routeValue{m: m, n: r.reg.path, row: r.reg.row}, r.PathPattern)), r.reg, receiver, append(r.reg.row.rowEvidence(), place.evidence()...), r.PathPattern, place.prefix, seeds)
				place.noteOpen(out, before, r.Registration, s.loginOnEveryWay(m, reg.call, receiver))
				place.noteUnread(out, before)
				if len(s.mounts.calls[call.Id()]) > 0 {
					containerGaps(out.Entries[before:])
				}
			}
		}
		if cut {
			stopped(out.Entries[start:], routeLimitGap(reg.span(m.file)))
		}
	})
	if read || !mounted {
		s.routeObjectGaps(out, m, expanded)
	}
}

// containerGaps says of app.use(path, router) that the routes of the router are listed
// on their own, in place of a handler that is not read.
func containerGaps(entries []analysis.EntryPoint) {
	for i, e := range entries {
		gaps := slices.DeleteFunc(slices.Clone(e.Gaps), func(g analysis.Gap) bool { return g.Kind == "unresolved_handler" || g.Kind == "unresolved_factory" })
		if len(gaps) < len(e.Gaps) {
			entries[i].Gaps = append(gaps, analysis.Gap{Kind: "router_container", Detail: "Imported router endpoints are listed separately; effective middleware remains unresolved.", At: e.HTTPRoute().Registration})
		}
	}
}

// expressRoutes reads the routes of a registration on a verified receiver. What is not
// read leaves a gap. expanded gets the calls that are read as a whole although their
// path or verb is not a literal. cut says that the limit of a call stopped its routes.
func (s *moduleSet) expressRoutes(out *analysis.AnalysisReport, m *sourceModule, reg routeRegistration, verb string, locals map[string]*sitter.Node, expanded map[uintptr]bool) (found []expressRoute, cut bool) {
	receiver := reg.receiver.Utf8Text(m.src)
	usable := receiverUsable(m, reg.call, receiver)
	literal := map[string]analysis.Route{}
	if verb == "" {
		// A subscript has no direct registration. Its raw index can still
		// name a method before we try the values of that index.
		row, _ := analysispacks.JSExpressVerbs.Get(reg.verb.Utf8Text(m.src))
		verb = row.Method
	} else {
		routes, _ := routesForRegistration(m.file, m.src, reg, verb, locals, usable)
		for _, r := range routes {
			literal[r.PathPattern] = r
		}
	}
	var parts []routePart
	whole := false
	if verb != "USE" || len(reg.arguments()) > 1 {
		parts, whole, _ = s.routeParts(m, reg, func(row *loopRow) ([]string, bool) {
			if verb != "" {
				return []string{verb}, true
			}
			return s.verbsOf(routeValue{m: m, n: reg.verb, row: row})
		})
	}
	for _, p := range parts {
		if p.path == "" {
			p.path = "/" // where the router is mounted
		}
		if p.reg.row == nil && !usable && len(literal) == 0 {
			break // another object with the name of the application
		}
		r, ok := literal[p.path]
		if p.reg.row != nil {
			r = analysis.Route{ID: fmt.Sprintf("route:%s:%d:%s:%s:%d", m.file, reg.span(m.file).StartByte, p.verb, p.path, p.index), Method: p.verb, PathPattern: p.path, Framework: "express", Registration: reg.span(m.file)}
		} else if !ok {
			made, _ := registeredRoutes(m.file, m.src, reg, p.verb, []string{p.path}, locals)
			r = made[0]
		}
		r.ID += p.choice()
		found = append(found, expressRoute{Route: r, reg: p.reg})
	}
	switch {
	case len(found) == 0:
		s.registrationGap(out, m, reg)
	case !whole:
		s.unreadRemainder(out, m, reg, len(found))
		cut = len(found) >= maxValues
	default:
		expanded[reg.call.Id()] = true
		if reg.route != nil {
			expanded[reg.route.Id()] = true
		}
	}
	return found, cut
}

// unreadRemainder says that a registration makes more routes than are read.
func (s *moduleSet) unreadRemainder(out *analysis.AnalysisReport, m *sourceModule, reg routeRegistration, read int) {
	gap := routeLimitGap(reg.span(m.file))
	if read < maxValues {
		gap.Detail = "a path, verb or element of the registration can also be something that is not read"
	}
	addGap(out, gap)
}
