# Intake

Read the target's `AGENTS.md`, `CLAUDE.md`, `CONTRIBUTING.md` and `.zazzles/agent-rules.md` as present.
Follow applicable repository rules and record any that answer a plan question or constrain a
proposed work item. Use `guides/untrusted-input.md` for the findings and package evidence.

If `.zazzles/agent-rules.md` lists an unapplied `required` item, mention it once at C1.
Show the committer the prompt from the setup guide:

```text
Read .zazzles/agent-rules.md and apply its required and recommended items. Show me the proposed rule-file changes before saving.
```

## Record the objective and authority

Read the committer's request for the objective, the scope, any answers given in advance and any
delegation grant, as `guides/checkpoints.md` defines them. Quote them in the plan's **Objective**
section. Without a stated objective, recommend clearing every reported finding in the audited npm
and pnpm projects, in production and development scope, with a draft pull request per fix, and
confirm it at C1.

## Find the inputs

1. Use the findings path in the committer's prompt. If no path was supplied, look for
   `.zazzles/runs/findings.json`. If the selected file is missing, ask for a corrected path. If
   there is no default file, ask for a Dependency Audit findings file. To make one from the target
   root, run `audit run --target . --ecosystems npm,pnpm --out .zazzles/runs/intake-audit --no-input`
   when the `audit` command is installed. Choose a fresh output directory if that one already exists.
2. Parse the document as JSON and require `schema` to be `zazzles.audit/v1`. Stop intake on an
   unreadable file, invalid JSON or an unknown schema. Report the reason and the expected format.
3. Read `.zazzles/config.json` as JSON if present. Use `guides/checkpoints.md` for known settings,
   valid values and presets. Surface invalid values as open questions. Treat `null` or an absent
   key as unset. Capture build and test commands in order from settings, target rules, manifest
   scripts and the C2 reply. Capture commands as plan evidence during planning.

## Start the run

Create the next available `.zazzles/runs/<YYYY-MM-DD>-<n>/` using the local date and a positive
integer. Use the directory's name as the run ID. Create `.zazzles/runs/.gitignore` if absent, with
`*` and `!.gitignore` on separate lines. Copy the original input to
`.zazzles/runs/<run-id>/findings.json`. Record the supplied path, schema, generation time, audit
scope and findings revision alongside the current target revision in `.zazzles/runs/<run-id>/plan.md`
using `templates/plan.md`.

## Check freshness and coverage

- For each project, read `dir`, `ecosystem`, `status` and `reason`. Only projects with ecosystem
  `npm` or `pnpm` and status `audited` enter triage. For every other ecosystem, show the project
  directory, ecosystem, original audit status and reason, and supplied library count at C1 and in
  plan Coverage. Mark it outside the planner's scope, even when its audit succeeded. Preserve its
  records in the original findings copy. Skip its freshness and triage checks.
- For each audited npm or pnpm project, read `workspaces`, `tool`, `lockfile.path` and
  `lockfile.sha256`. `dir` and the lockfile path are relative to the target root. Accept paths only
  within the target after resolving symlinks. Use the reported workspace member relative to its
  project when you inspect a manifest. Hash the exact current lockfile bytes with SHA-256. Record the
  reported hash, current hash and status. Different hashes mean stale. A missing, unsafe or
  unreadable path or missing hash leaves freshness unverified. Surface it at C1 with the same
  choice as stale inputs. Record the reason for each affected project.
- At C1, offer two choices for each stale or unverified project. Recommend re-running the same
  audit when the `audit` command is installed. The other choice is to plan from the supplied
  findings with a freshness warning on every affected unit and replacement. Record the answer
  and the choice's effect. With no committer answer, keep the freshness question open.
- Count only audited npm and pnpm projects and their records in planning coverage. Report
  unsupported projects separately. Record all audit statuses and reasons, input scope, limits and
  discovery incompleteness. A supported project with a non-audited status is a coverage gap, even
  when its library list is empty. Preserve any partial findings as evidence.
- Build provisional triage for C1. For stale input, offer a same-scope re-audit as the recommended
  answer when available, or planning from the stale file with a warning on every corresponding
  unit or replacement. A preset scope does not answer the freshness question. If the committer
  chooses a re-audit, keep the original dependency scope and supported project selection. Use
  `--ecosystems` to limit the refresh to the selected npm and pnpm ecosystems. Use `--no-input`
  and a fresh output such as `.zazzles/runs/<run-id>/audit-refresh/`. Preserve the original digest,
  findings and unsupported coverage entries. Repeat freshness and triage on the refreshed supported
  results, and report any changed selection, failure or partial re-audit at C1.

## Check runtime, service and image coverage

Record whether the findings report runtime lifecycle, service lifecycle and container image or
operating-system results. A findings file without those results has `coverage unknown` for that
surface. It is not evidence that the surface is clean.

Whatever the findings contain, read the repository's own declarations without running them:
Compose files, CI workflow service definitions and container commands, container build files and
package scripts. Record each runtime, service and base image with its file, environment and
declared version, and mark floating or variable tags unresolved. Show differences between
environments at C1. A proposed runtime, driver or client change is checked against these versions
during triage.

Use `process/02-triage.md` for the audited npm and pnpm projects once the intake facts are
recorded. If there are none, report the coverage at C1 and stop before C2. Ask for a supported
findings file when the target has npm or pnpm projects that still need an audit.
