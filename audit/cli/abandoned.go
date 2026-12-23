package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

// attachPublisherStatus compares the abandonment in composer.lock, which is as old as each entry,
// with Packagist's current one. A live run with remediation facts reads it for every locked public
// package; a replay uses the saved answers. No recommendation, advisory count or exit code uses
// it. A package that only Packagist marks counts as one more package record, as every
// abandonment-only record does.
func (b bundle) attachPublisherStatus(f *model.Findings) {
	if b.candidates == nil {
		return
	}
	dropPublisherStatusLimits(f)
	for i := range f.Projects {
		p := &f.Projects[i]
		if p.Ecosystem != "php" || p.Tool.Name != run.Composer || p.Status == "excluded" || i >= len(b.Manifest.Projects) {
			continue
		}
		pr := b.Manifest.Projects[i]
		if pr.Lock == nil || pr.Composer == nil {
			continue
		}
		graph, err := composer.CopyGraph(b.Raw[pr.Composer.Path], b.Raw[pr.Lock.Path])
		if err != nil {
			continue
		}
		var names []string
		for name, node := range graph.Nodes {
			if node.Public && (f.Scope != "prod" || node.Scope == "prod") && (f.Scope != "dev" || node.Scope == "dev") {
				names = append(names, name)
			}
		}
		slices.Sort(names)
		if s := b.candidates; s.live != nil {
			s.live.ReadPublisherStatus(s.ctx, names)
			s.snapshot = s.live.Snapshot()
		}
		unread := 0
		for _, name := range names {
			status, asked := b.candidates.snapshot.PublisherStatus[name]
			if !asked {
				continue
			}
			at := slices.IndexFunc(p.Libraries, func(l model.Library) bool { return l.Name == name })
			locked := at >= 0 && p.Libraries[at].Abandoned != nil && !p.Libraries[at].Abandoned.NotInLock
			switch {
			case status.Reason != "":
				unread++
				if locked {
					mark := *p.Libraries[at].Abandoned
					mark.Packagist = model.PackagistUnknown
					p.Libraries[at].Abandoned = &mark
				}
			case locked:
				mark := *p.Libraries[at].Abandoned
				mark.Packagist = model.PackagistNotAbandoned
				if status.Abandoned {
					mark.Packagist = model.PackagistAbandoned
					if mark.Replacement == "" {
						mark.Replacement = status.Replacement
					}
				}
				p.Libraries[at].Abandoned = &mark
			case status.Abandoned:
				if at < 0 {
					node := graph.Nodes[name]
					p.Libraries = append(p.Libraries, model.Library{Name: name, Version: node.Version, Scope: node.Scope,
						Direct: slices.ContainsFunc(graph.Edges, func(e facts.Edge) bool { return e.From == "" && e.Name == name }),
						Paths:  []model.Path{}, Advisories: []model.Advisory{},
						Fix: model.Fix{Change: "unknown", Source: "tool", Unresolved: []string{}}})
					at = len(p.Libraries) - 1
					p.Counts.Libraries++
				}
				p.Libraries[at].Abandoned = &model.Abandoned{Replacement: status.Replacement, Packagist: model.PackagistAbandoned, NotInLock: true}
			}
		}
		// Records without a rank keep their name order after the ranked ones.
		if at := slices.IndexFunc(p.Libraries, func(l model.Library) bool { return l.Rank == 0 }); at >= 0 {
			model.SortLibraries(p.Libraries[at:])
		}
		if unread > 0 {
			f.Limits = append(f.Limits, fmt.Sprintf("%s%s: it is unknown for %d of %d packages; composer.lock can be older",
				publisherStatusLimit, p.Dir, unread, len(names)))
		}
	}
}

// publisherStatusLimit starts the limit that names how many packages have no answer.
const publisherStatusLimit = "current abandonment on Packagist, "

func dropPublisherStatusLimits(f *model.Findings) {
	f.Limits = slices.DeleteFunc(f.Limits, func(l string) bool { return strings.HasPrefix(l, publisherStatusLimit) })
}

// dropPackagistOnly removes the packages that only Packagist marks. The audit tool did not report
// them, so the copy and candidate evaluation never reads them, live or in a replay.
func dropPackagistOnly(f *model.Findings) {
	for i := range f.Projects {
		p := &f.Projects[i]
		before := len(p.Libraries)
		p.Libraries = slices.DeleteFunc(p.Libraries, func(l model.Library) bool { return !l.FromAudit() })
		p.Counts.Libraries -= before - len(p.Libraries)
	}
}

// stripPublisherStatus gives saved findings the abandonment that the tool evidence holds: the
// packages only Packagist marks go, and every other mark is the one of the lock file.
func stripPublisherStatus(raw model.Findings, saved *model.Findings) {
	dropPublisherStatusLimits(saved)
	dropPackagistOnly(saved)
	for i := range saved.Projects {
		p := &saved.Projects[i]
		for j := range p.Libraries {
			l := &p.Libraries[j]
			if l.Abandoned == nil || l.Abandoned.Packagist == "" {
				continue
			}
			l.Abandoned = nil
			if i >= len(raw.Projects) {
				continue
			}
			if at := slices.IndexFunc(raw.Projects[i].Libraries, func(r model.Library) bool { return r.Name == l.Name }); at >= 0 {
				l.Abandoned = raw.Projects[i].Libraries[at].Abandoned
			}
		}
	}
}
