package main

import (
	"bytes"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
)

type inputKind uint8

const (
	unsupported inputKind = iota
	markdown
	plainText
	jsonText
	// sourceText is code and configuration: only the text safety checks apply.
	sourceText
	// htmlText is sourceText whose character references are decoded.
	htmlText
)

func kindForPath(name string) inputKind {
	name = strings.ToLower(path.Base(name))
	if name == ".cursorrules" {
		return markdown
	}
	switch path.Ext(name) {
	case ".md", ".markdown", ".mdx", ".mdc":
		return markdown
	case ".txt", ".text", ".log":
		return plainText
	case ".json", ".jsonl", ".ndjson", ".sarif":
		return jsonText
	case ".py", ".sh", ".bash", ".yaml", ".yml":
		return sourceText
	case ".html", ".htm":
		return htmlText
	default:
		return unsupported
	}
}

func (kind inputKind) byteLimit() int64 {
	switch kind {
	case jsonText:
		// A saved report can be substantially larger than a prose document.
		return 32 << 20
	case htmlText:
		// The HTML form of a report is larger than its JSON.
		return 64 << 20
	}
	return 4 << 20
}

func sizeFinding(limit int64) string {
	return fmt.Sprintf("file exceeds the %d MiB lint limit", limit>>20)
}

const maxDiagnostics = 200

type fileReport func(line int, message string, advisory bool)

type diagnostics struct {
	out      io.Writer
	errors   int
	warnings int
}

func (d *diagnostics) file(name string) fileReport {
	return func(line int, message string, advisory bool) {
		count, prefix, label := &d.errors, "", "findings"
		if advisory {
			count, prefix, label = &d.warnings, "advisory: ", "advisories"
		}
		switch {
		case *count < maxDiagnostics:
			fmt.Fprintf(d.out, "%+q:%d: %s%s\n", name, line, prefix, message)
		case *count == maxDiagnostics:
			fmt.Fprintf(d.out, "mdlint: additional %s suppressed after %d diagnostics\n", label, maxDiagnostics)
		}
		(*count)++
	}
}

type fileRole uint8

const (
	guidance fileRole = iota
	sampleReport
	testFixture
)

// Artifact policies are anchored to repository-relative paths. Markdown and
// known agent configuration directories keep their normal blocking rules.
func roleForPath(name string) fileRole {
	root, _, ok := strings.Cut(name, "/")
	if !ok || root == "" || root == ".." {
		return guidance
	}
	parts := strings.Split(path.Dir(name), "/")
	for _, part := range parts {
		switch part {
		case ".agents", ".claude", ".codex", ".cursor", ".github", ".zazz":
			return guidance
		}
	}
	if strings.HasPrefix(name, "docs/samples/") {
		return sampleReport
	}
	if slices.Contains(parts, "testdata") {
		switch root {
		case "audit", "scan", "tools":
			return testFixture
		case "agent":
			if !strings.HasPrefix(name, "agent/assets/") {
				return testFixture
			}
		}
	}
	return guidance
}

type changedLines struct {
	spans []lineSpan
	all   bool
}

func (c *changedLines) includes(number int) bool {
	for len(c.spans) > 0 && c.spans[0].end <= number {
		c.spans = c.spans[1:]
	}
	return c.all || len(c.spans) > 0 && c.spans[0].first <= number
}

func lintContent(name string, kind inputKind, blob []byte, spans []lineSpan, report fileReport) {
	role := guidance
	if kind != markdown {
		role = roleForPath(name)
	}
	if kind == jsonText {
		lintJSON(blob, spans, role, report)
		return
	}
	// A small file can still have an unusually large number of physical lines.
	const maxProseLines = 100_000
	lines := bytes.Count(blob, []byte{'\n'})
	if len(blob) > 0 && blob[len(blob)-1] != '\n' {
		lines++
	}
	if lines > maxProseLines {
		report(1, "file exceeds the 100000-line prose lint limit", false)
		return
	}
	lintProse(kind, blob, spans, role != guidance, report)
}
