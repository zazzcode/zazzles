package compare

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
)

// Objective is the optional v1 statement of what a candidate should achieve, keyed to the
// baseline bundle. Natural-language goals are never interpreted.
type Objective struct {
	Schema        string             `json:"schema"`
	Kind          string             `json:"kind"`
	BeforeID      string             `json:"before_id"`
	Projects      []ObjectiveProject `json:"projects"`
	Scope         string             `json:"scope"`
	SeverityFloor string             `json:"severity_floor,omitempty"`
	Targets       []ObjectiveTarget  `json:"targets,omitempty"`
}

// ObjectiveProject names one baseline project and the requested member paths.
type ObjectiveProject struct {
	Dir       string   `json:"dir"`
	Ecosystem string   `json:"ecosystem"`
	Members   []string `json:"members"`
}

// ObjectiveTarget is one explicit baseline unit and advisory of a bounded objective. Unit is
// copy (ID is a baseline copy ID) or record (ID is name@version).
type ObjectiveTarget struct {
	Dir       string `json:"dir"`
	Ecosystem string `json:"ecosystem"`
	Unit      string `json:"unit"`
	ID        string `json:"id"`
	Advisory  string `json:"advisory"`
}

// Key is the qualified key of a target.
func (t ObjectiveTarget) Key() string {
	return strings.Join([]string{t.Unit, ProjectKey(t.Dir, t.Ecosystem), t.ID, t.Advisory}, "|")
}

// ObjectiveError is a malformed or unresolvable objective; the CLI exits 2.
type ObjectiveError struct {
	Code    string
	Message string
}

func (e *ObjectiveError) Error() string { return e.Code + ": " + e.Message }

// ObjectiveUnsupported is the code of an objective written for another schema major.
const ObjectiveUnsupported = "objective_schema_unsupported"

func objectiveError(code, format string, args ...any) error {
	return &ObjectiveError{Code: code, Message: fmt.Sprintf(format, args...)}
}

var severityRank = map[string]int{"unknown": 0, "info": 1, "low": 2, "moderate": 3, "high": 4, "critical": 5}

// ParseObjective decodes a strict v1 objective: unknown fields, duplicate JSON keys, unknown
// kinds and duplicate or conflicting entries are rejected.
func ParseObjective(data []byte) (Objective, []byte, error) {
	if err := RejectDuplicateKeys(data); err != nil {
		return Objective{}, nil, objectiveError("objective_syntax", "%v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var o Objective
	if err := dec.Decode(&o); err != nil {
		return o, nil, objectiveError("objective_syntax", "%v", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return o, nil, objectiveError("objective_syntax", "trailing data after the objective")
	}
	if o.Schema != ObjectiveSchema {
		if strings.HasPrefix(o.Schema, strings.TrimSuffix(ObjectiveSchema, "1")) {
			// A later major is an unsupported input schema, not malformed syntax: the CLI exits 3.
			return o, nil, objectiveError(ObjectiveUnsupported, "objective schema %q is not supported; this build reads %s", o.Schema, ObjectiveSchema)
		}
		return o, nil, objectiveError("objective_schema", "schema must be %s", ObjectiveSchema)
	}
	switch o.Kind {
	case "all", "threshold", "bounded":
	default:
		return o, nil, objectiveError("objective_kind", "kind must be all, threshold or bounded")
	}
	if o.Scope != "all" && o.Scope != "prod" {
		return o, nil, objectiveError("objective_scope", "scope must be all or prod")
	}
	if !strings.HasPrefix(o.BeforeID, "s-") || len(o.BeforeID) != 66 {
		return o, nil, objectiveError("objective_before_id", "before_id must be a side ID")
	}
	if _, ok := severityRank[o.SeverityFloor]; (o.Kind == "threshold") != ok || o.SeverityFloor == "unknown" {
		return o, nil, objectiveError("objective_floor", "a threshold objective, and only it, names a severity_floor above unknown")
	}
	if (o.Kind == "bounded") != (len(o.Targets) != 0) {
		return o, nil, objectiveError("objective_targets", "a bounded objective, and only it, lists targets")
	}
	if len(o.Projects) == 0 {
		return o, nil, objectiveError("objective_projects", "an objective names at least one project")
	}
	seen := map[string]bool{}
	for i := range o.Projects {
		p := &o.Projects[i]
		if !safeRelative(p.Dir) || p.Ecosystem == "" {
			return o, nil, objectiveError("objective_project", "project %q is not a safe relative directory with an ecosystem", p.Dir)
		}
		key := ProjectKey(p.Dir, p.Ecosystem)
		if seen[key] {
			return o, nil, objectiveError("objective_duplicate", "project %s is listed twice", key)
		}
		seen[key] = true
		if len(p.Members) == 0 {
			return o, nil, objectiveError("objective_members", "project %s requests no member", key)
		}
		members := map[string]bool{}
		for _, m := range p.Members {
			if !safeRelative(m) || members[m] {
				return o, nil, objectiveError("objective_members", "member %q of %s is unsafe or repeated", m, key)
			}
			members[m] = true
		}
		slices.Sort(p.Members)
	}
	targets := map[string]bool{}
	for _, t := range o.Targets {
		if !seen[ProjectKey(t.Dir, t.Ecosystem)] {
			return o, nil, objectiveError("objective_target", "target %s names a project the objective does not list", t.Key())
		}
		if t.Unit != "copy" && t.Unit != "record" || t.ID == "" || t.Advisory == "" {
			return o, nil, objectiveError("objective_target", "target %s needs unit copy or record, an id and an advisory", t.Key())
		}
		if targets[t.Key()] {
			return o, nil, objectiveError("objective_duplicate", "target %s is listed twice", t.Key())
		}
		targets[t.Key()] = true
	}
	slices.SortFunc(o.Projects, func(a, b ObjectiveProject) int {
		return cmp.Compare(ProjectKey(a.Dir, a.Ecosystem), ProjectKey(b.Dir, b.Ecosystem))
	})
	slices.SortFunc(o.Targets, func(a, b ObjectiveTarget) int { return cmp.Compare(a.Key(), b.Key()) })
	canonical, err := Canonical(o)
	return o, canonical, err
}

// ObjectiveID is the digest of a canonical objective, or of the whole-scope sentinel.
func ObjectiveID(canonical []byte) string { return "o-" + Hash(tagObjective, canonical) }

func safeRelative(p string) bool {
	if p == "" || strings.Contains(p, "\\") || strings.ContainsRune(p, 0) {
		return false
	}
	clean := path.Clean(p)
	return clean == p && !path.IsAbs(p) && clean != ".." && !strings.HasPrefix(clean, "../")
}

// RejectDuplicateKeys walks a JSON document and fails on an object with a repeated key; the
// CLI uses it for comparison-context declarations too.
func RejectDuplicateKeys(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	var walk func() error
	walk = func() error {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		delim, ok := tok.(json.Delim)
		if !ok {
			return nil
		}
		switch delim {
		case '{':
			keys := map[string]bool{}
			for dec.More() {
				k, err := dec.Token()
				if err != nil {
					return err
				}
				key, _ := k.(string)
				if keys[key] {
					return fmt.Errorf("duplicate key %q", key)
				}
				keys[key] = true
				if err := walk(); err != nil {
					return err
				}
			}
			_, err = dec.Token()
			return err
		case '[':
			for dec.More() {
				if err := walk(); err != nil {
					return err
				}
			}
			_, err = dec.Token()
			return err
		}
		return nil
	}
	return walk()
}
