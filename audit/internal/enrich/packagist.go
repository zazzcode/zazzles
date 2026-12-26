package enrich

import (
	"regexp"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

var stableComposer = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+$`)

// stableOSVRange accepts the subset where Composer and semantic version ordering agree.
func stableOSVRange(rr model.OSVRange, version string) bool {
	if !stableComposer.MatchString(version) || !model.IsVersion(version) || len(rr.Events) == 0 {
		return false
	}
	last := ""
	open := false
	for i, e := range rr.Events {
		value, count := "", 0
		for _, candidate := range []string{e.Introduced, e.Fixed, e.LastAffected, e.Limit} {
			if candidate != "" {
				value = candidate
				count++
			}
		}
		if count != 1 || open == (e.Introduced != "") {
			return false
		}
		if i == 0 && e.Introduced == "0" {
			open = true
			continue
		}
		if !stableComposer.MatchString(value) || !model.IsVersion(value) ||
			last != "" && model.CompareVersions(last, value) >= 0 {
			return false
		}
		last, open = value, !open
	}
	return true
}

// packagistAffected rejects an upgrade that a matching OSV record still lists as affected.
func packagistAffected(affected []model.OSVAffected, version string) bool {
	for _, a := range affected {
		for _, listed := range a.Versions {
			if strings.TrimPrefix(listed, "v") == strings.TrimPrefix(version, "v") {
				return true
			}
		}
		for _, rr := range a.Ranges {
			if rr.Type == "SEMVER" || rr.Type == "ECOSYSTEM" {
				covered, _ := osvRangeCoverage(model.VersionsOf("Packagist"), rr, version)
				if covered {
					return true
				}
			}
		}
	}
	return false
}
