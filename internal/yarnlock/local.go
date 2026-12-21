package yarnlock

import (
	"net/url"
	"path"
	"strings"
	"unicode"
)

// Local, git and URL entries (Audit 23). A local package is followed only from what yarn.lock
// records: no file of its directory is opened, so its path is checked lexically.

// localReference splits a "file:", "portal:" or "link:" reference into its protocol and path.
func localReference(reference string) (protocol, raw string, ok bool) {
	protocol, raw, ok = strings.Cut(reference, ":")
	if !ok || protocol != "file" && protocol != "portal" && protocol != "link" {
		return "", "", false
	}
	return protocol, raw, true
}

// localPath cleans a local path that stays in the directory that declares it: relative, with no
// ".." segment, backslash, colon, control character or leading "~", not that directory itself,
// and not an archive, which is not source in the project (Audit 23 D-3, D-4).
func localPath(raw string) (string, bool) {
	if raw == "" || strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "~") || strings.ContainsAny(raw, `\:`) ||
		strings.IndexFunc(raw, unicode.IsControl) >= 0 || archive(raw) {
		return "", false
	}
	for segment := range strings.SplitSeq(raw, "/") {
		if segment == ".." {
			return "", false
		}
	}
	if clean := path.Clean(raw); clean != "." {
		return clean, true
	}
	return "", false
}

func archive(p string) bool {
	lower := strings.ToLower(p)
	return strings.HasSuffix(lower, ".tgz") || strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tar")
}

// gitReference reports a git source: a git protocol, a hosted shorthand, an http(s) URL of a
// ".git" repository or one that names a commit.
func gitReference(reference string) bool {
	for _, prefix := range []string{"git:", "git+", "git@", "ssh:", "github:", "gitlab:", "bitbucket:"} {
		if strings.HasPrefix(reference, prefix) {
			return true
		}
	}
	if !urlReference(reference) {
		return false
	}
	u, err := url.Parse(reference)
	return err == nil && (strings.HasSuffix(u.Path, ".git") || strings.Contains(u.Fragment, "commit="))
}

func urlReference(reference string) bool {
	return strings.HasPrefix(reference, "https://") || strings.HasPrefix(reference, "http://")
}

// setLocal makes an entry a local package at a clean path, or an entry that is not read.
func (e *Entry) setLocal(protocol, raw string) {
	if clean, ok := localPath(raw); ok && ValidName(e.Name) {
		e.Kind, e.Protocol, e.Path = Local, protocol, clean
		return
	}
	e.Kind = Other
}

// berrySource classes a Berry reference that is no registry, workspace or patch entry.
func (e *Entry) berrySource(reference string) {
	if protocol, rest, ok := localReference(reference); ok {
		before, params, _ := strings.Cut(rest, "::")
		raw, _, _ := strings.Cut(before, "#")
		values, err := url.ParseQuery(params)
		if e.parent = values.Get("locator"); err != nil || e.parent == "" {
			e.Kind = Other
			return
		}
		e.setLocal(protocol, raw)
		return
	}
	switch {
	case gitReference(reference):
		e.Kind, e.Commit = Git, commit(reference)
	case urlReference(reference):
		e.Kind = URL
	default:
		e.Kind = Other
	}
}

// v1Source classes a v1 entry that is no registry copy, from its resolved URL and its
// specifiers. A local entry is followed only when every specifier names one protocol and path.
func (e *Entry) v1Source(resolved string, specs []string) {
	gitSpec := false
	for _, spec := range specs {
		_, r := SplitSpecifier(spec)
		gitSpec = gitSpec || gitReference(r)
	}
	switch {
	case gitReference(resolved) || gitSpec:
		e.Kind, e.Commit = Git, commit(resolved)
		return
	case urlReference(resolved):
		e.Kind = URL
		return
	}
	var protocol, clean string
	for _, spec := range specs {
		_, r := SplitSpecifier(spec)
		p, raw, ok := localReference(r)
		c, safe := localPath(raw)
		if !ok || !safe || protocol != "" && (p != protocol || c != clean) {
			e.Kind = Other
			return
		}
		protocol, clean = p, c
	}
	e.setLocal(protocol, clean)
}

// locate joins each Berry local package's path to its declarer's directory: a workspace
// member's, or that of the local package whose resolution is the locator. Any other declarer,
// or one that leaves the project, makes the entry one that is not read.
func (l *Lock) locate() {
	if l.Format != Berry {
		return
	}
	byResolution := map[string]int{}
	for i, e := range l.Entries {
		byResolution[e.Resolution] = i
	}
	const (
		pending = iota
		visiting
		done
	)
	state := make([]int, len(l.Entries))
	var dir func(i int) (string, bool)
	dir = func(i int) (string, bool) {
		e := &l.Entries[i]
		switch state[i] {
		case visiting:
			return "", false
		case done:
			return e.Path, e.Kind == Local
		}
		state[i] = visiting
		base, ok := "", false
		if _, ref := SplitSpecifier(e.parent); strings.HasPrefix(ref, "workspace:") {
			base = strings.TrimPrefix(ref, "workspace:")
			ok = base == "." || validMember(base)
		} else if j, found := byResolution[e.parent]; found && l.Entries[j].Kind == Local {
			base, ok = dir(j)
		}
		if ok {
			e.Path = path.Join(base, e.Path)
		} else {
			e.Kind, e.Protocol, e.Path = Other, "", ""
		}
		state[i] = done
		return e.Path, ok
	}
	for i, e := range l.Entries {
		if e.Kind == Local {
			dir(i)
		}
	}
}

// validMember reports a member directory that is a clean relative path inside the project.
func validMember(dir string) bool {
	clean, ok := localPath(dir)
	return ok && clean == dir
}
