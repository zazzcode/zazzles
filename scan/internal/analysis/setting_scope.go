package analysis

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kinds of a setting's reach. The producer that read the setting chooses
// one; no code maps a scope text to a kind.
const (
	// SettingApplication is a project or deployment setting: it holds for
	// the whole application, wherever the scanner recorded it.
	SettingApplication = "application"
	// SettingGroup is a setting for a bounded part of an application: a
	// directory, a path prefix or another common registration.
	SettingGroup = "group"
	// SettingEntry is a setting written for one registration.
	SettingEntry = "entry"
	// SettingUnknown is a setting whose reach is missing, contradictory or
	// unresolved.
	SettingUnknown = "unknown"
)

// SettingScope says how far a setting of the scanned application reaches.
// It stands beside the use's configuration and is never part of a request
// to the decision model.
type SettingScope struct {
	Kind string `json:"kind"`
	// ApplicationID names a row of the report's applications, only for an
	// application setting whose project root the producer proved.
	ApplicationID string `json:"application_id,omitempty"`
	// EntryIDs are exact members: for an entry setting the use's own entry,
	// for a group two or more entries when the producer can list them all.
	EntryIDs []string `json:"entry_ids,omitempty"`
	// Qualifier is set only when the producer knows more than the raw scope
	// of the configuration, such as the environment block it was read in.
	Qualifier string `json:"qualifier,omitempty"`
}

// UnmarshalJSON refuses an empty application_id or qualifier: a writer
// leaves out a member it has no value for.
func (s *SettingScope) UnmarshalJSON(raw []byte) error {
	type plain SettingScope
	var wire struct {
		plain
		ApplicationID *string `json:"application_id"`
		Qualifier     *string `json:"qualifier"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return err
	}
	if wire.ApplicationID != nil && *wire.ApplicationID == "" || wire.Qualifier != nil && *wire.Qualifier == "" {
		return errors.New("setting_scope: application_id and qualifier are left out when empty")
	}
	*s = SettingScope(wire.plain)
	if wire.ApplicationID != nil {
		s.ApplicationID = *wire.ApplicationID
	}
	if wire.Qualifier != nil {
		s.Qualifier = *wire.Qualifier
	}
	return nil
}

// SaveableSettingScope returns a scope that both readers accept for a
// setting whose configuration has the raw scope raw. A qualifier that is not
// one short line, or that repeats the raw scope, cannot be saved: the scope
// becomes unknown, and ok is false so that the producer records a gap.
func SaveableSettingScope(s SettingScope, raw string) (SettingScope, bool) {
	if s.Qualifier == "" || ValidSettingLabel(s.Qualifier) && s.Qualifier != raw {
		return s, true
	}
	return SettingScope{Kind: SettingUnknown}, false
}

// SettingScopeGap is the report gap of a setting whose scope could not be
// saved. The detail names no source text.
func SettingScopeGap(check string, at Span) Gap {
	return Gap{Kind: "setting_scope_unrecorded", Detail: "the reach of setting " + check + " was read but cannot be saved as one short label, so it is not recorded", At: at}
}

// Application is a project root that a producer proved, with the entries
// whose files lie under it and under no deeper application root.
type Application struct {
	ID       string   `json:"id"`
	Root     string   `json:"root"`
	EntryIDs []string `json:"entry_ids"`
}

// settingLabelLimit bounds a qualifier, in Unicode characters.
const settingLabelLimit = 120

// ApplicationID derives the ID of an application from its root, relative to
// the scan root.
func ApplicationID(root string) string {
	raw, _ := json.Marshal([]string{"application", root})
	sum := sha256.Sum256(raw)
	return "app:v1:" + hex.EncodeToString(sum[:])
}

// ValidApplicationRoot reports a clean root-relative slash path, "." for
// the scan root itself, that does not leave the scan root.
func ValidApplicationRoot(root string) bool {
	return root == "." || SafeInputPath(root) && path.Clean(root) == root
}

// ValidSettingLabel reports a nonempty single-line label of at most 120
// Unicode characters without control or line separator characters.
func ValidSettingLabel(s string) bool {
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > settingLabelLimit {
		return false
	}
	return strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || r == ' ' || r == ' ' }) < 0
}

// AddApplication returns the report's application row for a proven root,
// adding it when it is new. Members are filled by AssignApplications.
func (r *AnalysisReport) AddApplication(root string) string {
	id := ApplicationID(root)
	if !slices.ContainsFunc(r.Applications, func(a Application) bool { return a.ID == id }) {
		r.Applications = append(r.Applications, Application{ID: id, Root: root, EntryIDs: []string{}})
	}
	return id
}

// AssignApplications sorts the application rows by ID and gives each one
// the entries whose source file lies under its root and under no deeper
// application root. Entries of every kind are members.
func (r *AnalysisReport) AssignApplications() {
	if len(r.Applications) == 0 {
		return
	}
	slices.SortFunc(r.Applications, func(a, b Application) int { return strings.Compare(a.ID, b.ID) })
	r.Applications = slices.CompactFunc(r.Applications, func(a, b Application) bool { return a.ID == b.ID })
	for i := range r.Applications {
		r.Applications[i].EntryIDs = []string{}
	}
	for _, e := range r.Entries {
		best, depth := -1, -1
		for i, a := range r.Applications {
			if d := rootDepth(a.Root); d > depth && underApplication(a.Root, e.Location.Span.File) {
				best, depth = i, d
			}
		}
		if best >= 0 {
			r.Applications[best].EntryIDs = append(r.Applications[best].EntryIDs, e.ID)
		}
	}
	for i := range r.Applications {
		slices.Sort(r.Applications[i].EntryIDs)
		r.Applications[i].EntryIDs = slices.Compact(r.Applications[i].EntryIDs)
	}
}

func rootDepth(root string) int {
	if root == "." {
		return 0
	}
	return strings.Count(root, "/") + 1
}

func underApplication(root, file string) bool {
	return root == "." || file == root || strings.HasPrefix(file, root+"/")
}

// MergeApplications joins the application rows of another language report.
// The same root from two reports is one row; members are assigned again.
func (r *AnalysisReport) MergeApplications(other *AnalysisReport) {
	for _, a := range other.Applications {
		r.AddApplication(a.Root)
	}
}

// selectApplications keeps only selected entries in application rosters and
// group members. A group left with fewer than two members loses its list and
// keeps its kind and qualifier: the selection does not narrow its reach.
func (r *AnalysisReport) selectApplications(keep map[string]bool) {
	for i := range r.Applications {
		ids := r.Applications[i].EntryIDs[:0]
		for _, id := range r.Applications[i].EntryIDs {
			if keep[id] {
				ids = append(ids, id)
			}
		}
		r.Applications[i].EntryIDs = ids
	}
	for i := range r.Uses {
		s := r.Uses[i].SettingScope
		if s == nil || s.Kind != SettingGroup || s.EntryIDs == nil {
			continue
		}
		scoped := *s
		scoped.EntryIDs = nil
		for _, id := range s.EntryIDs {
			if keep[id] {
				scoped.EntryIDs = append(scoped.EntryIDs, id)
			}
		}
		if len(scoped.EntryIDs) < 2 {
			scoped.EntryIDs = nil
		}
		r.Uses[i].SettingScope = &scoped
	}
}

// ValidateSettingScopes checks the setting scopes and application rows of a
// report against each other and against the report's entries.
func ValidateSettingScopes(r *AnalysisReport) error {
	entries := make(map[string]bool, len(r.Entries))
	for _, e := range r.Entries {
		entries[e.ID] = true
	}
	apps := make(map[string]bool, len(r.Applications))
	member := map[string]string{}
	for i, a := range r.Applications {
		at := fmt.Sprintf("applications[%d]", i)
		if !ValidApplicationRoot(a.Root) || a.ID != ApplicationID(a.Root) {
			return fmt.Errorf("%s: root must be a clean relative path and the ID must derive from it", at)
		}
		if i > 0 && r.Applications[i-1].ID >= a.ID {
			return fmt.Errorf("%s.id: applications must be unique and sorted by ID", at)
		}
		apps[a.ID] = true
		if a.EntryIDs == nil {
			return fmt.Errorf("%s.entry_ids: non-null array is required", at)
		}
		if err := validSettingMembers(a.EntryIDs, entries); err != nil {
			return fmt.Errorf("%s.entry_ids: %w", at, err)
		}
		for _, id := range a.EntryIDs {
			if member[id] != "" {
				return fmt.Errorf("%s.entry_ids: an entry belongs to one application", at)
			}
			member[id] = a.ID
		}
	}
	for i, u := range r.Uses {
		s := u.SettingScope
		if s == nil {
			continue
		}
		at := fmt.Sprintf("uses[%d].setting_scope", i)
		if u.Configuration == nil {
			return fmt.Errorf("%s: only a setting has a setting scope", at)
		}
		if err := validSettingScope(*s, u, entries, apps); err != nil {
			return fmt.Errorf("%s: %w", at, err)
		}
	}
	return nil
}

func validSettingScope(s SettingScope, u CandidateUse, entries, apps map[string]bool) error {
	if s.ApplicationID != "" && (s.Kind != SettingApplication || !apps[s.ApplicationID]) {
		return errors.New("application_id must name a recorded application of an application setting")
	}
	if s.Qualifier != "" && (s.Kind == SettingUnknown || !ValidSettingLabel(s.Qualifier) || s.Qualifier == u.Configuration.Scope) {
		return errors.New("qualifier must be one valid line, on a known kind, and differ from the recorded scope")
	}
	switch s.Kind {
	case SettingApplication, SettingUnknown:
		if s.EntryIDs != nil {
			return errors.New("entry_ids is not allowed for this kind")
		}
	case SettingEntry:
		if len(s.EntryIDs) != 1 || s.EntryIDs[0] != u.EntryID {
			return errors.New("an entry setting names exactly its own entry")
		}
	case SettingGroup:
		if s.EntryIDs == nil {
			return nil
		}
		if len(s.EntryIDs) < 2 {
			return errors.New("a group lists two or more entries or none")
		}
		if err := validSettingMembers(s.EntryIDs, entries); err != nil {
			return fmt.Errorf("entry_ids: %w", err)
		}
	default:
		return errors.New("kind must be application, group, entry or unknown")
	}
	return nil
}

func validSettingMembers(ids []string, entries map[string]bool) error {
	for i, id := range ids {
		if !entries[id] {
			return errors.New("unknown entry")
		}
		if i > 0 && ids[i-1] >= id {
			return errors.New("entries must be unique and sorted")
		}
	}
	return nil
}

// SettingHome is where a setting is shown: its kind, the application that
// a proven root names, the qualifier that applies, the exact members of a
// group or entry, and whether the scope was recorded by the producer or read
// from an older report's configuration.
type SettingHome struct {
	Kind          string
	ApplicationID string
	Qualifier     string
	EntryIDs      []string
	Recorded      bool
}

// SettingHomeOf returns the home of a setting use; ok is false for any other
// use. A use without a recorded scope comes from an older build: a project
// or deployment scope is shown as recorded when the check's scope is a
// structural label, not the name of a place such as a listed directory, a mount is accepted only when the
// scope evidence is the registration of its own entry with the same path,
// and every other scope is unknown with its recorded text as qualifier.
func SettingHomeOf(u *CandidateUse, entry *EntryPoint) (SettingHome, bool) {
	if u.Configuration == nil {
		return SettingHome{}, false
	}
	raw := u.Configuration.Scope
	if s := u.SettingScope; s != nil {
		h := SettingHome{Kind: s.Kind, ApplicationID: s.ApplicationID, Qualifier: s.Qualifier, EntryIDs: s.EntryIDs, Recorded: true}
		if h.Qualifier == "" {
			h.Qualifier = raw
		}
		return h, true
	}
	switch {
	case (raw == "project" || raw == "deployment") && !ScopeNamesPlace(u.Configuration.Check):
		return SettingHome{Kind: SettingApplication, Qualifier: raw}, true
	case legacyMount(u, entry):
		return SettingHome{Kind: SettingEntry, Qualifier: raw, EntryIDs: []string{u.EntryID}}, true
	}
	return SettingHome{Kind: SettingUnknown, Qualifier: raw}, true
}

func legacyMount(u *CandidateUse, entry *EntryPoint) bool {
	if entry == nil || entry.ID != u.EntryID || entry.HTTP == nil || u.Configuration.Scope == "" || entry.HTTP.Path != u.Configuration.Scope || u.Completeness == nil {
		return false
	}
	scope := u.Completeness.Evidence["scope"]
	at := entry.Location.Span
	return len(scope) == 1 && scope[0].Span.File == at.File && scope[0].Span.StartByte == at.StartByte && scope[0].Span.EndByte == at.EndByte
}

// PartitionSettings returns the home of every setting use of a report, by
// use ID. The first use with an ID decides for historical duplicates.
func PartitionSettings(r *AnalysisReport) map[string]SettingHome {
	entries := make(map[string]*EntryPoint, len(r.Entries))
	for i := range r.Entries {
		entries[r.Entries[i].ID] = &r.Entries[i]
	}
	out := map[string]SettingHome{}
	for i := range r.Uses {
		u := &r.Uses[i]
		if _, seen := out[u.ID]; seen {
			continue
		}
		if h, ok := SettingHomeOf(u, entries[u.EntryID]); ok {
			out[u.ID] = h
		}
	}
	return out
}

// SettingTarget is what a setting holds for, as one value of the problem key
// (ProblemKey): its kind, the application, the qualifier and the exact
// members, each null when it has none. Two records of one check at one place
// with the same target are one setting problem.
func SettingTarget(h SettingHome) []any {
	target := []any{h.Kind, nil, nil, nil}
	if h.ApplicationID != "" {
		target[1] = h.ApplicationID
	}
	if h.Qualifier != "" {
		target[2] = h.Qualifier
	}
	if len(h.EntryIDs) > 0 {
		ids := slices.Clone(h.EntryIDs)
		slices.Sort(ids)
		target[3] = ids
	}
	return target
}

// SettingGroupKey names the group of the settings part that a setting home
// belongs to: one application, one scope (its qualifier and its members), or,
// for a reach that is not recorded, the setting problem alone. problem is the
// setting's problem key.
func SettingGroupKey(h SettingHome, problem string) string {
	var raw []byte
	switch h.Kind {
	case SettingApplication:
		raw, _ = json.Marshal([]any{SettingApplication, h.ApplicationID})
	case SettingGroup:
		target := SettingTarget(h)
		raw, _ = json.Marshal([]any{SettingGroup, target[2], target[3]})
	default:
		raw, _ = json.Marshal([]any{SettingUnknown, problem})
	}
	sum := sha256.Sum256(raw)
	return "setting:" + hex.EncodeToString(sum[:])
}
