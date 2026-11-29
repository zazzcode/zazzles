// Package report renders the audit's shared JSON, HTML and Markdown output.
package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"path"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// WriteFindings encodes the versioned findings file.
func WriteFindings(w io.Writer, f model.Findings) error {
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
	if f.Schema != model.Schema || f.AuditVersion == "" || path.Base(f.Target) != f.Target || f.Target == "." || f.Target == "" ||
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
			p.Inputs == nil || p.Libraries == nil {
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
			if l.Name == "" || l.Scope != "prod" && l.Scope != "dev" || len(l.Advisories) == 0 {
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

func relative(p string) bool {
	return p != "" && !path.IsAbs(p) && path.Clean(p) == p && p != ".." && !strings.HasPrefix(p, "../") &&
		!strings.ContainsAny(p, "\\:\x00")
}
