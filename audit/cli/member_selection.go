package cli

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

// selectWorkspaceMembers resolves every requested directory before any native audit command.
func (b *bundle) selectWorkspaceMembers(target string, requested []string) error {
	if len(requested) == 0 {
		return nil
	}
	type match struct {
		index int
		local string
	}
	owners := map[string][]match{}
	for i, p := range b.Manifest.Projects {
		if !model.NodeEcosystem(p.Project.Ecosystem) || p.Project.Lockfile == nil || len(p.Project.Workspaces) < 2 {
			continue
		}
		for _, member := range p.Project.Workspaces {
			dir := path.Join(p.Project.Dir, member)
			owners[dir] = append(owners[dir], match{i, member})
		}
	}
	var known []string
	for dir := range owners {
		known = append(known, fmt.Sprintf("%q", dir))
	}
	slices.Sort(known)
	list := strings.Join(known, ", ")
	if list == "" {
		list = "none"
	}
	members := map[int][]string{}
	for _, dir := range requested {
		clean := cleanMemberDir(dir)
		hits := owners[clean]
		if dir == "" || len(hits) != 1 {
			return fmt.Errorf("--member %q must identify exactly one workspace project. Discovered members: %s", dir, list)
		}
		m := hits[0]
		members[m.index] = append(members[m.index], m.local)
	}
	selection := &depdigest.Selection{}
	for i, p := range b.Manifest.Projects {
		dirs := members[i]
		if len(dirs) == 0 {
			continue
		}
		if p.Project.Status != "" {
			return fmt.Errorf("member attribution unavailable for %q: %s", p.Project.Dir, p.Project.Reason)
		}
		data, err := run.ReadRegular(filepath.Join(target, p.Project.Lockfile.Path))
		if err != nil {
			return fmt.Errorf("member attribution unavailable for %q: cannot read workspace lockfile", p.Project.Dir)
		}
		var declarations []byte
		if p.Project.Ecosystem == model.EcosystemYarn {
			// A Yarn graph is read with the members' declarations, as the run captures them.
			captured, _, captureErr := captureYarnDeclarations(b.vars, target, p.Project)
			if declarations, err = captured.Encode(); captureErr != nil || err != nil {
				return fmt.Errorf("member attribution unavailable for %q: workspace declarations cannot be read", p.Project.Dir)
			}
		}
		graph, err := readNodeGraph(p.Project, data, declarations)
		if err != nil {
			return fmt.Errorf("member attribution unavailable for %q: %w", p.Project.Dir, err)
		}
		if reason := facts.MemberAttributionReason(graph); reason != "" {
			return fmt.Errorf("member attribution unavailable for %q: %s", p.Project.Dir, reason)
		}
		slices.Sort(dirs)
		dirs = slices.Compact(dirs)
		selection.Projects = append(selection.Projects, depdigest.ProjectSelection{
			Dir: p.Project.Dir, Ecosystem: p.Project.Ecosystem, Members: dirs, Closure: []string{},
		})
	}
	b.Manifest.Selection = selection
	return nil
}

func cleanMemberDir(dir string) string { return path.Clean(filepath.ToSlash(dir)) }
