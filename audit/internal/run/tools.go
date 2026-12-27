package run

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

// installGuide is a web address, because an audited project has no copy of the guide.
const installGuide = "https://github.com/zazzcode/zazzles/blob/stage/docs/audit/install-tools.md"

var versionLine = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(?:[-+][a-zA-Z0-9.-]+)?$`)
var exactPin = regexp.MustCompile(`^(npm|pnpm)@([0-9]+\.[0-9]+\.[0-9]+(?:-[a-zA-Z0-9.-]+)?)(?:\+sha(?:224|256|384|512)\.[a-fA-F0-9]+)?$`)

// CheckedTool is the result of tool preflight and carries invocation settings internally.
type CheckedTool struct {
	Path       string
	Version    string
	Tested     bool
	HasFlags   bool
	Reason     string
	Diagnostic []byte
	Markers    *model.PythonMarkers

	name, dir          string
	target, searchPath string
	// ecosystem keys the OSV-Scanner check and invocation: Yarn and an ecosystem with
	// an inventory require --all-packages, a Python lockfile does not (D-3).
	ecosystem string
	// vars is the environment the check reads; the tool runs with env, which it derives.
	vars     sysenv.Vars
	env      []string
	timeout  time.Duration
	generate bool
}

// CanGenerate reports whether manual consent can be offered for this configuration.
func (t CheckedTool) CanGenerate() bool { return t.Reason == "" && t.generate }

// Supports reports whether the tool may run an audit.
func (t CheckedTool) Supports() bool { return t.Reason == "" && t.HasFlags }

// CheckTool validates configuration and checks version and help in dir. vars is the
// environment it reads; the zero Vars is the process environment. The tools that audit Python
// projects are checked for an ecosystem, by CheckPythonTool, and so are those of Yarn, Maven and Gradle.
func CheckTool(ctx context.Context, vars sysenv.Vars, name, target, dir, pin string, timeout time.Duration) CheckedTool {
	tool := CheckedTool{name: name, dir: dir, timeout: timeout, vars: vars}
	if name == Composer {
		return checkComposer(ctx, tool, target)
	}
	if name != "npm" && name != "pnpm" {
		tool.Reason = "unsupported audit tool"
		return tool
	}
	toolPath, searchPath := trustedTool(vars, name, target)
	if toolPath == "" {
		tool.Reason, tool.Diagnostic = notFound(vars, name, target)
		return tool
	}
	tool.Path = toolPath
	expected := ""
	if pin != "" {
		match := exactPin.FindStringSubmatch(pin)
		if match == nil || match[1] != name {
			tool.Reason = "unsupported packageManager pin"
			return tool
		}
		expected = match[2]
	}
	env, gen, reason := validatedConfig(vars, name, dir, target, searchPath, toolPath)
	if reason != "" {
		tool.Reason = reason
		return tool
	}
	if pin == "" {
		env = append(env, "COREPACK_ENABLE_PROJECT_SPEC=0")
	}
	tool.env = env
	tool.generate = gen
	result := tool.invoke(ctx, []string{"--version"})
	version := strings.TrimSpace(string(result.Stdout))
	if result.Exit != 0 || !versionLine.MatchString(version) || name == "pnpm" && expected != "" && version != expected {
		tool.Diagnostic = result.Stderr
		switch {
		case result.Reason != "":
			tool.Reason = result.Reason
		case name == "pnpm" && expected != "":
			tool.Reason = "packageManager pins pnpm@" + expected + ", which is not installed; run corepack install in the project; see " + installGuide
		default:
			tool.Reason = name + " version check failed; " + InstallHint(name, runtime.GOOS)
		}
		tool.explainInterpreter("node", target, result)
		return tool
	}
	tool.Version = version
	tool.Tested = name == "npm" && version == "12.2.0" || name == "pnpm" && (version == "11.25.0" || version == "12.23.0")
	result = tool.invoke(ctx, []string{"audit", "--help"})
	tool.Diagnostic = result.Stderr
	if result.Reason != "" {
		tool.Reason = result.Reason
		return tool
	}
	help := string(result.Stdout)
	helpConfirms := hasFlag(help, "--json") &&
		(name == "npm" && hasFlag(help, "--include") && hasFlag(help, "--omit") || name == "pnpm" && hasFlag(help, "--prod"))
	// Every tested version ran both exact audit invocations during the capture.
	tool.HasFlags = result.Exit == 0 && (helpConfirms || tool.Tested)
	if !tool.HasFlags {
		tool.Reason = name + " audit flag support is unverified; " + InstallHint(name, runtime.GOOS)
	}
	tool.generate = tool.generate && tool.Tested
	return tool
}

func hasFlag(help, flag string) bool {
	return slices.Contains(strings.FieldsFunc(help, func(r rune) bool {
		return !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-", r)
	}), flag)
}

func trustedTool(vars sysenv.Vars, name, target string) (string, string) {
	var entries []string
	var executable string
	for _, entry := range filepath.SplitList(vars.Get("PATH")) {
		if !filepath.IsAbs(entry) {
			continue
		}
		dir, err := filepath.EvalSymlinks(entry)
		if err != nil || target != "" && within(target, dir) {
			continue
		}
		stat, err := os.Stat(dir)
		if err != nil || !stat.IsDir() || stat.Mode().Perm()&0022 != 0 {
			continue
		}
		entries = append(entries, dir)
		if executable != "" {
			continue
		}
		candidate := filepath.Join(dir, name)
		resolved, err := filepath.EvalSymlinks(candidate)
		if err != nil || target != "" && within(target, resolved) {
			continue
		}
		stat, err = os.Stat(resolved)
		if err == nil && stat.Mode().IsRegular() && stat.Mode().Perm()&0111 != 0 && stat.Mode().Perm()&0022 == 0 {
			// Keep the invocation name for Corepack shims.
			executable = candidate
		}
	}
	return executable, strings.Join(entries, string(os.PathListSeparator))
}

// skippedTool finds the first executable of this name on PATH that trustedTool does not use. It
// returns the folder and why it is not used, and the folder of the file itself when that one
// passes the check: a package manager's shared folder often only links to it.
func skippedTool(vars sysenv.Vars, name, target string) (folder, why, own string) {
	for _, entry := range filepath.SplitList(vars.Get("PATH")) {
		if entry == "" {
			entry = "."
		}
		resolved, err := filepath.EvalSymlinks(filepath.Join(entry, name))
		if err != nil {
			continue
		}
		file, err := os.Stat(resolved)
		if err != nil || !file.Mode().IsRegular() || file.Mode().Perm()&0111 == 0 {
			continue
		}
		dir, err := filepath.EvalSymlinks(entry)
		if err != nil {
			continue
		}
		stat, err := os.Stat(dir)
		if err != nil {
			continue
		}
		switch {
		case !filepath.IsAbs(entry):
			return entry, "its PATH entry is not an absolute path", ""
		case target != "" && (within(target, dir) || within(target, resolved)):
			return entry, "it is inside the audited project", ""
		case file.Mode().Perm()&0022 != 0:
			return entry, "other accounts can change its file", ""
		case stat.Mode().Perm()&0022 != 0:
			if own = filepath.Dir(resolved); filepath.Base(resolved) != name {
				return entry, "other accounts can write to its folder", ""
			}
			if stat, err := os.Stat(own); err != nil || stat.Mode().Perm()&0022 != 0 {
				own = ""
			}
			return entry, "other accounts can write to its folder", own
		}
	}
	return "", "", ""
}

// notFound is the reason for a tool that trustedTool did not find, and the text for standard
// error. Only that text names folders: the reason is saved in the report.
func notFound(vars sysenv.Vars, name, target string) (string, []byte) {
	reason := name + " was not found on a trusted absolute PATH; "
	folder, why, own := skippedTool(vars, name, target)
	if folder == "" {
		return reason + InstallHint(name, runtime.GOOS), nil
	}
	text := name + ": found in " + shownPath(folder) + ", but not used: " + why + ".\n"
	if own != "" {
		text += "The file itself is in a folder that Audit accepts. For this command, put it first on PATH: " + shownPath(own) + "\n"
	}
	return reason + "it is installed, but not used because " + why + "; put a folder that only you can write to first on PATH; see " +
		installGuide + "#trusted-folders", []byte(text)
}

// exitNotFound is how env and sh end when the program they should start is not on PATH.
const exitNotFound = 127

// explainInterpreter replaces the reason of a failed version check when the program that runs
// the tool could not be started because it is on PATH but not used. The tool's own standard error
// stays.
func (t *CheckedTool) explainInterpreter(name, target string, result Result) {
	if result.Exit != exitNotFound {
		return
	}
	if path, _ := trustedTool(t.vars, name, target); path != "" {
		return
	}
	if folder, _, _ := skippedTool(t.vars, name, target); folder != "" {
		reason, text := notFound(t.vars, name, target)
		t.Reason, t.Diagnostic = reason, slices.Concat(result.Stderr, text)
	}
}

// shownPath quotes a folder name with characters that could change the terminal or add a line.
func shownPath(path string) string {
	if strings.ContainsFunc(path, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return strconv.Quote(path)
	}
	return path
}

func within(parent, child string) bool {
	relative, err := filepath.Rel(parent, child)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator))
}

// InstallHint names a manual installation step for this platform.
func InstallHint(tool, goos string) string {
	hint := "install Node.js from nodejs.org"
	if tool == PipAudit {
		hint = "python3 -m pip install pip-audit"
		switch goos {
		case "darwin":
			hint = "pipx install pip-audit, brew install pip-audit or a virtual environment"
		case "linux":
			hint = "pipx install pip-audit"
		}
	}
	if tool == OSVScanner {
		hint = "go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v" + TestedOSVScanner
		switch goos {
		case "darwin":
			hint = "go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v" + TestedOSVScanner + " or brew install osv-scanner"
		case "linux":
			hint = "install the release binary from https://github.com/google/osv-scanner/releases"
		}
	}
	if tool == Composer {
		hint = "install PHP and Composer using https://getcomposer.org/download/"
		switch goos {
		case "darwin":
			hint = "install PHP and Composer from https://getcomposer.org/download/ or with brew install composer"
		case "linux":
			hint = "install your distribution's composer package (for example, sudo apt install composer)"
		}
	}
	if tool == "npm" {
		switch goos {
		case "darwin":
			hint = "install Node.js from nodejs.org or with brew install node"
		case "linux":
			hint = "install your distribution's nodejs package"
		}
	}
	if tool == "pnpm" {
		hint = "npm install -g pnpm"
		if goos == "linux" || goos == "darwin" {
			hint = "corepack enable pnpm"
		}
	}
	return hint + "; see " + installGuide
}

// LockfileHint gives the manual generation command for a trusted checkout.
func LockfileHint(tool string) string {
	if tool == model.EcosystemYarn {
		// Audit never runs Yarn; both commands write the lockfile without running a script.
		return "in a trusted checkout run yarn install --mode=update-lockfile (Yarn 2 or later) or yarn install --ignore-scripts (Yarn 1); see " + installGuide
	}
	return "in a trusted checkout run " + tool + " " + strings.Join(generationArgs(tool), " ") + "; see " + installGuide
}
