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
	"strings"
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
		{"vuln-nextjs", "aeae20a12b7fd100f96c43a4cdd86e374bec613c", 528, []Input{{Project: ".", Ecosystem: "pnpm", Source: "pnpm-lock.yaml", Members: []string{".", "targets/react2shell"}, Scope: "prod"}}},
		{"vuln-symfony", "086f81f941501bd1170b249e01107ba99beb2962", 131, []Input{{Project: ".", Ecosystem: "php", Source: "composer.lock", Members: []string{"."}, Scope: "prod"}}},
		{"ThreatByte", "ede28f27e7e5061866a67b19b6088df4dd11c569", 5, []Input{{Project: ".", Ecosystem: "python", Source: "requirements.txt", Members: []string{"."}, Scope: "prod"}}},
		{"capital", "70c0bfd93d83b266f8e85fb7b21509718b657ac0", 1482, []Input{{Project: ".", Ecosystem: "python", Source: "requirements.txt", Members: []string{"."}, Scope: "prod"}, {Project: "frontend", Ecosystem: "yarn", Source: "frontend/yarn.lock", Members: []string{"."}, Scope: "prod"}}},
		{"Damn-Vulnerable-GraphQL-Application", "a961308c02d1fb462b192681c336b0739e432da7", 46, []Input{{Project: ".", Ecosystem: "python", Source: "requirements.txt", Members: []string{"."}, Scope: "prod", NotListed: 1}}},
		{"vuln-yarn-berry", "f2d6f1cc6a3f1d8390fe981b1b7548f79848bc0f", 15, []Input{{Project: ".", Ecosystem: "yarn", Source: "yarn.lock", Members: yarnSampleMembers, Scope: "prod"}}},
		{"vuln-yarn-classic", "8430e794839efe2c513f3afd4e3910d8989a9d53", 14, []Input{{Project: ".", Ecosystem: "yarn", Source: "yarn.lock", Members: yarnSampleMembers, Scope: "prod"}}},
		{"vulnapp-python", "700c477dd9ce5997a1e891dfc112487ae5027a57", 22, []Input{{Project: ".", Ecosystem: "python", Source: "requirements.txt", Members: []string{"."}, Scope: "prod"}, {Project: "portal", Ecosystem: "python", Source: "requirements.txt", Members: []string{"."}, Scope: "prod"}}},
		{"vuln-django-play-plus", "c0a1e6eaea08c5eea4dff543e91f60d3d80bcd73", 68, []Input{{Project: ".", Ecosystem: "python", Source: "requirements-common.txt", Members: []string{"."}, Scope: "prod", NotListed: 1}, {Project: ".", Ecosystem: "python", Source: "requirements-fixed.txt", Members: []string{"."}, Scope: "prod", NotListed: 1}, {Project: ".", Ecosystem: "python", Source: "requirements.txt", Members: []string{"."}, Scope: "prod", NotListed: 1}, {Project: "sca", Ecosystem: "python", Source: "requirements.txt", Members: []string{"."}, Scope: "prod"}}},
		{"DVWA", "a1978a2fed195acd093010af6395f86a281537ca", 6, []Input{{Project: "vulnerabilities/api", Ecosystem: "php", Source: "vulnerabilities/api/composer.lock", Members: []string{"."}, Scope: "prod"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join("../../../docs/samples/dependency-audit", tc.name)
			dst := filepath.Join(dir, Filename)
			if root != "" {
				for i := range tc.inputs {
					in := &tc.inputs[i]
					read, source := pinnedFile, in.Source
					if in.Ecosystem == "python" { // A requirements file is named from its project.
						read, source = pinnedPins, path.Join(in.Project, source)
					}
					data, err := read(root, tc.name, tc.rev, source)
					if err != nil {
						t.Fatal(err)
					}
					if in.Ecosystem == "yarn" {
						if in.Declarations, err = galleryYarnDeclarations(root, tc.name, tc.rev, in.Project, in.Members); err != nil {
							t.Fatal(err)
						}
					}
					findings, err := os.ReadFile(filepath.Join(dir, "findings.json"))
					if err != nil || !bytes.Contains(findings, []byte(fmt.Sprintf("%x", sha256.Sum256(data)))) {
						t.Fatal("input differs from the published evidence", in.Source)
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

// pinnedPins reads a requirements file as a run saves it: the lines with an exact version, also those of the files
// that it includes, without comments.
func pinnedPins(root, name, rev, file string) (out []byte, err error) {
	data, err := pinnedFile(root, name, rev, file)
	if err != nil {
		return nil, err
	}
	for line := range strings.Lines(string(data)) {
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		if other, ok := strings.CutPrefix(line, "-r "); ok {
			more, err := pinnedPins(root, name, rev, path.Join(path.Dir(file), other))
			if err != nil {
				return nil, err
			}
			out = append(out, more...)
		} else if strings.Contains(line, "==") {
			out = append(out, line+"\n"...)
		}
	}
	return out, nil
}

// yarnSampleMembers are the workspace members of both Yarn samples, as their runs list them.
var yarnSampleMembers = []string{".", "packages/api", "packages/shared", "packages/web"}

// galleryYarnDeclarations builds a Yarn project's declarations from the pinned package.json of
// every member, as a run on the public registry saves them: ranges the copy graph admits are
// kept and the root's resolutions are read with the same rule.
func galleryYarnDeclarations(root, name, rev, project string, members []string) ([]byte, error) {
	keep := func(rng string) bool { return rng != "" && pnpm.CopySelector(rng) == rng }
	d := yarnlock.Declarations{RegistryPublic: true}
	for _, dir := range members {
		data, err := pinnedFile(root, name, rev, path.Join(project, dir, "package.json"))
		if err != nil {
			return nil, err
		}
		member, err := yarnlock.ReadMember(dir, data, keep)
		if err != nil {
			return nil, err
		}
		d.Members = append(d.Members, member)
		if dir == "." {
			d.Resolutions, d.ResolutionsIncomplete, _ = yarnlock.ReadResolutions(data, keep)
		}
	}
	return d.Encode()
}
