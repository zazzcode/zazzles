package report

import (
	"html/template"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// resultsPage is what was found: the affected copies, the packages, the state of the runtimes and the notices of
// deprecated releases.
type resultsPage struct {
	Projects     []*projectResult
	Instances    []*installation
	PackageCount int
	// LeftOut names the projects that the counts of instances say nothing about.
	LeftOut      template.HTML
	Counts       map[string]map[string]int
	Status       runtimeState
	Deprecations []deprecation
}

type projectResult struct{ Label, Dir, Ecosystem string }

type deprecation struct{ Project, Controller, Version, Scope string }

type installation struct {
	digest.CopyState
	Project, Package, Shared string
	Advice                   []*advisoryBlock
}

type projectKey struct{ dir, eco string }

type libKey struct {
	projectKey
	name, version, scope string
}

type resultIndex struct {
	first     map[string]*installation
	projects  map[projectKey]*projectResult
	libraries map[libKey]string
	advice    map[string]*advisoryBlock
}

func newResults(f model.Findings, d *Digest, blocks []advisoryBlock) resultsPage {
	p := resultsPage{Counts: map[string]map[string]int{"prod": {}, "dev": {}, "all": {}}}
	x := resultIndex{first: map[string]*installation{}, projects: map[projectKey]*projectResult{}, libraries: map[libKey]string{}, advice: map[string]*advisoryBlock{}}
	for i := range blocks {
		x.advice[blocks[i].ID] = &blocks[i]
	}
	for i, proj := range f.Projects {
		k := projectKey{proj.Dir, proj.Ecosystem}
		pr := &projectResult{Label: projectLabel(proj.Dir), Dir: k.dir, Ecosystem: k.eco}
		x.projects[k] = pr
		p.Projects = append(p.Projects, pr)
		for _, l := range proj.Libraries {
			if len(l.Advisories) == 0 {
				continue
			}
			p.PackageCount++
			anchor := libraryAnchor(i, l)
			x.libraries[libKey{k, l.Name, l.Version, l.Scope}] = anchor
			x.libraries[libKey{k, l.Name, l.Version, ""}] = anchor
		}
	}
	if c := f.CandidateReport; c != nil {
		for _, r := range c.Recommendations {
			if r.InstalledDeprecated {
				notice := deprecation{Project: r.Project, Controller: r.Controller, Scope: r.Scope}
				if d != nil && !d.Mismatch {
					for _, row := range d.Records {
						if row.Project.Dir == r.Project && row.Project.Ecosystem == r.Ecosystem && row.Name == r.Controller && row.Order != nil {
							notice.Version = row.Installed
							break
						}
					}
				}
				if notice.Version == "" {
					notice.Version = installedRelease(r)
				}
				p.Deprecations = append(p.Deprecations, notice)
			}
		}
	}
	if d != nil && !d.Mismatch {
		for _, c := range d.Copies {
			p.addInstallation(c, x)
		}
	}
	if d != nil {
		p.leaveOut(d.Header.Projects)
	}
	p.Status = p.runtimeChecks(f)
	return p
}

// leaveOut names the projects without counted copies beside those that have some.
func (p *resultsPage) leaveOut(headers []digest.ProjectHeader) {
	var out []digest.ProjectHeader
	for _, h := range headers {
		if h.LeftOut() {
			out = append(out, h)
		}
	}
	if len(out) > 0 && len(p.Instances) > 0 {
		p.LeftOut = inline(digest.ProjectNames(out))
	}
}

func (p *resultsPage) addInstallation(c digest.CopyState, x resultIndex) {
	k := projectKey{c.Dir, c.Ecosystem}
	pr := x.projects[k]
	if pr == nil {
		return
	}
	for _, scope := range []string{c.Scope, "all"} {
		if p.Counts[scope] == nil {
			p.Counts[scope] = map[string]int{}
		}
		p.Counts[scope][c.Band]++
		p.Counts[scope]["count"]++
	}
	lib := x.libraries[libKey{k, c.Name, c.Version, c.Scope}]
	if lib == "" {
		lib = x.libraries[libKey{k, c.Name, c.Version, ""}]
	}
	item := &installation{CopyState: c, Project: pr.Label, Package: lib}
	p.Instances = append(p.Instances, item)

	for _, id := range c.Advisories {
		if a := x.advice[id]; a != nil && !slices.Contains(item.Advice, a) {
			item.Advice = append(item.Advice, a)
			a.Instances = append(a.Instances, item)
		}
	}
	// A repeated package may have hundreds of identical advisory lists. Keep
	// one full roster and a native link with the per-advisory bands at each sibling.
	if first := x.first[lib]; lib != "" && first != nil && slices.Equal(first.Advisories, item.Advisories) {
		item.Shared = first.ID
	} else {
		x.first[lib] = item
	}
	slices.SortStableFunc(item.Advice, func(a, b *advisoryBlock) int { return displaySeverityRank(b.Band) - displaySeverityRank(a.Band) })
}

// projectLabel names a project directory for readers: the target root is Root.
func projectLabel(dir string) string {
	switch dir {
	case ".":
		return "Root"
	case "frontend":
		return "Frontend"
	}
	return dir
}
