# Dependency Audit 04: PHP (`composer audit`) — Deliverable Specification

**Worktree / branch:** `audit-mvp`, branch `audit-04-php`, in the existing Audit stack.
It starts at the published `audit-03-python` tip while PR #62 is open, or at the fetched
`origin/stage` tip once PR #62 has merged.
**Feature:** Dependency Audit (`audit/`)
**Milestone:** [Dependency Audit series](README.md), specification 04 of 5
**Deliverable:** `composer audit` support in `audit run`, `audit ingest` and `audit tools`
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** one branch per deliverable in the Audit stack, in the same worktree
**Review artifact:** one draft PR into `audit-03-python` while PR #62 is open, or into `stage`
after PR #62 merges
**Approved review shape:** one PR
**Decomposition rationale:** Composer audits its own lockfile without installing anything, and the
lockfile marks development packages, so this is a small, separate review from Python's harder rules.
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-11-28
**Shared run log:** `.zazz/ephemeral/dependency-audit-run-log.md` (section `04 PHP`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent working alone
**Companion skills for implementation:** `spec-driven`, `doc-check`, `gh-stack`

---

## 0. Capability

`audit` audits PHP projects that have a `composer.lock`, with the user's installed `composer`. It
runs `composer audit` against the lockfile for all packages and for production packages only, reads
installed versions and the development split from `composer.lock`, and records every vulnerable
package, and every package its maintainers have marked abandoned, in the same `zazzles.audit/v1`
findings file and HTML report. A `composer.json` with no lockfile is recorded `no_lockfile`.
`audit tools` reports `composer` like the other tools.

---

## 1. Required Reading For The Implementor

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [Series index](README.md) — the shared rules, and [where OSV is used](README.md#where-osv-is-used)
  for PHP.

### 1.c Prior Specifications In This Delivery Effort

- [01 npm and pnpm](01-node.md) — read all of it. This specification reuses its model, invariants 2
  to 7, exit codes, `--out` rule, report and tool check, changing them only where §2 and §4 say so.
- [02 advisory enrichment](02-enrichment.md#d-8--fill-missing-fix-targets-from-osv-or-nvd) — fix sources
  and evidence replay.
- [03 Python](03-python.md#d-9--which-tool-audits-which-file) — snapshot, partial coverage, and raw
  replay boundaries to follow.

### 1.d Standards

The same as [01 §1.d](01-node.md#1d-standards).

### 1.e Existing Code References

- `audit/internal/parse/npm/` and its `lockfile.go` (from 01) — reader and lockfile-version pattern.
- `audit/internal/run/` (from 01) — detection, tool check and execution to extend.

### 1.f Project Orientation

As [01 §1.f](01-node.md#1f-project-orientation).

---

## 2. Invariants

### INVARIANT 1 — The target is never changed

`audit` invokes only Composer version and audit help probes, and the locked all-packages and
production audits confirmed in phase 1. The candidate command is
`composer audit --locked --format=json --no-interaction --no-plugins --no-scripts`, with
`--no-dev` for the production pass. Use direct execution. Run the probes in a neutral directory
with plugins and scripts disabled, and the audits in a private snapshot with validated
`composer.json` and `composer.lock` only. Run-owned Composer home, cache, and temporary paths
stay outside the target. Keep project and registry credentials and inherited `COMPOSER_*`
settings out of the child environment.

Validate both input files before invoking Composer. Reject symlink escapes and nonregular inputs.
The snapshot contains no target code, `vendor/`, or authentication files. Store the exact reviewed
input bytes and both tool outcomes in the raw evidence. Project policy or repository configuration
that can suppress required coverage, redirect a query to an unapproved source, or require separate
credentials is unsupported until phase 1 verifies a safe configuration. Preserve the reason.

Confirm exact arguments, exit semantics, and stdout and stderr shapes against an authorized,
patched Composer release before implementation. Use the [Composer CLI reference](https://getcomposer.org/doc/03-cli.md#audit),
[plugin rules](https://getcomposer.org/doc/articles/plugins.md#using-plugins), and
[Composer 2.11.3 release notes](https://getcomposer.org/changelog/2.11.3) as phase 1 inputs.

### INVARIANTs 2 to 7

As in [01 §2](01-node.md#2-invariants).

---

## 3. Scope

### Approved Review Shape

One PR. Stop for Deliverable Owner sign-off if a different shape is needed.

### Strict Scope Constraint

Code changes live under `audit/`. Documentation changes are limited to the files below.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `audit/internal/parse/composer/` (`composer.go`, `lockfile.go`, tests) | New | `composer audit` JSON reader; versions and dev split from `composer.lock` |
| `audit/internal/run/` (`composer.go`, `detect.go`, `tools.go`, tests) | New / Modified | Lockfile detection, tool check, execution |
| `audit/internal/model/` | Modified | PHP ecosystem value and the optional `abandoned` library field (§4 D-3) |
| `audit/internal/report/` | Modified | Abandonment-only records in validation, HTML and summary, separate from advisory counts |
| `audit/internal/enrich/` | Modified | Packagist advisory source matching and safe handling of abandonment-only rows |
| `audit/cli/` | Modified | Composer ingest flags and explicit upstream attribution in exported reports |
| `docs/samples/` | Modified | Published Audit reports, matching Scan links, upstream provenance and coverage |
| `audit/testdata/composer/` | New | Captured outputs and lockfiles |
| `audit/testdata/golden/vuln-symfony.findings.json` | New | Normalized Symfony findings |
| `.zazz/specifications/audit/04-php.md` | Modified | Implementation contract and change log |
| `README.md`, `audit/README.md`, `docs/README.md`, `docs/audit/README.md` | Modified | PHP support status, PHP-only quick start, and links to workflow and setup |
| `docs/audit/how-it-works.md`, `docs/audit/findings-schema.md` | Modified | Composer tool and input boundaries, coverage, replay, and the `abandoned` field |
| `docs/audit/rules.md` | Modified | The PHP section (D-7) |
| `docs/audit/install-tools.md` | Modified | The PHP and `composer` section (D-7) |
| `.zazz/project/implementation-plan.md`, `.zazz/specifications/spec-index.md`, `.zazz/specifications/audit/README.md` | Modified | State |

### Out Of Scope

- Projects with no `composer.lock`; they are recorded `no_lockfile`, never resolved.
- Composer's own ignore settings beyond what `composer audit` already applies.
- Python (specification 03), SARIF, anything under `agent/`.

---

## 4. Decisions

### D-1 — Development split from the lockfile, difference as cross-check

**Decision.** A library listed under `packages-dev` in `composer.lock` is `dev`; under `packages` it
is `prod`. The all-packages and `--no-dev` results are also compared as in
[01 D-2](01-node.md#d-2--scope-comes-from-paired-evidence), and a
disagreement marks coverage incomplete, adds a `limits` entry, and keeps the lockfile label
on records supported by the available evidence.
**Why.** The lockfile states the split directly and exactly; the difference catches a lockfile and
audit result that do not match.

### D-2 — Installed versions from `composer.lock`

**Decision.** Read only the `name` and `version` of each entry in `packages` and `packages-dev`. A
version that starts with `v` is recorded as written and compared without the `v`.
**Why.** `composer audit` names the affected range, and the plan needs the installed version.

### D-3 — Abandoned packages are recorded, not counted as vulnerabilities

**Decision.** Each package in the output's `abandoned` map gets an `abandoned` object on
its library record, whether or not it has advisories. Include `replacement` only when Composer
names one. An empty object represents a reported abandoned package with no known replacement.
An omitted `abandoned` field carries no abandonment evidence. A package with no advisories
appears under **Abandoned packages**, using the shared **Publisher status** label and
**Abandoned** as the reported status. Exclude it from advisory counts, ranking, and the advisory
gate. The field is optional and additive, so the schema stays `zazzles.audit/v1`.
**Why.** A publisher abandonment report is relevant to replacement planning even if
no vulnerability advisory applies.

### D-4 — Severity and identifiers

**Decision.** Copy each advisory's `advisoryId`, `cve` and every `sources[].remoteId` (such as a
GHSA) into `ids`, `title`, `link` as `url`, `affectedVersions` as `affected`, and `severity` when
present, else `unknown`.
**Decision.** Apply [Audit 02 advisory enrichment](02-enrichment.md#d-1--osv-and-nvd-together-not-nvd-alone)
to PHP advisories through the existing OSV API client. Look up public advisory IDs and preserve
Composer's evidence separately. Match OSV affected data to the exact `Packagist` ecosystem and
canonical Composer package name before using it as package evidence. Keep an OSV status for
missing or failed lookups. Preserve the existing offline behavior. The OSV-Scanner executable
is not part of the Composer audit or enrichment path.
**Why.** The ecosystem and package checks keep an advisory alias from supplying facts about a
different package. The shared client keeps evidence from each source reproducible.

### D-5 — Fix target is not stated by Composer

**Decision.** `composer audit` does not name a fixed version. Record `fix: {available: false,
change: "unknown"}` with every advisory ID in `fix.unresolved`
([01 D-7](01-node.md#d-7--fix-target-and-change-size-only-when-exact)). Treat an affected
range as affected evidence. Advisory enrichment can fill a target from an explicit OSV
`fixed` event for a matching Packagist package and affected installed release, with the source
and affected release line preserved. Leave unverified
version ordering or range applicability unresolved.
**Why.** Guessing the next release from a range would be wrong as often as right.

### D-6 — Install hint for `composer`

**Decision.** Add this row to [01 D-11](01-node.md#d-11--install-hints-are-printed-never-run)'s
table: macOS `brew install composer`; Linux the distribution's `composer` package (for example
`sudo apt install composer`); anywhere, the instructions at `https://getcomposer.org/download/`,
linked rather than copied, because that page's installer checks a signature that changes. In CI, the
common PHP setup actions install Composer. `audit` prints these and never runs them.
Each hint ends with the install guide's path, as in 01 D-11.
**Why.** Composer's own installer is a download-and-run script, which the hint must not ask the user
to pipe into a shell.

### D-7 — PHP rules and setup in the user guides

**Decision.** Add a PHP section to `docs/audit/rules.md` in the
[01 D-13](01-node.md#d-13--the-rules-are-documented-for-users-what-is-recommended-and-why) form,
"What audit does", "What we recommend" and "Why" for each rule:

| Rule | Recommendation it gives |
| --- | --- |
| Only `composer.lock` is audited, with plugins off (INVARIANT 1) | Commit `composer.lock`; plugin behavior is not part of the audit |
| Development split from the lockfile (D-1) | Keep development tools in `require-dev` so they are labelled development-only |
| Vulnerability scope and upgrade guidance (D-2) | Review constraints under `require` and `require-dev` in `composer.json`. For a transitive advisory, review the direct dependency that brings in the affected package and verify the resulting resolution in `composer.lock`. |
| Abandoned packages (D-3) | Plan a replacement, using the named one when given; an abandoned package gets no security fixes |
| Severity from Composer (D-4) | Run with advisory enrichment (02) on, so NVD and OSV fill missing severity |
| No fix version from Composer (D-5) | Run with advisory enrichment on, so OSV supplies the target; until then every advisory is `unresolved` |

`composer.lock` covers resolved direct and transitive packages. Preserve Composer's abandoned
package evidence alongside vulnerability coverage. Use the manifest for human upgrade guidance.
For a PHP website with non-Composer components, label coverage by project directory and scope.
Coverage is limited to the locked Composer packages. PHP runtime support, CMS components
installed outside Composer, and source-level reachability are outside this audit.
Publication checks in [02 D-12](02-enrichment.md#d-12--opt-in-npm-package-freshness-and-nodejs-support)
apply to npm and pnpm. PHP release-age checks are outside this specification. Use the
[shared maintenance terminology](../../../docs/audit/rules.md#shared-maintenance-terminology).

Update the root README, Audit module README, user documentation index, and Audit user README
to list Composer-based PHP audits as supported. Add a root README example using
`audit run --target "$TARGET" --ecosystems php --no-input --out ./audit-php` and link the PHP
setup and workflow. In `docs/audit/how-it-works.md`, explain Composer project discovery, isolated
locked audits, production and development scope, incomplete coverage, abandonment, and OSV
API enrichment.

Add a PHP section to `docs/audit/install-tools.md` in the
[01 D-14](01-node.md#d-14--an-install-guide-for-the-audit-tools) form: PHP and `composer` on
macOS, on Linux and in GitHub Actions; the tested `composer` version; and checking with
`audit tools`.
**Why.** The series rule: every rule that shapes the findings is explained to users, and every
ecosystem has its setup steps in one guide.

### D-8 — Separate tool evidence from operational failures

**Decision.** Use the phase 1 version and captured evidence to recognize completed scans.
Contemporary Composer can return 1 for findings or an operational failure. Require valid
coverage evidence for the requested scope. A missing `advisories` field, disabled or
suppressed required policy, unreachable source, or unexplained exit is incomplete coverage.
Treat an empty dependency scope as complete only when the validated snapshot independently
establishes it. Keep unmatched policy findings and diagnostics visible as limits without
adding them to advisory totals. Save stdout, stderr, exact input bytes, and exit separately.
When a paired audit is incomplete, retain findings supported by the completed evidence.
**Why.** An empty field, suppressed policy, and a successful empty audit carry different evidence.
[Composer 2.11.3 Auditor source](https://github.com/composer/composer/blob/2.11.3/src/Composer/Advisory/Auditor.php)

---

## 5. Agent Implementation Rules

As [01 §5](01-node.md#5-agent-implementation-rules), with these changes:

- Branch `audit-04-php` in the `audit-mvp` worktree. Record the fetched review base and use
  `git diff <review-base>...HEAD --stat` and `git diff <review-base>...HEAD --name-only`
  to verify scope against §3. Use `origin/audit-03-python` while stacked on PR #62 and
  `origin/stage` after PR #62 merges and the stack is updated.
- Lead Agent works alone.
- Additional halt conditions:
  7. The installed `composer` does not accept every INVARIANT 1 flag, or its JSON shape differs from
     the captured fixtures.
  8. The approved Composer installation is unavailable in the execution shell. Record the exact
     failure and continue independent offline checks.

---

## 6. Acceptance Criteria

- **AC1 — Reader.** From captured `composer audit --format=json` output, the reader produces one
  library per vulnerable package with all advisories and the D-4 fields; fixtures cover several
  advisories on one package, an advisory with no CVE, the `abandoned` map with and without a
  replacement, and no advisories. Verified by `TestComposerReader`.
- **AC2 — Lockfile.** Versions and the dev split come from `composer.lock`, including `v`-prefixed
  versions and a package present in both all and `--no-dev` results; a disagreement marks coverage incomplete and preserves supported findings. Verified by `TestComposerLockfile`.
- **AC3 — Runner.** With a fake `composer` on `PATH`, only the INVARIANT 1 commands run, each in the
  expected isolated directory. Assertions cover flags, credential stripping, independently
  confirmed empty input, skipped advisory checks, and nonzero exits with and without findings. Verified by `TestRunComposer`.
- **AC4 — Detection.** `composer.lock` projects are found, `vendor/` and `.git` are skipped, and a
  `composer.json` with no lockfile is `no_lockfile`. Verified by `TestDetectComposer`.
- **AC5 — Tool check.** `audit tools` includes `composer` with the 01 AC15 fields, and a missing
  `composer` prints the D-6 hints for the current operating system and runs none of them. Verified
  by `TestToolsComposer` and the `composer` rows of `TestInstallHints`.
- **AC6 — Abandoned in the report.** The HTML report lists abandoned packages in their own section
  with the replacement, and the vulnerability totals exclude abandoned packages with no advisory.
  Verify that abandonment-only rows survive JSON validation, enrichment ranking, summary and raw
  replay. Verified by `TestReportAbandoned` and `TestIngestComposer`.
- **AC7 — Ingest.** `--composer-all` and `--composer-prod` accept saved JSON with the `[dir=]file`
  form and give the same findings as `run`. Raw replay works without Composer or the checkout
  and rejects altered evidence. Verified by `TestIngestComposer`.
- **AC8 — Golden.** The `vuln-symfony` fixture produces a `findings.json` equal to
  `audit/testdata/golden/vuln-symfony.findings.json`. Verified by `TestComposerFindingsGolden`.
- **AC9 — Live check on a sample copy.** On a copy of `vuln-symfony` (96 production and 35 development
  packages in its lockfile at `086f81f`), `run` writes a report the owner reviews, and the copy's
  files are unchanged. Verified by the run log's evidence entry.
- **AC10 — Clean and in scope.** As 01 AC13 and AC14.
- **AC11 — User documentation.** The root and Audit READMEs and user docs index list Composer
  audit support and link to the PHP workflow and setup. The root quick start shows a PHP-only run.
  The workflow guide explains lockfile boundaries, scope, incomplete coverage, abandonment, and
  OSV API enrichment. The rules guide uses the three D-7 headings. The setup guide lists PHP
  requirements, the tested Composer version, install steps for macOS, Linux, and GitHub Actions,
  and an `audit tools` check. Verify the PHP rows of `TestRulesDocumented`, follow the documented
  command on the disposable AC9 sample, and have the verifier check the links and D-7 content.
- **AC12 — PHP advisory enrichment.** The existing OSV client looks up public IDs only.
  A matching Packagist affected range can supply evidence and an exact supported fix.
  A mismatched package, unverifiable version range, missing record, or offline run leaves
  the fix unresolved. Verified by `TestComposerEnrichment` with captured or stubbed responses.


---

## 7. Test Strategy

Reference data, created in phase 1 after OQ-1, committed under `audit/testdata/composer/`:

- `vuln-symfony/`: `composer.json` and `composer.lock` copied from `vuln-symfony` at `086f81f`, and
  the exact approved command output with and without `--no-dev`.
- Use DVWA's `vulnerabilities/api` as a pinned nested Composer input when available. Use
  vuln-drupal's root as a no-lockfile case. Audit only disposable copies and record the revisions.
- `outputs/`: hand-trimmed variants for AC1, each with a note of what was trimmed.
- The installed `composer` version and `audit --help` output, recorded in the run log.

Tests: `TestComposerReader`, `TestComposerLockfile`, `TestRunComposer`, `TestDetectComposer`,
`TestToolsComposer`, `TestReportAbandoned`, `TestIngestComposer`, `TestComposerFindingsGolden`, `TestComposerEnrichment`, and
the PHP rows of 01's `TestRulesDocumented`.

---

## 8. TDD Entry Point + Prescriptive Execution Sequence

### TDD Entry Point

```go
func TestComposerLockfile(t *testing.T) {
	// composer.lock states the development split; packages-dev entries must be labelled dev.
	versions, dev, err := composer.ReadLockfile(readFixture(t, "composer/vuln-symfony/composer.lock"))
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 131 || countTrue(dev) != 35 {
		t.Fatalf("packages = %d, dev = %d; want 131 and 35", len(versions), countTrue(dev))
	}
}
```

### Prescriptive Execution Sequence

**Phase 1: Tool facts and fixtures.** After OQ-1, record the executable, PHP version, Composer
version, and help. Verify the exact commands in INVARIANT 1. Capture §7 evidence on disposable
copies and verify the contacted advisory service and the isolated input and environment.
Record separate stdout, stderr, and exits for all/prod, empty, abandonment, and policy failure
cases. Pause the affected slice if the command or output differs from the contract.

**Phase 2: Lockfile and reader** (`TestComposerLockfile`, `TestComposerReader`).

**Phase 3: Detection, tool check, runner** (`TestDetectComposer`, `TestToolsComposer`,
`TestRunComposer`).

**Phase 4: Report, ingest, golden, docs** (`TestReportAbandoned`, `TestIngestComposer`,
`TestComposerFindingsGolden`, and the AC11 README and guide updates). Run the documented
PHP quick start on the AC9 sample.

### Skeleton: `audit/internal/parse/composer/lockfile.go`

```go
// ReadLockfile returns each package's version and whether it is a development package.
func ReadLockfile(data []byte) (versions map[string]string, dev map[string]bool, err error)
```

---

## 9. Definition Of Done

As [01 §9](01-node.md#9-definition-of-done), with AC1–AC12 of this specification and the AC9 live
check recorded.

---

## 10. Open Questions

- **OQ-1 — Resolved.** Use the owner's Homebrew installation. A non-interactive shell found
  `/opt/homebrew/bin/composer` (Composer 2.11.3) and `/opt/homebrew/bin/php` (PHP 8.6.0).
  Verify both again in the execution shell in phase 1.
- **OQ-2 — Execution default.** Support verified public Packagist input. Report incomplete coverage
  for policies that disable checks or require an additional or private service.

---

## 11. Run Log Protocol

As [01 §11](01-node.md#11-run-log-protocol), section `04 PHP`.

---

## 12. Agent Implementation Prompt

```text
Implement Dependency Audit 04 in the existing zazzles audit-mvp worktree. Verify pwd,
git branch --show-current, git worktree list, and git status --short --branch per AGENTS.md.
Read .zazz/specifications/audit/README.md and 01-node.md, 02-enrichment.md, 03-python.md,
and 04-php.md in that directory. Read .zazz/docs/using-gh-stack.md.
Run log: .zazz/ephemeral/dependency-audit-run-log.md, section "04 PHP"
Coordination: Lead Agent working alone during implementation. Companion skills: spec-driven,
doc-check, gh-stack.

Keep every Audit branch and draft PR in this stack in the same worktree. Preserve the reviewed
local 04-php.md edits before any branch operation and carry them onto audit-04-php. Preserve all
unrelated work, including 05-reporting-consistency-across-languages.md. Keep it out of the PHP
commit. Verify the GitHub identity and installed gh stack command help. Fetch from origin and
check PR #62's actual state and head before selecting the base.

- If PR #62 is open, verify the local audit-03-python tip equals the fetched
  origin/audit-03-python tip and the PR head. Run gh stack view --json. If the branch is
  untracked by gh-stack, adopt it with gh stack init --base stage audit-03-python using the
  installed syntax. From the verified Python tip, use gh stack add audit-04-php. The draft PHP
  PR targets audit-03-python. Python CI can run while PHP implementation proceeds.
- If PR #62 has merged before branch creation, confirm fetched origin/stage contains the merge
  commit. In audit-mvp, run git switch -c audit-04-php origin/stage if the PHP branch does
  not already exist. Register it as the first remaining layer with gh stack init --base stage
  audit-04-php when it is untracked by gh-stack. The draft targets stage. Leave the local stage
  checkout alone. Any later Audit branch started while PHP is open stacks on audit-04-php.
- If PR #62 merges after branch creation, follow the stack guide to move PHP onto fetched
  origin/stage and update its draft base to stage. Verify that the remaining commits and diff
  are PHP-only, including after a squash merge. If gh-stack cannot manage the stack, use the
  guide's explicit Git and draft PR base workflow with the same branch relationships. Preserve
  any existing branches or drafts and verify their lineage before resuming.

Run unattended. Use Homebrew Composer and PHP from OQ-1 and the public Packagist default from OQ-2.
Verify tool versions, exact audited flags, JSON, configuration, and network boundary in phase 1.
Use validated snapshots and disposable copies. Follow §5 halt conditions, record exact blockers,
and continue independent checks. Never count incomplete coverage as a clean result.

Run every AC and finish with the DoD. Ask an independent verifier:

"Verify Dependency Audit 04 in audit-mvp. Read 01, 02, 03, 04 and the run log. Run each AC's test
or command. Check every exec call against INVARIANT 1. Verify the README and PHP user-guide
updates and run the documented quick start against AC11. Compare the diff against §3 using the
fetched actual PR parent in §5. Make no edits. Return PASS or FAIL per AC with reproducible evidence."

Commit the verified PHP work and prepare one draft PR with the immediate parent as its base.
Use the installed gh-stack draft submission form and verify the actual branch and PR bases
after publication. Record the parent, its SHA, and the stack position in the run log. Leave
incomplete checks visible in the draft. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-11-28 — Rules and setup in the user guides; unresolved advisories

**Source.** Deliverable Owner review of 01.

**Changed Sections.** §3 In Scope, D-5, D-6, D-7 (new), AC11 (new), §7, §8 phase 4, §9, §12.

**Rationale.** 01 now explains every rule to users as what is recommended and why, adds an install
guide, and adds `fix.unresolved` to the fix.

**Summary.** PHP sections in `docs/audit/rules.md` and `docs/audit/install-tools.md`. With no fix
version from Composer, every advisory is listed in `fix.unresolved` until enrichment fills it.

**Verification Impact.** New AC11; the verifier reads both sections.

### 2026-11-29 — Explain Composer upgrade guidance

**Source.** Dependency Audit 02 review with the Deliverable Owner.

**Changed Sections.** D-7.

**Summary.** Explain where users can edit direct constraints and keep the full Composer lockfile
in scope for vulnerabilities and abandonment records reported by Composer.

**Verification Impact.** AC11 covers the distinction in the PHP user guidance.

### 2026-11-29 — Prepare Composer capture and coverage verification

**Source.** Deliverable Owner asked for a readiness review following the Python Audit work.

**Changed Sections.** Branch setup, §1, §2, §3, D-1, D-3 through D-5, D-7, D-8, §5 through §8, §10, and §12.

**Summary.** Align the branch base and report terminology with the Audit series. Specify
isolated Composer inputs, coverage checks, evidence replay, advisory-free abandonment, and the
tool selection and policy choices to confirm before capture. Explicitly apply Audit 02's OSV
API enrichment to Composer advisories and verify package and release matching.

**Verification Impact.** Capture exact flags and output on the patched tool before writing a
reader. Exercise missing or suppressed coverage and verify abandonment-only records in the
writer, enrichment, and replay.

### 2026-11-29 — Require the complete PHP documentation path

**Source.** Deliverable Owner requested the same README, workflow and setup coverage for
PHP Dependency Audit that Python receives.

**Changed Sections.** §3, D-7, AC11, §8, and §12.

**Summary.** Make PHP support status, the README quick start, workflow explanation and tested
Composer setup part of delivery.

**Verification Impact.** Verify links and coverage guidance, and run the documented PHP command
against the disposable sample.

### 2026-11-29 — Launch PHP in the Audit stack

**Source.** Deliverable Owner requested stacked delivery in the existing Audit worktree.

**Summary.** Select the PHP branch and draft PR base from PR #62's merge state. Preserve
local specification edits at launch and verify the PHP-only diff against the actual PR base.
Record the confirmed Homebrew installation and the public Packagist execution default.


### 2026-11-30 — Attribute and pair published Audit samples

**Source.** Deliverable Owner review of the VulnerableSymfony report.

**Changed Sections.** §3.

**Summary.** Add upstream repository attribution to exported sample HTML and pair the Audit
and Scan reports for OWASP Juice Shop, ThreatByte and VulnerableSymfony at their Scan
revisions. Juice Shop's pinned input has no supported lockfile, so its report records
incomplete coverage.

**Verification Impact.** Verify the published paths, source links, exact sample revisions,
Juice Shop coverage status and regenerable report HTML.


### 2026-11-30 — Use upstream Juice Shop lockfiles

**Source.** Deliverable Owner supplied a Juice Shop checkout and requested one report for the app.

**Summary.** Publish the dependency audit for the supplied upstream revision with committed
npm lockfiles for the root and frontend. Preserve the prior Code Scan revision and record the
two revisions in the gallery.

**Verification Impact.** Verify locked coverage for both projects, unchanged checkout inputs,
upstream provenance, and offline HTML regeneration.
