# Markdown and text diff linting

The repository CI check looks for common prompt injection indicators and text defects in
Markdown, agent rule files, plain text, JSON report data, and Python, shell, YAML and HTML files. Follow the
[contributor guide](../../docs/contributing.md#verification) for Go checks. Keep the
utility independent of the product code and model providers.

## Acceptance criteria

- Diff mode reports violations at the physical head-commit line added or replaced by a
  change. It skips deletions and unchanged findings, checks rename destinations in full,
  handles spaces in paths, and rejects an invalid ref. It checks a bounded replacement
  in full when its base blob exceeds the file limit.
- Whole-tree mode applies the same rules to regular files in a working-tree directory.
  Relative and absolute invocations from the repository root give consistent results.
- Both modes cover `.md`, `.markdown`, `.mdx`, `.mdc`, `.cursorrules`, `.txt`,
  `.text`, `.log`, `.json`, `.jsonl`, `.ndjson`, `.sarif`, `.py`, `.sh`, `.bash`, `.yaml`,
  `.yml`, `.html`, and `.htm` case-insensitively. Code and configuration files get only the text
  safety checks. A directive that repeats a comment sign on every line is read as one paragraph.
- Text safety checks cover Unicode default-ignorables, suspicious controls, invalid UTF-8,
  raw NUL bytes, conflict markers, and common prompt indicators. Markdown-only rules
  cover raw HTML comments, link definitions, footnotes and final newlines. Unchanged prose lines can provide
  paragraph and comment context for changed lines.
- The only HTML comments that pass are the marker lines of generated lists. The
  [lint guide](../../docs/markdown-linting.md#html-comments-and-generated-lists) owns the rule.
- Every link definition and footnote is a blocking finding, also in a quote or list, with a wrapped
  or escaped label, and when only its later lines change. GitHub does not show a definition.
- Prompt indicators also cover secrecy directions aimed at the user or reviewer, system tags,
  downloads run by an interpreter or a shell substitution, and base64 text piped into a shell. Tests
  use our own wording of forms found in published attacks and scanner fixtures. A reworded
  instruction that matches no pattern is outside this check.
- JSON checks decode each quoted key or value once, report its original physical line,
  and retain raw checks on malformed fixture content. Raw tabs and unknown escapes do
  not prevent decoding the remaining escapes. Escaped tabs and line endings
  are valid layout. JSON syntax and Markdown formatting are outside this check.
- Prompt indicators in non-Markdown sample reports and recognized package fixtures are
  advisory. The narrow JSON fixture allowance for escaped bell and escape preserves
  terminal output examples. Raw control characters, other suspicious escapes, and
  unsafe text in agent guidance still produce blocking findings.
- Diagnostics show the safely quoted path, line, and fixed rule, with bounded output
  and no source excerpts. Operational errors and blocking findings retain distinct
  exit statuses from successful scans, including advisory-only scans.
- The CI workflow runs the checker after checkout and Go setup and before the Go checks.
  Pull requests compare the base and test merge commits. Pushes compare the previous
  tip and the new commit. The
  [lint guide](../../docs/markdown-linting.md) documents commands, limits, and scope.

## Verification

Run `go test -cover ./tools/mdlint` and use the CLI against the committed change.
Exercise both Audit and Code Scan saved reports, fixture data, and the full Remediation
Skills assets in whole-tree mode. Confirm the changed-line gate continues to ignore
unrelated historical findings.
