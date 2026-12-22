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
	"strings"
	"unicode/utf8"
)

// The registered functions of shared code rule 4 (step 06; design 2.4 and 2.5), read on
// their own: the Agent does not import the scanner, so the rules are written again here.
// A row is a fact about the code. It names no status and changes no work item.

var (
	savedRegistrationIDPattern = regexp.MustCompile(`^reg:v1:[0-9a-f]{64}$`)
	savedObjectIDPattern       = regexp.MustCompile(`^obj:v1:[0-9a-f]{64}$`)
)

type savedRegistration struct {
	ID           string                `json:"id"`
	Site         savedRegistrationSite `json:"site"`
	Definition   *savedRegisteredDef   `json:"definition"`
	ObjectID     *string               `json:"object_id"`
	ObjectTie    string                `json:"object_tie"`
	EntryIDs     []string              `json:"entry_ids"`
	Placement    *savedPlacement       `json:"placement"`
	Limits       []string              `json:"limits"`
	LinesLeftOut int                   `json:"lines_left_out"`
}

type savedRegistrationSite struct {
	Kind   string `json:"kind"`
	SHA256 string `json:"sha256"`
	Span   span   `json:"span"`
}

type savedRegisteredDef struct {
	Name         *string `json:"name"`
	ResultHanded bool    `json:"result_handed"`
	SHA256       string  `json:"sha256"`
	Span         span    `json:"span"`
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
	SHA256                  string             `json:"sha256"`
	Span                    span               `json:"span"`
	EntryIDs                []string           `json:"entry_ids"`
	EntriesLeftOut          int                `json:"entries_left_out"`
	EntriesOutsideSelection int                `json:"entries_outside_selection"`
	HandedTo                []savedHandedTo    `json:"handed_to"`
	PackageValues           savedPackageValues `json:"package_values"`
	UnresolvedValues        int                `json:"unresolved_values"`
}

type savedHandedTo struct {
	ObjectID string `json:"object_id"`
	Span     span   `json:"span"`
	SHA256   string `json:"sha256"`
}

type savedPackageValues struct {
	Total int               `json:"total"`
	Lines []savedSourceLine `json:"lines"`
}

type savedSourceLine struct {
	Span   span   `json:"span"`
	SHA256 string `json:"sha256"`
}

// registrationNullable are the members of rule 4 that are present and may be null.
var registrationNullable = map[reflect.Type][]string{
	reflect.TypeFor[savedRegistration]():   {"object_id", "placement"},
	reflect.TypeFor[savedRegisteredDef]():  {"name"},
	reflect.TypeFor[savedObject]():         {"label"},
	reflect.TypeFor[savedPlacement]():      {"group", "order"},
	reflect.TypeFor[savedPlacementGroup](): {"object_id", "path"},
}

// registrationClosedType reports a type of rule 4: its members are a closed list, every
// one present (design 2.4).
func registrationClosedType(t reflect.Type) bool {
	switch t {
	case reflect.TypeFor[savedRegistration](), reflect.TypeFor[savedRegistrationSite](), reflect.TypeFor[savedRegisteredDef](),
		reflect.TypeFor[savedPlacement](), reflect.TypeFor[savedPlacementGroup](), reflect.TypeFor[savedObject](),
		reflect.TypeFor[savedHandedTo](), reflect.TypeFor[savedPackageValues](), reflect.TypeFor[savedSourceLine]():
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
// object (design 2.5).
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

// validateRegistrations checks the rows and objects of rule 4: well formed, unique and
// sorted IDs derived from their coordinates; line spans of safe paths with the digest of
// the file where files lists it; every object and entry reference resolved; no object
// that no row names; closed site kinds, limits, object ties and placements; an object tie
// that reaches an entry of the row's object; the budgets kept, a row being untied when it
// states no entry.
func validateRegistrations(r report, i reportIndex) error {
	s := r.SharedCode
	if s == nil {
		return nil
	}
	if s.Registrations == nil || s.Objects == nil {
		return errors.New("invalid_schema: shared code rule 4 needs registrations and objects arrays")
	}
	if s.UntiedLeftOut < 0 || s.UntiedWithoutObject < 0 {
		return errors.New("invalid_schema: untied counts are not negative")
	}
	files := map[string]string{}
	for _, e := range r.Files {
		if _, seen := files[e.Span.File]; !seen {
			files[e.Span.File] = e.SHA256
		}
	}
	line := func(at span, sha string) bool {
		digest, listed := files[at.File]
		return safePath(at.File) && utf8.ValidString(at.File) && at.StartByte >= 0 && at.EndByte > at.StartByte &&
			at.StartLine >= 1 && at.EndLine >= at.StartLine && isHex(sha, 64) && (!listed || digest == sha)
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
		switch {
		case !savedObjectIDPattern.MatchString(o.ID) || n > 0 && s.Objects[n-1].ID >= o.ID:
			return errors.New("invalid_schema: objects need unique, sorted obj:v1 IDs")
		case !line(o.Span, o.SHA256) || o.ID != savedObjectID(o.Span, o.SHA256):
			return referenceError("an object's ID must derive from its file, digest and range")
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
		for k, l := range p.Lines {
			if !line(l.Span, l.SHA256) || k > 0 && compareSavedSpan(p.Lines[k-1].Span, l.Span) >= 0 {
				return errors.New("invalid_schema: package value lines must be valid, unique and sorted")
			}
		}
		objects[o.ID] = o
	}
	for n := range s.Objects {
		o := &s.Objects[n]
		if o.HandedTo == nil {
			return errors.New("invalid_schema: an object needs a handed_to array")
		}
		for k, h := range o.HandedTo {
			if objects[h.ObjectID] == nil || h.ObjectID == o.ID {
				return referenceError("an object is handed to an unknown object")
			}
			if !line(h.Span, h.SHA256) {
				return errors.New("invalid_schema: a handed_to line needs a valid span and digest")
			}
			if k > 0 {
				prev := o.HandedTo[k-1]
				if cmp.Or(strings.Compare(prev.ObjectID, h.ObjectID), compareSavedSpan(prev.Span, h.Span), strings.Compare(prev.SHA256, h.SHA256)) >= 0 {
					return errors.New("invalid_schema: handed_to lines must be unique and sorted")
				}
			}
		}
	}
	perDefinition, perFile, untied := map[span]int{}, map[string]int{}, 0
	for n := range s.Registrations {
		g := &s.Registrations[n]
		if !savedRegistrationIDPattern.MatchString(g.ID) || n > 0 && s.Registrations[n-1].ID >= g.ID {
			return errors.New("invalid_schema: registrations need unique, sorted reg:v1 IDs")
		}
		function := func(id string) bool { return i.entries[id].Kind == "function" }
		if err := validateRegistrationRow(g, line, entries, objects, function); err != nil {
			return err
		}
		var definition *span
		resultHanded := false
		if g.Definition != nil {
			definition, resultHanded = &g.Definition.Span, g.Definition.ResultHanded
			if perDefinition[*definition]++; perDefinition[*definition] > savedLinesPerDefinition {
				return errors.New("invalid_schema: more than 64 lines of one definition")
			}
		}
		if g.ID != savedRegistrationID(g.Site.Kind, g.Site.Span, g.Site.SHA256, definition, resultHanded, g.ObjectID) {
			return referenceError("a registration's ID must derive from its site, definition and object")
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
			perFile[g.Site.Span.File]++
			untied++
			if perFile[g.Site.Span.File] > savedUntiedPerFile || untied > savedUntiedPerScan {
				return errors.New("invalid_schema: more untied registrations than the budget of a file or the scan")
			}
		}
	}
	for _, o := range s.Objects {
		if !used[o.ID] {
			return errors.New("invalid_schema: an object that no registration names")
		}
	}
	return nil
}

func validateRegistrationRow(g *savedRegistration, line func(span, string) bool, entries func([]string) bool, objects map[string]*savedObject, function func(string) bool) error {
	if !oneOf(g.Site.Kind, "value", "inline", "text", "reader") {
		return errors.New("invalid_schema: unknown registration site kind")
	}
	if !line(g.Site.Span, g.Site.SHA256) {
		return errors.New("invalid_schema: a registration site needs a valid span and digest")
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
	if d := g.Definition; d == nil || d.Name != nil && !settingLabel(*d.Name) || !line(d.Span, d.SHA256) {
		return errors.New("invalid_schema: a registration needs a definition with a valid name, span and digest")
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
	case !oneOf(p.Runs, "before_the_handler", "after_the_handler", "is_the_handler", "not_for_requests", "cannot_tell"):
		return errors.New("invalid_schema: unknown placement runs")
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
