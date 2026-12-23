# Markdown and text linting

CI checks added and replaced lines in tracked documentation, agent rules, plain text,
JSON, and Python, shell, YAML and HTML files before the Go format, vet, build, and test steps.
The checker uses the Go standard library and Git.

From the repository root, check your committed changes against the point where you branched
from `stage`:

```sh
go run ./tools/mdlint -base "$(git merge-base stage HEAD)"
```

Use `origin/stage` if that is your integration ref. To compare two specific commits, pass
`-base <commit> -head <commit>`. On pull requests CI compares the base commit with GitHub's
test merge commit. On pushes CI compares the previous tip with the pushed commit. Both
commits must be available. Commit your changes before running the check locally.

## Check a whole tree

Use whole-file mode to inspect every covered file in a directory. This mode reads the
working tree. CI uses it for the Remediation Skills assets. Run it from the repository
root so the checker can recognize repository-relative fixture and sample paths.

```sh
go run ./tools/mdlint -all agent/assets
go run ./tools/mdlint -all docs/samples
```

## Checks

| Format | Covered names, case-insensitive | Checks specific to the format |
| --- | --- | --- |
| Markdown and agent rules | `.md`, `.markdown`, `.mdx`, `.mdc`, `.cursorrules` | Raw HTML comments, except the [markers of generated lists](#html-comments-and-generated-lists), edited lines inside them, [link definitions and footnotes](#link-definitions-and-footnotes), and final newlines |
| Plain text | `.txt`, `.text`, `.log` | Paragraph context for prompt patterns with no formatting requirements |
| Code and configuration | `.py`, `.sh`, `.bash`, `.yaml`, `.yml`, `.html`, `.htm` | Paragraph context for prompt patterns, also across comment signs, with no formatting requirements |
| JSON and report data | `.json`, `.jsonl`, `.ndjson`, `.sarif` | Quoted keys and values checked individually, with JSON escapes decoded once |

Across formats the checker looks for invalid UTF-8, raw NUL bytes, merge conflict markers,
invisible Unicode and control characters, and common prompt injection indicators. Those
indicators include instruction overrides, requests to disclose model instructions or
secrets, secrecy directions aimed at the user or reviewer, role markers, remote downloads
that are run as code, and encoded text piped into a shell. The patterns cover common English wording.
They cannot recognize every reworded instruction, so a person still reviews guidance changes. Tabs and normal line
endings are permitted. Emoji that use variation selectors or zero-width joiners can
trigger a finding.

Prose checks normalize HTML entities, Unicode spaces, fullwidth ASCII, and simple Markdown
formatting. In Markdown and HTML, text is also read without its tags,
except a tag that is itself broken over two lines. A nearby unchanged line can supply paragraph or
comment context for a changed line. JSON diagnostics use the physical line containing the quoted string. Decoded
line breaks remain layout within that string. The checker handles incomplete JSON
specimens without requiring valid JSON. A raw tab or unknown escape does not stop the
checker from decoding the other escapes in that string. HTML entities are interpreted in prose only.
In Python, shell and YAML files a character written as an escape, such as `\u200b`, is not decoded.
Other source code, such as Go, JavaScript and PHP, and compressed report files are outside the
current coverage.

New files, including rename destinations, are checked in full. An in-limit replacement
for an oversized base file is also checked in full. Changed paths must refer to regular
files. The per-file limit is 32 MiB for JSON and SARIF, 64 MiB for HTML and 4 MiB for every other
format. Every format except JSON and SARIF is also limited to 100,000 physical lines. Exceeding a
limit is a blocking finding.

## HTML comments and generated lists

A raw HTML comment in Markdown is a blocking finding. GitHub does not show it on the rendered page,
but an agent that reads the file does, so a comment can hide an instruction from the person who
reviews the page.

There is one exception. Some lists in the user guides are generated from the code, and two comment
lines mark where each list begins and ends:

```text
<!-- begin generated scan-flags: go test ./scan/cli -run TestGeneratedFlags -update -->
<!-- end generated scan-flags -->
```

The checker accepts only the marker lines of the lists it knows, letter for letter. It does not accept
the general form, because a free list name or path could itself carry an instruction. So these are
still blocking findings:

- a marker with an unknown name or another command
- a known marker with anything added, such as a word, a space at the end or an indent
- a marker inside another comment
- every other HTML comment

The text between two markers is checked like any other text.

**To add a generated list,** add its name and its update command to `generatedMarkers` in
`tools/mdlint/rules.go` in the same pull request, with a case in `tools/mdlint/rules_test.go`. Until
then the check reports the new markers. A reviewer reads the added name and command like any other
text that agents will see.

**To update a generated list,** change the code it comes from, never the text between the markers, and
run the command in its first marker. A test fails while a list and the code differ, and names that
command. The helper is `scan/internal/docblock`. The hand-kept part of the class table, such as links
and the languages of a single class, is `weaknessClasses` in
`scan/internal/report/docs_lists_test.go`.

## Link definitions and footnotes

A link definition or a footnote in Markdown is a blocking finding. GitHub does not show a definition
such as `[//]: # (text that only an agent sees)`, and it shows a footnote only when the text refers to
it, so both can hide an instruction as an HTML comment can.

Write the link where it is used: `[guide](https://example.com)`. The rule has no exceptions. It also
applies inside a code block to a line that starts with a bracketed name and a colon.

## Report data and exit status

For non-Markdown content under `docs/samples/` and package `testdata/` directories in
`audit/`, `scan/`, `agent/`, and `tools/`, a prompt indicator is an advisory because
saved evidence and test cases may quote instructions. Escaped terminal bell and escape
characters are also advisory in JSON test fixtures that can preserve terminal output.
Raw controls, other hidden characters, invalid UTF-8, and conflicts stay blocking.
Markdown, agent configuration directories, and installed skill assets retain blocking
prompt checks. Paths outside the repository root use blocking checks.

Each diagnostic names its path, physical line, and rule. Filenames are quoted and
source text, including decoded JSON values, is omitted. The tool prints up to 200
blocking findings and 200 advisories per run, with a notice when either limit is reached.
Exit status is 0 for a clean result or advisories only, 1 for blocking findings, and 2
for an invalid invocation or operational error.

Pattern checks can flag literal examples and can miss instructions outside the listed
checks. Treat saved evidence as untrusted when reviewing it. Keep literal rule tests in
the Go test suite. Run the focused tests with `go test -cover ./tools/mdlint`.
