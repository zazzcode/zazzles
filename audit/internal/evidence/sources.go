package evidence

import (
	"slices"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	roleDetector   = "detector"
	roleEnrichment = "enrichment"
	rolePublisher  = "publisher"
	// sourceDetector names the project's native detector in a source row.
	sourceDetector = "detector"
)

// detectorFeeds names the advisory feed behind each detector tool.
var detectorFeeds = map[string]string{
	"npm": "npm-registry-advisories", "pnpm": "pnpm-registry-advisories", "pip-audit": "pypi-advisories-via-pip-audit",
	"osv-scanner": "osv-via-osv-scanner", "composer": "packagist-advisories",
}

// enrichmentFeeds names the feed behind each enrichment source, in report order.
var enrichmentFeeds = map[string]string{"osv": "osv-api", "nvd": "nvd-api", "kev": "kev-catalog", "epss": "epss-api"}

// passScopes are the detector pass scopes a run of the given scope requests.
func passScopes(scope string) []string {
	if scope == "prod" {
		return []string{"prod"}
	}
	return []string{"all", "prod"}
}

// acceptedExit reports whether a pass exit is one normalization accepts (external mode
// records -2 for a supplied output).
func acceptedExit(exit int) bool { return exit == 0 || exit == 1 || exit == -2 }

func (p Pass) accepted() bool { return p.Reason == "" && acceptedExit(p.Exit) }

func (p Pass) rejection() verdict {
	if p.Reason != "" {
		return classify(p.Reason)
	}
	return verdict{stateFailed, "exit_code", stepRerunSource}
}

// sourceBuilder derives the source rows of one bundle.
type sourceBuilder struct {
	in        Input
	generated string
}

// detector is the verdict of project i's detector for one pass scope.
func (s sourceBuilder) detector(i int, scope string) verdict {
	p := s.in.Findings.Projects[i]
	if v, ok := projectStatus(p.Status); ok {
		return v
	}
	if suppliesRecords(p) {
		if s.unstable() {
			return verdict{stateStale, "inputs_unstable", stepRecapture}
		}
		if slices.ContainsFunc(p.PythonInputs, func(input model.PythonInput) bool { return input.Status != "audited" && input.Status != "partial" }) {
			return verdict{statePartial, "python_input_failed", stepRerunSource}
		}
		if slices.ContainsFunc(p.PythonInputs, func(input model.PythonInput) bool { return input.Status == "partial" }) {
			return verdict{statePartial, "python_lines_not_audited", stepProvideInput}
		}
		if len(scopeLibraries(model.ToolLibraries(p.Libraries), scope)) > 0 {
			return verdict{stateMatches, "", ""}
		}
		return verdict{stateNoMatches, "", ""}
	}
	if own, ok := s.pass(i, scope); ok && !own.accepted() {
		return own.rejection()
	}
	if scope == "all" {
		all, okAll := s.pass(i, "all")
		prod, okProd := s.pass(i, "prod")
		if okAll && all.accepted() && okProd && !prod.accepted() {
			return verdict{statePartial, "production_pass_not_accepted", stepRerunSource}
		}
	}
	return classify(p.Reason)
}

// suppliesRecords reports whether a project's detector supplied its records: an audited project,
// or a Python project normalization marked failed because of some inputs or lines while at least
// one input was audited, in full or in part. Those records stand and the detector is partial.
func suppliesRecords(p model.Project) bool {
	audited := func(input model.PythonInput) bool { return input.Status == "audited" }
	notAudited := func(input model.PythonInput) bool { return !audited(input) }
	partial := func(input model.PythonInput) bool { return input.Status == "partial" }
	return p.Status == "audited" || p.Status == "failed" && (slices.ContainsFunc(p.PythonInputs, partial) ||
		slices.ContainsFunc(p.PythonInputs, audited) && slices.ContainsFunc(p.PythonInputs, notAudited))
}

func (s sourceBuilder) unstable() bool {
	return s.in.Run != nil && s.in.Run.Capture != nil && !s.in.Run.Capture.InputsStable
}

// pass returns project i's saved pass of one scope.
func (s sourceBuilder) pass(i int, scope string) (Pass, bool) {
	if s.in.Run == nil || i >= len(s.in.Run.Projects) {
		return Pass{}, false
	}
	for _, p := range s.in.Run.Projects[i].Passes {
		if p.Scope == scope {
			return p, true
		}
	}
	return Pass{}, false
}

// scopeLibraries keeps the libraries a pass scope covers: every library for all, else those of
// that scope.
func scopeLibraries(libraries []model.Library, scope string) []model.Library {
	var out []model.Library
	for _, l := range libraries {
		if len(l.Advisories) > 0 && (scope == "all" || l.Scope == scope) {
			out = append(out, l)
		}
	}
	return out
}

// rows lists every source row of the selected projects.
func (s sourceBuilder) rows(selected []int) []SourceRow {
	var rows []SourceRow
	sources := s.in.Findings.Run.EffectiveAdvisoryOptions().Sources
	for _, i := range selected {
		p := s.in.Findings.Projects[i]
		for _, scope := range passScopes(s.in.Findings.Scope) {
			detector := s.detector(i, scope)
			rows = append(rows, s.detectorRow(i, scope, detector))
			for _, source := range sources {
				rows = append(rows, s.enrichmentRow(p, scope, source, detector))
			}
			if check := s.in.Findings.PublisherAdvisories; check != nil {
				rows = append(rows, s.publisherRow(p, scope, *check))
			}
		}
	}
	return rows
}

func (s sourceBuilder) detectorRow(i int, scope string, v verdict) SourceRow {
	p := s.in.Findings.Projects[i]
	row := s.row(p.Dir, scope, sourceDetector, roleDetector, v)
	if version := p.Tool.Version; version != "" && version != "unknown" {
		row.ToolVersion = &version
	}
	row.Feed.Identity = detectorFeeds[p.Tool.Name]
	if row.Feed.Identity == "" {
		row.Feed.Identity = p.Tool.Name
	}
	if c := s.in.Run; c != nil && c.Capture != nil && c.Capture.FeedFixtureSHA256 != "" {
		row.Feed.Snapshot = text(c.Capture.FeedFixtureSHA256)
	} else {
		row.Feed.SnapshotReason = text("live_source")
	}
	if s.in.Run != nil && s.in.Run.Mode == "external" {
		row.Acquired = nil
		row.Gaps = append(row.Gaps, "supplied_output")
	} else {
		row.Acquired = &Acquired{To: s.generated, Basis: "upper_bound_bundle_written"}
	}
	switch pass, ok := s.pass(i, scope); {
	case s.in.Run != nil && i < len(s.in.Run.Projects) && s.in.Run.Projects[i].PerInput:
		row.Gaps = append(row.Gaps, "response_per_input")
	case ok:
		row.ResponseSHA256, row.ResponseGranularity = text(pass.SHA256), text("pass")
	default:
		row.Gaps = append(row.Gaps, "response_absent")
	}
	for _, input := range p.PythonInputs {
		if scope == "prod" && input.Scope == "dev" {
			continue
		}
		for _, line := range input.NotAudited {
			row.NotAudited = model.AddUnauditedLine(row.NotAudited, line)
		}
	}
	if len(row.NotAudited) != 0 {
		row.Gaps = append(row.Gaps, "requirement_not_auditable")
	}
	slices.Sort(row.Gaps)
	return row
}

func (s sourceBuilder) enrichmentRow(p model.Project, scope, source string, detector verdict) SourceRow {
	libraries := scopeLibraries(p.Libraries, scope)
	v := s.enrichment(libraries, source, suppliesRecords(p) && detector.supplies())
	row := s.row(p.Dir, scope, source, roleEnrichment, v)
	row.Feed.Identity = enrichmentFeeds[source]
	row.Feed.Snapshot = snapshot(libraries, source)
	if row.Feed.Snapshot == nil {
		row.Feed.SnapshotReason = text("live_source")
	}
	row.Acquired = &Acquired{To: s.generated, Basis: "upper_bound_bundle_written"}
	if age := s.oldestHit(source); age != nil {
		if to, err := time.Parse(time.RFC3339Nano, s.generated); err == nil {
			from := to.Add(-time.Duration(*age) * time.Second).UTC().Format(time.RFC3339Nano)
			row.Acquired = &Acquired{From: &from, To: s.generated, Basis: "cache_window"}
		}
	}
	row.Gaps = []string{"response_not_captured"}
	return row
}

// publisherRow is the check of a project's packages with their own publishers. An open question
// about one of its packages leaves the row partial.
func (s sourceBuilder) publisherRow(p model.Project, scope string, check model.PublisherAdvisories) SourceRow {
	open := slices.ContainsFunc(check.NotChecked, func(n model.PublisherNotChecked) bool {
		return n.Project == p.Dir && n.Ecosystem == p.Ecosystem ||
			n.Project == "" && model.PackageURLType(n.Ecosystem) == model.PackageURLType(p.Ecosystem)
	}) || slices.ContainsFunc(check.Undecided, func(u model.PublisherUndecided) bool { return u.Project == p.Dir && u.Ecosystem == p.Ecosystem })
	found := slices.ContainsFunc(scopeLibraries(p.Libraries, scope), func(l model.Library) bool {
		return slices.ContainsFunc(l.Advisories, func(a model.Advisory) bool { return a.Source == model.SourcePublisher })
	})
	v := verdict{stateNoMatches, "", ""}
	status, never := projectStatus(p.Status)
	switch {
	case never:
		v = status
	case check.State == "offline" && check.PackagesChecked == 0:
		v = verdict{stateMissingInput, "skipped_offline", stepEnableSource}
	case check.State == "nothing_to_ask":
		v = verdict{stateMissingInput, "no_public_packages", stepProvideInput}
	case check.State == "failed" || check.State == "rate_limited" && check.PackagesChecked == 0:
		v = verdict{stateFailed, "lookup_failed", stepRerunSource}
	case open:
		v = verdict{statePartial, "lookups_partial", stepRerunSource}
	case found:
		v = verdict{stateMatches, "", ""}
	}
	row := s.row(p.Dir, scope, model.SourcePublisher, rolePublisher, v)
	row.Feed.Identity, row.Feed.SnapshotReason = "github-repository-advisories", text("live_source")
	if check.To != "" {
		row.Acquired = &Acquired{From: text(check.From), To: check.To, Basis: "answers_fetched"}
	}
	return row
}

func (s sourceBuilder) row(project, scope, source, role string, v verdict) SourceRow {
	return SourceRow{Project: project, Scope: scope, Source: source, Role: role, State: v.state,
		Reason: optional(v.reason), NextStep: optional(v.next), Gaps: []string{}}
}

// enrichment aggregates the per-advisory lookup states of one source over a scope's records.
func (s sourceBuilder) enrichment(libraries []model.Library, source string, audited bool) verdict {
	if !audited {
		return verdict{stateMissingInput, "detector_not_complete", stepProvideInput}
	}
	switch details := s.in.Findings.AdvisoryDetails; {
	case details == "offline":
		return verdict{stateMissingInput, "skipped_offline", stepEnableSource}
	case !model.EnrichedDetails(details):
		return verdict{stateMissingInput, "source_not_requested", stepEnableSource}
	}
	counts := map[string]int{}
	lookups := 0
	for _, l := range libraries {
		for _, a := range l.Advisories {
			state := lookupState(a.Enrichment, source)
			if state == "not_applicable" {
				continue
			}
			counts[state]++
			lookups++
		}
	}
	switch {
	case counts["failed"] > 0:
		return verdict{stateFailed, "lookup_failed", stepRerunSource}
	case counts["skipped"] > 0 && counts["skipped"] == lookups:
		return verdict{stateMissingInput, "skipped_offline", stepEnableSource}
	case counts["skipped"] > 0 || s.in.Findings.AdvisoryDetails == "limit":
		return verdict{statePartial, "lookups_partial", stepRerunSource}
	case counts["fetched"]+counts["cached"] > 0:
		return verdict{stateMatches, "", ""}
	}
	return verdict{stateNoMatches, "", ""}
}

func lookupState(e *model.Enrichment, source string) string {
	if e == nil {
		return "skipped"
	}
	switch source {
	case "osv":
		return e.Status.OSV
	case "nvd":
		return e.Status.NVD
	case "kev":
		return e.Status.KEV
	}
	return e.Status.EPSS
}

// snapshot is the version a source's saved data names: the KEV catalog version or the newest
// NVD modification time; nil for a live source.
func snapshot(libraries []model.Library, source string) *string {
	newest := ""
	for _, l := range libraries {
		for _, a := range l.Advisories {
			if a.Enrichment == nil {
				continue
			}
			switch source {
			case "kev":
				for _, entry := range a.Enrichment.KEV {
					newest = max(newest, entry.CatalogVersion)
				}
			case "nvd":
				for _, detail := range a.Enrichment.NVD {
					newest = max(newest, detail.LastModified)
				}
			}
		}
	}
	return optional(newest)
}

// oldestHit is the age of the oldest cache answer of a source, nil without one.
func (s sourceBuilder) oldestHit(source string) *int64 {
	if s.in.Run == nil || s.in.Run.Cache == nil {
		return nil
	}
	for _, c := range s.in.Run.Cache.Sources {
		if c.Name == source && c.Hits > 0 {
			return c.OldestHitAgeS
		}
	}
	return nil
}

func text(s string) *string { return &s }

// optional is nil for an empty string.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
