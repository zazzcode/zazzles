---
last_updated_at: 2026-12-28
---

# Authoring skills for the Zazz framework

Use this standard when creating or maintaining a reusable Zazz skill or a local skill
that extends the Zazz workflow. For example, [spec-builder](../../.agents/skills/spec-builder/SKILL.md)
is reusable. [zazzles-improvement-loop](../../.agents/skills/zazzles-improvement-loop/SKILL.md)
applies the workflow specifically to Zazzles. A local extension can stay local.

The repository checks the format of every skill under `.agents/skills/` so Codex, Claude
Code, Cursor and similar hosts can discover it. A standalone utility in that directory
still needs a valid header. Its location alone neither makes it a Zazz workflow nor
authorizes publishing it upstream.

For skills shipped from `agent/assets/`, use [Remediation skill authoring](remediation-skill-authoring.md).
Even when a target host discovers those skills under `.agents/skills/`, their authoring
rules stay with Remediation. A change to this standard does not change that product contract.

`.agents/skills/` is the canonical, tool-neutral source. A consuming repository may copy or map selected skills into
a runtime-native location, but a shared skill MUST NOT depend on a particular installation path, tool call, or agent
brand unless it is explicitly an optional integration skill with a documented fallback.

## Self-contained workflows

Reusable skills MUST carry their procedure, examples, templates and fallback
behavior inside the skill or its declared group (owner, 2026-12-28).
They MAY read the receiving project's standards and specifications. Find
those through its instructions. They MUST work without the source project's
guides, tools or unrelated skills. Describe what to do when a local rule or
capability is missing. Never infer permission from missing instructions.

Keep the entry point short. Link detailed procedures, examples or tool
instructions in the skill directory at the step that needs them. Say when
each applies. Keep mandatory role and permission checks on every path.
Select local checks by changed area through the receiving project's rules.

When skills depend on one another, list the complete folders in the
[methodology](../docs/zazz-methodology.md#copying-skills-to-another-project).
Verify relative links and exercise the workflow with only those folders.

### Desired ✅

The four PR skills carry the review procedure. The receiving project names
its size check and approval rules. With no local size tool the reviewer
reports a raw count.

### Not desired ❌

```text
To use the skill elsewhere, replace these links.
# pr-review-fix-loop/SKILL.md at 0dbde1799 required links outside the group.
```

## Directory Shape

Each skill MUST live in its own directory under `.agents/skills/`, and the directory name MUST match the `name` value
in `SKILL.md`.

### Desired

```text
.agents/skills/handoff/
  SKILL.md
```

```yaml
---
name: handoff
description: "Create or update platform-neutral handoff documents for agents and developers when work needs to be paused, transferred, resumed in another session, or cataloged as follow-up context."
---
```

### Not desired

```text
.agents/skills/handoff-notes/
  SKILL.md
```

```yaml
---
name: handoff
description: "Create handoff notes."
---
```

The folder and `name` disagree, which weakens discovery and makes runtime-specific skill selectors harder to reason
about.

## Front Matter

Every `SKILL.md` MUST start with YAML front matter containing only these top-level fields:

- `name`
- `description`
- `metadata`, only when extra fields are needed

Put all non-standard fields under `metadata`. Do not add provider-specific or local routing fields at the top level.

### YAML Safety and Portability

Front matter is parsed before the Markdown body is available. A YAML parse error can therefore make an otherwise
useful skill undiscoverable. Use conservative YAML that is accepted by all supported runtimes:

- Start the opening `---` at byte zero; use a closing `---` before the body.
- Use a lowercase, hyphenated string for `name`; it MUST match the containing directory exactly.
- Make `description` a double-quoted YAML string. This prevents `:`, `#`, `{}`, brackets, and leading punctuation in
  prose from changing YAML meaning. Escape an embedded double quote as `\"`.
- A folded block scalar (`>-`) is allowed for a deliberately multi-line description, but do not use an unquoted plain
  scalar for a shared skill description.
- Keep `metadata` to a YAML mapping of portable data. Do not put tool-specific execution instructions, paths, tokens,
  or environment-specific values in it.
- Do not use YAML anchors, aliases, tags, merge keys, multiline key syntax, duplicate keys, or provider-defined
  top-level fields. Keep the front matter declarative and small.

### Desired

```yaml
---
name: zazz-board
description: "CLI-first companion skill for service-assisted repos; use when a repo declares Zazz Board as its tracker."
metadata:
  type: integration
---
```

### Not desired

```yaml
---
name: zazz-board
description: CLI-first companion skill: use when a repo declares Zazz Board as its tracker.
runtime: codex
---
```

The unquoted colon makes the description invalid YAML, and `runtime` is an unsupported provider-specific top-level
field. This is the class of failure reported in zazz-board#24.

### Metadata Placement

```yaml
---
name: zazz-board
description: "CLI-first companion skill for service-assisted repos that use Zazz Board; use it to create and manage deliverables, tasks, relations, notes, statuses, and file locks through zazzctl, with live OpenAPI as the protocol validation and fallback surface."
metadata:
  type: rule
  required_for: ["spec-builder", "pr-builder"]
---
```

### Not desired

```yaml
---
name: zazz-board
type: rule
description: "CLI-first companion skill for service-assisted repos that use Zazz Board."
required_for: ["spec-builder", "pr-builder"]
---
```

`type` and `required_for` are extra top-level fields. Some harnesses tolerate them, but `metadata` is the portable
extension point.

## Description Quality

The `description` field is the primary discovery surface. It MUST describe both what the skill does and when an agent
should use it. Front-load important trigger words because some harnesses shorten long descriptions when many skills
are available.

Descriptions SHOULD be concise, specific, and trigger-focused. Avoid generic wording that could match almost any task.

### Desired

```yaml
description: "Create or update platform-neutral handoff documents for agents and developers when work needs to be paused, transferred, resumed in another session, or cataloged as follow-up context; use for ephemeral HANDOFF notes, issue catalogs, continuation plans, next-session briefs, and cross-agent summaries."
```

### Not desired

```yaml
description: "Helps with notes."
```

The second description does not give an agent enough signal to invoke the skill reliably.

## Cross-Runtime Body Guidance

Write the body as methodology or tool guidance, not as a system prompt for one product.

- Describe intent, inputs, decision points, safety boundaries, outputs, and verification evidence. Use tool names only
  when the skill is specifically about that tool.
- Refer to repo-local instructions (`AGENTS.md`), repository scripts, and relative companion files. Do not assume a
  runtime has a particular agent-spawning API, built-in browser, file-reading tool, environment variable, or home
  directory layout.
- When a workflow benefits from parallel work, state the required independent review axes and aggregation outcome;
  allow each runtime to use its native coordination mechanism.
- Treat references as progressive disclosure: name the exact relative file and when to read it. Do not require agents
  to preload large templates or every methodology document for a narrow task.
- Tool and service integrations MUST state their activation condition, prerequisite, safe fallback, and non-goals.
  A placeholder integration MUST say that it is not live rather than implying access.
- Prefer repo-native commands and deterministic checks over generic command recipes. Do not embed credentials,
  machine-specific paths, or provider-only installation instructions.

## Skill Portfolio and Admission Rules

Shared skills should add durable process knowledge or a constrained integration. They are not a substitute for a
capable model's normal ability to read code, write a focused change, run a repository command, or explain a language.

Classify each skill before adding or materially expanding it. The table includes upstream
examples. Check the [local directory](../../.agents/skills/) for availability.

| Class | Purpose | Examples across Zazz projects | Admission rule |
| --- | --- | --- | --- |
| Methodology workflow | Encodes a Zazz artifact, lifecycle, evidence, or human decision boundary. | `spec-builder`, `spec-driven`, `handoff`, `pr-builder`, `conformance` | Keep when the workflow is reusable across repositories and would otherwise be applied inconsistently. |
| Documentation/process aid | Provides a narrow, repeatable project-governance operation. | `feature-doc-builder`, `architecture-doc-builder`, `proposal-builder`, `standard-builder`, `pr-review`, `doc-check` | Keep it focused on routing, evidence, and outcomes; move long templates to references. |
| Optional integration companion | Safely connects a declared repository tool, storage surface, or command-line utility to the methodology. | `zazz-board`, `gh-issue`, `gh-stack`, `gh-wiki`, `confluence`, `jira`, `worktree`, `psql`, `sqlcmd` | Activate only when the repo declares or uses that integration; include prerequisites and a no-integration fallback. |

Do not add a generic coding skill that restates broad language syntax, framework conventions, test-writing advice, or
step-by-step implementation habits that a current model can infer from the repository and applicable standards.
Put enduring, repo-specific engineering rules in the standards library instead. If a coding helper is proposed, keep
it only when it supplies a concrete safety constraint, an external tool contract, or a repeatable methodology decision
that standards and normal model reasoning cannot provide.

Review the portfolio periodically. Retire or reduce a skill when it duplicates a standard, is an unimplemented
placeholder with no routing value, hard-codes an obsolete runtime, or has become generic advice. Preserve a short
compatibility pointer or migration note when downstream repositories may still reference its name.

## Body Structure

Every development `SKILL.md` under `.agents/skills/` MUST open with its
title followed by `## Purpose and scope` after the YAML header (owner,
2026-12-28). State the intended result, what belongs here and what is
outside the skill or handed off. Name any decision that stays with a person.
Keep the first section short enough to decide whether to continue.

Use the description for discovery. Use this section to distinguish nearby
tasks. For example, the [feature skill](../../.agents/skills/feature-doc-builder/SKILL.md#purpose-and-scope)
helps an owner describe a user capability over time. A proposal resolves an
open decision. An accepted proposal can also go directly to an implementation
plan. The presence of a skill never creates a required step.

Choose later headings to fit the task. Cover the rules, workflow, relevant
companions, expected output, checks and stop conditions. Child guides and
templates can use their own format.

## Progressive Disclosure

Follow the [size guidance](code-structure.md#2-file-size-thresholds).
`SKILL.md` SHOULD remain the concise entry point for routing, activation criteria, and the minimum workflow. Move
large checklists, templates, provider-specific command recipes, review axes, or long examples into sibling files such
as `references/`, `scripts/`, or `assets/` when they are not needed on every activation.

When `SKILL.md` references companion files, use paths relative to the skill root and say when to load them.

### Desired

```markdown
For stacked branch command details, read `stacked-branch-workflow.md` when the approved review shape is a stack.
```

### Not desired

```markdown
See the references folder for more details.
```

The not-desired form does not tell the agent which file matters or when to load it.

## Validation

Before committing skill changes, validate the front matter of every skill under
`.agents/skills/` in this checkout. Check the [format requirements](#front-matter) as well as the command
output. Record the checks in the PR. Resolve a failure or an unclear authoring scope before delivery.

```bash
ruby -e 'require "yaml"; Dir[".agents/skills/*/SKILL.md"].sort.each do |path| raw=File.binread(path); raise "BOM or content before frontmatter: #{path}" unless raw.start_with?("---\n"); fm=raw.split(/^---\s*$/,3)[1] or raise "missing frontmatter: #{path}"; description_line=fm.lines.find { |line| line.start_with?("description:") }; raise "description must be quoted or folded: #{path}" unless description_line&.match?(/^description:\s*(?:"|\x27|[>|])/); data=YAML.safe_load(fm, aliases: false); raise "frontmatter mapping required: #{path}" unless data.is_a?(Hash); extras=data.keys-["name","description","metadata"]; raise "extra top-level fields #{path}: #{extras.join(",")}" if extras.any?; raise "invalid name: #{path}" unless data["name"].is_a?(String) && data["name"].match?(/\A[a-z0-9]+(?:-[a-z0-9]+)*\z/); raise "invalid description: #{path}" unless data["description"].is_a?(String) && !data["description"].empty?; raise "invalid metadata: #{path}" if data.key?("metadata") && !data["metadata"].is_a?(Hash); raise "folder/name mismatch: #{path}" unless File.basename(File.dirname(path)) == data["name"]; end; puts "all skill frontmatter portable"'
```

Check the first section from the repository root. This checks structure.
Read each changed opening to verify the outcome and handoff are accurate.

```bash
ruby -e '
paths = Dir[".agents/skills/*/SKILL.md"].sort
abort "No development skills found" if paths.empty?
paths.each do |path|
  body = File.read(path).split(/^---\s*$/, 3).last
  first = body.split(/^## (?!#)/, 3)
  unless first[0].strip.match?(/\A# [^\n]+\z/) &&
      first[1]&.match?(/\APurpose and scope\n\s*\S/)
    abort "Check the opening purpose and scope in #{path}"
  end
end
puts "Checked #{paths.size} skill openings"
'
```

Also run `git diff --check` and the repo's documentation checks before committing standards or skill edits.

## Related Standards

- [code-structure.md](code-structure.md) for file size, contextual splitting, and incrementally discoverable skills.
- [docs-hygiene.md](docs-hygiene.md) for Markdown voice, examples, linking, and cleanup discipline.
