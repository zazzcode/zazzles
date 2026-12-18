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
	Members    int
	Settings   []*htmlSetting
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

	app   string
	order settingOrder
}

type settingOrder struct {
	file        string
	line, start int
	check       string
}

// settingPill is one status chip: the status class and its words.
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

// reviewSettings collects the callers whose setting is shown in the settings
// part, before items are attached to entries.
type reviewSettings struct {
	homes   map[string]analysis.SettingHome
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
	h := s.homes[u.ID]
	k := settingKey{file: u.Sink.Span.File, digest: u.Sink.SHA256, start: u.Sink.Span.StartByte, end: u.Sink.Span.EndByte,
		check: u.Configuration.Check, kind: h.Kind, app: h.ApplicationID, qal: h.Qualifier}
	set := s.byKey[k]
	if set == nil {
		set = &htmlSetting{Anchor: reviewAnchor("setting", fmt.Sprintf("%q %d %d %q %q %q %q %q", k.file, k.start, k.end, k.digest, k.check, k.kind, k.app, k.qal)), Title: item.Finding.Title, Check: k.check, Kind: h.Kind,
			Qualifier: s.labels.label(h.Qualifier), Location: s.labels.location(u.Sink.Span, ""), Recorded: h.Recorded,
			app: h.ApplicationID, order: settingOrder{k.file, u.Sink.Span.StartLine, k.start, k.check}}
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
		link := s.entryLink(c.Use.EntryID)
		if !slices.ContainsFunc(set.Carriers, func(l reviewLink) bool { return l.Anchor == link.Anchor }) {
			set.Carriers = append(set.Carriers, link)
		}
		if row := s.entries[c.Use.EntryID]; row != nil && !slices.ContainsFunc(row.SettingLinks, func(l reviewLink) bool { return l.Anchor == set.Anchor }) {
			row.SettingLinks = append(row.SettingLinks, reviewLink{Anchor: set.Anchor, Label: boundedReviewText(fmt.Sprintf("%s at %s:%d", set.Check, u.Sink.Span.File, u.Sink.Span.StartLine))})
		}
	}
}

// behind counts the entries a setting covers. A setting with no listed
// members has its qualifier, when it has one, and is otherwise not recorded.
func (s *reviewSettings) behind(set *htmlSetting) string {
	switch {
	case set.Kind == analysis.SettingEntry:
		return "1 entry"
	case set.Kind == analysis.SettingApplication && set.app != "":
		if a, ok := s.apps[set.app]; ok {
			return entryCount(len(a.EntryIDs)) + " of the application"
		}
	case set.Kind == analysis.SettingGroup && len(set.Members) > 0:
		return entryCount(len(set.Members))
	case set.Kind == analysis.SettingGroup && set.Qualifier.Text != "":
		return "under " + set.Qualifier.Text
	}
	return "not recorded"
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
	if len(s.byKey) == 0 && !entryScoped {
		return nil
	}
	v := &htmlSettings{EntryScoped: entryScoped}
	apps := map[string]*htmlSettingApp{}
	for _, set := range s.byKey {
		for i := range set.Items {
			countItem(set.Items[i].Finding, &set.Findings, &set.Review, &set.Protected, &set.NotApplicable)
		}
		set.Pills = settingPills(set.Items)
		set.Behind = s.behind(set)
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
					app.Identified, app.Root, app.Members = true, s.labels.label(a.Root), len(a.EntryIDs)
				}
				apps[id] = app
				v.Applications = append(v.Applications, app)
			}
			app.Settings = append(app.Settings, set)
			v.AppCount++
		case analysis.SettingGroup:
			v.Scoped = append(v.Scoped, set)
		default:
			v.Unrecorded = append(v.Unrecorded, set)
		}
	}
	v.ScopedCount, v.UnrecordedCount = len(v.Scoped), len(v.Unrecorded)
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

// textSettings writes the settings part of the text report: one line for each
// setting and the full lines of its records, before the entries. It returns
// the use IDs it wrote, so the record list does not repeat them.
func textSettings(w settingsWriter, r *analysis.AnalysisReport) map[string]bool {
	homes := analysis.PartitionSettings(r)
	written := map[string]bool{}
	type line struct {
		home  analysis.SettingHome
		index int
	}
	var apps, scoped, unknown []line
	for i, u := range r.Uses {
		h, ok := homes[u.ID]
		if !ok || h.Kind == analysis.SettingEntry || written[u.ID] {
			continue
		}
		written[u.ID] = true
		switch h.Kind {
		case analysis.SettingApplication:
			apps = append(apps, line{h, i})
		case analysis.SettingGroup:
			scoped = append(scoped, line{h, i})
		default:
			unknown = append(unknown, line{h, i})
		}
	}
	if len(written) == 0 {
		if sharedEntryScoped(r) {
			w.printf("settings: 0\nNo settings recorded in this selection.\n")
		}
		return written
	}
	roots := map[string]string{}
	for _, a := range r.Applications {
		roots[a.ID] = a.Root
	}
	w.printf("settings: %d (application %d, for a scope %d, scope not recorded %d)\n", len(written), len(apps), len(scoped), len(unknown))
	if sharedEntryScoped(r) {
		w.printf("This run analyzed only selected entries; settings recorded on other entries are not shown.\n")
	}
	for _, part := range []struct {
		name  string
		lines []line
	}{{"application", apps}, {"scope", scoped}, {"not recorded", unknown}} {
		for _, l := range part.lines {
			u := r.Uses[l.index]
			where := ""
			switch {
			case l.home.Kind == analysis.SettingApplication && roots[l.home.ApplicationID] != "":
				where = " application=" + roots[l.home.ApplicationID]
			case l.home.Kind == analysis.SettingApplication:
				where = " application=not identified"
			case len(l.home.EntryIDs) > 0:
				where = " entries=" + strings.Join(l.home.EntryIDs, ",")
			}
			w.printf("setting %s %s %s:%d scope=%q%s carrier=%s\n", part.name, u.Configuration.Check, u.Sink.Span.File, u.Sink.Span.StartLine, l.home.Qualifier, where, u.EntryID)
			w.record(l.index)
		}
	}
	return written
}

// settingsWriter writes text lines and the full line of one record.
type settingsWriter struct {
	printf func(format string, args ...any)
	record func(index int)
}
