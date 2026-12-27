---
last_updated_at: 2026-12-27
---

# Remediation skill authoring

Use this standard when writing skills for the Remediation Framework under `agent/assets/`
in Zazzles. It governs [remediate](../../agent/assets/remediate/SKILL.md),
[zazzles-spec-builder](../../agent/assets/zazzles-spec-builder/SKILL.md) and their references.
Zazzles maintainers edit the sources. The installer publishes them into target applications.
The [Remediation architecture](../architecture/remediation-skills.md) describes the workflow.

## Independence from the development framework

**The installed Remediation Framework MUST work without the Zazz development framework.**
Shipped instructions MUST NOT require `.zazz/`, development skills, development specifications
or tooling from the Zazzles checkout, even if the target also uses Zazz for development.
A change to Zazz framework skill conventions does not change this standard (owner, 2026-12-27).

Use the target's `.zazzles/` for Remediation guidance, settings, policies, specifications,
run records and supporting files. Direct the agent to the project's
`.zazzles/standards/index.yaml` and [team preferences](../../agent/install/standards/README.md).
Respect the application's own instructions. Keep team customizations in the editable standards.
The installer manages the shipped guides and refuses to overwrite local changes to them
([installation and customization](../../docs/agent/installing.md#customize-remediation-policy)).

### Where files belong

| Zazzles source | Installed guide or editable starter in the target | Target host discovery copy |
| --- | --- | --- |
| `agent/assets/remediate/SKILL.md` | `.zazzles/docs/remediation/SKILL.md` | `.agents/skills/remediate/SKILL.md` |
| `agent/assets/remediate/references/` | `.zazzles/docs/remediation/references/` | `.agents/skills/remediate/references/` |
| `agent/assets/zazzles-spec-builder/SKILL.md` | `.zazzles/docs/remediation/spec-builder.md` | `.agents/skills/zazzles-spec-builder/SKILL.md` |
| `agent/install/standards/` | `.zazzles/standards/` | None |

Host-specific skill locations MAY provide discovery. The [installer](../../agent/install/bundle.go)
writes identical guide and discovery copies. The guides MUST also work for a host that
reads only the [installed documentation](../../docs/agent/installing.md#use-the-installed-tools).
The Zazz framework skills under `.agents/skills/` in the Zazzles repository stay in that repository.

### Desired ✅

When a repair needs a design decision, direct the target team to the installed
`zazzles-spec-builder` or `.zazzles/docs/remediation/spec-builder.md`. Its
[entry instructions](../../agent/assets/zazzles-spec-builder/SKILL.md) find the shared
preparation guide through the target's `.zazzles/` tree.

## Front Matter

Every source `SKILL.md` MUST start with YAML front matter containing only these top-level fields:

- `name`
- `description`
- `metadata`, only when extra fields are needed

Put all non-standard fields under `metadata`. Do not add provider-specific or local routing fields at the top level.

### YAML Safety and Portability

Front matter is parsed before the Markdown body is available. A YAML parse error can therefore make an otherwise
useful skill undiscoverable. Use conservative YAML that is accepted by all supported runtimes:

- Start the opening `---` at byte zero; use a closing `---` before the body.
- Use a lowercase, hyphenated string for `name`; it MUST match the skill directory in `agent/assets/`
  and the host discovery copy. A documentation copy retains the source name.
- Make `description` a double-quoted YAML string. This prevents `:`, `#`, `{}`, brackets, and leading punctuation in
  prose from changing YAML meaning. Escape an embedded double quote as `\"`.
- A folded block scalar (`>-`) is allowed for a deliberately multi-line description, but do not use an unquoted plain
  scalar for a shipped skill description.
- Keep `metadata` to a YAML mapping of portable data. Do not put tool-specific execution instructions, paths, tokens,
  or environment-specific values in it.
- Do not use YAML anchors, aliases, tags, merge keys, multiline key syntax, duplicate keys, or provider-defined
  top-level fields. Keep the front matter declarative and small.

### Desired ✅

Use the [specification skill's discovery header](../../agent/assets/zazzles-spec-builder/SKILL.md)
as a working example. Its source directory is `agent/assets/zazzles-spec-builder/`.
The installed documentation copy keeps the same header even though its filename changes.

### Metadata Placement

Keep optional fields such as the skill type inside `metadata`. The parser can reject
additional top-level fields before it reads the instructions.

## Description Quality

The `description` field is the primary discovery surface. It MUST describe both what the skill does and when an agent
should use it. Front-load important trigger words because some harnesses shorten long descriptions when many skills
are available.

Descriptions SHOULD be concise, specific, and trigger-focused. Avoid generic wording that could match almost any task.

### Desired ✅

The [remediate description](../../agent/assets/remediate/SKILL.md) says when to load the
skill before a run. The [specification skill](../../agent/assets/zazzles-spec-builder/SKILL.md)
names the decisions that warrant a design. Keep each entry's scope clear to a host that
sees only its description.

## Cross-Runtime Body Guidance

Write the body as methodology or tool guidance, not as a system prompt for one product.

- Describe intent, inputs, decision points, safety boundaries, outputs, and verification evidence. Use tool names only
  when the skill is specifically about that tool.
- Refer to the target's own instructions (`AGENTS.md`), scripts and relative companion files. Do not assume a
  runtime has a particular agent-spawning API, built-in browser, file-reading tool, environment variable, or home
  directory layout.
- When a workflow benefits from parallel work, state the required independent review axes and aggregation outcome;
  allow each runtime to use its native coordination mechanism.
- Treat references as progressive disclosure: name the exact relative file and when to read it. Do not require agents
  to preload large templates or every methodology document for a narrow task.
- Tool and service integrations MUST state their activation condition, prerequisite, safe fallback, and non-goals.
  A placeholder integration MUST say that it is not live rather than implying access.
- Prefer the target's own commands and deterministic checks over generic command recipes. Do not embed credentials,
  machine-specific paths, or provider-only installation instructions.

## Body Structure

The Markdown body after front matter is instruction content, not discovery metadata. Body headings MAY vary by skill,
but they SHOULD make the workflow easy to scan.

Common useful sections include:

- purpose or use statement
- core rules
- workflow
- required references or scripts
- recommended output sections
- validation or halt conditions

Do not cargo-cult headings from another provider's example when the headings do not fit the workflow.

## Progressive Disclosure

`SKILL.md` SHOULD focus on activation, routing and the minimum workflow. Follow the
[size guidance](code-structure.md#2-file-size-thresholds). Move detailed checklists,
templates, tool recipes, review criteria and long examples into the installed references
when they are not needed on every activation. Keep required entry steps in the workflow.

Say when to open each file. Only use paths the installer delivers. Check each reference
from both installed copies.

- For a skill's own companions, use paths relative to the skill root. Both copies of
  `remediate` have `references/prepare-text.md` beside their entry file.
- For a shared file under `.zazzles/`, give the path from the application root.
  Both copies of [zazzles-spec-builder](../../agent/assets/zazzles-spec-builder/SKILL.md)
  use `.zazzles/docs/remediation/references/prepare-text.md`. The builder has no
  private copy of that reference.

The [installed skill index contract](../specifications/agent/skill-index.md) defines the
entry sequence and card layout. Keep the procedure in the card so all readers follow
the same instructions.

## Validation

Before committing a shipped skill change, check each source header against
[Front Matter](#front-matter). From the Zazzles checkout, run the
[asset lint](../../.github/workflows/ci.yml) and installer tests.

```bash
go run ./tools/mdlint -all agent/assets
go test -count=1 ./agent/install
```

Report the checks and evidence for the affected entry points in the PR. Verify the
[installed skill set](../../agent/install/repository_skills_test.go),
[specification skill copies](../../agent/install/spec_builder_test.go),
[reference reachability](../../agent/install/skill_index_guidance_test.go) and
[preservation of target standards](../../agent/install/standards_test.go).
Check that instructions can be followed in a target without `.zazz/`. Also check that
an existing `.zazz/` cannot change which Remediation standards index the skill reads.
If a required file exists only in the development checkout, stop and resolve the dependency
before shipping. A new installed path needs an agreed installer contract.

## Scope limits

This page is for Zazzles authors. It does not ship to the target. The application team owns
its [editable standards](../../agent/install/standards/README.md). The portfolio, location
and validation rules for [Zazz framework skills](zazz-framework-skill-authoring.md) apply only
to work on those skills.
