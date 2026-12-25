package codescan

import (
	"cmp"
	"errors"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/internal/scanreceipt"
)

// validateAppliedManifestScope joins recorded scope to the saved report and
// acquisition cuts independently of externally supplied binding pins.
func validateAppliedManifestScope(m manifest, r report, i reportIndex) error {
	if m.Scope == nil {
		return nil
	}
	if m.Target == nil {
		return referenceError("scope lacks recorded target")
	}
	a := m.Scope.Applied
	q := m.Scope.Requested
	if !validManifestPolicy(a.ScopePolicy) || !validManifestPolicy(q) ||
		len(q.OnlyFamilies) != 0 && !slices.Equal(q.OnlyFamilies, a.OnlyFamilies) ||
		len(q.SkipFamilies) != 0 && !slices.Equal(q.SkipFamilies, a.SkipFamilies) ||
		(q.DiscoveryLimit == nil) != (a.DiscoveryLimit == nil) ||
		q.DiscoveryLimit != nil && *q.DiscoveryLimit != *a.DiscoveryLimit {
		return referenceError("invalid or contradictory scope policy")
	}
	redacted := slices.Contains(m.Limits, "scope_value_redacted")
	file, route, kind, id := "", "", "", ""
	if r.SelectedScope != nil {
		file, route, kind, id = r.SelectedScope.File, r.SelectedScope.Route, r.SelectedScope.Kind, r.SelectedScope.ID
	}
	for _, selector := range []struct {
		recorded string
		declared *string
		valid    func(string) bool
	}{
		{file, a.Entry, safePath}, {route, a.Route, validManifestRoute},
		{kind, a.EntryKind, validManifestEntryKind}, {id, a.EntryID, validManifestEntryID},
	} {
		switch {
		case selector.recorded == "":
			if selector.declared != nil {
				return referenceError("selector lacks saved scope evidence")
			}
		case selector.valid(selector.recorded):
			if str(selector.declared) != selector.recorded {
				return referenceError("selector contradicts saved scope")
			}
		default:
			if selector.declared != nil || !redacted {
				return referenceError("invalid saved selector lacks redaction")
			}
		}
	}
	// Match the runner's normalized path after verifying the saved spelling.
	file = path.Clean(file)
	if file == "." {
		file = ""
	}
	filtered := route != "" || kind != "" || id != ""
	inventoryLimited := slices.Contains(m.Limits, "entry_inventory_unrecorded")
	if r.SelectedRoute != route || file != "" && !inventoryLimited || !a.DiscoverRoutes && len(r.Discovery) != 0 {
		return referenceError("inconsistent reported route or registration scope")
	}
	if err := validateManifestRunners(a, r.Entries, file); err != nil {
		return err
	}
	if err := validateSourcePins(a, m.Target, r, file); err != nil {
		return err
	}
	registered := map[string]bool{}
	if filtered && file != "" {
		for _, reg := range r.Registrations {
			if reg.Origin.Span.File == file {
				registered[reg.EntryID] = true
			}
		}
	}
	for _, e := range r.Entries {
		if filtered && (kind != "" && e.Kind != kind || id != "" && e.ID != id ||
			route != "" && (e.Kind != "http" || e.HTTP == nil || e.HTTP.Path != route) ||
			file != "" && e.Location.Span.File != file && !registered[e.ID] &&
				(e.HTTP == nil || e.HTTP.Framework != "symfony" || e.HTTP.SourcePath != file)) {
			return referenceError("selected entry contradicts saved selectors")
		}
	}
	for _, match := range r.CheckMatches {
		_, declared := slices.BinarySearch(a.CheckIDs, match.CheckID)
		if i.entries[match.EntryID].ID == "" || a.ChecksSHA256 == nil || !declared && (!redacted || safeLabel(match.CheckID, 128)) {
			return referenceError("check match lacks its selected entry or declaration")
		}
	}
	return verifyManifestExclusions(m.Target.Inputs, a, m.Limits, filtered, file != "" || redacted && inventoryLimited)
}

func validateSourcePins(a AppliedScope, t *target, r report, file string) error {
	var policy scanreceipt.FieldRead
	java := scanreceipt.JavaScope(a.Runners, file)
	for _, o := range t.Inputs {
		if !policy.Observe(o.Path, o.State, o.Roles, o.Digest) {
			return referenceError("invalid sensitive field policy read")
		}
		if !java.Observe(o.Path, o.State, o.Roles, o.Reason, o.Digest, o.Size) {
			return referenceError("invalid Java source read")
		}
	}
	if !policy.Matches(r.SensitiveFields) {
		return referenceError("sensitive fields disagree with recorded policy read")
	}
	for _, child := range t.RootChildren {
		if !java.Child("", child.Name, child.Type) {
			return referenceError("inconsistent Java directory inventory")
		}
	}
	for _, o := range t.Inputs {
		if len(o.Children) == 0 || !slices.Contains(o.Roles, "walk") {
			continue
		}
		for _, child := range o.Children {
			if !java.Child(o.Path, child.Name, child.Type) {
				return referenceError("inconsistent Java directory inventory")
			}
		}
	}
	for _, source := range r.Files {
		if !java.File(source.Span.File, source.Kind, source.SHA256, source.Span.StartByte, source.Span.EndByte) {
			return referenceError("invalid Java file pin")
		}
	}
	if !java.Matches() {
		return referenceError("Java runner disagrees with syntax reads")
	}
	for _, c := range r.Callables {
		d := c.Definition
		if !java.Callable(c.Language, d.Span.File, d.Kind, d.SHA256, d.Span.StartByte, d.Span.EndByte) {
			return referenceError("invalid Java callable pin")
		}
	}
	for _, e := range r.Entries {
		if !java.Entry(javaSite(e.Location), slices.Equal(a.Runners, []string{"java"})) {
			return referenceError("invalid Java entry pin")
		}
	}
	return nil
}

// validateExpectedScope checks the independent request's shape before comparing
// it with observed scope. Only the receipt supplies the evidence for that join.
func validateExpectedScope(s AppliedScope) error {
	if err := validateScopeShape(s); err != nil {
		return err
	}
	invalid := errors.New("invalid_schema: invalid expected scope")
	if !validManifestPolicy(s.ScopePolicy) {
		return invalid
	}
	for _, runner := range s.Runners {
		if !oneOf(runner, "java", "javascript", "php", "python") {
			return invalid
		}
	}
	for _, ids := range [][]string{s.EligibleEntries, s.SelectedEntries} {
		for _, id := range ids {
			if !validManifestEntryID(id) {
				return invalid
			}
		}
	}
	for idx, cut := range s.Exclusions {
		if (cut.Path == nil) == (cut.EntryID == nil) ||
			cut.Path != nil && (!safePath(*cut.Path) || !validManifestPathCutKind(cut.Stage, cut.Reason)) ||
			cut.EntryID != nil && (!validManifestEntryID(*cut.EntryID) || cut.Stage != "entry_selection" || cut.Reason != "entry_not_selected") ||
			idx > 0 && compareManifestExclusion(s.Exclusions[idx-1], cut) >= 0 {
			return invalid
		}
	}
	return nil
}

func validManifestPolicy(p ScopePolicy) bool {
	return (p.Entry == nil || safePath(*p.Entry)) &&
		(p.Route == nil || validManifestRoute(*p.Route)) &&
		(p.EntryKind == nil || validManifestEntryKind(*p.EntryKind)) &&
		(p.EntryID == nil || validManifestEntryID(*p.EntryID)) &&
		(p.ChecksSHA256 == nil && len(p.CheckIDs) == 0 || p.ChecksSHA256 != nil && isHex(*p.ChecksSHA256, 64)) &&
		validLoggingPins(p) && len(p.CheckIDs) <= 20 && manifestSafeSet(p.CheckIDs) && manifestSafeSet(p.OnlyFamilies) && manifestSafeSet(p.SkipFamilies) &&
		(len(p.OnlyFamilies) == 0 || len(p.SkipFamilies) == 0) &&
		p.DiscoverRoutes == (p.DiscoveryLimit != nil) &&
		(p.DiscoveryLimit == nil || *p.DiscoveryLimit >= 1 && *p.DiscoveryLimit <= 1000 &&
			p.Route == nil && p.EntryKind == nil && p.EntryID == nil && p.ChecksSHA256 == nil)
}

func manifestSafeSet(values []string) bool {
	if !sortedSet(values) {
		return false
	}
	for _, value := range values {
		if !safeLabel(value, 128) {
			return false
		}
	}
	return true
}

func validManifestEntryID(id string) bool { return safeLabel(id, 256) }

func validManifestEntryKind(kind string) bool {
	return oneOf(kind, "http", "graphql", "grpc", "browser", "function")
}

func validManifestRoute(route string) bool {
	return len(route) <= 256 && utf8.ValidString(route) && strings.HasPrefix(route, "/") &&
		!strings.HasPrefix(route, "//") && !strings.ContainsAny(route, "\\?#") &&
		!strings.ContainsFunc(route, func(r rune) bool { return r < ' ' || r == 127 })
}

func validateManifestRunners(a AppliedScope, entries []entry, file string) error {
	runners := a.Runners
	for _, runner := range runners {
		if !oneOf(runner, "java", "javascript", "php", "python") {
			return referenceError("unsupported applied runner")
		}
	}
	if file != "" {
		runner := manifestRunner(file)
		if runner == "java" && slices.ContainsFunc(a.Exclusions, func(c Exclusion) bool {
			return c.Stage == "runner" && c.Reason == "runner_unsupported" && str(c.Path) == file
		}) {
			runner = "javascript"
		} // Legacy writers treated Java as inventory only.
		if runner == "" {
			runner = "javascript"
		}
		if !slices.Equal(runners, []string{runner}) {
			return referenceError("runner contradicts registration scope")
		}
		return nil
	}
	if !slices.Contains(runners, "javascript") {
		return referenceError("base runner is missing")
	}
	for _, e := range entries {
		if runner := manifestRunner(e.Location.Span.File); runner != "" && !slices.Contains(runners, runner) {
			return referenceError("selected entry lacks its language runner")
		}
	}
	return nil
}

func manifestRunner(file string) string {
	switch strings.ToLower(path.Ext(file)) {
	case ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx", ".mts", ".cts", ".vue":
		return "javascript"
	case ".java":
		return "java"
	case ".py":
		return "python"
	case ".php", ".phtml":
		return "php"
	default:
		return ""
	}
}

type manifestPathCut struct{ stage, file, reason string }

func verifyManifestExclusions(inputs []inputObservation, a AppliedScope, limits []string, filtered, entryScope bool) error {
	expected := map[manifestPathCut]bool{}
	for _, o := range inputs {
		if o.State != "excluded" || o.Reason == nil {
			continue
		}
		explicit := false
		for _, role := range o.Roles {
			if oneOf(role, "walk", "registration", "runner", "source_store_probe") {
				expected[manifestPathCut{role, o.Path, *o.Reason}] = true
				explicit = true
			}
		}
		if !explicit {
			expected[manifestPathCut{"acquisition", o.Path, *o.Reason}] = true
		}
	}
	excluded := map[string]bool{}
	for j, x := range a.Exclusions {
		if (x.Path == nil) == (x.EntryID == nil) || j > 0 && compareManifestExclusion(a.Exclusions[j-1], x) >= 0 {
			return referenceError("invalid or unordered applied exclusions")
		}
		if x.EntryID != nil {
			_, eligible := slices.BinarySearch(a.EligibleEntries, *x.EntryID)
			_, selected := slices.BinarySearch(a.SelectedEntries, *x.EntryID)
			if !filtered || !eligible || selected || x.Stage != "entry_selection" || x.Reason != "entry_not_selected" {
				return referenceError("entry exclusion contradicts selected scope")
			}
			excluded[*x.EntryID] = true
			continue
		}
		key := manifestPathCut{x.Stage, *x.Path, x.Reason}
		if !expected[key] || !validManifestPathCut(key, a, limits, entryScope) {
			return referenceError("path cut lacks compatible recorded exclusion")
		}
		delete(expected, key)
	}
	if len(expected) != 0 || len(excluded)+len(a.SelectedEntries) != len(a.EligibleEntries) {
		return referenceError("scope omitted recorded exclusions")
	}
	return nil
}

func compareManifestExclusion(a, b Exclusion) int {
	return cmp.Or(cmp.Compare(a.Stage, b.Stage), cmp.Compare(str(a.Path), str(b.Path)),
		cmp.Compare(str(a.EntryID), str(b.EntryID)), cmp.Compare(a.Reason, b.Reason))
}

func validManifestPathCut(c manifestPathCut, a AppliedScope, limits []string, entryScope bool) bool {
	if !safePath(c.file) || !validManifestPathCutKind(c.stage, c.reason) {
		return false
	}
	limit := ""
	switch c.reason {
	case "skipped_directory":
		if c.file != ".git" {
			limit = "directory_inventory_unrecorded"
		}
	case "config_list_limit":
		limit = "walk_config_truncated"
	case "deploy_list_limit":
		limit = "walk_deploy_truncated"
	case "store_package_already_found":
		limit = "source_probe_truncated"
	case "artifact_size_limit", "tsconfig_depth_limit", "file_type_or_size", "bounded_text_read":
		limit = c.reason
	}
	if limit != "" && !slices.Contains(limits, limit) {
		return false
	}
	switch c.stage {
	case "registration":
		return entryScope && str(a.Entry) != c.file
	case "runner":
		if c.reason == "runner_unsupported" {
			return strings.EqualFold(path.Ext(c.file), ".go") || manifestRunner(c.file) == "java" && !slices.Contains(a.Runners, "java")
		}
		runner := manifestRunner(c.file)
		return entryScope && runner != "" && !slices.Contains(a.Runners, runner)
	case "source_store_probe":
		return manifestRunner(c.file) == "javascript" && slices.Contains(a.Runners, "javascript")
	default:
		return true
	}
}

func validManifestPathCutKind(stage, reason string) bool {
	switch stage {
	case "walk":
		return oneOf(reason, "symlink", "nonregular_file", "artifact_size_limit", "skipped_directory", "config_list_limit", "deploy_list_limit")
	case "registration":
		return reason == "entry_not_selected"
	case "runner":
		return oneOf(reason, "runner_unsupported", "runner_not_selected")
	case "source_store_probe":
		return reason == "store_package_already_found"
	case "acquisition":
		return oneOf(reason, "outside_root", "input_path_outside_root", "file_type_or_size", "bounded_text_read",
			"next_config_exclude", "tsconfig_depth_limit", "symfony_cache", "skipped_directory", "symlink", "nonregular_file")
	default:
		return false
	}
}
