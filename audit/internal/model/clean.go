package model

import (
	"math"
	"net/url"
	"path"
	"regexp"
	"strings"
	"unicode"
)

// A URL's path belongs to its remote host. Local file paths appearing in prose
// begin at a token boundary and need separate handling from structured links. A slash before a
// backtick separates two code spans, as in `a`/`b`.
var filePathToken = regexp.MustCompile(`(?i)(^|[[:space:]'"=([{>,;\x60])(?:/[^/[:space:]'"<>|\x60][^[:space:]'"<>|]*|[a-z]:[\\/][^[:space:]'"<>|]*|\\[^[:space:]'"<>|]+)`)

// HasFilePath reports whether text exposes a local absolute path.
func HasFilePath(text string) bool {
	return filePathToken.MatchString(text)
}

// SafeRelative reports whether a slash path is relative, clean and inside the folder it starts from. A
// backslash or a colon would lead out of it on Windows.
func SafeRelative(p string) bool {
	return p != "" && !path.IsAbs(p) && path.Clean(p) == p && p != ".." && !strings.HasPrefix(p, "../") &&
		!strings.ContainsAny(p, "\\:\x00")
}

// CleanText strips nonprinting runes and bounds the length of a display label.
func CleanText(s string) string {
	return cleanText(s, 200)
}

// CleanTextUnbounded strips nonprinting runes and local paths like CleanText without bounding
// the length; the caller applies its own bound.
func CleanTextUnbounded(s string) string {
	return cleanText(s, math.MaxInt)
}

// CleanDescription normalizes public advisory text and bounds it to 1,000 characters.
func CleanDescription(s string) string {
	return cleanText(strings.Join(strings.Fields(s), " "), 1000)
}

func cleanText(s string, limit int) string {
	var clean strings.Builder
	for _, r := range s {
		if !unicode.IsPrint(r) || unicode.In(r, unicode.Cf, unicode.Cs, unicode.Zl, unicode.Zp,
			unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector) {
			continue
		}
		clean.WriteRune(r)
	}
	s = filePathToken.ReplaceAllString(clean.String(), "${1}[local path]")
	n := 0
	for i := range s {
		if n == limit {
			return s[:i]
		}
		n++
	}
	return s
}

// AdvisoryURL allows only absolute HTTP and HTTPS links without user info.
func AdvisoryURL(s string) string {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return ""
	}
	if query, err := url.QueryUnescape(u.RawQuery); err != nil || HasFilePath(query) {
		return ""
	}
	return s
}

// RepositoryURL validates and normalizes a package's repository link taken from registry
// metadata: an https URL with a host, no user information, query or fragment, at most 200
// bytes, printable ASCII only; a git+ prefix, a trailing slash and a .git suffix are removed.
// It returns "" for anything else.
func RepositoryURL(raw string) string {
	value := strings.TrimPrefix(strings.TrimSpace(raw), "git+")
	if value == "" || len(value) > 200 || strings.ContainsAny(value, "`<>\"'\\|#?") {
		return ""
	}
	for _, r := range value {
		if r < 0x21 || r > 0x7e {
			return ""
		}
	}
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" ||
		u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
		return ""
	}
	value = strings.TrimSuffix(strings.TrimRight(value, "/"), ".git")
	if u, err := url.Parse(value); err != nil || u.Hostname() == "" || len(value) <= len("https://") {
		return ""
	}
	return value
}
