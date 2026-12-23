package cli

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"gopkg.in/yaml.v3"
)

// pnpmProject is what the capture records about a pnpm project for its commands. Audit prints
// a pnpm command only for a project whose configuration the check with the real pnpm covers
// (TestPNPMCommandsIntegration), so the capture names what it found outside that, by kind and
// without any value: a setting can hold a registry address or a token.
type pnpmProject struct {
	// Repeated lists, per member directory ("." is the project root), the names its manifest
	// declares in more than one of dependencies, devDependencies and optionalDependencies. The
	// lockfile lists one of them.
	Repeated map[string][]string `json:"repeated,omitempty"`
	// MissingPeers names the optional peers of locked packages that are not installed. pnpm
	// links such a peer as soon as its package is installed.
	MissingPeers []string `json:"missing_peers,omitempty"`
	// WorkspacePackages is set when pnpm-workspace.yaml has a packages key: pnpm then asks for
	// -w to add a dependency to the root.
	WorkspacePackages bool `json:"workspace_packages,omitempty"`
	// Unproven lists, sorted, the kinds of configuration found that the check does not cover.
	// Empty means the configuration is plain.
	Unproven []string `json:"unproven,omitempty"`
}

// The kinds of configuration outside what the pnpm command check covers.
const (
	pnpmHookFile         = "hook_file"         // a .pnpmfile that can change what a package requires
	pnpmLockfileForm     = "lockfile_form"     // a lockfile section or setting beyond the standard ones
	pnpmManifestDrift    = "manifest_drift"    // declarations, members or overrides that differ from the lockfile's
	pnpmManifestField    = "manifest_field"    // pnpm, overrides or resolutions in the root manifest
	pnpmManifestPeer     = "manifest_peer"     // a manifest of the project that declares peers
	pnpmManifestUnread   = "manifest_unread"   // a manifest that could not be read
	pnpmNpmrcSetting     = "npmrc_setting"     // a setting in an .npmrc of the project
	pnpmOuterWorkspace   = "outer_workspace"   // a pnpm-workspace.yaml or .pnpmfile in a folder above the project
	pnpmUnsettledPeer    = "unsettled_peer"    // a peer of a locked package that pnpm could resolve otherwise (pnpm.LockPeers)
	pnpmWorkspaceSetting = "workspace_setting" // a pnpm-workspace.yaml key outside pnpmWorkspaceKeys
)

var pnpmUnprovenKinds = []string{pnpmHookFile, pnpmLockfileForm, pnpmManifestDrift, pnpmManifestField, pnpmManifestPeer, pnpmManifestUnread,
	pnpmNpmrcSetting, pnpmOuterWorkspace, pnpmUnsettledPeer, pnpmWorkspaceSetting}

// pnpmWorkspaceKeys are the pnpm-workspace.yaml keys the check ran with: the members, the
// overrides Audit reads, which packages may build, and the minimum release age. Any other key,
// catalogs and catalogMode among them, leaves the project without commands.
var pnpmWorkspaceKeys = []string{"allowBuilds", "ignoredBuiltDependencies", "minimumReleaseAge", "minimumReleaseAgeExclude",
	"onlyBuiltDependencies", "overrides", "packages"}

func (p *pnpmProject) valid() bool {
	names := func(list []string) bool {
		return len(list) > 0 && slices.IsSorted(list) && len(slices.Compact(slices.Clone(list))) == len(list) &&
			!slices.ContainsFunc(list, func(name string) bool { return !model.IsNPMPackageName(name) })
	}
	for dir, list := range p.Repeated {
		if !filepath.IsLocal(dir) || !names(list) {
			return false
		}
	}
	if p.MissingPeers != nil && !names(p.MissingPeers) {
		return false
	}
	for i, kind := range p.Unproven {
		if !slices.Contains(pnpmUnprovenKinds, kind) || i > 0 && p.Unproven[i-1] >= kind {
			return false
		}
	}
	return true
}

// publicRegistryFor says whether a Node project installs from the public registry. The pnpm
// command check replaces it, because there the real pnpm installs from a local registry.
var publicRegistryFor = freshness.PublicRegistryFor

// pnpmHookFiles are the names of a pnpm hook file.
var pnpmHookFiles = []string{".pnpmfile.cjs", ".pnpmfile.mjs", ".pnpmfile.js", "pnpmfile.js"}

// readPNPMProject reads a pnpm project's manifests, settings files and lockfile form. target is
// the audited folder, whose parent folders are looked at for a workspace above the project.
func readPNPMProject(root *os.Root, target string, project model.Project, lock []byte) *pnpmProject {
	out := &pnpmProject{}
	found := map[string]bool{}
	exists := func(name string) bool {
		_, err := root.Lstat(name)
		return !errors.Is(err, os.ErrNotExist)
	}
	locked, lockErr := pnpm.ImporterSpecifiers(lock)
	if lockErr != nil {
		found[pnpmLockfileForm] = true
	}
	// overridden holds, per name, the lockfile ranges that differ from the declared ones.
	overridden := map[string][]string{}
	add := func(list *map[string][]string, member string, names []string) {
		if len(names) > 0 {
			if *list == nil {
				*list = map[string][]string{}
			}
			slices.Sort(names)
			(*list)[member] = names
		}
	}
	for _, member := range slices.Compact(slices.Sorted(slices.Values(append([]string{"."}, project.Workspaces...)))) {
		dir := path.Join(project.Dir, member)
		var manifest struct {
			Dependencies map[string]json.RawMessage `json:"dependencies"`
			Development  map[string]json.RawMessage `json:"devDependencies"`
			Optional     map[string]json.RawMessage `json:"optionalDependencies"`
			Peers        map[string]json.RawMessage `json:"peerDependencies"`
			PNPM         json.RawMessage            `json:"pnpm"`
			Overrides    json.RawMessage            `json:"overrides"`
			Resolutions  json.RawMessage            `json:"resolutions"`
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
		// pnpm installs a member's own peers and resolves them again at any install.
		if len(manifest.Peers) > 0 {
			found[pnpmManifestPeer] = true
		}
		var repeated []string
		sections := map[string]map[string]json.RawMessage{"dependencies": manifest.Dependencies, "devDependencies": manifest.Development,
			"optionalDependencies": manifest.Optional}
		declared := map[string]int{}
		for _, entries := range sections {
			for name := range entries {
				declared[name]++
			}
		}
		for name, count := range declared {
			switch {
			case !model.IsNPMPackageName(name):
				found[pnpmManifestUnread] = true
			case count > 1:
				repeated = append(repeated, name)
			}
		}
		add(&out.Repeated, member, repeated)
		// Every declaration is in the lockfile with the same range, and the lockfile holds no
		// other: a command on a manifest that was edited since the last install also installs
		// those edits. A repeated name is in the lockfile once.
		for section, entries := range sections {
			for name, raw := range entries {
				var declaredRange string
				if json.Unmarshal(raw, &declaredRange) != nil {
					found[pnpmManifestUnread] = true
				} else if specifier, ok := locked[member][section][name]; !ok && declared[name] == 1 {
					found[pnpmManifestDrift] = true
				} else if ok && specifier != declaredRange && declared[name] == 1 {
					// The lockfile holds an override's range in place of the declared one.
					overridden[name] = append(overridden[name], specifier)
				}
			}
			for name := range locked[member][section] {
				if _, ok := entries[name]; !ok && declared[name] == 0 && manifest.Peers[name] == nil {
					found[pnpmManifestDrift] = true
				}
			}
		}
		if npmrc := path.Join(dir, ".npmrc"); exists(npmrc) {
			if data, err := readBoundDeclaration(root, npmrc); err != nil || !plainNpmrc(data) {
				found[pnpmNpmrcSetting] = true
			}
		}
	}
	for _, name := range pnpmHookFiles {
		if exists(path.Join(project.Dir, name)) {
			found[pnpmHookFile] = true
		}
	}
	// members are the folders the workspace file's patterns match, the root first.
	members := []string{"."}
	var overrides map[string]string
	if workspace := path.Join(project.Dir, "pnpm-workspace.yaml"); exists(workspace) {
		var keys map[string]yaml.Node
		data, err := readBoundDeclaration(root, workspace)
		if err != nil || yaml.Unmarshal(data, &keys) != nil {
			found[pnpmWorkspaceSetting] = true
		}
		for key, value := range keys {
			if !slices.Contains(pnpmWorkspaceKeys, key) {
				found[pnpmWorkspaceSetting] = true
			}
			// An override's value is a version range. One that names another package ($name, an
			// npm: alias) changes with that package or installs another one.
			if key == "overrides" && value.Decode(&overrides) != nil {
				found[pnpmWorkspaceSetting] = true
			}
			for name, to := range overrides {
				if !safeOverride(to) || strings.ContainsAny(to, "$:") {
					found[pnpmWorkspaceSetting] = true
				}
				overridden[name] = slices.DeleteFunc(overridden[name], func(specifier string) bool { return specifier == to })
			}
			if key == "packages" {
				out.WorkspacePackages = true
				var patterns []string
				if value.Decode(&patterns) != nil {
					found[pnpmWorkspaceSetting] = true
				}
				matched, ok := pnpmPatternMembers(root, project.Dir, patterns)
				if !ok {
					found[pnpmWorkspaceSetting] = true
				}
				members = append(members, matched...)
			}
		}
	}
	// The lockfile was written for these members and these overrides: pnpm installs a member it
	// does not list, drops one the patterns no longer match, and applies a changed override.
	slices.Sort(members)
	if !slices.Equal(slices.Compact(members), slices.Sorted(maps.Keys(locked))) {
		found[pnpmManifestDrift] = true
	}
	if lockedOverrides, err := pnpm.LockOverrides(lock); err != nil || !maps.Equal(lockedOverrides, overrides) {
		found[pnpmManifestDrift] = true
	}
	for _, specifiers := range overridden {
		if len(specifiers) > 0 {
			found[pnpmManifestDrift] = true
		}
	}
	// pnpm takes the nearest pnpm-workspace.yaml above a folder as its workspace, and reads a
	// hook file there. Only the names are looked for, also above the audited folder.
	if abs, err := filepath.Abs(filepath.Join(target, filepath.FromSlash(project.Dir))); err != nil {
		found[pnpmOuterWorkspace] = true
	} else {
		for dir := filepath.Dir(abs); ; dir = filepath.Dir(dir) {
			for _, name := range append([]string{"pnpm-workspace.yaml"}, pnpmHookFiles...) {
				if _, err := os.Lstat(filepath.Join(dir, name)); !errors.Is(err, os.ErrNotExist) {
					found[pnpmOuterWorkspace] = true
				}
			}
			if dir == filepath.Dir(dir) {
				break
			}
		}
	}
	if !pnpm.PlainLock(lock) {
		found[pnpmLockfileForm] = true
	}
	settled, missing := pnpm.LockPeers(lock)
	if !settled {
		found[pnpmUnsettledPeer] = true
	}
	out.MissingPeers = missing
	for _, kind := range pnpmUnprovenKinds {
		if found[kind] {
			out.Unproven = append(out.Unproven, kind)
		}
	}
	return out
}

// pnpmPatternMembers lists the member folders that the packages patterns of a workspace file
// match, without the root. Only two forms of pattern are read, a folder and every folder
// directly inside one ("packages/*"); ok is false for any other.
func pnpmPatternMembers(root *os.Root, dir string, patterns []string) (members []string, ok bool) {
	isMember := func(member string) bool {
		info, err := root.Lstat(path.Join(dir, member, "package.json"))
		return err == nil && info.Mode().IsRegular()
	}
	for _, pattern := range patterns {
		pattern = strings.TrimSuffix(strings.TrimPrefix(pattern, "./"), "/")
		parent, star := strings.CutSuffix(pattern, "/*")
		if pattern == "." {
			continue
		}
		if parent == "" || strings.ContainsAny(parent, "*?[]{}!\\") || !filepath.IsLocal(parent) || path.Clean(parent) != parent {
			return nil, false
		}
		if !star {
			if isMember(parent) {
				members = append(members, parent)
			}
			continue
		}
		folder, err := root.Open(path.Join(dir, parent))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, false
		}
		entries, err := folder.ReadDir(-1)
		folder.Close()
		if err != nil {
			return nil, false
		}
		for _, entry := range entries {
			if member := path.Join(parent, entry.Name()); entry.IsDir() && entry.Name() != "node_modules" && isMember(member) {
				members = append(members, member)
			}
		}
	}
	return members, true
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
