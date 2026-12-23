package cli

import (
	"io"
	"path/filepath"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/sbom"
)

// SBOMs are derived from the captured inputs, including packages with no
// advisory. No network, current target directory or candidate trial is needed.
func (b bundle) writeSBOM(stage string, f model.Findings) error {
	var inputs []sbom.Input
	for _, pr := range b.Manifest.Projects {
		p := pr.Project
		if p.Status == "excluded" || pr.Outcome == "excluded" {
			continue
		}
		in := sbom.Input{Project: p.Dir, Ecosystem: p.Ecosystem, Members: p.Workspaces, Markers: p.Markers}
		if p.Ecosystem == "python" && len(pr.Python) > 0 {
			for _, entry := range pr.Python {
				if f.Scope == "prod" && entry.Scope == "dev" {
					continue
				}
				in.Source, in.Scope, in.Data = entry.Source, entry.Scope, nil
				in.NotListed = len(entry.NotAudited)
				if entry.Snapshot != nil {
					in.Data = b.Raw[entry.Snapshot.Path]
				}
				inputs = append(inputs, in)
			}
			continue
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
		inputs = append(inputs, in)
	}
	return writeArtifact(filepath.Join(stage, sbom.Filename), func(w io.Writer) error { return sbom.Write(w, f.Target, f.TargetRevision, f.Scope, inputs) })
}
