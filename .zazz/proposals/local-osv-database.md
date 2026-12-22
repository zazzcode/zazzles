# A local OSV database for signed remediation runs

**Under consideration · 2026-12-22 · Dependency Audit and Remediation Agent**

## Decision requested

Decide whether to build a frozen, local OSV database for the Agent's signed remediation runs, and
if so, which of the two receipt policies in [Receipts](#receipts-a-policy-fork) to use. Nothing is
built until the owner decides. The owner parked this decision on 2026-12-22, separately from
finishing Audit: Audit's work does not depend on it.

The question came from the Yarn samples (#407, spec 24). Their Agent runs (spec 24 slice 2) halted
on condition 6: a signed run cannot bind a frozen advisory feed to a real capture without a product
change. The Yarn samples themselves are captured and published without it.

## Why a signed run needs a fixed feed

A signed run is a before-and-after proof: "this commit cleared advisory X". Four keys (lead,
reviewer, owner and verifier) sign it, and a verifier must be able to recompute both sides later
and get the same answer. A live feed breaks that:

- **The feed changes all the time.** OSV adds advisories, revises affected ranges and withdraws
  entries; the npm export is rewritten about every hour. If the baseline is scanned on Monday and
  a trial on Wednesday, a finding can vanish because an advisory was withdrawn, not because the fix
  worked. A false "cleared" is the worst outcome for a security tool. The opposite also happens: a
  fix can appear to add a problem.
- **A verifier re-checks later.** Weeks after the run, live answers differ, so the proof cannot be
  reproduced.
- **Nobody can see what data was used.** A pinned copy is named by its SHA-256, and each detector
  pass gets a receipt: this lockfile, these arguments, this database, this output.

"Frozen" means one feed for the whole run, downloaded fresh when the run starts. It does not mean
old data. Ordinary Audit scans stay live; a frozen feed is only for signed Agent runs, and for any
user who wants a reproducible comparison.

## What exists today

The Agent already checks frozen evidence: `init` and the comparison require a fixture name and
SHA-256, and one receipt per detector pass whose response digest equals the saved output. Audit
does not produce that evidence:

- Audit hashes a declared fixture file, then drops the path. Nothing passes it to the detector.
- OSV-Scanner always queries the live OSV API.
- Receipts are declared by the operator before the run. Only a test writes them, with a fake
  detector output and an invented request digest.

An operator could wrap OSV-Scanner to read a local database and write receipts by hand. Those
receipts would be made up, and nothing would tie the fixture to what the detector read, so that
workaround was rejected.

## Measured on 2026-12-22

| Fact | Measurement |
| --- | --- |
| Offline mode | OSV-Scanner 2.7.1 has `--offline` and `--offline-vulnerabilities`. The database path flag, `--local-db-path`, works but is hidden from `--help`, so a frozen pass must require the tested version exactly. |
| Layout | One zip per OSV ecosystem: `<path>/osv-scalibr/<Ecosystem>/all.zip` (for example `npm`, `PyPI`, `Packagist`). |
| Downloads | None unless `--download-offline-databases` is passed. A missing ecosystem fails with exit 127 and no live fallback, which Audit already treats as a failed pass. |
| Writes | The scanner creates a folder inside the database path on every scan, so it must get a private copy, not a shared snapshot. |
| Determinism | Two runs gave byte-identical output. The output holds the absolute lockfile path, so a request digest must leave scratch paths out. |
| npm size | 225,477,328 bytes (215 MiB): 8,397 GHSA advisories and 226,318 malicious-package entries. It grows about 0.15 MB a day. Audit's fixture file limit is 256 MiB, so the feed needs its own, larger limit. |
| Other sizes | PyPI 39 MB, Packagist 12 MB. |
| Memory | 634 MB for a one-package lockfile, because the scanner parses every entry. This counts against the memory guard. |
| History | OSV keeps old versions of an export for about 7 days, downloadable by generation. After that, only a kept copy can reproduce a run. |
| Test data | A 379-byte invented `npm/all.zip` with one invented advisory works with the real scanner, so tests need no real feed. |

NVD, EPSS and KEV do not need freezing. The Agent's checks read only the detector passes. The one
enrichment value the comparison uses, the severity band, is taken as the stronger of the two sides,
so drift can only add a row, never drop one; and the Agent guide already captures with `--offline`.

## Proposed design

1. **The fixture is a directory** of `<Ecosystem>/all.zip` files. Its digest is the SHA-256 of the
   sorted lines `<sha256>  <path>`, which anyone can recompute with standard tools. Links, hidden
   names and any directory inside the target are refused.
2. **Audit copies each needed zip into its own scratch directory**, checking the hash while it
   copies, then runs OSV-Scanner offline against that copy. Shared snapshots stay read-only, and
   there is no gap between hashing the file and the scanner reading it.
3. **Audit writes the receipts.** For each successful pass it records the request (tool, version,
   project, scope, arguments with placeholders for scratch paths, input and database digests), its
   SHA-256, the digest of the saved output and the observed fixture digest. Project and scope keep
   two identical lockfiles from producing the same request. Replay with `ingest --raw` reads the
   saved capture and needs no database.
4. **Only OSV-Scanner passes can be frozen**: Yarn (the npm database) and Python lockfiles (PyPI).
   `npm audit`, `pnpm audit`, `pip-audit` and `composer audit` query live sources and have no
   offline mode.

### Receipts: a policy fork

The Agent's main signed journey uses npm with receipts the operator declares.

- **(A) Keep declared receipts for passes that cannot be frozen**, and require Audit-written
  receipts for OSV-Scanner passes. Nothing that works today breaks. Recommended.
- **(B) Remove declared receipts.** Signed runs for npm, pnpm, pip-audit and Composer could not
  reach `init` until each gets a frozen route.

### Versions and size

`candidate_evaluation_version` does not change. The comparison-context schema changes in place
under the pre-1.0 rule (a fixture directory replaces the fixture file), and saved captures need a
rescan to prove a frozen source. The change is estimated at 38 to 42 counted files in one PR,
because Audit and the Agent share the schema and the journey tests.

## Where the database lives

| Place | Holds the database? | Why |
| --- | --- | --- |
| The target application's repository | **Never** | It is not application code. A remediation commit changes only manifests and lockfiles, and the target already carries the remediation framework's skills and Markdown files; it must not grow further. |
| The zazzles repository | No | It changes hourly and is hundreds of megabytes. Only the tiny invented test database goes in test data. |
| The zazzles installation | Optionally, as a download cache | Snapshots are stored by digest, as OSV-Scanner caches its own downloads. |
| The run's private work directory | **Yes** | The Agent guide already keeps each run's captures there, outside the project. The database is part of that run's evidence and is kept with its retained artifacts. |

The owner confirmed this placement on 2026-12-22: the database goes with the Audit and Agent
runtime, not with the application.

### Several applications on one installation

A snapshot is per ecosystem, not per application, so one npm snapshot can serve every application
and run. The cache stores each snapshot under its digest (for example `<cache>/osv/<sha256>/`). It
writes the download to a temporary directory, renames it into place and never changes it again,
so concurrent runs can share it safely. Within one run, the baseline and every trial read the same
snapshot; different runs may use different ones, and each records the digest it used. Pruning must
not remove a snapshot a retained run still needs.

### CI/CD

Ordinary Audit scans in CI stay live and need no database. A signed run in CI:

1. Downloads the snapshot, or restores it from the CI cache by digest, into a directory outside the
   checkout.
2. Runs every detector pass offline against it. The detector has no network during frozen passes.
3. Keeps the receipts and the snapshot, or a durable reference to it in team storage, as the run's
   artifacts. Plan for about 215 MiB per npm snapshot against the CI cache and artifact limits.

Because OSV keeps old exports for only about 7 days, a verifier can re-download a run's exact
snapshot only within that week. After that, the kept copy is the only way to reproduce the run.

## Concerns raised

The owner questioned on 2026-12-22 whether this path will work and whether it is the only way
forward. It is not needed to finish Audit. The open concerns are:

- **Size and cost.** Every signed npm run keeps about 215 MiB, and each scan needs about 634 MB of
  memory.
- **Coverage.** Only OSV-Scanner passes can be frozen, so npm, pnpm, pip-audit and Composer signed
  runs keep declared receipts under option A.
- **Tool coupling.** The database path flag is undocumented, so a frozen pass is tied to one
  OSV-Scanner version and needs a check on each upgrade.

## Alternatives

- **Unsigned rehearsals.** Run the Agent's unsigned steps (intake, plans, Yarn commands, verify) on
  the samples without `finish`. Shows the workflow on real applications but proves no clearing.
- **Record and replay** the live API answers through a local proxy during the baseline, then
  replay them for trials. Avoids the large database but needs a proxy inside Audit's confined
  detector environment, and the recording covers only the packages of that run.
- **Defer.** Keep signed runs to the synthetic journeys until a user needs signed proof on a real
  application.

## Related

- Spec 24, [Yarn sample applications](../specifications/audit/24-yarn-samples.md) (#407), D-8 and halt 6.
- Spec 15, [bundle comparison](../specifications/audit/15-bundle-comparison.md): frozen evidence
  and declared receipts.
- [Running a remediation](../../docs/agent/running-a-remediation.md): capture context, retention.
