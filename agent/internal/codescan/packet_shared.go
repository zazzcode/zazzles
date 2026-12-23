package codescan

import (
	"errors"
	"slices"
)

// The fixed sentences a packet response carries with the saved shared code
// list (spec 06, 4.4 and 4.5). They are the HTML report's sentences, so the
// engineer reads the same limits in both.
const (
	sharedIntroNote = "Several entries reach each of these places, or the function that holds it, so a repair here can affect all of them. " +
		"One entry alone can reach an operation in such a function: read the entries of each place. " +
		"Sharing is a fact; it does not show that one repair is enough. An item can meet several places, and a repair at " +
		"one place covers only the values that pass through it. Check every entry listed, also those without a finding."
	sharedMiddlewareNote = "Middleware is not listed in this report. That no middleware is listed proves nothing about an entry."
	sharedListedNote     = "Only entries with a recorded use are listed, and a wrapper lists the entries that record it, " +
		"so this is not a complete list of callers. Search the code for other callers before changing a shared place."
	sharedAbsentNote = "Shared code is not recorded by the build that wrote this report."
	// The scope of the run, as the HTML report and the console state it. The
	// family sentences name the saved field, not its values.
	sharedEntryScopeNote = "This run analyzed only selected entries. Places are counted only within those entries; " +
		"shared use by entries outside the selection is not shown."
	sharedOnlyFamiliesNote = "This run judged only some analyzer families, named in only_families of findings.json. " +
		"Records of other families keep the status they have without judgment, and the counts include them with that status."
	sharedSkippedFamiliesNote = "This run did not judge some analyzer families, named in skipped_families of findings.json. " +
		"Their records keep the status they have without judgment, and the counts include them with that status."
)

// packetSharedRef names one place the packet's own use is listed at.
type packetSharedRef struct {
	ID              string  `json:"id"`
	Role            string  `json:"role"`
	InputSourceHere *string `json:"input_source_here"`
}

// packetSharedPlace is a saved place with each listed use's work and finding
// ID, so callers outside the selection are visible. It appears once per
// response.
type packetSharedPlace struct {
	ID              string              `json:"id"`
	Role            string              `json:"role"`
	EvidenceKind    string              `json:"evidence_kind"`
	Location        *location           `json:"location"`
	Title           string              `json:"title"`
	Counts          savedSharedCounts   `json:"counts"`
	Entries         []packetSharedEntry `json:"entries"`
	SiblingsWithout []string            `json:"siblings_without"`
}

type packetSharedEntry struct {
	EntryID         string            `json:"entry_id"`
	Statuses        []string          `json:"statuses"`
	InputSourceHere *string           `json:"input_source_here"`
	Uses            []packetSharedUse `json:"uses"`
}

type packetSharedUse struct {
	UseID     string `json:"use_id"`
	WorkID    string `json:"work_id"`
	FindingID string `json:"finding_id"`
	Status    string `json:"status"`
	Selected  bool   `json:"selected"`
}

// sharedNotes returns the fixed sentences for a saved list, or for its
// absence: the limits of the rule and the scope of the run. A report with
// registered functions does list middleware, and only packet v2 says what is
// known of it (registrationNotes).
func sharedNotes(r report) []string {
	if r.SharedCode == nil {
		return []string{sharedAbsentNote}
	}
	notes := []string{sharedIntroNote, sharedListedNote}
	if len(r.SharedCode.Registrations) == 0 {
		notes = slices.Insert(notes, 1, sharedMiddlewareNote)
	}
	if q := r.SelectedScope; r.SelectedRoute != "" || q != nil && (q.File != "" || q.Route != "" || q.Kind != "" || q.ID != "") {
		notes = append(notes, sharedEntryScopeNote)
	}
	if len(r.Only) > 0 {
		notes = append(notes, sharedOnlyFamiliesNote)
	}
	if len(r.Skipped) > 0 {
		notes = append(notes, sharedSkippedFamiliesNote)
	}
	return notes
}

// addSharedPlaces sets the response's places and each packet's references.
// The places are the saved places that a selected item's use is listed at,
// in saved order. Without a saved list both stay null.
func addSharedPlaces(result *packetResponse, c capture, b *budget) error {
	saved := c.report.SharedCode
	result.SharedCodeNotes = sharedNotes(c.report)
	result.SharedCodeRecorded = saved != nil
	if saved == nil {
		return nil
	}
	selected := make(map[string]bool, len(result.Packets))
	refs := make(map[string][]packetSharedRef, len(result.Packets))
	for _, p := range result.Packets {
		selected[p.WorkID] = true
		refs[p.UseID] = []packetSharedRef{}
	}
	byFinding := make(map[string]Item, len(c.items))
	for _, item := range c.items {
		byFinding[item.FindingID] = item
	}
	result.SharedPlaces = []packetSharedPlace{}
	for _, p := range saved.Places {
		member, uses := false, 0
		view := packetSharedPlace{ID: p.ID, Role: p.Role, EvidenceKind: p.EvidenceKind, Location: spanLocation(p.Location, p.SHA256),
			Title: p.Title, Counts: p.Counts, Entries: make([]packetSharedEntry, 0, len(p.Entries)), SiblingsWithout: p.SiblingsWithout}
		for _, e := range p.Entries {
			entry := packetSharedEntry{EntryID: e.EntryID, Statuses: e.Statuses, InputSourceHere: e.InputSourceHere,
				Uses: make([]packetSharedUse, 0, len(e.UseIDs))}
			uses += len(e.UseIDs)
			for _, id := range e.UseIDs {
				item, ok := byFinding[c.index.byUse[id].ID]
				if !ok || item.UseID != id {
					return errors.New("invalid_schema: shared place use has no work item")
				}
				entry.Uses = append(entry.Uses, packetSharedUse{UseID: id, WorkID: item.WorkID, FindingID: item.FindingID,
					Status: item.Status, Selected: selected[item.WorkID]})
				if own, ok := refs[id]; ok {
					refs[id] = append(own, packetSharedRef{ID: p.ID, Role: p.Role, InputSourceHere: e.InputSourceHere})
					member = true
				}
			}
			view.Entries = append(view.Entries, entry)
		}
		if !member {
			continue
		}
		if err := b.add(1 + len(view.Entries) + uses + len(view.SiblingsWithout)); err != nil {
			return err
		}
		result.SharedPlaces = append(result.SharedPlaces, view)
	}
	for n := range result.Packets {
		result.Packets[n].SharedPlaces = slices.Clip(refs[result.Packets[n].UseID])
	}
	return nil
}
