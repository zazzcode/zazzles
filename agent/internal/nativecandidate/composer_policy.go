package nativecandidate

import (
	"encoding/json"
	"errors"
	"os"
	"path"
	"slices"
)

var (
	errFlexEquivalence = errors.New("flex_equivalence_unknown")
	errComposerPlugin  = errors.New("composer_plugin_unqualified")
)

// Validate the captured inputs rather than inferring the plugin boundary
// from the candidate selector. Installed Flex and static root dependencies
// both matter to a named Composer update.
func checkComposerQualification(bundle string, req Request) error {
	root, err := os.OpenRoot(bundle)
	if err != nil {
		return err
	}
	defer root.Close()
	raw, err := readAt(root, "raw/run.json", 4<<20)
	var manifest struct {
		Projects []struct {
			Project  struct{ Dir, Ecosystem string }
			Manifest Receipt `json:"composer_manifest"`
			Lock     Receipt `json:"lock_evidence"`
		} `json:"projects"`
	}
	if err != nil || json.Unmarshal(raw, &manifest) != nil {
		return errors.New("invalid captured Composer manifest")
	}
	for _, entry := range manifest.Projects {
		if entry.Project.Dir != req.Project || entry.Project.Ecosystem != req.Ecosystem {
			continue
		}
		if !slices.ContainsFunc(req.Inputs, func(in Input) bool {
			return in.Path == path.Join(req.Project, "composer.json") && in.SHA256 == entry.Manifest.SHA256
		}) || !slices.ContainsFunc(req.Inputs, func(in Input) bool {
			return in.Path == path.Join(req.Project, "composer.lock") && in.SHA256 == entry.Lock.SHA256
		}) {
			return errors.New("Composer policy inputs differ from the captured scope")
		}
		rootManifest, err := readReceipt(root, entry.Manifest, maxFileBytes)
		if err != nil {
			return err
		}
		lockfile, err := readReceipt(root, entry.Lock, maxFileBytes)
		if err != nil {
			return err
		}
		return composerPluginPolicy(rootManifest, lockfile)
	}
	return errors.New("no captured Composer project matches the request")
}

func composerPluginPolicy(manifest, lock []byte) error {
	var root struct {
		Require    map[string]string `json:"require"`
		RequireDev map[string]string `json:"require-dev"`
	}
	type pkg struct{ Name, Type string }
	var resolved struct {
		Packages    []pkg `json:"packages"`
		Development []pkg `json:"packages-dev"`
	}
	if json.Unmarshal(manifest, &root) != nil || json.Unmarshal(lock, &resolved) != nil {
		return errors.New("invalid captured Composer policy bytes")
	}
	dependency := "symfony/flex"
	_, prod := root.Require[dependency]
	_, dev := root.RequireDev[dependency]
	packages := slices.Concat(resolved.Packages, resolved.Development)
	if prod || dev || slices.ContainsFunc(packages, func(p pkg) bool { return p.Name == dependency }) {
		return errFlexEquivalence
	}
	if slices.ContainsFunc(packages, func(p pkg) bool { return p.Type == "composer-plugin" }) {
		return errComposerPlugin
	}
	return nil
}
