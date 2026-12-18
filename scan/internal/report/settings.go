package report

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// htmlSettings is the first part of the report: the settings of the scanned
// application that hold beyond one entry, or whose reach is not recorded. A
// setting written for one entry stays with that entry.
type htmlSettings struct {
	Total                                      int
	Applications                               []*htmlSettingApp
	Scoped, Unrecorded                         []*htmlSetting
	AppCount, ScopedCount, UnrecordedCount     int
	EntryScoped, Derived                       bool
	Findings, Review, Protected, NotApplicable int
}

// htmlSettingApp is one known application, or the settings of applications
// that the scan could not identify.
type htmlSettingApp struct {
	Anchor     string
	Root       reviewLabel
	Identified bool
	// Members says how many entries the application has in this report.
	Members  string
	Settings []*htmlSetting
}

// htmlSetting is one setting: one place in the application's files, one check
// and one reach, with every record of it.
type htmlSetting struct {
	Anchor, Title, Check, Kind string
	Qualifier                  reviewLabel
	Location                   reviewLocation
	// Carriers are the entries the records were attached to; Members are the
	// exact entries of a group, when the producer could list them.
	Carriers, Members                          []reviewLink
	Items                                      []htmlItem
	Recorded                                   bool
	Findings, Review, Protected, NotApplicable int
	// Pills are the status chips of the setting's records, in status order.
	Pills []settingPill
	// Behind says how many entries the setting covers: the members of its
	// application or group, one entry, or that the reach is not recorded.
	Behind string

	home  analysis.SettingHome
	app   string
	order settingOrder
}

type settingOrder struct {
	file        string
	line, start int
	check       string
}

// settingPill is one status chip: the status class and its words. The
// chip counts records, folded checks included; the columns count rows.
type settingPill struct{ Status, Label string }

// settingPills counts the records of a setting by status, in the mock-up's
// order: Confirmed, Poor practice, Review, Protected, Not applicable.
func settingPills(items []htmlItem) []settingPill {
	order := []struct{ status, label string }{{"confirmed_vulnerability", "Confirmed"}, {"poor_practice", "Poor practice"},
		{"review", "Review"}, {"protected_for_claim", "Protected"}, {"not_applicable", "Not applicable"}}
	counts := map[string]int{}
	for _, item := range items {
		n := max(1, len(item.Callers))
		f := item.Finding
		switch {
		case f.Status == "confirmed_vulnerability" || f.Status == "poor_practice" || f.Status == "not_applicable":
			counts[f.Status] += n
		case f.RecordType == "protection":
			counts["protected_for_claim"] += n
		default:
			counts["review"] += n
		}
	}
	var out []settingPill
	for _, o := range order {
		if counts[o.status] > 0 {
			out = append(out, settingPill{o.status, o.label + ": " + plural(counts[o.status], "record")})
		}
	}
	return out
}

// settingKey identifies a setting: its place, the check, and the reach the
// records give it. Records of one setting on several entries share it.
type settingKey struct {
	file, digest          string
	start, end            int
	check, kind, app, qal string
}

func settingKeyOf(u *analysis.CandidateUse, h analysis.SettingHome) settingKey {
	return settingKey{file: u.Sink.Span.File, digest: u.Sink.SHA256, start: u.Sink.Span.StartByte, end: u.Sink.Span.EndByte,
		check: u.Configuration.Check, kind: h.Kind, app: h.ApplicationID, qal: h.Qualifier}
}

// settingUnit is one row of the settings part: one place, check and reach,
// with every record of it. The HTML and the text build their rows from
// settingUnits, so both count the same rows.
type settingUnit struct {
	key  settingKey
	home analysis.SettingHome
	// reps are the uses shown with their full record, in report order;
	// folded are uses grouped into one of them.
	reps, folded []int
}

// settingUnits partitions the setting records shown in the settings part,
// as BuildReview shows them: a record folded into a representative of the
// settings part joins its row; a record whose representative is shown at an
// entry is a row of its own. It returns the rows in report order and the row
// of every use ID it holds.
func settingUnits(r *analysis.AnalysisReport, homes map[string]analysis.SettingHome) ([]*settingUnit, map[string]*settingUnit) {
	homed := func(i int) bool {
		h, ok := homes[r.Uses[i].ID]
		return ok && h.Kind != analysis.SettingEntry
	}
	byFinding := make(map[string]int, len(r.Findings))
	for i := range r.Findings {
		byFinding[r.Findings[i].ID] = i
	}
	var units []*settingUnit
	byKey := map[settingKey]*settingUnit{}
	of := map[string]*settingUnit{}
	place := func(rep, i int) {
		h := homes[r.Uses[rep].ID]
		k := settingKeyOf(&r.Uses[rep], h)
		u := byKey[k]
		if u == nil {
			u = &settingUnit{key: k, home: h}
			byKey[k] = u
			units = append(units, u)
		}
		if rep == i {
			u.reps = append(u.reps, i)
		} else {
			u.folded = append(u.folded, i)
		}
		of[r.Uses[i].ID] = u
	}
	for i := range r.Uses {
		if !homed(i) || of[r.Uses[i].ID] != nil || i >= len(r.Findings) {
			continue
		}
		rep := i
		if g := r.Findings[i].GroupedInto; g != "" {
			if o, ok := byFinding[g]; ok && homed(o) {
				rep = o
			}
		}
		if rep != i && of[r.Uses[rep].ID] == nil {
			place(rep, rep)
		}
		place(rep, i)
	}
	return units, of
}

// settingPartCounts counts rows by part: application, scope, not recorded.
func settingPartCounts(units []*settingUnit) (app, scope, unknown int) {
	for _, u := range units {
		switch u.home.Kind {
		case analysis.SettingApplication:
			app++
		case analysis.SettingGroup:
			scope++
		default:
			unknown++
		}
	}
	return app, scope, unknown
}

// settingBehind says how many entries a setting covers, the same words in
// HTML and text. A roster narrowed by a selection counts what the selection
// recorded; a reach without members is not recorded. A scope is printed as
// its bounded label, as under Where.
func settingBehind(h analysis.SettingHome, apps map[string]analysis.Application, entryScoped bool) string {
	switch {
	case h.Kind == analysis.SettingEntry:
		return "1 entry"
	case h.Kind == analysis.SettingApplication && h.ApplicationID != "":
		if a, ok := apps[h.ApplicationID]; ok {
			return applicationMembers(len(a.EntryIDs), entryScoped, " of the application")
		}
	case h.Kind == analysis.SettingGroup && len(h.EntryIDs) > 0:
		return applicationMembers(len(h.EntryIDs), entryScoped, "")
	case h.Kind == analysis.SettingGroup && h.Qualifier != "":
		return "under " + boundedReviewText(h.Qualifier)
	}
	return "not recorded"
}

// applicationMembers counts members: "6 entries" with a suffix, "2 entries
// recorded in this selection" after a selection. An empty roster after a
// selection holds "none of its entries in this selection"; outside a
// selection it is not recorded, the words of an unknown reach.
func applicationMembers(n int, entryScoped bool, suffix string) string {
	switch {
	case n == 0 && entryScoped:
		return "none of its entries in this selection"
	case n == 0:
		return "not recorded"
	case entryScoped:
		return entryCount(n) + " recorded in this selection"
	}
	return entryCount(n) + suffix
}

// reviewSettings collects the callers whose setting is shown in the settings
// part, before items are attached to entries.
type reviewSettings struct {
	homes   map[string]analysis.SettingHome
	units   []*settingUnit
	unitOf  map[string]*settingUnit
	byKey   map[settingKey]*htmlSetting
	apps    map[string]analysis.Application
	entries map[string]*htmlRow
	labels  *reviewLabels
}

func newReviewSettings(r *analysis.AnalysisReport, rows map[string]*htmlRow, labels *reviewLabels) *reviewSettings {
	s := &reviewSettings{homes: analysis.PartitionSettings(r), byKey: map[settingKey]*htmlSetting{},
		apps: map[string]analysis.Application{}, entries: rows, labels: labels}
	for _, a := range r.Applications {
		s.apps[a.ID] = a
	}
	s.units, s.unitOf = settingUnits(r, s.homes)
	return s
}

// homed reports whether a caller's record is shown in the settings part: a
// setting whose reach is not one entry.
func (s *reviewSettings) homed(call *reviewCaller) bool {
	h, ok := s.homes[call.Use.ID]
	return ok && h.Kind != analysis.SettingEntry
}

// add puts a representative item in its setting and links the setting from
// the entry that carries each of its records.
func (s *reviewSettings) add(item htmlItem) {
	u := item.Use
	unit := s.unitOf[u.ID]
	h, k := unit.home, unit.key
	set := s.byKey[k]
	if set == nil {
		set = &htmlSetting{Anchor: reviewAnchor("setting", fmt.Sprintf("%q %d %d %q %q %q %q %q", k.file, k.start, k.end, k.digest, k.check, k.kind, k.app, k.qal)), Title: item.Finding.Title, Check: k.check, Kind: h.Kind,
			Qualifier: s.labels.label(h.Qualifier), Location: s.labels.location(u.Sink.Span, ""), Recorded: h.Recorded,
			home: h, app: h.ApplicationID, order: settingOrder{k.file, u.Sink.Span.StartLine, k.start, k.check}}
		for _, id := range h.EntryIDs {
			set.Members = append(set.Members, s.entryLink(id))
		}
		s.byKey[k] = set
	}
	set.Items = append(set.Items, item)
	callers := item.Callers
	if len(callers) == 0 {
		callers = []*reviewCaller{item.Caller}
	}
	for _, c := range callers {
		c.Carrier = true
		link := s.entryLink(c.Use.EntryID)
		if !slices.ContainsFunc(set.Carriers, func(l reviewLink) bool { return l.Anchor == link.Anchor }) {
			set.Carriers = append(set.Carriers, link)
		}
		if row := s.entries[c.Use.EntryID]; row != nil && !slices.ContainsFunc(row.SettingLinks, func(l reviewLink) bool { return l.Anchor == set.Anchor }) {
			row.SettingLinks = append(row.SettingLinks, reviewLink{Anchor: set.Anchor, Label: boundedReviewText(fmt.Sprintf("%s at %s:%d", set.Check, u.Sink.Span.File, u.Sink.Span.StartLine))})
		}
	}
}

func entryCount(n int) string {
	if n == 1 {
		return "1 entry"
	}
	return fmt.Sprintf("%d entries", n)
}

func (s *reviewSettings) entryLink(id string) reviewLink {
	if row := s.entries[id]; row != nil {
		return reviewLink{Anchor: row.Anchor, Label: row.EntryLabel.Text}
	}
	return reviewLink{Anchor: reviewAnchor("entry", id), Label: boundedReviewText(id)}
}

// view orders the settings: known applications by root, then settings of an
// application not identified, then settings for a scope, then settings whose
// scope is not recorded. entryScoped marks a run over selected entries.
func (s *reviewSettings) view(entryScoped bool) *htmlSettings {
	if len(s.units) == 0 && !entryScoped {
		return nil
	}
	v := &htmlSettings{EntryScoped: entryScoped}
	apps := map[string]*htmlSettingApp{}
	for _, set := range s.byKey {
		for i := range set.Items {
			countItem(set.Items[i].Finding, &set.Findings, &set.Review, &set.Protected, &set.NotApplicable)
		}
		set.Pills = settingPills(set.Items)
		set.Behind = settingBehind(set.home, s.apps, entryScoped)
		v.Findings += set.Findings
		v.Review += set.Review
		v.Protected += set.Protected
		v.NotApplicable += set.NotApplicable
		v.Derived = v.Derived || !set.Recorded
		switch set.Kind {
		case analysis.SettingApplication:
			id := set.app
			app := apps[id]
			if app == nil {
				app = &htmlSettingApp{Anchor: reviewAnchor("application", id)}
				if a, ok := s.apps[id]; ok && id != "" {
					app.Identified, app.Root, app.Members = true, s.labels.label(a.Root), applicationMembers(len(a.EntryIDs), entryScoped, "")
				}
				apps[id] = app
				v.Applications = append(v.Applications, app)
			}
			app.Settings = append(app.Settings, set)
		case analysis.SettingGroup:
			v.Scoped = append(v.Scoped, set)
		default:
			v.Unrecorded = append(v.Unrecorded, set)
		}
	}
	v.AppCount, v.ScopedCount, v.UnrecordedCount = settingPartCounts(s.units)
	v.Total = v.AppCount + v.ScopedCount + v.UnrecordedCount
	slices.SortFunc(v.Applications, func(a, b *htmlSettingApp) int {
		if a.Identified != b.Identified {
			if a.Identified {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Root.Text, b.Root.Text)
	})
	for _, app := range v.Applications {
		sortSettings(app.Settings)
	}
	sortSettings(v.Scoped)
	sortSettings(v.Unrecorded)
	return v
}

func sortSettings(list []*htmlSetting) {
	slices.SortFunc(list, func(a, b *htmlSetting) int {
		x, y := a.order, b.order
		if c := strings.Compare(x.file, y.file); c != 0 {
			return c
		}
		if x.line != y.line {
			return x.line - y.line
		}
		if x.start != y.start {
			return x.start - y.start
		}
		if c := strings.Compare(x.check, y.check); c != 0 {
			return c
		}
		return strings.Compare(a.Anchor, b.Anchor)
	})
	for _, set := range list {
		slices.SortStableFunc(set.Items, func(a, b htmlItem) int {
			if itemRank(a.Finding) != itemRank(b.Finding) {
				return itemRank(a.Finding) - itemRank(b.Finding)
			}
			return strings.Compare(a.Finding.ID, b.Finding.ID)
		})
		slices.SortFunc(set.Carriers, func(a, b reviewLink) int { return strings.Compare(a.Label+a.Anchor, b.Label+b.Anchor) })
	}
}

// all lists every setting of the part, in display order.
func (v *htmlSettings) all() []*htmlSetting {
	var out []*htmlSetting
	for _, app := range v.Applications {
		out = append(out, app.Settings...)
	}
	return append(append(out, v.Scoped...), v.Unrecorded...)
}

// countItem adds one displayed item to the counts of its part.
func countItem(f analysis.Finding, findings, review, protected, notApplicable *int) {
	switch {
	case f.Status == "not_applicable":
		*notApplicable++
	case f.RecordType == "finding":
		*findings++
	case f.RecordType == "protection":
		*protected++
	default:
		*review++
	}
}

// settingKindWords names a setting's reach for the Reach column.
func settingKindWords(set *htmlSetting) string {
	switch set.Kind {
	case analysis.SettingApplication:
		return "App-wide"
	case analysis.SettingGroup:
		if len(set.Members) > 0 {
			return "Entries"
		}
		return "Scope"
	}
	return "Not recorded"
}

// textSettings writes the settings part of the text report before the
// entries: the rows of settingUnits, as in the HTML, each with the full lines
// of its records and one line for each record folded into them. It returns
// the use IDs it wrote, so the record list does not repeat them.
func textSettings(w settingsWriter, r *analysis.AnalysisReport) map[string]bool {
	units, of := settingUnits(r, analysis.PartitionSettings(r))
	written := make(map[string]bool, len(of))
	for id := range of {
		written[id] = true
	}
	scoped := sharedEntryScoped(r)
	if len(units) == 0 {
		if scoped {
			w.printf("settings: 0\nNo settings recorded in this selection.\n")
		}
		return written
	}
	apps, roots := map[string]analysis.Application{}, map[string]string{}
	for _, a := range r.Applications {
		apps[a.ID], roots[a.ID] = a, a.Root
	}
	app, scope, unknown := settingPartCounts(units)
	w.printf("settings: %d (application %d, for a scope %d, scope not recorded %d)\n", len(units), app, scope, unknown)
	if scoped {
		w.printf("This run analyzed only selected entries; settings recorded on other entries are not shown.\n")
	}
	for _, part := range []struct{ name, kind string }{{"application", analysis.SettingApplication}, {"scope", analysis.SettingGroup}, {"not recorded", analysis.SettingUnknown}} {
		for _, u := range units {
			if u.home.Kind != part.kind {
				continue
			}
			first := r.Uses[u.reps[0]]
			where := ""
			switch {
			case u.home.Kind == analysis.SettingApplication && roots[u.home.ApplicationID] != "":
				where = " application=" + roots[u.home.ApplicationID]
			case u.home.Kind == analysis.SettingApplication:
				where = " application=not identified"
			case len(u.home.EntryIDs) > 0:
				where = " entries=" + strings.Join(u.home.EntryIDs, ",")
			}
			var carriers []string
			for _, i := range append(append([]int{}, u.reps...), u.folded...) {
				if !slices.Contains(carriers, r.Uses[i].EntryID) {
					carriers = append(carriers, r.Uses[i].EntryID)
				}
			}
			w.printf("setting %s %s %s:%d scope=%q%s behind=%q carriers=%s\n", part.name, first.Configuration.Check, first.Sink.Span.File, first.Sink.Span.StartLine,
				u.home.Qualifier, where, settingBehind(u.home, apps, scoped), strings.Join(carriers, ","))
			for _, i := range u.reps {
				w.record(i)
			}
			for _, i := range u.folded {
				f := r.Findings[i]
				w.printf("grouped %s [%s] check=%s entry=%s into=%s\n", f.Title, f.Status, r.Uses[i].Configuration.Check, r.Uses[i].EntryID, f.GroupedInto)
			}
		}
	}
	return written
}

// settingsWriter writes text lines and the full line of one record.
type settingsWriter struct {
	printf func(format string, args ...any)
	record func(index int)
}
