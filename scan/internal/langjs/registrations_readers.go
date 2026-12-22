package langjs

import (
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file is the one bridge from the existing Express and Next.js readers to the
// registered functions of step 06 (06-middleware.md section 4, "Existing readers add
// precision through the same fields, last"). It adds no reading rule: it reads what those
// readers already recorded on the entries of the report, after the general collector has
// found every row that a line can show, and passes it on in the same fields.
//
//   - Express: the middleware that the access evidence of a route records
//     (EntryAccess.Sources, the evidence "access_middleware" of each item of the chain, in
//     the order the reader walks it: the mount that carries the route, the earlier
//     app.use calls, then the route's own arguments). A row whose value is that middleware
//     gets the route as a further tied entry and a placement with the source reader. Its
//     entry_ids are then its own lines and these routes; a tie by the same object stays on
//     the object.
//   - Next.js: the project's root middleware that the reader attaches to an entry as the
//     stage "next_middleware" when its matcher covers the entry. No line hands it over, so
//     it is one row of the site kind reader, tied to those entries.
//
// The collector and its tests name no framework (06.8); this file does, and review checks
// it.

// registrationReaders turns this bridge off for TestRegistrationReaders (06.6): without it
// every row and tie of the collector stays, and only the placements and the rows of the
// site kind reader go.
var registrationReaders = true

// readerPlace is one entry that a reader records a middleware for: the entry, the place of
// the middleware in the chain that the access evidence records, and whether the reader is
// sure that it stands before the route: not when the access evidence gives the item a gap
// that says so (access_guard_uncertain, middleware_mount_unresolved). What the middleware
// checks is no part of a placement: access_guard_unmodeled leaves it sure.
type readerPlace struct {
	entry, order int
	sure         bool
}

// passReaderFacts is RegistrationFacts.Readers of JavaScript.
func (s *moduleSet) passReaderFacts(r *analysis.AnalysisReport, g *parse.Registrations) {
	if !registrationReaders || r == nil || g == nil {
		return
	}
	places := map[analysis.Span][]readerPlace{}
	for i, e := range r.Entries {
		if e.HTTP == nil || e.HTTP.Framework != "express" || e.Access == nil {
			continue
		}
		order := 0
		for _, ev := range e.Access.Sources {
			if ev.Kind != "access_middleware" {
				continue
			}
			sure := !slices.ContainsFunc(e.Access.Gaps, func(g analysis.Gap) bool {
				return (g.Kind == uncertainGuard || g.Kind == "middleware_mount_unresolved") && within(ev.Span, g.At)
			})
			places[ev.Span] = append(places[ev.Span], readerPlace{entry: i, order: order, sure: sure})
			order++
		}
	}
	for i := range g.Rows {
		row := &g.Rows[i]
		at, ok := places[row.Value]
		if row.Value.File == "" || !ok {
			continue
		}
		var own []int
		if row.Tie == parse.TieOwnLine {
			own = row.Tied
		}
		row.Placement, row.ReaderEntries = expressPlacement(own, at)
	}
	s.nextReaderRows(r, g)
}

// within says that span a lies inside span b.
func within(a, b analysis.Span) bool {
	return a.File == b.File && b.StartByte <= a.StartByte && a.EndByte <= b.EndByte
}

// expressPlacement is the placement of a row whose value the access evidence of the
// entries at records, and the entries beyond own, the row's own lines, that it ties. The
// row's entry_ids are then own and these entries; a tie by the same object stays on the
// object (design 2.4). It runs before the handler when the reader is sure for every entry;
// it reaches these entries when the reader records every own line too; its order is the
// one place it has in every chain.
func expressPlacement(own []int, at []readerPlace) (*analysis.RegistrationPlacement, []int) {
	var entries, more []int
	sure, order := true, at[0].order
	for _, p := range at {
		entries = append(entries, p.entry)
		sure = sure && p.sure
		if p.order != order {
			order = -1
		}
		if !slices.Contains(own, p.entry) && !slices.Contains(more, p.entry) {
			more = append(more, p.entry)
		}
	}
	placement := &analysis.RegistrationPlacement{Source: analysis.PlacementSourceReader, Runs: "before_the_handler", Reach: "these_entries"}
	if !sure {
		placement.Runs = "cannot_tell"
	}
	for _, e := range own {
		if !slices.Contains(entries, e) {
			placement.Reach = "cannot_tell" // the reader records the line for some of its own entries only
		}
	}
	if sure && order >= 0 {
		placement.Order = &order
	}
	slices.Sort(more)
	return placement, more
}

// nextReaderRows adds one row of the site kind reader for each root middleware of a
// Next.js project that the reader attaches to entries.
func (s *moduleSet) nextReaderRows(r *analysis.AnalysisReport, g *parse.Registrations) {
	type file struct {
		mw      *nextMiddleware
		entries []int
	}
	var found []*file
	for i, e := range r.Entries {
		c := s.nodeHTTP[e.ID]
		if c == nil {
			continue
		}
		for _, st := range c.stages {
			if st.Name != "next_middleware" {
				continue
			}
			for _, mw := range s.nextMiddlewares {
				if mw == nil || mw.module == nil || mw.fn == nil || mw.fn.ChildByFieldName("body") == nil ||
					parse.Span(mw.module.file, mw.fn.ChildByFieldName("body")) != st.Evidence.Span {
					continue
				}
				at := slices.IndexFunc(found, func(f *file) bool { return f.mw == mw })
				if at < 0 {
					found = append(found, &file{mw: mw})
					at = len(found) - 1
				}
				if !slices.Contains(found[at].entries, i) {
					found[at].entries = append(found[at].entries, i)
				}
			}
		}
	}
	for _, f := range found {
		at := parse.Span(f.mw.module.file, f.mw.fn)
		slices.Sort(f.entries)
		g.Rows = append(g.Rows, parse.RegistrationRow{Definition: &at, DefinitionKind: parse.ValueFunction, Site: parse.SiteReader, Line: at,
			Tie: parse.TieNone, ReaderEntries: f.entries,
			Placement: &analysis.RegistrationPlacement{Source: analysis.PlacementSourceReader, Runs: "before_the_handler", Reach: "these_entries"}})
	}
}
