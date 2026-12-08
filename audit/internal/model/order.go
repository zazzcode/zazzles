package model

import (
	"cmp"
	"regexp"
	"slices"
)

var publicCVE = regexp.MustCompile(`^CVE-[0-9]{4}-[0-9]{4,20}$`)

// NVDURL returns the canonical user-facing NVD record URL for a public CVE.
func NVDURL(id string) string {
	if publicCVE.MatchString(id) {
		return "https://nvd.nist.gov/vuln/detail/" + id
	}
	return ""
}

// CVSSBand gives the display severity for a base score.
func CVSSBand(score float64) string {
	switch {
	case score >= 9:
		return "critical"
	case score >= 7:
		return "high"
	case score >= 4:
		return "medium"
	case score > 0:
		return "low"
	default:
		return "info"
	}
}

// AdvisoryBand returns the ordering band, falling back to the tool label.
func AdvisoryBand(a Advisory) string {
	if a.Ordering != nil {
		return a.Ordering.Band
	}
	return a.Severity
}

func toolBand(severity string) string {
	switch severity {
	case "moderate":
		return "medium"
	case "critical", "high", "low", "info":
		return severity
	default:
		return "unknown"
	}
}

func orderAdvisory(a Advisory) *Ordering {
	if a.Enrichment != nil {
		for _, version := range []string{"3.1", "4.0"} {
			var best *float64
			for _, detail := range a.Enrichment.NVD {
				for _, s := range detail.CVSS {
					if s.Version == version && s.BaseScore != nil {
						if best == nil || *s.BaseScore > *best {
							best = s.BaseScore
						}
						break
					}
				}
			}
			if best != nil {
				return &Ordering{best, "nvd_cvss_" + version, CVSSBand(*best)}
			}
		}
		if osv := a.Enrichment.OSV; osv != nil {
			for _, s := range osv.CVSS {
				if s.BaseScore != nil {
					return &Ordering{s.BaseScore, "osv_cvss_" + s.Version, CVSSBand(*s.BaseScore)}
				}
			}
		}
	}
	if a.CVSS != nil && a.CVSS.Score > 0 && a.CVSS.Score <= 10 {
		return &Ordering{&a.CVSS.Score, "tool_cvss", CVSSBand(a.CVSS.Score)}
	}
	return &Ordering{Source: "tool_severity", Band: toolBand(a.Severity)}
}

func displayRank(s string) int {
	if s == "medium" {
		s = "moderate"
	}
	if s == "unknown" {
		return 0
	}
	rank := SeverityRank(s)
	if rank == 6 {
		return 0
	}
	return rank
}

func advisoryRisk(a Advisory) (int, float64, bool, float64) {
	band, score, epss, kev := displayRank(AdvisoryBand(a)), -1., -1., false
	if a.Ordering != nil && a.Ordering.Score != nil {
		score = *a.Ordering.Score
	}
	if a.Enrichment != nil {
		for _, entry := range a.Enrichment.KEV {
			kev = kev || entry.Listed
		}
		for _, entry := range a.Enrichment.EPSS {
			epss = max(epss, entry.Score)
		}
	}
	return band, score, kev, epss
}

func compareAdvisories(a, b Advisory) int {
	aBand, aScore, aKEV, aEPSS := advisoryRisk(a)
	bBand, bScore, bKEV, bEPSS := advisoryRisk(b)
	kev := 0
	if aKEV != bKEV {
		if aKEV {
			kev = -1
		} else {
			kev = 1
		}
	}
	return cmp.Or(cmp.Compare(bBand, aBand), cmp.Compare(bScore, aScore), kev, cmp.Compare(bEPSS, aEPSS))
}

// RankFindings sets advisory ordering and assigns a deterministic rank to
// library records across the run. Tool scores and labels remain intact. Set advisory_details
// first: a partial offline run orders only the advisories the cache answered.
func RankFindings(f *Findings) {
	type row struct {
		project int
		lib     *Library
	}
	var rows []row
	for i := range f.Projects {
		for j := range f.Projects[i].Libraries {
			l := &f.Projects[i].Libraries[j]
			if len(l.Advisories) == 0 {
				continue
			}
			for k := range l.Advisories {
				l.Advisories[k].Ordering = orderAdvisory(l.Advisories[k])
				// In a partial offline run an advisory the cache answered nothing for has no
				// ordering and ranks and displays by its tool band.
				if f.AdvisoryDetails == "partial" && !l.Advisories[k].Enrichment.CachedAnswer() {
					l.Advisories[k].Ordering = nil
				}
			}
			slices.SortStableFunc(l.Advisories, func(a, b Advisory) int {
				return cmp.Or(compareAdvisories(a, b), slices.Compare(a.IDs, b.IDs))
			})
			rows = append(rows, row{i, l})
		}
	}
	slices.SortStableFunc(rows, func(a, b row) int {
		return cmp.Or(compareAdvisories(a.lib.Advisories[0], b.lib.Advisories[0]),
			cmp.Compare(a.lib.Name, b.lib.Name), CompareVersions(a.lib.Version, b.lib.Version),
			cmp.Compare(a.project, b.project))
	})
	for i, row := range rows {
		row.lib.Rank = i + 1
	}
	for i := range f.Projects {
		slices.SortStableFunc(f.Projects[i].Libraries, func(a, b Library) int {
			switch {
			case a.Rank == 0 && b.Rank != 0:
				return 1
			case a.Rank != 0 && b.Rank == 0:
				return -1
			default:
				return cmp.Compare(a.Rank, b.Rank)
			}
		})
	}
}
