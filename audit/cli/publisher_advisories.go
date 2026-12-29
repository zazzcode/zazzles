package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"time"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	python "github.com/zazzcode/zazzles/audit/internal/parse/python"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/sbom"
)

const (
	publisherAdvisoriesPath  = "raw/publisher-advisories.json"
	publisherAdvisoriesLimit = 64 << 20
)

// capturePublisherAdvisories asks the publishers of the installed public packages for their
// advisories and saves the answers. The captured declarations prove which packages are public, so
// it runs after them. It derives the findings again, now with the publishers' advisories.
func (b *bundle) capturePublisherAdvisories(f *model.Findings, target string, detail enrichmentFlags, packages freshnessFlags, env Env, rc *runContext, stderr io.Writer) error {
	if !detail.publisher {
		return nil
	}
	var installed []publisher.Installed
	var gaps []publisher.Gap
	for i, p := range f.Projects {
		switch {
		case p.Status == "excluded":
		case p.Status == "audited" || partlyAudited(p):
			packages, complete := b.installedPackages(i, f.Scope)
			installed = append(installed, packages...)
			if !complete {
				gaps = append(gaps, publisher.Gap{Project: p.Dir, Ecosystem: p.Ecosystem, Reason: publisher.InventoryPartial})
			}
		default:
			gaps = append(gaps, publisher.Gap{Project: p.Dir, Ecosystem: p.Ecosystem, Reason: publisher.ProjectNotAudited})
		}
	}
	// The lookups run at the same time and share the run's one registry client.
	registry := sync.OnceValue(func() *freshness.Registry { return rc.packageRegistry(env, detail.offline) })
	held := b.readFullDocuments(*f, target, detail, packages, env, rc)
	var saved publisher.Saved
	rc.measure("advisories", func() {
		saved = publisher.Fetch(env.Context, publisher.Options{
			Version: version, Token: env.vars.Get(publisher.TokenVar), GitHub: env.advisoryTransport, Registry: env.packageTransport,
			Store: rc.store, FetchedAt: rc.fetchTime(env), Now: env.Now, Wait: env.advisoryWait, Offline: detail.offline,
			PyPI: func(ctx context.Context, name string) ([]string, string, string) {
				return registry().PyPIAddresses(ctx, name)
			},
			NPM: held,
		}, installed, gaps)
	})
	data, err := saved.Encode()
	if err != nil {
		return err
	}
	if len(data) > publisherAdvisoriesLimit {
		return fmt.Errorf("%s exceeds its size limit", publisherAdvisoriesPath)
	}
	b.Raw[publisherAdvisoriesPath] = data
	b.Manifest.PublisherAdvisories = &model.File{Path: publisherAdvisoriesPath, SHA256: digest(data)}
	*f = b.normalize()
	fmt.Fprintln(stderr, publisherNotice(*f.PublisherAdvisories, saved))
	return nil
}

// readFullDocuments reads the full npm documents that the recommendations and the maintenance table
// of this run need for installed packages. They state each package's repository too, so npm is not
// asked for those addresses once more. A document that is not needed in the end still costs no
// request more, as its package would be asked for its address. It returns the lookup in the documents
// that are held, or nil for a run that reads none.
func (b *bundle) readFullDocuments(f model.Findings, target string, detail enrichmentFlags, packages freshnessFlags, env Env, rc *runContext) func(string) (json.RawMessage, time.Time, bool) {
	if detail.offline || !detail.remediationFacts && !packages.enabled {
		return nil
	}
	registry := rc.packageRegistry(env, false)
	if detail.remediationFacts {
		var names []string
		rc.measure("copy_graph", func() {
			for i, p := range f.Projects {
				if copies, graph := b.assessProjectCopies(i, p, f.Scope); graph != nil {
					names = append(names, candidatePackages(copies, b.recommendationNodeGraph(i, p, *graph))...)
					names = append(names, broughtPackages(copies, *graph)...)
				}
			}
		})
		slices.Sort(names)
		names = slices.Compact(names)
		names = names[:min(len(names), freshness.CandidateLookups)]
		rc.measure("candidate_capture", func() { registry.ReadNPM(env.Context, names) })
	}
	if packages.enabled {
		rc.measure("freshness", func() {
			var names []string
			for i, p := range f.Projects {
				if p.Status == "excluded" || !model.NodeEcosystem(p.Ecosystem) {
					continue
				}
				rows, _ := b.maintenanceInventory(i, p, f.Scope, target, packages, env)
				for _, row := range rows {
					if row.Public {
						names = append(names, row.Name)
					}
				}
			}
			registry.ReadNPM(env.Context, names)
		})
	}
	return registry.NPMRepository
}

// publisherNotice says how far the check came.
func publisherNotice(c model.PublisherAdvisories, saved publisher.Saved) string {
	text := fmt.Sprintf("Publisher advisories: %s, %d of %s checked", c.State, c.PackagesChecked, plural(c.Packages, "public package"))
	if c.State == publisher.NothingToAsk {
		text = "Publisher advisories: nothing to ask"
	}
	private, projects := 0, 0
	var notAsked []string
	for _, n := range c.NotChecked {
		if row := model.EcosystemOf(n.Ecosystem); row.Inventory {
			if !slices.Contains(notAsked, row.Display) {
				notAsked = append(notAsked, row.Display)
			}
		} else if n.Package == "" {
			projects++
		} else if n.Reason == publisher.NotPublic {
			private++
		}
	}
	if private > 0 {
		text += fmt.Sprintf(", %d installed not proven public", private)
	}
	if projects > 0 {
		text += fmt.Sprintf(", %s not or not fully read", plural(projects, "project"))
	}
	if len(notAsked) > 0 {
		text += fmt.Sprintf(", publishers of %s packages are not asked yet", strings.Join(notAsked, " and "))
	}
	if n := len(c.Undecided); n > 0 {
		text += fmt.Sprintf(", %d advisory matches undecided", n)
	}
	text += "."
	if refused := depdigest.PublisherTokenRefused(c); refused != "" {
		text += " " + strings.ReplaceAll(refused, "`", "")
	}
	if c.State == publisher.RateLimited {
		github, npm := depdigest.PublisherLimitedBy(c)
		if npm {
			text += " The npm registry's rate limit was reached."
		}
		if saved.RetryAfter > 0 {
			text += " Run Audit again in " + plural(int((saved.RetryAfter+time.Minute-1)/time.Minute), "minute") + "."
		}
		text += " A later run continues from the shared cache."
		if github && !saved.Keyed {
			text += " Without " + publisher.TokenVar + " GitHub answers 60 requests an hour."
		}
	}
	return text
}

// partlyAudited reports a Python project whose inputs were all audited but for some requirement
// lines. The project counts as failed, although its other packages are known.
func partlyAudited(p model.Project) bool {
	return len(p.PythonInputs) > 0 && !slices.ContainsFunc(p.PythonInputs, func(in model.PythonInput) bool {
		return in.Status != "audited" && in.Status != "partial"
	})
}

// installedPackages lists a project's locked packages with their evidence of a public registry.
// complete is false when the lockfile holds entries the inventory does not list.
func (b bundle) installedPackages(i int, scope string) (installed []publisher.Installed, complete bool) {
	p := b.Manifest.Projects[i].Project
	complete = true
	// A requirements file that others include is an input of its own, so the git line can be in another.
	elsewhere := map[string]bool{}
	for _, in := range b.inventoryInputs(i, scope) {
		packages, missing, err := sbom.Inventory(in, scope)
		if err != nil || in.Data == nil {
			complete = false
			continue
		}
		complete = complete && in.NotListed == 0
		// The other reasons leave open which listed version is installed, not whether one is missing.
		// provenance adds the pins a flat Python input holds beside them.
		complete = complete && !slices.ContainsFunc(missing, func(reason string) bool {
			return slices.Contains([]string{"locked_release_unknown", "lockfile_graph_unavailable", "lockfile_version"}, reason)
		})
		// Audit counts every package of a TOML lockfile as production, optional groups included.
		allProd := run.PythonLock(in.Source) && in.Source != "Pipfile.lock"
		known := b.provenance(i, in, packages)
		rows := append(packages, known.unlisted...)
		own, covered := b.coversLock(i, in, rows, known.public, scope == "dev" && allProd)
		complete = complete && covered
		for _, name := range known.elsewhere {
			elsewhere[name] = true
		}
		for _, row := range rows {
			if scope == "prod" && row.Scope == "dev" && !allProd || scope == "dev" && row.Scope != "dev" {
				continue
			}
			key := row.Name + "@" + row.Version
			if own[key] {
				continue
			}
			rowScope := "prod"
			if row.Scope == "dev" && !allProd {
				rowScope = "dev"
			}
			installed = append(installed, publisher.Installed{Project: p.Dir, Ecosystem: p.Ecosystem, Name: row.Name, Version: row.Version, Scope: rowScope,
				Direct: known.direct[key], Public: known.public[key], Addresses: known.addresses[row.Name]})
		}
	}
	for n := range installed {
		installed[n].Public = installed[n].Public && !elsewhere[installed[n].Name]
	}
	return installed, complete
}

// provenance is what a lockfile and the captured declarations say about its packages, by
// name@version; addresses are by name.
type provenance struct {
	public, direct map[string]bool
	addresses      map[string][]string
	// unlisted are Python packages that the inventory can leave out: pins with extras, and
	// packages whose marker excludes them or needs an unknown interpreter.
	unlisted []model.LockedPackage
	// elsewhere names the packages that a requirements line installs from git, a URL or a path. pip
	// accepts a pin beside such a line, and uses the line.
	elsewhere []string
}

func (b bundle) provenance(i int, in sbom.Input, packages []model.LockedPackage) provenance {
	pr := b.Manifest.Projects[i]
	out := provenance{public: map[string]bool{}, direct: map[string]bool{}}
	if model.NodeEcosystem(in.Ecosystem) {
		public := false
		if ref := pr.CopyDeclarations; ref != nil {
			declarations, valid := loadCopyDeclarations(b.Raw[ref.Path])
			public = valid && declarations.PublicRegistry
		}
		for _, row := range packages {
			key := row.Name + "@" + row.Version
			out.public[key] = row.Public && public
			out.direct[key] = row.Direct
		}
		return out
	}
	var graph facts.Graph
	switch in.Ecosystem {
	case "php":
		if pr.Composer == nil {
			return out
		}
		var err error
		if graph, err = composer.CopyGraph(b.Raw[pr.Composer.Path], in.Data); err != nil {
			return out
		}
		out.addresses = composer.SourceAddresses(in.Data)
	case "python":
		var declarations pythonDeclarations
		if ref := pr.PythonDeclarations; ref != nil {
			declarations, _ = loadPythonDeclarations(b.Raw[ref.Path])
		}
		defaults := declarations.PublicDefaults
		if pr.Project.Tool.Name == run.PipAudit {
			at := slices.IndexFunc(pr.Python, func(e pythonRun) bool { return e.Source == in.Source && e.Scope == in.Scope })
			// One file can name the index for another, as with pip-compile or an include.
			defaults = defaults && !slices.ContainsFunc(pr.Python, func(e pythonRun) bool { return !b.pinsPublic(e) })
			for _, line := range pr.Python[at].NotAudited {
				if slices.Contains([]string{model.LineVCS, model.LineURL, model.LinePath}, line.Kind) {
					out.elsewhere = append(out.elsewhere, model.PythonPackage(line.Package))
				}
			}
		}
		read := python.CopyGraphForProjection(in.Source, in.Data, declarations.Manifest, declarations.Workspaces, defaults, in.Markers, in.Scope)
		graph = read.Graph
		for _, node := range graph.Nodes {
			if node.ExcludedBy != "" {
				out.unlisted = append(out.unlisted, model.LockedPackage{Name: node.Name, Version: node.Version, Scope: node.Scope})
			}
		}
		for _, pin := range read.Flat {
			scope := in.Scope
			if pin.Group != "" {
				scope = map[string]string{"default": "prod", "develop": "dev"}[pin.Group]
			}
			out.unlisted = append(out.unlisted, model.LockedPackage{Name: pin.Name, Version: pin.Version, Scope: scope})
			out.public[pin.Name+"@"+pin.Version] = pin.Public
		}
	}
	for _, node := range graph.Nodes {
		key := node.Name + "@" + node.Version
		out.public[key] = out.public[key] || node.Public
	}
	for _, edge := range graph.Edges {
		if node, found := graph.Nodes[edge.To]; found && edge.From == "" {
			out.direct[node.Name+"@"+node.Version] = true
		}
	}
	return out
}

// coversLock compares every entry of the saved lockfile, as written, with the listed packages. It
// returns the project's own packages, and false when any other entry is not listed: a git, file or
// link dependency, or one that is not read. An entry from elsewhere is never public. With byGroup,
// an entry must also say which dependency groups need it.
func (b bundle) coversLock(i int, in sbom.Input, rows []model.LockedPackage, public map[string]bool, byGroup bool) (own map[string]bool, covered bool) {
	p := b.Manifest.Projects[i].Project
	var entries []model.LockedEntry
	var err error
	switch in.Ecosystem {
	case "npm":
		entries, err = npm.LockedEntries(in.Data, in.Members)
	case "pnpm":
		entries, err = pnpm.LockedEntries(in.Data)
	case model.EcosystemYarn:
		entries, err = yarn.LockedEntries(in.Data, in.Declarations)
	case "python":
		entries, err = python.LockedEntries(in.Source, in.Data)
	case "php":
		// The inventory of composer.lock is its entries as written.
		return nil, true
	default:
		return nil, false
	}
	covered = err == nil
	if model.NodeEcosystem(in.Ecosystem) {
		// The rows hold the requested scope only.
		all, _, err := sbom.Inventory(in, "all")
		graph, graphErr := readNodeGraph(p, in.Data, in.Declarations)
		rows, covered = all, covered && err == nil && graphErr == nil && !slices.ContainsFunc(graph.Edges, unlockedDependency)
	}
	listed := map[string]bool{}
	for _, row := range rows {
		listed[row.Name+"@"+row.Version] = true
	}
	own = map[string]bool{}
	for _, e := range entries {
		key := e.Name + "@" + e.Version
		if e.Own {
			own[key] = true
			continue
		}
		if e.Elsewhere {
			public[key] = false
		}
		covered = covered && listed[key] && (!byGroup || e.Grouped)
	}
	return own, covered
}

// unlockedDependency reports a declared dependency of a Node project that the lockfile does not
// resolve to a package. A peer or optional one is then not installed.
func unlockedDependency(e facts.Edge) bool {
	return slices.Contains([]string{"unsupported_dependency_name", "manifest_missing", "unsupported_importer", "missing_importer",
		"unsupported_resolution", "missing_snapshot", "unsupported_workspace_link"}, e.Reason) ||
		e.Reason == "unresolved_dependency" && (e.Kind == "prod" || e.Kind == "dev")
}
