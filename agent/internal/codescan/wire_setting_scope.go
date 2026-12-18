package codescan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

// savedSettingScope is how far a setting of the scanned application reaches,
// as the scanner saved it beside the setting's configuration.
type savedSettingScope struct {
	Kind          string   `json:"kind"`
	ApplicationID string   `json:"application_id"`
	EntryIDs      []string `json:"entry_ids"`
	Qualifier     string   `json:"qualifier"`
}

// UnmarshalJSON refuses an empty application_id or qualifier, as the
// scanner's reader does: a writer leaves out a member it has no value for.
func (s *savedSettingScope) UnmarshalJSON(raw []byte) error {
	type plain savedSettingScope
	var wire struct {
		plain
		ApplicationID *string `json:"application_id"`
		Qualifier     *string `json:"qualifier"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return err
	}
	if wire.ApplicationID != nil && *wire.ApplicationID == "" || wire.Qualifier != nil && *wire.Qualifier == "" {
		return errors.New("invalid_schema: setting scope application_id and qualifier are left out when empty")
	}
	*s = savedSettingScope(wire.plain)
	if wire.ApplicationID != nil {
		s.ApplicationID = *wire.ApplicationID
	}
	if wire.Qualifier != nil {
		s.Qualifier = *wire.Qualifier
	}
	return nil
}

// savedApplication is a project root that a setting names, with the entries
// under it and under no deeper application root.
type savedApplication struct {
	ID       string   `json:"id"`
	Root     string   `json:"root"`
	EntryIDs []string `json:"entry_ids"`
}

// validateSettingScopes checks the setting scopes and application rows of a
// native report. The rules are the scanner's, written again here because the
// Agent does not import the scanner: only a setting has a scope; the kind is
// application, group, entry or unknown; an entry setting names exactly its
// own entry; a group lists two or more sorted, known entries or none; an
// application or unknown setting lists none; an application ID names a row of
// an application setting; a row's ID derives from its clean root, rows are
// sorted and unique, and their member lists are sorted, known and disjoint; a
// qualifier is one line of at most 120 characters on a known kind and differs
// from the raw scope.
func validateSettingScopes(r report, i reportIndex) error {
	apps := make(map[string]bool, len(r.Applications))
	member := map[string]bool{}
	for n, a := range r.Applications {
		if !(a.Root == "." || safePath(a.Root) && path.Clean(a.Root) == a.Root) || a.ID != settingApplicationID(a.Root) {
			return errors.New("invalid_schema: application root or ID is invalid")
		}
		if n > 0 && r.Applications[n-1].ID >= a.ID {
			return errors.New("invalid_schema: applications must be unique and sorted by ID")
		}
		apps[a.ID] = true
		if err := settingMembers(a.EntryIDs, i); err != nil {
			return err
		}
		for _, id := range a.EntryIDs {
			if member[id] {
				return referenceError("an entry belongs to one application")
			}
			member[id] = true
		}
	}
	for _, u := range r.Uses {
		s := u.SettingScope
		if s == nil {
			continue
		}
		if u.Configuration == nil {
			return errors.New("invalid_schema: only a setting has a setting scope")
		}
		if s.ApplicationID != "" && (s.Kind != "application" || !apps[s.ApplicationID]) {
			return referenceError("setting scope names no application of an application setting")
		}
		if s.Qualifier != "" && (s.Kind == "unknown" || !settingLabel(s.Qualifier) || s.Qualifier == u.Configuration.Scope) {
			return errors.New("invalid_schema: setting scope qualifier is invalid")
		}
		switch s.Kind {
		case "application", "unknown":
			if s.EntryIDs != nil {
				return errors.New("invalid_schema: setting scope lists entries for a kind without members")
			}
		case "entry":
			if len(s.EntryIDs) != 1 || s.EntryIDs[0] != u.EntryID {
				return referenceError("an entry setting names exactly its own entry")
			}
		case "group":
			if s.EntryIDs != nil && len(s.EntryIDs) < 2 {
				return errors.New("invalid_schema: a group lists two or more entries or none")
			}
			if err := settingMembers(s.EntryIDs, i); err != nil {
				return err
			}
		default:
			return errors.New("invalid_schema: unknown setting scope kind")
		}
	}
	return nil
}

func settingMembers(ids []string, i reportIndex) error {
	for n, id := range ids {
		if _, ok := i.entries[id]; !ok {
			return referenceError("setting scope names an unknown entry")
		}
		if n > 0 && ids[n-1] >= id {
			return errors.New("invalid_schema: setting scope entries must be unique and sorted")
		}
	}
	return nil
}

// settingApplicationID is "app:v1:" and the SHA-256 of the compact JSON
// array ["application", root].
func settingApplicationID(root string) string {
	raw, _ := json.Marshal([]string{"application", root})
	sum := sha256.Sum256(raw)
	return "app:v1:" + hex.EncodeToString(sum[:])
}

func settingLabel(s string) bool {
	return s != "" && utf8.ValidString(s) && utf8.RuneCountInString(s) <= 120 &&
		strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || r == ' ' || r == ' ' }) < 0
}
