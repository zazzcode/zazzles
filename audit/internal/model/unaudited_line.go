package model

import (
	"fmt"
	"slices"
	"strings"
)

// Kinds of a requirements line Audit does not check.
const (
	LineVCS         = "vcs"
	LineURL         = "url"
	LinePath        = "path"
	LineUnpinned    = "unpinned"
	LineConstraint  = "constraint"
	LineInclude     = "include"
	LineUnsupported = "unsupported"
)

// CodeHosts are the public code hosts an unaudited line names. Another host is left out, because
// it can be private.
var CodeHosts = []string{"bitbucket.org", "codeberg.org", "github.com", "gitlab.com"}

// lineKinds words each kind for a person.
var lineKinds = map[string]string{
	LineVCS: "installed from a source repository", LineURL: "installed from a URL", LinePath: "installed from a local path",
	LineUnpinned: "no exact version", LineConstraint: "constraint without an exact version",
	LineInclude: "included file could not be read", LineUnsupported: "not supported by Audit",
}

// UnauditedLine is one line of a requirements file that Audit did not check.
type UnauditedLine struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Kind string `json:"kind"`
	// Package is the name the line declares or, for a source repository without one, the
	// repository's name on a public code host.
	Package string `json:"package,omitempty"`
	Host    string `json:"host,omitempty"`
}

// Valid reports whether the line has a known kind, package name and host.
func (l UnauditedLine) Valid() bool {
	return l.Line > 0 && lineKinds[l.Kind] != "" && (l.Package == "" || PythonPackage(l.Package) != "") &&
		(l.Host == "" || slices.Contains(CodeHosts, l.Host))
}

func (l UnauditedLine) String() string {
	what := lineKinds[l.Kind]
	if l.Host != "" {
		what += " on " + l.Host
	}
	if l.Package != "" {
		what = l.Package + ", " + what
	}
	return fmt.Sprintf("%s line %d (%s)", CleanText(l.File), l.Line, what)
}

// AddUnauditedLine adds a line once. A file can be read as a constraint and as a requirement: the
// requirement wins, because it installs the package.
func AddUnauditedLine(lines []UnauditedLine, line UnauditedLine) []UnauditedLine {
	i := slices.IndexFunc(lines, func(l UnauditedLine) bool { return l.File == line.File && l.Line == line.Line })
	switch {
	case i < 0:
		return append(lines, line)
	case lines[i].Kind == LineConstraint:
		lines[i] = line
	}
	return lines
}

// maxNamedLines bounds the lines one sentence names; findings.json lists them all.
const maxNamedLines = 20

// UnauditedLinesText says how many requirement lines were not audited and names them.
func UnauditedLinesText(lines []UnauditedLine) string {
	named := make([]string, 0, min(len(lines), maxNamedLines))
	for _, l := range lines[:min(len(lines), maxNamedLines)] {
		named = append(named, l.String())
	}
	noun := "lines"
	if len(lines) == 1 {
		noun = "line"
	}
	text := fmt.Sprintf("%d requirements %s not audited: %s", len(lines), noun, strings.Join(named, "; "))
	if rest := len(lines) - len(named); rest > 0 {
		text += fmt.Sprintf("; and %d more", rest)
	}
	return text
}
