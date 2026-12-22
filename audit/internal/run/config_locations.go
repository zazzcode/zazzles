package run

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

// outsideFile is one configuration file a package manager reads from outside the audited
// repository; yaml marks pnpm's config.yaml, every other file is .npmrc syntax.
type outsideFile struct {
	path string
	yaml bool
}

// ResolveInstallConfig names the configuration files a package manager's own installation
// supplies: for npm its builtin npmrc, for pnpm the global etc/npmrc of the Node prefix. ok is
// false when they cannot be located. It is a variable so tests name their own locations and
// never read the machine's real installation.
var ResolveInstallConfig = resolveInstallConfig

// outsideConfigFiles is the one list of every configuration file npm or pnpm reads from
// outside the audited repository, so the gate checks each of them as it checks the project's
// own. The user-level files come from the home directory, the installation files from
// ResolveInstallConfig. reason is set when a location cannot be determined: the gate then fails
// closed, as it does when the home directory cannot be verified. npm's global file is
// redirected to os.DevNull by the caller, so it is not on the list.
func outsideConfigFiles(vars sysenv.Vars, name, toolPath, target string) (files []outsideFile, reason string) {
	home, err := vars.HomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return nil, name + " user configuration directory could not be verified"
	}
	files = []outsideFile{{path: filepath.Join(home, ".npmrc")}}
	if name == "pnpm" {
		config, ok := PNPMConfigDir(vars, home)
		if !ok {
			return nil, "pnpm user configuration directory could not be verified"
		}
		files = append(files, outsideFile{path: filepath.Join(config, "rc")}, outsideFile{path: filepath.Join(config, ".npmrc")},
			outsideFile{path: filepath.Join(config, "auth.ini")}, outsideFile{path: filepath.Join(config, "config.yaml"), yaml: true})
	}
	install, ok := ResolveInstallConfig(vars, name, toolPath, target)
	if !ok {
		return nil, name + " installation configuration could not be verified"
	}
	for _, path := range install {
		files = append(files, outsideFile{path: path})
	}
	return files, ""
}

// checkOutsideConfig reads every file outsideConfigFiles lists. A release-age key in any of
// them gives configReleaseAgeScope; anything else the gate refuses elsewhere is configUnsafe,
// with a reason when the verdict is not about a file's content.
func checkOutsideConfig(vars sysenv.Vars, name, toolPath, target string) (int, string) {
	files, reason := outsideConfigFiles(vars, name, toolPath, target)
	if reason != "" {
		return configUnsafe, reason
	}
	verdict := configSafe
	for _, file := range files {
		data, ok := optionalConfig(file.path)
		if !ok {
			return configUnsafe, ""
		}
		v := checkRC(data, nil)
		if file.yaml {
			v = workspaceSettings(data, false)
		}
		if v == configUnsafe {
			return configUnsafe, ""
		}
		if v != configSafe {
			verdict = v
		}
	}
	return verdict, ""
}

// resolveInstallConfig derives the installation files by path arithmetic, never by running the
// tool: running npm or pnpm reads the very configuration the gate has yet to check.
//
// npm reads npmrc in its own package directory (the one holding bin/npm-cli.js). It is the
// nearest ancestor of the resolved executable that holds bin/npm-cli.js, or a child named npm
// that does: the second form finds the Node-bundled npm from a Corepack shim, which resolves
// into corepack/dist inside the same node_modules.
//
// pnpm's npm-style global file is etc/npmrc under the Node prefix: PREFIX when set (it must be
// absolute), else the directory two above the resolved node executable, as npm-conf computes
// it. Without a Node on the trusted PATH there is no prefix and nothing to read.
func resolveInstallConfig(vars sysenv.Vars, name, toolPath, target string) ([]string, bool) {
	if name == "npm" {
		resolved, err := filepath.EvalSymlinks(toolPath)
		if err != nil {
			return nil, false
		}
		dir := filepath.Dir(resolved)
		for range 6 {
			for _, candidate := range []string{dir, filepath.Join(dir, "npm")} {
				if info, err := os.Stat(filepath.Join(candidate, "bin", "npm-cli.js")); err == nil && info.Mode().IsRegular() {
					return []string{filepath.Join(candidate, "npmrc")}, true
				}
			}
			if parent := filepath.Dir(dir); parent != dir {
				dir = parent
			}
		}
		return nil, false
	}
	if prefix := vars.Get("PREFIX"); prefix != "" {
		if !filepath.IsAbs(prefix) {
			return nil, false
		}
		return []string{filepath.Join(prefix, "etc", "npmrc")}, true
	}
	node, _ := trustedTool(vars, "node", target)
	if node == "" {
		return nil, true
	}
	// process.execPath is the resolved path on Linux and the invoked one on macOS: check both.
	executables := []string{node}
	if resolved, err := filepath.EvalSymlinks(node); err == nil && resolved != node {
		executables = append(executables, resolved)
	}
	var files []string
	for _, executable := range executables {
		prefix := filepath.Dir(filepath.Dir(executable))
		if runtime.GOOS == "windows" {
			prefix = filepath.Dir(executable)
		}
		if file := filepath.Join(prefix, "etc", "npmrc"); !slices.Contains(files, file) {
			files = append(files, file)
		}
	}
	return files, true
}
