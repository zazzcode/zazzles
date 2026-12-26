package comparison

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

const (
	legacyFindings  = "raw/enrichment.json"
	legacyCompanion = "raw/remediation.json"
	legacyInputs    = "raw/remediation-inputs.json"
	companionName   = "remediation.json"
)

type fileRef struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// Only manifest fields consumed when Audit validates or replays a comparison belong here.
type runManifest struct {
	Schema           string   `json:"schema"`
	AdvisoryEvidence *fileRef `json:"advisory_evidence"`
	Remediation      *fileRef `json:"remediation"`
	Context          *fileRef `json:"comparison_context"`
	Inputs           *fileRef `json:"candidate_inputs"`
	Platform         *fileRef `json:"platform_evidence"`
	Dependencies     *fileRef `json:"dependencies"`
	Projects         []struct {
		Project            project        `json:"project"`
		Lock               *fileRef       `json:"lock_evidence"`
		Composer           *fileRef       `json:"composer_manifest"`
		PythonDeclarations *fileRef       `json:"python_declarations"`
		CopyDeclarations   *fileRef       `json:"copy_declarations"`
		YarnDeclarations   *fileRef       `json:"yarn_declarations"`
		Inventory          *fileRef       `json:"inventory"`
		Sources            []rawSource    `json:"sources"`
		Usage              *fileRef       `json:"usage_evidence"`
		Passes             []manifestPass `json:"passes"`
		Python             []struct {
			Scope       string        `json:"scope"`
			Source      string        `json:"source"`
			Snapshot    *fileRef      `json:"snapshot"`
			Diagnostics *fileRef      `json:"diagnostics"`
			Pass        *manifestPass `json:"pass"`
			Sources     []rawSource   `json:"sources"`
		} `json:"python"`
	} `json:"projects"`
}

// rawSource is a saved copy of a file that a scanner read.
type rawSource struct {
	Raw fileRef `json:"raw"`
}

type manifestPass struct {
	Scope  string   `json:"scope"`
	Reason string   `json:"reason"`
	Exit   *int     `json:"exit"`
	Input  fileRef  `json:"input"`
	Stderr *fileRef `json:"stderr"`
}

func (c *snapshotCopier) manifestEvidence() error {
	m := c.s.manifest
	if m.Schema != "zazzles.audit.run/v1" {
		return errors.New("unsupported Audit run manifest")
	}
	if m.AdvisoryEvidence != nil {
		if err := c.named(m.AdvisoryEvidence, findingsLimit, findingsName, legacyFindings); err != nil {
			return err
		}
		c.s.findings = m.AdvisoryEvidence.Path
	}
	// Older captures can have only raw/enrichment.json. Keep a current public
	// findings file too when present, because Audit validates it before replay.
	if c.s.findings == findingsName {
		if err := c.copy(findingsName, findingsLimit); err != nil {
			return err
		}
	} else if err := c.optional(findingsName, findingsLimit); err != nil {
		return err
	}
	if m.Remediation != nil && m.Remediation.Path != "" {
		if err := c.copyCompanion(m); err != nil {
			return err
		}
	}
	for _, item := range []struct {
		ref   *fileRef
		limit int64
		names []string
	}{
		{m.Context, 4 << 20, []string{"raw/comparison-context.json"}},
		{m.Inputs, bundleFileLimit, []string{"raw/remediation-inputs.json.gz", legacyInputs}},
		{m.Platform, 4 << 20, []string{"raw/platform.json"}},
		{m.Dependencies, 16 << 20, []string{"dependencies.jsonl"}},
	} {
		if err := c.named(item.ref, item.limit, item.names...); err != nil {
			return err
		}
	}
	if m.Dependencies == nil {
		if err := c.optional("dependencies.jsonl", 16<<20); err != nil {
			return err
		}
	}
	return c.projectEvidence(m)
}

func (c *snapshotCopier) copyCompanion(m runManifest) error {
	if m.Remediation.Path != companionName {
		return errors.New("invalid Audit companion path")
	}
	// The legacy manifest names the public basename even when the actual copy
	// is under raw/. Retain Audit’s layout check without walking that folder.
	_, legacyErr := c.root.Lstat(legacyCompanion)
	legacy := m.AdvisoryEvidence != nil && m.AdvisoryEvidence.Path == legacyFindings ||
		m.Inputs != nil && m.Inputs.Path == legacyInputs || legacyErr == nil
	if legacyErr != nil && !errors.Is(legacyErr, fs.ErrNotExist) {
		return legacyErr
	}
	if !legacy {
		return c.bound(m.Remediation, bundleFileLimit)
	}
	if _, err := c.root.Lstat(companionName); err == nil {
		return errors.New("ambiguous relationship companion")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if m.AdvisoryEvidence != nil && m.AdvisoryEvidence.Path == findingsName ||
		m.Inputs != nil && m.Inputs.Path == "raw/remediation-inputs.json.gz" {
		return errors.New("bundle mixes legacy and current evidence layouts")
	}
	return c.bound(&fileRef{legacyCompanion, m.Remediation.SHA256}, findingsLimit)
}

func (c *snapshotCopier) named(ref *fileRef, limit int64, names ...string) error {
	if ref == nil {
		return nil
	}
	if !slices.Contains(names, ref.Path) {
		return fmt.Errorf("invalid referenced evidence path %q", ref.Path)
	}
	return c.bound(ref, limit)
}

func (c *snapshotCopier) bound(ref *fileRef, limit int64) error {
	if !validDigest(ref.SHA256) {
		return fmt.Errorf("invalid referenced evidence digest for %s", ref.Path)
	}
	if err := c.copy(ref.Path, limit); err != nil {
		return err
	}
	if c.s.digests[ref.Path] != ref.SHA256 {
		return fmt.Errorf("evidence digest mismatch for %s", ref.Path)
	}
	return nil
}

func (c *snapshotCopier) projectEvidence(m runManifest) error {
	for i, p := range m.Projects {
		prefix := fmt.Sprintf("raw/projects/%d/", i+1)
		read := func(ref *fileRef, limit int64) error {
			if ref == nil {
				return nil
			}
			if !strings.HasPrefix(ref.Path, prefix) {
				return fmt.Errorf("invalid referenced evidence path %q", ref.Path)
			}
			return c.bound(ref, limit)
		}
		for _, ref := range []*fileRef{p.Lock, p.Composer, p.Inventory} {
			if err := read(ref, findingsLimit); err != nil {
				return err
			}
		}
		// A Yarn project's declarations are read with its lockfile when Audit validates or
		// replays the bundle.
		for _, ref := range []*fileRef{p.PythonDeclarations, p.CopyDeclarations, p.YarnDeclarations, p.Usage} {
			if err := read(ref, 1<<20); err != nil {
				return err
			}
		}
		for _, source := range p.Sources {
			if err := read(&source.Raw, findingsLimit); err != nil {
				return err
			}
		}
		for _, pass := range p.Passes {
			if err := read(&pass.Input, findingsLimit); err != nil {
				return err
			}
			if err := read(pass.Stderr, findingsLimit); err != nil {
				return err
			}
		}
		for _, entry := range p.Python {
			if err := read(entry.Snapshot, findingsLimit); err != nil {
				return err
			}
			if err := read(entry.Diagnostics, findingsLimit); err != nil {
				return err
			}
			if entry.Pass != nil {
				if err := read(&entry.Pass.Input, findingsLimit); err != nil {
					return err
				}
			}
			for _, source := range entry.Sources {
				if err := read(&source.Raw, findingsLimit); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
