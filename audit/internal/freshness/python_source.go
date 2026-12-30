package freshness

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// This file reads what a release without a wheel needs. Its source archive can hold requires.txt, a text file
// that was written when the publisher built the release. Only that file is read, in memory. No code of the
// archive runs, and nothing of it is written to disk.

// Rule: what one source archive can cost. A larger one is not read, and its needs stay unknown.
const (
	sourceBytes    = 1 << 20   // of the archive
	sourceUnpacked = 32 << 20  // of all its files
	sourceEntries  = 5_000     // files and folders
	sourceList     = 256 << 10 // of the list of needs
)

// sourceReasons say why the archive of a release without a wheel does not give its needs.
var sourceReasons = []string{model.PinSourceUnclear, model.PinSourceUnread, model.PinSourceLimit, model.PinSourceUnproven,
	model.PinTime, "metadata_limit", "metadata_missing", "metadata_unavailable"}

// sourceNeeds reads the requirements from the source archive of a release. A release without one that Audit
// can unpack has neither needs nor a reason.
func (c *CandidateClient) sourceNeeds(ctx context.Context, files []pypiFile, name, version string) (*[]string, string) {
	for _, kind := range []string{".tar.gz", ".zip"} {
		i := slices.IndexFunc(files, func(f pypiFile) bool {
			return strings.HasSuffix(f.Filename, kind) && f.Yanked != nil && !*f.Yanked
		})
		if i < 0 {
			continue
		}
		file := files[i]
		switch {
		case !sha256Digest.MatchString(file.Digests["sha256"]) || !onFileServer(file.URL, kind):
			return nil, model.PinSourceUnproven
		case file.Size > sourceBytes:
			return nil, model.PinSourceLimit
		}
		needs, reason := c.statedNeeds(ctx, name, version, releaseFile{digest: file.Digests["sha256"], reasons: []string{model.PinSourceUnclear, model.PinSourceUnread, model.PinSourceLimit},
			fetch: func(bounded context.Context) ([]byte, string) { return c.sourceArchive(bounded, file.URL) },
			read: func(bounded context.Context, body []byte) (*[]string, string) {
				return archivedNeeds(bounded, body, kind == ".zip", name)
			}})
		if reason == model.PinDigest {
			reason = model.PinSourceUnproven
		}
		return needs, reason
	}
	return nil, ""
}

// sourceArchive downloads one archive within its size and what is left of the run's bytes for documents.
func (c *CandidateClient) sourceArchive(ctx context.Context, address string) ([]byte, string) {
	if c.offline {
		return nil, offlineMiss
	}
	left := c.limits.metadata
	body, reason := c.get(ctx, address, "application/octet-stream", sourceBytes, &c.limits.metadata, "artifact")
	switch {
	case reason == "artifact_limit" && left <= sourceBytes:
		return nil, "metadata_limit" // The archive itself can be small enough.
	case reason == "artifact_limit":
		return nil, model.PinSourceLimit
	case reason == "artifact_unavailable":
		return nil, "metadata_unavailable"
	}
	return body, reason
}

// archivedNeeds reads the list of needs of the package. Its own list is in the one folder <name>.egg-info of
// the archive, beside its code: in the first folder, or one below it such as src. With a second such folder, for
// example of a test, or a list of another package, nobody knows which one counts. Without a list nothing is
// known: a release that needs nothing can lack it too, and so can one whose tool does not write it. At most one
// list is unpacked.
func archivedNeeds(ctx context.Context, archive []byte, zipped bool, name string) (*[]string, string) {
	var list []byte
	found, other, folders := false, false, map[string]bool{}
	visit := func(entry archiveEntry) string {
		if ctx.Err() != nil {
			return model.PinTime
		}
		folder, file := path.Split(entry.location)
		if entry.dir {
			folder, file = entry.location, ""
		}
		folder = strings.TrimSuffix(folder, "/")
		egg, inEgg := strings.CutSuffix(path.Base(folder), ".egg-info")
		if !inEgg {
			return ""
		}
		own := model.PythonPackage(egg) == name
		if own {
			folders[folder] = true
		}
		if file != "requires.txt" {
			return ""
		}
		if !own || found || strings.Count(folder, "/") > 2 {
			other = true
			return ""
		}
		found = true
		if entry.size > sourceList {
			return "artifact_limit"
		}
		content, err := entry.open()
		if err != nil {
			return "artifact_layout"
		}
		if list, err = io.ReadAll(io.LimitReader(content, sourceList)); err != nil {
			return "artifact_layout"
		}
		return ""
	}
	var reason string
	if zipped {
		reason = walkZip(archive, sourceEntries, visit)
	} else {
		_, reason = unpackGzip(archive, sourceUnpacked, func(input io.Reader) string { return walkTar(input, sourceEntries, visit) })
	}
	switch {
	case reason == "artifact_limit":
		return nil, model.PinSourceLimit
	case reason == model.PinTime:
		return nil, reason
	case reason != "":
		return nil, model.PinSourceUnread
	case !found || other || len(folders) != 1:
		return nil, model.PinSourceUnclear
	}
	return sourceRequirements(list)
}

// walkZip gives visit each entry of a zip file. Its content is unpacked only when visit opens it.
func walkZip(archive []byte, maxEntries int, visit func(archiveEntry) string) string {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return "artifact_layout"
	}
	if len(reader.File) > maxEntries {
		return "artifact_limit"
	}
	paths := newArchivePaths()
	for _, file := range reader.File {
		dir := file.Mode().IsDir()
		location, ok := paths.add(file.Name, dir)
		if !ok || !dir && !file.Mode().IsRegular() {
			return "artifact_layout"
		}
		if reason := visit(archiveEntry{location, dir, int64(min(file.UncompressedSize64, sourceUnpacked)),
			func() (io.Reader, error) { return file.Open() }}); reason != "" {
			return reason
		}
	}
	return ""
}

var sourceExtra = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

// sourceRequirements reads requires.txt. Its lines are requirements, and a section [extra:condition] says when
// those below it count. Each becomes the text that Requires-Dist has for it in a wheel. One line that cannot be
// read leaves all of it unknown.
func sourceRequirements(list []byte) (*[]string, string) {
	needs, extra, condition := []string{}, "", ""
	for line := range strings.SplitSeq(string(list), "\n") {
		line, _, _ = strings.Cut(line, " #")
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		if line[0] == '[' {
			section, closed := strings.CutSuffix(line[1:], "]")
			var conditional bool
			extra, condition, conditional = strings.Cut(section, ":")
			condition = strings.TrimSpace(condition)
			if !closed || extra == "" && !conditional || extra != "" && !sourceExtra.MatchString(extra) || conditional && !model.WholePythonMarker(condition) {
				return nil, model.PinSourceUnread
			}
			continue
		}
		text, own, _ := strings.Cut(line, ";")
		var marker []string
		for _, part := range []string{condition, strings.TrimSpace(own)} {
			if part == "" {
				continue
			}
			if !model.WholePythonMarker(part) {
				return nil, model.PinSourceUnread
			}
			marker = append(marker, part)
		}
		if len(marker) > 0 && (len(marker) > 1 || extra != "") {
			for i, part := range marker {
				marker[i] = "(" + part + ")"
			}
		}
		if extra != "" {
			marker = append(marker, `extra == "`+extra+`"`)
		}
		if text = strings.TrimSpace(text); len(marker) > 0 {
			text += "; " + strings.Join(marker, " and ")
		}
		if _, ok := model.ParsePythonRequirement(text); !ok {
			return nil, model.PinSourceUnread
		}
		needs = append(needs, text)
	}
	slices.Sort(needs)
	return new(slices.Compact(needs)), ""
}
