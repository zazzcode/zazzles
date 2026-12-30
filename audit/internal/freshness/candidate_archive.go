package freshness

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	artifactCompressedLimit = 16 << 20
	artifactUnpackedLimit   = 128 << 20
)

// CandidateArchive records a verified archive inspection, including incomplete outcomes.
type CandidateArchive struct {
	Integrity     string                 `json:"integrity,omitempty"`
	ReleaseSHA256 string                 `json:"release_sha256,omitempty"`
	Fetched       time.Time              `json:"fetched,omitzero"`
	Packages      []CandidateBundleEntry `json:"packages"`
	Complete      bool                   `json:"complete"`
	RootVerified  bool                   `json:"root_verified"`
	Reason        string                 `json:"reason,omitempty"`
}

// CandidateBundleEntry identifies a bundled package by its archive-relative installation path.
// Terminal means the archived manifest proves its supported runtime route fields are empty.
type CandidateBundleEntry struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Terminal bool   `json:"terminal"`
}

// Inspect reads a verified archive for a package version proven public by the caller.
// The package metadata must already have been looked up by Package in this step.
func (c *CandidateClient) Inspect(ctx context.Context, name, version string, eligible bool) CandidateArchive {
	if !eligible || !model.IsNPMPackageName(name) || !model.IsVersion(version) {
		return CandidateArchive{Reason: "artifact_ineligible"}
	}
	release, ok := c.used.Packages[name].Releases[version]
	if !ok || !canonicalCandidateTarball(name, version, release.Tarball) || release.Integrity == "" ||
		release.Integrity != canonicalIntegrity(release.Integrity) {
		return CandidateArchive{Reason: "bundle_unverified"}
	}
	key := name + "@" + version
	if archive, ok := c.used.Artifacts[key]; ok {
		return archive
	}
	archive := c.archiveEvidence(ctx, name, version, release)
	c.used.Artifacts[key] = archive
	return archive
}

func (c *CandidateClient) archiveEvidence(ctx context.Context, name, version string, release CandidateRelease) CandidateArchive {
	archive := CandidateArchive{Integrity: release.Integrity, ReleaseSHA256: candidateReleaseDigest(release)}
	if c.limits.archives == 0 {
		archive.Reason = "artifact_limit"
		return archive
	}
	c.limits.archives--
	if c.offline {
		archive.Reason = "bundle_unverified"
		return archive
	}
	if c.limits.unpacked == 0 {
		archive.Reason = "artifact_limit"
		return archive
	}
	data, reason := c.get(ctx, release.Tarball, "application/octet-stream", artifactCompressedLimit, &c.limits.compressed, "artifact")
	if reason != "" {
		archive.Reason = reason
		return archive
	}
	if !verifyCandidateIntegrity(release.Integrity, data) {
		archive.Reason = "artifact_integrity"
		return archive
	}
	archive.Packages, archive.RootVerified, archive.Reason = c.inspectArchive(data, name, version, release)
	archive.Complete = archive.Reason == ""
	archive.Fetched = c.now
	return archive
}

func canonicalIntegrity(raw string) string {
	if len(raw) > 2048 {
		return ""
	}
	tokens := []string{}
	strength := 0
	for _, token := range strings.Fields(raw) {
		algo, digest, ok := strings.Cut(token, "-")
		if !ok {
			continue
		}
		size := digestSize(algo)
		if size == 0 || size < strength {
			continue
		}
		data, err := base64.StdEncoding.Strict().DecodeString(digest)
		if err != nil || len(data) != size {
			continue
		}
		if size > strength {
			strength = size
			tokens = tokens[:0]
		}
		tokens = append(tokens, algo+"-"+base64.StdEncoding.EncodeToString(data))
	}
	slices.Sort(tokens)
	return strings.Join(slices.Compact(tokens), " ")
}

func digestSize(algo string) int {
	switch algo {
	case "sha512":
		return sha512.Size
	case "sha384":
		return sha512.Size384
	case "sha256":
		return sha256.Size
	default:
		return 0
	}
}

func verifyCandidateIntegrity(integrity string, data []byte) bool {
	if integrity == "" || canonicalIntegrity(integrity) != integrity {
		return false
	}
	algo, _, _ := strings.Cut(integrity, "-")
	var digest []byte
	switch algo {
	case "sha512":
		sum := sha512.Sum512(data)
		digest = sum[:]
	case "sha384":
		sum := sha512.Sum384(data)
		digest = sum[:]
	case "sha256":
		sum := sha256.Sum256(data)
		digest = sum[:]
	default:
		return false
	}
	return slices.Contains(strings.Fields(integrity), algo+"-"+base64.StdEncoding.EncodeToString(digest))
}

func (c *CandidateClient) inspectArchive(data []byte, name, version string, release CandidateRelease) ([]CandidateBundleEntry, bool, string) {
	var entries []CandidateBundleEntry
	var root *CandidateRelease
	used, reason := unpackGzip(data, min(artifactUnpackedLimit, c.limits.unpacked), func(input io.Reader) (reason string) {
		entries, root, reason = readBundleEntries(input, name, version, c.limits.entries, c.limits.manifest)
		return reason
	})
	c.limits.unpacked -= used
	if reason != "" {
		return nil, false, reason
	}
	return entries, matchesArchiveRoot(root, release), ""
}

// unpackGzip gives read the content of a gzip file with one member, at most limit bytes of it, and says how many
// bytes were unpacked. After what read takes, only padding may follow.
func unpackGzip(data []byte, limit int64, read func(io.Reader) string) (used int64, reason string) {
	compressed := bytes.NewReader(data)
	gz, err := gzip.NewReader(compressed)
	if err != nil {
		return 0, "artifact_layout"
	}
	defer gz.Close()
	gz.Multistream(false)
	input := &io.LimitedReader{R: gz, N: limit}
	reason = read(input)
	if reason == "" && (!validArchivePadding(input) || compressed.Len() != 0) {
		reason = "artifact_layout"
	}
	if input.N == 0 {
		reason = "artifact_limit"
	}
	return limit - input.N, reason
}

// archiveEntry is a file or a folder of an archive.
type archiveEntry struct {
	location string
	dir      bool
	size     int64
	open     func() (io.Reader, error)
}

// walkTar gives visit each entry of a tar file until it returns a reason. An archive with a link, a device, a
// path that leaves it or two entries of one path is refused.
func walkTar(input io.Reader, maxEntries int, visit func(archiveEntry) string) string {
	reader, paths := tar.NewReader(input), newArchivePaths()
	for entries := 0; ; entries++ {
		header, err := reader.Next()
		if err == io.EOF {
			return ""
		}
		if err != nil {
			return "artifact_layout"
		}
		if entries >= maxEntries {
			return "artifact_limit"
		}
		dir := header.Typeflag == tar.TypeDir
		location, ok := paths.add(header.Name, dir)
		if !ok || !dir && header.Typeflag != tar.TypeReg {
			return "artifact_layout"
		}
		if reason := visit(archiveEntry{location, dir, header.Size, func() (io.Reader, error) { return reader, nil }}); reason != "" {
			return reason
		}
	}
}

// archivePathLimit is the length of the longest path in an archive that Audit reads.
const archivePathLimit = 1024

// archivePaths are the paths of the entries read so far, and the folders that they need.
type archivePaths struct{ paths, folders map[string]bool }

func newArchivePaths() archivePaths { return archivePaths{map[string]bool{}, map[string]bool{}} }

// add gives the path of an entry without the slash of a folder. It refuses one that leaves the archive, that
// another entry has, or that is too long. The last comes first, because each folder of a path costs work.
func (a archivePaths) add(name string, dir bool) (location string, ok bool) {
	location = strings.TrimSuffix(name, "/")
	return location, len(location) <= archivePathLimit && (dir || location == name) && fs.ValidPath(location) && !strings.ContainsAny(location, "\\\x00") &&
		recordArchivePath(a.paths, a.folders, location, dir)
}

func readBundleEntries(input io.Reader, name, version string, maxEntries int, maxManifest int64) ([]CandidateBundleEntry, *CandidateRelease, string) {
	packagePaths := map[string]bool{"package": true}
	manifests := make(map[string]bundleManifest)
	reason := walkTar(input, maxEntries, func(entry archiveEntry) string {
		if !archiveRelative(entry.location) {
			return "artifact_layout"
		}
		packagePath, suffix, ok := archivePackagePath(entry.location)
		if !ok || suffix == "" && !entry.dir {
			return "artifact_layout"
		}
		if packagePath != "" {
			for parent := packagePath; parent != "package"; parent = bundleParent(parent) {
				packagePaths[parent] = true
			}
		}
		if suffix != "package.json" {
			return ""
		}
		if entry.dir {
			return "artifact_layout"
		}
		if entry.size > maxManifest {
			return "artifact_limit"
		}
		content, _ := entry.open() // An entry of a tar file is open.
		manifest, ok := readBundleManifest(io.LimitReader(content, maxManifest))
		if !ok {
			return "artifact_layout"
		}
		manifest.Path = packagePath
		manifests[packagePath] = manifest
		return ""
	})
	if reason != "" {
		return nil, nil, reason
	}
	root := manifests["package"]
	if root.Name != name || root.Version != version || len(packagePaths) != len(manifests) {
		return nil, nil, "artifact_layout"
	}
	entries := []CandidateBundleEntry{}
	for location := range packagePaths {
		manifest, found := manifests[location]
		if !found {
			return nil, nil, "artifact_layout"
		}
		if location != "package" {
			entries = append(entries, manifest.CandidateBundleEntry)
		}
	}
	slices.SortFunc(entries, func(a, b CandidateBundleEntry) int { return cmp.Compare(a.Path, b.Path) })
	return entries, root.selectors, ""
}

func archiveRelative(location string) bool {
	if len(location) > archivePathLimit || location != path.Clean(location) || strings.ContainsAny(location, "\\:\x00") ||
		(location != "package" && !strings.HasPrefix(location, "package/")) {
		return false
	}
	for part := range strings.SplitSeq(location, "/") {
		if model.CleanText(part) != part {
			return false
		}
	}
	return true
}

func recordArchivePath(paths, requiredDirs map[string]bool, location string, dir bool) bool {
	if priorDir, exists := paths[location]; exists && (!dir || !priorDir) ||
		!dir && requiredDirs[location] {
		return false
	}
	paths[location] = dir
	for parent := path.Dir(location); parent != "."; parent = path.Dir(parent) {
		if priorDir, exists := paths[parent]; exists && !priorDir {
			return false
		}
		if requiredDirs[parent] {
			break // Those above it are recorded, and no file can take their place.
		}
		requiredDirs[parent] = true
	}
	return true
}

// archivePackagePath recognizes package/node_modules/(scope/)name for each
// level of a bundled package. Non-installation uses of node_modules are ambiguous.
func archivePackagePath(location string) (packagePath, suffix string, valid bool) {
	parts := strings.Split(location, "/")
	end := 1
	for end < len(parts) && parts[end] == "node_modules" {
		if end+1 == len(parts) {
			return "", "", true
		}
		if end+2 == len(parts) && strings.HasPrefix(parts[end+1], "@") {
			return "", "", model.IsNPMPackageName(parts[end+1] + "/example")
		}
		start := end + 1
		end = start + 1
		if strings.HasPrefix(parts[start], "@") {
			end++
		}
		if !model.IsNPMPackageName(strings.Join(parts[start:end], "/")) {
			return "", "", false
		}
	}
	if slices.Contains(parts[end:], "node_modules") {
		return "", "", false
	}
	return strings.Join(parts[:end], "/"), strings.Join(parts[end:], "/"), true
}

func bundleParent(location string) string {
	dir := path.Dir(location)
	if strings.HasPrefix(path.Base(dir), "@") {
		dir = path.Dir(dir)
	}
	return path.Dir(dir)
}

type bundleManifest struct {
	CandidateBundleEntry
	selectors *CandidateRelease
}

func readBundleManifest(input io.Reader) (bundleManifest, bool) {
	decoder := json.NewDecoder(input)
	var out bundleManifest
	if start, err := decoder.Token(); err != nil || start != json.Delim('{') {
		return out, false
	}
	seenName, seenVersion := false, false
	fields := map[string]json.RawMessage{}
	ambiguous := false
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return out, false
		}
		switch key {
		case "name":
			if seenName || decoder.Decode(&out.Name) != nil {
				return out, false
			}
			seenName = true
		case "version":
			if seenVersion || decoder.Decode(&out.Version) != nil {
				return out, false
			}
			seenVersion = true
		case "dependencies", "optionalDependencies", "peerDependencies", "bundleDependencies", "bundledDependencies", "overrides":
			var raw json.RawMessage
			if decoder.Decode(&raw) != nil {
				return out, false
			}
			_, duplicate := fields[key.(string)]
			ambiguous = ambiguous || duplicate
			fields[key.(string)] = raw
		default:
			if decoder.Decode(new(json.RawMessage)) != nil {
				return out, false
			}
		}
	}
	if end, err := decoder.Token(); err != nil || end != json.Delim('}') || decoder.Decode(new(any)) != io.EOF {
		return out, false
	}
	if !ambiguous {
		out.selectors = archiveManifestSelectors(fields)
		if s := out.selectors; s != nil {
			out.Terminal = len(s.Dependencies) == 0 && len(s.OptionalDependencies) == 0 &&
				len(s.PeerDependencies) == 0 && len(s.Bundled) == 0 && len(s.Overrides) == 0
		}
	}
	return out, seenName && seenVersion && model.IsNPMPackageName(out.Name) && model.IsVersion(out.Version)
}

func archiveManifestSelectors(fields map[string]json.RawMessage) *CandidateRelease {
	read := func(field string) map[string]string {
		if raw, present := fields[field]; present {
			return candidateSelectors(raw)
		}
		return map[string]string{}
	}
	s := &CandidateRelease{
		Dependencies: read("dependencies"), OptionalDependencies: read("optionalDependencies"),
		PeerDependencies: read("peerDependencies"), Overrides: read("overrides"),
	}
	if s.Dependencies == nil || s.OptionalDependencies == nil || s.PeerDependencies == nil || s.Overrides == nil {
		return nil
	}
	if fields["bundleDependencies"] == nil && fields["bundledDependencies"] == nil {
		s.Bundled = []string{}
	} else if s.Bundled = candidateBundled(fields, s.Dependencies, s.OptionalDependencies); s.Bundled == nil {
		return nil
	}
	return s
}

func matchesArchiveRoot(root *CandidateRelease, release CandidateRelease) bool {
	if root == nil {
		return false
	}
	for _, match := range []struct {
		field              string
		archived, declared map[string]string
	}{
		{"dependencies", root.Dependencies, release.Dependencies},
		{"optional_dependencies", root.OptionalDependencies, release.OptionalDependencies},
		{"peer_dependencies", root.PeerDependencies, release.PeerDependencies},
		{"overrides", root.Overrides, release.Overrides},
	} {
		if match.declared == nil && !release.Omitted(match.field) || !maps.Equal(match.archived, match.declared) {
			return false
		}
	}
	return (release.Bundled != nil || release.Omitted("bundled")) && slices.Equal(root.Bundled, release.Bundled)
}

func candidateReleaseDigest(release CandidateRelease) string {
	data, _ := json.Marshal(release)
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func validArchivePadding(input io.Reader) bool {
	var buffer [4096]byte
	for {
		n, err := input.Read(buffer[:])
		for _, value := range buffer[:n] {
			if value != 0 {
				return false
			}
		}
		if err != nil {
			return errors.Is(err, io.EOF)
		}
	}
}

func validCandidateArchive(name, version string, release CandidateRelease, archive CandidateArchive) bool {
	integrity := release.Integrity
	if !model.IsNPMPackageName(name) || !model.IsVersion(version) ||
		archive.Integrity == "" || archive.Integrity != integrity || canonicalIntegrity(integrity) != integrity ||
		archive.ReleaseSHA256 != candidateReleaseDigest(release) {
		return false
	}
	if !archive.Complete {
		return !archive.RootVerified && archive.Packages == nil && slices.Contains([]string{
			"bundle_unverified", "artifact_expired", "artifact_unavailable", "artifact_integrity", "artifact_layout", "artifact_limit",
		}, archive.Reason)
	}
	if archive.Reason != "" || archive.Packages == nil || archive.Fetched.IsZero() {
		return false
	}
	seen := map[string]bool{"package": true}
	for i, entry := range archive.Packages {
		location, suffix, ok := archivePackagePath(entry.Path)
		if !archiveRelative(entry.Path) || !ok || location != entry.Path || location == "package" || suffix != "" ||
			!model.IsNPMPackageName(entry.Name) || !model.IsVersion(entry.Version) ||
			i > 0 && archive.Packages[i-1].Path >= entry.Path {
			return false
		}
		if !seen[bundleParent(location)] {
			return false
		}
		seen[location] = true
	}
	return true
}
