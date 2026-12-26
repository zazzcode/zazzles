# Customize project policy

Use this guide to add a standard or change logging policy. Paths start at the target repository root. The project owns the
following files. Keep shared examples synthetic and keep run evidence private.

## Customize project standards

Keep project behavior, structure and architecture in editable files under
`.zazzles/standards/`. Keep the installed skills generic. Edit an existing
standard or add a Markdown file and append an entry under `standards` in
`.zazzles/standards/index.yaml`. Preserve existing entries. For example,
a project that puts validation in request adapters could add this rule.

```yaml
  - file: request-adapters.md
    applies_to:
      paths: [src/api/]
      activities: [Changing request schemas]
    purpose: Parse requests in adapters before calling domain services.
```

Match a repository-relative directory prefix **or** an applicable activity.
Use an empty list for an unused selector. Load all matching rules. Confirm
where the control belongs, the approved tool and version policy, public
behavior, error mapping, tests and exceptions. Where rules conflict, take
the safer one and name the conflict in the PR's
[overview](behavior.md#start-with-the-overview). Check one matching and one unrelated
change. Link the applicable rule in the PR and commit it with the target.

Fresh installs seed a README for the folder, team preferences, and rules for
logging, validation, query binding, document queries, text output, coding
guidelines for Python, and writing tests, the last with one more file for each language.
Updates restore missing starter files, renew a starter that nobody changed,
and keep and name every other file. Review new
routes against a customized index. A file outside the index is inactive,
except `project-preferences.md`, which is always read. To retire a topic
starter, remove its route and preserve the project's decision.
Installer verification covers managed files. It cannot validate local policy.

## Set team preferences

`.zazzles/standards/project-preferences.md` holds how code is written in
this project: record access, data layer, dependencies and who approves
them, validation and errors, tests, style, places not to edit and
compatibility. Read it before planning or changing code, whether or not
the index routes it. Each entry starts as `Not decided`, which means
unknown. Look in the project for the answer, follow what it shows and cite
it. When it shows nothing, record a question in the PR's
[overview](behavior.md#start-with-the-overview), take the narrowest choice
that keeps existing callers working and propose an answer; for records,
follow the [reach rule](sources.md#check-what-a-plain-value-reaches). An
entry left `Not decided` never stops the work. The agent never fills in an
answer. Four entries have a fixed rule for an open answer, also when an older file does not
have the entry yet:

| Entry | Without an answer |
|---|---|
| Age of a release | As the [cooldown period](cooldown.md) says |
| New dependency | Add none. Exceptions: a [test tool](tests.md), a [replacement](substitution.md#choose-the-replacement), and a new direct package that a security upgrade needs, such as a required peer; the PR names it and why. Otherwise list the work as not fixed |
| Replacing a package | Allowed within the limits of the [replacement strategy](substitution.md#choose-the-replacement) |
| Detail about open weaknesses | Show everything, as the [overview](behavior.md#start-with-the-overview) says |

To stop using an entry, the team sets it back to `Not decided`.
A preference cannot permit closing, hiding or skipping a finding, lower a
repair rule or switch off verification. Name such a conflict in the
overview and follow the remediation guide. The file is tracked with the
application, so it holds no secrets.

## Change logging policy

| Request | Edit |
|---|---|
| Change the fixed replacement text | `.zazzles/settings.yaml` |
| Protect a project field or alias | `.zazzles/policies/sensitive-data-fields.yaml` |
| Change the implementation rule | `.zazzles/standards/sensitive-data-logging.md` |
| Route a new activity to a standard | `.zazzles/standards/index.yaml` |

Keep `.zazzles/policies/pii-redacted-fields.yaml` for older tools. The installer copies a valid
list into a missing file once. Later changes to either file stay separate. Scan and Agent prefer
`sensitive-data-fields.yaml` and use the older file only when the preferred file is absent.

## Make one reviewed change

1. Check local instructions, the working diff and the index. Match either
   repository-relative path prefixes or applicable activities. Read only
   matching standards from that directory. If a required standard is absent
   or conflicts with local policy, name the gap in the overview and take
   the safer choice. Preserve custom files. Reinstall seeds missing files only.
2. Trace the known caller and backend before classifying the field. For
   example, add `login_proof` under `credentials` when it carries the
   credential. Use `identifiers` for personal identifiers and `tax_ids` for
   tax numbers. Case, separators and camel case make no difference, and a
   star at the start or end matches more names: `"*token"`. Put a name with
   a star in quotes. The comment in the file shows each form. Code Scan
   reads the same file, so a name that you remove is no longer reported.
   Store only field names. Never store submitted values or log samples.
3. For a format change, edit only `logging.redaction_marker` in version 1
   settings. For example, use `"VALUE REDACTED ****"`. Use a constant
   regardless of input length. Omission is preferred when possible.
4. Review the diff, keep unrelated owner changes intact and test with
   synthetic values. Pin the reviewed policy before running both sides.
   If policy changes, repeat both captures. Updating YAML alone cannot
   change application behavior or establish scan coverage.
5. Follow the [source strategy](sources.md) and [test checklist](behavior.md).
   Summarize affected callers, policy changes, controls, untested paths and
   rollback. Review these files in the application repository. Changes to
   shared defaults, installer or skill belong in Zazzles.

## Generate the check before changing the application

Use the installed Go command for a known direct HTTP logging operation.
It reads the two project YAML files and emits one JSON declaration for
Code Scan. It never reads request values, changes code or filters live logs.
The application must emit the reviewed safe constant. Keep a separately
reviewed test expectation so a policy mistake cannot validate itself.

For example, after confirming that the two keys are used in authentication,
save this request under a new private run directory as `event.json`.

```json
{
  "id": "logging-privacy:login",
  "selector": {
    "kind": "http",
    "method": "POST",
    "path": "/login",
    "registration_file": "app.js"
  },
  "fields": ["username", "password"],
  "template": "login attempt user={{username}} password={{password}}"
}
```

Use the target's actual method, path, registration file and field names.
From its root, create a fresh directory with `umask 077` and
`RUN=$(mktemp -d .zazzles/ephemeral/logging.XXXXXXXX)`. After saving the
reviewed request, generate the check once.

```sh
./.zazzles/bin/remediate logging-check . "$RUN/event.json" > "$RUN/checks.json"
```

Stop on a nonzero exit. Review the generated event. This example must
produce `login attempt user=[REDACTED] password=[REDACTED]` with the
starter settings. For omission, use `"template": "login attempt"` and
keep both fields in the request for the original observation. Never put
real values into a template or marker. Treat all literal text as visible.

- Use the exact same generated bytes with `--checks "$RUN/checks.json"`
  for both captures. Record the request, settings, catalog and output
  digests privately. Keep other required checks in full-scope runs.
- Declare 1 to 12 unique reviewed names. Each starts with an ASCII letter
  or underscore and can contain letters, digits, underscores and hyphens
  up to 64 characters. An entry of the field list must match each name.
  In the list, write the same text only once and use `[]` for an empty group.
- Version 1 accepts a single YAML document per file up to 64 KiB.
  Use regular files, plain mappings and lists. Avoid anchors, aliases,
  merges and custom tags. Preserve unrelated project files. Resolve
  unknown settings or incompatible versions before proceeding.
- Use a fixed marker of 1 to 40 ASCII letters, digits, spaces, brackets,
  asterisks, underscores or hyphens with no outside spaces. The full event
  starts with a letter, digit, underscore or opening bracket, supports
  these characters plus `.`, `:`, `/` and `=`, and fits in 128 characters.
  Write each replacement as a space-separated `label={{field}}`
  with one name on each side. Literal assignments, suffixes and expressions
  are invalid. Plain event text is a trusted public constant. Never paste
  samples or pre-rendered markers into it. Keep the regular JSON request and
  encoded check within 64 KiB each. Use exact lowercase JSON member names.
- Supported direct calls cover JavaScript, TypeScript, Python and PHP.
  A PHP file entry uses method `FILE` and its slash-prefixed registration
  path. Unknown bindings, ambiguous callers, structured payloads and
  runtime destinations need separate evidence. Keep those gaps explicit.
