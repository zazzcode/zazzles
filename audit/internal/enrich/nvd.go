package enrich

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const descriptionField = "descriptions[lang=en].value"

type nvdResponse struct {
	Format          string `json:"format"`
	Version         string `json:"version"`
	Total           *int   `json:"totalResults"`
	Vulnerabilities []struct {
		CVE nvdRecord `json:"cve"`
	} `json:"vulnerabilities"`
}

type nvdRecord struct {
	ID           string                     `json:"id"`
	Status       string                     `json:"vulnStatus"`
	Published    string                     `json:"published"`
	Modified     string                     `json:"lastModified"`
	Descriptions []localized                `json:"descriptions"`
	Metrics      map[string]json.RawMessage `json:"metrics"`
	Weaknesses   []struct {
		Description []localized `json:"description"`
	} `json:"weaknesses"`
	References []model.Reference `json:"references"`
	Affected   []struct {
		Source string       `json:"source"`
		Data   []nvdProduct `json:"affectedData"`
	} `json:"affected"`
}

type localized struct {
	Language string `json:"lang"`
	Value    string `json:"value"`
}

type nvdProduct struct {
	Product       string `json:"product"`
	Package       string `json:"packageName"`
	Collection    string `json:"collectionURL"`
	DefaultStatus string `json:"defaultStatus"`
	Routines      []struct {
		Name string `json:"name"`
	} `json:"programRoutines"`
	Versions []nvdVersion `json:"versions"`
}

type nvdVersion struct {
	Version         string `json:"version"`
	LessThan        string `json:"lessThan"`
	LessThanOrEqual string `json:"lessThanOrEqual"`
	Status          string `json:"status"`
	Changes         []struct {
		At     string `json:"at"`
		Status string `json:"status"`
	} `json:"changes"`
}

type nvdMetric struct {
	Source string `json:"source"`
	Type   string `json:"type"`
	CVSS   struct {
		Version  string   `json:"version"`
		Score    *float64 `json:"baseScore"`
		Vector   string   `json:"vectorString"`
		Severity string   `json:"baseSeverity"`
	} `json:"cvssData"`
	Severity string `json:"baseSeverity"`
}

func readNVD(r response, id string) (*nvdRecord, lookupStatus) {
	if status := responseStatus(r); status.state != fetched {
		return nil, status
	}
	var data nvdResponse
	if json.Unmarshal(r.body, &data) != nil || data.Version != "2.0" || data.Format != "NVD_CVE" ||
		data.Total == nil || data.Vulnerabilities == nil {
		return nil, invalidResponse
	}
	if *data.Total == 0 && len(data.Vulnerabilities) == 0 {
		return nil, lookupStatus{state: notFound}
	}
	if *data.Total != len(data.Vulnerabilities) {
		return nil, invalidResponse
	}
	var record *nvdRecord
	for i := range data.Vulnerabilities {
		found := &data.Vulnerabilities[i].CVE
		if !cvePattern.MatchString(found.ID) {
			return nil, invalidResponse
		}
		if found.ID != id {
			continue
		}
		if record != nil || found.Status == "" || found.Published == "" || found.Modified == "" {
			return nil, invalidResponse
		}
		record = found
	}
	if record == nil {
		return nil, invalidResponse
	}
	if _, ok := record.scores(); !ok {
		return nil, invalidResponse
	}
	return record, success
}

func (r *nvdRecord) scores() ([]model.CVSSScore, bool) {
	var result []model.CVSSScore
	for _, metric := range []struct{ field, version string }{
		{"cvssMetricV31", "3.1"}, {"cvssMetricV40", "4.0"}, {"cvssMetricV30", "3.0"}, {"cvssMetricV2", "2.0"},
	} {
		raw, ok := r.Metrics[metric.field]
		if !ok {
			continue
		}
		var scores []nvdMetric
		if json.Unmarshal(raw, &scores) != nil || scores == nil {
			return nil, false
		}
		slices.SortStableFunc(scores, func(a, b nvdMetric) int {
			return rankMetric(a) - rankMetric(b)
		})
		for _, s := range scores {
			if s.Source == "" || s.CVSS.Version != metric.version || s.CVSS.Score == nil ||
				*s.CVSS.Score < 0 || *s.CVSS.Score > 10 || s.CVSS.Vector == "" {
				return nil, false
			}
			severity := s.CVSS.Severity
			if severity == "" {
				severity = s.Severity
			}
			result = append(result, model.CVSSScore{
				Version: s.CVSS.Version, BaseScore: s.CVSS.Score, Vector: model.CleanText(s.CVSS.Vector),
				Severity: model.CleanText(severity), Source: model.CleanText(s.Source),
			})
		}
	}
	return result, true
}

func rankMetric(m nvdMetric) int {
	switch {
	case strings.EqualFold(m.Source, "nvd@nist.gov"):
		return 0
	case m.Type == "Primary":
		return 1
	default:
		return 2
	}
}

func (r *nvdRecord) detail(ecosystem, pkg, version string) model.NVDDetail {
	d := model.NVDDetail{
		CVE: r.ID, URL: model.NVDURL(r.ID), AnalysisStatus: model.CleanText(r.Status),
		Published: model.CleanText(r.Published), LastModified: model.CleanText(r.Modified),
		References: references(r.References),
	}
	d.CVSS, _ = r.scores()
	for _, w := range r.Weaknesses {
		for _, desc := range w.Description {
			d.CWE = append(d.CWE, desc.Value)
		}
	}
	d.CWE = cwes(d.CWE)
	var english string
	for _, desc := range r.Descriptions {
		if desc.Language == "en" {
			english = desc.Value
			break
		}
	}
	d.Mechanism = mechanism(english, descriptionField)
	versions := model.VersionsOf(ecosystem)
	var applicable []nvdVersion
	products := map[string]bool{}
	confirmed := false
	for _, provider := range r.Affected {
		for _, product := range provider.Data {
			identity := strings.ToLower(product.Collection + "|" + product.Package)
			if product.Collection == "" || product.Package == "" {
				identity += "|" + strings.ToLower(product.Product)
			}
			products[identity] = true
			if !matchesCollection(ecosystem, product.Collection) || product.Package != pkg {
				applicable = append(applicable, namedNPMVersions(ecosystem, pkg, version, english, product)...)
				continue
			}
			match, known := product.applies(versions, version)
			if !match {
				continue
			}
			if known {
				confirmed = true
				for _, v := range product.Versions {
					if v.covers(versions, version) && v.statusAt(versions, version) == "affected" {
						applicable = append(applicable, v)
					}
				}
			}
			for _, routine := range product.Routines {
				d.AffectedSymbols = appendSymbol(d.AffectedSymbols, routine.Name,
					"affected[].affectedData[].programRoutines[].name", provider.Source)
			}
		}
	}
	if confirmed && len(products) == 1 && len(d.AffectedSymbols) == 0 {
		if name := namedFunction(english); name != "" {
			d.AffectedSymbols = appendSymbol(d.AffectedSymbols, name, descriptionField, "")
		}
	}
	d.AffectedSymbols = sortedSymbols(d.AffectedSymbols)
	if fixed := exactFixedRelease(versions, english, pkg, version, applicable, len(products) == 1); fixed != "" {
		d.FixedRelease = &model.FixedRelease{Version: fixed, SourceField: descriptionField}
	}
	return d
}

var nvdNPMInterval = regexp.MustCompile(`^(?:>= (v?[0-9]+\.[0-9]+\.[0-9]+), )?< (v?[0-9]+\.[0-9]+\.[0-9]+)$`)

// Some npm CVE records provide product names and version intervals but omit
// structured collection metadata. A package named in both the affected data
// and the opening description can corroborate an exact fix statement.
func namedNPMVersions(ecosystem, pkg, installed, description string, product nvdProduct) []nvdVersion {
	if !strings.EqualFold(ecosystem, "npm") || product.Collection != "" || product.Package != "" ||
		!strings.EqualFold(product.Product, pkg) || len(description) <= len(pkg) ||
		!strings.EqualFold(description[:len(pkg)], pkg) || description[len(pkg)] != ' ' {
		return nil
	}
	versions := model.VersionsOf(ecosystem)
	var intervals []nvdVersion
	for _, v := range product.Versions {
		m := nvdNPMInterval.FindStringSubmatch(v.Version)
		if m == nil || v.LessThan != "" || v.LessThanOrEqual != "" || len(v.Changes) > 0 {
			return nil
		}
		lower := m[1]
		if lower == "" {
			lower = "0"
		}
		interval := nvdVersion{Version: lower, LessThan: m[2], Status: v.Status}
		if interval.covers(versions, installed) {
			if v.Status != "affected" {
				return nil
			}
			intervals = append(intervals, interval)
		}
	}
	return intervals
}

func matchesCollection(ecosystem, collection string) bool {
	collection = strings.TrimSuffix(collection, "/")
	switch strings.ToLower(ecosystem) {
	case "npm":
		return slices.Contains([]string{"https://www.npmjs.com", "https://npmjs.com", "https://registry.npmjs.org"}, collection)
	case "packagist", "composer":
		return collection == "https://packagist.org"
	case "pypi":
		return collection == "https://pypi.org"
	case "go":
		return collection == "https://pkg.go.dev"
	default:
		return false
	}
}

func (p nvdProduct) applies(versions *model.VersionScheme, version string) (match, known bool) {
	if len(p.Versions) == 0 {
		return p.DefaultStatus == "" || p.DefaultStatus == "affected", false
	}
	for _, v := range p.Versions {
		if !v.covers(versions, version) {
			continue
		}
		if v.statusAt(versions, version) != "affected" {
			return false, true
		}
		match = true
	}
	return match, true
}

// covers reports whether the entry holds the installed version. versions is nil for an ecosystem whose
// versions Audit cannot order: no entry holds one then.
func (v nvdVersion) covers(versions *model.VersionScheme, installed string) bool {
	if versions == nil || !versions.Valid(installed) {
		return false
	}
	if v.LessThan != "" || v.LessThanOrEqual != "" {
		if !atOrAbove(versions, v.Version, installed) {
			return false
		}
		if v.LessThan != "" {
			return v.LessThan == "*" || versions.Valid(v.LessThan) && versions.Compare(installed, v.LessThan) < 0
		}
		return v.LessThanOrEqual == "*" || versions.Valid(v.LessThanOrEqual) && versions.Compare(installed, v.LessThanOrEqual) <= 0
	}
	if versions.Valid(v.Version) {
		return versions.Compare(v.Version, installed) == 0
	}
	return v.Version == "*"
}

func (v nvdVersion) statusAt(versions *model.VersionScheme, installed string) string {
	status, latest := v.Status, ""
	for _, change := range v.Changes {
		if !versions.Valid(change.At) {
			return ""
		}
		if versions.Compare(installed, change.At) >= 0 && (latest == "" || versions.Compare(change.At, latest) > 0) {
			latest, status = change.At, change.Status
		}
	}
	return status
}

func atOrAbove(versions *model.VersionScheme, minimum, installed string) bool {
	return minimum == "0" || minimum == "*" ||
		versions.Valid(minimum) && versions.Compare(installed, minimum) >= 0
}

var functionStatement = regexp.MustCompile(`(?i)\b(?:the )?affected function (?:is )?\x60?([a-z_$][a-z0-9_$]*(?:(?:\.|::|#)[a-z_$][a-z0-9_$]*)*)\x60?`)
var ambiguousFunction = regexp.MustCompile(`(?i)^\s*(?:\(\))?\s*(?:,|/|&|\band\b|\bor\b)`)

func namedFunction(text string) string {
	matches := functionStatement.FindAllStringSubmatchIndex(text, -1)
	if len(matches) != 1 {
		return ""
	}
	m := matches[0]
	if ambiguousFunction.MatchString(text[m[1]:]) {
		return ""
	}
	name := text[m[2]:m[3]]
	switch strings.ToLower(name) {
	case "", "is", "was", "were", "in", "of", "may", "can", "that", "which":
		return ""
	}
	return name
}

var fixedStatement = regexp.MustCompile(`(?i)\b(?:vulnerability|issue|flaw|bug) (?:is|was) fixed in (?:version |release )?(v?[0-9]+\.[0-9]+\.[0-9]+(?:-[a-z0-9.-]+)?)(?:\b|$)`)
var ambiguousRelease = regexp.MustCompile(`(?i)^\s*(?:[.,;]\s*v?[0-9]|\(|/|\+|\band\b|\bor\b|\bthrough\b|\bto\b|\bprior\b|\bbefore\b)`)

func exactFixedRelease(versions *model.VersionScheme, text, pkg, installed string, applicable []nvdVersion, singleProduct bool) string {
	if len(applicable) == 0 {
		return ""
	}
	if len(fixedStatement.FindAllStringSubmatchIndex(text, -1)) > 1 {
		return ""
	}
	statement := fixedStatement
	if !singleProduct {
		explicit := strings.Replace(fixedStatement.String(), "(?:vulnerability|issue|flaw|bug)",
			regexp.QuoteMeta(pkg), 1)
		statement = regexp.MustCompile(explicit)
	}
	matches := statement.FindAllStringSubmatchIndex(text, -1)
	if len(matches) != 1 {
		return ""
	}
	m := matches[0]
	fixed := text[m[2]:m[3]]
	if ambiguousRelease.MatchString(text[m[1]:]) || !versions.Valid(fixed) ||
		versions.Change(installed, fixed) == "unknown" {
		return ""
	}
	for _, v := range applicable {
		// The observed affected interval must end at the explicit release,
		// or the release must be in the same major and minor line.
		if v.LessThan != "" && v.LessThan != "*" {
			if versions.Compare(fixed, v.LessThan) == 0 {
				return fixed
			}
			continue
		}
		if versions.Change(installed, fixed) == "patch" {
			return fixed
		}
	}
	return ""
}
