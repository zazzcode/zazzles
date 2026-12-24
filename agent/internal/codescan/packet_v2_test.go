package codescan

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// packetContextOf builds the context of a saved capture for selected records.
func packetContextOf(t *testing.T, findings []byte, selected ...int) *packetContext {
	t.Helper()
	c, prose := loadTestCapture(t, findings)
	return newPacketContext(newPacketIndex(c, nil, nil), mustHomeIndex(t, c, prose), nil, packetSelection{records: selected})
}

// TestPacketContextLimits holds the limits of context: a selected record and
// its entry cost nothing, a roster and the response each stop at their limit
// and a record in a second roster adds no second entry.
func TestPacketContextLimits(t *testing.T) {
	findings := readTestFile(t, cardCaptureRoot, cardRule, "cards", "findings.json")
	other := func(p *packetContext) int {
		return slices.IndexFunc(p.c.items, func(item Item) bool { return !p.ownEntries[item.EntryID] })
	}
	p := packetContextOf(t, findings, 0)
	n := other(p)
	first, second := &roster{}, &roster{}
	if !p.take(first, 0) || p.relations != 0 || p.extra != 0 {
		t.Error("a selected record costs context")
	}
	if !p.take(first, n) || !p.take(second, n) || p.relations != 2 || p.extra == 0 || len(first.entries) != 1 {
		t.Errorf("a record in two rosters costs %d relations and %d entries", p.relations, p.extra)
	}
	extra := p.extra
	if p.take(&roster{}, n); p.extra != extra {
		t.Error("an entry of the response is counted again")
	}
	for name, fill := range map[string]func(p *packetContext, r *roster){
		"records of a roster":     func(_ *packetContext, r *roster) { r.members = maxRosterMembers },
		"entries of a roster":     func(_ *packetContext, r *roster) { r.entries = fullEntries(maxRosterEntries) },
		"records of the response": func(p *packetContext, _ *roster) { p.relations = maxContextRelations },
		"entries of the response": func(p *packetContext, _ *roster) { p.extra = maxContextEntries },
	} {
		p, r := packetContextOf(t, findings, 0), &roster{}
		fill(p, r)
		if p.take(r, n) || p.records[n] {
			t.Errorf("%s: a record past the limit is kept", name)
		}
		if !p.take(r, 0) {
			t.Errorf("%s: the selected record is cut", name)
		}
	}
	if p := packetContextOf(t, findings, 0); true {
		p.extra = maxContextEntries
		if p.takeEntry(&roster{}, p.c.items[n].EntryID) {
			t.Error("an entry past the limit is kept")
		}
		if p.omit(0); !p.complete {
			t.Error("a list that leaves out nothing makes the context incomplete")
		}
		if p.omit(1) != 1 || p.complete {
			t.Error("a cut list leaves the context complete")
		}
	}
}

// TestPacketCutLists holds context_complete to each list alone: one function
// fills one list at an exhausted limit while no other list is cut.
func TestPacketCutLists(t *testing.T) {
	findings := readTestFile(t, cardCaptureRoot, cardRule, "cards", "findings.json")
	// with is a context whose limits are used up.
	with := func(t *testing.T, selected ...int) *packetContext {
		p := packetContextOf(t, findings, selected...)
		p.relations, p.extra = maxContextRelations, maxContextEntries
		return p
	}
	all := with(t)
	// fill is the whole response for one record that no list is cut for.
	fill := func(t *testing.T, change func(p *packetContext, record, other int, v *packet)) (packetItemV2, bool) {
		for n := range all.c.items {
			p := with(t, n)
			result := packetResponseV2{Packets: []packet{p.facts(p.c.items[n], packetProse{})}}
			if err := p.fill(&result, new(budget)); err != nil {
				t.Fatal(err)
			}
			if !result.ContextComplete {
				continue
			}
			p = with(t, n)
			change(p, n, (n+1)%len(p.c.items), &result.Packets[0])
			if err := p.fill(&result, new(budget)); err != nil {
				t.Fatal(err)
			}
			return result.Items[0], result.ContextComplete
		}
		t.Fatal("every record of the capture has context")
		return packetItemV2{}, false
	}
	// alone is the first record of the capture in no group: the order of the records
	// follows the digests of the capture, so the first record may be a member.
	alone := slices.IndexFunc(all.c.items, func(item Item) bool {
		return item.GroupedInto == nil && len(all.c.index.findings[item.FindingID].GroupedUseIDs) == 0
	})
	if alone < 0 {
		t.Fatal("every record of the capture is in a group")
	}
	other := (alone + 1) % len(all.c.items)
	// group lists a group of one member beside a representative; the record alone is
	// selected.
	group := func(t *testing.T, representative, member int) (packetRosterV2, bool) {
		p := with(t, alone)
		id := p.c.items[representative].FindingID
		f := p.c.index.findings[id]
		f.GroupedUseIDs = []string{p.c.items[member].UseID}
		p.c.index.findings[id] = f
		if representative != alone {
			p.c.items[alone].GroupedInto = &id
		}
		p.fillGroups(make([]packetItemV2, 1))
		return p.tables.Groups[0], p.complete
	}
	reached := func(r packetReach) (int, bool) {
		return r.EntriesOmitted, r.EntriesTotal != nil && len(r.EntryIDs)+r.EntriesOmitted == *r.EntriesTotal
	}
	for name, cut := range map[string]func(t *testing.T) (omitted int, complete bool){
		"evidence of an item": func(t *testing.T) (int, bool) {
			item, complete := fill(t, func(_ *packetContext, _, _ int, v *packet) { v.EvidenceOmitted = 1 })
			return item.EvidenceOmitted, complete
		},
		"linked records": func(t *testing.T) (int, bool) {
			item, complete := fill(t, func(p *packetContext, n, other int, _ *packet) {
				p.c.items[n].LinkedFindingIDs = []string{p.c.items[other].FindingID}
			})
			return item.LinkedOmitted, complete
		},
		"representative of a group": func(t *testing.T) (int, bool) {
			row, complete := group(t, other, alone)
			if row.MembersOmitted != 0 || row.Representative != nil {
				t.Errorf("the group is %+v", row)
			}
			return 1, complete
		},
		"members of a group": func(t *testing.T) (int, bool) {
			row, complete := group(t, alone, other)
			if row.Representative == nil {
				t.Error("a selected representative is cut")
			}
			return row.MembersOmitted, complete
		},
		"records of a place": func(t *testing.T) (int, bool) {
			p := with(t)
			p.place(&roster{}, &p.c.report.SharedCode.Places[0])
			return p.tables.Places[0].MembersOmitted, p.complete
		},
		"entries of a card": func(t *testing.T) (int, bool) {
			p := with(t)
			row := p.reach(p.homes.repairItemOf(repairCard, p.c.report.SharedCode.Cards[0].ID), []string{})
			omitted, adds := reached(row)
			if !adds {
				t.Errorf("the reach of a card is %+v", row)
			}
			return omitted, p.complete
		},
		"entries of a setting group and its application": func(t *testing.T) (int, bool) {
			settings := readTestFile(t, settingCaptureRoot, "capture-php.json")
			p := packetContextOf(t, settings)
			n := slices.IndexFunc(p.homes.records, func(r homeRecord) bool {
				return r.home.item == repairSetting && r.setting.Kind == scanmeaning.SettingApplication && len(p.homes.repairItemOf(repairSetting, r.home.id).entries) > 1
			})
			if n < 0 {
				t.Fatal("the capture has no setting of an application with several entries")
			}
			p = packetContextOf(t, settings, n)
			p.relations, p.extra = maxContextRelations, maxContextEntries
			p.fillSettings()
			group, application := p.tables.SettingGroups[0].packetReach, p.tables.Applications[0].packetReach
			omitted, adds := reached(group)
			if other, also := reached(application); !adds || !also || other != omitted {
				t.Errorf("the group is %+v, the application %+v", group, application)
			}
			return omitted, p.complete
		},
	} {
		t.Run(name, func(t *testing.T) {
			if omitted, complete := cut(t); omitted == 0 || complete {
				t.Errorf("%d rows left out, complete %v", omitted, complete)
			}
		})
	}
}

func fullEntries(n int) map[string]bool {
	out := map[string]bool{}
	for k := range n {
		out[strings.Repeat("e", k+1)] = true
	}
	return out
}

// TestPacketV2Overflow holds the one error of a response that does not fit
// and that no part of it is written.
func TestPacketV2Overflow(t *testing.T) {
	var result packetResponseV2
	if _, err := encodePacketV2(result, 64); err == nil || err.Error() != "size_limit: packet response exceeds limit" {
		t.Errorf("a response past its limit gives %v", err)
	}
	p := packetContextOf(t, readTestFile(t, cardCaptureRoot, cardRule, "cards", "findings.json"), 0)
	result.Packets = []packet{p.facts(p.c.items[0], packetProse{})}
	if err := p.fill(&result, &budget{references: maxReferences}); err == nil {
		t.Error("the tables of a response are not counted as references")
	}
	dir := t.TempDir()
	request := filepath.Join(dir, "request.json")
	if err := os.WriteFile(request, []byte(`{"schema":"zazzles.agent.scan-packet/v2","capture":{},"work_ids":["b","a"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if code, err := RunPacket(request, &out); code != 1 || err == nil || out.Len() != 0 {
		t.Errorf("a wrong request gives exit %d, %v and %d bytes", code, err, out.Len())
	}
}

// TestPacketCursor holds a cursor to its version, report, selection and
// exact text.
func TestPacketCursor(t *testing.T) {
	cursor := encodeCursor("c1", "report", "selection", "sc-1")
	var last string
	if !decodeCursor(cursor, "c1", "report", "selection", &last) || last != "sc-1" {
		t.Fatalf("a cursor does not read back: %q", last)
	}
	for name, tc := range map[string][4]string{
		"version":   {cursor, "i1", "report", "selection"},
		"report":    {cursor, "c1", "other", "selection"},
		"selection": {cursor, "c1", "report", "other"},
		"padding":   {cursor + "=", "c1", "report", "selection"},
		"no base64": {"%", "c1", "report", "selection"},
		"no list":   {"e30", "c1", "report", "selection"},
		"empty":     {"", "c1", "report", "selection"},
	} {
		if decodeCursor(tc[0], tc[1], tc[2], tc[3], &last) {
			t.Errorf("a cursor with another %s is taken", name)
		}
	}
}

// TestPacketPage holds the pages of a selection: 256 records are one page without a cursor, a
// cursor at the last record names no page, and a cursor holds for its own selector only, also
// when the IDs are the same.
func TestPacketPage(t *testing.T) {
	c := capture{findingsDigest: "report"}
	for n := range 257 {
		c.items = append(c.items, Item{WorkID: fmt.Sprintf("work-%03d", n)})
	}
	ids := []string{"line"}
	page := func(records int, key string, cursor *string) (packetSelection, error) {
		s := packetSelection{}
		for n := range records {
			s.records = append(s.records, n)
		}
		return s.page(c, key, ids, cursor)
	}
	if one, err := page(256, "protection_ids", nil); err != nil || len(one.records) != 256 || one.cursor != nil {
		t.Errorf("256 records give a page of %d with the cursor %v, %v", len(one.records), one.cursor, err)
	}
	first, err := page(257, "protection_ids", nil)
	if err != nil || len(first.records) != 256 || first.cursor == nil {
		t.Fatalf("257 records give a page of %d with the cursor %v, %v", len(first.records), first.cursor, err)
	}
	if last, err := page(257, "protection_ids", first.cursor); err != nil || !slices.Equal(last.records, []int{256}) || last.cursor != nil {
		t.Errorf("the second page is %v with the cursor %v, %v", last.records, last.cursor, err)
	}
	if _, err := page(257, "registration_ids", first.cursor); err != errForeignCursor {
		t.Errorf("a cursor of another selector with the same IDs gives %v", err)
	}
	end := encodeCursor("c1", c.findingsDigest, selectionDigest("protection_ids", ids), c.items[256].WorkID)
	if _, err := page(257, "protection_ids", &end); err != errForeignCursor {
		t.Errorf("a cursor at the last record gives %v", err)
	}
}

// TestPacketRegisteredRecords holds the work IDs of a registered definition: at most 256, with
// the number of the others, which makes the context incomplete.
func TestPacketRegisteredRecords(t *testing.T) {
	raw := readTestFile(t, filepath.Join(registrationCaptureRoot, "capture", "blocks", "findings.json"))
	for records, omitted := range map[int]int{256: 0, 259: 3} {
		p := packetContextOf(t, raw)
		p.fillRegistered(&registeredDefinition{records: slices.Repeat([]string{p.c.items[0].UseID}, records)}, nil)
		row := p.tables.RegistrationContext[0]
		if len(row.WorkIDs) != 256 || row.RecordsTotal != records || row.RecordsOmitted != omitted || p.complete != (omitted == 0) {
			t.Errorf("%d records: %d listed, %d omitted of %d, complete %t", records, len(row.WorkIDs), row.RecordsOmitted, row.RecordsTotal, p.complete)
		}
	}
}

// TestPacketBlockFunctions is 07.16 in the packet: a record inside a callback names the
// callback, and the callback's row names the card of the function around it, which the
// response lists once with every problem of the block.
func TestPacketBlockFunctions(t *testing.T) {
	t.Parallel()
	raw := readTestFile(t, filepath.Join(registrationCaptureRoot, "capture", "blocks", "findings.json"))
	c, _ := loadTestCapture(t, raw)
	n := slices.IndexFunc(c.items, func(it Item) bool {
		at := c.index.uses[it.UseID].Sink.Span
		return at.File == "node/server.js" && at.StartLine == 12
	})
	if n < 0 {
		t.Fatal("no record of the callback in audit")
	}
	p := packetContextOf(t, raw, n)
	p.tables.FunctionsRecorded = true
	cards := p.selectedCards()
	p.fillCards(cards)
	p.fillFunctions(cards)
	p.fillCardProblems()
	tables := p.tables
	rows := map[string]packetFunctionV2{}
	for _, f := range tables.Functions {
		rows[f.Name] = f
	}
	callback, audit := rows["function (no name) (node/server.js:11)"], rows["audit"]
	if len(tables.Cards) != 1 || str(tables.Cards[0].FunctionID) != audit.ID || len(tables.Cards[0].Problems) != 2 {
		t.Fatalf("cards %+v, want audit's with two problems", tables.Cards)
	}
	if card := tables.Cards[0].ID; str(callback.CardID) != card || str(audit.CardID) != card || str(c.index.uses[c.items[n].UseID].FunctionID) != callback.ID {
		t.Errorf("function rows %+v, want both on card %s", tables.Functions, card)
	}
}
