package cli

import (
	"context"
	"fmt"
	"io"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
	python "github.com/zazzcode/zazzles/audit/internal/parse/python"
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
// it runs after them.
func (b *bundle) capturePublisherAdvisories(f model.Findings, detail enrichmentFlags, env Env, rc *runContext, stderr io.Writer) error {
	if !detail.publisher {
		return nil
	}
	var installed []publisher.Installed
	var gaps []publisher.Gap
	for i, p := range f.Projects {
		switch p.Status {
		case "excluded":
		case "audited":
			packages, complete := b.installedPackages(i, f.Scope)
			installed = append(installed, packages...)
			if !complete {
				gaps = append(gaps, publisher.Gap{Project: p.Dir, Ecosystem: p.Ecosystem, Reason: publisher.InventoryPartial})
			}
		default:
			gaps = append(gaps, publisher.Gap{Project: p.Dir, Ecosystem: p.Ecosystem, Reason: publisher.ProjectNotAudited})
		}
	}
	var saved publisher.Saved
	rc.measure("advisories", func() {
		saved = publisher.Fetch(env.Context, publisher.Options{
			Version: version, Token: env.vars.Get(publisher.TokenVar), GitHub: env.advisoryTransport, Registry: env.packageTransport,
			Store: rc.store, FetchedAt: rc.fetchTime(env), Now: env.Now, Wait: env.advisoryWait, Offline: detail.offline,
			PyPI: func(ctx context.Context, name string) ([]string, string, string) {
				return rc.packageRegistry(env, detail.offline).PyPIAddresses(ctx, name)
			},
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
	fmt.Fprintln(stderr, publisherNotice(saved))
	return nil
}

// publisherNotice says how far the check came.
func publisherNotice(s publisher.Saved) string {
	checked := 0
	for _, p := range s.Packages {
		if p.State == publisher.Checked {
			checked++
		}
	}
	state := s.State(false)
	text := fmt.Sprintf("Publisher advisories: %s, %d of %s checked", state, checked, plural(len(s.Packages), "public package"))
	if n := len(s.NotPublic); n > 0 {
		text += fmt.Sprintf(", %d installed not proven public", n)
	}
	if n := len(s.Gaps); n > 0 {
		text += fmt.Sprintf(", %s not or not fully read", plural(n, "project"))
	}
	text += "."
	if state == publisher.RateLimited {
		text += " A later run continues from the shared cache."
		if !s.Keyed {
			text += " Without " + publisher.TokenVar + " GitHub answers 60 requests an hour."
		}
	}
	return text
}

// installedPackages lists a project's locked packages with their evidence of a public registry.
// complete is false when the lockfile holds entries the inventory does not list.
func (b bundle) installedPackages(i int, scope string) (installed []publisher.Installed, complete bool) {
	p := b.Manifest.Projects[i].Project
	complete = true
	for _, in := range b.inventoryInputs(i, scope) {
		packages, missing, err := sbom.Inventory(in, scope)
		if err != nil || len(in.Data) == 0 {
			return installed, false
		}
		// The other reasons leave open which listed version is installed, not whether one is missing.
		complete = complete && !slices.ContainsFunc(missing, func(reason string) bool {
			return slices.Contains([]string{"locked_release_unknown", "lockfile_graph_unavailable", "lockfile_version"}, reason)
		})
		var own map[string]bool
		if in.Ecosystem == "python" {
			own = python.OwnProjects(in.Data)
		}
		known := b.provenance(i, in, packages)
		complete = complete && known.complete
		for _, row := range packages {
			if scope == "prod" && row.Scope == "dev" || scope == "dev" && row.Scope != "dev" {
				continue
			}
			key := row.Name + "@" + row.Version
			if own[key] {
				continue
			}
			installed = append(installed, publisher.Installed{Project: p.Dir, Ecosystem: p.Ecosystem, Name: row.Name, Version: row.Version,
				Direct: known.direct[key], Public: known.public[key], Addresses: known.addresses[row.Name]})
		}
	}
	return installed, complete
}

// provenance is what a lockfile and the captured declarations say about its packages, by
// name@version; addresses are by name.
type provenance struct {
	public, direct map[string]bool
	addresses      map[string][]string
	complete       bool
}

func (b bundle) provenance(i int, in sbom.Input, packages []model.LockedPackage) provenance {
	pr := b.Manifest.Projects[i]
	out := provenance{public: map[string]bool{}, direct: map[string]bool{}, complete: true}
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
		out.complete = b.inventoryCoversLock(i, in)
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
			var sources [][]byte
			for _, source := range pr.Python[at].Sources {
				sources = append(sources, b.Raw[source.Raw.Path])
			}
			defaults = defaults && freshness.PinSourcesPublic(sources)
		}
		graph = python.CopyGraphForProjection(in.Source, in.Data, declarations.Manifest, declarations.Workspaces, defaults, in.Markers, in.Scope).Graph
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

// inventoryCoversLock reports whether every entry of a Node lockfile is a listed registry package
// or a workspace member. A git, file or link dependency is not, nor is an entry that is not read.
func (b bundle) inventoryCoversLock(i int, in sbom.Input) bool {
	p := b.Manifest.Projects[i].Project
	graph, err := readNodeGraph(p, in.Data, in.Declarations)
	all, _, inventoryErr := sbom.Inventory(in, "all")
	if err != nil || inventoryErr != nil {
		return false
	}
	listed := map[string]bool{}
	for _, row := range all {
		listed[row.Name+"@"+row.Version] = true
	}
	for _, node := range graph.Nodes {
		if node.Member == "" && node.Scope != "unknown" && !listed[node.Name+"@"+node.Version] {
			return false
		}
	}
	return !slices.ContainsFunc(graph.Edges, func(e facts.Edge) bool {
		return slices.Contains([]string{"unsupported_dependency_name", "manifest_missing", "unsupported_importer", "missing_importer",
			"unsupported_resolution", "missing_snapshot", "unsupported_workspace_link"}, e.Reason)
	})
}
