# Intake

Read the target's `AGENTS.md`, `CLAUDE.md`, `CONTRIBUTING.md` and `.zazzles/agent-rules.md` as present.
Follow applicable repository rules and record any that answer a plan question or constrain a
proposed work item. Check the named delivery target, checkout and starting revision. Distinguish
its rules from instructions that apply only to a separate reference lab. Use `guides/untrusted-input.md` for the findings and package evidence.

If `.zazzles/agent-rules.md` lists an unapplied `required` item, mention it once at C1.
Show the committer the prompt from the setup guide:

```text
Read .zazzles/agent-rules.md and apply its required and recommended items. Show me the proposed rule-file changes before saving.
```

## Run or locate the starting audit

Step zero of a run is a Dependency Audit of the current checkout, before the C1 questions are sent.
When the committer supplied no findings, or asks for a fresh audit, make one before anything else:

1. Find the Zazzles `audit` command: the path the committer or target rules give, then
   `.zazzles/ephemeral/bin/audit`, then `audit` on the search path. Confirm it is Dependency Audit
   by checking that `audit run -h` lists `-target` and `-scope`; another program can share the name,
   so never confirm by name. Record the executable's absolute path, SHA-256, reported version and
   the tool versions it used. A later agent locates the tool by that digest; when it is unavailable,
   re-audit steps become a named prerequisite, never a silent substitution. When none is found, ask
   the committer for a findings file or the command's location.
2. Read `playbooks/audit-evidence.md`. Before the first audit, make sure the repository root
   `.gitignore` ignores `.zazzles/ephemeral/`. Add the line when it is missing and commit only
   that change on the local working branch. Create a local branch first when the checkout is on
   its default or integration branch. Choose the run ID first (see
   [Start the run](#start-the-run)) and a fresh output directory,
   `.zazzles/ephemeral/<run-id>/audit-start/`.
3. Record the target revision, a clean `git status`, and the SHA-256 of each manifest and
   lockfile. Then run from the target root with `audit_output` set to that directory:

   `audit run --target . --scope all --package-freshness --no-input --out "$audit_output"`

   Add `--ecosystems` or `--sources` when the committer or target rules say so.
4. Save the exact command line, tool location and exit result as
   `.zazzles/ephemeral/<run-id>/command.txt`, and copy the command into the
   plan's **Run** section when the run starts. Every later audit of this run reuses these options and changes only
   `--out`, always to a fresh directory under `.zazzles/ephemeral/`.
5. Verify project selection, preserve evidence according to the playbook and confirm the audit
   left the working tree unchanged. Use its findings file as the input. For an audit-only request, give the committer the validated
   report and stop before planning.

When the committer supplied findings, use the command record or effective options reported in
`run.args` when available. Identify inferred options separately and tell the committer at C1
which comparison assumptions remain. Record missing raw artifacts as evidence gaps.

## Record the objective and authority

Choose audit, plan or remediate mode from the committer's request using the session table in
`SKILL.md`; load `guides/run-authority.md` when the request delegates authority, runs unattended,
names a teaching exception or gives advance answers. Quote the request and record the delivery target, starting revision, objective,
production and development scopes, requested program phases, preservation exceptions and
delivery authority in the plan. Include every audited npm and pnpm workspace by default.
Reconcile the coverage of other ecosystems and report which need a different implementer.

Open `.zazzles/runs/<run-id>/context.md` with the facts, tool versions, runtime and service
declarations and a **Committer directives** section. Append every later directive there with its
time. An instruction to remediate unattended on a named delivery target settles ordinary local
planning and execution authority without a separate wording requirement. Apply the conditional
approval and evidence boundaries in `guides/run-authority.md`.

## Check for an intentionally vulnerable training app

Before C1, look for these signals and record each one found, with its source:

| Signal | Examples |
| --- | --- |
| Project identity | Repository, package name or README describing a deliberately insecure app: NodeGoat, Juice Shop, DVWA, WebGoat, bWAPP, Mutillidae, "vulnerable by design", "for security training" |
| Manifest notes | Manifest comments naming an insecure component, or old versions pinned with a note explaining why |
| Teaching content | Tutorial pages, OWASP Top 10 lesson routes, solution or hint folders, challenge or scoreboard code |
| Tests that assert insecurity | Tests that pass only while a vulnerability works |
| Licence or disclaimer | "Do not deploy", "intentionally vulnerable" |

When the committer requests remediation, **repair intentionally vulnerable findings in the
requested phase by default**. Record this decision at C1 in the plan and context, with any
explicit preservation exceptions. A source lab's training pins and expected findings describe
its benchmark. Retire them on the named remediation fork in dedicated, reviewed items. Keep the
reference lab intact. If the actual delivery target or an applicable preservation rule remains
ambiguous after verification, hold the affected item and request the missing decision.

Use `playbooks/teaching-scenario-retirement.md` for exact pins, taught application behavior,
fixture checks, and generated expectations. Keep dependency and code work scoped to their
requested phases. Record incidental code improvements caused by a dependency fix in the
carry-forward list for the later Code Scan.

## Prepare the program questions for C1

Record C1 only after the starting audit has run, or supplied findings are validated, and the
counts below are recorded, so the committer answers with the findings in hand. Open the C1
message with the starting audit's counts: records, dependency paths, each split by production and development, distinct
advisories and advisory occurrences. Resolve scope under
`guides/checkpoints.md` and authority under `guides/run-authority.md` when it applies. Record decisions already settled by the request or the run defaults.
Ask the remaining applicable questions together, with recommended answers, and record the
decisions in the plan and context:

| Question | Why it matters |
| --- | --- |
| Are any teaching scenarios explicitly preserved? | Unlisted in-scope scenarios are repaired on the delivery target. |
| Which removals and replacements of dev tooling, tests and process supervisors are acceptable? | A removal can make planned upgrades redundant |
| Are runtime and service majors (runtime, database, driver) acceptable? | Many current fixes require a newer runtime |
| Are reviewed overrides acceptable? Is a reachability-justified "not affected" exception acceptable? | They decide the route for abandoned transitive dependencies |
| Will drafts merge in order, or is a combined branch the deliverable? | It decides whether an item with several unmerged prerequisites can be its own draft |
| Does a code-scan phase follow? | Dependency items then neither fix nor preserve application code beyond their route |
| What exactly may be published (C5), in the committer's own sentence? | Without it every draft stays local |

## Find the inputs

1. Use the findings path in the committer's prompt, or the starting audit made above. If neither
   exists, look for the newest `.zazzles/ephemeral/*/audit-start/findings.json`. Evidence supplied at another
   path or file name is accepted as is: record its actual path and never move or rename it. If the
   selected file is missing, ask for a corrected path. If there is no default file and no `audit` command, ask for a Dependency Audit
   findings file.
2. Parse the document as JSON and require `schema` to be `zazzles.audit/v1`. Stop intake on an
   unreadable file, invalid JSON or an unknown schema. Report the reason and the expected format.
3. If the top-level `remediation` object references a companion, resolve its `path` relative to
   the findings directory. Require a regular file within that directory after resolving symlinks.
   Compare the original bytes with `sha256` and require the companion's schema to match the
   declared supported `zazzles.audit.remediation/v1` identifier. Record missing, unsafe, invalid
   or mismatched evidence at C1 and leave those facts unverified. Where the findings legitimately
   omit a companion, use the findings and repository evidence that are available.
4. Read `.zazzles/config.json` per Settings in `guides/checkpoints.md` and surface invalid values as
   open questions. Capture build and test commands in order from settings, target rules, manifest
   scripts and the C2 reply. Capture commands as plan evidence during planning.

## Start the run

Use a committer-supplied run ID verbatim. Otherwise create the next available
`.zazzles/runs/<YYYY-MM-DD>-<n>/` using the local date and a positive integer, and use the
directory's name as the run ID. Create `.zazzles/runs/.gitignore` if absent, with
`*` and `!.gitignore` on separate lines. Copy the original input to
`.zazzles/runs/<run-id>/findings.json`. Record the supplied path, schema, generation time, audit
scope and findings revision alongside the current target revision in `.zazzles/runs/<run-id>/plan.md`
using `templates/plan.md`. Keep a byte-for-byte copy of the verified companion at the same
relative path beside the saved findings. Record the input and companion digests and verification
state. Keep any raw evidence references with their provenance. Reject paths outside the
applicable input or run directory and paths that would overwrite a run artifact.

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
  chooses a re-audit, keep the original dependency scope and supported project selection, with
  `--no-input` and a fresh output directory under `.zazzles/ephemeral/` as
  `playbooks/audit-evidence.md` describes. When the original covered other ecosystems, use
  `--ecosystems` to limit the refresh to the selected npm and pnpm ecosystems and record that
  option change. Preserve the original digest, findings and unsupported coverage entries. Repeat
  freshness and triage on the refreshed supported results, then ask C1 again for any unsettled
  questions, and report any changed selection, failure or partial re-audit at C1.

## Record tools, counts and intentional choices

- **Tool versions.** Record the package-manager and runtime versions the project pins, the ones
  its CI and container files use, and the ones available to this run. When they differ, or there
  is no pin, state which versions the run uses and what that leaves unverified. A package manager
  much newer than the project's may rewrite the lockfile's format. Every preview reports any
  change of lockfile format or version, and such a change is collateral that must be predicted in
  the specification like any other.
- **Counts.** Use only counts you can recompute from the records, each with its unit: records,
  record and member pairs, installed copies, distinct advisories, advisory occurrences, and the
  native tool's own entries. Do not carry over a total whose unit the report does not define.
  Split records and dependency paths by production and development for the C1 message.
- **Intentional choices.** Look in the manifests, their comments, override notes and the
  repository's documentation for dependencies kept on purpose, for example a version pinned for
  compatibility, a demonstration or a test of old behavior. List them at C1 with the evidence.
  The objective and the training-app decision decide whether they are remediated. Do not edit
  documentation that describes them unless a work item says so.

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
