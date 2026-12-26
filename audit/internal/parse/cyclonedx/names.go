package cyclonedx

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxName bounds a name or a version that goes into the inventory.
const maxName = 200

// The characters of Maven's group and artifact IDs, and of a version that is not a range, a
// property or a path.
var (
	mavenID      = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	mavenVersion = regexp.MustCompile(`^[^\s\\/:"<>|?*\[\](),${}\pC]+$`)
)

// maven returns the package that a component names, or why it names none. The package URL decides:
// it is the one field that every tool writes in the same form.
func maven(c component) (name, version string, reason Reason) {
	if c.PURL == "" {
		return "", "", NoPackageURL
	}
	scheme, rest, ok := strings.Cut(c.PURL, ":")
	if !ok || !strings.EqualFold(scheme, "pkg") {
		return "", "", NoPackageURL
	}
	kind, rest, _ := strings.Cut(strings.TrimLeft(rest, "/"), "/")
	if !strings.EqualFold(kind, "maven") {
		return "", "", OtherType
	}
	rest, _, _ = strings.Cut(rest, "#")
	rest, _, _ = strings.Cut(rest, "?")
	rest, version, _ = strings.Cut(rest, "@")
	group, artifact, _ := strings.Cut(strings.Trim(rest, "/"), "/")
	group, okGroup := unescaped(group, mavenID)
	artifact, okArtifact := unescaped(artifact, mavenID)
	if version == "" {
		version = url.PathEscape(c.Version)
	}
	version, okVersion := unescaped(version, mavenVersion)
	if !okGroup || !okArtifact || !okVersion {
		return "", "", Unusable
	}
	return group + ":" + artifact, version, ""
}

func unescaped(part string, form *regexp.Regexp) (string, bool) {
	text, err := url.PathUnescape(part)
	return text, err == nil && len(text) <= maxName && utf8.ValidString(text) && form.MatchString(text)
}

// moduleName is group:name of the project, or its name when it has no group.
func moduleName(c component) string { return joined(":", clean(c.Group), clean(c.Name)) }

// moduleVersion is the version of the project, or empty when the build has none: Gradle then
// writes "unspecified".
func moduleVersion(c component) string {
	if version := clean(c.Version); version != "unspecified" {
		return version
	}
	return ""
}

// componentName names a component that was left out.
func componentName(c component) string {
	name := joined("@", joined("/", clean(c.Group), clean(c.Name)), clean(c.Version))
	if name == "" {
		return "a component without a name"
	}
	return name
}

// absolute finds the start of a path of a machine or of an address. In @angular/core there is none.
var absolute = regexp.MustCompile(`(?:^|[^A-Za-z0-9._@-])(?:[A-Za-z]:)?[\\/~]|^[A-Za-z]:[\\/]`)

// clean makes a text of the document one short line. A name that is a path of the machine, as
// some tools give to a file or to the project, keeps its last part.
func clean(text string) string {
	text = strings.Join(strings.FieldsFunc(text, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
	if absolute.MatchString(text) {
		text = strings.TrimRight(text, `\/`)
		text = text[strings.LastIndexAny(text, `\/`)+1:]
	}
	if len(text) > maxName {
		cut := maxName
		for !utf8.RuneStart(text[cut]) {
			cut--
		}
		text = text[:cut] + "…"
	}
	return text
}
