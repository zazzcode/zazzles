package platform

import (
	"crypto/sha256"
	"encoding/hex"
	json "encoding/json/v2"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	ociIndex       = "application/vnd.oci.image.index.v1+json"
	dockerIndex    = "application/vnd.docker.distribution.manifest.list.v2+json"
	ociManifest    = "application/vnd.oci.image.manifest.v1+json"
	dockerManifest = "application/vnd.docker.distribution.manifest.v2+json"
	ociConfig      = "application/vnd.oci.image.config.v1+json"
	dockerConfig   = "application/vnd.docker.container.image.v1+json"
)

type OCIPlatform struct {
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
	Variant      string `json:"variant"`
}

func (p OCIPlatform) matches(target string) bool {
	parts := strings.Split(target, "/")
	return len(parts) >= 2 && (p.OS == "" || p.OS == parts[0]) &&
		(p.Architecture == "" || p.Architecture == parts[1]) &&
		(p.Variant == "" || len(parts) == 3 && p.Variant == parts[2])
}

func (p OCIPlatform) exact(target string) bool {
	return p.OS != "" && p.Architecture != "" && p.matches(target) &&
		(len(strings.Split(target, "/")) == 2 || p.Variant != "")
}

type imageDescriptor struct {
	MediaType string      `json:"mediaType"`
	Digest    string      `json:"digest"`
	Size      int64       `json:"size"`
	Platform  OCIPlatform `json:"platform"`
}

type ImageSubject struct {
	Repository     string
	ManifestDigest string
	Platform       string
}

func (s ImageSubject) Valid() bool {
	repository, tag, digest, reason := normalizeImage(s.Repository)
	return reason == "" && tag == "" && digest == "" && repository == s.Repository &&
		imageDigest.MatchString(s.ManifestDigest) && len(s.Platform) <= 64 && imagePlatform.MatchString(s.Platform)
}

func OCIHash(data []byte) string {
	digest := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(digest[:])
}

// verifyImageSubject compares repository metadata against a concrete manifest.
// An index descriptor can establish its child's media type and platform.
func verifyImageSubject(s ImageSubject, image model.PlatformImage, report trivyReport, manifest, index []byte) (model.ImageOSAssociation, string) {
	a := model.ImageOSAssociation{ImageID: image.ID, Checks: []string{"caller_supplied", "report_sha256"}}
	if image.Repository != s.Repository || image.Platform != "" && !ociPlatformFromString(image.Platform).matches(s.Platform) {
		return a, "declaration_subject_mismatch"
	}
	if report.Metadata.ImageID == s.ManifestDigest {
		return a, "manifest_is_image_config"
	}
	ambiguousIndex := false
	if len(index) != 0 {
		matched, ambiguous := verifyImageIndex(index, s, len(manifest))
		if !matched {
			return a, "index_child_mismatch"
		}
		a.IndexDigest = OCIHash(index)
		if a.IndexDigest == report.Metadata.ImageID || a.IndexDigest == s.ManifestDigest {
			return a, "index_digest_conflict"
		}
		a.Checks = append(a.Checks, "index_child_descriptor")
		ambiguousIndex = ambiguous
	}
	if len(manifest) != 0 {
		config := verifyImageManifest(manifest, s.ManifestDigest)
		if config == "" || report.Metadata.ImageID != "" && report.Metadata.ImageID != config {
			return a, "manifest_config_mismatch"
		}
		a.Checks = append(a.Checks, "manifest_sha256")
		if report.Metadata.ImageID != "" {
			a.Checks = append(a.Checks, "manifest_config_digest")
		}
	} else if a.IndexDigest == "" {
		return a, "missing_concrete_manifest_proof"
	}
	if image.Digest != "" {
		if image.Digest != s.ManifestDigest && image.Digest != a.IndexDigest {
			return a, "declaration_digest_mismatch"
		}
		a.Checks = append(a.Checks, "declaration_digest")
	}
	if image.Platform != "" {
		a.Checks = append(a.Checks, "declaration_platform")
	}
	if !report.Metadata.ImageConfig.matches(s.Platform) {
		return a, "report_platform_mismatch"
	}
	if report.Metadata.ImageConfig.exact(s.Platform) {
		a.Checks = append(a.Checks, "report_platform")
	} else if a.IndexDigest == "" {
		return a, "missing_report_platform_proof"
	} else if report.Metadata.ImageConfig != (OCIPlatform{}) {
		a.Checks = append(a.Checks, "report_platform_partial")
	}
	digestMatch, concreteMatch, reason := checkReportRepository(s, a.IndexDigest, report)
	if reason != "" {
		return a, reason
	}
	if digestMatch {
		a.Checks = append(a.Checks, "report_repository_digest")
	}
	if ambiguousIndex && !concreteMatch {
		return a, "ambiguous_index_platform"
	}
	return a, ""
}

func ociPlatformFromString(p string) OCIPlatform {
	os, arch, _ := strings.Cut(p, "/")
	arch, variant, _ := strings.Cut(arch, "/")
	return OCIPlatform{OS: os, Architecture: arch, Variant: variant}
}

func checkReportRepository(s ImageSubject, index string, report trivyReport) (digestMatch, concreteMatch bool, reason string) {
	for _, value := range report.Metadata.RepoDigests {
		repository, _, digest, err := normalizeImage(value)
		if repository != s.Repository {
			// An invalid digest may have made normalizeImage discard the name.
			name, _, _ := strings.Cut(value, "@")
			if repo, _, _, _ := normalizeImage(name); repo != s.Repository {
				continue
			}
		}
		if err != "" || digest == "" || digest != s.ManifestDigest && digest != index {
			return false, false, "report_repository_digest_mismatch"
		}
		digestMatch = true
		concreteMatch = concreteMatch || digest == s.ManifestDigest
	}
	var named bool
	for _, ref := range []string{report.ArtifactName, report.Metadata.Reference} {
		repository, digest, recognized := reportImageReference(ref)
		if !recognized {
			continue
		}
		if repository != s.Repository || digest != "" && digest != s.ManifestDigest && digest != index {
			return false, false, "report_artifact_mismatch"
		}
		named = true
		concreteMatch = concreteMatch || digest == s.ManifestDigest
	}
	if !digestMatch && !named && len(report.Metadata.RepoDigests) != 0 {
		return false, false, "report_repository_digest_mismatch"
	}
	return digestMatch, concreteMatch, ""
}

// reportImageReference separates image names from archive labels and local IDs.
func reportImageReference(value string) (repository, digest string, recognized bool) {
	if !strings.Contains(value, "@") && (strings.HasSuffix(value, ".tar") || strings.HasSuffix(value, ".gz") || strings.HasSuffix(value, ".gzip") ||
		strings.HasSuffix(value, ".tgz") || strings.HasSuffix(value, ".oci")) {
		return "", "", false
	}
	repository, _, digest, reason := normalizeImage(value)
	if reason == "" {
		return repository, digest, true
	}
	if name, _, ok := strings.Cut(value, "@"); ok {
		if _, _, _, reason := normalizeImage(name); reason == "" {
			return "", "", true // The input presented a recognizable name with an invalid digest.
		}
	}
	return "", "", false
}

func verifyImageIndex(data []byte, s ImageSubject, manifestSize int) (matched, ambiguous bool) {
	var index struct {
		SchemaVersion int               `json:"schemaVersion"`
		MediaType     string            `json:"mediaType"`
		Manifests     []imageDescriptor `json:"manifests"`
	}
	if json.Unmarshal(data, &index) != nil || index.SchemaVersion != 2 ||
		index.MediaType != "" && index.MediaType != ociIndex && index.MediaType != dockerIndex {
		return false, false
	}
	for _, descriptor := range index.Manifests {
		if !descriptor.Platform.exact(s.Platform) || descriptor.MediaType != ociManifest && descriptor.MediaType != dockerManifest {
			continue
		}
		if descriptor.Digest != s.ManifestDigest {
			ambiguous = true
			continue
		}
		if descriptor.Size <= 0 || manifestSize > 0 && descriptor.Size != int64(manifestSize) {
			return false, false
		}
		matched = true
	}
	return matched, ambiguous
}

func verifyImageManifest(data []byte, digest string) string {
	var manifest struct {
		SchemaVersion int               `json:"schemaVersion"`
		MediaType     string            `json:"mediaType"`
		Config        imageDescriptor   `json:"config"`
		Layers        []imageDescriptor `json:"layers"`
	}
	if OCIHash(data) != digest || json.Unmarshal(data, &manifest) != nil || manifest.SchemaVersion != 2 ||
		manifest.MediaType != "" && manifest.MediaType != ociManifest && manifest.MediaType != dockerManifest ||
		manifest.Layers == nil || manifest.Config.Size <= 0 || !imageDigest.MatchString(manifest.Config.Digest) ||
		manifest.Config.MediaType != ociConfig && manifest.Config.MediaType != dockerConfig {
		return ""
	}
	return manifest.Config.Digest
}
