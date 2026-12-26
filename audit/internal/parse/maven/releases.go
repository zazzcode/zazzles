package maven

import (
	"context"
	"encoding/xml"
	"strings"
	"time"
)

// Releases returns the versions of a package (groupId:artifactId) that a registry lists, in the
// order of its list. A package that the registry does not hold has none. The error is an
// *Unreadable.
func Releases(ctx context.Context, registry Registry, name string) ([]string, error) {
	path := metadataPath(name)
	if path == "" {
		return nil, nil // No registry can hold such a name.
	}
	data, err := newSource(registry, Options{}).document(ctx, path)
	if err != nil || data == nil {
		return nil, err
	}
	// The root is named, so that another document is an error and not a package without versions.
	var list struct {
		XMLName  xml.Name `xml:"metadata"`
		Versions []string `xml:"versioning>versions>version"`
	}
	if err := decode(data, &list); err != nil {
		return nil, &Unreadable{Path: path, Err: err}
	}
	var versions []string
	for _, version := range list.Versions {
		if version = strings.TrimSpace(version); version != "" {
			versions = append(versions, version)
		}
	}
	return versions, nil
}

// ReleaseList is the path of the document that Releases reads. Its Modified time is at or after the time at
// which each of its versions was published. It is "" when the name cannot name a document.
func ReleaseList(name string) string { return metadataPath(name) }

// ReleaseFolder is the path of the page that lists the files of one version of a package. Its Modified
// time is at or after the time at which the version was published, mostly by less than an hour. It is "" when the
// texts cannot name a folder.
func ReleaseFolder(name, version string) string {
	document := ReleaseDocument(name, version)
	return document[:strings.LastIndex(document, "/")+1]
}

// ReleaseDocument is the path of the POM of one version of a package. Its Modified time is that of the
// upload. Rule: it is no publish time, because many publishers upload a release days before they
// publish it. It is "" when the texts cannot name a document.
func ReleaseDocument(name, version string) string {
	group, artifact, _ := strings.Cut(name, ":")
	return coordinates{group, artifact, version}.document()
}

// Dated is a registry that knows when a document was last modified. known is false when it does
// not hold the document or gives no time for it. As for a Registry, all else is an error.
type Dated interface {
	Modified(ctx context.Context, path string) (at time.Time, known bool, err error)
}

// Modified implements Dated with the Last-Modified header of the document. It reads the document
// when it was not read before, so a later resolution has it.
func (h *HTTPRegistry) Modified(ctx context.Context, path string) (time.Time, bool, error) {
	if _, _, err := h.Document(ctx, path); err != nil {
		return time.Time{}, false, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	at := h.modified[path]
	return at, !at.IsZero(), nil
}

// SavedTimes answers from times that were read before. A nil time is a saved "not known". As
// JSON, it is an object from path to time.
type SavedTimes map[string]*time.Time

// Modified implements Dated. A path that was never saved is an error and not "not known".
func (s SavedTimes) Modified(_ context.Context, path string) (time.Time, bool, error) {
	at, saved := s[path]
	switch {
	case !saved:
		return time.Time{}, false, errNotSaved
	case at == nil:
		return time.Time{}, false, nil
	}
	return *at, true, nil
}
