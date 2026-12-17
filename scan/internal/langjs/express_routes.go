package langjs

import (
	"fmt"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// expressRoute is one route of an Express registration.
type expressRoute struct {
	analysis.Route
	reg   routeRegistration
	seeds registrationSeeds
	from  []analysis.Evidence // the loop and the element that it comes from
}

// maxDerivedRecords ends the reading of lists in one scan.
const maxDerivedRecords = 10000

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
	locals := map[string]*sitter.Node{}
	collectFuncs(m.tree.RootNode(), m.src, locals)
	expanded := map[uintptr]bool{}
	read := false
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		reg, ok := readRegistration(m.src, call)
		if !ok {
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
		for _, r := range s.expressRoutes(out, m, reg, locals, expanded) {
			for _, place := range places {
				before := len(out.Entries)
				s.analyzeRoute(out, m, place.owner(m), place.mounted(r.Route), r.reg, receiver, append(slices.Clone(r.from), place.evidence()...), r.PathPattern, place.prefix, r.seeds)
				place.noteOpen(out, before, r.Registration)
				if s.mounts.calls[call.Id()] {
					containerGaps(out.Entries[before:])
				}
			}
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
		gaps := slices.DeleteFunc(slices.Clone(e.Gaps), func(g analysis.Gap) bool { return g.Kind == "unresolved_handler" })
		if len(gaps) < len(e.Gaps) {
			entries[i].Gaps = append(gaps, analysis.Gap{Kind: "router_container", Detail: "Imported router endpoints are listed separately; effective middleware remains unresolved.", At: e.HTTPRoute().Registration})
		}
	}
}

// expressRoutes reads the routes of a registration on a verified receiver. What is not
// read leaves a gap. expanded gets the calls that are read as a whole although their
// path or verb is not a literal.
func (s *moduleSet) expressRoutes(out *analysis.AnalysisReport, m *sourceModule, reg routeRegistration, locals map[string]*sitter.Node, expanded map[uintptr]bool) []expressRoute {
	receiver := reg.receiver.Utf8Text(m.src)
	usable := receiverUsable(m, reg.call, receiver)
	verb, named := methods[reg.verb.Utf8Text(m.src)]
	literal := map[string]analysis.Route{}
	if named {
		routes, _ := routesFromCall(m.file, m.src, reg.call, locals, usable)
		for _, r := range routes {
			literal[r.PathPattern] = r
		}
	}
	var parts []routePart
	whole := false
	if verb != "USE" || len(reg.arguments()) > 1 {
		parts, whole, _ = s.routeParts(m, reg, func(row *loopRow) ([]string, bool) {
			if named {
				return []string{verb}, true
			}
			return s.verbsOf(routeValue{m: m, n: reg.verb, row: row})
		})
	}
	var found []expressRoute
	limited := false
	for _, p := range parts {
		if p.path == "" {
			p.path = "/" // where the router is mounted
		}
		if p.reg.row == nil && !usable && len(literal) == 0 {
			break // another object with the name of the application
		}
		if len(out.Entries)+len(out.DispatchBindings)+len(out.InvocationContexts)+len(found) >= maxDerivedRecords {
			limited = true
			break
		}
		r, ok := literal[p.path]
		if p.reg.row != nil {
			r = analysis.Route{ID: fmt.Sprintf("route:%s:%d:%s:%s:%d", m.file, reg.span(m.file).StartByte, p.verb, p.path, p.index), Method: p.verb, PathPattern: p.path, Framework: "express", Registration: reg.span(m.file)}
		} else if !ok {
			made, _ := registeredRoutes(m.file, m.src, reg, p.verb, []string{p.path}, locals)
			r = made[0]
		}
		r.ID += p.choice()
		found = append(found, expressRoute{Route: r, reg: p.reg, seeds: s.seedsOf(m, p.reg.row), from: p.reg.row.rowEvidence()})
	}
	switch {
	case limited:
		s.unreadRemainder(out, m, reg, maxValues)
	case len(found) == 0:
		s.registrationGap(out, m, reg)
	case !whole:
		s.unreadRemainder(out, m, reg, len(found))
	default:
		expanded[reg.call.Id()] = true
		if reg.route != nil {
			expanded[reg.route.Id()] = true
		}
	}
	return found
}

// unreadRemainder says that a registration makes more routes than are read.
func (s *moduleSet) unreadRemainder(out *analysis.AnalysisReport, m *sourceModule, reg routeRegistration, read int) {
	detail := "a path, verb or element of the registration can also be something that is not read"
	if read >= maxValues || len(out.Entries)+read >= maxDerivedRecords {
		detail = "Finite registration limit reached (128/site or 10000 derived records/scan); remainder unexpanded"
	}
	addGap(out, analysis.Gap{Kind: "dynamic_registration_unresolved", Detail: detail, At: reg.span(m.file)})
}
