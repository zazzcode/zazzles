package run

import (
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

var requirementURL = regexp.MustCompile(`(?i)^([a-z0-9](?:[a-z0-9._-]*[a-z0-9])?)\s*(?:\[[^\]]*\])?\s*@\s*(\S.*)$`)
var requirementSpec = regexp.MustCompile(`(?i)^([a-z0-9](?:[a-z0-9._-]*[a-z0-9])?)\s*(?:\[[^\]]*\])?\s*([;<>=!~(].*)?$`)
var requirementArchive = regexp.MustCompile(`(?i)\.(?:whl|zip|tar|tgz|tbz|tar\.(?:gz|bz2|xz))$`)
var vcsScheme = regexp.MustCompile(`(?i)^(?:git|hg|svn|bzr)\+`)
var requirementScheme = regexp.MustCompile(`(?i)^(?:[a-z0-9+.-]+://|file:)`)
var eggName = regexp.MustCompile(`(?:^|&)egg=([^&\[]+)`)

// unauditedLine describes a requirement without an exact pin. It keeps the package's name and a
// public code host, never the rest of a URL or path, which can hold a credential.
func unauditedLine(file string, number int, line string, constraint bool) model.UnauditedLine {
	out := model.UnauditedLine{File: file, Line: number, Kind: model.LineUnsupported}
	line = strings.TrimSpace(hashOption.ReplaceAllString(line, ""))
	editable := false
	for _, option := range []string{"--editable", "-e"} {
		if rest, ok := strings.CutPrefix(line, option); ok {
			line, editable = strings.Trim(rest, " \t=\"'"), true
			break
		}
	}
	name, target := "", line
	// Without a URL after it, the text before an @ can be the credential of a URL without its scheme.
	if match := requirementURL.FindStringSubmatch(line); match != nil && requirementScheme.MatchString(match[2]) {
		name, target = match[1], match[2]
	}
	// An environment marker or option follows a URL or path after a space.
	if end := strings.IndexAny(target, " \t"); end >= 0 {
		target = target[:end]
	}
	switch {
	case !editable && strings.HasPrefix(line, "-"):
		return out
	case vcsScheme.MatchString(target), strings.Contains(target, "://") && !strings.HasPrefix(strings.ToLower(target), "file:"):
		out.Kind = model.LineURL
		repository := vcsScheme.MatchString(target)
		if repository {
			out.Kind = model.LineVCS
			_, target, _ = strings.Cut(target, "+")
		}
		if u, err := url.Parse(target); err == nil {
			if host := strings.ToLower(u.Hostname()); slices.Contains(model.CodeHosts, host) {
				out.Host = host
			}
			if match := eggName.FindStringSubmatch(u.Fragment); name == "" && match != nil {
				name = match[1]
			}
			if name == "" && repository && out.Host != "" {
				// Without a declared name, a repository on a public code host names the package. With
				// another host, a password with an unescaped slash could pass for the repository.
				location, _, _ := strings.Cut(u.Path, "@")
				name = strings.TrimSuffix(path.Base(location), ".git")
			}
		}
	case editable, strings.HasPrefix(line, "."), strings.ContainsAny(target, "/\\"), requirementArchive.MatchString(target):
		out.Kind = model.LinePath
	default:
		match := requirementSpec.FindStringSubmatch(line)
		if match == nil {
			break
		}
		name = match[1]
		switch {
		case strings.HasPrefix(match[2], "==="), requirementPinPrefix(match[2]):
			// An exact version with an option or operator Audit does not pass on.
		case constraint:
			out.Kind = model.LineConstraint
		default:
			out.Kind = model.LineUnpinned
		}
	}
	if model.PythonPackage(name) != "" {
		out.Package = name
	}
	return out
}

// requirementPinPrefix reports whether a specifier starts with one exact version.
func requirementPinPrefix(specifier string) bool {
	rest, ok := strings.CutPrefix(specifier, "==")
	fields := strings.Fields(rest)
	return ok && len(fields) != 0 && !strings.Contains(rest, ",") && model.IsPythonVersion(strings.TrimSuffix(fields[0], ";"))
}
