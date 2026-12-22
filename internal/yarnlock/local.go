package yarnlock

import (
	"net/url"
	"path"
	"slices"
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

// localPath cleans a local path: relative, with no backslash, colon, control character or
// leading "~", not the declaring directory itself, and not an archive, which is not source in the
// project (Audit 23 D-3, D-4). Without parent, no ".." segment is allowed, so the path stays in
// the lockfile's folder, to which Yarn 1 writes it relative. With parent, ".." is kept for the
// join with the declarer's directory, which locate checks (Berry).
func localPath(raw string, parent bool) (string, bool) {
	if raw == "" || strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "~") || strings.ContainsAny(raw, `\:`) ||
		strings.IndexFunc(raw, unicode.IsControl) >= 0 || archive(raw) {
		return "", false
	}
	if !parent && slices.Contains(strings.Split(raw, "/"), "..") {
		return "", false
	}
	if clean := path.Clean(raw); clean != "." && clean != ".." {
		return clean, true
	}
	return "", false
}

// inside reports whether a joined, clean path stays in the project.
func inside(p string) bool {
	return p != "." && p != ".." && !strings.HasPrefix(p, "../") && !path.IsAbs(p)
}

func archive(p string) bool {
	lower := strings.ToLower(p)
	return strings.HasSuffix(lower, ".tgz") || strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tar")
}

// gitReference reports a git source: a git protocol, a hosted shorthand, an http(s) URL of a
// ".git" repository, one that names a commit, a repository page of a git host
// ("https://github.com/<owner>/<repo>"), or the codeload tarball Yarn 1 resolves a GitHub
// shorthand to.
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
	if err != nil {
		return false
	}
	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch {
	case strings.HasSuffix(u.Path, ".git"), strings.Contains(u.Fragment, "commit="):
		return true
	case u.Host == "github.com" || u.Host == "gitlab.com" || u.Host == "bitbucket.org":
		return len(segments) == 2
	}
	return codeloadCommit(u) != ""
}

// codeloadCommit is the commit of a GitHub codeload tarball, ".../<owner>/<repo>/tar.gz/<commit>".
func codeloadCommit(u *url.URL) string {
	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	if u.Host != "codeload.github.com" || len(segments) != 4 || segments[2] != "tar.gz" || !ValidCommit(segments[3]) {
		return ""
	}
	return segments[3]
}

// sourceCommit is the 40-hex commit a git or URL reference names: in its fragment, or as the
// last segment of a codeload tarball. A URL tarball's fragment may be its SHA-1 and not a commit;
// it is kept only to match a git row OSV-Scanner reports by it.
func sourceCommit(reference string) string {
	if c := commit(reference); c != "" {
		return c
	}
	if u, err := url.Parse(reference); err == nil {
		return codeloadCommit(u)
	}
	return ""
}

func urlReference(reference string) bool {
	return strings.HasPrefix(reference, "https://") || strings.HasPrefix(reference, "http://")
}

// setLocal makes an entry a local package at a clean path, or an entry that is not read. parent
// allows ".." for a Berry path, which locate joins and checks.
func (e *Entry) setLocal(protocol, raw string, parent bool) {
	if clean, ok := localPath(raw, parent); ok && ValidName(e.Name) {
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
		e.setLocal(protocol, raw, true)
		return
	}
	switch {
	case gitReference(reference):
		e.Kind, e.Commit = Git, sourceCommit(reference)
	case urlReference(reference):
		e.Kind, e.Commit = URL, sourceCommit(reference)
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
		e.Kind, e.Commit = Git, sourceCommit(resolved)
		return
	case urlReference(resolved):
		e.Kind, e.Commit = URL, sourceCommit(resolved)
		return
	}
	var protocol, clean string
	for _, spec := range specs {
		_, r := SplitSpecifier(spec)
		p, raw, ok := localReference(r)
		if !ok && strings.HasPrefix(r, "./") {
			// Yarn 1 reads a bare "./" range as a file: path.
			p, raw, ok = "file", r, true
		}
		c, safe := localPath(raw, false)
		if !ok || !safe || protocol != "" && (p != protocol || c != clean) {
			e.Kind = Other
			return
		}
		protocol, clean = p, c
	}
	e.setLocal(protocol, clean, false)
}

// locate joins each Berry local package's path to its declarer's directory: that of the
// workspace entry or the followed local package whose resolution is the locator. Any other
// declarer, or a join that leaves the project, makes the entry one that is not read (Audit 23
// D-3, owner decision of 2026-12-21 on "..").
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
		if j, found := byResolution[e.parent]; found && l.Entries[j].Kind == Workspace {
			base = l.Entries[j].Member
			ok = base == "." || validMember(base)
		} else if found && l.Entries[j].Kind == Local {
			base, ok = dir(j)
		}
		if joined := path.Join(base, e.Path); ok && inside(joined) {
			e.Path = joined
		} else {
			ok = false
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
	clean, ok := localPath(dir, false)
	return ok && clean == dir
}

// v1PathKey returns the range of the key Yarn 1 forms for a file: or link: range declared in the
// manifest at dir, a directory relative to the lockfile's folder. Yarn 1 rewrites such a range
// of every manifest it reads before it forms the key (normalize-manifest/resolve-relative.js):
// the path joined to the manifest's directory, relative to the lockfile's folder, "." for the
// folder itself, with a leading "./" when the range had one and the result does not climb, and
// backslashes written as slashes. ok is false for any other range and for an absolute path,
// whose key depends on where the project is.
func v1PathKey(dir, rng string) (string, bool) {
	protocol, raw, ok := v1Rewritten(rng)
	if !ok {
		return "", false
	}
	target := path.Join(dir, raw)
	if target != "." && (raw == "." || strings.HasPrefix(raw, "./")) && !strings.HasPrefix(target, "../") {
		target = "./" + target
	}
	return protocol + ":" + strings.ReplaceAll(target, `\`, "/"), true
}

// v1Rewritten splits a range Yarn 1 rewrites relative to the lockfile's folder: file: or link:
// with a path that is not absolute.
func v1Rewritten(rng string) (protocol, raw string, ok bool) {
	protocol, raw, ok = strings.Cut(rng, ":")
	if !ok || protocol != "file" && protocol != "link" || strings.HasPrefix(raw, "/") {
		return "", "", false
	}
	return protocol, raw, true
}

// v1PathRanges returns the ranges a manifest at dir may declare for which Yarn 1 forms the key
// range key: the shortest relative path, with or without a leading "./" and a trailing slash. A
// saved digest is matched against them, since the declared range itself is not saved; a path
// written another way, such as "./a/../b", is not matched.
func v1PathRanges(dir, key string) []string {
	protocol, raw, ok := v1Rewritten(key)
	if !ok {
		return nil
	}
	rel := relative(dir, path.Clean(raw))
	var out []string
	for _, candidate := range []string{rel, "./" + rel, rel + "/", "./" + rel + "/"} {
		if k, ok := v1PathKey(dir, protocol+":"+candidate); ok && k == key && !slices.Contains(out, protocol+":"+candidate) {
			out = append(out, protocol+":"+candidate)
		}
	}
	return out
}

// relative is the lexical path from dir to target, both clean and relative to one folder.
func relative(dir, target string) string {
	split := func(p string) []string {
		if p == "." {
			return nil
		}
		return strings.Split(p, "/")
	}
	from, to := split(dir), split(target)
	common := 0
	for common < len(from) && common < len(to) && from[common] == to[common] && to[common] != ".." {
		common++
	}
	parts := slices.Repeat([]string{".."}, len(from)-common)
	if rel := path.Join(append(parts, to[common:]...)...); rel != "" {
		return rel
	}
	return "."
}

// pathRange reports a v1 range that names a local path: file:, link: or a bare relative path.
func pathRange(rng string) bool {
	for _, prefix := range []string{"file:", "link:", "./", "../"} {
		if strings.HasPrefix(rng, prefix) {
			return true
		}
	}
	return false
}

// v1Dir is the directory of a v1 declarer: that of the member whose locator is from,
// "<name>@workspace:<dir>", or the lockfile's folder for any other declarer, whose ranges Yarn
// already wrote relative to it.
func v1Dir(from string) string {
	_, selector := SplitSpecifier(from)
	if dir, ok := strings.CutPrefix(selector, "workspace:"); ok && (dir == "." || validMember(dir)) {
		return dir
	}
	return "."
}

// localNamed returns the one entry of a name whose keys all name a local path, and false when
// there is none or more than one.
func (l Lock) localNamed(name string) (int, bool) {
	found := -1
	for i, e := range l.Entries {
		named, local := false, true
		for _, descriptor := range e.Descriptors {
			n, r := SplitSpecifier(descriptor)
			named, local = named || n == name, local && pathRange(r)
		}
		if named && local {
			if found >= 0 {
				return 0, false
			}
			found = i
		}
	}
	return found, found >= 0
}
