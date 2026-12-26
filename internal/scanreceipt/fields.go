package scanreceipt

import (
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

// FieldRead ties the selected list to the one policy observation, independent
// of which native reader decoded the report. Older runs can omit both.
type FieldRead struct {
	path, digest string
}

func (p *FieldRead) Observe(path, state string, roles []string, digest *string) bool {
	if !slices.Contains(roles, "sensitive_fields") {
		return true
	}
	if p.path != "" || digest == nil || (state != "read" && state != "changed") {
		return false
	}
	switch path {
	case sensitivefields.ProjectFile, sensitivefields.File, sensitivefields.OldFile:
		p.path, p.digest = path, *digest
		return true
	}
	return false
}

func (p FieldRead) Matches(s *sensitivefields.Summary) bool {
	if s == nil {
		return p.path == ""
	}
	if s.Source == sensitivefields.FromFoundation {
		// An invalid list may have been read before parsing failed. Its
		// digest is not the digest of the foundation list used instead.
		return p.path == "" || strings.HasPrefix(s.Problem, p.path+" was not used: ")
	}
	return p.path != "" && p.path == s.Path && p.digest == s.SHA256
}
