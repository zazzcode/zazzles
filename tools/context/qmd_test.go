package main

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDocsArguments(t *testing.T) {
	for _, args := range [][]string{{}, {"unknown", "x"}, {"specs", ""}, {"workflow", "--pull"}, {"workflow", "a\nb"}, {"standards", "q", "--all"}} {
		var out, diag bytes.Buffer
		if code := run(append([]string{"docs"}, args...), nil, &out, &diag); code != 2 || out.Len() != 0 {
			t.Fatal(args, code)
		}
	}
	for name := range groups() {
		r, err := parseDocs([]string{name, "keyword", "--expand"})
		if err != nil || r.count != 6 || r.lines != 40 || r.bytes != 16384 {
			t.Fatal(name, r, err)
		}
	}
}

func TestExcerptLimits(t *testing.T) {
	r, _ := parseDocs([]string{"specs", "word"})
	lines := strings.Split("# Topic\n"+strings.Repeat("word\n", 60), "\n")
	item := extract("a.md", lines, 9, r)
	if item.Heading != "Topic" || item.Start != 7 || item.End != 26 || !item.Truncated {
		t.Fatal(item)
	}
	item = extract("a.md", []string{"# Title", strings.Repeat("界", 2000)}, 1, r)
	if len(item.Text) != 4095 || !utf8.ValidString(item.Text) || item.Start != 2 || item.End != 2 || !item.Truncated {
		t.Fatal("invalid UTF-8 boundary or range")
	}
}

func TestDocumentScope(t *testing.T) {
	for _, p := range []string{"../docs/scan/x.md", ".zazz/proposals/item.md", ".zazz/project/unspecified.md", ".zazz/ephemeral/run.md",
		"docs/scan/fixtures/a.md", "docs/agent/sample-report.md", "docs/agent/.hidden/doc.md", "docs/scan/generated.md",
		".zazz/docs/credentials.md", ".zazz/docs/secrets.md", ".zazz/docs/answer-key.md", "docs/audit/testdata/example.md", ".zazz/standards/index.yaml"} {
		if collection(p) != "" {
			t.Error(p)
		}
	}
	if collection(".zazz/specifications/token-optomization-tools/03-qmd.md") != "specs" {
		t.Fatal("pilot contract missing")
	}
}
