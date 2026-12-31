# Reducing Review findings and making judgments more definitive

[Proposal index](proposals.imdex.md) · [Companion proposal: Resolving coverage blockers](scanner-coverage-blockers.md) · [Design principles](../standards/design-principles.md) ·
[When our rules overrule the model](../learnings/detection-generalization/overruled-answers.md) ·
[Code Scan sample runs of 2026-12-24](../evaluation/code-scan-sample-runs-20261224.md)

**Status** Draft · **Decision owner** Michael (owner) · **Origin** Owner review of the 2026-12-31 JS/TS end-to-end evaluation of `stage` (`986f079b0`) on `vuln-nextjs` (`aeae20a`).

## Why decide now?

In the full judged scan of `vuln-nextjs` at `aeae20a` (`gemini-decision-1`, 168 requests, 0 failures), **337 of 447 records (75.4%)** land in **Review** (`279` `needs_review` never sent to the model, `58` `needs_evidence` after judgment), alongside `73` Vulnerable, `35` Protected, and `2` Poor practice. A developer or reviewer opening `findings.html` sees 337 undecided items dwarfing the 73 confirmed findings.

This is not unique to `vuln-nextjs`: across the nine comparison applications of 2026-12-23/24, **974 of 1,165 Review records** were never sent to the model, and **693** of those were standalone input-validation or outbound/data observations.

**Desired outcome:** dramatically shrink the Review queue so that Review contains only genuinely unresolved security claims, and convert more real claims into definitive **Vulnerable**, **Protected**, or **Not applicable** outcomes without increasing false positives or false Protected results.

**Hard constraints:**
- **No loosening of safety gates.** Accepting overruled model answers without scanner evidence more than doubled false positives (`17 -> 36`) in [overruled-answers.md](../learnings/detection-generalization/overruled-answers.md). Do not lower `documentProtectedFloor` (`0.95`).
- **General before specific & one rule for every language** ([design principles](../standards/design-principles.md)). Every change must apply across supported languages or justify its reader boundary in its contract.
- **No sample-specific shortcuts.** Patterns observed in `vuln-nextjs` must be solved with general rules.

## Evidence: Exact breakdown of all 337 Review records in `vuln-nextjs`

Measured on `stage` (`986f079b0`) scanning `vuln-nextjs` at `aeae20a` (`447` records across `196` entries; identical record set to the 2026-12-24 `676776b3d` baseline).

### 1. Non-claim observations vs real security claims

| Category | `use.kind` | Count | Share of 337 | Judged? | Why it stays in Review |
|---|---|---:|---:|---|---|
| **Non-claim observation** | `input_validation_candidate` | **157** | **46.6%** | No (`evidence_gate`) | `langjs/query_shape.go` (`finishValidation`) emits every request-field read without a query sink with `Completeness == nil`; `judge/validation.go` (`validationGate`) always skips it (`validation_evidence_missing`) because JS/TS has no `field_policy`. |
| **Non-claim observation** | `xss_data_candidate` | **110** | **32.6%** | No (`observation_only`) | `langjs/xss_data.go` (`recordXSSData`) records every `res.json(...)` producer for cross-tier linking; `judge/schedule.go` (`AssessableUse`) always skips it as `observation_only`, yet `report/findings.go` emits it as `needs_review`. |
| *Subtotal: not security claims* | | **267** | **79.2%** | *0 judged* | *Cannot leave Review under current design.* |
| **Real claim (NoSQL)** | `nosql_query_candidate` (`data_only < 0.95`) | **29** | **8.6%** | Yes (`completed`) | `judge/document_operation.go` (`applyDocumentPolicy`) requires `request_control: data_only >= 0.95`. Includes **28 safe controls** (`0.4862..0.9483`) and **1 missed vulnerability** (`pages/api/mongo/sign-in/partner.js:8`, `0.7894`, missing `return` after `res.status(400)`). |
| **Real claim (NoSQL)** | `nosql_query_candidate` (`len(c.Judged) > 0`) | **24** | **7.1%** | Yes (`completed`) | `langjs/package_origin_records.go` (`judgeStoreLimits`) moves unread helper/callback/flow limits into `completeness.judged_limits`; `applyDocumentPolicy` blocks Protected whenever `len(c.Judged) > 0`. **5 of the 24 already scored `data_only >= 0.95`** (`0.9515..0.9841`) and were held back solely by unread built-ins (`Object.hasOwn`, `Array.includes`, `[].concat`, `.split`/`.filter`/`.map`). Includes **1 missed vulnerability** (`pages/api/workshop/people/teams.js` -> `lib/workshop/people-repository.js:9`, `0.4584`). |
| **Real claim (blocked)** | `blocker_unresolvable` (`nosql` 4, `ssrf` 6, `code` 1, `command` 1) | **12** | **3.6%** | No (`evidence_gate`) | `judge/resolution.go` (`resolutionGate`) skips unresolvable blockers: **6** are browser-side `fetch()` UI calls misclassified as server SSRF; **1** (`pages/vulnerable/eval-injection.js:8`) duplicates an already-Confirmed `browser` entry; **2** (`lib/mongo.cjs:6,:53`) hit caller/depth caps (`work_limit`); **2** (`enter.js:17`, `unlock.js:17`) are `.bind()` shadows on already-recorded routes; **1** (`scripts/check-audit.mjs:24`) is a CLI script with non-literal argv. |
| **Real claim (other judged)** | `xss` 2, `command` 1, `redirect` 1, `ssrf` 1 | **5** | **1.5%** | Yes (`completed`) | **2** `DOMPurify` safe controls (`xss/sanitized/comments.js:30`, `reflected.js:16`) where `xss.protection = "sanitized"` is recorded alongside conflicting `unknown_value`/`unknown_transfer` coverage noise and unread `dompurify` version; **1** `execFile('/bin/echo', [text], {shell:false})` control (`api/secure/command.js:11`) blocked by `guard_semantics_unknown` on `validText`; **2** mislabelled-safe controls that are **actually vulnerable** (`pages/secure/redirect.js:10` `/\` bypass; `pages/secure/ssrf.js:26` trusts `Host` header). |
| *Subtotal: real security claims* | | **70** | **20.8%** | *58 judged, 12 skipped* | |
| **Total Review** | | **337** | **100.0%** | | |

### 2. Missed known vulnerabilities (9 of 77) and safe controls (97 of 109 verified in-repo)

- **7 missed cookie findings (`COOKIE-001`..`COOKIE-007`):** **0 records emitted** (not even in Review). `scan/internal/langjs/configuration.go:24-29` only inspects `express-session` / `cookie-session` options in `app.use(...)`, not raw `res.setHeader('Set-Cookie', ...)` or `res.cookie(...)`.
- **2 missed MongoDB findings (`MONGO-002`, `MONGO-051`):** Both are in Review (`partner.js:8` in Bucket 3 due to missing `return` after `res.status(400)`; `teams.js` in Bucket 4 due to unguarded non-array fallback + `$in` with `teams.filter(...)`).
- **Safe controls:** Of the 97 safe controls verifiable from in-repo keys (`71` MongoDB + `15` pre-MongoDB + `11` cookies), `19` are `protected_for_claim`, `54` sit in Review (`49` MongoDB + `5` pre-MongoDB, of which `2` are actually vulnerable), `4` are Confirmed (`3` FP + `1` actually vulnerable `people/finder.js`), `2` are `poor_practice` (`articles/budget.js:7`, `articles/view.js:10`), and `18` emit no claim record (`11` cookies + `7` non-cookie).

## Which lever solves each gap?

Explicitly classifying every bucket into **New analyzer (Lever 1)**, **Existing analyzer / reader / gate / presentation improvement (Lever 2)**, or **Declared Facts table addition (Lever 3)**:

| Bucket / Gap | Records in `vuln-nextjs` | Primary Lever | Secondary Lever | Can Declared Facts alone fix it? |
|---|---:|---|---|---|
| Standalone `input_validation_candidate` (no `field_policy`) | 157 | **Lever 2** (presentation / emission) | — | **No.** No policy exists to declare; move unbacked observations out of Review across all languages. |
| Unlinked `xss_data_candidate` (`res.json` producers) | 110 | **Lever 2** (presentation / emission) | — | **No.** Keep internal `jsonProducer` for cross-tier linking; stop counting unlinked JSON outputs as Review findings. |
| NoSQL `judged_limits` on unread JS built-ins (`Object.hasOwn`, `Array.includes`, `[].concat`, `Map.has`/`get`, `Object.entries`/`fromEntries`, `crypto.createHash`) | 5–10 of 24 *(5 already `>= 0.95`)* | **Lever 3** (Declared Facts) | **Lever 2** (thin reader wiring in `langjs`) | **Nearly yes** once `langjs` reads the new rows: clears `condition_helper_unresolved` / `input_helper_unresolved` / `unknown_transfer` on `sorted.js`, `linked.js`, `size.js`, `shelf.js`, `options.js`. |
| NoSQL `judged_limits` on callbacks / `for_in` / recursion / `await` / literal tables | ~14–19 of 24 | **Lever 2** (reader / flow) | — | **No.** Requires reading `.filter`/`.map` callbacks, `for_in_statement`, module-level lookup tables (`ORDERS`, `LINKS`), and async continuations. |
| NoSQL `data_only < 0.95` safe controls (28) + `partner.js` missing `return` (1) | 29 | **Lever 2** (reader + judge facts) | **Lever 3** (optional pure scalar-coercion table: `Number`, `String`, `RegExp.escape`, `Number.isFinite`) | **No.** Declared Facts can name pure scalar coercers, but `langjs` must propagate scalar-type constraints, `zod` schemas, and flag non-returning guard statements (`partner.js:7`). |
| Browser `fetch()` misclassified as SSRF + duplicate `functionRoots` (`eval-injection.js:8`, `.bind()`) | 9 of 12 `blocker_unresolvable` | **Lever 2** (reader / entry scoping) | — | **No.** Do not emit server `ssrf_candidate` for browser-only components; deduplicate `functionRoots` against already-covered entries. |
| `DOMPurify` safe controls (`comments.js:30`, `reflected.js:16`) | 2 | **Lever 2** (reader + lockfile version) | — | **No.** `dompurify` is *already* in `NodeOutputLibraries` (`declared_facts_javascript.go`). Must stop emitting conflicting `unknown_value`/`unknown_transfer` gaps and read installed `dompurify` version. |
| `execFile('/bin/echo', ...)` control (`api/secure/command.js:11`) | 1 | **Lever 2** (guard-contract / helper inlining) | **Lever 3** (optional benign-executable rows) | **No.** Needs helper following (`validText`) or argument-semantics policy for `shell: false`. |
| Mislabelled-safe actually-vulnerable controls (`redirect.js:10`, `ssrf.js:26`) | 2 | **Lever 2** (analyzer bypass rules) | — | **No.** Needs general `/\` URL-normalization bypass check and untrusted `Host`-header recognition to confirm them as **Vulnerable**. |
| `COOKIE-001`..`COOKIE-007` (0 records today) | 7 missed | **Lever 1** (new analyzer / major capability) | **Lever 3** (framework cookie-setter names once analyzer exists) | **No.** Needs a general `Set-Cookie` header and cookie-option analyzer tracking overrides, replacement, casing, and env flags. |

## Options compared

Criteria: **Review reduction & clarity**, **Accuracy & FP/false-Protected safety**, **Design Principles fit (general, cross-language)**, and **Engineering cost**.

| Approach | Review reduction & clarity | Accuracy & safety | Design Principles fit | Cost & scope |
|---|---|---|---|---|
| **Option A: Keep current behavior** | `vuln-nextjs` stays at 337 Review (75.4% of report); real unresolved claims stay buried under 267 non-claims. | Preserves current precision (95.5%) and recall (88.3%), misses 9 known vulns. | Neutral; leaves observation noise mixed with security claims. | Zero. |
| **Option B: Lower confidence / overrule gates** (e.g. lower `documentProtectedFloor` below `0.95` or accept overruled answers) | Cuts ~29–53 Review records quickly. | **Unacceptable risk.** Marks missed vuln `partner.js:8` (`0.7894`) as **Protected** (false Protected!) and more than doubled FPs (`17 -> 36`) in [overruled-answers.md](../learnings/detection-generalization/overruled-answers.md). | Violates *Nothing fragile* and *evidence-backed protection*. | Low, but harmful. |
| **Option C: Phased evidence-backed reduction in 3 slices (Recommended)** | **Slice 1** cuts `vuln-nextjs` Review by **79.2%** (`337 -> 70`) across all languages. **Slice 2** converts ~15–40 of the remaining 70 into definitive Protected/Vulnerable/dropped-noise. **Slice 3** closes `COOKIE-001`..`007`. | **High safety.** Zero FP/FN risk in Slice 1; Slice 2 strengthens evidence instead of weakening gates (and turns `partner.js`, `teams.js`, `redirect.js`, `ssrf.js` toward Vulnerable, not Protected). | Strong: Slice 1 is one shared rule for all languages; Slice 2b builds directly on Declared Facts; Slice 3 is a general HTTP `Set-Cookie` rule. | Medium, cleanly separable into independent PR slices. |

## Design principles check (five questions)

1. **General pattern (without naming a sample or library):** (a) Separating non-claim intermediate observations from undecided security claims; (b) declaring pure built-in membership/coercion predicates so value flow does not lose proof on standard-library calls; (c) distinguishing client-originated UI requests from server-side outbound requests; (d) reading HTTP `Set-Cookie` headers and cookie-option flags.
2. **Which rule finds it:** (a) Report classification excludes `observation_only` and policy-less input reads from `Review` totals; (b) `Declared Facts` typed predicate/coercion rows consumed by language flow readers; (c) entry-kind gating (`browser` vs `http`) on SSRF emission + `functionRoots` deduplication; (d) header/option attribute tracking for `Secure`, `HttpOnly`, `SameSite`.
3. **Does it hold in every supported language?** Yes for Slice 1 (`scan/internal/report` + `scan/internal/judge`), Slice 2a (shared entry-kind / deduplication contract), Slice 2c (URL normalization, untrusted `Host`, non-returning guards), and Slice 3 (HTTP `Set-Cookie` semantics). Slice 2b puts language-specific built-in spellings in each language's `declared_facts_<lang>.go` file while sharing the predicate/coercion meaning in `scan/internal/analysispacks`.
4. **Simplest version, and what would be lost:** Slice 1 alone (moving unbacked `input_validation_candidate` and unlinked `xss_data_candidate` out of Review) is the simplest high-leverage change — it removes 79.2% of `vuln-nextjs` Review noise in one small PR, but leaves the 54 safe controls and 9 missed vulnerabilities unchanged.
5. **How does it fail, and does somebody see it?** If a Declared Facts predicate row over-credits a guard (e.g. `Array.isArray` on `teams.js` without checking the `else` branch or `$in` elements), a vulnerable route could lose its `judged_limits` safety net — mitigated by keeping `documentProtectedFloor = 0.95`, never crediting a predicate alone without branch-exit verification, and pinning `partner.js` and `teams.js` as regression tests.

## Recommendation

Adopt **Option C in three independent slices**, starting with **Slice 1** and **Slice 2b** (lowest cost, highest immediate signal):

1. **Slice 1 (Highest ROI, zero accuracy risk — Lever 2):** Two complementary ways to handle the 267 non-claim observations:
   - **1a. Categorized Review breakdown & de-emphasized Review tile (presentation-only, zero schema break):** Lessen the visual highlighting of the single top-level `Review` stat tile and place a compact **"Why items are in Review"** breakdown table directly beneath the main Findings counts separating: (i) *Unresolved security claims* (`70` in `vuln-nextjs`: judged inconclusive + scanner blockers), (ii) *Input reads without a declared field policy* (`157`), and (iii) *Unlinked JSON API producers* (`110`). Keeps full transparency and zero data loss while making the real 70-item queue immediately visible.
   - **1b. Separate observations out of `Review` totals (schema/presentation v8):** Move policy-less `input_validation_candidate` and unlinked `xss_data_candidate` out of `Review` into a separate observations section (like `practice_observations`), dropping `vuln-nextjs` Review from `337` to `70` (-79.2%) in HTML and SARIF.
   - **How to actually confirm those 267 items as safe vs vulnerable (and where Declared Facts fits):**
     - *For `input_validation_candidate` (157):* Per owner direction (2026-12-31), **Poor practice** is now separated from confirmed **Findings** (`Vulnerable` + `Exposed` only) as its own top-level report category (implemented in PR #1052, with no change to `findings.json`). An unvalidated ingress read is **not a vulnerability**, but **should be flagged as `Poor practice`** — all ingress content should be validated where reasonable, and if not, there should be a reason why (ideally via a structured, scanner-parsed justification directive surfaced in the report, keeping free-form comments blanked out from model requests). **Declared Facts** can declare recognized schema-validation libraries and methods (`zod` `.parse()`/`.safeParse()`, `joi` `.validate()`, `yup`, `valibot`, `express-validator`) so `langjs` settles validated reads as **Protected**, while genuinely unvalidated ingress reads with complete flow evidence settle in the separate **Poor practice** category rather than sitting indefinitely in `Review` (never inflating confirmed `Findings`). A declared `field_policy` (`--checks`) remains optional for custom business rules.
     - *For `xss_data_candidate` (110):* Returning JSON (`res.json(...)`) is safe on its own when the `Content-Type` is `application/json` and no client renders the field into an unsafe HTML sink. Confirming it as **Not applicable / Safe** vs **Vulnerable** requires (a) proving the HTTP response `Content-Type` is non-HTML (`application/json` via Express/Next.js `res.json`, which **Declared Facts** can declare as a framework JSON-response contract) AND (b) resolving cross-tier client callers (`fetch('/api/...')` -> React/DOM sink) so linked fields become real XSS claims while unlinked JSON-only responses with `application/json` are settled rather than left in Review.
2. **Slice 2 (Definitive judgments on the remaining 70 claims — Levers 3 + 2):**
   - **2a (Lever 2):** Stop emitting server `ssrf_candidate` for browser-only `fetch()` calls and deduplicate `functionRoots` against already-covered entries (**-9 of 12** `blocker_unresolvable` records).
   - **2b (Lever 3 + thin Lever 2):** Add pure JS built-in predicates/helpers (`Object.hasOwn`, `Array.prototype.includes`, `Map.prototype.has`/`get`, `Object.entries`/`fromEntries`, `[].concat`, `crypto.createHash`) to `declared_facts_javascript.go` and wire them in `langjs` to clear spurious `judged_limits` (unblocking **5+ safe controls** already at `data_only >= 0.95`).
   - **2c (Lever 2):** Fix `DOMPurify` coverage noise + lockfile version check (**+2 Protected**); flag non-returning guard statements (`partner.js`) and unguarded branch residuals (`teams.js`) (**+2 Vulnerable**); add `/\` redirect bypass and untrusted `Host`-header SSRF checks (**+2 Vulnerable** on mislabelled controls); add deterministic scalar-type/schema facts for Bucket 3 safe controls without lowering the `0.95` floor.
3. **Slice 3 (New capability — Lever 1):** Build a general HTTP `Set-Cookie` header and framework cookie-setter analyzer to close `COOKIE-001`..`COOKIE-007` (**+7 Vulnerable**, **+11 Protected/checked safe controls**).

**Strongest objection:** Moving `input_validation_candidate` and `xss_data_candidate` out of Review changes saved report counts (`presentation_version` / HTML / SARIF summary numbers) and requires updating sample tables and report tests. Also, `19.md` previously saw two safe MongoDB records regress when ad-hoc "value facts" were sent to the model, so Slice 2c's scalar-type facts must be validated with a paid A/B check on `vuln-nextjs` before shipping.

**What evidence would change this recommendation:** If a user workflow relies on `input_validation_candidate` or unlinked `xss_data_candidate` appearing inside SARIF `review` results, Slice 1 should keep them in JSON/observations with a UI toggle rather than removing them from SARIF.

## Owner decision

**Open (Draft).** Decisions needed from the owner:
1. **Slice 1:** Prefer **1a** (de-emphasize the top-level Review tile + add a "Why items are in Review" category table under the main Findings counts, keeping schema/presentation v7) or **1b** (move policy-less `input_validation_candidate` and unlinked `xss_data_candidate` out of Review totals altogether)? And should we add validation-library (`zod`/`joi`/`yup`) and JSON-response (`res.json`) rows to Declared Facts so more of these can be confirmed as validated/non-HTML?
2. **Slice 2:** Approve prioritizing **2a** (browser `fetch` / `functionRoots` dedup) and **2b** (Declared Facts built-in predicates) before **2c** (NoSQL scalar-type facts, non-returning guards, `DOMPurify` version, redirect/SSRF bypasses)?
3. **Slice 3:** Approve scoping a general `Set-Cookie` / cookie-setter analyzer now, or defer it behind Slices 1–2?

## What follows?

- **If Slice 1 is approved:** Author one standalone specification under `.zazz/specifications/scan/` covering `findings.json`, HTML, SARIF, `presentation_version` compatibility across all languages, and the accompanying user-facing input-validation documentation updates in `docs/scan/detection-capabilities/input-validation.md` (`VAL-R01`, `VAL-R02`), `docs/scan/analysis/input-validation.md`, `docs/scan/interpreting-results.md`, and the inline scan report text (`scan/internal/report/report.html`).
- **If Slice 2b is approved:** Add a contract to the existing [Declared facts initiative](../specifications/initiatives/scan-declared-facts/implementation-plan.md).
- **If Slices 2a, 2c, or 3 are approved:** Open scoped issues or standalone specifications per slice; static-analysis `blocker_unresolvable` improvements (Slice 2a and broader cross-language flow limits) are tracked in the companion proposal [Resolving static-analysis coverage blockers](scanner-coverage-blockers.md) as a separate initiative. Validate Slice 2b/2c with a paid Gemini rerun on `vuln-nextjs` (and `juice-shop` / `oss-oopssec-store` for regression parity).
