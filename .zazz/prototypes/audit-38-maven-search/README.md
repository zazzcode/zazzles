# Prototype: the search for the upgrade steps of a Maven project

**Kept on the branch `audit-38-maven-search-prototype` on 2026-12-28, by the owner's word. Not product code, not
reviewed, and never to be merged as it stands.** The Java work is paused: release 1.0.0 ships no Java support. This
folder keeps the one implementation of the Maven upgrade search, so that the work can start again from it.

## What it is

One Go module of its own, `example.test/resolver`. The repository's Go commands do not build or test it, because it
has its own `go.mod` and stands under a directory whose name begins with a dot.

| Folder | What it has | On `stage` |
|---|---|---|
| `maven/`, `mavenproject/`, `mavenorder/`, `cyclonedx/`, `inventory/` | The Maven resolver and what Audit 37 took from it | Yes, moved to `audit/internal/`. The copies here are of 2026-12-26 and can be older than `stage` |
| `mavenplan/`, `cmd/mavenplan/` | **The plan search in two parts.** It is the source of the plan on the page made by hand for verademo, and of the measured rules of the Java proposal | No. It exists only here |
| `mavenversion/`, `osvfacts/`, `cmd/mavenaudit/` | Version facts of a Maven package, advisory facts, and a command for trials | No |
| `NOTES.md`, `MOVE.md`, `37b-maven-resolver.md` | The notes of the session that built it, and what moves where for the slices of Audit 38 | No |

## State

- Copied without a change from the session's local folder, except one path of a person's home directory in `MOVE.md`,
  which is now `<container>/`.
- `go test ./...` in this folder passed on 2026-12-28, with no network: ten packages.
- The saved Maven Central documents under `maven/testdata/` are of the kind that `stage` already holds under
  `audit/internal/parse/maven/testdata/`.
- Four independent reviews of the plan pages that rest on this code each found a flaw of a new kind. Read the
  [Java proposal](../../proposals/audit-java-remediation-plan.md#what-exists-and-what-it-has-shown) before trusting a
  result.

## How to start again

1. Read the section "Paused on 2026-12-28" of the Java initiative,
   `.zazz/specifications/initiatives/java-dependency-audit/index.md`. It comes to `stage` with pull request #874, as
   does the page named in step 3.
2. Read `MOVE.md`: it says which package goes to which slice of Audit 38.
3. By then the series `audit-remediation-planner` has a record for a plan. Write the Java search so that it gives rows
   of that record, and not a record of its own
   (`.zazz/specifications/initiatives/audit-remediation-planner/java-requirements.md`, "How Java joins later").

## What is not here

The saved outputs of the measurements are large and stay outside the repository, on the machine of the session that
made them: `<container>/_test-findings/audit-38-cases/` (56 MB), `audit-38-plan-measurements/` and
`audit-38-measure-0.2a/` (1.3 GB).
