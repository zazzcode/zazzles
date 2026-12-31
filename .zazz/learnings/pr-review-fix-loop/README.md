# PR reviews and fixes: why loops did not converge and what fixed them

[Learnings](../README.md) · [Reviewer prompts that changed outcomes](reviewer-prompts.md) · [PR process](../../standards/pr-process.md#review-passes-run-in-series) · [Models for each role](../../standards/project-preferences.md#models-for-each-role)

**Verdict (updated 2026-12-31).** Keep independent reviewers, separate review and outcome
comments, and human merge authority. Adopt a **closed Pass 1 finding list**, **effect-based
grading**, **default author-as-fixer with written push-back answered first by the same
reviewer**, a **batched line-by-line fast path for text/metadata-only pebbles** (never
executable commands or test assertions), an **immediate Stop Rule on fix-induced regressions**,
and a **base-relative (`stage`) exit rule**. Target **1 pass** for doc/prose-only PRs and
**2–3 passes** for code/behavior PRs; a **clean Pass 4 proceeds to Ready automatically**, while
**any open blocker at Pass 4 hard-stops in Draft** for an owner decision. Cross-model rotation
(`Opus`, `Neon`, `Astra`) is optional and owner-requested; the default stays on the active
single-vendor stack.

| Practice | Verdict | Evidence | Governing rule |
| --- | --- | --- | --- |
| Fresh independent Pass 1 that executes concrete checks | **Keep** | Caught real runtime/test/command bugs across #932, #946, #1007, #1009, #1010, #1015, #1052 | [Who reviews and who fixes](../../standards/pr-process.md#who-reviews-and-who-fixes) |
| Author-as-fixer (context intact) + written push-back | **Adopt** | #946 trial converged on closed list; #1052 fixed 13 blockers in one commit with 0 regressions; separate fixers over-reached (#918) or dropped deliberate limits (#927) | [Who reviews and who fixes](../../standards/pr-process.md#who-reviews-and-who-fixes) |
| Closed Pass 1 list + no reopening settled prose | **Adopt** | Scoped Pass 3–4 briefs on #1052 produced 0 reopened wording items, vs 6 passes on #901 and 3 wording passes on #932 | [Review passes run in series](../../standards/pr-process.md#review-passes-run-in-series) |
| Effect-based grading + line-by-line fast path for text/metadata-only pebbles | **Adopt** | Prevented wording (#901, #932) and `metadata.json` (#1052) pebbles from burning fresh passes and 12m CI cycles, while keeping broken reproducers (#955, #963, #1007) as full verification defects | [Shared review rules](../../../.agents/skills/pr-review/shared-rules.md#effect-based-grading--closed-list-discipline) |
| Triggered Fresh Pass 2 on code/test/evidence changes | **Keep** | Fresh Pass 2 caught repair-induced errors on #1007 (wrong timing grouping) and #1010 (copied test walk) and integration drifts on #974–#980 | [Review passes run in series](../../standards/pr-process.md#review-passes-run-in-series) |
| Doc/prose-only PRs close after 1 Pass 1 (+ line-by-line check) | **Adopt** | Owner reviews Markdown directly; #901 showed 6 fresh passes on prose never converge | [Review passes run in series](../../standards/pr-process.md#review-passes-run-in-series) |
| Clean Pass 4 → auto-Ready; non-clean Pass 4 → hard stop | **Adopt** | #1052 and #978 stalled in Draft on a 100%-clean Pass 4; real non-convergence is an approach/scope flaw that should stop for the owner | [Review passes run in series](../../standards/pr-process.md#review-passes-run-in-series) |
| Immediate Stop Rule on fix-induced regressions + `stage`-relative exit | **Adopt** | On #946 three repairs shifted errors across recursive forms while records were no worse than `stage`; stopping and filing #968 closed the PR cleanly | [Design principles](../../standards/design-principles.md#4-nothing-fragile) |
| Pre-draft mechanical `pr-builder` checks + sandbox loopback note | **Adopt** | Prevented Pass 1 process rocks on #1052 (`[SCAN+DOC]`, missing `prsize`, missing test alert) and #1005 (missing `Co-authored-by` trailer), and saved 10m `httptest.NewServer` timeout loops | [Zazzles checks](../../standards/pr-process.md#zazzles-checks-for-the-pr-skills) |
| Unconditional fresh pass per wording/metadata pebble | **Drop** | 3 of 7 PRs on 2026-12-29 and Passes 2–3 on #1052 hit caps on text/metadata alone | [What we tried and dropped](../tried-and-dropped.md#pull-request-reviews-and-fixes) |

## Why PRs took more than 3 passes (and why 4 is the ceiling)

A healthy PR should converge in **1 pass** (doc/prose-only) or **2–3 passes** (code/behavior),
with Pass 4 reserved only for final cleanup or parent-integration verification. Across all five
datasets below, **no PR needed Pass 5+ for a sound approach** — every loop that exceeded 3
passes traced to one of five causes:

| Cause of Pass 4+ loops | Observed PRs | Fix in the updated loop |
| --- | --- | --- |
| Fresh reviewers kept inventing new wording nits | [#901](https://github.com/zazzcode/zazzles/pull/901) (6 passes), [#932](https://github.com/zazzcode/zazzles/pull/932) (5 passes) | Closed Pass 1 list + no reopening settled prose + line-by-line fast path for text-only pebbles. |
| Derived metadata/README counts patched piecemeal | [#1052](https://github.com/zazzcode/zazzles/pull/1052) (Passes 2–3 on `metadata.json`) | Pre-draft checks + batch all metadata fixes after a full deterministic cross-check + line-by-line verification. |
| Separate fixer over-reached or dropped author limits | [#918](https://github.com/zazzcode/zazzles/pull/918), [#927](https://github.com/zazzcode/zazzles/pull/927) | Default author-as-fixer (or explicit scope-limit fence) + inspect each repair as a new diff. |
| Patching individual forms of a fragile algorithm | [#779](https://github.com/zazzcode/zazzles/pull/779), [#939](https://github.com/zazzcode/zazzles/pull/939), [#946](https://github.com/zazzcode/zazzles/pull/946) | Early Stop Rule: stop immediately on a fix-induced regression or 2nd/3rd recurring form and change approach. |
| Parent branch changed after Pass 2 | [#974](https://github.com/zazzcode/zazzles/pull/974), [#978](https://github.com/zazzcode/zazzles/pull/978), [#979](https://github.com/zazzcode/zazzles/pull/979), [#980](https://github.com/zazzcode/zazzles/pull/980) | Pin and integrate onto the intended parent before Pass 1; check shared fixtures and timings on that parent. |

**Resulting Pass 4 rule.** If Pass 4 comes back clean (`0` blockers, green CI, no open holds or
pending owner decisions), the lead marks the PR **Ready automatically** instead of stalling a
clean PR in Draft. If **any blocker remains open after Pass 4**, the loop **hard-stops in Draft
for the owner** — never running Pass 5+ automatically, because failing to converge after four
passes signals a flaw in the approach, scope or requirements.

## Evidence across five sessions (2026-12-28 to 2026-12-31)

### 1. December 28 baseline: handoff separation

In the [December 28 sample](../../evaluation/pr-review-passes.md), six of twelve merged PRs with
separate reviews and responses still reached at least four passes. Keeping the reviewer
read-only and posting a separate linked response made choices visible ([PR #803 review](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8125807227)
and [response](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8126184116);
[PR #781 simpler alternative](https://github.com/zazzcode/zazzles/pull/781#issuecomment-8135208737)),
while combined comments hid what the fixer saw ([PR #824](https://github.com/zazzcode/zazzles/pull/824#issuecomment-8128868623)).
Late passes still caught real regressions ([#824](https://github.com/zazzcode/zazzles/pull/824#issuecomment-8131045930)),
recurring assumptions ([#779](https://github.com/zazzcode/zazzles/pull/779#issuecomment-8129390349),
[#853](https://github.com/zazzcode/zazzles/pull/853#issuecomment-8133773686)) and missed defects
([#858](https://github.com/zazzcode/zazzles/pull/858#issuecomment-8136131575)).

### 2. December 29: Code Scan review-finding reduction (7 PRs, Opus / Fable)

Setup: fresh Opus reviewer per pass, separate non-author Opus fixer, Fable lead.

| PR | Work | Passes | Findings (boulder/rock/pebble/sand) | Outcome & root lesson |
| --- | --- | ---: | --- | --- |
| [#912](https://github.com/zazzcode/zazzles/pull/912) | Review reason text | 2 | 0/0/1/0, clean | Ready after Pass 2. |
| [#901](https://github.com/zazzcode/zazzles/pull/901) | Plan and 5 contracts | 6 | 0/0/11/2 → 0/0/2/0 → 0/0/3/0 → 0/0/1/0 → 0/0/3/0 → 0/0/3/0 | Large doc never got a clean fresh pass; closed by line-by-line check. |
| [#932](https://github.com/zazzcode/zazzles/pull/932) | Exclude test lines from mentions | 5 | 0/1/3/0, then 1 wording pebble in Passes 2–4, clean | Pass 1 caught a real regression (`SpeedTest.php`); Passes 2–4 were wording only. |
| [#918](https://github.com/zazzcode/zazzles/pull/918) | Python SQL definitions | 4 + repair | 0/0/1/1, 0/1/1/0, 0/0/1/0, 0/1/1/0 | Pass 3 separate fixer over-reached beyond its pebble, causing Pass 4's rock. |
| [#927](https://github.com/zazzcode/zazzles/pull/927) | Python logged credential header | 4 | 0/1/4/0, 0/0/2/0, 0/0/2/0, 0/0/1/0 | Separate fixer dropped 2 of 3 deliberate author narrowings, exposing masked forms. |
| [#939](https://github.com/zazzcode/zazzles/pull/939) | JS bracket reads in logs | 2 (3 attempts) | 0/1/0/1, 0/1/2/0 | Held: each review found one more form. |
| [#946](https://github.com/zazzcode/zazzles/pull/946) | Shared write-before-log rule | 3 + trial | 0/3/2/0, 0/3/1/1, 0/0/2/1 | Approach change worked (0 wrong in 19,000 + 4,800 generated programs); Pass 3 caught 0.4 s → 52 s scan time (misgraded as pebble). |

**Trial on #946 (closed list + author/context-intact fixer + same-reviewer verification).**
Verification rounds stayed short with zero reopened wording. However, three successive repairs
to recursive-helper traversal shifted errors onto other forms (caught by the reviewer's harder
23,000-program generator after the fixer's 16,200-program generator showed 0 wrong). Stopping
repairs and comparing against `stage` (filing [#968](https://github.com/zazzcode/zazzles/issues/968)
for the two remaining recursive forms) closed the PR cleanly.

### 3. December 29–30: Declared Facts Track 1 (23 code PRs + #1005, Astra / Codex)

Setup: fresh Astra reviewers, author/lead fixed with context intact.

- **First 7 PRs ([#955](https://github.com/zazzcode/zazzles/pull/955)–[#969](https://github.com/zazzcode/zazzles/pull/969)):**
  17 passes total; 4 finished in 2 passes, 3 needed a 3rd pass. **All three third passes came
  from broken verification commands in PR bodies** ([#955 output directory](https://github.com/zazzcode/zazzles/pull/955#issuecomment-8198564830),
  [#956](https://github.com/zazzcode/zazzles/pull/956#issuecomment-8198952983),
  [#963 truncated shell command](https://github.com/zazzcode/zazzles/pull/963#issuecomment-8201289248)
  caused by `$` regex substitution). Executable instructions are therefore **verification
  defects, never "wording-only."**
- **Next 16 PRs ([#973](https://github.com/zazzcode/zazzles/pull/973)–[#987](https://github.com/zazzcode/zazzles/pull/987),
  [#989](https://github.com/zazzcode/zazzles/pull/989)):** **15 of 16 reached first Ready in
  2 passes** (median 16m40s opening-to-outcome + 5m14s CI wait = 21m16s; zero extra passes
  from broken commands). After parent integration, 4 extra passes ran across #974, #978, #979
  and #980 because shared fixtures or helper timing changed on the integrated parent; #978's
  clean Pass 4 waited ~3 hours for checkpoint release before Ready.
- **Timing & trailers:** [#983](https://github.com/zazzcode/zazzles/pull/983) showed why timing
  tables need one unit per table with absolute + percentage change and repeated-build controls.
  [#1005](https://github.com/zazzcode/zazzles/pull/1005#issuecomment-8232269057) caught a
  missing `Co-authored-by: Codex` commit trailer on a documentation PR.

### 4. December 30: Reviewer-prompt trial (#1007, #1009, #1010, #1015 and pre-draft contract reviews)

All three code PRs converged in **2–3 passes** ([#1007](https://github.com/zazzcode/zazzles/pull/1007): 3,
[#1009](https://github.com/zazzcode/zazzles/pull/1009): 2,
[#1010](https://github.com/zazzcode/zazzles/pull/1010): 3). Pass 1 caught 7 of 9 issues
including both rocks; **both Pass 2 findings were new defects introduced by Pass 1 repairs**
(#1007 wrong odd/even timing subgrouping; #1010 third copy of a test walk selecting the last
call). Documentation PR [#1015](https://github.com/zazzcode/zazzles/pull/1015#issuecomment-8237905599)
had 3 operational rocks (stale checkout briefs 415 commits behind, wrong comparison base,
reopening a settled owner decision). Pre-assigning shared expensive checks avoided 3×
duplicate binary symbol runs seen in #1007 Pass 2. See [reviewer-prompts.md](reviewer-prompts.md)
for the exact prompts that changed outcomes.

### 5. December 31: HTML report header & sample refresh (PR #1052, Gemini Neon + `pro`)

PR [#1052](https://github.com/zazzcode/zazzles/pull/1052) (56 counted files: 6 Go/HTML files,
docs, 46 `docs/samples/` files; Neon author/fixer, 4 fresh `pro` reviewers):

- **Pass 1 (`0/5/8/2`):** Caught 2 real runtime defects via Python cross-checks on
  `findings.json`, missing CSS, dead field, `.gz` churn, plus 2 preventable pre-draft process
  rocks (`[SCAN+DOC]` invalid label, missing `prsize`, missing `🚨 Existing tests changed` alert).
- **Author-as-fixer:** Fixed all 13 blockers in one commit with **0 regressions**.
- **Passes 2–4 (`0/0/2/5` → `0/0/1/1` → `0/0/0/0`):** Zero `.go`/`.html`/`.py` files changed
  after Pass 1, yet two `metadata.json` count/hash pebble rounds burned Passes 2–3 plus ~12m
  CI cycles each and stalled a clean Pass 4 in Draft. Scoped briefs (*do not reopen settled
  items*) produced zero reopened wording nits. Read-only sandboxes blocked `127.0.0.1`
  loopback binds for `httptest.NewServer` tests (`TestOperationFunctionParity`), costing
  reviewer retry time until noted as CI-verified residual risk.

## Evidence limits and what to measure next

- **Limits:** Sessions used different PR classes (new scanner rules vs behavior-preserving
  table moves vs HTML/sample refreshes) and different models (Opus, Astra, Neon/`pro`) without
  a controlled A/B split. Pass counts measure cycles, not tokens or post-merge escaped defects.
- **Measure next:** Track passes to first Ready and after integration separately; record
  defects introduced by repairs, push-back outcomes, CI wait vs review wait vs owner wait,
  any escaped post-merge regressions, and (when owner-requested) findings unique to cross-model
  rotation (`Opus` / `Neon` / `Astra`).
