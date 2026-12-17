package langjs

import (
	"fmt"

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
	for _, p := range parts {
		if p.path == "" {
			p.path = "/" // where the router is mounted
		}
		if p.reg.row == nil && !usable && len(literal) == 0 {
			break // another object with the name of the application
		}
		if len(out.Entries)+len(out.DispatchBindings)+len(out.InvocationContexts)+len(found) >= maxDerivedRecords {
			whole = false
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
