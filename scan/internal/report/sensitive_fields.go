package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// sensitiveFieldLines say which list of sensitive field names was used, one
// statement a line. Nil, in a report from an earlier build, gives none.
func sensitiveFieldLines(s *sensitivefields.Summary) []string {
	if s == nil {
		return nil
	}
	list := "the foundation list of Zazzles"
	switch s.Source {
	case sensitivefields.FromProject:
		list = s.Path + " of the project"
	case sensitivefields.FromOldFile:
		list = "the foundation list of Zazzles together with " + s.Path
	}
	lines := []string{fmt.Sprintf("List in use: %s. Entries: %d, SHA-256: %s", list, s.Count(), s.SHA256)}
	if s.Problem != "" {
		lines = append(lines, s.Problem)
	}
	if s.IgnoredPath != "" {
		lines = append(lines, ignoredFile(s))
	}
	if n := len(s.Missing); n > 0 {
		lines = append(lines, fmt.Sprintf("Entries of the foundation list that the project's list does not have, or no longer has as credentials (%d): %s", n, strings.Join(s.Missing, ", ")))
	}
	return lines
}

func ignoredFile(s *sensitivefields.Summary) string {
	name := s.Path
	if name == "" {
		name, _, _ = strings.Cut(s.Problem, " was not used: ")
	}
	return fmt.Sprintf("%s is ignored, because the project has %s", s.IgnoredPath, name)
}

// SensitiveFieldsConsoleLine prints a stderr line for each file of the project
// that was not used, because its maintainer expects that it counts.
func SensitiveFieldsConsoleLine(w io.Writer, r *analysis.AnalysisReport) {
	s := r.SensitiveFields
	if s == nil {
		return
	}
	if s.Problem != "" {
		fmt.Fprintf(w, "scan: sensitive fields: %s\n", s.Problem)
	}
	if s.IgnoredPath != "" {
		fmt.Fprintf(w, "scan: sensitive fields: %s\n", ignoredFile(s))
	}
}
