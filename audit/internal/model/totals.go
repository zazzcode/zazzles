package model

// SeverityCounts groups comparable units by severity.
type SeverityCounts struct {
	Critical int `json:"critical"`
	High     int `json:"high"`
	Moderate int `json:"moderate"`
	Low      int `json:"low"`
	Info     int `json:"info"`
	Unknown  int `json:"unknown"`
}

// Total returns the sum across all severity bands.
func (c SeverityCounts) Total() int {
	return c.Critical + c.High + c.Moderate + c.Low + c.Info + c.Unknown
}

func (c *SeverityCounts) add(band string) {
	switch band {
	case "critical":
		c.Critical++
	case "high":
		c.High++
	case "medium", "moderate":
		c.Moderate++
	case "low":
		c.Low++
	case "info":
		c.Info++
	default:
		c.Unknown++
	}
}

// Totals names the repository-level record, advisory, and occurrence units.
type Totals struct {
	Records                  int            `json:"records"`
	RecordsProd              int            `json:"records_prod"`
	RecordsDev               int            `json:"records_dev"`
	RecordsWithFix           int            `json:"records_with_fix"`
	RecordsWithoutFix        int            `json:"records_without_fix"`
	Copies                   *int           `json:"copies,omitempty"`
	Advisories               SeverityCounts `json:"advisories"`
	AdvisoriesProd           int            `json:"advisories_prod"`
	AdvisoriesDev            int            `json:"advisories_dev"`
	AdvisoriesByToolSeverity SeverityCounts `json:"advisories_by_tool_severity"`
	Occurrences              SeverityCounts `json:"occurrences"`
	ProjectAdvisorySum       SeverityCounts `json:"project_advisory_sum"`
	BandSource               string         `json:"band_source"`
	// PublisherOnly counts the advisories OSV does not have, and PublisherNotCompared those of
	// publishers that were not compared with OSV. Both are in the other totals too, and nil
	// without a check with the publishers.
	PublisherOnly        *SeverityCounts `json:"publisher_only,omitempty"`
	PublisherNotCompared *int            `json:"publisher_not_compared,omitempty"`
}

// ComputeTotals derives the reporting counts from the final normalized findings.
func ComputeTotals(f Findings) Totals {
	totals := Totals{BandSource: "tool"}
	useOrdering := EnrichedDetails(f.AdvisoryDetails)
	if useOrdering {
		totals.BandSource = "ordering"
	}
	repositoryBands := make(map[string]string)
	toolBands := make(map[string]string)
	prodIDs := make(map[string]struct{})
	devIDs := make(map[string]struct{})
	publisherOnly, notCompared := map[string]bool{}, map[string]bool{}
	copyCount, copiesComplete := 0, f.Remediation != nil && f.Remediation.Path != ""
	for i, project := range f.Projects {
		if f.Remediation != nil && i < len(f.Remediation.Projects) && f.Remediation.Projects[i].Copies == "partial" {
			copiesComplete = false
		}
		projectBands := make(map[string]string)
		for _, library := range project.Libraries {
			if len(library.Advisories) == 0 {
				continue
			}
			scopeIDs := prodIDs
			totals.Records++
			if library.Scope == "prod" {
				totals.RecordsProd++
			} else {
				totals.RecordsDev++
				scopeIDs = devIDs
			}
			if library.Fix.Available {
				totals.RecordsWithFix++
			}
			if library.AffectedCopies == nil {
				copiesComplete = false
			} else {
				copyCount += *library.AffectedCopies
			}
			recordBands := make(map[string]string, len(library.Advisories))
			for _, advisory := range library.Advisories {
				id := advisoryIdentity(advisory.IDs)
				band := advisory.Severity
				if useOrdering {
					band = AdvisoryBand(advisory)
				}
				scopeIDs[id] = struct{}{}
				if only := advisory.PublisherOnly(); only != nil && *only {
					publisherOnly[id] = true
				} else if only == nil && advisory.Source == SourcePublisher {
					notCompared[id] = true
				}
				keepStrongestBand(recordBands, id, band)
				keepStrongestBand(toolBands, id, advisory.Severity)
			}
			for id, band := range recordBands {
				totals.Occurrences.add(band)
				keepStrongestBand(projectBands, id, band)
			}
		}
		for id, band := range projectBands {
			totals.ProjectAdvisorySum.add(band)
			keepStrongestBand(repositoryBands, id, band)
		}
	}
	totals.RecordsWithoutFix = totals.Records - totals.RecordsWithFix
	if copiesComplete {
		totals.Copies = &copyCount
	}
	totals.AdvisoriesProd = len(prodIDs)
	totals.AdvisoriesDev = len(devIDs)
	for _, band := range repositoryBands {
		totals.Advisories.add(band)
	}
	if f.PublisherAdvisories != nil {
		totals.PublisherOnly, totals.PublisherNotCompared = new(SeverityCounts), new(len(notCompared))
		for id := range publisherOnly {
			totals.PublisherOnly.add(repositoryBands[id])
		}
	}
	for _, band := range toolBands {
		totals.AdvisoriesByToolSeverity.add(band)
	}
	return totals
}

func keepStrongestBand(bands map[string]string, id, band string) {
	if prior, ok := bands[id]; !ok || displayRank(band) > displayRank(prior) {
		bands[id] = band
	}
}
