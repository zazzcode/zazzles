package pipeline

import (
	"path/filepath"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// addFunctionMentions shows, for each function that the project does not call, the lines
// of the project that name it. It is the one place that sees the files of every language,
// so no language runner needs to do it. A scan without such a function reads nothing more.
func addFunctionMentions(r *analysis.AnalysisReport, inv parse.Inventory) {
	paths := slices.Concat(sourcePaths(inv), inv.Config, inv.Deploy)
	analysis.AddFunctionMentions(r.Entries, paths, func(path string) ([]byte, error) {
		return inv.Inputs.ReadFile(filepath.Join(inv.Root, filepath.FromSlash(path)), "source")
	})
}

func sourcePaths(inv parse.Inventory) []string {
	out := make([]string, 0, len(inv.Files))
	for _, f := range inv.Files {
		out = append(out, f.Path)
	}
	return out
}
