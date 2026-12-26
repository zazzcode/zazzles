package run

import (
	"bufio"
	"context"
	"debug/elf"
	"debug/macho"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

const TestedOSVScanner = "2.7.1"

// CheckPythonTool checks pip-audit or OSV-Scanner for a Python project.
func CheckPythonTool(ctx context.Context, vars sysenv.Vars, name, target, dir string, timeout time.Duration) CheckedTool {
	tool := CheckedTool{name: name, dir: dir, timeout: timeout, ecosystem: "python", vars: vars}
	if !PythonTool(name) {
		tool.Reason = "unsupported audit tool"
		return tool
	}
	return checkPythonTool(ctx, tool, target)
}

func checkPythonTool(ctx context.Context, tool CheckedTool, target string) CheckedTool {
	tool.Path, tool.searchPath = trustedTool(tool.vars, tool.name, target)
	tool.target = target
	hint := InstallHint(tool.name, runtime.GOOS)
	if tool.Path == "" {
		tool.Reason, tool.Diagnostic = notFound(tool.vars, tool.name, target)
		return tool
	}
	result := tool.pythonInvoke(ctx, nil, []string{"--version"})
	line, _, _ := strings.Cut(strings.TrimSpace(string(result.Stdout)), "\n")
	prefix := "pip-audit "
	helpArgs := []string{"--help"}
	required := []string{"--requirement", "--no-deps", "--disable-pip", "--format", "--progress-spinner"}
	if tool.name == OSVScanner {
		prefix = "osv-scanner version: "
		helpArgs = []string{"scan", "source", "--help"}
		required = []string{"--lockfile", "--format", "--no-resolve"}
		if tool.allPackages() {
			required = append(required, "--all-packages")
		}
	}
	version, matched := strings.CutPrefix(strings.TrimSpace(line), prefix)
	version = strings.TrimPrefix(version, "v")
	if result.Exit != 0 || !matched || !versionLine.MatchString(version) {
		tool.Diagnostic = result.Stderr
		tool.Reason = result.Reason
		if tool.Reason == "" {
			tool.Reason = tool.name + " version check failed; " + hint
		}
		return tool
	}
	tool.Version = version
	tool.Tested = tool.name == PipAudit && version == "2.10.1" || tool.name == OSVScanner && version == TestedOSVScanner
	result = tool.pythonInvoke(ctx, nil, helpArgs)
	tool.Diagnostic = result.Stderr
	tool.Reason = result.Reason
	tool.HasFlags = result.Exit == 0 && !slices.ContainsFunc(required, func(flag string) bool {
		return !hasFlag(string(result.Stdout), flag)
	})
	if !tool.HasFlags && tool.Reason == "" {
		tool.Reason = tool.name + " audit flag support is unverified; " + hint
		if tool.allPackages() {
			tool.Reason = tool.name + " audit flag support is unverified for a " + tool.kind() + " project, which needs --all-packages; " + hint
		}
	}
	if tool.name == PipAudit && tool.Supports() {
		tool.Markers = pythonMarkers(tool.Path, tool.searchPath)
	}
	return tool
}

// AuditPython invokes one tool with one validated, run-owned snapshot.
func AuditPython(ctx context.Context, tool CheckedTool, input PythonInput) Result {
	if !tool.Supports() || input.Status != "" || !input.validated || tool.ecosystem != "python" ||
		tool.name == PipAudit && PythonLock(input.Name) ||
		tool.name == OSVScanner && !PythonLock(input.Name) || !PythonTool(tool.name) {
		return Result{Exit: -1, Reason: "unsupported Python audit invocation"}
	}
	return tool.pythonInvoke(ctx, &input, nil)
}

// allPackages reports whether the scanner has to list every package, for the check of what it
// examined. A Python lockfile has no such check.
func (tool CheckedTool) allPackages() bool {
	return tool.ecosystem == model.EcosystemYarn || model.EcosystemOf(tool.ecosystem).Inventory
}

// kind names the ecosystem in a reason.
func (tool CheckedTool) kind() string {
	if tool.ecosystem == model.EcosystemYarn {
		return "Yarn"
	}
	if row := model.EcosystemOf(tool.ecosystem); row.Inventory {
		return row.Display
	}
	return "Python"
}

// pythonInvoke runs one tool in a run-owned scratch directory with a confined environment. It
// serves a Python input, a Yarn lockfile (D-3) and an inventory; its failure reasons name the
// ecosystem.
func (tool CheckedTool) pythonInvoke(ctx context.Context, input *PythonInput, args []string) Result {
	fail := func(reason string) Result { return Result{Exit: -1, Reason: reason} }
	kind := tool.kind()
	parent, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil || tool.target != "" && within(tool.target, parent) {
		return fail(kind + " audit scratch directory must be outside the target")
	}
	scratch, err := os.MkdirTemp(parent, "zazzles-"+strings.ToLower(kind)+"-audit-")
	if err != nil {
		return fail("could not create " + kind + " audit scratch directory")
	}
	defer os.RemoveAll(scratch)
	tool.env = []string{
		"PATH=" + tool.searchPath, "HOME=" + scratch, "USERPROFILE=" + scratch,
		"XDG_CACHE_HOME=" + scratch, "XDG_CONFIG_HOME=" + scratch, "XDG_DATA_HOME=" + scratch,
		"APPDATA=" + scratch, "LOCALAPPDATA=" + scratch, "TMPDIR=" + scratch, "TMP=" + scratch, "TEMP=" + scratch,
		"PIP_CONFIG_FILE=" + os.DevNull, "PIP_NO_CACHE_DIR=1", "PYTHONNOUSERSITE=1",
		"PYTHONSAFEPATH=1", "PYTHONDONTWRITEBYTECODE=1", "PYTHONUTF8=1",
	}
	if runtime.GOOS == "windows" {
		for _, key := range []string{"SYSTEMROOT", "WINDIR"} {
			if value := tool.vars.Get(key); value != "" {
				tool.env = append(tool.env, key+"="+value)
			}
		}
	}
	if input != nil {
		if err := os.Mkdir(filepath.Join(scratch, "input"), 0700); err != nil {
			return fail("could not create " + kind + " audit input directory")
		}
		filename := "requirements.txt"
		if tool.name == OSVScanner {
			filename = input.Name
		}
		location := filepath.Join(scratch, "input", filename)
		if err := os.WriteFile(location, input.Snapshot, 0600); err != nil {
			return fail("could not write " + kind + " audit input snapshot")
		}
		if tool.name == OSVScanner {
			for _, file := range input.Files {
				if file.Path != pythonConfig || os.WriteFile(filepath.Join(scratch, "input", pythonConfig), file.Data, 0600) != nil {
					return fail("could not write OSV-Scanner config snapshot")
				}
			}
			args = []string{"scan", "source", "--lockfile", location, "--format", "json", "--no-resolve"}
			if tool.allPackages() {
				args = append(args, "--all-packages")
			}
		} else {
			args = []string{"--requirement", location, "--no-deps", "--disable-pip", "--format", "json", "--progress-spinner", "off"}
		}
	}
	return tool.invoke(ctx, args)
}

var pythonHeaderVersion = regexp.MustCompile(`(?m)^#define[ \t]+PY_VERSION[ \t]+"([^"]+)"`)

var pythonExecutableVersion = regexp.MustCompile(`^python([0-9]+\.[0-9]+(?:\.[0-9]+)?)$`)

func pythonMarkers(tool, searchPath string) *model.PythonMarkers {
	platform, machine := runtime.GOOS, runtime.GOARCH
	if platform == "windows" {
		platform = "win32"
	}
	if platform == "darwin" && machine == "amd64" || platform == "linux" && machine == "amd64" {
		machine = "x86_64"
	} else if platform == "linux" && machine == "arm64" {
		machine = "aarch64"
	}
	markers := &model.PythonMarkers{Version: "unknown", Platform: platform, Machine: machine}
	resolved, err := filepath.EvalSymlinks(tool)
	if err != nil {
		return markers
	}
	f, err := os.Open(resolved)
	if err != nil {
		return markers
	}
	defer f.Close()
	// pip-audit --version reports its own version only. Read trusted interpreter
	// metadata without executing an extra program or importing Python in the target.
	line, err := bufio.NewReaderSize(f, 4096).ReadSlice('\n')
	if err != nil {
		return markers
	}
	fields := strings.Fields(strings.TrimPrefix(string(line), "#!"))
	if !strings.HasPrefix(string(line), "#!") || len(fields) == 0 {
		return markers
	}
	python := fields[0]
	if filepath.Base(python) == "env" && len(fields) == 2 {
		for _, dir := range filepath.SplitList(searchPath) {
			candidate := filepath.Join(dir, fields[1])
			if st, err := os.Stat(candidate); err == nil && st.Mode().IsRegular() && st.Mode().Perm()&0111 != 0 {
				python = candidate
				break
			}
		}
	}
	if !filepath.IsAbs(python) {
		return markers
	}
	if binary, err := filepath.EvalSymlinks(python); err == nil {
		if machine := pythonMachine(binary); machine != "" {
			markers.Machine = machine
		}
	}
	prefix := filepath.Dir(filepath.Dir(python))
	if data, err := os.ReadFile(filepath.Join(prefix, "pyvenv.cfg")); err == nil {
		for line := range strings.SplitSeq(string(data), "\n") {
			key, value, found := strings.Cut(line, "=")
			version := strings.TrimSpace(value)
			if found && (strings.TrimSpace(key) == "version" || strings.TrimSpace(key) == "version_info") && model.IsPythonVersion(version) {
				markers.Version = version
				return markers
			}
		}
	}
	entries, _ := filepath.Glob(filepath.Join(prefix, "conda-meta", "python-[0-9]*.json"))
	for _, entry := range entries {
		var record struct{ Name, Version string }
		if data, err := os.ReadFile(entry); err == nil && json.Unmarshal(data, &record) == nil &&
			record.Name == "python" && model.IsPythonVersion(record.Version) {
			markers.Version = record.Version
			return markers
		}
	}
	if resolved, err := filepath.EvalSymlinks(python); err == nil {
		python = resolved
	} else if errors.Is(err, os.ErrNotExist) {
		return markers
	}
	if m := pythonExecutableVersion.FindStringSubmatch(filepath.Base(python)); m != nil {
		for _, suffix := range []string{"", "t", "m"} {
			filename := filepath.Join(filepath.Dir(filepath.Dir(python)), "include", "python"+m[1]+suffix, "patchlevel.h")
			if data, err := os.ReadFile(filename); err == nil {
				if match := pythonHeaderVersion.FindSubmatch(data); match != nil && model.IsPythonVersion(string(match[1])) {
					markers.Version = string(match[1])
					return markers
				}
			}
		}
		markers.Version = m[1]
	}
	return markers
}

func pythonMachine(binary string) string {
	switch runtime.GOOS {
	case "darwin":
		if f, err := macho.Open(binary); err == nil {
			defer f.Close()
			switch f.Cpu {
			case macho.CpuAmd64:
				return "x86_64"
			case macho.CpuArm64:
				return "arm64"
			}
		}
	case "linux":
		if f, err := elf.Open(binary); err == nil {
			defer f.Close()
			switch f.Machine {
			case elf.EM_X86_64:
				return "x86_64"
			case elf.EM_AARCH64:
				return "aarch64"
			case elf.EM_386:
				return "i686"
			}
		}
	}
	return ""
}
