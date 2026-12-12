package workflow

import (
	"cmp"
	"encoding/json"
	"slices"
	"time"
)

type auditLibrary struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Fix     struct {
		Available bool   `json:"available"`
		Package   string `json:"package"`
		Target    string `json:"target"`
		Change    string `json:"change"`
	} `json:"fix"`
	Abandoned *struct {
		Replacement string `json:"replacement"`
	} `json:"abandoned"`
	Advisories []auditAdvisory `json:"advisories"`
}

type auditAdvisory struct {
	ID  string   `json:"id"`
	IDs []string `json:"ids"`
}

type auditMaintenance struct {
	AsOf     string               `json:"as_of"`
	Packages []auditPackageHealth `json:"packages"`
}

type auditPackageHealth struct {
	Name            string `json:"name"`
	Version         string `json:"version"`
	Published       string `json:"published"`
	LastPublished   string `json:"last_published"`
	NoRecentRelease bool   `json:"no_recent_release"`
	Deprecated      string `json:"deprecated"`
}

type StrategySignal struct {
	Associations        []string `json:"audit_associations"`
	Package             string   `json:"package"`
	Version             string   `json:"version"`
	Advisories          []string `json:"advisory_ids"`
	FixAvailable        bool     `json:"audit_fix_available"`
	FixPackage          string   `json:"audit_fix_package,omitempty"`
	FixTarget           string   `json:"audit_fix_target,omitempty"`
	FixChange           string   `json:"audit_fix_change,omitempty"`
	ReleaseActivity     string   `json:"release_activity"`
	LastPublished       string   `json:"last_published,omitempty"`
	AssessedOn          string   `json:"assessed_on,omitempty"`
	ConsiderReplacement bool     `json:"consider_replacement"`
	Reasons             []string `json:"reasons,omitempty"`
	Evidence            string   `json:"scope_evidence"`
}

func strategySignals(scope Scope, project auditProject) []StrategySignal {
	health := map[[2]string]auditPackageHealth{}
	conflicts := map[[2]string]bool{}
	asOf := ""
	if project.Maintenance != nil {
		asOf = project.Maintenance.AsOf
		for _, row := range project.Maintenance.Packages {
			key := [2]string{row.Name, row.Version}
			if prior, ok := health[key]; ok && prior != row {
				conflicts[key] = true
			}
			health[key] = row
		}
	}
	signals := make([]StrategySignal, 0, len(project.Libraries))
	for _, library := range project.Libraries {
		key := [2]string{library.Name, library.Version}
		row := health[key]
		if conflicts[key] {
			row = auditPackageHealth{}
		}
		if label(library.Name) && label(library.Version) {
			signals = append(signals, strategySignal(scope, library, row, asOf))
		}
	}
	slices.SortFunc(signals, func(a, b StrategySignal) int {
		return cmp.Or(cmp.Compare(a.Package, b.Package), cmp.Compare(a.Version, b.Version))
	})
	return signals
}

func strategySignal(scope Scope, library auditLibrary, health auditPackageHealth, asOf string) StrategySignal {
	hint := StrategySignal{Package: library.Name, Version: library.Version, FixAvailable: library.Fix.Available,
		FixPackage: library.Fix.Package, FixTarget: library.Fix.Target, FixChange: library.Fix.Change,
		ReleaseActivity: releaseActivity(asOf, health), LastPublished: health.LastPublished, AssessedOn: asOf,
		Evidence: scope.Evidence, Advisories: []string{}}
	for _, advisory := range library.Advisories {
		if key := associationKey(library, advisory); key != "" {
			hint.Associations = append(hint.Associations, key)
		}
		for _, id := range advisory.IDs {
			if label(id) {
				hint.Advisories = append(hint.Advisories, id)
			}
		}
	}
	slices.Sort(hint.Advisories)
	hint.Advisories = slices.Compact(hint.Advisories)
	slices.Sort(hint.Associations)
	hint.Associations = slices.Compact(hint.Associations)
	if hint.ReleaseActivity == "no_recent_release" {
		hint.Reasons = append(hint.Reasons, "no_known_publication_in_365_days")
	}
	if library.Abandoned != nil {
		hint.Reasons = append(hint.Reasons, "publisher_abandoned")
	}
	if health.Deprecated != "" {
		hint.Reasons = append(hint.Reasons, "publisher_deprecated_installed_version")
	}
	hint.ConsiderReplacement = len(hint.Reasons) > 0
	return hint
}

func releaseActivity(asOf string, health auditPackageHealth) string {
	last, err := time.Parse(time.RFC3339Nano, health.LastPublished)
	if err != nil {
		return "unknown"
	}
	lower, err := time.Parse(time.RFC3339Nano, asOf)
	upper := lower
	if err != nil {
		lower, err = time.Parse(time.DateOnly, asOf)
		if err != nil {
			return "unknown"
		}
		upper = lower.Add(24*time.Hour - time.Nanosecond)
	}
	const year = 365 * 24 * time.Hour
	if last.After(upper) || health.NoRecentRelease && upper.Sub(last) < year ||
		!health.NoRecentRelease && lower.Sub(last) >= year {
		return "unknown"
	}
	// Audit publishes a day rather than the exact instant used by its flag.
	// Within that day's boundary the published flag decides the result.
	if health.NoRecentRelease {
		return "no_recent_release"
	}
	return "recent_release"
}

func associationKey(lib auditLibrary, advisory auditAdvisory) string {
	if !label(lib.Name) || !label(lib.Version) || !label(advisory.ID) {
		return ""
	}
	data, _ := json.Marshal([]string{"zazzles.audit.association/v1", lib.Name, lib.Version, advisory.ID})
	return hash(data)
}

// An all-scope report carries exact all-scope advisories, but gives only
// package-level production membership. A production pass can be qualified
// from that bundle without projecting all of a package's advisories into prod.
func scopeAssociations(project auditProject, requestedScope, reportScope string) ([]string, bool) {
	if requestedScope == "production" && reportScope == "all" {
		return nil, true
	}
	keys := []string{}
	for _, lib := range project.Libraries {
		for _, advisory := range lib.Advisories {
			key := associationKey(lib, advisory)
			if key == "" {
				return nil, false
			}
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return slices.Compact(keys), true
}
