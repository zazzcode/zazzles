package cli

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// maxManifestBytes bounds one package manifest read for protection forms.
const maxManifestBytes = 1 << 20

// nextManifestDeclared reports whether the root manifest or any package.json
// the scan read declares the next package in its dependency maps. It re-reads
// manifests already in the input inventory, because the scanner's own Next.js
// project rule is not available after analysis.
func nextManifestDeclared(root string, files []analysis.Evidence) bool {
	manifests := []string{"package.json"}
	for _, f := range files {
		if filepath.Base(f.Span.File) == "package.json" {
			manifests = append(manifests, f.Span.File)
		}
	}
	for _, name := range manifests {
		path := filepath.Join(root, filepath.FromSlash(name))
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxManifestBytes {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var manifest map[string]json.RawMessage
		if json.Unmarshal(data, &manifest) != nil {
			continue
		}
		for _, key := range []string{"dependencies", "devDependencies", "peerDependencies", "optionalDependencies"} {
			var deps map[string]json.RawMessage
			if json.Unmarshal(manifest[key], &deps) == nil {
				if _, ok := deps["next"]; ok {
					return true
				}
			}
		}
	}
	return false
}
