package cli

import (
	"errors"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	inventoryName = "inventory.json"
	inventoryRole = "inventory"
	// scannerConfig is the file beside the root manifest that OSV-Scanner reads, and scannerConfigRaw
	// its saved copy.
	scannerConfig    = "osv-scanner.toml"
	scannerConfigRaw = "source-1"
)

// inventoryProblem says what is wrong with the evidence that run.json declares for a project whose
// ecosystem has an inventory in place of a lockfile, or "" when nothing is. A project without an
// inventory and without a pass was not read; one with an inventory and without a pass was read and
// not scanned, and its status says why. For every other ecosystem, a declared inventory is the problem.
func inventoryProblem(i int, entry projectRun, m manifest) string {
	p := entry.Project
	row := model.EcosystemOf(p.Ecosystem)
	switch {
	case !row.Inventory:
		if entry.Inventory != nil || len(entry.Sources) != 0 {
			return "a project of this ecosystem has no inventory and no source beside one"
		}
		return ""
	case entry.Lock != nil || p.Lockfile != nil:
		return "a project with an inventory has no lockfile"
	case entry.Composer != nil || entry.PythonDeclarations != nil || entry.CopyDeclarations != nil || entry.YarnDeclarations != nil ||
		len(entry.Python) != 0 || len(p.PythonInputs) != 0 || p.Markers != nil || entry.Action != "" || entry.Consent != "":
		return "the project declares evidence of another ecosystem"
	case p.Tool.Name == "" && len(entry.Passes) > 0 || p.Tool.Name != "" && !slices.Contains(row.Tools, p.Tool.Name):
		return "the project names no tool that reads an inventory"
	case slices.ContainsFunc(p.Workspaces, func(member string) bool { return !safeRelative(member) }):
		return "a workspace is not a path inside the project"
	case entry.Inventory != nil && !validEvidence(i, *entry.Inventory, inventoryName, inventoryRole):
		return "the inventory has another path, role or digest form"
	case len(p.Inputs) != len(entry.Passes):
		return "the inputs differ from the passes"
	case len(entry.Passes) > 0 && entry.Inventory == nil:
		return "a pass has no inventory"
	case len(entry.Passes) == 0 && p.Status == "":
		return "a project without a pass has no status that says why"
	case len(entry.Passes) > 1:
		return "the project has more than one pass"
	case !validScannerConfig(i, entry):
		return "the sources are not the one osv-scanner.toml that the pass used"
	}
	for n, pass := range entry.Passes {
		switch {
		case pass.Scope != "all" || !validEvidence(i, pass.Input, p.Tool.Name+"-all.json", "all") || p.Inputs[n] != pass.Input:
			return "the pass is not the one pass of all scopes that reads an inventory"
		case pass.Stderr != nil:
			return "the pass has a saved error output"
		case model.HasFilePath(pass.Reason):
			return "the reason of the pass holds a path of the machine"
		case pass.Exit == externalExit && m.Mode != "external":
			return "the pass was supplied and the run was not"
		}
	}
	return ""
}

// validScannerConfig accepts no source, or the scanner's configuration beside a pass.
func validScannerConfig(i int, entry projectRun) bool {
	if len(entry.Sources) == 0 {
		return true
	}
	config := entry.Sources[0]
	return len(entry.Sources) == 1 && len(entry.Passes) == 1 && config.Source == scannerConfig &&
		validEvidence(i, config.Raw, scannerConfigRaw, "source")
}

// checkInventory reads a project's inventory and compares its modules with the project's members.
func checkInventory(p projectRun, data []byte) error {
	document, err := inventory.Decode(data)
	if err != nil {
		return err
	}
	if !slices.EqualFunc(document.Modules, p.Project.Workspaces, func(m inventory.Module, member string) bool { return m.Path == member }) {
		return errors.New("the modules differ from the project's workspaces")
	}
	return nil
}
