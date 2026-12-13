# Python remediation adapter

## Scope

Implement the Python part of the [shared plan](ecosystem-plan.md) in Agent.
Start with fully pinned requirements and uv. Qualify each additional resolver
independently. Follow [Audit input selection](../../../../docs/audit/how-it-works.md#python-audits).
Report read-only coverage while an adapter is unqualified.

## Read-only preview

The Agent CLI and intake package own `coverage REPOSITORY REVISION BUNDLE`.
For each all or production capture, inventory committed Python inputs,
replay the saved bundle through the public Audit interface and check the
revision and scope. Bind successful passes to the exact raw source bytes.
Retain independent observations and explain absent, unpinned, failed,
skipped or changed inputs. Reject an invalid replay or mismatched revision.
This diagnostic cannot satisfy the signed adapter contract below.

Exercise `TestReadOnlyPythonCoverage` against the CLI and installed launcher.
Include a successful pin with an include, an unpinned companion, a failed
pass, a stale revision and a changed source. Check that neither success
nor partial coverage grants qualification. Recheck the signed journey.

## Deterministic contract

- Bind each project, interpreter and platform, manager version, lock producer,
  included files, constraints, hashes, extras, markers and active groups.
  Preserve raw package names alongside normalized distribution identities.
  Use Python version semantics including pre-releases and local versions.
- Map each expected input to a supported capture or explicit gap. Track
  companion requirements skipped when a lock takes precedence. Coverage of
  active pins is limited to listed packages. Require an independently resolved
  installed tree before reasoning about missing transitives.
- For requirements, change the controlling input and regenerate pinned,
  hashed outputs with the project's compiler. For uv, propose a targeted
  lock update then verify a locked sync in an empty environment. Other lock
  producers need their own tested update and install commands. Never edit a
  generated lock manually or infer a producer from pylock.toml alone.
- Bind artifact digests and approved origins. Treat unapproved indexes,
  editable or mutable inputs, deferred builds and unsupported markers as holds.
  Isolate build backends and hooks. Reconcile each installed distribution
  with its active lock and record missing and unexpected versions.

## Acceptance tests

1. Start red on a clean pinned input with a vulnerable transitive dependency.
   Prove an unchanged control retains the association. After a scoped update,
   verify the installed replacement, dependency consistency, nonempty application
   tests, one failure control and fresh Audit evidence per environment.
2. Cover a local include, include cycle, missing hash, marker changing across
   interpreters, extra, development group and normalized-name collision. Refuse
   ambiguous or incomplete input without a partial success claim.
3. Exercise uv.lock, poetry.lock, Pipfile.lock, pdm.lock and pylock.toml captures.
   Preserve Pipfile development attribution and the TOML production fallback.
   Prove a development-only TOML dependency reported as production cannot
   establish installed runtime membership without a deployed group inventory.
   Wrong manager, unknown groups or unavailable platforms must remain visible.
4. Run a real authorized Python app with both runtime and development installs.
   Compare native and targeted trials when available. Recheck on the integrated
   commit. Require installed launcher replay, recovery and independent review
   before enabling each supported combination.

## Observed Python source digests

Extend the read-only preview in one layer on the recommendation diagnostic.
The Agent contributor owns intake and CLI tests. The lead owns guidance,
installed replay and review. Use the existing replay validation and pass
order. Report each captured raw input in `projects[].passes[].raw_sources`
with its repository-relative `path` and `sha256`, including shared includes,
constraints and captured lock bytes. Keep observations with their pass
because a path can occur in several passes. Omit the field when there is
no raw source. Never substitute a normalized requirements snapshot, a
working file or the Git digest for a missing observation.

Start with a failing CLI test. Compare raw bytes with a distinct normalized
snapshot, a changed committed input and an untracked generated file.
Replay after changing the working file. Retain each original digest, positive
observation and hold. Reject altered or missing evidence. Verify strict
exit 2 and unchanged diagnostic JSON for the held case through an installed
launcher. Repeat both scopes, Composer and the signed journey before
independent review. Preserve the qualification boundary throughout.

A future compiler receipt needs an independently trusted issuer and a
binding over the revision, included sources, compiler, options, environment,
outputs and scopes. Hold generated pins until that contract is authenticated.

## Implementation and review change log

- December 12, 2026. A generated requirements file and its normalized
  detector input had different hashes. Added per-pass observations and
  replay checks so a reviewer can compare compiler output directly.
