# A local OSV database for signed remediation runs

**Under consideration · 2026-12-22 · Dependency Audit and Remediation Agent**

## Decision requested

Decide how, or whether, the Agent's signed remediation runs get advisory evidence they can stand
on. Nothing is built until the owner decides. The owner parked this decision on 2026-12-22,
separately from finishing Audit: Audit's work does not depend on it.

The question came from the Yarn samples (#407, spec 24). Their Agent runs (spec 24 slice 2) halted
on condition 6: a signed run cannot bind a frozen advisory feed to a real capture without a product
change. The Yarn samples themselves are captured and published without it.

### Options side by side

| Option | What changes | What a signed run proves | Main cost | Detector re-runnable later? |
| --- | --- | --- | --- | --- |
| **1. Accept live-feed evidence** ([details](#accept-live-feed-before-predicate-evidence)) | The Agent accepts Audit's existing `+before_predicate` basis and records it in the signed result. No database | A fix moved each copy outside the range the baseline recorded, with the same detector version on both sides | An Agent policy change; feed drift between passes holds the run instead of clearing it | No: saved outputs can be replayed and the signatures checked |
| **2. Build the local database, receipts A** ([design](#proposed-design-if-built)) | Audit runs OSV-Scanner offline against a pinned snapshot and writes its own receipts; declared receipts stay for other detectors | Both sides read the same named data (`+frozen_source`) for OSV-Scanner projects | 38 to 42 counted files; 215 MiB snapshots, copies and memory | Yes, while the snapshot is kept |
| **3. Build the local database, receipts B** | As option 2, and declared receipts are removed | As option 2; npm, pnpm, pip-audit and Composer signed runs are refused until each has a frozen route | Option 2's cost plus a frozen route per detector | Yes, while the snapshot is kept |
| **4. Unsigned rehearsals** ([details](#unsigned-rehearsals)) | Nothing | Nothing is signed: the workflow is shown, not a clearing | None | Not applicable |
| **5. Defer** | Nothing | Signed runs stay on the synthetic journeys | None now | Not applicable |

### Recommendation

The lead recommends deciding between option 1 and option 2, and deferring that decision (option 5)
until a user needs signed proof on a real application. Option 1 is the cheapest and is enough for
an internal rehearsal; option 2 is needed only if a third party must be able to re-run the detector
and get the same answer.

## Why a frozen feed helps a signed run

A signed run is a before-and-after proof: "this commit cleared advisory X". Four keys (lead,
reviewer, owner and verifier) sign it, and a verifier checks it later.

**The false "cleared" case is already limited.** Audit's comparison never clears an advisory that
the feed stops reporting at the same version (`feed_omission_same_version`). On a live feed it
clears only on its weaker `+before_predicate` basis: the version changed, the new version is
outside the range the baseline recorded, it is not a prerelease, the same detector version ran on
both sides and no other copy reports a range that still covers it (spec 15, the "Cleared" rule;
`audit/internal/compare/decide.go`). A new advisory published between the passes shows as a `new`
row and an advisory withdrawn at an unchanged version as an inconclusive one; both hold the run.

**Why a signed run stops today.** The Agent requires the comparison's `source` coverage dimension
to be complete (`agent/internal/comparison/comparison.go`). Audit marks it complete only when both
sides prove the same content-addressed feed snapshot (`audit/internal/compare/coverage.go` and
`bind.go` in the same directory). Nothing produces that proof for a real capture.

**What a frozen feed adds** is reproducibility and a proven data source:

- **The same data on both sides.** Baseline and trials read one named snapshot, so a clear rests
  on `+frozen_source` instead of the weaker live-feed basis, and feed drift cannot hold the run.
- **A re-run gives the same answer.** Weeks later, live answers differ. With the kept snapshot, a
  verifier can run the detector again.
- **Everyone can see what data was used.** A pinned copy is named by its SHA-256, and each detector
  pass gets a receipt: this lockfile, these arguments, this database, this output.

"Frozen" means one feed for the whole run, downloaded fresh when the run starts. It does not mean
old data. Ordinary Audit scans stay live; a frozen feed is only for signed Agent runs, and for any
user who wants a reproducible comparison.

## What exists today

The Agent already checks frozen evidence: `init` and the comparison require a fixture name and
SHA-256, and one receipt per detector pass whose response digest equals the saved output. Audit
does not produce that evidence:

- Audit hashes a declared fixture file, then drops the path (`audit/cli/compare_capture.go`).
  Nothing passes it to the detector.
- OSV-Scanner always queries the live OSV API.
- Receipts are declared by the operator before the run. Only tests write them: four Agent journey
  tests (`agent/cli/journey_test.go`, `outcome_test.go`, `trials_test.go` and
  `yarn_journey_test.go`), each with a fake detector output and an invented request digest.

An operator could wrap OSV-Scanner to read a local database and write receipts by hand. Those
receipts would be made up, and nothing would tie the fixture to what the detector read, so that
workaround was rejected.

**The Agent guide asks for what the product cannot do.** [Running a
remediation](../../docs/agent/running-a-remediation.md#capture-and-inspect-the-baseline) tells
operators to record the frozen fixture and receipts for the saved detector responses and to point
the detector at the frozen source. Audit cannot do either today. The guide needs a caveat
whichever way the decision goes (see [Follow-ups](#follow-ups)).

## Measured on 2026-12-22

| Fact | Measurement |
| --- | --- |
| Offline mode | OSV-Scanner 2.7.1 has `--offline` and `--offline-vulnerabilities`. The database path flag, `--local-db-path`, works but is hidden from `--help`, so a frozen pass must require the tested version exactly. |
| Layout | One zip per OSV ecosystem: `<path>/osv-scalibr/<Ecosystem>/all.zip` (for example `npm`, `PyPI`, `Packagist`). |
| Downloads | None unless `--download-offline-databases` is passed. A missing ecosystem fails with exit 127 and no live fallback, which Audit already treats as a failed pass. |
| Writes | The scanner creates a folder inside the database path on every scan, so it must get a private copy, not a shared snapshot. |
| Determinism | Two runs gave byte-identical output. The output holds the absolute lockfile path, so a request digest must leave scratch paths out. |
| npm size | 225,477,328 bytes (215 MiB): 8,397 GHSA advisories and 226,318 malicious-package entries. It grows about 0.14 MiB a day. Audit's fixture file limit is 256 MiB, which leaves about 41 MiB of headroom: under a year of growth. |
| Other sizes | PyPI about 37 MiB, Packagist about 11 MiB. |
| Memory | About 605 MiB (634 MB) for a one-package lockfile, because the scanner parses every entry. This counts against the memory guard of guarded runs (spec 24, halt 4). |
| History | OSV keeps old versions of an export for about 7 days, downloadable by generation. After that, only a kept copy can reproduce a run. |
| Test data | A 379-byte invented `npm/all.zip` with one invented advisory works with the real scanner, so tests need no real feed. |

NVD, EPSS and KEV do not need freezing. The Agent's checks read only the detector passes. The one
enrichment value the comparison uses, the severity band, is taken as the stronger of the two sides,
so drift can only add a row, never drop one; and the Agent guide already captures with `--offline`.

## Proposed design (if built)

1. **The fixture is a directory** of `<Ecosystem>/all.zip` files. Its digest is the SHA-256 of the
   sorted lines `<sha256>  <path>`, which anyone can recompute with standard tools. Links, hidden
   names and any directory inside the target are refused.
2. **Audit copies each needed zip into its own scratch directory for each pass**, checking the hash
   while it copies, then runs OSV-Scanner offline against that copy. Shared snapshots stay
   read-only, and there is no gap between hashing the file and the scanner reading it. The copy is
   deleted with the scratch directory when the pass ends.
3. **Audit writes the receipts.** For each successful pass it records the request (tool, version,
   project, scope, arguments with placeholders for scratch paths, input and database digests), its
   SHA-256, the digest of the saved output and the observed fixture digest. Project and scope keep
   two identical lockfiles from producing the same request. Replay with `ingest --raw` reads the
   saved capture and needs no database.
4. **Only OSV-Scanner passes can be frozen**: Yarn (the npm database) and Python lockfiles (PyPI).
   `npm audit`, `pnpm audit`, `pip-audit` and `composer audit` query live sources and have no
   offline mode.

"Offline" here is OSV-Scanner's own `--offline` flags. Audit does not cut the detector's network:
it gives the detector a scrubbed environment and a private home directory
(`audit/internal/run/python_tool.go`), not a network sandbox. A pass that tried to reach the
network would rely on the flags, and on the measured exit 127 for a missing ecosystem, to fail.

### Receipts: a policy fork

The Agent's main signed journey uses npm with receipts the operator declares. Either policy keeps
the synthetic journeys working; neither lets a real npm, pnpm, pip-audit or Composer signed run
through honestly, because nobody can write honest receipts for a live detector. Such a run hits the
same halt 6 under both.

- **(A) Keep declared receipts for passes that cannot be frozen**, and require Audit-written
  receipts for OSV-Scanner passes. The synthetic journeys keep passing unchanged. Declared receipts
  for other detectors stay under the same "signed" label even though they are as made up as the
  hand-written OSV-Scanner receipts rejected above.
  - **(A′) A, recording the receipt origin.** The signed result records, for each pass, whether
    its receipt was declared or written by Audit, so a reader can tell the two apart.
- **(B) Remove declared receipts.** npm, pnpm, pip-audit and Composer signed runs could not reach
  `init` until each gets a frozen route. For npm, pnpm and Composer that route would be
  OSV-Scanner reading `package-lock.json`, `pnpm-lock.yaml` and `composer.lock` against the npm
  and Packagist databases, which changes those projects' detector and so their findings. That
  route was not measured on 2026-12-22. No route is proposed for `pip-audit`.

### Versions and size

`candidate_evaluation_version` does not change. The comparison-context schema changes in place
under the pre-1.0 rule (a fixture directory replaces the fixture file), and saved captures need a
rescan to prove a frozen source. The change is estimated at 38 to 42 counted files in one PR,
because Audit and the Agent share the schema and the journey tests. That is under the 50-file
warning threshold of the [PR slice rules](../standards/pr-slices.md) (the cap is 75), so it fits
one PR.

## Where the database lives

| Place | Holds the database? | Why |
| --- | --- | --- |
| The target application's repository | **Never** | It is not application code. A remediation commit changes only manifests and lockfiles, and the target already carries the remediation framework's skills and Markdown files; it must not grow further. |
| The zazzles repository | No | It changes hourly and is hundreds of MiB. Only the tiny invented test database goes in test data. |
| The zazzles installation, or team storage | **Yes, the snapshot store** | One copy per digest, shared by every run that uses it, as OSV-Scanner caches its own downloads. |
| The run's private work directory | **References only** | The Agent guide already keeps each run's captures there, outside the project. A run records its snapshot's digest with its retained artifacts; during a pass it holds a scratch copy that is deleted afterwards. |

The owner confirmed this placement on 2026-12-22: the database goes with the Audit and Agent
runtime, not with the application.

### Retention

- **Always kept with the run:** the snapshot digest, the receipts and the saved detector outputs.
  They are small and travel with the run's retained artifacts.
- **Snapshot bytes:** one copy per digest in the snapshot store, referenced by every run that used
  it. Runs never carry their own copy.
- **Who decides how long:** the team that keeps the signed runs (the owner, for zazzles' own
  rehearsals). This proposal sets no period. The store must not prune a snapshot that a run inside
  that period references.
- **What is lost when a snapshot is pruned:** only the ability to re-run the detector against the
  same data. Checking the signed result and replaying the saved outputs with `ingest --raw` need
  no database. Within about 7 days, OSV can still supply the same export by generation.

### Several applications on one installation

A snapshot is per ecosystem, not per application, so one npm snapshot can serve every application
and run. The store keeps each snapshot under its digest (for example `<cache>/osv/<sha256>/`). It
writes the download to a temporary directory, renames it into place and never changes it again,
so concurrent runs can share it safely. Within one run, the baseline and every trial read the same
snapshot; different runs may use different ones, and each records the digest it used.

### CI/CD

Ordinary Audit scans in CI stay live and need no database. A signed run in CI:

1. Downloads the snapshot, or restores it from the CI cache by digest, into a directory outside the
   checkout.
2. Runs every detector pass with OSV-Scanner's offline flags against it.
3. Keeps the digest, receipts and saved outputs as the run's artifacts, and the snapshot in team
   storage or the CI cache under its digest for as long as the team's retention says. Plan for
   about 215 MiB per npm snapshot against the CI cache and storage limits.

## Concerns raised

The owner questioned on 2026-12-22 whether this path will work and whether it is the only way
forward. It is not the only way (see the [options](#options-side-by-side)), and it is not needed to
finish Audit. The open concerns are:

- **Storage.** About 215 MiB per npm snapshot kept. A team that keeps one snapshot per day of
  signed runs keeps about 215 MiB a day until it prunes.
- **Copies per pass.** Design step 2 copies each zip for each pass, so a baseline and N trials copy
  about 215 MiB N+1 times per npm project. Each scan also needs about 605 MiB of memory.
- **Coverage.** Only OSV-Scanner passes can be frozen, so npm, pnpm, pip-audit and Composer signed
  runs keep declared receipts under option A and are refused under option B.
- **Tool coupling.** The database path flag is undocumented, so a frozen pass is tied to one
  OSV-Scanner version and needs a check on each upgrade.

## Alternatives

### Accept live-feed before-predicate evidence

The Agent accepts Audit's existing live-feed `+before_predicate` basis for signed runs and records
the weaker basis in the signed result. Audit already produces that basis; the change is Agent
policy: `init` accepts captures with no frozen fixture, the comparison no longer holds on an
incomplete `source` dimension when every cleared target rests on `+before_predicate` or
`+common_predicate`, and the signed result names the basis of each clear. It needs no database,
and it works for every detector, including npm, pnpm, pip-audit and Composer, because Audit
evaluates the baseline range for Node, Composer and Python versions alike.

Costs:

- The detector cannot be re-run later with the same data; only the saved outputs can be replayed
  and the signatures checked.
- A clear proves less than a frozen one: the after side was checked against the range the baseline
  recorded, not against the same data.
- Feed drift fails closed: a new advisory between the passes holds the run as `new`, and an
  advisory withdrawn at an unchanged version holds it as inconclusive, so a long run may need a
  fresh baseline.
- Both sides must use the same detector version, or the clear is inconclusive.

### Unsigned rehearsals

Run the Agent's unsigned steps (intake, plans, Yarn commands, verify) on the samples without
`finish`. Shows the workflow on real applications but proves no clearing.

### Record and replay

Record the live API answers through a local proxy during the baseline, then replay them for
trials. Avoids the large database but needs a proxy inside Audit's detector environment, and the
recording covers only the packages of that run.

### Defer

Keep signed runs to the synthetic journeys until a user needs signed proof on a real application.

## Follow-ups

- **Agent guide caveat.** [Running a
  remediation](../../docs/agent/running-a-remediation.md#capture-and-inspect-the-baseline) needs a
  caveat that Audit cannot yet bind a frozen fixture or write receipts for a real capture, revised
  to match whatever the decision builds. Not changed in this PR.

## Related

- Spec 24, [Yarn sample applications](../specifications/audit/24-yarn-samples.md) (#407), D-8 and halt 6.
- Spec 15, [bundle comparison](../specifications/audit/15-bundle-comparison.md): the "Cleared"
  rule, frozen evidence and declared receipts.
- [Running a remediation](../../docs/agent/running-a-remediation.md): capture context, retention.
