package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"gopkg.in/yaml.v3"
)

// pnpmProject is what the capture records about a pnpm project for its commands. Audit prints
// a pnpm command only for a project whose configuration the check with the real pnpm covers
// (TestPNPMCommandsIntegration), so the capture names what it found outside that, by kind and
// without any value: a setting can hold a registry address or a token.
type pnpmProject struct {
	// Peers lists, per member directory ("." is the project root), the names its manifest
	// declares as peers. The lockfile lists an installed peer as a production dependency.
	Peers map[string][]string `json:"peers,omitempty"`
	// Unproven lists, sorted, the kinds of configuration found that the check does not cover.
	// Empty means the configuration is plain.
	Unproven []string `json:"unproven,omitempty"`
}

// The kinds of configuration outside what the pnpm command check covers.
const (
	pnpmHookFile         = "hook_file"         // a .pnpmfile that can change what a package requires
	pnpmLockfileForm     = "lockfile_form"     // a lockfile section or setting beyond the standard ones
	pnpmManifestField    = "manifest_field"    // pnpm, overrides or resolutions in the root manifest
	pnpmManifestUnread   = "manifest_unread"   // a manifest that could not be read
	pnpmNpmrcSetting     = "npmrc_setting"     // a setting in an .npmrc of the project
	pnpmWorkspaceSetting = "workspace_setting" // a pnpm-workspace.yaml key outside pnpmWorkspaceKeys
)

var pnpmUnprovenKinds = []string{pnpmHookFile, pnpmLockfileForm, pnpmManifestField, pnpmManifestUnread, pnpmNpmrcSetting, pnpmWorkspaceSetting}

// pnpmWorkspaceKeys are the pnpm-workspace.yaml keys the check ran with: the members, the
// overrides Audit reads, which packages may build, and the minimum release age. Any other key,
// catalogs and catalogMode among them, leaves the project without commands.
var pnpmWorkspaceKeys = []string{"allowBuilds", "ignoredBuiltDependencies", "minimumReleaseAge", "minimumReleaseAgeExclude",
	"onlyBuiltDependencies", "overrides", "packages"}

func (p *pnpmProject) valid() bool {
	for dir, names := range p.Peers {
		if !filepath.IsLocal(dir) || len(names) == 0 || !slices.IsSorted(names) || len(slices.Compact(slices.Clone(names))) != len(names) ||
			slices.ContainsFunc(names, func(name string) bool { return !model.IsNPMPackageName(name) }) {
			return false
		}
	}
	for i, kind := range p.Unproven {
		if !slices.Contains(pnpmUnprovenKinds, kind) || i > 0 && p.Unproven[i-1] >= kind {
			return false
		}
	}
	return true
}

// readPNPMProject reads a pnpm project's manifests, settings files and lockfile form.
func readPNPMProject(root *os.Root, project model.Project, lock []byte) *pnpmProject {
	out := &pnpmProject{}
	found := map[string]bool{}
	exists := func(name string) bool {
		_, err := root.Lstat(name)
		return !errors.Is(err, os.ErrNotExist)
	}
	for _, member := range slices.Compact(slices.Sorted(slices.Values(append([]string{"."}, project.Workspaces...)))) {
		dir := path.Join(project.Dir, member)
		var manifest struct {
			Peers       map[string]json.RawMessage `json:"peerDependencies"`
			PNPM        json.RawMessage            `json:"pnpm"`
			Overrides   json.RawMessage            `json:"overrides"`
			Resolutions json.RawMessage            `json:"resolutions"`
		}
		data, err := readBoundDeclaration(root, path.Join(dir, "package.json"))
		if err != nil || json.Unmarshal(data, &manifest) != nil {
			found[pnpmManifestUnread] = true
		}
		// pnpm reads these fields only in the root manifest, pnpm 11 and 12 not at all, while
		// Audit reads pnpm.overrides as an override.
		if member == "." && (manifest.PNPM != nil || manifest.Overrides != nil || manifest.Resolutions != nil) {
			found[pnpmManifestField] = true
		}
		var peers []string
		for name := range manifest.Peers {
			if !model.IsNPMPackageName(name) {
				found[pnpmManifestUnread] = true
				continue
			}
			peers = append(peers, name)
		}
		if len(peers) > 0 {
			if out.Peers == nil {
				out.Peers = map[string][]string{}
			}
			slices.Sort(peers)
			out.Peers[member] = peers
		}
		if npmrc := path.Join(dir, ".npmrc"); exists(npmrc) {
			if data, err := readBoundDeclaration(root, npmrc); err != nil || !plainNpmrc(data) {
				found[pnpmNpmrcSetting] = true
			}
		}
	}
	for _, name := range []string{".pnpmfile.cjs", ".pnpmfile.mjs", ".pnpmfile.js", "pnpmfile.js"} {
		if exists(path.Join(project.Dir, name)) {
			found[pnpmHookFile] = true
		}
	}
	if workspace := path.Join(project.Dir, "pnpm-workspace.yaml"); exists(workspace) {
		var keys map[string]yaml.Node
		data, err := readBoundDeclaration(root, workspace)
		if err != nil || yaml.Unmarshal(data, &keys) != nil {
			found[pnpmWorkspaceSetting] = true
		}
		for key := range keys {
			if !slices.Contains(pnpmWorkspaceKeys, key) {
				found[pnpmWorkspaceSetting] = true
			}
		}
	}
	if !pnpm.PlainLock(lock) {
		found[pnpmLockfileForm] = true
	}
	for _, kind := range pnpmUnprovenKinds {
		if found[kind] {
			out.Unproven = append(out.Unproven, kind)
		}
	}
	return out
}

// plainNpmrc reports an .npmrc without a setting. A registry or login entry needs no place in
// the check: Audit evaluates no candidates for a project that names a registry.
func plainNpmrc(data []byte) bool {
	for line := range strings.Lines(string(data)) {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, ";") {
			return false
		}
	}
	return true
}
