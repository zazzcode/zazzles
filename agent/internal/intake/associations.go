package intake

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type projectCopies struct {
	Dir           string       `json:"dir"`
	Ecosystem     string       `json:"ecosystem"`
	Status        string       `json:"status"`
	Complete      bool         `json:"complete"`
	Reasons       []string     `json:"reasons"`
	Copies        []auditCopy  `json:"copies"`
	Records       []copyRecord `json:"records"`
	MemberReason  string       `json:"member_attribution_unavailable"`
	MemberClosure []struct {
		Dir string `json:"dir"`
	} `json:"member_closures"`
}

type auditCopy struct {
	ID          string          `json:"id"`
	Location    string          `json:"location"`
	Name        string          `json:"name"`
	Version     string          `json:"version"`
	Scope       string          `json:"scope"`
	Status      string          `json:"status"`
	Record      *packageVersion `json:"record"`
	AdvisoryIDs []string        `json:"advisory_ids"`
	Members     json.RawMessage `json:"members"`
	Paths       json.RawMessage `json:"paths"`
	Dependents  json.RawMessage `json:"dependents"`
}

type packageVersion struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type copyRecord struct {
	Record   packageVersion `json:"record"`
	Affected int            `json:"affected"`
	Complete bool           `json:"complete"`
}

type advisory struct {
	ID  string   `json:"id"`
	IDs []string `json:"ids"`
}

type advisoryFact struct {
	advisory
	raw json.RawMessage
}

func (s *capture) decodeCompanion(data []byte) error {
	var doc struct {
		Schema     string            `json:"schema"`
		Projects   []projectCopies   `json:"projects"`
		Candidates []json.RawMessage `json:"candidates"`
		Evaluator  int               `json:"candidate_evaluation_version"`
	}
	if err := json.Unmarshal(data, &doc); err != nil || doc.Schema != "zazzles.audit.remediation/v1" {
		return fmt.Errorf("invalid or unsupported Audit remediation schema")
	}
	for i := range doc.Projects {
		p := &doc.Projects[i]
		id := p.Ecosystem + ":" + p.Dir
		if s.copies[id] != nil || s.reports[id] == nil {
			return fmt.Errorf("duplicate or unexpected remediation project %q", id)
		}
		s.copies[id] = p
	}
	s.evaluator = doc.Evaluator
	s.assessments = make(map[string]candidateAssessment, len(doc.Candidates))
	for _, raw := range doc.Candidates {
		var p struct {
			Dir       string `json:"dir"`
			Ecosystem string `json:"ecosystem"`
			candidateAssessment
		}
		if err := json.Unmarshal(raw, &p); err != nil {
			return fmt.Errorf("decode strategy candidates: %w", err)
		}
		id := p.Ecosystem + ":" + p.Dir
		if _, seen := s.assessments[id]; seen || s.reports[id] == nil {
			return fmt.Errorf("duplicate or unexpected candidate project %q", id)
		}
		switch {
		case s.outdated != 0 || s.newer != 0:
			// Keep the project identity so intake can surface the evaluator recovery.
			s.assessments[id] = candidateAssessment{}
		case heldEcosystem(p.Ecosystem):
			// The assessment's reasons follow the hold's; its candidates are withheld from the
			// strategy as an evaluator recovery withholds them.
			s.assessments[id] = p.candidateAssessment
		default:
			s.candidates[id] = raw
			s.assessments[id] = p.candidateAssessment
		}
	}
	return nil
}

func (p *projectReport) strategy(id string, candidate json.RawMessage, copies *projectCopies) Strategy {
	s := Strategy{
		ProjectID: id, Maintenance: p.Maintenance, Publication: p.publication(), ReleaseAge: p.ReleaseAge,
		Libraries: p.Libraries, Candidates: candidate, Precision: "unavailable",
	}
	if copies != nil {
		s.Precision, s.CopyLimits = copies.Status, copies.Reasons
	}
	return s
}

func exactAssociations(id string, report *projectReport, copies *projectCopies) ([]Association, []string) {
	if copies == nil {
		return nil, []string{"installed copy evidence is unavailable"}
	}
	var reasons []string
	if copies.Status != "computed" || !copies.Complete {
		reasons = append(reasons, fmt.Sprintf("installed copy evidence is %s (%s)", copies.Status, strings.Join(copies.Reasons, ", ")))
	}
	if len(report.Workspaces) > 1 {
		members := make([]string, 0, len(copies.MemberClosure))
		for _, m := range copies.MemberClosure {
			members = append(members, m.Dir)
		}
		if copies.MemberReason != "" || !sameSet(report.Workspaces, members) {
			reasons = append(reasons, "installed copy workspace attribution is incomplete: "+copies.MemberReason)
		}
	}

	records := map[packageVersion][]advisoryFact{}
	for _, raw := range report.Libraries {
		var lib struct {
			packageVersion
			Advisories []json.RawMessage `json:"advisories"`
		}
		if err := json.Unmarshal(raw, &lib); err != nil {
			reasons = append(reasons, "invalid findings library")
			continue
		}
		for _, rawAdvisory := range lib.Advisories {
			a := advisoryFact{raw: rawAdvisory}
			if err := json.Unmarshal(rawAdvisory, &a.advisory); err != nil || !identity(a.ID) || !slices.Contains(a.IDs, a.ID) {
				reasons = append(reasons, fmt.Sprintf("missing primary advisory identity for %s@%s", lib.Name, lib.Version))
				continue
			}
			records[lib.packageVersion] = append(records[lib.packageVersion], a)
		}
	}
	observed := map[packageVersion]map[string]bool{}
	observedCopies := map[packageVersion]int{}
	associations := map[string]Association{}
	copyIDs := map[string]bool{}
	for _, c := range copies.Copies {
		if c.Status != "affected" {
			continue
		}
		if !strings.HasPrefix(c.ID, "c-") || !identity(c.ID) || c.Location == "" || c.Version == "" || c.Name == "" {
			reasons = append(reasons, fmt.Sprintf("missing exact installed copy identity at %q", c.Location))
			continue
		}
		if copyIDs[c.ID] {
			reasons = append(reasons, "duplicate installed copy "+c.ID)
			continue
		}
		copyIDs[c.ID] = true
		record := packageVersion{Name: c.Name, Version: c.Version}
		if c.Record != nil {
			record = *c.Record
		}
		observedCopies[record]++
		if len(c.AdvisoryIDs) == 0 {
			reasons = append(reasons, "affected copy has no advisory identity: "+c.ID)
		}
		for _, native := range c.AdvisoryIDs {
			matches := slices.DeleteFunc(slices.Clone(records[record]), func(a advisoryFact) bool {
				return !slices.Contains(a.IDs, native)
			})
			if len(matches) != 1 {
				reasons = append(reasons, fmt.Sprintf("copy %s advisory %s has %d matching findings records", c.ID, native, len(matches)))
				continue
			}
			a := matches[0]
			key := strings.Join([]string{"copy", id, c.ID, a.ID}, "|")
			if observed[record] == nil {
				observed[record] = map[string]bool{}
			}
			observed[record][a.ID] = true
			associations[key] = Association{
				Key: key, ProjectID: id, AdvisoryID: a.ID, CopyID: c.ID,
				Name: c.Name, Version: c.Version, Location: c.Location, PackageScope: c.Scope,
				Members: c.Members, Paths: c.Paths, Dependents: c.Dependents, Advisory: a.raw,
			}
		}
	}
	for record, advisories := range records {
		for _, a := range advisories {
			if !observed[record][a.ID] {
				reasons = append(reasons, fmt.Sprintf("finding %s@%s %s has no proven installed copy", record.Name, record.Version, a.ID))
			}
		}
	}
	for _, row := range copies.Records {
		if !row.Complete || row.Affected != observedCopies[row.Record] {
			reasons = append(reasons, fmt.Sprintf("installed copy count is incomplete for %s@%s", row.Record.Name, row.Record.Version))
		}
	}
	slices.Sort(reasons)
	return slices.Collect(maps.Values(associations)), slices.Compact(reasons)
}
