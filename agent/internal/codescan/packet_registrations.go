package codescan

// This file writes the registered functions of a report into a packet v2 (step 07,
// .zazz/specifications/report-shared-code-middleware/07-middleware-report.md, section 4, "The
// packet shape"): the saved lines that name a function for a selected or requested entry,
// or that register the function around a selected item, with their objects. They are facts
// about lines, in the meaning of the report's page. No line gives an entry to a card or a
// repair item, and none says that a function runs or protects.

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
)

const (
	maxRegistrationRows    = 1024
	maxRegistrationRecords = 256
)

// The sentences on registered functions of a packet v2 whose report has some: with a line in
// the packet, and without one. To see the function run proves too little: a weak line inside
// it often stands behind a condition on the path, the method or a header. The evidence of an
// item names conditions, and in PHP it can lack an early return.
var registrationRowNotes = []string{
	"Registered functions, such as middleware, are facts about lines. An entry on a line means that the line names the function for it, not that the function runs for it, " +
		"and a line can also remove a function. Which routes a function runs for is not established, with one exception: a line's placement holds for " +
		"exactly the entries of that line when its source is reader, its reach is these_entries, its runs is not cannot_tell, and the line's limits do not hold object_unresolved. " +
		"An answer of a model gives no route, and no route is named as affected. " +
		"No line says that a function protects something, and an entry without a line proves nothing.",
	"To test a repair inside a registered function, find a request that runs the weak line, not only the function: read the conditions before that line in the code " +
		"(the item's evidence names those that the scan recorded and can lack one), then the registration line and the framework's own code. " +
		"Where the application can run, send the same request before and after the repair and compare the effect.",
	"One such request proves the repair for that request only: the other conditions, registration lines and callers still need their check. " +
		"Finding no such request does not show that the code is unreachable.",
}

const registrationNoneNote = "No line that names a function, such as middleware, is listed here. That proves nothing about an entry: functions handed to its object are only " +
	"counted, in objects, and the scan can miss lines."

// registeredIn is the ID of a registered definition or null; empty, it is left out.
type registeredIn = json.RawMessage

// packetRegistration is one saved row with its IDs, its definition always with its file.
// Its entries are the saved ones with a handler, cut as every list of entries.
type packetRegistration struct {
	ID           string          `json:"id"`
	SiteKind     string          `json:"site_kind"`
	Site         string          `json:"site"`
	Name         *string         `json:"name"`
	ResultHanded bool            `json:"result_handed"`
	Definition   string          `json:"definition"`
	DefinitionID string          `json:"definition_id"`
	ObjectID     *string         `json:"object_id"`
	ObjectTie    string          `json:"object_tie"`
	Placement    *savedPlacement `json:"placement"`
	Limits       []string        `json:"limits"`
	LinesLeftOut int             `json:"lines_left_out"`
	packetLineEntries
}

// packetLineEntries are the entries of a line or an object: the selected ones and up to 128
// others.
type packetLineEntries struct {
	EntryIDs       []string `json:"entry_ids"`
	EntriesTotal   int      `json:"entries_total"`
	EntriesOmitted int      `json:"entries_omitted"`
}

type packetObject struct {
	ID        string  `json:"id"`
	Label     *string `json:"label"`
	Path      string  `json:"path"`
	StartLine int     `json:"start_line"`
	packetLineEntries
	EntriesLeftOut          int             `json:"entries_left_out"`
	EntriesOutsideSelection int             `json:"entries_outside_selection"`
	HandedTo                []savedHandedTo `json:"handed_to"`
	FunctionsTotal          int             `json:"functions_total"`
	UnresolvedValues        int             `json:"unresolved_values"`
}

// packetRegistered is one registered definition, with its counts over the whole report.
type packetRegistered struct {
	ID                 string         `json:"id"`
	Name               *string        `json:"name"`
	Path               string         `json:"path"`
	StartLine          int            `json:"start_line"`
	EndLine            int            `json:"end_line"`
	RegistrationIDs    []string       `json:"registration_ids"`
	RegistrationsTotal int            `json:"registrations_total"`
	EntriesOwnLines    int            `json:"entries_own_lines"`
	EntriesOnObject    int            `json:"entries_on_object"`
	Kinds              map[string]int `json:"kinds"`
	Outcomes           map[string]int `json:"outcomes"`
	WorkIDs            []string       `json:"work_ids"`
	RecordsTotal       int            `json:"records_total"`
	RecordsOmitted     int            `json:"records_omitted"`
}

// takeRegistrations selects the records inside the functions that the named lines name. A
// function without a record selects nothing and is context.
func (s *packetSelection) takeRegistrations(c capture, ids []string) error {
	reg := c.index.cards.registered
	if reg == nil || len(reg.rows) == 0 {
		return errors.New("invalid_schema: registration_ids: this report records no registered functions")
	}
	at := make(map[string]int, len(reg.rows))
	for n, row := range reg.rows {
		at[row.id] = n
	}
	inside := map[string]bool{}
	for n, id := range ids {
		row, ok := at[id]
		if !ok {
			return fmt.Errorf("invalid_schema: registration_ids: unknown registration at index %d", n)
		}
		s.lines = append(s.lines, row)
		for _, use := range reg.definitions[reg.rows[row].def].records {
			inside[use] = true
		}
	}
	for record, item := range c.items {
		if inside[item.UseID] {
			s.records = append(s.records, record)
		}
	}
	return nil
}

// registrationNotes are the sentences that a packet v2 adds, none for a report without
// registered functions.
func registrationNotes(rows []packetRegistration) []string {
	switch {
	case rows == nil:
		return nil
	case len(rows) == 0:
		return []string{registrationNoneNote}
	}
	return registrationRowNotes
}

// cardDefinitions are the registered definitions that hold a problem of a card, each the
// smallest around its record, by file and line: those that the page names on the card (ofCard
// in scan/internal/report/registrations.go). The function of the card can stand in none.
func (p *packetContext) cardDefinitions(id string) []int {
	var out []int
	for _, n := range p.homes.repairItemOf(repairCard, id).records {
		if d, ok := p.c.index.cards.registered.in[p.c.items[n].UseID]; ok && !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	slices.Sort(out)
	return out
}

// lineEntries cuts a list of entries: the selected ones and up to 128 others, while the
// response has room. An ID here brings no row of entries. The list has its own number of what
// it leaves out and does not make the context incomplete: it is no list of callers.
func (p *packetContext) lineEntries(ids []string, room *int) packetLineEntries {
	out := packetLineEntries{EntryIDs: []string{}, EntriesTotal: len(ids)}
	others := 0
	for _, id := range slices.Sorted(slices.Values(ids)) {
		if !p.ownEntries[id] {
			if others == maxRosterEntries || *room == 0 {
				continue
			}
			others++
			*room--
		}
		out.EntryIDs = append(out.EntryIDs, id)
	}
	out.EntriesOmitted = len(ids) - len(out.EntryIDs)
	p.named += len(out.EntryIDs)
	return out
}

// fillRegistrations lists the requested rows, the rows whose entries hold a selected or
// requested entry and every row of the definitions that a requested row names or that stand
// around the selected items and the listed cards, then the
// objects of these rows and entries, and the definitions.
func (p *packetContext) fillRegistrations(items []packetItemV2) {
	reg, t := p.c.index.cards.registered, &p.tables
	if reg == nil || len(reg.definitions) == 0 {
		return
	}
	t.Registrations, t.Objects, t.RegistrationContext = []packetRegistration{}, []packetObject{}, []packetRegistered{}
	taken, left := map[int]bool{}, map[int]bool{}
	take := func(row int) {
		if taken[row] || len(taken) < maxRegistrationRows {
			taken[row] = true
		} else {
			left[row] = true
		}
	}
	for _, row := range p.lines { // before any other row, so that no limit cuts one
		take(row)
	}
	byEntry := map[string][]int{}
	for n, row := range reg.rows {
		for _, id := range row.entries {
			if p.ownEntries[id] {
				byEntry[id] = append(byEntry[id], n)
				take(n)
			}
		}
	}
	defs := map[int]bool{}
	// in lists the definitions with every line of them and gives the ID of the first.
	in := func(list ...int) registeredIn {
		if len(list) == 0 {
			return registeredIn("null")
		}
		for _, d := range list {
			if defs[d] {
				continue
			}
			defs[d] = true
			for _, row := range reg.definitions[d].rows {
				take(row)
			}
		}
		raw, _ := json.Marshal(reg.definitions[list[0]].id)
		return raw
	}
	for _, row := range p.lines {
		in(reg.rows[row].def)
	}
	for n := range items {
		if d, ok := reg.in[items[n].UseID]; ok {
			items[n].RegisteredIn = in(d)
		} else {
			items[n].RegisteredIn = in()
		}
	}
	for n := range t.Cards {
		t.Cards[n].RegisteredIn = in(p.cardDefinitions(t.Cards[n].ID)...)
	}
	omitted := p.omit(len(left))
	t.RegistrationsOmitted = &omitted

	idsOf := func(rows []int) []string {
		out := []string{}
		for _, n := range rows {
			if taken[n] {
				out = append(out, reg.rows[n].id)
			}
		}
		slices.Sort(out)
		return out
	}
	for n := range t.Entries {
		if e := &t.Entries[n]; p.ownEntries[e.ID] {
			e.RegistrationIDs = idsOf(byEntry[e.ID])
		}
	}
	room := maxContextRelations
	objects := map[string]bool{}
	for _, n := range slices.Sorted(maps.Keys(taken)) {
		row := reg.rows[n]
		defs[row.def] = true
		s := row.saved
		if s.ObjectID != nil {
			objects[*s.ObjectID] = true
		}
		if s.Placement != nil && s.Placement.Group != nil && s.Placement.Group.ObjectID != nil {
			objects[*s.Placement.Group.ObjectID] = true
		}
		t.Registrations = append(t.Registrations, packetRegistration{ID: row.id, SiteKind: s.SiteKind, Site: s.Site, Name: s.Name, ResultHanded: s.ResultHanded,
			Definition: row.definition, DefinitionID: reg.definitions[row.def].id, ObjectID: s.ObjectID, ObjectTie: s.ObjectTie, Placement: s.Placement,
			Limits: s.Limits, LinesLeftOut: s.LinesLeftOut, packetLineEntries: p.lineEntries(row.entries, &room)})
	}
	p.fillObjects(objects, &room)
	for _, d := range slices.Sorted(maps.Keys(defs)) {
		p.fillRegistered(&reg.definitions[d], idsOf(reg.definitions[d].rows))
	}
}

// fillObjects lists the given objects, those that a selected or requested entry stands on
// and those that these are handed to, in ID order.
func (p *packetContext) fillObjects(wanted map[string]bool, room *int) {
	saved := p.c.report.SharedCode.Objects
	at := make(map[string]int, len(saved))
	entries := make([][]string, len(saved))
	for n, o := range saved {
		at[o.ID] = n
		for _, id := range o.EntryIDs {
			if p.c.index.entries[id].Kind == "function" {
				continue
			}
			entries[n] = append(entries[n], id)
			if p.ownEntries[id] {
				wanted[o.ID] = true
			}
		}
	}
	for queue := slices.Sorted(maps.Keys(wanted)); len(queue) > 0; queue = queue[1:] {
		for _, h := range saved[at[queue[0]]].HandedTo {
			if !wanted[h.ObjectID] {
				wanted[h.ObjectID] = true
				queue = append(queue, h.ObjectID)
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(wanted)) {
		o := &saved[at[id]]
		binding, _ := savedLocation(o.Binding)
		p.tables.Objects = append(p.tables.Objects, packetObject{ID: o.ID, Label: o.Label, Path: binding.File, StartLine: binding.StartLine,
			packetLineEntries: p.lineEntries(entries[at[id]], room), EntriesLeftOut: o.EntriesLeftOut, EntriesOutsideSelection: o.EntriesOutsideSelection,
			HandedTo: o.HandedTo, FunctionsTotal: p.c.index.cards.registered.functions[o.ID], UnresolvedValues: o.UnresolvedValues})
	}
}

// fillRegistered adds the row of one definition with the listed IDs of its rows. Its work
// IDs name the records inside it: they select nothing here.
func (p *packetContext) fillRegistered(d *registeredDefinition, rows []string) {
	work := make([]string, 0, len(d.records))
	for _, use := range d.records {
		work = append(work, p.c.items[p.byUse[use]].WorkID)
	}
	slices.Sort(work)
	total := len(work)
	work = work[:min(total, maxRegistrationRecords)]
	p.named += len(work)
	p.tables.RegistrationContext = append(p.tables.RegistrationContext, packetRegistered{ID: d.id, Name: d.name, Path: d.at.File, StartLine: d.at.StartLine, EndLine: d.at.EndLine,
		RegistrationIDs: rows, RegistrationsTotal: len(d.rows), EntriesOwnLines: len(d.own), EntriesOnObject: len(d.onObject), Kinds: d.kinds,
		Outcomes: d.outcomes, WorkIDs: work, RecordsTotal: total, RecordsOmitted: p.omit(total - len(work))})
}
