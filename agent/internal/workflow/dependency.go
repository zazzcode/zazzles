package workflow

import (
	"errors"
	"fmt"
	"slices"
)

// Scope qualification belongs to the dependency evidence profile. Other
// finding sources can keep the same transition rules with different proof.
func indexScopes(v Inventory, tree string, projects []string) (map[string]Scope, error) {
	if v.Tree != tree || len(v.Scopes) == 0 {
		return nil, errors.New("scope evidence is tied to a different tree or empty")
	}
	out := make(map[string]Scope, len(v.Scopes))
	locks := map[string]string{}
	receipts := map[string]bool{}
	for _, p := range v.Scopes {
		k := scopeKey(p.Project, p.Scope)
		if !slices.Contains(projects, p.Project) || (p.Scope != "all" && p.Scope != "production") ||
			out[k].Scope != "" || !isDigest(p.Evidence) || receipts[p.Evidence] {
			return nil, errors.New("unknown or duplicate project scope receipt")
		}
		switch p.Status {
		case "audited":
			if !isDigest(p.Lock) || locks[p.Project] != "" && locks[p.Project] != p.Lock {
				return nil, errors.New("audit scopes have missing or different lock identities")
			}
			if p.Scope == "all" && p.Associations == nil || p.Associations != nil &&
				(!unique(p.Associations) || slices.ContainsFunc(p.Associations, func(key string) bool { return !isDigest(key) })) {
				return nil, errors.New("all-scope Audit evidence requires an exact association inventory")
			}
			locks[p.Project] = p.Lock
		case "failed", "unsupported", "missing", "excluded":
			if !label(p.Reason) {
				return nil, errors.New("incomplete project scope requires a reason")
			}
		default:
			return nil, errors.New("unknown project scope status")
		}
		for _, signal := range p.Strategies {
			if p.Status != "audited" || p.Scope != "all" || signal.Evidence != p.Evidence {
				return nil, errors.New("strategy signal differs from its qualified Audit scope")
			}
		}
		out[k], receipts[p.Evidence] = p, true
	}
	for _, project := range projects {
		a, p := out[scopeKey(project, "all")], out[scopeKey(project, "production")]
		if a.Status == "audited" && p.Status == "audited" &&
			slices.ContainsFunc(p.Associations, func(key string) bool { return !slices.Contains(a.Associations, key) }) {
			return nil, errors.New("production associations do not reconcile with the all scope")
		}
	}
	return out, nil
}

func scopeKey(project, scope string) string { return project + "\x00" + scope }

func (s *State) inventory(v Inventory) error {
	status, err := indexScopes(v, s.Base, s.Input.Projects)
	if err != nil {
		return err
	}
	s.coverage = status
	if s.Base == s.Input.Base {
		expected := map[string]map[string]bool{}
		for _, f := range s.Input.Findings {
			if expected[f.Project] == nil {
				expected[f.Project] = map[string]bool{}
			}
			expected[f.Project][f.Association] = true
		}
		for _, project := range s.Input.Projects {
			key := scopeKey(project, "all")
			receipt := status[key]
			ledger := expected[project]
			if receipt.Status == "audited" && (len(receipt.Associations) != len(ledger) ||
				slices.ContainsFunc(receipt.Associations, func(key string) bool { return !ledger[key] })) {
				receipt.Status, receipt.Reason = "failed", "original Audit associations do not match the run finding ledger"
				status[key] = receipt
			}
		}
		s.originCoverage = status
	}
	return nil
}

func audited(inventory map[string]Scope, p string) bool {
	return inventory[scopeKey(p, "all")].Status == "audited" &&
		inventory[scopeKey(p, "production")].Status == "audited"
}

func (s *State) covered(project string) bool { return audited(s.coverage, project) }

func (s *State) rebase(change Rebase) error {
	if !isDigest(change.Base) || !isDigest(change.Evidence) || change.Base == s.Base {
		return errors.New("rebase requires a different tree and evidence")
	}
	for _, item := range s.Items {
		if item.execution != nil && item.Disposition != "verified" {
			return errors.New("rebase requires reconciliation of outstanding effects")
		}
	}
	s.Base = change.Base
	s.coverage = map[string]Scope{}
	for _, item := range s.Items {
		item.execution, item.dispatchClaim, item.applied, item.GroupedBy = nil, "", false, ""
		if item.Disposition == "verified" || item.Disposition == "recheck" {
			item.Disposition = "recheck"
			if item.Candidate == s.Base {
				item.Disposition = "verified"
			}
			continue
		}
		resetWork(item)
	}
	return nil
}

func resetWork(item *Item) {
	if item.PlanReview.Verdict == "ready" {
		item.Rounds = 0
		clear(item.reviewers)
	}
	item.Plan, item.PlanReview = Plan{}, Review{}
	item.Trial, item.baseline, item.coverage = nil, nil, nil
	if item.Refactor {
		item.Tasks = []string{"design", "coverage", "migration"}
	}
	item.Blocker, item.Disposition, item.GroupedBy = nil, "open", ""
	clear(item.artifacts)
	clear(item.reviews)
	clear(item.approvals)
}

func (s *State) qualify(v Verification, before, after string, projects, targets []string) error {
	if !isDigest(v.After) || len(targets) != 0 && v.After == before || v.Before != before || v.After != after ||
		!isDigest(v.Evidence) || v.Regressions == nil || *v.Regressions != 0 {
		return errors.New("verification requires exact trees, comparison and zero regressions")
	}
	if len(v.Targets) != len(targets) {
		return errors.New("verification target set differs from objective")
	}
	seen := make(map[string]bool, len(targets))
	for _, target := range v.Targets {
		if !slices.Contains(targets, target.ID) || seen[target.ID] || target.Outcome != "cleared" {
			return errors.New("verification target is foreign, duplicate or open")
		}
		seen[target.ID] = true
	}
	scopes, err := indexScopes(v.Scope, after, projects)
	if err != nil {
		return err
	}
	for _, project := range projects {
		if !audited(scopes, project) {
			return fmt.Errorf("verification missing required scope for %s", project)
		}
	}
	for _, id := range targets {
		f := s.Items[id]
		for _, scope := range []string{"all", "production"} {
			if slices.Contains(scopes[scopeKey(f.Project, scope)].Associations, f.Association) {
				return fmt.Errorf("original Audit association remains in candidate scope for %s", id)
			}
		}
	}
	return nil
}

func matchesBehavior(b Behavior, baseline *Behavior, tree string) bool {
	return baseline != nil && validBehavior(b, tree) && b.Check == baseline.Check &&
		b.Cases == baseline.Cases && b.Evidence != baseline.Evidence
}

func (s *State) verify(i *Item, v Verification) error {
	if i.execution == nil || !i.applied || !s.covered(i.Project) {
		return errors.New("verification requires an exact applied candidate and baseline scopes")
	}
	targets := append([]string{i.ID}, i.Plan.Covers...)
	if err := s.qualify(v, s.Base, i.execution.Candidate, []string{i.Project}, targets); err != nil {
		return err
	}
	if !matchesBehavior(v.Checks, i.baseline, v.After) || len(v.CombinedChecks) != 0 {
		return errors.New("verification behavior differs from baseline assertions")
	}
	for _, id := range targets {
		member := s.Items[id]
		member.Disposition, member.Candidate, member.verifiedBefore, member.baseline = "verified", v.After, v.Before, i.baseline
	}
	return nil
}

func (s *State) reaffirm(i *Item, v Verification) error {
	if !s.covered(i.Project) {
		return errors.New("reverification requires current baseline scope evidence")
	}
	if err := s.qualify(v, i.verifiedBefore, s.Base, []string{i.Project}, []string{i.ID}); err != nil {
		return err
	}
	if !matchesBehavior(v.Checks, i.baseline, v.After) || len(v.CombinedChecks) != 0 {
		return errors.New("reverification behavior differs from baseline assertions")
	}
	i.Disposition, i.Candidate = "verified", v.After
	return nil
}

func (s *State) finalize(v Verification) error {
	for _, project := range s.Input.Projects {
		if !audited(s.originCoverage, project) {
			return errors.New("finalization requires qualified original project scopes")
		}
	}
	var targets []string
	for _, i := range s.Items {
		if i.Disposition != "verified" {
			return errors.New("run has an open finding")
		}
		targets = append(targets, i.ID)
	}
	type group struct {
		cases    int
		receipts map[string]bool
	}
	baselines := map[string]group{}
	for _, id := range targets {
		entry := s.Items[id].baseline
		grouped, exists := baselines[entry.Check]
		if exists && grouped.cases != entry.Cases {
			return errors.New("inconsistent baseline assertion counts for one check")
		}
		if !exists {
			grouped = group{cases: entry.Cases, receipts: map[string]bool{}}
		}
		grouped.receipts[entry.Evidence] = true
		baselines[entry.Check] = grouped
	}
	if err := s.qualify(v, s.Input.Base, v.After, s.Input.Projects, targets); err != nil {
		return err
	}
	if len(v.CombinedChecks) != len(baselines) || v.Checks != (Behavior{}) {
		return errors.New("final proof requires exactly the combined baseline checks")
	}
	for _, check := range v.CombinedChecks {
		expected, ok := baselines[check.Check]
		if !ok || !validBehavior(check, v.After) || check.Cases != expected.cases || expected.receipts[check.Evidence] {
			return errors.New("final proof missing or mismatched behavior evidence")
		}
		delete(baselines, check.Check)
	}
	s.final = v.After
	return nil
}
