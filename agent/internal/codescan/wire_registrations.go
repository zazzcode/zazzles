package codescan

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The registered functions of shared code rule 4 (step 06; design 2.4 and 2.5), read on
// their own: the Agent does not import the scanner, so the rules are written again here.
// A row is a fact about the code. It names no status and changes no work item.

var savedObjectIDPattern = regexp.MustCompile(`^obj:v1:[0-9a-f]{64}$`)

// savedLocationPattern is the one form of a location of rule 4 (design 2.4):
// "<file>:<start line>-<end line>@<start byte>-<end byte>"; the definition of a row in the
// file of its site leaves out "<file>:".
var savedLocationPattern = regexp.MustCompile(`^(?:([^:]+):)?([1-9][0-9]{0,9})-([1-9][0-9]{0,9})@(0|[1-9][0-9]{0,9})-([1-9][0-9]{0,9})$`)

// savedRegistration is one row. Its ID is not saved: validateRegistrations derives it
// (savedRegistrationID) into id, the ID a reader names the row by.
type savedRegistration struct {
	id           string
	SiteKind     string          `json:"site_kind"`
	Site         string          `json:"site"`
	Name         *string         `json:"name"`
	ResultHanded bool            `json:"result_handed"`
	Definition   string          `json:"definition"`
	Runs         *string         `json:"runs"`
	ObjectID     *string         `json:"object_id"`
	ObjectTie    string          `json:"object_tie"`
	EntryIDs     []string        `json:"entry_ids"`
	Placement    *savedPlacement `json:"placement"`
	Limits       []string        `json:"limits"`
	LinesLeftOut int             `json:"lines_left_out"`
}

type savedPlacement struct {
	Source string               `json:"source"`
	Runs   string               `json:"runs"`
	Reach  string               `json:"reach"`
	Group  *savedPlacementGroup `json:"group"`
	Order  *int                 `json:"order"`
}

type savedPlacementGroup struct {
	By       string  `json:"by"`
	ObjectID *string `json:"object_id"`
	Path     *string `json:"path"`
	Kind     string  `json:"kind"`
}

type savedObject struct {
	ID                      string             `json:"id"`
	Label                   *string            `json:"label"`
	Binding                 string             `json:"binding"`
	EntryIDs                []string           `json:"entry_ids"`
	EntriesLeftOut          int                `json:"entries_left_out"`
	EntriesOutsideSelection int                `json:"entries_outside_selection"`
	HandedTo                []savedHandedTo    `json:"handed_to"`
	PackageValues           savedPackageValues `json:"package_values"`
	UnresolvedValues        int                `json:"unresolved_values"`
}

type savedHandedTo struct {
	ObjectID string `json:"object_id"`
	Line     string `json:"line"`
}

type savedPackageValues struct {
	Total int      `json:"total"`
	Lines []string `json:"lines"`
}

// savedFileDigest is the digest of a file of a location of rule 4 that files does not list.
type savedFileDigest struct {
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
}

// registrationNullable are the members of rule 4 that are present and may be null.
var registrationNullable = map[reflect.Type][]string{
	reflect.TypeFor[savedRegistration]():   {"name", "runs", "object_id", "placement"},
	reflect.TypeFor[savedObject]():         {"label"},
	reflect.TypeFor[savedPlacement]():      {"group", "order"},
	reflect.TypeFor[savedPlacementGroup](): {"object_id", "path"},
}

// registrationClosedType reports a type of rule 4: its members are a closed list, every
// one present (design 2.4).
func registrationClosedType(t reflect.Type) bool {
	switch t {
	case reflect.TypeFor[savedRegistration](), reflect.TypeFor[savedPlacement](), reflect.TypeFor[savedPlacementGroup](),
		reflect.TypeFor[savedObject](), reflect.TypeFor[savedHandedTo](), reflect.TypeFor[savedPackageValues](), reflect.TypeFor[savedFileDigest]():
		return true
	}
	return false
}

const (
	savedPackageLines       = 8
	savedLinesPerDefinition = 64
	savedUntiedPerFile      = 64
	savedUntiedPerScan      = 512
)

// savedRegistrationID derives a row's ID from its site, definition, result_handed and
// object (design 2.5). The ID is not saved; a reader that names a row derives it.
func savedRegistrationID(kind string, site span, siteSHA string, definition *span, resultHanded bool, objectID *string) string {
	values := []any{"registration", kind, site.File, siteSHA, site.StartByte, site.EndByte, nil, nil, nil, resultHanded, objectID}
	if definition != nil {
		values[6], values[7], values[8] = definition.File, definition.StartByte, definition.EndByte
	}
	raw, _ := json.Marshal(values)
	sum := sha256.Sum256(raw)
	return "reg:v1:" + hex.EncodeToString(sum[:])
}

func savedObjectID(at span, sha string) string {
	raw, _ := json.Marshal([]any{"object", at.File, sha, at.StartByte, at.EndByte})
	sum := sha256.Sum256(raw)
	return "obj:v1:" + hex.EncodeToString(sum[:])
}

func compareSavedSpan(a, b span) int {
	return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.StartByte, b.StartByte), cmp.Compare(a.EndByte, b.EndByte),
		cmp.Compare(a.StartLine, b.StartLine), cmp.Compare(a.EndLine, b.EndLine))
}

// savedLocation reads the string of a location; the short form gives no file.
func savedLocation(text string) (span, bool) {
	m := savedLocationPattern.FindStringSubmatch(text)
	if m == nil {
		return span{}, false
	}
	var n [4]int
	for k := range n {
		v, err := strconv.Atoi(m[k+2])
		if err != nil {
			return span{}, false
		}
		n[k] = v
	}
	return span{File: m[1], StartLine: n[0], EndLine: n[1], StartByte: n[2], EndByte: n[3]}, true
}

// readRow is a row read with its locations.
type readRow struct {
	site, definition span
}

// compareReadRows is the order of the saved rows, source order: site, site kind,
// definition, result_handed, object.
func compareReadRows(a, b readRow, ga, gb *savedRegistration) int {
	object := func(id *string) string {
		if id == nil {
			return ""
		}
		return *id
	}
	handed := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	return cmp.Or(compareSavedSpan(a.site, b.site), strings.Compare(ga.SiteKind, gb.SiteKind), compareSavedSpan(a.definition, b.definition),
		cmp.Compare(handed(ga.ResultHanded), handed(gb.ResultHanded)), strings.Compare(object(ga.ObjectID), object(gb.ObjectID)))
}

// validateRegistrations checks the rows and objects of rule 4: object IDs unique, sorted
// and derived from their bindings; rows in source order, their IDs derived and unique;
// locations of safe paths, each in a file whose digest files or file_digests gives and
// within the bounds that files gives, and
// file_digests sorted, used and only for files that files does not list; every object and
// entry reference resolved; no object that no row names; closed site kinds, limits, object
// ties and placements; an object tie that reaches an entry of the row's object; the
// budgets kept, a row being untied when it states no entry.
func validateRegistrations(r report, i reportIndex) error {
	s := r.SharedCode
	if s == nil {
		return nil
	}
	if s.Registrations == nil || s.Objects == nil || s.FileDigests == nil {
		return errors.New("invalid_schema: shared code rule 4 needs registrations, objects and file_digests arrays")
	}
	if s.UntiedLeftOut < 0 || s.UntiedWithoutObject < 0 {
		return errors.New("invalid_schema: untied counts are not negative")
	}
	files, bounds := map[string]string{}, map[string]span{}
	for _, e := range r.Files {
		if _, seen := files[e.Span.File]; !seen {
			files[e.Span.File], bounds[e.Span.File] = e.SHA256, e.Span
		}
	}
	other := map[string]string{}
	for n, d := range s.FileDigests {
		if _, listed := files[d.File]; listed || !safePath(d.File) || !utf8.ValidString(d.File) || !isHex(d.SHA256, 64) || n > 0 && s.FileDigests[n-1].File >= d.File {
			return errors.New("invalid_schema: file_digests lists sorted, unique files that files does not list, with their digests")
		}
		other[d.File] = d.SHA256
	}
	usedFile := map[string]bool{}
	// location reads a location and the digest of its file. A location in a file that files
	// lists lies within that file's lines and bytes, as every other saved span
	// (evidenceLedger.checkSpan).
	location := func(text, file string) (span, string, bool) {
		at, ok := savedLocation(text)
		if !ok {
			return span{}, "", false
		}
		if at.File == "" {
			at.File = file
		}
		digest, listed := files[at.File]
		if !listed {
			if digest, listed = other[at.File]; listed {
				usedFile[at.File] = true
			}
		}
		f := bounds[at.File]
		within := (f.EndByte == 0 || at.EndByte <= f.EndByte) && (f.EndLine == 0 || at.EndLine <= f.EndLine)
		return at, digest, listed && within && safePath(at.File) && utf8.ValidString(at.File) && at.EndByte > at.StartByte && at.EndLine >= at.StartLine
	}
	entries := func(ids []string) bool {
		if ids == nil {
			return false
		}
		for n, id := range ids {
			if _, ok := i.entries[id]; !ok || n > 0 && ids[n-1] >= id {
				return false
			}
		}
		return true
	}
	objects := map[string]*savedObject{}
	used := map[string]bool{}
	for n := range s.Objects {
		o := &s.Objects[n]
		if !savedObjectIDPattern.MatchString(o.ID) || n > 0 && s.Objects[n-1].ID >= o.ID {
			return errors.New("invalid_schema: objects need unique, sorted obj:v1 IDs")
		}
		at, digest, ok := location(o.Binding, "")
		switch {
		case !ok:
			return errors.New("invalid_schema: an object binding needs a valid location in a file with a digest, within the file")
		case o.ID != savedObjectID(at, digest):
			return referenceError("an object's ID must derive from its binding and the digest of its file")
		case o.Label != nil && !settingLabel(*o.Label):
			return errors.New("invalid_schema: an object label is one line of 1 to 120 characters, or null")
		case !entries(o.EntryIDs):
			return referenceError("an object names an unknown entry, or entries out of order")
		case o.EntriesLeftOut < 0 || o.EntriesOutsideSelection < 0 || o.UnresolvedValues < 0:
			return errors.New("invalid_schema: object counts are not negative")
		}
		p := o.PackageValues
		if p.Lines == nil || p.Total < len(p.Lines) || len(p.Lines) > savedPackageLines || p.Total > 0 && len(p.Lines) == 0 {
			return errors.New("invalid_schema: package values are a total and at most 8 of their lines")
		}
		var previous span
		for k, l := range p.Lines {
			at, _, ok := location(l, "")
			if !ok || k > 0 && compareSavedSpan(previous, at) >= 0 {
				return errors.New("invalid_schema: package value lines must be valid, unique and sorted")
			}
			previous = at
		}
		objects[o.ID] = o
	}
	for n := range s.Objects {
		o := &s.Objects[n]
		if o.HandedTo == nil {
			return errors.New("invalid_schema: an object needs a handed_to array")
		}
		var previous span
		for k, h := range o.HandedTo {
			if objects[h.ObjectID] == nil || h.ObjectID == o.ID {
				return referenceError("an object is handed to an unknown object")
			}
			at, _, ok := location(h.Line, "")
			if !ok {
				return errors.New("invalid_schema: a handed_to line needs a valid location")
			}
			if k > 0 && cmp.Or(strings.Compare(o.HandedTo[k-1].ObjectID, h.ObjectID), compareSavedSpan(previous, at)) >= 0 {
				return errors.New("invalid_schema: handed_to lines must be unique and sorted")
			}
			previous = at
		}
	}
	perDefinition, perFile, untied, ids := map[span]int{}, map[string]int{}, 0, map[string]bool{}
	var previous readRow
	for n := range s.Registrations {
		g := &s.Registrations[n]
		function := func(id string) bool { return i.entries[id].Kind == "function" }
		site, siteDigest, ok := location(g.Site, "")
		if !ok {
			return errors.New("invalid_schema: a registration site needs a valid location in a file with a digest, within the file")
		}
		definition, _, ok := location(g.Definition, site.File)
		if !ok || strings.HasPrefix(g.Definition, site.File+":") {
			return errors.New("invalid_schema: a registration definition needs a valid location within its file, without the file of its site")
		}
		if g.Runs != nil {
			// The function that runs is written without its file: it is in the definition.
			runs, ok := savedLocation(*g.Runs)
			ok = ok && runs.File == ""
			runs.File = definition.File
			if !ok || runs.EndByte <= runs.StartByte || runs.EndLine < runs.StartLine || !spanHoldsSpan(definition, runs) {
				return errors.New("invalid_schema: a registration's runs is the definition or a function inside it, without a file, or null")
			}
		}
		if err := validateRegistrationRow(g, entries, objects, function); err != nil {
			return err
		}
		row := readRow{site: site, definition: definition}
		g.id = savedRegistrationID(g.SiteKind, site, siteDigest, &definition, g.ResultHanded, g.ObjectID)
		if n > 0 && compareReadRows(previous, row, &s.Registrations[n-1], g) >= 0 {
			return errors.New("invalid_schema: registrations must be unique and in source order")
		}
		// Source order also compares lines, which the ID does not hash: two rows that differ
		// only in a line number are one row by its ID.
		if ids[g.id] {
			return errors.New("invalid_schema: two registrations derive one ID")
		}
		ids[g.id] = true
		previous = row
		if perDefinition[definition]++; perDefinition[definition] > savedLinesPerDefinition {
			return errors.New("invalid_schema: more than 64 lines of one definition")
		}
		if g.ObjectID != nil {
			used[*g.ObjectID] = true
		}
		if p := g.Placement; p != nil && p.Group != nil && p.Group.ObjectID != nil {
			used[*p.Group.ObjectID] = true
		}
		// A row is untied when it states no entry, in entry_ids or through its object: the
		// rows that the writer's last budget counts.
		if len(g.EntryIDs) == 0 && g.ObjectTie == "none" {
			perFile[site.File]++
			untied++
			if perFile[site.File] > savedUntiedPerFile || untied > savedUntiedPerScan {
				return errors.New("invalid_schema: more untied registrations than the budget of a file or the scan")
			}
		}
	}
	for _, o := range s.Objects {
		if !used[o.ID] {
			return errors.New("invalid_schema: an object that no registration names")
		}
	}
	for _, d := range s.FileDigests {
		if !usedFile[d.File] {
			return errors.New("invalid_schema: a file digest that no location of rule 4 uses")
		}
	}
	return nil
}

func validateRegistrationRow(g *savedRegistration, entries func([]string) bool, objects map[string]*savedObject, function func(string) bool) error {
	if !oneOf(g.SiteKind, "value", "inline", "text", "reader") {
		return errors.New("invalid_schema: unknown registration site kind")
	}
	if g.Limits == nil {
		return errors.New("invalid_schema: a registration needs a limits array")
	}
	for k, l := range g.Limits {
		if !oneOf(l, "conditional", "entries_left_out", "files_unread", "lines_left_out", "object_unresolved") {
			return errors.New("invalid_schema: unknown registration limit")
		}
		if k > 0 && g.Limits[k-1] >= l {
			return errors.New("invalid_schema: registration limits must be unique and sorted")
		}
	}
	if g.Name != nil && !settingLabel(*g.Name) {
		return errors.New("invalid_schema: a registration's definition name is one line of 1 to 120 characters, or null")
	}
	if g.LinesLeftOut < 0 || (g.LinesLeftOut > 0) != slices.Contains(g.Limits, "lines_left_out") {
		return errors.New("invalid_schema: lines_left_out counts exactly with its limit")
	}
	if g.ObjectID != nil && objects[*g.ObjectID] == nil {
		return referenceError("a registration names an unknown object")
	}
	if !oneOf(g.ObjectTie, "none", "all_entries", "not_function_entries") {
		return errors.New("invalid_schema: unknown registration object_tie")
	}
	if g.ObjectTie != "none" && (g.ObjectID == nil || len(objectTieEntries(g.ObjectTie, objects[*g.ObjectID], function)) == 0) {
		return referenceError("a registration's object_tie reaches no entry of its object")
	}
	if !entries(g.EntryIDs) {
		return referenceError("a registration names an unknown entry, or entries out of order")
	}
	if p := g.Placement; p != nil {
		return validateSavedPlacement(p, objects)
	}
	return nil
}

// objectTieEntries gives the entries of the roster o that a row's object tie reaches
// (design 2.4): every one for all_entries, those that are not function entries for
// not_function_entries. A reader reads a row's ties from this and its entry_ids only.
func objectTieEntries(tie string, o *savedObject, function func(string) bool) []string {
	if o == nil {
		return nil
	}
	var out []string
	for _, id := range o.EntryIDs {
		if tie == "all_entries" || tie == "not_function_entries" && !function(id) {
			out = append(out, id)
		}
	}
	return out
}

func validateSavedPlacement(p *savedPlacement, objects map[string]*savedObject) error {
	switch {
	case !oneOf(p.Source, "reader", "model"):
		return errors.New("invalid_schema: unknown placement source")
	case !oneOf(p.Runs, "before_the_handler", "after_the_handler", "is_the_handler", "called_inside_handlers", "answers_unmatched_requests", "not_for_requests", "cannot_tell"):
		return errors.New("invalid_schema: unknown placement runs")
	case oneOf(p.Runs, "called_inside_handlers", "answers_unmatched_requests") && p.Source != "model":
		return errors.New("invalid_schema: only the model writes this placement runs value")
	case !oneOf(p.Reach, "these_entries", "group", "cannot_tell"):
		return errors.New("invalid_schema: unknown placement reach")
	case (p.Group != nil) != (p.Reach == "group"):
		return errors.New("invalid_schema: a placement group is set exactly when reach is group")
	case p.Group != nil && p.Source != "model":
		return errors.New("invalid_schema: only the model writes a placement group")
	case p.Order != nil && (*p.Order < 0 || p.Source != "reader"):
		return errors.New("invalid_schema: a placement order is a number from a reader")
	}
	if g := p.Group; g != nil {
		ok := false
		switch g.By {
		case "object":
			ok = g.ObjectID == nil && g.Path == nil
		case "named_object":
			ok = g.ObjectID != nil && objects[*g.ObjectID] != nil && g.Path == nil
		case "folder":
			ok = g.ObjectID == nil && g.Path != nil && (*g.Path == "." || safePath(*g.Path))
		}
		if !ok || !validManifestEntryKind(g.Kind) {
			return errors.New("invalid_schema: a placement group has an unknown by, kind, object or path")
		}
	}
	return nil
}
