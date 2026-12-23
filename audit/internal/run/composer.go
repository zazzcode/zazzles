package run

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
)

const Composer = "composer"
const TestedComposer = "2.11.3"
const PatchedComposer = "2.11.4"

var composerGlobal = []string{"--no-interaction", "--no-plugins", "--no-scripts"}

// ComposerSnapshot keeps the exact validated input bytes private until save or execution.
type ComposerSnapshot struct {
	manifest, lock []byte
}

func (s ComposerSnapshot) Manifest() []byte { return slices.Clone(s.manifest) }
func (s ComposerSnapshot) Lock() []byte     { return slices.Clone(s.lock) }

// SnapshotComposer reads regular files through a root confined to the discovered target.
func SnapshotComposer(target, dir string) (ComposerSnapshot, error) {
	root, err := os.OpenRoot(target)
	if err != nil {
		return ComposerSnapshot{}, errors.New("could not open Composer target")
	}
	defer root.Close()
	project, err := root.OpenRoot(dir)
	if err != nil {
		return ComposerSnapshot{}, errors.New("could not open Composer project inside the target")
	}
	defer project.Close()
	read := func(name string) ([]byte, error) {
		info, err := project.Lstat(name)
		if err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("%s must be a regular file", name)
		}
		f, err := project.Open(name)
		if err != nil {
			return nil, fmt.Errorf("could not open %s", name)
		}
		defer f.Close()
		actual, err := f.Stat()
		if err != nil || !os.SameFile(info, actual) {
			return nil, fmt.Errorf("%s changed during snapshot", name)
		}
		data, err := io.ReadAll(f)
		if err != nil {
			return nil, fmt.Errorf("could not read %s", name)
		}
		return data, nil
	}
	manifest, err := read("composer.json")
	if err != nil {
		return ComposerSnapshot{}, err
	}
	if _, err := composer.ReadManifest(manifest); err != nil {
		return ComposerSnapshot{}, err
	}
	lock, err := read("composer.lock")
	if err != nil {
		return ComposerSnapshot{}, err
	}
	if _, _, err := composer.ReadLockfile(lock); err != nil {
		return ComposerSnapshot{}, err
	}
	return ComposerSnapshot{manifest: manifest, lock: lock}, nil
}

func checkComposer(ctx context.Context, tool CheckedTool, target string) CheckedTool {
	tool.Path, tool.searchPath = trustedTool(tool.vars, Composer, target)
	tool.target = target
	hint := InstallHint(Composer, runtime.GOOS)
	if tool.Path == "" {
		tool.Reason, tool.Diagnostic = notFound(tool.vars, Composer, target)
		return tool
	}
	version := tool.composerInvoke(ctx, ComposerSnapshot{}, append([]string{"--version"}, composerGlobal...))
	line, _, _ := strings.Cut(strings.TrimSpace(string(version.Stdout)), "\n")
	fields := strings.Fields(line)
	if version.Exit != 0 || len(fields) < 3 || fields[0] != "Composer" || fields[1] != "version" || !versionLine.MatchString(fields[2]) {
		tool.Reason, tool.Diagnostic = version.Reason, version.Stderr
		if tool.Reason == "" {
			tool.Reason = "composer version check failed; " + hint
			tool.explainInterpreter("php", target, version)
		}
		return tool
	}
	tool.Version = fields[2]
	tool.Tested = tool.Version == TestedComposer || tool.Version == PatchedComposer
	help := tool.composerInvoke(ctx, ComposerSnapshot{}, append([]string{"audit", "--help"}, composerGlobal...))
	tool.Diagnostic, tool.Reason = help.Stderr, help.Reason
	required := append([]string{"--locked", "--format", "--no-dev"}, composerGlobal...)
	tool.HasFlags = help.Exit == 0 && !slices.ContainsFunc(required, func(flag string) bool {
		return !hasFlag(string(help.Stdout), flag)
	})
	if !tool.HasFlags && tool.Reason == "" {
		tool.Reason = "composer audit flag support is unverified; " + hint
	}
	return tool
}

// AuditComposer invokes only an all-packages or production audit of a validated snapshot.
func AuditComposer(ctx context.Context, tool CheckedTool, snapshot ComposerSnapshot, scope string) Result {
	if !tool.Supports() || !tool.Tested || tool.name != Composer || snapshot.lock == nil ||
		(scope != "all" && scope != "prod") {
		return Result{Exit: -1, Reason: "unsupported Composer audit invocation"}
	}
	args := append([]string{"audit", "--locked", "--format=json"}, composerGlobal...)
	if scope == "prod" {
		args = append(args, "--no-dev")
	}
	return tool.composerInvoke(ctx, snapshot, args)
}

func (tool CheckedTool) composerInvoke(ctx context.Context, snapshot ComposerSnapshot, args []string) Result {
	fail := func(reason string) Result { return Result{Exit: -1, Reason: reason} }
	parent, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil || tool.target != "" && within(tool.target, parent) {
		return fail("Composer audit scratch directory must be outside the target")
	}
	scratch, err := os.MkdirTemp(parent, "zazzles-composer-audit-")
	if err != nil {
		return fail("could not create Composer audit scratch directory")
	}
	defer os.RemoveAll(scratch)
	home, cache, tmp, dir := filepath.Join(scratch, "home"), filepath.Join(scratch, "cache"),
		filepath.Join(scratch, "tmp"), filepath.Join(scratch, "input")
	for _, path := range []string{home, cache, tmp, dir} {
		if os.Mkdir(path, 0700) != nil {
			return fail("could not initialize Composer audit scratch directories")
		}
	}
	tool.dir = dir
	tool.env = []string{
		"PATH=" + tool.searchPath, "HOME=" + home, "USERPROFILE=" + home,
		"APPDATA=" + home, "LOCALAPPDATA=" + cache, "XDG_CONFIG_HOME=" + home, "XDG_DATA_HOME=" + home,
		"XDG_CACHE_HOME=" + cache, "TMPDIR=" + tmp, "TMP=" + tmp, "TEMP=" + tmp,
		"COMPOSER_HOME=" + home, "COMPOSER_CACHE_DIR=" + cache, "GIT_CEILING_DIRECTORIES=" + scratch,
	}
	if runtime.GOOS == "windows" {
		for _, key := range []string{"SYSTEMROOT", "WINDIR"} {
			if value := tool.vars.Get(key); value != "" {
				tool.env = append(tool.env, key+"="+value)
			}
		}
	}
	if snapshot.lock != nil {
		if os.WriteFile(filepath.Join(dir, "composer.json"), snapshot.manifest, 0600) != nil ||
			os.WriteFile(filepath.Join(dir, "composer.lock"), snapshot.lock, 0600) != nil {
			return fail("could not write Composer audit snapshot")
		}
	}
	return tool.invoke(ctx, args)
}
