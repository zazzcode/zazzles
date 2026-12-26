package cli

import (
	"io"
	"path"
	"path/filepath"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/sbom"
)

// SBOMs are derived from the captured inputs, including packages with no
// advisory. No network, current target directory or candidate trial is needed.
func (b bundle) writeSBOM(stage string, f model.Findings) error {
	var inputs []sbom.Input
	for i, pr := range b.Manifest.Projects {
		if pr.Project.Status != "excluded" && pr.Outcome != "excluded" {
			inputs = append(inputs, b.inventoryInputs(i, f.Scope)...)
		}
	}
	return writeArtifact(filepath.Join(stage, sbom.Filename), func(w io.Writer) error { return sbom.Write(w, f.Target, f.TargetRevision, f.Scope, inputs) })
}

// inventoryInputs returns the saved lockfiles, or the inventory, of one project, as the inventory readers take them.
func (b bundle) inventoryInputs(i int, scope string) []sbom.Input {
	pr := b.Manifest.Projects[i]
	p := pr.Project
	in := sbom.Input{Project: p.Dir, Ecosystem: p.Ecosystem, Members: p.Workspaces, Markers: p.Markers}
	if p.Ecosystem == "python" && len(pr.Python) > 0 {
		var inputs []sbom.Input
		for _, entry := range pr.Python {
			if scope == "prod" && entry.Scope == "dev" {
				continue
			}
			in.Source, in.Scope, in.Data = entry.Source, entry.Scope, nil
			in.NotListed = len(entry.NotAudited)
			if entry.Snapshot != nil {
				in.Data = b.Raw[entry.Snapshot.Path]
			}
			inputs = append(inputs, in)
		}
		return inputs
	}
	if pr.Lock != nil {
		in.Data = b.Raw[pr.Lock.Path]
	}
	if pr.YarnDeclarations != nil {
		in.Declarations = b.Raw[pr.YarnDeclarations.Path]
	}
	if p.Lockfile != nil {
		in.Source = p.Lockfile.Path
	}
	if pr.Inventory != nil {
		in.Data, in.Source = b.Raw[pr.Inventory.Path], path.Join(p.Dir, model.EcosystemOf(p.Ecosystem).Manifest)
		// No file of the target was read when the owner supplied the inventory.
		if packages, err := inventory.Decode(in.Data); err == nil {
			if name, digest := packages.SuppliedFile(); name != "" {
				in.Source, in.SHA256 = "supplied inventory "+name, digest
			}
		}
	}
	return []sbom.Input{in}
}
