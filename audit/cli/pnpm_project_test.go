package cli

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const plainPNPMLock = "lockfileVersion: '9.0'\nsettings:\n  autoInstallPeers: true\n  excludeLinksFromLockfile: false\n" +
	"importers:\n  .:\n    dependencies:\n      zz-a:\n        specifier: 1.0.0\n        version: 1.0.0\n" +
	"packages:\n  zz-a@1.0.0:\n    resolution: {integrity: sha512-zz}\nsnapshots:\n  zz-a@1.0.0: {}\n"

// The capture names every kind of pnpm configuration that the command check does not cover, and
// nothing for a plain project. It saves kinds and peer names, never a setting's value.
func TestPNPMProjectCapture(t *testing.T) {
	for _, tc := range []struct {
		name     string
		files    map[string]string
		lock     string
		unproven []string
		peers    map[string][]string
	}{
		{name: "plain", files: map[string]string{"pnpm-workspace.yaml": "packages:\n  - 'packages/*'\noverrides:\n  zz-b: 1.0.0\nallowBuilds:\n  zz-c: true\n",
			".npmrc": "# a comment\n; another\n\n"}},
		{name: "no settings file"},
		{name: "peers", files: map[string]string{"package.json": `{"peerDependencies":{"zz-b":"^1","zz-a":"^1"}}`,
			"packages/one/package.json": `{"peerDependencies":{"@zz-scope/c":"^1"}}`},
			peers: map[string][]string{".": {"zz-a", "zz-b"}, "packages/one": {"@zz-scope/c"}}},
		{name: "catalog mode", files: map[string]string{"pnpm-workspace.yaml": "catalogMode: strict\n"}, unproven: []string{pnpmWorkspaceSetting}},
		{name: "catalog", files: map[string]string{"pnpm-workspace.yaml": "catalog:\n  zz-a: 1.0.0\n"}, unproven: []string{pnpmWorkspaceSetting}},
		{name: "settings file that is not a mapping", files: map[string]string{"pnpm-workspace.yaml": "- a\n"}, unproven: []string{pnpmWorkspaceSetting}},
		{name: "npmrc setting", files: map[string]string{".npmrc": "save-prefix=~\n"}, unproven: []string{pnpmNpmrcSetting}},
		{name: "npmrc of a member", files: map[string]string{"packages/one/.npmrc": "registry=https://example.invalid/\n"}, unproven: []string{pnpmNpmrcSetting}},
		{name: "hook file", files: map[string]string{".pnpmfile.cjs": "module.exports = {}\n"}, unproven: []string{pnpmHookFile}},
		{name: "module hook file", files: map[string]string{".pnpmfile.mjs": "export const hooks = {}\n"}, unproven: []string{pnpmHookFile}},
		{name: "pnpm field", files: map[string]string{"package.json": `{"pnpm":{"overrides":{"zz-a":"1.0.1"}}}`}, unproven: []string{pnpmManifestField}},
		{name: "overrides field", files: map[string]string{"package.json": `{"overrides":{"zz-a":"1.0.1"}}`}, unproven: []string{pnpmManifestField}},
		{name: "resolutions field", files: map[string]string{"package.json": `{"resolutions":{"zz-a":"1.0.1"}}`}, unproven: []string{pnpmManifestField}},
		{name: "member's pnpm field is not read by pnpm", files: map[string]string{"packages/one/package.json": `{"pnpm":{}}`}},
		{name: "manifest that is not JSON", files: map[string]string{"packages/one/package.json": `{`}, unproven: []string{pnpmManifestUnread}},
		{name: "hook checksum in the lockfile", lock: "pnpmfileChecksum: sha256-zz\n" + plainPNPMLock, unproven: []string{pnpmLockfileForm}},
		{name: "patches in the lockfile", lock: "patchedDependencies:\n  zz-a@1.0.0:\n    hash: zz\n    path: patches/zz-a.patch\n" + plainPNPMLock,
			unproven: []string{pnpmLockfileForm}},
		{name: "another lockfile setting", lock: "lockfileVersion: '9.0'\nsettings:\n  autoInstallPeers: false\n  excludeLinksFromLockfile: false\nimporters:\n  .: {}\n",
			unproven: []string{pnpmLockfileForm}},
		{name: "several", files: map[string]string{".pnpmfile.cjs": "", ".npmrc": "a=b\n", "pnpm-workspace.yaml": "nodeLinker: hoisted\n"},
			unproven: []string{pnpmHookFile, pnpmNpmrcSetting, pnpmWorkspaceSetting}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			files := map[string]string{"package.json": "{}", "packages/one/package.json": "{}"}
			maps.Copy(files, tc.files)
			for name, data := range files {
				put(t, filepath.Join(dir, filepath.FromSlash(name)), []byte(data))
			}
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			lock := tc.lock
			if lock == "" {
				lock = plainPNPMLock
			}
			got := readPNPMProject(root, model.Project{Dir: ".", Ecosystem: model.EcosystemPNPM, Workspaces: []string{".", "packages/one"}}, []byte(lock))
			if !slices.Equal(got.Unproven, tc.unproven) || !maps.EqualFunc(got.Peers, tc.peers, slices.Equal[[]string]) {
				t.Fatalf("unproven %v peers %v, want %v %v", got.Unproven, got.Peers, tc.unproven, tc.peers)
			}
			// What was captured is read back, and no build reads an invented kind.
			data, err := json.Marshal(copyDeclarations{PNPMProject: got})
			if err != nil {
				t.Fatal(err)
			}
			if saved, ok := loadCopyDeclarations(data); !ok || saved.PNPMProject == nil {
				t.Fatalf("saved declarations are not read back: %s", data)
			}
		})
	}
	for _, data := range []string{
		`{"public_registry":true,"pnpm_project":{"unproven":["zz_new_kind"]}}`,
		`{"public_registry":true,"pnpm_project":{"unproven":["npmrc_setting","hook_file"]}}`,
		`{"public_registry":true,"pnpm_project":{"peers":{"../up":["zz-a"]}}}`,
		`{"public_registry":true,"pnpm_project":{"peers":{".":["Not A Name"]}}}`,
	} {
		if _, ok := loadCopyDeclarations([]byte(data)); ok {
			t.Errorf("accepted %s", data)
		}
	}
	// Declarations an earlier build saved hold no pnpm record.
	if saved, ok := loadCopyDeclarations([]byte(`{"public_registry":true}`)); !ok || saved.PNPMProject != nil {
		t.Error("declarations without a pnpm record are not read as such")
	}
}

// The digest gets a pnpm project's facts only from declarations that hold the pnpm record, so
// a bundle an earlier build saved gets no pnpm command.
func TestPNPMFactsFromSavedDeclarations(t *testing.T) {
	facts := func(declarations string, ecosystem string) any {
		b := bundle{Raw: map[string][]byte{"raw/projects/1/declarations.json": []byte(declarations)}}
		b.Manifest.Projects = []projectRun{{CopyDeclarations: &model.Input{Path: "raw/projects/1/declarations.json"}}}
		if got := b.pnpmFacts(0, model.Project{Dir: ".", Ecosystem: ecosystem}); got != nil {
			return *got
		}
		return nil
	}
	if got := facts(`{"public_registry":true,"pnpm_overrides_checked":true}`, model.EcosystemPNPM); got != nil {
		t.Errorf("an earlier build's declarations gave %+v", got)
	}
	if got := facts(`{"public_registry":true,"pnpm_project":{}}`, "npm"); got != nil {
		t.Errorf("an npm project gave %+v", got)
	}
	saved := `{"public_registry":true,"pnpm_overrides_checked":true,"overrides":{"zz-b":"1.0.0"},"uncaptured_overrides":["zz-c"],` +
		`"pnpm_project":{"peers":{".":["zz-a"],"packages/one":["zz-d"]},"unproven":["hook_file"]}}`
	got, ok := facts(saved, model.EcosystemPNPM).(depdigest.PNPMFacts)
	if !ok || !slices.Equal(got.Unproven, []string{"hook_file"}) || !slices.Equal(got.Overridden, []string{"zz-b", "zz-c"}) || got.OverridesUnknown ||
		!slices.Equal(got.Peers[""], []string{"zz-a"}) || !slices.Equal(got.Peers["packages/one"], []string{"zz-d"}) {
		t.Errorf("facts %+v", got)
	}
	// Overrides that were not read, or not completely, are unknown.
	for _, declarations := range []string{`{"public_registry":true,"pnpm_project":{}}`,
		`{"public_registry":true,"pnpm_overrides_checked":true,"reasons":["overrides_incompletely_captured"],"pnpm_project":{}}`} {
		if got, ok := facts(declarations, model.EcosystemPNPM).(depdigest.PNPMFacts); !ok || !got.OverridesUnknown {
			t.Errorf("%s: overrides are not unknown: %+v", declarations, got)
		}
	}
}
