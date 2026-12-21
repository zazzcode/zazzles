package sbom

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// The opt-in regeneration reads only the listed files at the pinned revisions.
// An existing local checkout suffices. No worktree change, checkout or network.
func TestSBOMGallery(t *testing.T) {
	root := os.Getenv("ZAZZLES_SAMPLE_SOURCES")
	for _, tc := range []struct {
		name, rev  string
		components int
		inputs     []Input
	}{
		{"juice-shop", "bbcf269708853b5b0456566e66f812e9104117cc", 1879, []Input{{Project: ".", Ecosystem: "npm", Source: "package-lock.json", Members: []string{"."}, Scope: "prod"}, {Project: "frontend", Ecosystem: "npm", Source: "frontend/package-lock.json", Members: []string{"."}, Scope: "prod"}}},
		{"vuln-nextjs", "335a717c9ac43b47595a4c78fdb44c80b9ee2fba", 528, []Input{{Project: ".", Ecosystem: "pnpm", Source: "pnpm-lock.yaml", Members: []string{".", "targets/react2shell"}, Scope: "prod"}}},
		{"vuln-symfony", "086f81f941501bd1170b249e01107ba99beb2962", 131, []Input{{Project: ".", Ecosystem: "php", Source: "composer.lock", Members: []string{"."}, Scope: "prod"}}},
		{"ThreatByte", "ede28f27e7e5061866a67b19b6088df4dd11c569", 5, []Input{{Project: ".", Ecosystem: "python", Source: "requirements.txt", Members: []string{"."}, Scope: "prod"}}},
		{"capital", "70c0bfd93d83b266f8e85fb7b21509718b657ac0", 1482, []Input{{Project: ".", Ecosystem: "python", Source: "requirements.txt", Members: []string{"."}, Scope: "prod"}, {Project: "frontend", Ecosystem: "yarn", Source: "frontend/yarn.lock", Members: []string{"."}, Scope: "prod"}}},
		{"DVWA", "a1978a2fed195acd093010af6395f86a281537ca", 6, []Input{{Project: "vulnerabilities/api", Ecosystem: "php", Source: "vulnerabilities/api/composer.lock", Members: []string{"."}, Scope: "prod"}}},
		{"Damn-Vulnerable-GraphQL-Application", "a961308c02d1fb462b192681c336b0739e432da7", 46, []Input{{Project: ".", Ecosystem: "python", Source: "requirements.txt", Members: []string{"."}, Scope: "prod"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join("../../../docs/samples/dependency-audit", tc.name)
			dst := filepath.Join(dir, Filename)
			if root != "" {
				for i := range tc.inputs {
					in := &tc.inputs[i]
					data, err := pinnedFile(root, tc.name, tc.rev, in.Source)
					if err != nil {
						t.Fatal(err)
					}
					if in.Ecosystem == "yarn" {
						if in.Declarations, err = galleryYarnDeclarations(root, tc.name, tc.rev, path.Join(in.Project, "package.json")); err != nil {
							t.Fatal(err)
						}
					}
					if tc.name == "ThreatByte" {
						data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
					}
					if tc.name != "Damn-Vulnerable-GraphQL-Application" {
						findings, err := os.ReadFile(filepath.Join(dir, "findings.json"))
						if err != nil || !bytes.Contains(findings, []byte(fmt.Sprintf("%x", sha256.Sum256(data)))) {
							t.Fatal("input differs from the published evidence", in.Source)
						}
					}
					in.Data = data
				}
				var out bytes.Buffer
				if err := Write(&out, tc.name, tc.rev, "all", tc.inputs); err != nil {
					t.Fatal(err)
				}
				if os.Getenv("ZAZZLES_UPDATE_SBOMS") == "1" {
					if err := os.MkdirAll(dir, 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(dst, out.Bytes(), 0644); err != nil {
						t.Fatal(err)
					}
				}
				if saved, err := os.ReadFile(dst); err != nil || !bytes.Equal(saved, out.Bytes()) {
					t.Fatal("rebuild this inventory from its pinned inputs")
				}
			}
			data, err := os.ReadFile(dst)
			if err != nil {
				t.Fatal(err)
			}
			var d document
			if err := json.Unmarshal(data, &d); err != nil || d.Metadata.Component.Name != tc.name || d.Metadata.Component.Version != tc.rev || d.Format != "CycloneDX" || d.Spec != "1.7" || len(d.Components) != tc.components {
				t.Fatal("invalid sample", err)
			}
			seen := map[string]bool{}
			for _, c := range d.Components {
				if c.Ref == "" || seen[c.Ref] || c.Name == "" || c.Version == "" {
					t.Fatalf("missing version or invalid component identity %q", c.Ref)
				}
				seen[c.Ref] = true
			}
			t.Log(tc.name, len(d.Components))
		})
	}
}

func pinnedFile(root, name, rev, file string) ([]byte, error) {
	cmd := exec.Command("git", "-C", filepath.Join(root, name), "show", rev+":"+file)
	cmd.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1")
	return cmd.Output()
}

// galleryYarnDeclarations builds a single-member Yarn project's declarations from its pinned
// package.json as a run on the public registry saves them: ranges the copy graph admits are kept
// and the root resolutions are read with the same rule.
func galleryYarnDeclarations(root, name, rev, manifest string) ([]byte, error) {
	data, err := pinnedFile(root, name, rev, manifest)
	if err != nil {
		return nil, err
	}
	keep := func(rng string) bool { return rng != "" && pnpm.CopySelector(rng) == rng }
	member, err := yarnlock.ReadMember(".", data, keep)
	if err != nil {
		return nil, err
	}
	d := yarnlock.Declarations{Members: []yarnlock.Member{member}, RegistryPublic: true}
	d.Resolutions, d.ResolutionsIncomplete, _ = yarnlock.ReadResolutions(data, keep)
	return d.Encode()
}
