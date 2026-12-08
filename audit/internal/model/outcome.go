package model

// GateHit describes one advisory meeting the saved failure threshold.
type GateHit struct {
	Dir, Ecosystem, Package, Version, ID, Severity string
}

// GateHits returns matching advisories in report order.
func (f Findings) GateHits() []GateHit {
	var hits []GateHit
	if f.FailOn == "" {
		return hits
	}
	for _, project := range f.Projects {
		if project.Status != "audited" {
			continue
		}
		for _, library := range project.Libraries {
			for _, a := range library.Advisories {
				severity := a.Severity
				// Findings older than advisory_details carry no ordering, so "" behaves like enrichment.
				if (f.AdvisoryDetails == "" || EnrichedDetails(f.AdvisoryDetails)) && a.Ordering != nil && a.Ordering.Score != nil {
					severity = a.Ordering.Band
					if severity == "medium" {
						severity = "moderate"
					}
				}
				if SeverityRank(severity) >= SeverityRank(f.FailOn) {
					if SeverityRank(severity) == 6 {
						severity = "unknown"
					}
					hits = append(hits, GateHit{project.Dir, project.Ecosystem, library.Name, library.Version, a.IDs[0], severity})
				}
			}
		}
	}
	return hits
}

// ExitCode gives project coverage priority over threshold failures.
func (f Findings) ExitCode() int {
	if f.DiscoveryIncomplete {
		return 3
	}
	audited := false
	for _, p := range f.Projects {
		switch p.Status {
		case "audited":
			audited = true
		case "excluded":
		default:
			return 3
		}
	}
	if !audited {
		return 3
	}
	if len(f.GateHits()) > 0 {
		return 1
	}
	return 0
}
