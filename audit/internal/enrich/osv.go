package enrich

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type osvSeverity struct {
	Type  string `json:"type"`
	Score string `json:"score"`
}

type osvRecord struct {
	ID        string        `json:"id"`
	Aliases   []string      `json:"aliases"`
	Withdrawn string        `json:"withdrawn"`
	Summary   string        `json:"summary"`
	Details   string        `json:"details"`
	Severity  []osvSeverity `json:"severity"`
	Database  struct {
		CWE      []string `json:"cwe_ids"`
		Severity string   `json:"severity"`
	} `json:"database_specific"`
	Affected []struct {
		Package struct {
			Name      string `json:"name"`
			Ecosystem string `json:"ecosystem"`
		} `json:"package"`
		Ranges   []model.OSVRange           `json:"ranges"`
		Versions []string                   `json:"versions"`
		Specific map[string]json.RawMessage `json:"ecosystem_specific"`
		Database map[string]json.RawMessage `json:"database_specific"`
	} `json:"affected"`
	References []model.Reference `json:"references"`
}

func readOSV(r response, id string) (*osvRecord, lookupStatus) {
	if status := responseStatus(r); status.state != fetched {
		return nil, status
	}
	var data osvRecord
	if json.Unmarshal(r.body, &data) != nil || !osvID(data.ID) || data.ID != id && !slices.Contains(data.Aliases, id) {
		return nil, invalidResponse
	}
	return &data, success
}

func (r *osvRecord) detail(ecosystem, pkg, version string) (*model.OSVDetail, string) {
	d := &model.OSVDetail{ID: r.ID, Severity: model.CleanText(r.Database.Severity),
		CWE: cwes(r.Database.CWE), References: references(r.References)}
	d.Mechanism = mechanism(r.Details, "details")
	if d.Mechanism == nil {
		d.Mechanism = mechanism(r.Summary, "summary")
	}
	for _, score := range r.Severity {
		version, _, ok := strings.Cut(score.Score, "/")
		if !ok || !strings.HasPrefix(version, "CVSS:") {
			continue
		}
		v := strings.TrimPrefix(version, "CVSS:")
		cvss := model.CVSSScore{Version: v, Vector: model.CleanText(score.Score), Source: "osv"}
		if base, ok := baseScore(score.Score); ok {
			cvss.BaseScore = &base
			cvss.Severity = model.CVSSBand(base)
		}
		d.CVSS = append(d.CVSS, cvss)
	}
	versions, fix := model.VersionsOf(ecosystem), ""
	applicablePackage := false
	uncertainRange := false
	for _, a := range r.Affected {
		if ecosystem == "Packagist" {
			if a.Package.Ecosystem != ecosystem || strings.ToLower(a.Package.Name) != pkg {
				continue
			}
		} else if !strings.EqualFold(ecosystem, a.Package.Ecosystem) || pkg != a.Package.Name &&
			(ecosystem != "PyPI" || model.PythonPackage(pkg) != model.PythonPackage(a.Package.Name)) {
			continue
		}
		d.Affected = append(d.Affected, model.OSVAffected{
			Ecosystem: a.Package.Ecosystem, Package: a.Package.Name,
			Versions: cleanStrings(a.Versions), Ranges: cleanOSVRanges(a.Ranges),
		})
		applicable := len(a.Ranges) == 0 && len(a.Versions) == 0 || slices.Contains(a.Versions, version)
		if ecosystem == "Packagist" && slices.ContainsFunc(a.Versions, func(v string) bool {
			return strings.TrimPrefix(v, "v") == strings.TrimPrefix(version, "v")
		}) {
			applicable = true
		}
		for _, rr := range a.Ranges {
			if rr.Type != "SEMVER" && rr.Type != "ECOSYSTEM" {
				continue
			}
			covered, minimum := osvRangeCoverage(versions, rr, version)
			if ecosystem == "Packagist" {
				valid := stableOSVRange(rr, version)
				uncertainRange = uncertainRange || !valid || covered && minimum == "" ||
					minimum != "" && fix != "" && versions.Compare(minimum, fix) != 0
				if !valid {
					continue
				}
			}
			applicable = applicable || covered
			if minimum != "" && (fix == "" || versions.Compare(minimum, fix) < 0) {
				fix = minimum
			}
		}
		if applicable {
			applicablePackage = true
			d.AffectedSymbols = append(d.AffectedSymbols, osvSymbols(a.Specific, "affected[].ecosystem_specific")...)
			d.AffectedSymbols = append(d.AffectedSymbols, osvSymbols(a.Database, "affected[].database_specific")...)
		}
	}
	if applicablePackage && len(r.Affected) == 1 && len(d.AffectedSymbols) == 0 && d.Mechanism != nil {
		d.AffectedSymbols = appendSymbol(d.AffectedSymbols, namedFunction(d.Mechanism.Text), d.Mechanism.SourceField, "")
	}
	d.AffectedSymbols = sortedSymbols(d.AffectedSymbols)
	if uncertainRange || ecosystem == "Packagist" && fix != "" && packagistAffected(d.Affected, fix) {
		fix = ""
	}
	return d, fix
}

func cleanOSVRanges(ranges []model.OSVRange) []model.OSVRange {
	clean := make([]model.OSVRange, 0, len(ranges))
	for _, r := range ranges {
		r.Type, r.Repo = model.CleanText(r.Type), model.AdvisoryURL(r.Repo)
		r.Events = slices.Clone(r.Events)
		for i, e := range r.Events {
			r.Events[i] = model.OSVRangeEvent{
				Introduced: model.CleanText(e.Introduced), Fixed: model.CleanText(e.Fixed),
				LastAffected: model.CleanText(e.LastAffected), Limit: model.CleanText(e.Limit),
			}
		}
		clean = append(clean, r)
	}
	return clean
}

// osvRangeCoverage reports whether a range holds a version, and the fixed release that ends it.
// versions is nil for an ecosystem whose versions Audit cannot order: no range can be read then.
func osvRangeCoverage(versions *model.VersionScheme, rr model.OSVRange, version string) (bool, string) {
	if versions == nil || !versions.Valid(version) {
		return false, ""
	}
	open := false
	for _, event := range rr.Events {
		switch {
		case event.Introduced != "":
			open = event.Introduced == "0" || versions.Valid(event.Introduced) &&
				versions.Compare(version, event.Introduced) >= 0
		case event.Fixed != "":
			if open && versions.Valid(event.Fixed) && versions.Compare(version, event.Fixed) < 0 {
				return true, event.Fixed
			}
			open = false
		case event.LastAffected != "":
			if open && versions.Valid(event.LastAffected) && versions.Compare(version, event.LastAffected) <= 0 {
				return true, ""
			}
			open = false
		case event.Limit != "":
			if open && (event.Limit == "*" || versions.Valid(event.Limit) && versions.Compare(version, event.Limit) < 0) {
				return true, ""
			}
			open = false
		}
	}
	return open, ""
}

func osvSymbols(fields map[string]json.RawMessage, source string) []model.AffectedSymbol {
	var found []model.AffectedSymbol
	for _, field := range []string{"affected_functions", "affected_symbols", "functions", "symbols"} {
		var names []string
		if json.Unmarshal(fields[field], &names) == nil {
			for _, name := range names {
				found = appendSymbol(found, name, source+"."+field, "")
			}
		}
	}
	var imports []struct {
		Symbols []string `json:"symbols"`
	}
	if json.Unmarshal(fields["imports"], &imports) == nil {
		for _, entry := range imports {
			for _, name := range entry.Symbols {
				found = appendSymbol(found, name, source+".imports[].symbols", "")
			}
		}
	}
	return found
}

func osvAliasIDs(r *osvRecord) []string {
	var ids []string
	for _, id := range r.Aliases {
		if id == model.CleanText(id) && id != "" {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

type lookupStatus struct{ state, reason string }

const (
	fetched       = "fetched"
	notFound      = "not_found"
	notApplicable = "not_applicable"
	skipped       = "skipped"
	failed        = "failed"
)

var success = lookupStatus{state: fetched}
var invalidResponse = lookupStatus{state: failed, reason: "unrecognized response"}

func responseStatus(r response) lookupStatus {
	switch {
	case r.reason != "":
		return lookupStatus{failed, r.reason}
	case r.status == http.StatusNotFound:
		return lookupStatus{state: notFound}
	case r.status == http.StatusOK:
		return success
	default:
		return invalidResponse
	}
}
