package analysis

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// This file holds rule 4 of shared code: the registered functions of step 06
// (.zazz/specifications/report-shared-code-middleware/06-middleware.md; design 2.4 and
// 2.5). A registration row is a line that hands a function of the project to other code,
// with the object it is handed to and the entries tied to it. It is a fact about the
// code: it is no finding, gives no status and never makes a result Protected. It stays
// out of every ID input, of dispatch, EntryAccess, controls, gaps and requests.

// The kinds of a registration's site (design 2.4).
const (
	// RegistrationSiteValue: the name stands as a value, or a mark or base clause on the
	// definition.
	RegistrationSiteValue = "value"
	// RegistrationSiteInline: a function written in the call.
	RegistrationSiteInline = "inline"
	// RegistrationSiteText: a full name in a string or in a file that is no program.
	RegistrationSiteText = "text"
	// RegistrationSiteReader: supplied by an existing reader, with no line that hands the
	// function over.
	RegistrationSiteReader = "reader"
)

// The closed list of the limits of a row (06 section 4, "Say what was not read").
const (
	RegistrationLimitConditional      = "conditional"
	RegistrationLimitObjectUnresolved = "object_unresolved"
	RegistrationLimitLinesLeftOut     = "lines_left_out"
	RegistrationLimitEntriesLeftOut   = "entries_left_out"
	RegistrationLimitFilesUnread      = "files_unread"
)

// The ties of a row through its object (design 2.4, object_tie). A row states them: no
// reader infers a tie from the object's roster.
const (
	// ObjectTieNone: the row is tied to no entry through its object.
	ObjectTieNone = "none"
	// ObjectTieAll: the row is tied to every entry of its object's roster.
	ObjectTieAll = "all_entries"
	// ObjectTieNotFunctions: the row is tied to the entries of its object's roster that are
	// not of the kind function. It is the row of a function entry: two function entries
	// are never tied to each other, nor one to itself.
	ObjectTieNotFunctions = "not_function_entries"
)

// The values of a placement (design 2.4).
const (
	PlacementSourceReader = "reader"
	PlacementSourceModel  = "model"
	PlacementReachGroup   = "group"
)

// RegistrationPackageLines bounds the lines of the values of a package saved on an object.
const RegistrationPackageLines = 8

var objectIDPattern = regexp.MustCompile(`^obj:v1:[0-9a-f]{64}$`)

// Location is a span of a file of the project, saved in rule 4 as one string (design 2.4):
// "<file>:<start line>-<end line>@<start byte>-<end byte>". The definition of a row in the
// file of its site leaves out "<file>:". SHA256 is the digest of the file and is not saved:
// a reader takes it from files, or from shared_code.file_digests for a file that files does
// not list (06 section 7 point 4, the saved size).
type Location struct {
	Span
	SHA256 string `json:"-"`
}

// locationPattern is the one form of a location: numbers without leading zeros, at most
// ten digits, lines from 1; the file, when written, holds no colon (sharedPathSafe).
var locationPattern = regexp.MustCompile(`^(?:([^:]+):)?([1-9][0-9]{0,9})-([1-9][0-9]{0,9})@(0|[1-9][0-9]{0,9})-([1-9][0-9]{0,9})$`)

// parseLocation reads the string of a location; a short form gives no file.
func parseLocation(text string) (Span, bool) { return parseLocationBits(text, strconv.IntSize) }

// parseLocationBits reads a location whose numbers fit in bits bits: a number that does not
// fit, such as ten digits on a 32-bit build, is refused, as the Agent's reader refuses it.
func parseLocationBits(text string, bits int) (Span, bool) {
	m := locationPattern.FindStringSubmatch(text)
	if m == nil {
		return Span{}, false
	}
	n := [4]int{}
	for i := range n {
		v, err := strconv.ParseInt(m[i+2], 10, bits)
		if err != nil {
			return Span{}, false
		}
		n[i] = int(v)
	}
	return Span{File: m[1], StartLine: n[0], EndLine: n[1], StartByte: n[2], EndByte: n[3]}, true
}

func (l Location) String() string {
	text := fmt.Sprintf("%d-%d@%d-%d", l.StartLine, l.EndLine, l.StartByte, l.EndByte)
	if l.File != "" {
		text = l.File + ":" + text
	}
	return text
}

// MarshalJSON writes the one string of the location.
func (l Location) MarshalJSON() ([]byte, error) { return json.Marshal(l.String()) }

// UnmarshalJSON reads the one string of a location; the digest stays empty until a reader
// resolves the file (validateSavedRegistrations).
func (l *Location) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	at, ok := parseLocation(text)
	if !ok {
		return errors.New("a location is <file>:<start line>-<end line>@<start byte>-<end byte>")
	}
	*l = Location{Span: at}
	return nil
}

// Registration is one saved row of shared_code.registrations: the line that hands a
// definition over (site), the function, method, class or inline function handed over
// (definition), the object and the ties.
type Registration struct {
	// ID is derived from the row (RegistrationID, design 2.5) and is not saved: a reader
	// derives it again.
	ID       string   `json:"-"`
	SiteKind string   `json:"site_kind"`
	Site     Location `json:"site"`
	// Name is the display name of the definition, or null.
	Name *string `json:"name"`
	// ResultHanded says that the line calls the definition and hands over the result.
	ResultHanded bool     `json:"result_handed"`
	Definition   Location `json:"definition"`
	// Runs is the function that the line proves to run for each request: the definition
	// or a function inside it, or null when the code does not prove one. It is saved
	// without its file, which is that of the definition. The entries of the row count for
	// this function, with the callbacks of its block, and for no other. It is in no ID.
	Runs      *Location              `json:"runs"`
	ObjectID  *string                `json:"object_id"`
	ObjectTie string                 `json:"object_tie"`
	EntryIDs  []string               `json:"entry_ids"`
	Placement *RegistrationPlacement `json:"placement"`
	Limits    []string               `json:"limits"`
	// LinesLeftOut counts the further lines of the same definition that the budget of
	// 64 lines left out; the limit lines_left_out says the same.
	LinesLeftOut int `json:"lines_left_out"`
	// untied says that the row would be saved untied: when a selection removes its last
	// tied entry it stays as an untied row, else it goes (SelectEntries). Not saved.
	untied bool
	// definitionFile says that a saved row wrote the file of its definition; a reader
	// refuses it for the file of the site, which has one form only, without it.
	definitionFile bool
	// runsFile says that a saved row wrote a file for the function that runs, which a
	// reader refuses.
	runsFile bool
}

// savedRegistration is a Registration without its methods, for its JSON form.
type savedRegistration Registration

// MarshalJSON writes the row; a definition in the file of the site leaves the file out.
func (g Registration) MarshalJSON() ([]byte, error) {
	out := savedRegistration(g)
	if out.Definition.File == out.Site.File {
		out.Definition.File = ""
	}
	if g.Runs != nil {
		runs := *g.Runs
		runs.File = ""
		out.Runs = &runs
	}
	return json.Marshal(out)
}

// UnmarshalJSON reads a saved row: a definition without its file is in the file of the site.
func (g *Registration) UnmarshalJSON(data []byte) error {
	var in savedRegistration
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	*g = Registration(in)
	g.definitionFile = g.Definition.File != ""
	if !g.definitionFile {
		g.Definition.File = g.Site.File
	}
	if g.Runs != nil {
		g.runsFile = g.Runs.File != ""
		if !g.runsFile {
			g.Runs.File = g.Definition.File
		}
	}
	return nil
}

// compareRegistrations is the order of saved rows, source order: by site, site kind,
// definition, the result handed over and object. Two rows that compare equal have one ID.
func compareRegistrations(a, b Registration) int {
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
	return cmp.Or(compareSpans(a.Site.Span, b.Site.Span), strings.Compare(a.SiteKind, b.SiteKind), compareSpans(a.Definition.Span, b.Definition.Span),
		cmp.Compare(handed(a.ResultHanded), handed(b.ResultHanded)), strings.Compare(object(a.ObjectID), object(b.ObjectID)))
}

// RegistrationPlacement says when a registered function runs for its entries. Go writes
// it only from an existing reader; only step 08 writes the source model and a group.
type RegistrationPlacement struct {
	Source string          `json:"source"`
	Runs   string          `json:"runs"`
	Reach  string          `json:"reach"`
	Group  *PlacementGroup `json:"group"`
	Order  *int            `json:"order"`
}

// PlacementGroup names one group of entries of one kind that step 08 listed.
type PlacementGroup struct {
	By       string  `json:"by"`
	ObjectID *string `json:"object_id"`
	Path     *string `json:"path"`
	Kind     string  `json:"kind"`
}

// RegistrationObject is one saved row of shared_code.objects: an object on which lines
// hand functions over, with the entries whose own lines name it, a function entry by the
// lines that hand its function over. A row says, by its object_tie, which of them it is
// tied to.
type RegistrationObject struct {
	ID    string  `json:"id"`
	Label *string `json:"label"`
	// Binding is the place that binds the object, from which its ID is derived.
	Binding                 Location         `json:"binding"`
	EntryIDs                []string         `json:"entry_ids"`
	EntriesLeftOut          int              `json:"entries_left_out"`
	EntriesOutsideSelection int              `json:"entries_outside_selection"`
	HandedTo                []ObjectHandedTo `json:"handed_to"`
	PackageValues           PackageValues    `json:"package_values"`
	UnresolvedValues        int              `json:"unresolved_values"`
}

// ObjectHandedTo is one line that hands the object, with its entries, to another object.
type ObjectHandedTo struct {
	ObjectID string   `json:"object_id"`
	Line     Location `json:"line"`
}

// PackageValues counts the values of a package handed to an object and keeps their first
// lines.
type PackageValues struct {
	Total int        `json:"total"`
	Lines []Location `json:"lines"`
}

// FileDigest is the digest of a file of a location of rule 4 that files does not list,
// such as a configuration file whose text names a definition (06 section 7 point 4).
type FileDigest struct {
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
}

// RegisteredFunctions are the rows of rule 4 that a scan collected, in the form they are
// saved. The language runners set them on the report; MergeEntries joins them,
// SelectEntries narrows them and SharedCode saves them.
type RegisteredFunctions struct {
	Registrations []Registration
	Objects       []RegistrationObject
	// UntiedLeftOut counts the untied rows that the budget of the scan left out;
	// UntiedWithoutObject the untied candidates without a positive sign, counted, not saved.
	UntiedLeftOut, UntiedWithoutObject int
	// Candidates are the lines that the judged phase asks the decision model about (06c),
	// in memory only: no reader sees them and no output changes with them. It is the only
	// list of candidates that the judged phase reads.
	Candidates []RegistrationCandidate
}

// RegistrationID derives the ID of a row from its site, its definition, whether the line
// hands over the result of calling it, and its object (design 2.5): two rows of one line
// and one definition that differ in either are two rows.
func RegistrationID(kind string, site Span, siteSHA string, definition *Span, resultHanded bool, objectID *string) string {
	values := []any{"registration", kind, site.File, siteSHA, site.StartByte, site.EndByte, nil, nil, nil, resultHanded, objectID}
	if definition != nil {
		values[6], values[7], values[8] = definition.File, definition.StartByte, definition.EndByte
	}
	raw, _ := json.Marshal(values)
	sum := sha256.Sum256(raw)
	return "reg:v1:" + hex.EncodeToString(sum[:])
}

// ObjectID derives the ID of an object from the place that binds it (design 2.5).
func ObjectID(at Span, sha string) string {
	raw, _ := json.Marshal([]any{"object", at.File, sha, at.StartByte, at.EndByte})
	sum := sha256.Sum256(raw)
	return "obj:v1:" + hex.EncodeToString(sum[:])
}

// SetUntied marks a row that would be saved untied: SelectEntries keeps it, untied, when
// it loses its last tied entry.
func (g *Registration) SetUntied(untied bool) { g.untied = untied }

// ObjectTieEntries gives the entries of the roster o that the object tie tie reaches:
// every one, or those that function says are not function entries, or none (design 2.4).
func ObjectTieEntries(tie string, o *RegistrationObject, function func(id string) bool) []string {
	if o == nil {
		return nil
	}
	switch tie {
	case ObjectTieAll:
		return o.EntryIDs
	case ObjectTieNotFunctions:
		var out []string
		for _, id := range o.EntryIDs {
			if !function(id) {
				out = append(out, id)
			}
		}
		return out
	}
	return nil
}

// AddRegistered joins the rows of another language report. Rows and objects of one ID
// are one: their entries and limits are joined.
func (r *AnalysisReport) AddRegistered(other *RegisteredFunctions) {
	if other == nil {
		return
	}
	if r.Registered == nil {
		r.Registered = &RegisteredFunctions{}
	}
	r.Registered.Registrations = append(r.Registered.Registrations, other.Registrations...)
	r.Registered.Objects = append(r.Registered.Objects, other.Objects...)
	r.Registered.UntiedLeftOut += other.UntiedLeftOut
	r.Registered.UntiedWithoutObject += other.UntiedWithoutObject
	r.Registered.Candidates = append(r.Registered.Candidates, other.Candidates...)
	r.Registered.Canonical()
}

// Canonical sorts the rows in source order (compareRegistrations) and the objects by ID,
// joins rows and objects of one ID, sorts every list in them and keeps only the objects
// that a row names (objectsOfRows). The candidates of 06c are sorted in source order too.
func (g *RegisteredFunctions) Canonical() {
	slices.SortStableFunc(g.Registrations, compareRegistrations)
	rows := g.Registrations[:0]
	for _, row := range g.Registrations {
		if n := len(rows); n > 0 && rows[n-1].ID == row.ID {
			last := &rows[n-1]
			last.EntryIDs = append(last.EntryIDs, row.EntryIDs...)
			last.Limits = append(last.Limits, row.Limits...)
			last.LinesLeftOut += row.LinesLeftOut
			last.untied = last.untied && row.untied
			if last.Runs == nil || row.Runs == nil || last.Runs.Span != row.Runs.Span {
				last.Runs = nil // two lines of one row that prove two answers prove none
			}
			if last.ObjectTie == ObjectTieNone {
				last.ObjectTie = row.ObjectTie
			}
			if last.Placement == nil {
				last.Placement = row.Placement
			}
			continue
		}
		rows = append(rows, row)
	}
	for i := range rows {
		rows[i].EntryIDs = sortedSet(rows[i].EntryIDs)
		rows[i].Limits = sortedSet(rows[i].Limits)
	}
	g.Registrations = rows
	slices.SortStableFunc(g.Objects, func(a, b RegistrationObject) int { return strings.Compare(a.ID, b.ID) })
	objects := g.Objects[:0]
	for _, o := range g.Objects {
		if n := len(objects); n > 0 && objects[n-1].ID == o.ID {
			last := &objects[n-1]
			last.EntryIDs = append(last.EntryIDs, o.EntryIDs...)
			last.HandedTo = append(last.HandedTo, o.HandedTo...)
			last.PackageValues.Total += o.PackageValues.Total
			last.PackageValues.Lines = append(last.PackageValues.Lines, o.PackageValues.Lines...)
			last.UnresolvedValues += o.UnresolvedValues
			last.EntriesLeftOut += o.EntriesLeftOut
			last.EntriesOutsideSelection += o.EntriesOutsideSelection
			continue
		}
		objects = append(objects, o)
	}
	for i := range objects {
		o := &objects[i]
		o.EntryIDs = sortedSet(o.EntryIDs)
		slices.SortFunc(o.HandedTo, compareHandedTo)
		o.HandedTo = slices.CompactFunc(o.HandedTo, func(a, b ObjectHandedTo) bool { return compareHandedTo(a, b) == 0 })
		slices.SortFunc(o.PackageValues.Lines, func(a, b Location) int { return compareSpans(a.Span, b.Span) })
		o.PackageValues.Lines = slices.Compact(o.PackageValues.Lines)
		if len(o.PackageValues.Lines) > RegistrationPackageLines {
			o.PackageValues.Lines = o.PackageValues.Lines[:RegistrationPackageLines]
		}
		if o.HandedTo == nil {
			o.HandedTo = []ObjectHandedTo{}
		}
		if o.PackageValues.Lines == nil {
			o.PackageValues.Lines = []Location{}
		}
	}
	g.Objects = objects
	g.objectsOfRows()
	g.canonicalCandidates()
}

// objectsOfRows keeps only the objects that a row names, by its object_id or the object of
// its placement's group, and only the handed_to lines to an object kept (06, lead decision
// 5): an object without a row tells a reader nothing about registered functions.
func (g *RegisteredFunctions) objectsOfRows() {
	named := map[string]bool{}
	for _, row := range g.Registrations {
		if row.ObjectID != nil {
			named[*row.ObjectID] = true
		}
		if p := row.Placement; p != nil && p.Group != nil && p.Group.ObjectID != nil {
			named[*p.Group.ObjectID] = true
		}
	}
	g.Objects = slices.DeleteFunc(g.Objects, func(o RegistrationObject) bool { return !named[o.ID] })
	for i := range g.Objects {
		g.Objects[i].HandedTo = slices.DeleteFunc(g.Objects[i].HandedTo, func(h ObjectHandedTo) bool { return !named[h.ObjectID] })
	}
}

func sortedSet(values []string) []string {
	out := slices.Clone(values)
	slices.Sort(out)
	out = slices.Compact(out)
	if out == nil {
		out = []string{}
	}
	return out
}

func compareHandedTo(a, b ObjectHandedTo) int {
	return cmp.Or(strings.Compare(a.ObjectID, b.ObjectID), compareSpans(a.Line.Span, b.Line.Span))
}

func compareSpans(a, b Span) int {
	return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.StartByte, b.StartByte), cmp.Compare(a.EndByte, b.EndByte),
		cmp.Compare(a.StartLine, b.StartLine), cmp.Compare(a.EndLine, b.EndLine))
}

// selectRegistered keeps the entries of the selection on the rows and objects (06 section
// 4, "Selection"): an object counts the entries it lost in entries_outside_selection; a
// row whose object keeps no entry that its object tie reaches is no longer tied by it; a
// row that loses every tied entry stays as untied when it would have been saved untied,
// else it goes. A row never moves to another entry: it keeps only ties that it states.
// function says which kept entries are function entries. The rows that become untied
// count in the budgets of untied rows (budgetUntied); a row past them goes and is counted
// in untied_left_out.
func (g *RegisteredFunctions) selectRegistered(keep map[string]bool, function func(id string) bool) {
	if g == nil {
		return
	}
	objects := map[string]*RegistrationObject{}
	for i := range g.Objects {
		o := &g.Objects[i]
		o.EntryIDs = slices.DeleteFunc(o.EntryIDs, func(id string) bool {
			if !keep[id] {
				o.EntriesOutsideSelection++
			}
			return !keep[id]
		})
		objects[o.ID] = o
	}
	rows := g.Registrations[:0]
	for _, row := range g.Registrations {
		tied := len(row.EntryIDs) > 0 || row.ObjectTie != ObjectTieNone
		row.EntryIDs = slices.DeleteFunc(row.EntryIDs, func(id string) bool { return !keep[id] })
		if row.ObjectTie != ObjectTieNone && (row.ObjectID == nil || len(ObjectTieEntries(row.ObjectTie, objects[*row.ObjectID], function)) == 0) {
			row.ObjectTie = ObjectTieNone
		}
		if tied && len(row.EntryIDs) == 0 && row.ObjectTie == ObjectTieNone && !row.untied {
			continue
		}
		rows = append(rows, row)
	}
	g.Registrations = rows
	g.selectCandidates(keep)
	g.budgetUntied()
}

// BudgetRegistered applies the budgets of untied rows to the rows of the whole scan, once,
// after the languages are merged (06 section 4, "Keep budgets and show every cut"): at most
// 64 untied rows of one file and 512 of the scan. A language report keeps the budgets of a
// definition and of a file, never the scan's: two languages, each within it, can exceed it
// together.
func (r *AnalysisReport) BudgetRegistered() {
	if r != nil {
		r.Registered.budgetUntied()
	}
}

// budgetUntied keeps the untied rows, as a reader counts them (validateSavedRegistrations),
// within the budgets of a file and of the scan, in the order of the contract: untied rows
// with an object, then full names in text, each in source order. Each row past a budget
// goes and is counted in untied_left_out; the objects that no row names then go too.
func (g *RegisteredFunctions) budgetUntied() {
	if g == nil {
		return
	}
	rows := g.Registrations
	order := make([]int, len(rows))
	for i := range order {
		order[i] = i
	}
	rank := func(row Registration) int {
		if row.ObjectID != nil {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Or(rank(rows[a])-rank(rows[b]), compareSpans(rows[a].Site.Span, rows[b].Site.Span))
	})
	drop := map[int]bool{}
	perFile, untied := map[string]int{}, 0
	for _, i := range order {
		if !savedUntied(rows[i]) {
			continue
		}
		if perFile[rows[i].Site.Span.File] >= registrationUntiedPerFile || untied >= registrationUntiedPerScan {
			drop[i] = true
			g.UntiedLeftOut++
			continue
		}
		perFile[rows[i].Site.Span.File]++
		untied++
	}
	kept := rows[:0]
	for i, row := range rows {
		if !drop[i] {
			kept = append(kept, row)
		}
	}
	g.Registrations = kept
	g.objectsOfRows()
}

// savedUntied says that a reader counts a saved row as untied: it states no entry, in
// entry_ids or through its object.
func savedUntied(g Registration) bool {
	return len(g.EntryIDs) == 0 && g.ObjectTie == ObjectTieNone
}

// registeredReport sets the saved form of the rows on out, for SharedCode: empty arrays
// when the report has none, and the digests of the files of its locations that files does
// not list (06 section 7 point 4: a file's digest is saved once).
func registeredReport(out *SharedCodeReport, g *RegisteredFunctions, files []Evidence) {
	out.Registrations, out.Objects, out.FileDigests = []Registration{}, []RegistrationObject{}, []FileDigest{}
	if g == nil {
		return
	}
	if len(g.Registrations) > 0 {
		out.Registrations = slices.Clone(g.Registrations)
	}
	if len(g.Objects) > 0 {
		out.Objects = slices.Clone(g.Objects)
	}
	out.UntiedLeftOut, out.UntiedWithoutObject = g.UntiedLeftOut, g.UntiedWithoutObject
	listed := map[string]bool{}
	for _, e := range files {
		listed[e.Span.File] = true
	}
	digests := map[string]string{}
	for _, l := range registeredLocations(out) {
		if !listed[l.File] {
			digests[l.File] = l.SHA256
		}
	}
	for _, file := range slices.Sorted(maps.Keys(digests)) {
		out.FileDigests = append(out.FileDigests, FileDigest{File: file, SHA256: digests[file]})
	}
}

// registeredLocations gives every location of the rows and objects of s, to be resolved
// in place by a reader.
func registeredLocations(s *SharedCodeReport) []*Location {
	var out []*Location
	for i := range s.Objects {
		o := &s.Objects[i]
		out = append(out, &o.Binding)
		for j := range o.HandedTo {
			out = append(out, &o.HandedTo[j].Line)
		}
		for j := range o.PackageValues.Lines {
			out = append(out, &o.PackageValues.Lines[j])
		}
	}
	for i := range s.Registrations {
		out = append(out, &s.Registrations[i].Site, &s.Registrations[i].Definition)
	}
	return out
}

// The budgets of a row (06 section 4): the readers check that a saved report keeps them.
const (
	registrationLinesPerDefinition = 64
	registrationUntiedPerFile      = 64
	registrationUntiedPerScan      = 512
)

// validateSavedRegistrations checks the rows and objects of rule 4 (design 2.5): object IDs
// that are well formed, unique, sorted and derived from their places; rows in source order,
// each of its own derived ID; locations that the readers accept, each in a file that files or
// file_digests gives the digest of and within the bounds that files gives, and file_digests
// sorted, used and only for files that
// files does not list; every object and entry reference resolved; no object that no row
// names; sorted lists; known site kinds, limits, object ties and placements; an object tie
// that reaches an entry of the row's object; and the budgets kept, a row being untied when
// it states no entry. It sets the digest of each location and the derived ID of each row.
func validateSavedRegistrations(r *AnalysisReport, s *SharedCodeReport) error {
	if s.Registrations == nil || s.Objects == nil || s.FileDigests == nil {
		return errors.New("shared_code.registrations: non-null registrations, objects and file_digests arrays are required under rule 4")
	}
	if s.UntiedLeftOut < 0 || s.UntiedWithoutObject < 0 {
		return errors.New("shared_code.untied_left_out: counts are not negative")
	}
	files, bounds := map[string]string{}, map[string]Span{}
	for _, e := range r.Files {
		if _, seen := files[e.Span.File]; !seen {
			files[e.Span.File], bounds[e.Span.File] = e.SHA256, e.Span
		}
	}
	extra := map[string]string{}
	for i, d := range s.FileDigests {
		_, listed := files[d.File]
		if !sharedPathSafe(d.File) || !validSavedDigest(d.SHA256) || listed || i > 0 && s.FileDigests[i-1].File >= d.File {
			return fmt.Errorf("shared_code.file_digests[%d]: a safe path that files does not list, a digest, sorted and unique", i)
		}
		extra[d.File] = d.SHA256
	}
	usedFiles := map[string]bool{}
	// resolve checks a location and sets the digest of its file; a location of a report in
	// memory keeps the digest it has only when it is the file's. A location in a file that
	// files lists lies within that file's lines and bytes, as every other saved span
	// (savedEvidenceIndex.span).
	resolve := func(l *Location) bool {
		digest, listed := files[l.File]
		if !listed {
			digest, listed = extra[l.File]
			usedFiles[l.File] = listed
		}
		f := bounds[l.File]
		if !listed || !sharedSpanValid(l.Span) || !sharedPathSafe(l.File) || l.StartLine <= 0 || l.EndLine < l.StartLine || l.SHA256 != "" && l.SHA256 != digest ||
			f.EndByte > 0 && l.EndByte > f.EndByte || f.EndLine > 0 && l.EndLine > f.EndLine {
			return false
		}
		l.SHA256 = digest
		return true
	}
	entries, functions := map[string]bool{}, map[string]bool{}
	for _, e := range r.Entries {
		entries[e.ID] = true
		functions[e.ID] = e.Kind == FunctionEntryKind
	}
	knownEntries := func(ids []string) bool {
		for i, id := range ids {
			if !entries[id] || i > 0 && ids[i-1] >= id {
				return false
			}
		}
		return ids != nil
	}
	objects := map[string]*RegistrationObject{}
	used := map[string]bool{}
	for i := range s.Objects {
		o := &s.Objects[i]
		at := fmt.Sprintf("shared_code.objects[%d]", i)
		if !objectIDPattern.MatchString(o.ID) || i > 0 && s.Objects[i-1].ID >= o.ID {
			return fmt.Errorf("%s.id: malformed, duplicate or unsorted object ID", at)
		}
		if !resolve(&o.Binding) || o.ID != ObjectID(o.Binding.Span, o.Binding.SHA256) {
			return fmt.Errorf("%s: invalid binding, a file without a digest, a span past the file, or an ID not derived from them", at)
		}
		if o.Label != nil && !ValidFunctionLabel(*o.Label) {
			return fmt.Errorf("%s.label: one line of at most 120 characters, or null", at)
		}
		if !knownEntries(o.EntryIDs) {
			return fmt.Errorf("%s.entry_ids: unknown, duplicate or unsorted entry", at)
		}
		if o.EntriesLeftOut < 0 || o.EntriesOutsideSelection < 0 || o.UnresolvedValues < 0 {
			return fmt.Errorf("%s: counts are not negative", at)
		}
		p := o.PackageValues
		if p.Lines == nil || p.Total < len(p.Lines) || len(p.Lines) > RegistrationPackageLines || p.Total > 0 && len(p.Lines) == 0 {
			return fmt.Errorf("%s.package_values: a total and its first lines, at most %d", at, RegistrationPackageLines)
		}
		for j := range p.Lines {
			if !resolve(&p.Lines[j]) || j > 0 && compareSpans(p.Lines[j-1].Span, p.Lines[j].Span) >= 0 {
				return fmt.Errorf("%s.package_values.lines[%d]: invalid, duplicate or unsorted line", at, j)
			}
		}
		objects[o.ID] = o
	}
	for i := range s.Objects {
		o := &s.Objects[i]
		at := fmt.Sprintf("shared_code.objects[%d].handed_to", i)
		if o.HandedTo == nil {
			return fmt.Errorf("%s: non-null array is required", at)
		}
		for j := range o.HandedTo {
			h := &o.HandedTo[j]
			if objects[h.ObjectID] == nil || h.ObjectID == o.ID || !resolve(&h.Line) || j > 0 && compareHandedTo(o.HandedTo[j-1], *h) >= 0 {
				return fmt.Errorf("%s[%d]: unknown object, invalid line, or not sorted and unique", at, j)
			}
		}
	}
	perDefinition, perFile, untied, ids := map[Span]int{}, map[string]int{}, 0, map[string]bool{}
	for i := range s.Registrations {
		g := &s.Registrations[i]
		at := fmt.Sprintf("shared_code.registrations[%d]", i)
		if g.definitionFile && g.Definition.File == g.Site.File {
			return fmt.Errorf("%s.definition: a definition in the file of the site leaves the file out", at)
		}
		if !resolve(&g.Site) || !resolve(&g.Definition) {
			return fmt.Errorf("%s: invalid site or definition, a file without a digest, or a span past the file", at)
		}
		if g.Runs != nil && (g.runsFile || !resolve(g.Runs) || g.Runs.Span != g.Definition.Span && !spanInside(g.Definition.Span, g.Runs.Span)) {
			return fmt.Errorf("%s.runs: the definition or a function inside it, without a file, or null", at)
		}
		if err := validateRegistration(g, knownEntries, objects, func(id string) bool { return functions[id] }); err != nil {
			return fmt.Errorf("%s.%w", at, err)
		}
		if i > 0 && compareRegistrations(s.Registrations[i-1], *g) >= 0 {
			return fmt.Errorf("%s: rows are unique and in source order", at)
		}
		perDefinition[g.Definition.Span]++
		if perDefinition[g.Definition.Span] > registrationLinesPerDefinition {
			return fmt.Errorf("%s: more than %d lines of one definition", at, registrationLinesPerDefinition)
		}
		id := RegistrationID(g.SiteKind, g.Site.Span, g.Site.SHA256, &g.Definition.Span, g.ResultHanded, g.ObjectID)
		if g.ID != "" && g.ID != id {
			return fmt.Errorf("%s: an ID that is not derived from its site, definition and object", at)
		}
		// Source order also compares lines, which the ID does not hash: two rows that differ
		// only in a line number are one row by its ID.
		if ids[id] {
			return fmt.Errorf("%s: a second row of the derived ID %s", at, id)
		}
		ids[id] = true
		g.ID = id
		if g.ObjectID != nil {
			used[*g.ObjectID] = true
		}
		if p := g.Placement; p != nil && p.Group != nil && p.Group.ObjectID != nil {
			used[*p.Group.ObjectID] = true
		}
		// The rows that the scan's last budget counts (budgetUntied): a row that states no
		// entry, in entry_ids or through its object.
		if savedUntied(*g) {
			perFile[g.Site.Span.File]++
			untied++
			if perFile[g.Site.Span.File] > registrationUntiedPerFile || untied > registrationUntiedPerScan {
				return fmt.Errorf("%s: more untied rows than the budget of a file or the scan", at)
			}
		}
	}
	for _, o := range s.Objects {
		if !used[o.ID] {
			return fmt.Errorf("shared_code.objects: no row names %s", o.ID)
		}
	}
	for _, d := range s.FileDigests {
		if !usedFiles[d.File] {
			return fmt.Errorf("shared_code.file_digests: no location is in %s", d.File)
		}
	}
	return nil
}

// validateRegistration checks one row against the closed lists of design 2.4.
func validateRegistration(g *Registration, knownEntries func([]string) bool, objects map[string]*RegistrationObject, function func(string) bool) error {
	switch g.SiteKind {
	case RegistrationSiteValue, RegistrationSiteInline, RegistrationSiteText, RegistrationSiteReader:
	default:
		return errors.New("site_kind: unknown kind")
	}
	if g.Limits == nil || !slices.IsSorted(g.Limits) || len(slices.Compact(slices.Clone(g.Limits))) != len(g.Limits) {
		return errors.New("limits: a sorted list without repeats is required")
	}
	for _, l := range g.Limits {
		if !RegistrationLimitKnown(l) {
			return errors.New("limits: unknown limit")
		}
	}
	if g.Name != nil && !ValidFunctionLabel(*g.Name) {
		return errors.New("name: one line of at most 120 characters, or null")
	}
	if g.LinesLeftOut < 0 || (g.LinesLeftOut > 0) != slices.Contains(g.Limits, RegistrationLimitLinesLeftOut) {
		return errors.New("lines_left_out: a count above zero exactly with the limit lines_left_out")
	}
	if g.ObjectID != nil && objects[*g.ObjectID] == nil {
		return errors.New("object_id: names no object")
	}
	switch g.ObjectTie {
	case ObjectTieNone:
	case ObjectTieAll, ObjectTieNotFunctions:
		if g.ObjectID == nil || len(ObjectTieEntries(g.ObjectTie, objects[*g.ObjectID], function)) == 0 {
			return errors.New("object_tie: reaches no entry of the row's object")
		}
	default:
		return errors.New("object_tie: unknown value")
	}
	if !knownEntries(g.EntryIDs) {
		return errors.New("entry_ids: unknown, duplicate or unsorted entry")
	}
	if p := g.Placement; p != nil {
		if err := validatePlacement(p, objects); err != nil {
			return fmt.Errorf("placement.%w", err)
		}
	}
	return nil
}

// validatePlacement checks a placement and its closed group (06 section 4): a group only
// with the reach group and the source model; a known by, kind, object and path.
func validatePlacement(p *RegistrationPlacement, objects map[string]*RegistrationObject) error {
	switch {
	case p.Source != PlacementSourceReader && p.Source != PlacementSourceModel:
		return errors.New("source: unknown source")
	case !slices.Contains([]string{PlacementRunsBefore, PlacementRunsAfter, "is_the_handler", PlacementRunsInsideHandlers, PlacementRunsUnmatched, "not_for_requests", "cannot_tell"}, p.Runs):
		return errors.New("runs: unknown value")
	case (p.Runs == PlacementRunsInsideHandlers || p.Runs == PlacementRunsUnmatched) && p.Source != PlacementSourceModel:
		return errors.New("runs: only the source model writes this value")
	case !slices.Contains([]string{"these_entries", PlacementReachGroup, "cannot_tell"}, p.Reach):
		return errors.New("reach: unknown value")
	case (p.Group != nil) != (p.Reach == PlacementReachGroup):
		return errors.New("group: set exactly when reach is group")
	case p.Group != nil && p.Source != PlacementSourceModel:
		return errors.New("group: only the source model writes a group")
	case p.Order != nil && (*p.Order < 0 || p.Source != PlacementSourceReader):
		return errors.New("order: a number only from a reader")
	}
	if g := p.Group; g != nil {
		switch {
		case !KnownEntryKind(g.Kind):
			return errors.New("group.kind: unknown entry kind")
		case g.By == "object" && g.ObjectID == nil && g.Path == nil:
		case g.By == "named_object" && g.ObjectID != nil && objects[*g.ObjectID] != nil && g.Path == nil:
		case g.By == "folder" && g.ObjectID == nil && g.Path != nil && (*g.Path == "." || sharedPathSafe(*g.Path)):
		default:
			return errors.New("group: unknown by, or an object or path that does not fit it")
		}
	}
	return nil
}

// RegistrationLimitKnown reports a limit of the closed list.
func RegistrationLimitKnown(limit string) bool {
	switch limit {
	case RegistrationLimitConditional, RegistrationLimitObjectUnresolved, RegistrationLimitLinesLeftOut, RegistrationLimitEntriesLeftOut, RegistrationLimitFilesUnread:
		return true
	}
	return false
}
