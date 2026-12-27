---
last_updated_at: 2026-12-27
---

# Standards contextual split

Use this standard to choose the rules for a task and maintain the [index](index.yaml).

## Why split standards

[Agent execution](agent-execution.md) covers the rules needed across tasks, from authorization
through verification. Read it at startup alongside [design principles](design-principles.md).
Keep task-specific detail with its topic.

Standards have to be usable during implementation and review. When one file covers too many topics,
agents load rules unrelated to the task, humans scan too much text, and edits to unrelated rules collide
in the same document.

## How to select standards

Start with the [session instructions](../../AGENTS.md#start-here). Before editing or reviewing,
match the planned paths **and** the activities in [index.yaml](index.yaml). Take the union.
Recheck when scope changes.

- A file path matches that file exactly. A directory ending in `/` matches files below it.
- An activity matches independently of the path. An empty path list means the activity alone
  selects the standard. This matters before the first edit and during review.
- Load the matching standards. Use their scope statements to identify sections specific to
  one product. A reference leads to detail when needed. It does not load a whole chain of pages.
- Apply the repository's local decisions where they differ from an upstream default
  ([curation policy](README.md#curation-policy)). When two local rules appear to conflict,
  check the specific topic owner and its evidence. Surface an unresolved policy choice to the owner.

### Desired ✅

For a bug reported before a branch exists, start with [bug fixes](bug-fixes.md). A change to
an existing test also needs [test protection](testing.md#protect-existing-tests-during-a-repair)
and the [PR alert](pr-process.md#test-change-alert). For a large draft, look up
[sizing](pr-slices.md) even when no file in the size tool changes.

## Provenance requirement

A split MUST keep each rule, its exceptions and its [evidence](docs-hygiene-reference-structure.md#citations)
together. Leave a direct link where an agent could otherwise miss the rule.

## Curation policy

The [standards README](README.md#curation-policy) records the two tiers and local changes.
Check the [rules for the document type](markdown-structure.md#document-length) before splitting by length.

## Standards

Use the [types table](README.md#types) for the full catalog and [index.yaml](index.yaml)
for task selection. Both cover active standards only.

## To be authored for Code Scan

Backlog. Author each with the `standard-builder` skill against real code once the relevant package
exists — these describe real patterns, not aspirations.

- `path-tracking.md`: the code path model. What a path is, what the graph guarantees, what the tool does
  and does not claim, how reachability differs from dataflow, and how findings are phrased so the output
  never overclaims. This is the standard that keeps the tool honest about its own semantics.
- `parse-layer.md`: Tree-sitter grammar registry, parser worker pool, error handling, and the binding
  abstraction.
- `rule-authoring.md`: `.scm` query conventions, rule naming, sink classes, and how a rule declares its
  OWASP category, CWE, and severity.
- `graph-model.md`: node and edge schema evolution, node identity including anonymous callables, and
  graph export compatibility.
- `arg-binding.md`: call-site argument annotation conventions and the local binding table.
- `semantic-adapters.md`: Jev validation/sanitization assessments, Findings Review, evidence requirements,
  uncertainty/routing, model/question versioning, retry and cost controls. Partly covered by
  `scan-design.md` (questions, confidence, one judge per scan); write only what it does not hold.
- `finding-record.md`: the finding schema, fingerprint construction, previous-findings log, baseline
  format, and gating policy. Partly covered by `scan-design.md` (saved records as contracts); write only
  what it does not hold.
- `cli-surface.md`: flags, output formats, exit codes, and CI usage.
- `ci-workflows.md`: GitHub Actions triggers, Go build/vet/test/race jobs, and format gates.
- `observability.md`: structured logging and progress reporting for long scans.

## Maintenance rules

1. Find the most specific owner in the [catalog](README.md#types). Add a cross-reference in
   other contexts when needed. Keep procedures in guides, decisions about one deliverable in
   its contract, and lasting rules here.
2. For a new code or test standard use `standard-builder` against real code. For design and
   preferences cite the recorded decision. Follow [one topic per standard](markdown-structure.md#one-topic-per-standard). Keep citations and working links
   when moving a section.
3. When adding, renaming or moving a standard, update its one catalog entry and its one
   `index.yaml` entry. Include the file, paths, independent activities and a short purpose
   naming any area-specific sections. Remove any corresponding backlog entry.
4. Compare the active files with both lists. Check a matching path and an activity without
   a path, including the earliest point when a reader needs the rule.

Run this catalog check at the repository root. It compares sorted lists so duplicates fail too.

```bash
ruby -ryaml -e '
  Dir.chdir(".zazz/standards")
  files = Dir["*.md"].sort - ["README.md"]
  catalog = File.read("README.md").split("## Types").fetch(1).split(/^## /).first
  links = catalog.scan(/\]\(([a-z0-9_-]+\.md)\)/).flatten
  entries = YAML.safe_load(File.read("index.yaml")).fetch("standards")
  abort "Check the types table" unless links.sort == files
  abort "Check index.yaml" unless entries.map { |e| e.fetch("file") }.sort == files
  puts "#{files.size} standards in both lists"
'
```
