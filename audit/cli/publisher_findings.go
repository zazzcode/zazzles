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
		if p := &f.Projects[i]; p.Status == "audited" || partlyAudited(*p) {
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
		registry := model.PackageURLType(p.Ecosystem)
		if registry == "" {
			continue
		}
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				for _, id := range a.IDs {
					if at := (key{registry, l.Name, id}); known[at] == nil {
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
		if key := recordKey(p.Ecosystem, in.Name, in.Version); in.Public {
			if prior, seen := copies[key]; seen {
				in.Version, in.Direct = prior.Version, in.Direct || prior.Direct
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
		at := slices.IndexFunc(p.Libraries, func(l model.Library) bool { return recordKey(p.Ecosystem, l.Name, l.Version) == key })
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
					p.Libraries = append(p.Libraries, model.Library{Name: in.Name, Version: in.Version, Scope: in.Scope, Direct: in.Direct && p.Ecosystem != "python",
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

// recordKey identifies a record. Python tools can write a version in another way than the input does.
func recordKey(ecosystem, name, version string) facts.RecordKey {
	if ecosystem == "python" {
		version = model.PythonVersionKey(version)
	}
	return facts.RecordKey{Name: name, Version: version}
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

// settleFixes completes the fixes after enrichment. A publisher can raise a target, which is then
// held against the last affected versions, so that order matters.
func settleFixes(f *model.Findings, saved *publisher.Saved) {
	foldPublisherFixes(f, saved, true)
	settleLastAffected(f)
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
		stated := func(name string) []publisher.Stated {
			if saved == nil {
				return recordStatements(*f, p.Ecosystem, name)
			}
			_, stated, _ := saved.Of(p.Ecosystem, name)
			return stated
		}
		for n := range p.Libraries {
			l := &p.Libraries[n]
			if saved == nil {
				// The answers that left no release are not all in the records, so that result stands.
				original := l.Fix
				if l.ToolFix != nil {
					original = *l.ToolFix
				}
				if original.Source == model.SourcePublisher && original.Target == "" {
					l.Fix, l.ToolFix = original, nil
					continue
				}
			}
			var parent []publisher.Stated
			if parentFix(*l) {
				parent = stated(l.Fix.Package)
			}
			fix, changed := foldFix(*l, stated(l.Name), parent, versionPolicy(p.Ecosystem))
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

// parentFix reports a fix that upgrades a package above the library.
func parentFix(l model.Library) bool {
	return l.Fix.Available && l.Fix.Package != "" && l.Fix.Package != l.Name
}

// recordStatements reads the publishers' advisories of a package from the records alone.
func recordStatements(f model.Findings, ecosystem, name string) (stated []publisher.Stated) {
	for _, p := range f.Projects {
		if !model.SameRegistry(p.Ecosystem, ecosystem) {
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

// foldFix returns the fix that holds for the advisories stated for the library, and whether it is
// another one. parent holds those of the package a parent upgrade names: its target stays, and the
// advisories that do not leave it clear are unresolved.
func foldFix(l model.Library, stated, parent []publisher.Stated, policy facts.VersionPolicy) (model.Fix, bool) {
	// An advisory that settles no version, or none from the installed one on, would block every target.
	settling := func(all []publisher.Stated, installed string) []publisher.Stated {
		return slices.DeleteFunc(slices.Clone(all), func(s publisher.Stated) bool { return s.Unsettled() || s.Endless(installed) })
	}
	stated, parent = settling(stated, l.Version), settling(parent, "")
	fix := l.Fix
	if len(stated)+len(parent) == 0 || len(l.Advisories) == 0 || !policy.Known() {
		return fix, false
	}
	if fix.Source == model.SourcePublisher && fix.Target == "" {
		// The fold before enrichment found no release, and enrichment named none. Its start, the audit
		// tool's own target, is no longer in the record.
		return fix, false
	}
	if parentFix(l) {
		unresolved := slices.Clone(fix.Unresolved)
		for _, s := range stated {
			if s.State(l.Version) != publisher.Clear {
				unresolved = append(unresolved, recordID(l, s))
			}
		}
		for _, s := range parent {
			if fix.Target != "" && s.State(fix.Target) != publisher.Clear {
				unresolved = append(unresolved, s.ID)
			}
		}
		return withUnresolved(fix, unresolved)
	}

	target := fix.Target
	// A target is sought only when there is one to check or a finding to clear.
	sought := target != "" || slices.ContainsFunc(stated, func(s publisher.Stated) bool { return s.State(l.Version) == publisher.Affected })
	if sought {
		target = clearTarget(cmp.Or(target, l.Version), stated, policy)
	}
	// The audit tool judged its own target. One that a publisher raised, now or before enrichment, is
	// held against the tool's ranges.
	raised := target != fix.Target || fix.Source == model.SourcePublisher || l.ToolFix != nil && l.ToolFix.Source == model.SourcePublisher

	unresolved := slices.Clone(fix.Unresolved)
	inToolRange := map[string]bool{}
	for _, a := range l.Advisories {
		if target == "" {
			// No release is known to clear the record, so nothing in it is resolved.
			unresolved = append(unresolved, a.IDs[0])
		} else if affected, supported := policy.Match(target, a.Affected); a.Source != model.SourcePublisher && a.Affected != "" && affected && supported {
			inToolRange[a.IDs[0]] = true
			if raised {
				unresolved = append(unresolved, a.IDs[0])
			}
		}
	}
	for _, s := range stated {
		id := recordID(l, s)
		if s.State(cmp.Or(target, l.Version)) != publisher.Clear {
			unresolved = append(unresolved, id)
		} else if target != "" && !inToolRange[id] {
			unresolved = slices.DeleteFunc(unresolved, func(open string) bool { return open == id })
		}
	}
	if target == fix.Target {
		same, changed := withUnresolved(fix, unresolved)
		if !changed || target != "" || !sought {
			return same, changed
		}
	}
	fix = model.Fix{Package: l.Name, Change: "unknown", Source: model.SourcePublisher, Unresolved: []string{}}
	if target != "" {
		fix.Available, fix.Target, fix.Change = true, target, policy.ChangeSize(l.Version, target)
	}
	fix, _ = withUnresolved(fix, unresolved)
	return fix, true
}

// clearTarget returns the first version, from at on, that every stated advisory leaves clear, using
// the fixes they name: the highest one needed, and where none is named for an open advisory, the
// next named one. It is empty without such a release. Each step rises, so it ends.
func clearTarget(at string, stated []publisher.Stated, policy facts.VersionPolicy) string {
	for {
		needed, next, open := "", "", false
		for _, s := range stated {
			named := s.Fix(at)
			if s.State(at) != publisher.Clear {
				open = true
				if named != "" && (needed == "" || policy.Compare(named, needed) > 0) {
					needed = named
				}
			}
			if named != "" && (next == "" || policy.Compare(named, next) < 0) {
				next = named
			}
		}
		if !open {
			return at
		}
		if at = cmp.Or(needed, next); at == "" {
			return ""
		}
	}
}

// recordID is the ID under which a record lists a stated advisory, or the advisory's own.
func recordID(l model.Library, s publisher.Stated) string {
	ids := advisoryIDs(s.Advisory)
	if own := slices.IndexFunc(l.Advisories, func(a model.Advisory) bool { return shareID(a.IDs, ids) }); own >= 0 {
		return l.Advisories[own].IDs[0]
	}
	return s.ID
}

// withUnresolved sets the unresolved advisories and reports whether they differ from before.
func withUnresolved(fix model.Fix, unresolved []string) (model.Fix, bool) {
	unresolved = append([]string{}, unresolved...)
	slices.Sort(unresolved)
	unresolved = slices.Compact(unresolved)
	before := slices.Compact(slices.Sorted(slices.Values(fix.Unresolved)))
	if slices.Equal(unresolved, before) {
		return fix, false
	}
	fix.Unresolved = unresolved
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
