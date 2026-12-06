package facts

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type groupRank struct{ severity, library int }

type candidateGroupData struct {
	group   CandidateGroup
	rank    groupRank
	covered map[CandidateCopy]bool
	records map[RecordKey]bool
}

func candidateGroups(project model.Project, copies []Copy, assessments []CandidateAssessment) []CandidateGroup {
	ranks := make(map[RecordKey]groupRank)
	for _, library := range project.Libraries {
		rank := groupRank{library: library.Rank}
		if rank.library <= 0 {
			rank.library = math.MaxInt
		}
		for _, advisory := range library.Advisories {
			band := model.AdvisoryBand(advisory)
			if band == "medium" {
				band = "moderate"
			}
			if severity := model.SeverityRank(band); severity <= model.SeverityRank("critical") {
				rank.severity = max(rank.severity, severity)
			}
		}
		ranks[RecordKey{library.Name, library.Version}] = rank
	}
	scopes := make(map[string]string)
	for _, copy := range copies {
		scopes[copy.Location] = copy.Scope
	}
	groups := make(map[string]*candidateGroupData)
	for _, assessment := range assessments {
		for _, result := range assessment.Results {
			if result.Status != candidateFound {
				continue
			}
			group := addGroup(groups, project, result)
			copy := CandidateCopy{assessment.Location, assessment.Record}
			if !group.covered[copy] {
				group.group.Covered = append(group.group.Covered, copy)
				group.covered[copy] = true
			}
			group.records[assessment.Record] = true
			rank := ranks[assessment.Record]
			group.rank.severity = max(group.rank.severity, rank.severity)
			group.rank.library = min(group.rank.library, rank.library)
			if scope := scopes[assessment.Location]; group.group.Scope == "" {
				group.group.Scope = scope
			} else if scope == "unknown" || group.group.Scope == "unknown" {
				group.group.Scope = "unknown"
			} else if group.group.Scope != scope {
				group.group.Scope = "all"
			}
		}
	}
	ordered := make([]*candidateGroupData, 0, len(groups))
	for _, group := range groups {
		for _, copy := range copies {
			if copy.Status != "affected" || copy.Record == nil || !group.records[*copy.Record] {
				continue
			}
			ref := CandidateCopy{copy.Location, *copy.Record}
			if !group.covered[ref] {
				group.group.Uncovered = append(group.group.Uncovered, ref)
			}
		}
		ordered = append(ordered, group)
	}
	slices.SortFunc(ordered, func(a, b *candidateGroupData) int {
		return cmp.Or(cmp.Compare(b.rank.severity, a.rank.severity), cmp.Compare(a.rank.library, b.rank.library), cmp.Compare(a.group.ID, b.group.ID))
	})
	out := make([]CandidateGroup, 0, len(ordered))
	for _, group := range ordered {
		out = append(out, group.group)
	}
	return out
}

func addGroup(groups map[string]*candidateGroupData, project model.Project, result CandidateResult) *candidateGroupData {
	identity := strings.Join([]string{project.Dir, project.Ecosystem, result.Package, result.Location, result.Action, result.Target}, "\x00")
	hash := sha256.Sum256([]byte(identity))
	id := hex.EncodeToString(hash[:])
	if known := groups[id]; known != nil {
		return known
	}
	group := &candidateGroupData{
		group: CandidateGroup{
			ID: id, Action: result.Action, Package: result.Package, Location: result.Location,
			Current: result.Current, Target: result.Target, ChangeSize: result.ChangeSize, Basis: result.Basis,
			Declared: result.Declared, ManifestEdit: result.ManifestEdit, Covered: []CandidateCopy{}, Uncovered: []CandidateCopy{},
		},
		rank:    groupRank{library: math.MaxInt},
		covered: make(map[CandidateCopy]bool), records: make(map[RecordKey]bool),
	}
	groups[id] = group
	return group
}
