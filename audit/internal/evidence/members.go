package evidence

import (
	"cmp"
	"path"
	"regexp"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Excluded member lock codes, closed lists.
const (
	limitExcludedLock   = "excluded_lock:"
	excludedReason      = "member_lock_not_audited"
	excludedNextStep    = "audit_member_separately"
	gapOpen             = "open"
	gapUnverified       = "context_unverified_by_audit"
	linkLinked          = "linked"
	linkStale           = "stale_digest"
	linkUnmatched       = "unmatched"
	recoveryReaudit     = "reaudit_member_at_this_lock"
	contextNotCaptured  = "context_not_captured"
	legacyExcludedLocks = "excluded_locks"
)

// memberLimitText is discovery's limit for an excluded member lock: owner, ecosystem, and the
// member and lock relative to the owner.
var memberLimitText = regexp.MustCompile(`^(.+) \(([a-z]+)\): workspace member (.+) keeps its own lockfile (.+); it is not audited$`)

// excludedLocks lists the member locks discovery excluded: the run's capture, and for a bundle
// that predates it, each lock its limits name, with null size, digest and declarations.
func excludedLocks(in Input) ([]ExcludedLock, []string) {
	out := []ExcludedLock{}
	var limits []string
	captured := map[string]bool{}
	keep := func(owner string) bool { return in.Project == "" || in.Project == owner }
	if in.Run != nil {
		for _, l := range in.Run.ExcludedLocks {
			captured[l.Path] = true
			if !keep(l.Owner) {
				continue
			}
			x := ExcludedLock{Owner: model.CleanText(l.Owner), Member: model.CleanText(l.Member), Path: model.CleanText(l.Path),
				Size: l.Size, SHA256: optional(l.SHA256)}
			// A lock the run could not read has no digest and no declarations checked.
			if l.SHA256 != "" {
				x.DeclaredNotLocked = []string{}
				for _, name := range l.DeclaredNotLocked {
					x.DeclaredNotLocked = append(x.DeclaredNotLocked, model.CleanText(name))
				}
			}
			out = append(out, x)
		}
	}
	for _, limit := range in.Findings.Limits {
		m := memberLimitText.FindStringSubmatch(limit)
		if m == nil {
			continue
		}
		owner := model.CleanText(m[1])
		lockPath := path.Join(owner, model.CleanText(m[4]))
		if captured[lockPath] || !keep(owner) {
			continue
		}
		captured[lockPath] = true
		out = append(out, ExcludedLock{Owner: owner, Member: path.Join(owner, model.CleanText(m[3])), Path: lockPath})
		limits = append(limits, limitLegacyBundle+legacyExcludedLocks)
	}
	for i := range out {
		out[i].Reason, out[i].DeploymentGap, out[i].NextStep = excludedReason, gapOpen, excludedNextStep
		limits = append(limits, limitExcludedLock+out[i].Owner+":"+out[i].Member)
	}
	slices.SortFunc(out, func(a, b ExcludedLock) int {
		return cmp.Or(cmp.Compare(a.Owner, b.Owner), cmp.Compare(a.Member, b.Member), cmp.Compare(a.Path, b.Path))
	})
	return out, limits
}

// addDrift reports each captured manifest declaration its lock lacks as declared_not_locked,
// once: a name the lock's own root check already reports is not repeated.
func addDrift(g *Graph, dir string, drift []Drift) {
	type key struct{ from, name string }
	seen := map[key]bool{}
	for _, edge := range g.InconsistentEdges {
		if edge.Project == dir && edge.Reason == inconsistentUnlocked {
			seen[key{edge.From, edge.Name}] = true
		}
	}
	for _, d := range drift {
		k := key{model.CleanText(d.Manifest), model.CleanText(d.Name)}
		if seen[k] {
			continue
		}
		seen[k] = true
		g.InconsistentEdges = append(g.InconsistentEdges, InconsistentEdge{Project: dir, From: k.from, Name: k.name,
			Range: model.CleanText(d.Range), Reason: inconsistentUnlocked})
	}
}

// lockEcosystem names the package manager of a Node lockfile by its name.
func lockEcosystem(lockPath string) string {
	name := path.Base(lockPath)
	if name == "bun.lock" || name == "bun.lockb" {
		// Bun's lockfiles are recognized and not read, so the table does not name them.
		return "bun"
	}
	return model.NodeLockEcosystem(name)
}

// Link adds the observations of separately audited bundles to each excluded lock. A linked
// project matches a member by target-relative directory and ecosystem: a project at the
// member's own directory, or the root project "." of a bundle whose target directory has the
// member directory's name, which is how an isolated member audit is saved. Only an equal lock
// digest links; a matching directory at another digest is stale. The owner's counts never
// change and the deployment gap stays open. The result is printed, never saved.
func Link(e Evidence, linked []LinkedBundle) Evidence {
	locks := slices.Clone(e.Exposure.ExcludedLocks)
	for i, lock := range locks {
		observations := []LinkedObservation{}
		for _, b := range linked {
			for _, p := range b.Projects {
				if p.Ecosystem != lockEcosystem(lock.Path) || p.Dir != lock.Member && (p.Dir != "." || b.Target != path.Base(lock.Member)) {
					continue
				}
				observations = append(observations, observe(lock, b, p))
			}
		}
		if len(observations) == 0 {
			observations = append(observations, LinkedObservation{Result: linkUnmatched, DeploymentGap: gapOpen, DeploymentGapReason: gapUnverified})
		}
		slices.SortStableFunc(observations, func(a, b LinkedObservation) int {
			return cmp.Or(cmp.Compare(a.Result, b.Result), compareOptional(a.SideID, b.SideID), compareOptional(a.Project, b.Project))
		})
		locks[i].Links = observations
	}
	e.Exposure.ExcludedLocks = locks
	return e
}

// observe is one linked project's observation of an excluded lock whose directory it matches.
func observe(lock ExcludedLock, b LinkedBundle, p LinkedProject) LinkedObservation {
	o := LinkedObservation{SideID: text(b.SideID), Project: text(p.Dir), LockSHA256: optional(p.LockSHA256),
		DeploymentGap: gapOpen, DeploymentGapReason: gapUnverified}
	if lock.SHA256 == nil || *lock.SHA256 != p.LockSHA256 {
		o.Result, o.Recovery = linkStale, text(recoveryReaudit)
		return o
	}
	o.Result = linkLinked
	if b.Context != nil {
		o.InstallationContext = b.Context
	} else {
		o.ContextReason = text(contextNotCaptured)
	}
	scopes, consistency := p.Scopes, p.Consistency
	o.Scopes, o.LockConsistency = &scopes, &consistency
	return o
}
