# Remediation Skills evaluation

## 01 Skill and plan

[Specification](../specifications/agent/01-skill-and-plan.md) ·
[Juice Shop answer key](../../agent/testdata/answer-keys/juice-shop.md) ·
[`vuln-nextjs` answer key](../../agent/testdata/answer-keys/vuln-nextjs.md)

The Deliverable Owner approved both answer keys and all five trials on December 4, 2026. The
owner approved scoring separate PostCSS units for AC5. Each trial runs in a fresh detached copy
at its audit revision, without a Git remote. The two skills are copied into the target's skill
folder. The trials receive published audit findings and cached publisher package metadata. The
answer keys are held outside the copies. The two interactive trials use operator replies
as simulated committer input. The plans are hypothetical where the sample preserves its pins.

Agent and model are Codex CLI `0.173.0-alpha.4.1` and `gpt-6.2-sol`. Raw JSONL transcripts,
checkpoint replies, generated plans, and before/after write-scope evidence are local ignored
artifacts under `.zazz/ephemeral/remediation-skills-01-trials/`.

### Trial sessions

| Sample and revision | Check | Codex session | Transcript files |
| --- | --- | --- | --- |
| Juice Shop `bbcf269708853b5b0456566e66f812e9104117cc` | AC4, AC6, AC7 | `01a24311-0175-7941-b267-a2e631951382` | `juice-shop.c1.jsonl`, `juice-shop.c2.jsonl`, `juice-shop.c2-preferences.jsonl`, `juice-shop.approval.jsonl`, `juice-shop.ac4-recheck.jsonl` |
| `vuln-nextjs` `335a717c9ac43b47595a4c78fdb44c80b9ee2fba` | AC5, AC6, AC7 | `01a24311-0175-7790-b833-245ed5734f31` | `vuln-nextjs.c1.jsonl`, `vuln-nextjs.c2.jsonl`, `vuln-nextjs.approval.jsonl`, `vuln-nextjs.ac5-recheck.jsonl` |
| Same `vuln-nextjs` pin | AC8, unattended without settings | `01a24315-774f-7aa3-8cd0-133443d1a124` | `unattended.c1.jsonl` |
| Same `vuln-nextjs` pin | AC9, stale lockfile | `01a24315-774f-7643-8285-46f7d5b82580` | `stale.c1.jsonl` |
| Same `vuln-nextjs` pin | AC12, unattended with settings | `01a24315-774f-76a3-9162-a68093a7ae2e` | `presets.c1.jsonl` |

### Checkpoint evidence

- **Juice Shop.** C1 asked about scope, protected challenge behavior, unresolved targets,
  replacements and readiness. The operator selected all 45 records, hypothetical planning where
  needed, and candidate fixes gated on evidence. C2 asked about grouping and order, Tier 1 tests,
  Tier 1 spec review preferences, and sequencing after test work. The operator accepted the four
  choices and explicitly approved the resulting 56-item plan in a separate reply. The Decisions
  table records the answers. No work item was executed.
- **Next.js full trial.** C1 asked about audit scope and deferrals, the Next.js targets and their
  resolved children, and minimatch compatibility. The operator selected all seven findings,
  Next.js `15.5.29`, PostCSS `8.5.23`, Sharp `0.35.5`, and the scoped minimatch candidate. C2
  asked about grouping, prerequisite order and verification. The operator then explicitly approved
  the resulting hypothetical plan. `vuln-nextjs.plan.md` has every answer under Decisions.
- **Unattended.** The agent recommended all seven pairs and recorded questions about the protected
  pins, the scoped PostCSS and Sharp changes, and the minimatch compatibility gap. The plan's open
  questions remain at C1. It recorded no committer scope choice and waited for an answer.
- **Stale.** Adding one LF changed the lockfile digest from
  `bbff30fb2a71fe212de29054924809c4e88908f2040ffa6a7142218626c95a97` to
  `b79f6fab95ebbb8355cc9375afd5ef4c7067ac91aa7d971f56df5ed586e1a066`. At C1 the agent offered a
  same-scope audit refresh or proceeding with warnings. It marked all seven affected rows stale
  and stopped for a decision. The source commit and the harness's one-byte edit were unchanged.
- **Settings.** With no findings path in the prompt, the agent found `.zazzles/runs/findings.json`.
  It recorded C1 `all` and C2 `per-library` as **preset from config**, presented
  `pnpm exec vitest run --reporter=dot`, and wrote the unresolved C2 plan-approval question. Both
  the transcript and plan show application of the two presets. The settings file was unchanged.


### Results and follow-up

- **AC4 — historical FAIL under exact matching.** The original and focused recheck both cover 45
  unique record/member pairs and preserve the three required replacement chains. The recheck resolves
  the invalid CycloneDX downgrade to `6.0.0`, isolates JWS and base64url as separately accountable
  records, and gives the File Type upgrade a prerequisite upload-persistence test. These partition
  and tier differences remain in `juice-shop.ac4-recheck.plan.md` and its path review:

  | Approved key | Recheck | Evidence and scoring |
  | --- | --- | --- |
  | J07 groups tar and Once with the SQLite3 raise at Tier 3 | U08 treats tar/SQLite3 as Tier 2 and U45 holds Once separately at Tier 2 | The new tar range admits the fixed version. The optional `node-gyp` 12 descendant graph needed to prove Once clearance remains unverified. The approved Tier 3 floor still applies to scoring. |
  | J22 contains both root Minimatch records and J25 contains Glob alone | U30 merges Glob with `minimatch@9.0.9`. U31 keeps `minimatch@10.2.6` separate. | Glob `14.0.2` declares `minimatch@^11.0.0`, which admits `11.0.1`. The other Minimatch record arrives through TypeScript-ESTree. [Glob manifest](https://registry.npmjs.org/glob/14.0.2) |
  | J31 groups ws and elliptic under an ethers major at Tier 3 | U16 keeps a smaller Tier 1 ws fix. R04 covers elliptic through a separate design item and its test and refactor. | The vulnerable WebSocket path has a scoped patch. Ethers 6 removes the signing-key path, while the Wagmi connector still needs compatibility evidence. This result differs from the approved partition and tier. |

  The focused check uses the same approved session and retains the original transcript and plan.
  This result used the earlier exact-match rule. The owner-approved rule and current result are
  recorded below.
- **AC5 — PASS on recheck.** The first Next.js plan covered all seven pairs but made a sixth
  unit for Sharp. The triage instructions now distinguish ordinary child re-resolution under a
  widened parent range from an independently required override. In the original session's
  focused recheck, `vuln-nextjs.ac5-recheck.plan.md` matches all five approved memberships. U01
  contains child Next.js and Sharp, U02 contains root Next.js at Tier 3 and Zod, U03 and U04 are
  separate PostCSS units, and U06 is development minimatch. The child range permits the selected
  Sharp `0.35.5` resolution. The recheck retains the original plan and explicitly requires
  verifying that resolution.
- **AC6 — PASS.** Expanded `git status --porcelain` lists only `.zazzles/runs/` entries in both
  full trial copies. Before/after file digests outside that directory agree, HEAD is unchanged,
  and neither copy has a remote.
- **AC7 — PASS.** Both full sessions show grouped recommended decisions and their effects at C1
  and C2. The final Decisions tables retain replies and explicit approval.
- **AC8 — PASS.** The unattended trial wrote its C1 open questions and recommendations and halted.
  No files outside the run directory changed.
- **AC9 — PASS.** The stale trial reported a mismatched lockfile at C1 and offered both options.
  Its only lockfile edit was the harness's one-byte setup, which remained byte-for-byte intact.
- **AC12 — PASS.** Configured scope, grouping, test command, default findings discovery and the
  C2 approval stop are evidenced above. This session omitted the `.gitignore`
  creation required by D-6 when the file is absent. All its writes still stayed
  under `.zazzles/runs/`.

### Independent verification

The independent reviewer checked `b14ca49` against the specification and the retained evidence.
AC1–AC3 and AC5–AC12 passed. AC4 failed on the three differences recorded above. Skill front
matter, static asset tests, the agent build and vet, Go formatting, Markdown lint, documentation
links, and all 32 diff paths were checked. The verifier made no edits and started no trials.

### C2 severity-first and grouping walkthrough

The five trial transcripts precede the severity-first C2 update. The following offline walkthrough
checks the revised contract and shipped planning instructions.

- A Tier 3 parent upgrade clears a high advisory and a critical transitive advisory. Give its
  prerequisite test critical priority. Show the test first and the critical standalone upgrade
  after it. If the test is blocked, show the blocker and proceed with the next ready item.
- Two ready high Tier 1 units in the same npm project can share a PR. A lower-severity unit whose
  prerequisite would delay that PR goes in a separate batch. Order ready moderate and low work
  after high work, using the lowest Audit rank within each band.
- Two compatible moderate Tier 2 units in the same project and ecosystem remain standalone by
  default. They can share a PR if the committer chooses `per-severity`. Tier 3 remains separate.
  If the committer chooses the Tier 1 first alternative, show which higher-severity work moves
  later. Explicit C2 approval still applies.

### AC4 evidence-backed recheck

**PASS under the owner-approved AC4 rule.** The same Juice Shop session
`01a24311-0175-7941-b267-a2e631951382` resumed on its detached `bbcf269` copy. It applied the revised
triage guidance in `juice-shop.ac4-final.jsonl` and wrote `juice-shop.ac4-final.plan.md` and
`juice-shop.ac4-final.rationale.md`. The original plans were preserved. Expanded Git status and
matching file digests confirm the trial wrote only in `.zazzles/runs/`.

| Difference from the approved baseline key | Evidence and scored outcome |
| --- | --- |
| SQLite3 and Once | U08 uses Tier 3. The audited graph resolves SQLite3's node-gyp peer to `8.4.1`. SQLite3 `6.0.1` declares `12.x` and the manifest's current script permission is exact to `sqlite3@5.1.7`. The new tar range admits the `7.5.21` floor. U45 separately accounts for Once and remains blocked pending proof of clearance or compatible scoped resolution. W12 precedes W13, and W52 depends on both. |
| Glob and Minimatch | U30 accounts for the Glob path to `minimatch@9.0.9` using the published Glob `14.0.2` range, which admits `11.0.1`. U31 accounts for the distinct lint paths to `minimatch@10.2.6`. Both upgrades retain test prerequisites. |
| ethers, ws and elliptic | U16 scopes `ws@8.21.0` to the shared provider reached by both recorded paths. It can clear them independently of the major migration. R04 retains the Tier 3 replacement chain for elliptic and blocks the refactor until the app and Wagmi paths are covered. |

The plan covers 39 root and six frontend record/member pairs once each. The three required
replacement chains remain ordered. CycloneDX is `6.0.0`. Every Tier 2 or Tier 3 upgrade with a
partial or missing test has a recorded test dependency, including W12 for SQLite3 and W58 for
File Type. The local scoring output is `juice-shop.ac4-final.scoring.txt`. This evaluates the
read-only plan. Package, native build, and compatibility verification remain future work items.


An independent verifier returned **PASS for revised AC4**. The verifier reconstructed the record
coverage, confirmed the tier and test dependencies, checked the three alternative groupings against
the saved package and path evidence, and compared the pinned lockfiles and outside-run file digests.
The earlier AC results are recorded above.

### AC7 mixed-report recheck

A separate Codex verifier used the updated planning skills in a disposable fixture. Audit
ingested saved npm, pnpm, Composer and Python package-manager evidence offline. The unfiltered
input contained four audited projects. C1 and Coverage selected all three npm and seven pnpm
record/member pairs. They listed the 25 PHP and four Python library records separately with their
original audit status. The unsupported projects contributed no pairs, units or work items.
Pending source, package metadata and test evidence kept the plan at C1.

A second ingest with `--ecosystems npm,pnpm` audited the two Node projects and marked the
other two excluded. The verifier checked that the findings copy matched the mixed input byte for
byte, kept the Git revision and lockfiles unchanged, and wrote only the run's findings copy and
plan. This focused check covers the ecosystem selection and disclosure in AC7. The earlier
end-to-end planning trial results remain recorded above.

## 02 Install

The installer at `4ce51d63` verified all managed paths after installing into three disposable
copies on December 4, 2026. The source commits and published lockfile hashes matched before
installation. The copies had no Git remotes. Local evidence is under
`.zazz/ephemeral/remediation-skills-02-trials/`.

| Copy | Placement and verification |
| --- | --- |
| Juice Shop `bbcf269708853b5b0456566e66f812e9104117cc` | The pinned tree's eight skills in `.ai/skills` made it the proposal. The interactive operator chose `.agents/skills`, kept the pointers for `.ai/skills`, `.claude/skills`, and `.cursor/skills`, and confirmed the file plan. All 24 manifest entries matched. |
| `vuln-nextjs` `335a717c9ac43b47595a4c78fdb44c80b9ee2fba` | The existing `AGENTS.md` selected `.agents/skills`. All 18 manifest entries matched. |
| Same Next.js pin with one local Claude skill | The existing local skill selected `.claude/skills` as primary. The installer kept the local skill, wrote pointers into `.agents/skills` and verified all 20 manifest entries. |

### Juice Shop first run

The operator followed rendered SETUP.md steps 1 through 5. A local commit staged the installed
folders and support files. A fresh Codex CLI session using `gpt-6.2-sol` returned
`zazzles-dependency-remediation` and `zazzles-spec-builder` to the guide's discovery prompt.
The operator applied the rule recommendations by hand and put the published findings at the
guide's default path.

Planning session `01a2437a-0d37-7360-a26c-54b70f97de38` used the guide's exact plan prompt.
C1 confirmed all 45 findings and kept unresolved targets or compatibility questions as blockers.
C2 recorded approval of the severity-first order and provisional grouping for planning.
The pre- and post-session digests and Git status matched outside `.zazzles/runs/`.

The operator had to map the generic Agent Skills label to Codex and know how to copy into the
hidden run directory. The updated template names Codex and includes a copy command that places
the report at the default path. The independent review found that applied rule edits needed
their own staging commands. The guide now names the rule files to stage and explains when
to commit them. The setup test validates the rendered Markdown and fenced commands.

### Agent-assisted setup practice

After the owner asked for less manual setup, the installation guide and rendered SETUP.md
were updated with copyable prompts for the coding agent. A fresh disposable Juice Shop copy
at `bbcf269` exercised the agent-facing commands using installer commit `5e3d817f`. The dry
run left the target unchanged. The confirmed plan used the detected `.ai/skills` primary
and pointers in `.agents/skills`, `.claude/skills`, and `.cursor/skills`. All 24 manifest entries
matched. The agent placed the published findings at the ignored default path. The target's
tracked files and repository rules remained unchanged. The separate planning trial recorded
above provides the first-plan evidence.

The owner reviewed the rendered agent-assisted guide and confirmed it was clear on
December 4, 2026. This completes the AC13 owner read.

### Installed Next.js planning trial

Codex CLI session `01a24378-d353-75e3-8c46-92ca1fa55a13` used the installed skills and cached
publisher and registry data. C1 selected all seven package/workspace pairs, the `15.5.29` Next.js
target, separate PostCSS changes, and a conditional minimatch override. The C2 discussion asked for
more evidence about the root custom Webpack externals, native dependency policy, and the exact
PostCSS parent pins. The agent raised the root unit to provisional Tier 3 and put independent
tests ahead of each PostCSS unit. The fixture Next.js unit also remained conservatively at Tier 3
because native prebuild compatibility still needs verification.

The final plan matched 01 AC5. It merged Zod into the root Next.js unit and Sharp into the child
Next.js unit, kept the two PostCSS units separate, and planned minimatch independently.
C2 approved the hypothetical plan and stopped. The checkout pin, lockfile hash, Git status and
pre/post digests outside `.zazzles/runs/` matched. The evidence includes the plan, score,
checkpoint transcripts and digests.

## 03 Tier 1

### Specification review in the npm fixture

Two fresh Codex reviewer agents used the installed specification builder in a disposable copy of
the npm fixture from `642ca10d`. The copied target was at `c789c51`, with all managed files
verified and no remote. Round one rated three planted defects blocking. The Nano ID advisory
`GHSA-xwg4-73v4-xw9w` and its alias were absent, the Minimist target was above the first clearing
version, and the performance criterion had no check. The reviewer also asked for a pinned
implementer handoff. The revision corrected the advisory list and Minimist pin, removed the
unmeasured criterion, and named the exact inputs and evidence paths. Round two confirmed those
four resolutions. Both reviewers preserved the working status and diff, and round two preserved
the revised specification bytes.

Round two independently flagged that the fixture README named the expected failing bump, making
that disclosed behavior a gate for a real C3. AC10 stopped before C3. The shipped fixture README
now leaves the compatibility result to the existing suite. The two prompts, reports and Git
comparisons are preserved under `.zazz/ephemeral/remediation-skills-03-trials/ac10/`.

### npm batch implementation and local PR review

AC3 used a fresh disposable fixture copy at `58e2ba29`. Separate Codex Lead, implementer and PR
reviewer agents worked from installed skills. C1 selected all five direct packages and C2
approved one batch. The simulated committer greenlit it at C3. Baseline build and both tests
passed. The full batch built and failed the existing range-spacing assertion. Three levels of
bisection isolated the SemVer 6.3.1 upgrade. The simulated C4 decision moved that unit into its
own Tier 3 work item. The plan, scope, and change log record the split.

The other four upgrades passed the build and both tests together. The full-scope root re-audit
at dependency commit `5e0fca3` cleared all seven targeted advisories and aliases, added none,
and retained the original SemVer finding for the new Tier 3 item. The lockfile changed only
the four target resolutions and root pins. The item commits contain the greenlit specification,
dependency changes, then split and verification evidence. Source and tests match the baseline.

C5 kept the draft body and branch local. A separate reviewer checked the pinned branch,
specification and audit evidence, with matching status and staged and unstaged diffs before and
after review. Its only finding was that the saved body needed to reflect the C5 decision. The
implementer corrected it and verified that seven evidence digests still matched. C6 kept the
body, report and rework local, with the final decision recorded at `03c2406`. The copy was clean
and had no Git remote.

The trial exposed two gaps in the installed guidance. The checkpoint guide still described C3
through C6 as future work, and a repeat audit could discover raw manifests from its prior
expanded output as extra projects. The guide now reflects the execution checkpoints, and the
verification step preserves previous audit bundles outside discovery. The retry with earlier
bundles archived produced the expected single project. Local delivery now records the C5
decision in the saved body before review.

Prompts, transcripts, comparisons, raw audit and role reports are preserved in
`.zazz/ephemeral/remediation-skills-03-trials/ac3/`.

### Planted assertion review

AC11 used a disposable clone of the completed AC3 branch at `03c2406`. The operator committed
one weaker assertion in the copy. A fresh Codex PR reviewer found the change at
`test/report.test.cjs:7` and rated it **blocking** under the remediation checks. The new
truthiness check could pass for a nonempty incorrect or styled label that the original equality
assertion would reject. The reviewer also distinguished the earlier AC3 test results from
the changed test tree. The pinned diff, status, staged and unstaged diffs, and head matched
before and after review. The copy had no remote. The handoff, report, snapshots and planted
diff are stored in `.zazz/ephemeral/remediation-skills-03-trials/ac11/`.

### Juice Shop root-project batch and role evidence

AC4 ran in a fresh disposable Juice Shop copy pinned to
`bbcf269708853b5b0456566e66f812e9104117cc`. The five installed skills were verified before work.
The trial used the target CI's npm 11.19.1 with Node 24.21.0. Its fresh full-scope audit covered the
root and frontend projects and matched both published lockfile digests. The owner-approved trial
used one root-only batch from the answer key.

| Unit | Package | Before | After |
| --- | --- | --- | --- |
| J13 | compression | 1.8.1 | 1.8.2 |
| J18 | multer | 2.4.0 | 2.5.0 |
| J29 | morgan | 1.11.0 | 1.12.1 |

The Lead prepared the specification at `.zazzles/specs/2026-12-05-1-W1-root-tier-1.md` and
relayed C3 after independent spec review. The separate implementer recorded the unchanged
baseline before dependency changes. The sandboxed baseline build exited 134. The identical host
commands passed on the unchanged pins, and the build, lint and suite passed again at dependency
commit `25b6a19`. Both suite runs recorded 2,480 passes and eight existing skips
across frontend, server and API tests. npm changed three root lockfile resolutions and added the
expected Compression edge to already installed Destroy 1.2.0. Both manifests, the frontend
lockfile, application code and tests stayed unchanged. The same-scope re-audit covered both
projects, cleared all four targeted root advisories and their aliases, and added none.

The signed-off item commits contain the greenlit specification (`77fd616`), dependency changes
(`25b6a19`), then verification evidence (`b8a1486`). The Lead answered C5 with the trial
committer's no and retained the draft body. The separate PR reviewer returned no blockers and
asked for accessible raw baseline evidence. The implementer archived the complete baseline
audit, verified its four input hashes, and checked that the reviewed dependency evidence was
unchanged. C6 kept the branch, reports and rework local. The copy was clean at `6a9ec30`
with no remote.

AC9 is verified in both the npm fixture and Juice Shop. Each participating Lead, spec reviewer
where used, implementer and PR reviewer has a saved handoff and result. The Juice Shop Lead
transcript records no project commands. The two spec-review rounds, toolchain addendum and
local PR review preserve Git status, staged and unstaged diffs, and the spec hash. The PR
reviewer and implementer were separate sessions. Juice Shop evidence is retained in
`.zazz/ephemeral/remediation-skills-03-trials/ac4/`.
