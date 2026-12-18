package report

import (
	"fmt"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// htmlSettings is the first part of the report: the settings of the scanned
// application that hold beyond one entry, or whose reach is not recorded. A
// setting written for one entry stays with that entry. Its groups follow the
// setting order of repair_rank; one row is one setting problem.
type htmlSettings struct {
	Total                                      int
	Groups                                     []*htmlSettingGroup
	AppCount, ScopedCount, UnrecordedCount     int
	EntryScoped, Derived                       bool
	Findings, Review, Protected, NotApplicable int
}

// htmlSettingGroup is one application, one scope, or one setting whose reach
// is not recorded.
type htmlSettingGroup struct {
	Anchor, Kind, Head string
	Root               reviewLabel
	Identified         bool
	// Members says how many entries the application has in this report.
	Members  string
	Settings []*htmlSetting
}

// htmlSetting is one setting problem: one place, its primary type and its
// target, with every record of it. Several checks at one place are details of
// one row, each with its own record.
type htmlSetting struct {
	Anchor, Key, Title, Check, Kind string
	// Aliases are the anchors the row's checks had as rows of their own.
	Aliases   []string
	Checks    []string
	Qualifier reviewLabel
	Location  reviewLocation
	// Carriers are the entries the records were attached to; Members are the
	// exact entries of a group, when the producer could list them.
	Carriers, Members                          []reviewLink
	Body                                       htmlProblemBody
	Recorded                                   bool
	Findings, Review, Protected, NotApplicable int
	// Pills are the status chips of the setting's records, in status order.
	Pills []settingPill
	// Behind says how many entries the setting covers: the members of its
	// application or group, one entry, or that the reach is not recorded.
	Behind, Worst string
}

// settingPill is one status chip: the status class and its words. The
// chip counts records, folded checks included; the columns count rows.
type settingPill struct{ Status, Label string }

// settingPills counts the records of a setting by status, in the mock-up's
// order: Confirmed, Poor practice, Review, Protected, Not applicable.
func settingPills(r *analysis.AnalysisReport, records []int) []settingPill {
	order := []struct{ status, label string }{{"confirmed_vulnerability", "Confirmed"}, {"poor_practice", "Poor practice"},
		{"review", "Review"}, {"protected_for_claim", "Protected"}, {"not_applicable", "Not applicable"}}
	counts := map[string]int{}
	for _, i := range records {
		const n = 1
		f := r.Findings[i]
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

func entryCount(n int) string {
	if n == 1 {
		return "1 entry"
	}
	return fmt.Sprintf("%d entries", n)
}

// all lists every setting of the part, in display order.
func (v *htmlSettings) all() []*htmlSetting {
	var out []*htmlSetting
	for _, g := range v.Groups {
		out = append(out, g.Settings...)
	}
	return out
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
