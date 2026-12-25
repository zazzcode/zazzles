package langjs

import (
	"fmt"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// handoverOf is the call that hands the outermost object of one of the ways to a router to
// code that was not read.
func (s *moduleSet) handoverOf(o routerOrigin) *analysis.Evidence {
	places, _ := s.placesAt(o, nil)
	for _, p := range places {
		if handed := s.wayHandover(o, p); handed != nil {
			return handed
		}
	}
	return nil
}

// wayHandover is the call that hands the outermost object of a way to code that was not
// read: the router itself when nothing mounts it, else the object that the outermost
// mount is made on. Then no read mount gives the way its first prefix. An outermost mount
// on an object that the project does not make is such a call itself, when it gets a second
// object of the project. A way with a part
// that is not read says so already (noteOpen).
func (s *moduleSet) wayHandover(o routerOrigin, p mountPlace) *analysis.Evidence {
	if p.open {
		return nil
	}
	top := o
	if len(p.mounts) > 0 {
		if len(p.mounts[0].parents) == 0 {
			if handed, ok := s.mounts.unreadOn[p.mounts[0]]; ok {
				return &handed
			}
			return nil
		}
		top = p.mounts[0].parents[0]
	}
	if handed, ok := s.mounts.unread[top.id()]; ok {
		return &handed
	}
	return nil
}

// below reports that a read way to a router leads over the object with the given ID.
func (s *moduleSet) below(o routerOrigin, id routerID) bool {
	places, _ := s.placesAt(o, nil)
	return slices.ContainsFunc(places, func(p mountPlace) bool {
		return slices.ContainsFunc(p.mounts, func(mount *routerMount) bool { return len(mount.parents) > 0 && mount.parents[0].id() == id })
	})
}

// placesOf lists the ways to the router that a registration names. A router that is
// mounted nowhere has one, with no prefix but its own.
func (s *moduleSet) placesOf(m *sourceModule, receiver *sitter.Node) []mountPlace {
	var out []mountPlace
	lost := false        // each way to the router ended at a limit
	var cut *routerMount // a limit left out a way to one of the routers
	var origins []routerOrigin
	if s.mounts != nil && receiver != nil {
		origins = s.routersAt(routeValue{m: m, n: receiver}, 0)
		for _, o := range origins {
			places, left := s.placesAt(o, nil)
			if cut == nil {
				cut = left
			}
			lost = lost || len(places) == 0
			for _, p := range places {
				p.unread = s.wayHandover(o, p)
				// A function that gets two applications registers its route once.
				if i := slices.IndexFunc(out, func(q mountPlace) bool { return p.suffix() == q.suffix() }); i < 0 {
					out = append(out, p)
				} else if out[i].unread == nil {
					out[i].unread = p.unread
				}
			}
		}
	}
	if len(out) == 0 {
		place := mountPlace{open: lost}
		if lost {
			if place.cut = cut; cut == nil {
				place.cut = s.mounts.last
			}
		}
		return []mountPlace{place}
	}
	for i := range out {
		if out[i].cut == nil {
			out[i].cut = cut
		}
	}
	return out
}

// placesAt also gives a mount of the router, or of one above it, that a limit left out.
func (s *moduleSet) placesAt(o routerOrigin, way []routerID) (out []mountPlace, left *routerMount) {
	id := o.id()
	if known, ok := s.mounts.places[id]; ok {
		return known.places, known.cut
	}
	own, ownOpen := s.ownPrefix(o)
	cut := s.mounts.cut
	leave := func(mount *routerMount) {
		if s.mounts.leaveOut(mount); left == nil {
			left = mount
		}
	}
	for _, mount := range s.mounts.of[id] {
		if s.mounts.steps++; slices.Contains(way, id) || len(way) >= maxRouterDepth || s.mounts.steps > maxMountSteps {
			s.mounts.leaveOut(mount)
			s.mounts.cut++
			return nil, mount
		}
		above := []mountPlace{{}}
		if len(mount.parents) > 0 {
			var lost *routerMount
			// A way above ended at a limit, also when no way above is left.
			if above, lost = s.placesAt(mount.parents[0], append(slices.Clone(way), id)); left == nil {
				left = lost
			}
		}
		paths, open := []string{""}, false
		if mount.path.n != nil {
			paths, open = s.mountPaths(mount.path)
		}
		mount.start = mount.m.callSpan(mount.call).StartByte
		for _, p := range above {
			if len(p.mounts) >= maxRouterDepth {
				leave(mount) // found on a short way, from a router that was read before
				continue
			}
			for _, path := range paths {
				if len(out) == maxValues {
					leave(mount)
					break
				}
				out = append(out, mountPlace{prefix: joinPath(joinPath(p.prefix, path), own), mounts: append(slices.Clone(p.mounts), mount), open: p.open || open || ownOpen})
			}
		}
	}
	if len(s.mounts.of[id]) == 0 {
		out = []mountPlace{{prefix: own, open: ownOpen}}
	}
	// Each way that is kept has lost a twin, perhaps one without a login (see stopped).
	for i := range out {
		out[i].cut = left
	}
	// What a circle cut off here can be whole on another way.
	if len(way) == 0 || cut == s.mounts.cut {
		s.mounts.places[id] = routerWays{places: out, cut: left}
	}
	return out, left
}

func (x *routerMounts) leaveOut(mount *routerMount) {
	x.last = mount
	if !slices.Contains(x.tooDeep, mount) {
		x.tooDeep = append(x.tooDeep, mount)
	}
}

// ownPrefix is the path that a router has itself: new Router({ prefix: '/a' }), or
// router.prefix('/a').
func (s *moduleSet) ownPrefix(o routerOrigin) (prefix string, open bool) {
	var given []routeValue
	if args := unwrappedCallArgs(o.n); len(args) > 0 {
		if v := s.memberOf(routeValue{m: o.m, n: args[0]}, "prefix"); v.n != nil {
			given = append(given, v)
		}
	}
	given = append(given, s.mounts.prefixes[o.id()]...)
	if len(given) == 0 {
		return "", false
	}
	if len(given) > 1 {
		return "", true
	}
	v := given[0]
	if paths, whole, other := s.pathsOf(v); whole && !other && len(paths) == 1 {
		return paths[0], false
	}
	return "", true
}

// joinPath puts a path behind a prefix. The empty path and / are the prefix itself.
func joinPath(prefix, path string) string {
	if prefix = strings.TrimRight(prefix, "/"); prefix == "" {
		return path
	}
	return strings.TrimRight(prefix+"/"+strings.TrimLeft(path, "/"), "/")
}

// mounted gives a route the path of a place, and an identity of its own. The last / of a
// pattern belongs to it.
func (p mountPlace) mounted(r analysis.Route, pattern bool) analysis.Route {
	end := ""
	if pattern && strings.HasSuffix(r.PathPattern, "/") && strings.Trim(p.prefix, "/") != "" {
		end = "/"
	}
	r.PathPattern = joinPath(p.prefix, r.PathPattern) + end
	r.ID += p.suffix()
	return r
}

func (p mountPlace) suffix() string {
	if len(p.mounts) == 0 {
		return ""
	}
	at := p.mounts[len(p.mounts)-1]
	return fmt.Sprintf(":mount:%s:%d:%s", at.m.file, at.start, p.prefix)
}

// evidence shows the calls that mount the router, outermost first.
func (p mountPlace) evidence() []analysis.Evidence {
	var out []analysis.Evidence
	for _, mount := range p.mounts {
		out = append(out, mount.m.callEvidence("router_mount", mount.call))
		if imp, ok := mount.m.imports[mount.router.Utf8Text(mount.m.src)]; ok && imp.declaration != nil {
			out = append(out, mount.m.evidence("router_import", imp.declaration))
		}
	}
	return out
}

// creditedMount is the mount that carries a route: the innermost one. router is the place of
// the argument that hands on the router of the route, on the name on of module m. credited
// says that the middleware in front of that argument counts as the login of the route. That
// needs one way to read the call: the router is of another file, named by its import, and
// the call is made on a name that its file makes an application or router. Any other login
// of the call perhaps runs before the route.
func (s *moduleSet) creditedMount(context []analysis.Evidence, m *sourceModule, on *sitter.Node) (mm *sourceModule, mount routeRegistration, router int, credited bool) {
	for i := len(context) - 1; i >= 0; i-- {
		if context[i].Kind != "router_mount" {
			continue
		}
		mm = s.modules[context[i].Span.File]
		if mm == nil {
			break
		}
		mount, ok := mm.registrationAt(context[i].Span)
		if !ok || mount.receiver == nil {
			break
		}
		args := unwrappedCallArgs(mount.call)
		router = s.routerPlace(mm, mount.call, args, m, on)
		if router < 0 {
			return mm, mount, len(args), false
		}
		name := mount.receiver.Utf8Text(mm.src)
		imp, imported := mm.imports[args[router].Utf8Text(mm.src)]
		return mm, mount, router, imported && (imp.name == "*" || imp.name == "default") && mm.receivers[name] && !shadowed(mount.call, name, mm.src)
	}
	return nil, routeRegistration{}, 0, false
}

// routerPlace is the place of the argument of a mounting call that hands on the router that
// the name on stands for, or -1 when that is not one place.
func (s *moduleSet) routerPlace(mm *sourceModule, call *sitter.Node, args []*sitter.Node, m *sourceModule, on *sitter.Node) int {
	if on == nil || s.mounts == nil {
		return -1
	}
	at := -1
	for _, o := range s.routersAt(routeValue{m: m, n: on}, 0) {
		for _, mount := range s.mounts.of[o.id()] {
			if mount.m != mm || !sameNode(mount.call, call) {
				continue
			}
			i := slices.IndexFunc(args, func(a *sitter.Node) bool { return sameNode(a, mount.router) })
			if i < 0 || at >= 0 && i != at {
				return -1
			}
			at = i
		}
	}
	return at
}

// owner is the module of the application that the route ends at.
func (p mountPlace) owner(m *sourceModule) *sourceModule {
	if len(p.mounts) > 0 {
		return p.mounts[0].m
	}
	return m
}

// noteUnread gives the newest entries the fact that their path can lack a prefix: their
// router is handed to code that was not read, and no way to it is read.
func (p mountPlace) noteUnread(out *analysis.AnalysisReport, before int) {
	for i := before; p.unread != nil && i < len(out.Entries); i++ {
		if handed := *p.unread; out.Entries[i].HTTP != nil {
			out.Entries[i].HTTP.PrefixUnread = &handed
		}
	}
}

// noteOpen says that the path of the newest entries lacks a prefix that is not read, and
// that a limit left a mount of the router out: then a way to the route is not followed,
// perhaps one without a login, and a login of these entries is not credited unless
// everyWay says that it runs on every way to the router (nil: none does).
func (p mountPlace) noteOpen(out *analysis.AnalysisReport, before int, at analysis.Span, everyWay func(*analysis.EntryAccess) bool) {
	for i := before; p.open && i < len(out.Entries); i++ {
		out.Entries[i].Gaps = append(out.Entries[i].Gaps, analysis.Gap{Kind: "dynamic_path", Detail: "the path that the router is mounted at is not read; the path is shown without it", At: at})
	}
	if p.cut != nil {
		gap := mountLimitGap(p.cut.m.callSpan(p.cut.call))
		for i := before; i < len(out.Entries); i++ {
			if everyWay != nil && everyWay(out.Entries[i].Access) {
				out.Entries[i].Gaps = append(out.Entries[i].Gaps, gap)
			} else {
				stopped(out.Entries[i:i+1], gap)
			}
		}
	}
}

// loginOnEveryWay reports a required login of the route of call, on the router receiver, that
// runs on each way to the router, also on one that a limit left out: a login in the call
// itself, or of a use call that surely runs before it, on the same router or before every
// mount of the router that the scan knows (guardsMounts; a mount that a limit left out is one
// of them). The login of a mount call is perhaps not on the way that is left out.
func (s *moduleSet) loginOnEveryWay(m *sourceModule, call *sitter.Node, receiver string) func(*analysis.EntryAccess) bool {
	return func(access *analysis.EntryAccess) bool {
		if access == nil || access.Authentication != analysis.AccessRequired {
			return false
		}
		var uses []receiverCall
		for i, ev := range access.Sources {
			if ev.Kind != "access_middleware" || ev.Span.File != m.file {
				continue
			}
			if int(call.StartByte()) <= ev.Span.StartByte && ev.Span.EndByte <= int(call.EndByte()) {
				return true
			}
			// A login of a use call follows the evidence of that call.
			if use := access.Sources[max(i-1, 0)]; i > 0 && use.Kind == "access_registration" && use.Span.File == m.file {
				if uses == nil {
					uses = s.usesBefore(m, call, receiver)
				}
				if slices.ContainsFunc(uses, func(c receiverCall) bool {
					return int(c.call.StartByte()) <= use.Span.StartByte && use.Span.EndByte == int(c.call.EndByte())
				}) {
					return true
				}
			}
		}
		return false
	}
}

// mountLimitGap says that a mount of a router is not followed.
func mountLimitGap(at analysis.Span) analysis.Gap {
	return analysis.Gap{Kind: "router_mount_limit", Detail: mountLimitDetail + "; this route is not made for that mount", At: at}
}

const mountLimitDetail = "Router mount nesting is cyclic, or exceeds 32 levels or 128 places"

// mountGaps reports the limits that were reached, and the mounts that are not followed: for
// those one note for each file, at the first place, with the number of places.
func (s *moduleSet) mountGaps(out *analysis.AnalysisReport) {
	for _, gap := range s.routeLimits.notes {
		addGap(out, gap)
	}
	count := map[string]int{}
	var first []*routerMount
	for _, mount := range s.mounts.tooDeep {
		if count[mount.m.file]++; count[mount.m.file] == 1 {
			first = append(first, mount)
		}
	}
	for _, mount := range first {
		detail := mountLimitDetail
		if n := count[mount.m.file]; n > 1 {
			detail += fmt.Sprintf(" (%d mounts in this file)", n)
		}
		addGap(out, analysis.Gap{Kind: "router_mount_limit", Detail: detail, At: mount.m.callSpan(mount.call)})
	}
}
