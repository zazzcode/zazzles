package codescan

import (
	"errors"
	"io"
	"reflect"
	"slices"
)

const locationSchema = "zazzles.agent.scan-location/v1"

type locationRequest struct {
	Schema string  `json:"schema"`
	Before Request `json:"before"`
	After  Request `json:"after"`
}

type entryLocation struct {
	Current  *string  `json:"current_entry_id"`
	Original string   `json:"entry_id"`
	WorkIDs  []string `json:"work_ids"`
}

// RunLocation points from original work to saved entries without comparing claims.
func RunLocation(path string, out io.Writer) (int, error) {
	b := new(budget)
	req, err := readLocationRequest(path, b)
	if err != nil {
		return 1, err
	}
	before, after, holds, err := loadBoundPair(req.Before, req.After, b)
	if err != nil {
		return 1, err
	}
	if len(holds) == 0 {
		holds, err = lineageHolds(before, after, b)
		if err != nil {
			return 1, err
		}
	}
	var rows []entryLocation
	if len(holds) == 0 {
		rows, holds, err = locateEntries(before, after, b)
		if err != nil {
			return 1, err
		}
	}
	raw, err := encodeLocations(before.pin, after.pin, rows, orderedCoverageHolds(holds), maxResponse)
	if err != nil {
		return 1, err
	}
	if n, err := out.Write(raw); err != nil || n != len(raw) {
		return 1, errors.New("cannot write navigation response")
	}
	if len(holds) > 0 {
		return 2, nil
	}
	return 0, nil
}

func readLocationRequest(path string, b *budget) (locationRequest, error) {
	var req locationRequest
	raw, err := readEvidenceRequest(path)
	if err != nil {
		return req, err
	}
	if err := strictJSON(raw, &req, b); err != nil {
		return req, err
	}
	if err := checkExactKeys(raw, reflect.TypeFor[locationRequest](), true); err != nil {
		return req, err
	}
	if req.Schema != locationSchema {
		return req, errors.New("invalid_schema: invalid navigation version")
	}
	for _, side := range []Request{req.Before, req.After} {
		if side.CarryForward != nil {
			return req, errors.New("invalid_schema: navigate each retained origin separately")
		}
		if err := validateComparisonBinding(side); err != nil {
			return req, err
		}
	}
	return req, nil
}

// Only a single concrete registration can supply a hint. Keep duplicate
// entries in both inventories even if one has no corresponding finding.
type locationKey struct {
	framework, method, path, file string
}

func registrationKey(e entry) (locationKey, bool) {
	file := e.Location.Span.File
	if e.Kind != "http" || e.HTTP == nil || !safePath(file) || !safeLabel(e.HTTP.Framework, 128) || !descriptorRoute(e.HTTP.Path) {
		return locationKey{}, false
	}
	h := e.HTTP
	if h.Method == "" {
		if h.Framework != "php" || h.SourcePath != file || h.Path != "/"+file {
			return locationKey{}, false
		}
	} else if !methodToken.MatchString(h.Method) {
		return locationKey{}, false
	}
	return locationKey{h.Framework, h.Method, h.Path, file}, true
}

type registrationIndex struct {
	byKey  map[locationKey]string
	byID   map[string]locationKey
	single map[string]bool
}

func indexLocations(r report) registrationIndex {
	ix := registrationIndex{map[locationKey]string{}, map[string]locationKey{}, map[string]bool{}}
	for _, e := range r.Entries {
		key, ok := registrationKey(e)
		if !ok {
			continue
		}
		ix.byID[e.ID] = key
		if _, exists := ix.byKey[key]; exists {
			ix.byKey[key] = ""
		} else {
			ix.byKey[key] = e.ID
		}
	}
	for _, reg := range r.Registrations {
		key, ok := ix.byID[reg.EntryID]
		if !ok {
			continue
		}
		if _, exists := ix.single[reg.EntryID]; exists {
			ix.byKey[key] = ""
		}
		ix.single[reg.EntryID] = reg.Origin.Span.File == key.file
		// A conflicting origin can shadow an otherwise unique registration
		// in either file. Never use it as an extra destination.
		if !ix.single[reg.EntryID] {
			origin := key
			origin.file = reg.Origin.Span.File
			if _, exists := ix.byKey[origin]; exists {
				ix.byKey[origin] = ""
			}
		}
	}
	return ix
}

func locateEntry(id string, left, right registrationIndex) (*string, string) {
	key, supported := left.byID[id]
	if !supported {
		return nil, "entry_unsupported"
	}
	dest, found := right.byKey[key]
	switch {
	case left.byKey[key] == "" || found && dest == "":
		return nil, "entry_ambiguous"
	case !found:
		return nil, "entry_missing"
	case !left.single[id] || !right.single[dest]:
		return nil, "registration_unproved"
	}
	return nonempty(dest), ""
}

func fullLocationInventory(m *manifest) bool {
	s := m.Scope
	requested := AppliedScope{ScopePolicy: s.Requested}
	if !fullCoverageSelection(s.Applied) || !fullCoverageSelection(requested) ||
		s.Requested.DiscoverRoutes || s.Applied.DiscoverRoutes || m.Judgment == nil || m.Judgment.Discovery.Enabled {
		return false
	}
	for _, limit := range m.Limits {
		if !oneOf(limit, "build_revision_unknown", "scanner_version_unknown", "source_probe_truncated") {
			return false
		}
	}
	for _, x := range s.Applied.Exclusions {
		if x.Stage == "walk" && str(x.Path) == ".git" && x.Reason == "skipped_directory" {
			continue
		}
		if x.Stage != "source_store_probe" || x.Reason != "store_package_already_found" {
			return false
		}
	}
	return true
}

func locationHolds(before, after boundCapture) []Hold {
	var holds []Hold
	if str(before.pin.RunID) == str(after.pin.RunID) {
		holds = append(holds, Hold{"lineage", "execution_reused"})
	}
	if str(before.pin.ObjectiveSHA256) != str(after.pin.ObjectiveSHA256) {
		holds = append(holds, Hold{"lineage", "objective_changed"})
	}
	if !fullLocationInventory(before.manifest) {
		holds = append(holds, Hold{"before", "inventory_incomplete"})
	}
	if !fullLocationInventory(after.manifest) {
		holds = append(holds, Hold{"after", "inventory_incomplete"})
	}
	if !sameCoverageProducer(before.manifest.Producer, after.manifest.Producer) {
		holds = append(holds, Hold{"scanner", "scanner_changed"})
	}
	if !slices.Equal(before.manifest.Scope.Applied.Runners, after.manifest.Scope.Applied.Runners) {
		holds = append(holds, Hold{"runners", "runner_scope_changed"})
	}
	if len(before.report.Entries) == 0 {
		holds = append(holds, Hold{"before", "inventory_empty"})
	}
	return holds
}

func locateEntries(before, after boundCapture, b *budget) ([]entryLocation, []Hold, error) {
	entries := len(before.report.Entries) + len(after.report.Entries)
	registrations := len(before.report.Registrations) + len(after.report.Registrations)
	if err := b.add(entries + registrations + len(before.items)); err != nil {
		return nil, nil, err
	}
	holds := locationHolds(before, after)
	usable := len(holds) == 0
	var left, right registrationIndex
	if usable {
		left = indexLocations(before.report)
		right = indexLocations(after.report)
	}
	work := map[string][]string{}
	for _, item := range before.items {
		work[item.EntryID] = append(work[item.EntryID], item.WorkID)
	}
	rows := make([]entryLocation, 0, len(before.report.Entries))
	for _, id := range before.manifest.Scope.Applied.SelectedEntries {
		row := entryLocation{Original: id, WorkIDs: work[id]}
		slices.Sort(row.WorkIDs)
		if usable {
			current, reason := locateEntry(id, left, right)
			row.Current = current
			if reason != "" {
				holds = append(holds, Hold{id, reason})
			}
		}
		rows = append(rows, row)
	}
	return rows, holds, nil
}

// A nil inventory denotes a diagnostic. An empty bound inventory stays visible.
func encodeLocations(before, after Pins, rows []entryLocation, holds []Hold, limit int) ([]byte, error) {
	b := &responseBuffer{limit: limit}
	b.add("{")
	if rows != nil {
		b.add(`"after":`)
		b.value(after)
		b.add(`,"before":`)
		b.value(before)
		b.add(`,"entries":`)
		comparisonArray(b, rows, func(b *responseBuffer, r entryLocation) {
			b.add(`{"current_entry_id":`)
			b.value(r.Current)
			b.add(`,"entry_id":`)
			b.value(r.Original)
			b.add(`,"work_ids":`)
			responseRows(b, r.WorkIDs)
			b.add("}")
		})
		b.add(",")
	}
	b.add(`"holds":`)
	responseRows(b, holds)
	b.add(`,"kind":"navigation","schema":`)
	b.value(locationSchema)
	b.add("}\n")
	if b.err != nil {
		return nil, errors.New("size_limit: navigation response exceeds limit")
	}
	return b.body.Bytes(), nil
}
