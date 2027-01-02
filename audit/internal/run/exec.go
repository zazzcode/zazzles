package run

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// Result retains stdout for evidence and separates diagnostics from generated reports.
type Result struct {
	Stdout []byte
	Stderr []byte
	Exit   int
	Reason string
}

// Audit invokes exactly the package-manager audit for a single scope pass.
func Audit(ctx context.Context, tool CheckedTool, pass string) Result {
	var args []string
	switch {
	case tool.name == "npm" && pass == "all":
		args = []string{"audit", "--json", "--include=dev"}
	case tool.name == "npm" && pass == "prod":
		args = []string{"audit", "--json", "--omit=dev"}
	case tool.name == "pnpm" && pass == "all":
		args = []string{"audit", "--json"}
	case tool.name == "pnpm" && pass == "prod":
		args = []string{"audit", "--json", "--prod"}
	default:
		return Result{Exit: -1, Reason: "unsupported audit invocation"}
	}
	return tool.invoke(ctx, args)
}

// Generate creates the expected lockfile after the caller has recorded consent.
func Generate(ctx context.Context, tool CheckedTool) Result {
	if !tool.CanGenerate() {
		return Result{Exit: -1, Reason: "lockfile generation unavailable"}
	}
	return tool.invoke(ctx, generationArgs(tool.name))
}

func generationArgs(name string) []string {
	switch name {
	case "npm":
		return []string{"install", "--package-lock-only", "--ignore-scripts"}
	case "pnpm":
		return []string{"install", "--lockfile-only", "--ignore-scripts", "--ignore-pnpmfile"}
	default:
		return nil
	}
}

func (tool CheckedTool) invoke(parent context.Context, args []string) Result {
	if tool.Path == "" || tool.dir == "" {
		return Result{Exit: -1, Reason: "tool is unavailable"}
	}
	ctx, cancel := context.WithTimeout(parent, tool.timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool.Path, args...)
	cmd.Dir = tool.dir
	cmd.Env = tool.env
	cmd.WaitDelay = 750 * time.Millisecond
	boundProcess(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if errors.Is(err, exec.ErrWaitDelay) {
		_ = killGroup(cmd)
	}
	result := Result{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
	switch {
	case errors.Is(parent.Err(), context.Canceled):
		result.Exit, result.Reason = -1, "canceled"
	case ctx.Err() != nil:
		result.Exit, result.Reason = -1, tool.name+" "+args[0]+" timed out after "+tool.timeout.String()
	case err != nil:
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() >= 0 {
			result.Exit = exit.ExitCode()
		} else {
			result.Exit, result.Reason = -1, tool.name+" "+args[0]+" did not exit normally"+cause(err, cmd.Process != nil)
		}
	}
	return result
}

// cause says why a tool gave no exit code, as the end of its reason, "" when that is not known. It names only the system's own words and never a path: an
// error of os/exec has the path of the program in it, and a reason is saved.
func cause(err error, started bool) string {
	var exit *exec.ExitError
	var system syscall.Errno
	switch {
	case errors.Is(err, exec.ErrWaitDelay):
		return ": its output stayed open after it ended"
	case errors.As(err, &exit):
		if signal, ended := strings.CutPrefix(exit.String(), "signal: "); ended {
			return ": it was ended by a signal (" + signal + ")"
		}
	case !started && errors.As(err, &system):
		return ": it could not be started (" + system.Error() + ")"
	}
	return ""
}

// ReadRegular reads a file without accepting symlinks or special files.
func ReadRegular(filename string) ([]byte, error) {
	stat, err := os.Lstat(filename)
	if err != nil {
		return nil, err
	}
	if !stat.Mode().IsRegular() {
		return nil, errors.New("expected a regular file")
	}
	return os.ReadFile(filename)
}
