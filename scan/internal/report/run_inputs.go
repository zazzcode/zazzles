package report

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanreceipt"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

func validateInputsProfile(m analysis.RunManifest, references bool) error {
	if m.Target == nil || m.Scope == nil {
		return runFormat("invalid_schema", "inputs profile requires target and scope")
	}
	covered := m.Profile == analysis.RunCoverageProfile
	if covered && (m.Coverage == nil || m.Judgment == nil || m.Claims == nil) {
		return runFormat("invalid_schema", "coverage profile requires coverage, judgment, and claims")
	}
	if !covered && (m.Coverage != nil || m.Judgment != nil || m.Claims != nil) {
		return runFormat("invalid_schema", "inputs profile requires unrecorded coverage, judgment, and claims")
	}
	if !safeRunSet(m.Limits, func(v string) bool { return analysis.SafeInputLabel(v, 128) }) ||
		hasRunLimit(m.Limits, "inputs_unrecorded") || covered && hasRunLimit(m.Limits, "coverage_unrecorded") {
		return runFormat("invalid_schema", "inputs profile limits invalid")
	}
	for _, code := range reportRunLimits(m.Producer) {
		if code != "inputs_unrecorded" && !(covered && code == "coverage_unrecorded") && !slices.Contains(m.Limits, code) {
			return runFormat("invalid_schema", "required producer or coverage limit absent")
		}
	}
	for _, v := range []struct {
		field *string
		code  string
	}{
		{m.Producer.BinarySHA256, "binary_sha256_unknown"}, {m.Producer.BuildRevision, "build_revision_unknown"}, {m.Producer.ScannerVersion, "scanner_version_unknown"},
	} {
		if v.field != nil && slices.Contains(m.Limits, v.code) {
			return runFormat("invalid_schema", "spurious producer limit")
		}
	}
	if err := validateRunTarget(*m.Target, m.Scope.Applied.Entry, m.Limits, references); err != nil {
		return err
	}
	if err := validateRunInputScope(*m.Scope, references); err != nil {
		return err
	}
	if references {
		return validateRunPathExclusions(*m.Scope, m.Target.Inputs, m.Limits)
	}
	return nil
}

func hasRunLimit(limits []string, label string) bool {
	_, found := slices.BinarySearch(limits, label)
	return found
}

func validateRunTarget(t analysis.RunTarget, entry *string, limits []string, references bool) error {
	if t.RepositoryID != nil && !analysis.SafeInputLabel(*t.RepositoryID, 128) ||
		t.Inputs == nil || !runDigestValid(t.InputsSHA256) {
		return runFormat("invalid_schema", "invalid target identity or input inventory")
	}
	combined := analysis.TargetState{Revision: t.Revision, Tree: t.Tree, ObjectFormat: t.ObjectFormat, Worktree: t.Worktree}
	for _, state := range []analysis.TargetState{combined, t.Before, t.After} {
		if !validRunTargetState(state) {
			return runFormat("invalid_schema", "invalid passive target observation")
		}
	}
	if (t.RepositoryID == nil) != hasRunLimit(limits, "repository_id_unrecorded") {
		return runFormat("invalid_schema", "repository declaration and its limit disagree")
	}
	if (missingRunPins(combined) || missingRunPins(t.Before) || missingRunPins(t.After)) && !hasRunLimit(limits, "git_observation_unavailable") {
		return runFormat("invalid_schema", "unavailable Git pins lack their limit")
	}
	for _, state := range []struct{ value, reason string }{
		{"unknown", "worktree_unrecorded"}, {"dirty", "uncommitted_worktree"}, {"changed", "git_target_changed"},
	} {
		if t.Worktree == state.value && !hasRunLimit(limits, state.reason) {
			return runFormat("invalid_schema", "worktree observation lacks its limit")
		}
	}
	if t.RootChildren == nil && !hasRunLimit(limits, "directory_inventory_unrecorded") || t.RootChildren != nil && !validInputDirectory(t.RootChildren) {
		return runFormat("invalid_schema", "invalid root directory observation")
	}
	typedChanged := !sameRunTargetPins(t.Before, t.After)
	if references && (typedChanged && t.Worktree != "changed" || !sameRunTargetPins(combined, t.After)) {
		return runFormat("invalid_reference", "target state disagrees with passive observations")
	}
	changed := false
	var previousPath string
	var priorProbe, priorMaterial analysis.InputObservation
	keys := map[string]bool{}
	for i, o := range t.Inputs {
		if !validInputObservation(o) {
			return runFormat("invalid_schema", "invalid target input observation")
		}
		key := inputCoreKey(o)
		if keys[key] || i > 0 && analysis.CompareInputObservations(t.Inputs[i-1], o) >= 0 {
			return runFormat("invalid_schema", "target input observations must be ordered and distinct")
		}
		keys[key] = true
		switch o.State {
		case "changed", "unreadable", "partial":
			if !hasRunLimit(limits, "input_"+o.State) {
				return runFormat("invalid_schema", "incomplete input observation lacks its limit")
			}
		}
		if o.State == "excluded" {
			continue
		}
		if previousPath != o.Path {
			priorProbe, priorMaterial = analysis.InputObservation{}, analysis.InputObservation{}
			previousPath = o.Path
		}
		if o.State == "changed" ||
			priorProbe.Path != "" && analysis.InputObservationsConflict(priorProbe, o) ||
			priorMaterial.Path != "" && analysis.InputObservationsConflict(priorMaterial, o) {
			changed = true
		}
		if analysis.IsInputTypeProbe(o) {
			priorProbe = o
		} else {
			priorMaterial = o
		}
	}
	if !references {
		return nil
	}
	if changed && (t.Worktree != "changed" || !hasRunLimit(limits, "input_changed")) {
		return runFormat("invalid_reference", "changed input inventory lacks its limiting state")
	}
	if (t.Before.Worktree == "dirty" || t.After.Worktree == "dirty") && t.Worktree != "dirty" && t.Worktree != "changed" ||
		(t.Before.Worktree == "changed" || t.After.Worktree == "changed") && t.Worktree != "changed" {
		return runFormat("invalid_reference", "worktree state discards a recorded dirty or changed observation")
	}
	if t.Worktree == "clean" && (!eligibleCleanStage(t.Before) || !eligibleCleanStage(t.After) || !cleanRunLimits(limits, entry, t.Inputs)) {
		return runFormat("invalid_reference", "clean worktree contradicts passive observations or limits")
	}
	if analysis.InputDigest(t.Inputs) != t.InputsSHA256 {
		return runFormat("invalid_reference", "inputs_sha256 differs from the recorded full-read subset")
	}
	return nil
}

func missingRunPins(s analysis.TargetState) bool {
	return s.Revision == nil || s.Tree == nil || s.ObjectFormat == nil
}

func eligibleCleanStage(s analysis.TargetState) bool {
	return s.Worktree == "clean" || s.Worktree == "unknown"
}

func cleanRunLimits(limits []string, entry *string, inputs []analysis.InputObservation) bool {
	for _, reason := range limits {
		switch reason {
		case "binary_sha256_unknown", "build_revision_unknown", "scanner_version_unknown", "coverage_unrecorded", "repository_id_unrecorded":
		case "entry_inventory_unrecorded":
			if entry == nil || !analysis.CompleteRegistrationInputReads(*entry, inputs) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func inputCoreKey(o analysis.InputObservation) string {
	o.Roles = nil
	data, _ := json.Marshal(o)
	return string(data)
}

func validRunTargetState(s analysis.TargetState) bool {
	switch s.Worktree {
	case "clean", "dirty", "unknown", "changed":
	default:
		return false
	}
	if s.ObjectFormat == nil {
		return s.Revision == nil && s.Tree == nil && (s.Worktree == "unknown" || s.Worktree == "changed")
	}
	n := 0
	switch *s.ObjectFormat {
	case "sha1":
		n = 40
	case "sha256":
		n = 64
	}
	if n == 0 {
		return false
	}
	for _, id := range []*string{s.Revision, s.Tree} {
		if id == nil {
			if s.Worktree == "clean" {
				return false
			}
			continue
		}
		if len(*id) != n || strings.Trim(*id, "0123456789abcdef") != "" {
			return false
		}
	}
	return true
}

func sameRunTargetPins(a, b analysis.TargetState) bool {
	return ptrEqual(a.Revision, b.Revision) && ptrEqual(a.Tree, b.Tree) && ptrEqual(a.ObjectFormat, b.ObjectFormat)
}

func ptrEqual[T comparable](a, b *T) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

func validInputObservation(o analysis.InputObservation) bool {
	if !analysis.SafeInputPath(o.Path) || len(o.Roles) == 0 ||
		!safeRunSet(o.Roles, func(s string) bool { return analysis.SafeInputLabel(s, 128) }) {
		return false
	}
	hasBytes := o.Bytes != nil && o.SHA256 != nil && *o.Bytes >= 0 && runDigestValid(*o.SHA256)
	if (o.Bytes != nil || o.SHA256 != nil) && !hasBytes {
		return false
	}
	switch o.State {
	case "read":
		return o.Reason == nil && (hasBytes && o.Children == nil || !hasBytes && o.Children != nil && validInputDirectory(o.Children))
	case "missing", "unreadable", "partial", "excluded":
		return !hasBytes && o.Children == nil && validInputReason(o.Reason)
	case "changed":
		return o.Children == nil && validInputReason(o.Reason)
	default:
		return false
	}
}

func validInputReason(reason *string) bool {
	return reason != nil && analysis.SafeInputLabel(*reason, 128)
}

func validInputDirectory(entries []analysis.InputDirectoryEntry) bool {
	for i, e := range entries {
		if !analysis.SafeInputPath(e.Name) || strings.Contains(e.Name, "/") || i > 0 && entries[i-1].Name >= e.Name {
			return false
		}
		switch e.Type {
		case "file", "directory", "symlink", "other":
		default:
			return false
		}
	}
	return true
}

func validateRunInputScope(s analysis.RunScope, references bool) error {
	a := s.Applied
	effective := analysis.RunSelectors{
		Entry: a.Entry, Route: a.Route, EntryKind: a.EntryKind, EntryID: a.EntryID, ChecksSHA256: a.ChecksSHA256, CheckIDs: a.CheckIDs, LoggingPrivacy: a.LoggingPrivacy,
		OnlyFamilies: a.OnlyFamilies, SkipFamilies: a.SkipFamilies, DiscoverRoutes: a.DiscoverRoutes, DiscoveryLimit: a.DiscoveryLimit,
	}
	if !validRunSelectors(s.Requested) || !validRunSelectors(effective) || !runDigestValid(s.RequestedSHA256) ||
		!safeRunSet(a.Runners, func(v string) bool { return v == "javascript" || v == "python" || v == "php" || v == "java" }) ||
		!safeRunSet(a.EligibleEntries, validRunEntryID) || !safeRunSet(a.SelectedEntries, validRunEntryID) || a.Exclusions == nil {
		return runFormat("invalid_schema", "invalid effective scope")
	}
	for i, e := range a.Exclusions {
		if e.Stage == "" || !analysis.SafeInputLabel(e.Stage, 128) || !analysis.SafeInputLabel(e.Reason, 128) ||
			(e.Path == nil) == (e.EntryID == nil) || e.Path != nil && !analysis.SafeInputPath(*e.Path) ||
			e.EntryID != nil && !validRunEntryID(*e.EntryID) || i > 0 && analysis.CompareInputExclusions(a.Exclusions[i-1], e) >= 0 {
			return runFormat("invalid_schema", "invalid or unordered effective scope exclusion")
		}
	}
	if !references {
		return nil
	}
	if analysis.RunSelectorsDigest(s.Requested) != s.RequestedSHA256 {
		return runFormat("invalid_reference", "requested_sha256 differs from requested selectors")
	}
	if !ptrEqual(a.Entry, s.Requested.Entry) || !ptrEqual(a.Route, s.Requested.Route) || !ptrEqual(a.EntryKind, s.Requested.EntryKind) ||
		!ptrEqual(a.EntryID, s.Requested.EntryID) || !ptrEqual(a.ChecksSHA256, s.Requested.ChecksSHA256) || !slices.Equal(a.CheckIDs, s.Requested.CheckIDs) ||
		!slices.Equal(a.LoggingPrivacy, s.Requested.LoggingPrivacy) ||
		a.DiscoverRoutes != s.Requested.DiscoverRoutes || !ptrEqual(a.DiscoveryLimit, s.Requested.DiscoveryLimit) {
		return runFormat("invalid_reference", "applied selectors disagree with recorded declarations")
	}
	if len(s.Requested.OnlyFamilies) > 0 && !slices.Equal(a.OnlyFamilies, s.Requested.OnlyFamilies) ||
		len(s.Requested.SkipFamilies) > 0 && !slices.Equal(a.SkipFamilies, s.Requested.SkipFamilies) {
		return runFormat("invalid_reference", "applied family selection contradicts explicit declaration")
	}
	if a.DiscoverRoutes && (a.Route != nil || a.EntryKind != nil || a.EntryID != nil || a.ChecksSHA256 != nil) {
		return runFormat("invalid_reference", "route discovery contradicts entry filters or checks")
	}
	eligible := map[string]bool{}
	for _, id := range a.EligibleEntries {
		eligible[id] = true
	}
	selected := map[string]bool{}
	for _, id := range a.SelectedEntries {
		if !eligible[id] {
			return runFormat("invalid_reference", "selected entry absent from eligible entries")
		}
		selected[id] = true
	}
	excluded := map[string]bool{}
	for _, cut := range a.Exclusions {
		if cut.Stage != "entry_selection" {
			continue
		}
		if cut.EntryID == nil || cut.Reason != "entry_not_selected" || !eligible[*cut.EntryID] || selected[*cut.EntryID] {
			return runFormat("invalid_reference", "entry exclusion disagrees with selected and eligible entries")
		}
		excluded[*cut.EntryID] = true
	}
	if len(excluded)+len(selected) != len(eligible) {
		return runFormat("invalid_reference", "eligible entry omitted from selection and exclusions")
	}

	return nil
}

func validateRunPathExclusions(scope analysis.RunScope, inputs []analysis.InputObservation, limits []string) error {
	type pathCut struct{ stage, path, reason string }
	expected := map[pathCut]bool{}
	selectedFile := ""
	if scope.Applied.Entry != nil {
		selectedFile = *scope.Applied.Entry
	}
	entryScoped := selectedFile != "" || hasRunLimit(limits, "entry_inventory_unrecorded") && hasRunLimit(limits, "scope_value_redacted")
	for _, cut := range analysis.RunInputPathExclusions(inputs) {
		limit := analysis.InputPathCutLimit(*cut.Path, cut.Reason)
		if limit != "" && !hasRunLimit(limits, limit) ||
			!validRunPathCut(cut, scope.Applied.Runners, selectedFile, entryScoped) {
			return runFormat("invalid_reference", "path exclusion contradicts recorded acquisition scope")
		}
		expected[pathCut{cut.Stage, *cut.Path, cut.Reason}] = true
	}
	for _, cut := range scope.Applied.Exclusions {
		if cut.EntryID != nil && cut.Stage == "entry_selection" {
			continue
		}
		if cut.Path == nil {
			return runFormat("invalid_reference", "scope exclusion lacks a recorded path")
		}
		key := pathCut{cut.Stage, *cut.Path, cut.Reason}
		if !expected[key] {
			return runFormat("invalid_reference", "scope path exclusion lacks its matching input observation")
		}
		delete(expected, key)
	}
	if len(expected) != 0 {
		return runFormat("invalid_reference", "excluded input observation lacks its scope path exclusion")
	}
	return nil
}

func validRunPathCut(cut analysis.InputExclusion, runners []string, selectedFile string, entryScoped bool) bool {
	path := *cut.Path
	switch cut.Stage {
	case "walk":
		switch cut.Reason {
		case "symlink", "nonregular_file", "artifact_size_limit", "skipped_directory", "config_list_limit", "deploy_list_limit":
			return true
		}
	case "registration":
		return cut.Reason == "entry_not_selected" && entryScoped && selectedFile != path
	case "runner":
		language, _ := lang.Detect(path)
		if cut.Reason == "runner_unsupported" {
			return language == lang.Go || language == lang.Java && !slices.Contains(runners, "java")
		}
		runner := analysis.InputRunner(language)
		return cut.Reason == "runner_not_selected" && entryScoped && runner != "" && !slices.Contains(runners, runner)
	case "source_store_probe":
		return cut.Reason == "store_package_already_found" && inputRunner(path) == "javascript" &&
			slices.Contains(runners, "javascript")
	case "acquisition":
		switch cut.Reason {
		case "entry_not_selected", "runner_not_selected", "runner_unsupported", "store_package_already_found":
			return false
		default:
			return true
		}
	}
	return false
}

func validRunEntryID(s string) bool { return analysis.SafeInputLabel(s, 256) }

func validRunSelectors(s analysis.RunSelectors) bool {
	if s.Entry != nil && !analysis.SafeInputPath(*s.Entry) || s.Route != nil && !analysis.SafeInputRoute(*s.Route) ||
		s.EntryID != nil && !validRunEntryID(*s.EntryID) || s.EntryKind != nil && !analysis.KnownEntryKind(*s.EntryKind) ||
		s.ChecksSHA256 != nil && !runDigestValid(*s.ChecksSHA256) || s.ChecksSHA256 == nil && len(s.CheckIDs) > 0 ||
		len(s.CheckIDs) > 20 || !safeRunSet(s.CheckIDs, func(x string) bool { return analysis.SafeInputLabel(x, 128) }) ||
		!analysis.ValidLoggingCheckPins(s.CheckIDs, s.LoggingPrivacy) ||
		!safeRunSet(s.OnlyFamilies, analysispacks.ValidCLIFamily) ||
		!safeRunSet(s.SkipFamilies, analysispacks.ValidCLIFamily) || len(s.OnlyFamilies) > 0 && len(s.SkipFamilies) > 0 {
		return false
	}
	return s.DiscoverRoutes == (s.DiscoveryLimit != nil) && (s.DiscoveryLimit == nil || *s.DiscoveryLimit >= 1 && *s.DiscoveryLimit <= 1000)
}

func safeRunSet(values []string, valid func(string) bool) bool {
	if values == nil {
		return false
	}
	for i, v := range values {
		if !valid(v) || i > 0 && values[i-1] >= v {
			return false
		}
	}
	return true
}

func validateInputFindings(m analysis.RunManifest, saved *analysis.AnalysisReport) error {
	if m.Profile != analysis.RunInputsProfile && m.Profile != analysis.RunCoverageProfile {
		return nil
	}
	if err := validateInputsProfile(m, true); err != nil {
		return err
	}
	if err := validateSavedInputScope(m.Scope.Applied, saved, m.Limits); err != nil {
		return err
	}
	entry := ""
	if saved.SelectedScope != nil {
		entry = filepath.ToSlash(filepath.Clean(saved.SelectedScope.RegistrationFile))
		if entry == "." {
			entry = ""
		}
	}
	var policy scanreceipt.FieldRead
	java := scanreceipt.JavaScope(m.Scope.Applied.Runners, entry)
	for _, o := range m.Target.Inputs {
		if !policy.Observe(o.Path, o.State, o.Roles, o.SHA256) {
			return runFormat("invalid_reference", "invalid sensitive field policy read")
		}
		if !java.Observe(o.Path, o.State, o.Roles, o.Reason, o.SHA256, o.Bytes) {
			return runFormat("invalid_reference", "invalid Java source read")
		}
	}
	if !policy.Matches(saved.SensitiveFields) {
		return runFormat("invalid_reference", "sensitive fields disagree with recorded policy read")
	}
	for _, child := range m.Target.RootChildren {
		if !java.Child("", child.Name, child.Type) {
			return runFormat("invalid_reference", "inconsistent Java directory inventory")
		}
	}
	for _, o := range m.Target.Inputs {
		if len(o.Children) == 0 || !slices.Contains(o.Roles, "walk") {
			continue
		}
		for _, child := range o.Children {
			if !java.Child(o.Path, child.Name, child.Type) {
				return runFormat("invalid_reference", "inconsistent Java directory inventory")
			}
		}
	}
	for _, source := range saved.Files {
		if !java.File(source.Span.File, source.Kind, source.SHA256, source.Span.StartByte, source.Span.EndByte) {
			return runFormat("invalid_reference", "invalid Java file pin")
		}
	}
	if !java.Matches() {
		return runFormat("invalid_reference", "Java runner disagrees with syntax reads")
	}
	for _, c := range saved.Callables {
		d := c.Definition
		if !java.Callable(c.Language, d.Span.File, d.Kind, d.SHA256, d.Span.StartByte, d.Span.EndByte) {
			return runFormat("invalid_reference", "invalid Java callable pin")
		}
	}
	for _, e := range saved.Entries {
		site := e.Location
		if !java.Entry(scanreceipt.Site{Kind: site.Kind, File: site.Span.File, Digest: site.SHA256, Start: site.Span.StartByte, End: site.Span.EndByte}, slices.Equal(m.Scope.Applied.Runners, []string{"java"})) {
			return runFormat("invalid_reference", "invalid Java entry pin")
		}
	}
	return validateSavedInputInventory(*m.Target, m.Limits, saved.Files)
}

func validateSavedInputScope(applied analysis.AppliedRunScope, saved *analysis.AnalysisReport, limits []string) error {
	redacted := hasRunLimit(limits, "scope_value_redacted")
	var scope analysis.EntrySelection
	if saved.SelectedScope != nil {
		scope = *saved.SelectedScope
	}
	for _, selector := range []struct {
		declared *string
		recorded string
		valid    func(string) bool
	}{
		{applied.Entry, scope.RegistrationFile, analysis.SafeInputPath},
		{applied.Route, scope.Route, analysis.SafeInputRoute},
		{applied.EntryKind, scope.Kind, analysis.KnownEntryKind},
		{applied.EntryID, scope.ID, validRunEntryID},
	} {
		if !matchesSavedSelector(selector.declared, selector.recorded, selector.valid, redacted) {
			return runFormat("invalid_reference", "applied entry selectors disagree with bound findings")
		}
	}
	if saved.SelectedRoute != scope.Route {
		return runFormat("invalid_reference", "selected route disagrees with bound entry scope")
	}

	// Final entry filtering uses registration locations as well as entry locations.
	// Entry-file-only runs are selected earlier by the language runner.
	filtered := scope.Route != "" || scope.Kind != "" || scope.ID != ""
	registration := make(map[string]bool)
	if filtered && scope.RegistrationFile != "" {
		for _, reg := range saved.Registrations {
			if reg.Origin.Span.File == scope.RegistrationFile {
				registration[reg.EntryID] = true
			}
		}
	}
	ids := make([]string, 0, len(saved.Entries))
	entryIDs := make(map[string]bool, len(saved.Entries))
	entryFile := filepath.ToSlash(filepath.Clean(scope.RegistrationFile))
	if !filtered && !slices.Equal(applied.EligibleEntries, applied.SelectedEntries) {
		return runFormat("invalid_reference", "eligible entries were excluded without a final entry filter")
	}
	if entryFile != "." && !hasRunLimit(limits, "entry_inventory_unrecorded") {
		return runFormat("invalid_reference", "early entry file selection lacks its inventory limit")
	}
	if applied.DiscoverRoutes && (filtered || applied.ChecksSHA256 != nil) || !applied.DiscoverRoutes && len(saved.Discovery) > 0 {
		return runFormat("invalid_reference", "route discovery disagrees with bound findings scope")
	}
	if !sameSavedFamilySet(applied.OnlyFamilies, saved.OnlyFamilies) || !sameSavedFamilySet(applied.SkipFamilies, saved.SkippedFamilies) {
		return runFormat("invalid_reference", "applied analyzer families disagree with bound findings")
	}
	for _, entry := range saved.Entries {
		if filtered && !matchesSavedEntry(scope, entry, registration[entry.ID]) {
			return runFormat("invalid_reference", "selected entry contradicts its bound selectors")
		}
		if entryFile == "." {
			if runner := inputRunner(entry.Location.Span.File); runner != "" && !slices.Contains(applied.Runners, runner) {
				return runFormat("invalid_reference", "selected entry lacks its language runner")
			}
		}
		ids = append(ids, entry.ID)
		entryIDs[entry.ID] = true
	}
	slices.Sort(ids)
	if !slices.Equal(ids, applied.SelectedEntries) {
		return runFormat("invalid_reference", "selected entries differ from the bound findings catalog")
	}

	if entryFile != "." {
		runner := inputRunner(entryFile)
		if runner == "java" && slices.ContainsFunc(applied.Exclusions, func(c analysis.InputExclusion) bool {
			return c.Stage == "runner" && c.Reason == "runner_unsupported" && c.Path != nil && *c.Path == entryFile
		}) {
			runner = "javascript"
		} // Legacy writers treated Java as inventory only.
		if runner == "" {
			runner = "javascript"
		}
		if len(applied.Runners) != 1 || applied.Runners[0] != runner {
			return runFormat("invalid_reference", "recorded runners disagree with entry file selection")
		}
	} else if !slices.Contains(applied.Runners, "javascript") {
		return runFormat("invalid_reference", "base language runner missing")
	}
	for _, match := range saved.CheckMatches {
		if !entryIDs[match.EntryID] || applied.ChecksSHA256 == nil ||
			(!hasRunLimit(applied.CheckIDs, match.CheckID) && (!redacted || analysis.SafeInputLabel(match.CheckID, 128))) {
			return runFormat("invalid_reference", "check match lacks its declared check or selected entry")
		}
	}
	return nil
}

func matchesSavedSelector(declared *string, recorded string, valid func(string) bool, redacted bool) bool {
	if recorded == "" {
		return declared == nil
	}
	if !valid(recorded) {
		return declared == nil && redacted
	}
	return declared != nil && *declared == recorded
}

func matchesSavedEntry(scope analysis.EntrySelection, entry analysis.EntryPoint, registered bool) bool {
	return (scope.Kind == "" || scope.Kind == entry.Kind) && (scope.ID == "" || scope.ID == entry.ID) &&
		(scope.Route == "" || entry.Kind == "http" && entry.HTTP != nil && entry.HTTP.Path == scope.Route) &&
		(scope.RegistrationFile == "" || registered || entry.Location.Span.File == scope.RegistrationFile ||
			entry.HTTP != nil && entry.HTTP.Framework == "symfony" && entry.HTTP.SourcePath == scope.RegistrationFile)
}

func inputRunner(file string) string {
	language, _ := lang.Detect(file)
	return analysis.InputRunner(language)
}

func sameSavedFamilySet(applied, saved []string) bool {
	normalized := slices.Clone(saved)
	slices.Sort(normalized)
	return slices.Equal(applied, slices.Compact(normalized))
}

func validateSavedInputInventory(target analysis.RunTarget, limits []string, files []analysis.Evidence) error {
	clean := target.Worktree == "clean"
	type inputPin struct{ path, digest string }
	reads := make(map[inputPin]int64)
	for _, observation := range target.Inputs {
		if observation.SHA256 != nil {
			key := inputPin{observation.Path, *observation.SHA256}
			if prior, ok := reads[key]; ok && prior != *observation.Bytes {
				return runFormat("invalid_reference", "one file digest has conflicting recorded sizes")
			}
			reads[key] = *observation.Bytes
		}
	}
	for _, file := range files {
		if file.SHA256 == "" || file.Span.File == "" {
			continue // An unpinned findings row cannot attest to a whole-file read.
		}
		if !analysis.SafeInputPath(file.Span.File) && !clean && hasRunLimit(limits, "input_path_redacted") {
			continue
		}
		size, ok := reads[inputPin{file.Span.File, file.SHA256}]
		// The digest pins all source bytes. A root node starting after trivia
		// can still establish a lower size bound.
		end := int64(file.Span.EndByte)
		if !ok || size < end || file.Span.StartByte == 0 && size != end {
			return runFormat("invalid_reference", "findings file evidence disagrees with the input receipt")
		}
	}
	if clean && !completeCleanInputMembership(target) {
		return runFormat("invalid_reference", "clean worktree lacks its observed directory membership")
	}
	return nil
}

func completeCleanInputMembership(target analysis.RunTarget) bool {
	type listing struct {
		children []analysis.InputDirectoryEntry
		matched  int
	}
	directories := map[string]*listing{"": {children: target.RootChildren}}
	for _, observation := range target.Inputs {
		if observation.State == "excluded" && observation.Path != ".git" && *observation.Reason == "skipped_directory" {
			return false
		}
		if observation.Children != nil {
			directories[observation.Path] = &listing{children: observation.Children}
		}
	}
	for _, observation := range target.Inputs {
		if observation.State != "read" {
			continue
		}
		parent, name := "", observation.Path
		if i := strings.LastIndexByte(observation.Path, '/'); i >= 0 {
			parent, name = observation.Path[:i], observation.Path[i+1:]
		}
		kind := "file"
		if observation.Children != nil {
			kind = "directory"
		}
		dir := directories[parent]
		if dir == nil {
			return false
		}
		i, ok := slices.BinarySearchFunc(dir.children, name, compareInputChild)
		if !ok || dir.children[i].Type != kind || observation.Path == ".git" {
			return false
		}
		dir.matched++
	}
	for path, dir := range directories {
		expected := len(dir.children)
		if path == "" {
			if _, git := slices.BinarySearchFunc(dir.children, ".git", compareInputChild); git {
				expected--
			}
		}
		if dir.matched != expected {
			return false
		}
	}
	return true
}

func compareInputChild(entry analysis.InputDirectoryEntry, name string) int {
	return strings.Compare(entry.Name, name)
}
