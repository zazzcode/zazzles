package cli

import (
	"cmp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
)

// publisherAnswers reads the saved check with the publishers. It is nil without one; a file that
// does not load was refused when the bundle was read.
func (b bundle) publisherAnswers() *publisher.Saved {
	if b.Manifest.PublisherAdvisories == nil {
		return nil
	}
	saved, err := publisher.Load(b.Raw[publisherAdvisoriesPath])
	if err != nil {
		return nil
	}
	return &saved
}

// publisherUndecided reports the versions of a package that a publisher's advisory leaves open.
func (b bundle) publisherUndecided() func(ecosystem, name, version string) bool {
	saved := b.publisherAnswers()
	if saved == nil {
		return func(string, string, string) bool { return false }
	}
	known := map[string][]publisher.Stated{}
	return func(ecosystem, name, version string) bool {
		stated, seen := known[name]
		if !seen {
			_, stated, _ = saved.Of(ecosystem, name)
			known[name] = stated
		}
		return slices.ContainsFunc(stated, func(s publisher.Stated) bool {
			return s.Decide(version, versionPolicy(ecosystem).Match) == publisher.Undecided
		})
	}
}

// addPublisherAdvisories adds the advisories that the publishers of the installed packages list and
// the audit tool does not report for the installed version, and the state of the check.
func (b bundle) addPublisherAdvisories(f *model.Findings, saved publisher.Saved) {
	undecided := []model.PublisherUndecided{}
	known := toolIDs(*f)
	for i := range f.Projects {
		if p := &f.Projects[i]; p.Status == "audited" {
			undecided = append(undecided, b.addProjectAdvisories(i, p, f.Scope, saved, known)...)
		}
	}
	f.PublisherAdvisories = publisherState(saved, undecided)
	foldPublisherFixes(f, &saved, false)
}

// toolIDs returns the ID list under which the audit tool reports an advisory of a package anywhere,
// so that a publisher's advisory for another version counts as the same one.
func toolIDs(f model.Findings) func(ecosystem, name string, ids []string) []string {
	type key struct{ registry, name, id string }
	known := map[key][]string{}
	for _, p := range f.Projects {
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				for _, id := range a.IDs {
					if at := (key{model.PackageURLType(p.Ecosystem), l.Name, id}); known[at] == nil {
						known[at] = a.IDs
					}
				}
			}
		}
	}
	return func(ecosystem, name string, ids []string) []string {
		for _, id := range ids {
			if found := known[key{model.PackageURLType(ecosystem), name, id}]; found != nil {
				return slices.Clone(found)
			}
		}
		return ids
	}
}

func (b bundle) addProjectAdvisories(i int, p *model.Project, scope string, saved publisher.Saved,
	known func(ecosystem, name string, ids []string) []string) (undecided []model.PublisherUndecided) {
	installed, _ := b.installedPackages(i, scope)
	copies := map[facts.RecordKey]publisher.Installed{}
	for _, in := range installed {
		if key := (facts.RecordKey{Name: in.Name, Version: in.Version}); in.Public {
			if prior, seen := copies[key]; seen {
				in.Direct = in.Direct || prior.Direct
				if prior.Scope == "prod" {
					in.Scope = "prod"
				}
			}
			copies[key] = in
		}
	}
	match := versionPolicy(p.Ecosystem).Match
	added := map[facts.RecordKey]bool{}
	for key, in := range copies {
		_, stated, _ := saved.Of(p.Ecosystem, in.Name)
		at := slices.IndexFunc(p.Libraries, func(l model.Library) bool { return l.Name == key.Name && l.Version == key.Version })
		for _, s := range stated {
			ids := advisoryIDs(s.Advisory)
			if at >= 0 && slices.ContainsFunc(p.Libraries[at].Advisories, func(a model.Advisory) bool { return shareID(a.IDs, ids) }) {
				continue
			}
			statement := model.PublisherStatement{Repository: s.Repository, Published: s.Published, Entries: s.Entries}
			switch s.Decide(in.Version, match) {
			case publisher.Undecided:
				undecided = append(undecided, model.PublisherUndecided{Project: p.Dir, Ecosystem: p.Ecosystem, Package: in.Name, Version: in.Version,
					ID: s.ID, Severity: publisherSeverity(s.Advisory), URL: s.URL, PublisherStatement: statement, EveryVersion: s.Unsettled()})
			case publisher.Affected:
				advisory := model.Advisory{IDs: known(p.Ecosystem, in.Name, ids), Severity: publisherSeverity(s.Advisory), CVSS: s.CVSS, CWE: s.CWE,
					Title: s.Title, URL: s.URL, Affected: s.Affected(), Source: model.SourcePublisher, Publisher: &statement}
				if fix := s.Fix(in.Version); fix != "" && p.Ecosystem == "python" {
					advisory.FixVersions = []string{fix}
				} else if fix != "" {
					advisory.Patched = ">=" + fix
				}
				if at < 0 {
					at = len(p.Libraries)
					p.Libraries = append(p.Libraries, model.Library{Name: in.Name, Version: in.Version, Scope: in.Scope, Direct: in.Direct,
						DirectnessUnknown: p.Ecosystem == "python", PythonVersion: p.Ecosystem == "python", Paths: []model.Path{}, Advisories: []model.Advisory{},
						Fix: model.Fix{Package: in.Name, Change: "unknown", Source: "tool", Unresolved: []string{}}})
					added[key] = true
				}
				p.Libraries[at].Advisories = append(p.Libraries[at].Advisories, advisory)
			}
		}
	}
	if len(added) > 0 && model.NodeEcosystem(p.Ecosystem) {
		if graph, err := readNodeGraph(*p, b.Raw[b.Manifest.Projects[i].Lock.Path], b.yarnDeclarationBytes(i)); err == nil {
			paths := facts.DependencyPaths(graph, added, scope == "prod")
			for n := range p.Libraries {
				if l := &p.Libraries[n]; added[facts.RecordKey{Name: l.Name, Version: l.Version}] {
					l.SetPaths(paths[facts.RecordKey{Name: l.Name, Version: l.Version}])
				}
			}
		}
	}
	model.SortLibraries(p.Libraries)
	p.Counts = model.Count(p.Libraries)
	return undecided
}

func advisoryIDs(a publisher.Advisory) []string {
	if a.CVE != "" {
		return []string{a.ID, a.CVE}
	}
	return []string{a.ID}
}

func shareID(a, b []string) bool {
	return slices.ContainsFunc(a, func(id string) bool { return slices.Contains(b, id) })
}

// publisherSeverity uses Audit's names for the bands.
func publisherSeverity(a publisher.Advisory) string {
	if a.Severity == "medium" {
		return "moderate"
	}
	return cmp.Or(a.Severity, "unknown")
}

func publisherState(saved publisher.Saved, undecided []model.PublisherUndecided) *model.PublisherAdvisories {
	out := &model.PublisherAdvisories{State: saved.State(len(undecided) > 0), Packages: len(saved.Packages), Repositories: len(saved.Repositories),
		NotChecked: []model.PublisherNotChecked{}, Undecided: undecided}
	for _, r := range saved.Repositories {
		if r.FetchedAt == "" {
			continue
		}
		out.RepositoriesAnswered++
		if out.From == "" || r.FetchedAt < out.From {
			out.From = r.FetchedAt
		}
		out.To = max(out.To, r.FetchedAt)
	}
	for _, g := range saved.Gaps {
		out.NotChecked = append(out.NotChecked, model.PublisherNotChecked{Project: g.Project, Ecosystem: g.Ecosystem, Reason: g.Reason})
	}
	for _, p := range saved.Packages {
		if p.State == publisher.Checked {
			out.PackagesChecked++
			continue
		}
		out.NotChecked = append(out.NotChecked, model.PublisherNotChecked{Ecosystem: p.Ecosystem, Package: p.Name, Repositories: p.Repositories,
			Reason: p.State, Cause: p.Cause})
	}
	for _, p := range saved.NotPublic {
		out.NotChecked = append(out.NotChecked, model.PublisherNotChecked{Project: p.Project, Ecosystem: p.Ecosystem, Package: p.Name, Version: p.Version,
			Reason: publisher.NotPublic})
	}
	slices.SortStableFunc(out.Undecided, func(a, b model.PublisherUndecided) int {
		return cmp.Or(strings.Compare(a.Project, b.Project), strings.Compare(a.Ecosystem, b.Ecosystem), strings.Compare(a.Package, b.Package),
			strings.Compare(a.Version, b.Version), strings.Compare(a.ID, b.ID))
	})
	return out
}

// foldPublisherFixes makes the fix of each record hold for the advisories of the package's
// publishers: the target rises to the fixes they name until none of them leaves it affected or
// open. Without the saved answers the advisories in the records take their place. After enrichment
// the fix from before is kept as the tool's.
func foldPublisherFixes(f *model.Findings, saved *publisher.Saved, enriched bool) {
	if f.PublisherAdvisories == nil {
		return
	}
	for i := range f.Projects {
		p := &f.Projects[i]
		for n := range p.Libraries {
			l := &p.Libraries[n]
			var stated []publisher.Stated
			if saved != nil {
				_, stated, _ = saved.Of(p.Ecosystem, l.Name)
			} else {
				stated = recordStatements(*f, p.Ecosystem, l.Name)
			}
			fix, changed := foldFix(*l, stated, versionPolicy(p.Ecosystem))
			if !changed {
				continue
			}
			if enriched && l.ToolFix == nil {
				original := l.Fix
				l.ToolFix = &original
			}
			l.Fix = fix
		}
	}
}

// recordStatements reads the publishers' advisories of a package from the records alone.
func recordStatements(f model.Findings, ecosystem, name string) (stated []publisher.Stated) {
	for _, p := range f.Projects {
		if model.PackageURLType(p.Ecosystem) != model.PackageURLType(ecosystem) {
			continue
		}
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				if l.Name != name || a.Publisher == nil || slices.ContainsFunc(stated, func(s publisher.Stated) bool { return s.ID == a.ID() }) {
					continue
				}
				if line, named := publisher.Match(ecosystem, name, a.Publisher.Entries); named {
					stated = append(stated, publisher.Stated{Advisory: publisher.Advisory{ID: a.ID()}, Line: line})
				}
			}
		}
	}
	return stated
}

func foldFix(l model.Library, stated []publisher.Stated, policy facts.VersionPolicy) (model.Fix, bool) {
	// An advisory that settles no version would block every target.
	stated = slices.DeleteFunc(slices.Clone(stated), func(s publisher.Stated) bool { return s.Unsettled() })
	fix := l.Fix
	parent := fix.Available && fix.Package != "" && fix.Package != l.Name
	affected := slices.ContainsFunc(stated, func(s publisher.Stated) bool { return s.State(l.Version) == publisher.Affected })
	if len(stated) == 0 || len(l.Advisories) == 0 {
		return fix, false
	}
	target := fix.Target
	if parent {
		target = l.Version
	}
	// A target is sought only when there is one to check or a finding to clear.
	for !parent && (affected || target != "") {
		at := cmp.Or(target, l.Version)
		next, blocked := "", false
		for _, s := range stated {
			if s.State(at) == publisher.Clear {
				continue
			}
			named := s.Fix(at)
			blocked = blocked || named == ""
			if named != "" && (next == "" || policy.Compare(named, next) > 0) {
				next = named
			}
		}
		if blocked {
			target = ""
			break
		}
		if next == "" {
			break
		}
		target = next
	}

	unresolved := slices.Clone(fix.Unresolved)
	if target == "" {
		// No release is known to clear the record, so nothing in it is resolved.
		for _, a := range l.Advisories {
			unresolved = append(unresolved, a.IDs[0])
		}
	}
	at := cmp.Or(target, l.Version)
	for _, s := range stated {
		id := s.ID
		if own := slices.IndexFunc(l.Advisories, func(a model.Advisory) bool { return slices.Contains(a.IDs, s.ID) }); own >= 0 {
			id = l.Advisories[own].IDs[0]
		}
		if s.State(at) != publisher.Clear {
			unresolved = append(unresolved, id)
		}
	}
	slices.Sort(unresolved)
	unresolved = slices.Compact(unresolved)
	if parent {
		changed := len(unresolved) != len(fix.Unresolved)
		fix.Unresolved = unresolved
		return fix, changed
	}
	if target == fix.Target && len(unresolved) == len(fix.Unresolved) {
		return fix, false
	}
	if unresolved == nil {
		unresolved = []string{}
	}
	fix = model.Fix{Package: l.Name, Change: "unknown", Source: model.SourcePublisher, Unresolved: unresolved}
	if target != "" {
		fix.Available, fix.Target, fix.Change = true, target, policy.ChangeSize(l.Version, target)
	}
	return fix, true
}

// publisherClear returns, for one project of a comparison side, whether the saved check shows a
// version clear of an advisory. A package's publisher that answered and no longer lists the
// advisory has withdrawn it.
func publisherClear(saved *publisher.Saved, ecosystem string) func(name, version string, ids []string) bool {
	if saved == nil {
		return nil
	}
	return func(name, version string, ids []string) bool {
		p, stated, found := saved.Of(ecosystem, name)
		return found && p.State == publisher.Checked && !slices.ContainsFunc(stated, func(s publisher.Stated) bool {
			return shareID(ids, advisoryIDs(s.Advisory)) && s.Decide(version, versionPolicy(ecosystem).Match) != publisher.Clear
		})
	}
}
