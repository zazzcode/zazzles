package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/zazzcode/zazzles/audit/internal/run"
)

func toolsCommand(args []string, env Env, stdout, stderr io.Writer) int {
	fs := flags("tools", stderr)
	if fs.Parse(args) != nil || fs.NArg() != 0 {
		return exitUsage
	}
	dir, err := os.Getwd()
	if err != nil {
		return operational(stderr, err)
	}
	neutral := filepath.VolumeName(dir) + string(os.PathSeparator)
	exit := exitOK
	for _, tool := range []string{"npm", "pnpm", run.PipAudit, run.OSVScanner, run.Composer} {
		checked := run.CheckTool(env.Context, tool, "", neutral, "", defaultTimeout)
		found, tested, capability := "missing", "—", "unverified"
		if checked.Path != "" {
			found = "found"
		}
		if checked.Version != "" {
			tested = "untested"
			if checked.Tested {
				tested = "tested"
			}
		}
		if checked.HasFlags {
			capability = "supported"
		}
		fmt.Fprintf(stdout, "%s\t%s\t%s\t%s\t%s\taudit flags: %s\n", tool, found, checked.Path, checked.Version, tested, capability)
		if !checked.Supports() {
			exit = exitNotClean
			fmt.Fprintln(stderr, checked.Reason)
			toolDiagnostic(stderr, checked.Diagnostic)
		}
	}
	fmt.Fprintln(stdout, "Versions shown are defaults. A project may pin a different version.")
	return exit
}
