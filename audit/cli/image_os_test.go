package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const fixtureConfigDigest = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const fixtureRepository = "docker.io/library/debian"

func fixtureManifest() []byte {
	return []byte(`{"schemaVersion":2,"mediaType":"application/vnd.oci.image.manifest.v1+json","config":{"mediaType":"application/vnd.oci.image.config.v1+json","size":100,"digest":"` + fixtureConfigDigest + `"},"layers":[]}`)
}

func fixtureImageIndex(child, architecture string) []byte {
	return []byte(`{"schemaVersion":2,"mediaType":"application/vnd.oci.image.index.v1+json","manifests":[{"mediaType":"application/vnd.oci.image.manifest.v1+json","size":` + strconv.Itoa(len(fixtureManifest())) + `,"digest":"` + child + `","platform":{"os":"linux","architecture":"` + architecture + `"}}]}`)
}

func fixtureImageBinding(t *testing.T, directory, imageID string, report, manifest, index []byte) map[string]any {
	t.Helper()
	put(t, filepath.Join(directory, "report.json"), report)
	binding := map[string]any{
		"image_id": imageID, "repository": fixtureRepository, "manifest_digest": "sha256:" + digest(manifest),
		"platform": "linux/amd64", "report": "report.json", "report_sha256": digest(report),
		"scanner_version": "0.58.2", "scanned_at": "2026-12-05T12:00:00Z", "complete": true,
	}
	if manifest != nil {
		put(t, filepath.Join(directory, "manifest.json"), manifest)
		binding["manifest"] = "manifest.json"
	}
	if index != nil {
		put(t, filepath.Join(directory, "index.json"), index)
		binding["index"] = "index.json"
	}
	return binding
}

func writeImageBinding(t *testing.T, directory, name string, binding map[string]any) string {
	t.Helper()
	data, err := json.Marshal(binding)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(directory, name+".json")
	put(t, file, data)
	return file
}

func TestImageInventoryAssociation(t *testing.T) {
	fakeTools(t)
	manifest := fixtureManifest()
	child := "sha256:" + digest(manifest)
	other := "sha256:" + strings.Repeat("b", 64)
	index := fixtureImageIndex(child, "amd64")
	indexDigest := "sha256:" + digest(index)
	wrongPlatform := fixtureImageIndex(child, "arm64")
	wrongPlatformDigest := "sha256:" + digest(wrongPlatform)
	additionalChild := strings.SplitN(string(fixtureImageIndex(other, "amd64")), `"manifests":[`, 2)[1]
	ambiguous := []byte(strings.TrimSuffix(string(index), "]}") + "," + additionalChild)
	ambiguousDigest := "sha256:" + digest(ambiguous)
	var omitManifest = func(b map[string]any) { delete(b, "manifest") }
	for _, tc := range []struct {
		name, declared, repoDigest, reason string
		index                              []byte
		change                             func(map[string]any)
		changeReport                       func(string) string
	}{
		{name: "direct manifest", declared: child, repoDigest: child},
		{name: "index child", declared: indexDigest, repoDigest: indexDigest, index: index},
		{name: "index child without manifest", declared: indexDigest, repoDigest: indexDigest, index: index, change: omitManifest},
		{name: "missing index", declared: indexDigest, repoDigest: indexDigest, reason: "declaration_digest_mismatch"},
		{name: "index claimed as child", declared: indexDigest, repoDigest: indexDigest, reason: "missing_concrete_manifest_proof",
			change: func(b map[string]any) { b["manifest_digest"] = indexDigest; delete(b, "manifest") }},
		{name: "wrong index hash", declared: other, repoDigest: indexDigest, index: index, reason: "declaration_digest_mismatch"},
		{name: "index wrong child platform", declared: wrongPlatformDigest, repoDigest: wrongPlatformDigest, index: wrongPlatform, reason: "index_child_mismatch"},
		{name: "wrong child", declared: indexDigest, repoDigest: indexDigest, index: index, reason: "index_child_mismatch",
			change: func(b map[string]any) { b["manifest_digest"] = other }},
		{name: "ambiguous index", declared: ambiguousDigest, repoDigest: ambiguousDigest, index: ambiguous, reason: "ambiguous_index_platform"},
		{name: "ambiguous index with reported child", declared: ambiguousDigest, repoDigest: child, index: ambiguous, change: omitManifest},
		{name: "wrong declaration platform", declared: child, repoDigest: child, reason: "declaration_subject_mismatch",
			change: func(b map[string]any) { b["platform"] = "linux/arm64" }},
		{name: "wrong report platform", declared: child, repoDigest: child, reason: "report_platform_mismatch",
			changeReport: func(s string) string {
				return strings.Replace(s, `"architecture": "amd64"`, `"architecture": "arm64"`, 1)
			}},
		{name: "partial report platform", declared: child, repoDigest: child, reason: "missing_report_platform_proof",
			changeReport: func(s string) string { return strings.Replace(s, `"architecture": "amd64", `, "", 1) }},
		{name: "config digest", declared: fixtureConfigDigest, repoDigest: fixtureConfigDigest, reason: "manifest_is_image_config",
			change: func(b map[string]any) { b["manifest_digest"] = fixtureConfigDigest; delete(b, "manifest") }},
		{name: "wrong reported digest", declared: child, repoDigest: other, reason: "report_repository_digest_mismatch"},
		{name: "wrong metadata reference", declared: child, repoDigest: child, reason: "report_artifact_mismatch",
			changeReport: func(s string) string {
				return strings.Replace(s, `"Metadata": {`, `"Metadata": {"Reference":"debian@`+other+`",`, 1)
			}},
		{name: "local archive label", declared: child, repoDigest: child,
			changeReport: func(s string) string { return strings.ReplaceAll(s, "debian:12", "image.tar.gz") }},
		{name: "wrong report hash", declared: child, repoDigest: child, reason: "report_sha256_mismatch",
			change: func(b map[string]any) { b["report_sha256"] = strings.Repeat("0", 64) }},
		{name: "escaping report", declared: child, repoDigest: child, reason: "unreadable_trivy_report",
			change: func(b map[string]any) { b["report"] = "../report.json" }},
		{name: "tag only", reason: "report_not_supplied"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "target")
			ref := "debian:12"
			if tc.declared != "" {
				ref += "@" + tc.declared
			}
			put(t, filepath.Join(target, "Dockerfile"), []byte("FROM --platform=linux/amd64 "+ref+"\n"))
			image := inventoriedImages(t, target, 1)[0]
			out := filepath.Join(dir, "audit")
			args := []string{"run", "--target", target, "--out", out, "--no-input", "--offline"}
			if tc.repoDigest != "" {
				report := bytesForImageFixture(t, "trivy-debian-vulnerable.json", tc.repoDigest)
				if tc.changeReport != nil {
					report = []byte(tc.changeReport(string(report)))
				}
				binding := fixtureImageBinding(t, dir, image.ID, report, manifest, tc.index)
				if tc.change != nil {
					tc.change(binding)
				}
				args = append(args, "--image-report", writeImageBinding(t, dir, "binding", binding))
			}
			expect(t, 3, testEnv(), args...)
			r := findings(t, out).Platform.ImageOS
			if tc.reason == "" {
				s := singleImageSubject(t, out)
				if s.Status != model.ImageOSAssessed || s.ManifestDigest != child || s.Platform != "linux/amd64" ||
					s.Observed == nil || s.Observed.Release != "12.8" || len(s.Associations) != 1 || s.Associations[0].ImageID != image.ID {
					t.Fatalf("wrong image association: %+v", s)
				}
				return
			}
			want := model.ImageOSInvalid
			if tc.repoDigest == "" {
				want = model.ImageOSNoReport
			}
			if len(r.Subjects) != 0 || len(r.Declarations) != 1 || r.Declarations[0].Status != want || r.Declarations[0].Reason != tc.reason {
				t.Fatalf("coverage = %+v, want %s: %s", r.Declarations, want, tc.reason)
			}
		})
	}
}

func TestImageReportLocalFiles(t *testing.T) {
	fakeTools(t)
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	put(t, filepath.Join(target, "Dockerfile"), []byte("FROM debian:12\n"))
	image := inventoriedImages(t, target, 1)[0]
	manifest := fixtureManifest()
	report := bytesForImageFixture(t, "trivy-debian-vulnerable.json", "sha256:"+digest(manifest))
	input := filepath.Join(dir, "evidence")
	binding := fixtureImageBinding(t, input, image.ID, report, manifest, nil)
	for _, link := range []struct{ name, to, report string }{
		{"file-link", "report.json", "file-link"},
		{"directory-link", "../evidence", "directory-link/report.json"},
	} {
		t.Run(link.name, func(t *testing.T) {
			if err := os.Symlink(link.to, filepath.Join(input, link.name)); err != nil {
				t.Fatal(err)
			}
			binding["report"] = link.report
			out := filepath.Join(dir, link.name)
			expect(t, 3, testEnv(), "run", "--target", target, "--out", out, "--no-input", "--offline",
				"--image-report", writeImageBinding(t, input, "binding", binding))
			r := findings(t, out).Platform.ImageOS
			if len(r.Subjects) != 0 || len(r.Issues) != 1 || r.Issues[0].Reason != "unreadable_trivy_report" {
				t.Fatalf("symlinked image evidence was accepted: %+v", r)
			}
		})
	}
}

func bytesForImageFixture(t *testing.T, name, repoDigest string) []byte {
	t.Helper()
	data := get(t, filepath.Join("..", "testdata", "platform", name))
	return []byte(strings.ReplaceAll(string(data), "FIXTURE_REPO_DIGEST", repoDigest))
}
