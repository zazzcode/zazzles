// Package report renders the audit's shared JSON, HTML and Markdown output.
package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// WriteFindings encodes the versioned findings file.
func WriteFindings(w io.Writer, f model.Findings) error {
	if !validFindings(f) {
		return errors.New("normalized findings failed schema validation")
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(f)
}

// ReadFindings validates saved findings before they can drive status or rendering.
func ReadFindings(data []byte) (model.Findings, error) {
	var f model.Findings
	reader := json.NewDecoder(bytes.NewReader(data))
	reader.DisallowUnknownFields()
	if reader.Decode(&f) != nil || reader.Decode(new(any)) != io.EOF || !validFindings(f) {
		return model.Findings{}, errors.New("invalid or unsupported findings schema")
	}
	return f, nil
}

func validFindings(f model.Findings) bool {
	if f.Schema != model.Schema || f.AuditVersion == "" || model.HasFilePath(f.AuditVersion) ||
		!relative(f.Target) || path.Base(f.Target) != f.Target || f.Target == "." ||
		f.TargetRevision != "" && !revisionPattern.MatchString(f.TargetRevision) ||
		slices.ContainsFunc(f.Limits, model.HasFilePath) || slices.ContainsFunc(f.Ecosystems, model.HasFilePath) ||
		f.Projects == nil || f.Limits == nil || f.Ecosystems == nil || f.FailOn != "" && model.SeverityRank(f.FailOn) == 6 {
		return false
	}
	if _, err := time.Parse(time.RFC3339Nano, f.GeneratedAt); err != nil {
		return false
	}
	switch f.Scope {
	case "all", "prod", "dev":
	default:
		return false
	}
	switch f.Layout {
	case "empty", "single", "workspace", "monorepo":
	default:
		return false
	}
	for _, p := range f.Projects {
		if !relative(p.Dir) || p.Name == "" || p.Language == "" || p.Ecosystem == "" || len(p.Workspaces) == 0 ||
			p.Inputs == nil || p.Libraries == nil || !safeProject(p) || !validMaintenance(p.Maintenance) {
			return false
		}
		switch p.Status {
		case "audited":
		case "failed", "excluded", "no_lockfile", "unsupported":
			if p.Reason == "" || len(p.Libraries) != 0 {
				return false
			}
		default:
			return false
		}
		for _, l := range p.Libraries {
			if l.Name == "" || l.Scope != "prod" && l.Scope != "dev" || len(l.Advisories) == 0 || !safeLibrary(l) {
				return false
			}
			for _, a := range l.Advisories {
				if len(a.IDs) == 0 || a.Severity == "" || a.Source == "" {
					return false
				}
			}
		}
		if p.Counts != model.Count(p.Libraries) {
			return false
		}
	}
	return true
}

var revisionPattern = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func safeProject(p model.Project) bool {
	if slices.ContainsFunc([]string{p.Name, p.Language, p.Ecosystem, p.Tool.Name, p.Tool.Version, p.Tool.Pinned, p.Reason}, model.HasFilePath) ||
		slices.ContainsFunc(p.Workspaces, func(p string) bool { return !relative(p) }) {
		return false
	}
	if p.Lockfile != nil {
		names := map[string]string{"npm": "package-lock.json", "pnpm": "pnpm-lock.yaml"}
		name := names[p.Tool.Name]
		if name == "" || !relative(p.Lockfile.Path) || p.Lockfile.Path != path.Join(p.Dir, name) ||
			!digestPattern.MatchString(p.Lockfile.SHA256) && (p.Status == "audited" || p.Lockfile.SHA256 != "") {
			return false
		}
	}
	for _, input := range p.Inputs {
		if !relative(input.Path) || !strings.HasPrefix(input.Path, "raw/projects/") ||
			!digestPattern.MatchString(input.SHA256) || input.Scope != "all" && input.Scope != "prod" {
			return false
		}
	}
	return true
}

func safeLibrary(l model.Library) bool {
	if slices.ContainsFunc([]string{l.Name, l.Version, l.Fix.Package, l.Fix.Target, l.Fix.Change, l.Fix.Source}, model.HasFilePath) ||
		slices.ContainsFunc(l.Fix.Unresolved, model.HasFilePath) {
		return false
	}
	for _, p := range l.Paths {
		if !relative(p.Workspace) || slices.ContainsFunc(p.Chain, model.HasFilePath) {
			return false
		}
	}
	for _, a := range l.Advisories {
		if slices.ContainsFunc([]string{a.Title, a.Severity, a.Affected, a.Patched, a.Source}, model.HasFilePath) ||
			slices.ContainsFunc(a.IDs, model.HasFilePath) || slices.ContainsFunc(a.CWE, model.HasFilePath) ||
			a.CVSS != nil && model.HasFilePath(a.CVSS.Vector) ||
			a.URL != "" && model.AdvisoryURL(a.URL) != a.URL {
			return false
		}
	}
	return true
}

func relative(p string) bool {
	return p != "" && !path.IsAbs(p) && path.Clean(p) == p && p != ".." && !strings.HasPrefix(p, "../") &&
		!strings.ContainsAny(p, "\\:\x00")
}
