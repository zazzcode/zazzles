package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/zazzcode/zazzles/audit/internal/model"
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
	reported := map[string]bool{}
	// OSV-Scanner is checked twice, as a run checks it: for Python lockfiles and, with
	// --all-packages required, for Yarn (D-3).
	listed := map[string]bool{}
	for _, check := range auditTools() {
		tool := check.tool
		if listed[tool] {
			tool += " (" + check.ecosystem + ")"
		}
		listed[tool] = true
		var checked run.CheckedTool
		switch check.ecosystem {
		case model.EcosystemYarn:
			checked = run.CheckYarnTool(env.Context, env.vars, "", neutral, defaultTimeout)
		case "python":
			checked = run.CheckPythonTool(env.Context, env.vars, check.tool, "", neutral, defaultTimeout)
		default:
			checked = run.CheckTool(env.Context, env.vars, check.tool, "", neutral, "", defaultTimeout)
		}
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
			if !reported[checked.Reason] {
				fmt.Fprintln(stderr, checked.Reason)
				toolDiagnostic(stderr, checked.Diagnostic)
			}
			reported[checked.Reason] = true
		}
	}
	fmt.Fprintln(stdout, "Versions shown are defaults. A project may pin a different version.")
	return exit
}

type auditTool struct{ ecosystem, tool string }

// auditTools lists the audit tools of each ecosystem in the order of the table. An ecosystem whose
// evidence is an inventory is left out: no command runs a tool for it yet.
func auditTools() (out []auditTool) {
	for _, e := range model.Ecosystems() {
		if e.Inventory {
			continue
		}
		for _, tool := range e.Tools {
			out = append(out, auditTool{e.Name, tool})
		}
	}
	return out
}
