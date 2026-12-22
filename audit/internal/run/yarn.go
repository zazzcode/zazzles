package run

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// YarnLock is the lockfile a Yarn project is audited from.
const YarnLock = "yarn.lock"

// YarnInput is a run-owned snapshot of a Yarn project's lockfile and the osv-scanner.toml
// beside it. Lock is kept whenever it could be read, so a lockfile the reader rejects is still
// saved and fails the project the same way on replay; only a validated snapshot is scanned.
type YarnInput struct {
	Lock, Config   []byte
	Status, Reason string
	validated      bool
}

// Scannable reports whether the snapshot was read and the reader accepted it.
func (y YarnInput) Scannable() bool { return y.Status == "" && y.validated }

// PrepareYarn reads yarn.lock and an optional osv-scanner.toml from the project directory,
// rejecting a symlink in any component, and checks the lockfile with the reader (D-4).
func PrepareYarn(dir string) YarnInput {
	var result YarnInput
	root, err := os.OpenRoot(dir)
	if err != nil {
		result.Status, result.Reason = "failed", "project directory could not be opened"
		return result
	}
	defer root.Close()
	data, err := readPythonSource(root, YarnLock)
	if err != nil {
		result.Status, result.Reason = "failed", "yarn.lock is unreadable or nonregular"
		return result
	}
	result.Lock = data
	config, err := readPythonSource(root, pythonConfig)
	switch {
	case err == nil:
		result.Config = config
	case !errors.Is(err, fs.ErrNotExist):
		result.Status, result.Reason = "failed", "osv-scanner.toml is unreadable or nonregular"
		return result
	}
	if _, err := yarnlock.Read(data); err == nil {
		result.validated = true
	}
	return result
}

// CheckYarnTool checks OSV-Scanner for a Yarn project. It is the OSV-Scanner check of a Python
// lockfile with --all-packages added to the required flags (D-3, D-6).
func CheckYarnTool(ctx context.Context, vars sysenv.Vars, target, dir string, timeout time.Duration) CheckedTool {
	tool := CheckedTool{name: OSVScanner, dir: dir, timeout: timeout, ecosystem: model.EcosystemYarn, vars: vars}
	return checkPythonTool(ctx, tool, target)
}

// AuditYarn runs `osv-scanner scan source --lockfile <scratch>/yarn.lock --format json
// --no-resolve --all-packages` on a validated snapshot, in the scratch directory and with the
// environment of the Python lockfile run (invariant 1). osv-scanner.toml, when present, is
// copied beside the lockfile copy.
func AuditYarn(ctx context.Context, tool CheckedTool, input YarnInput) Result {
	if !tool.Supports() || tool.name != OSVScanner || tool.ecosystem != model.EcosystemYarn || !input.Scannable() {
		return Result{Exit: -1, Reason: "unsupported Yarn audit invocation"}
	}
	snapshot := PythonInput{Name: YarnLock, Snapshot: input.Lock, validated: true}
	if input.Config != nil {
		snapshot.Files = []PythonSource{{pythonConfig, input.Config}}
	}
	return tool.pythonInvoke(ctx, &snapshot, nil)
}
