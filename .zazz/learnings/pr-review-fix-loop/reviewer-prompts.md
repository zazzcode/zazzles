# Reviewer and fixer prompts that changed outcomes

[PR reviews and fixes](README.md) · [pr-review skill](../../../.agents/skills/pr-review/SKILL.md) · [pr-review-fix-loop](../../../.agents/skills/pr-review-fix-loop/SKILL.md)

**Summary (2026-12-30 trial).** Across four pre-draft contract reviews and PRs
[#1007](https://github.com/zazzcode/zazzles/pull/1007),
[#1009](https://github.com/zazzcode/zazzles/pull/1009),
[#1010](https://github.com/zazzcode/zazzles/pull/1010) and
[#1015](https://github.com/zazzcode/zazzles/pull/1015) (Astra / Codex reviewers, author-owned
repairs), targeted questions that asked reviewers to *disprove* a claim — rather than asking for
a quota of findings — surfaced defects that passing test suites missed.

## High-signal prompts carried into the PR skills

| Role & skill | Prompt pattern | Observed catch | When to use |
| --- | --- | --- | --- |
| Standards · `pr-review` | *"Try the published instructions as a maintainer would. Name one success signal that could be empty."* | [#1007 Pass 1](https://github.com/zazzcode/zazzles/pull/1007#issuecomment-8233804232) built CLI binaries while benchmarks lived in the PHP reader; `go test` printed `PASS` with 0 benchmarks run. | Results depend on a CLI command, test selector or generated artifact. |
| Spec · `pr-review` | *"Pick one plausible substitution that leaves the count unchanged (or swap two distinct roles)."* | Pre-draft review for [#1009](https://github.com/zazzcode/zazzles/pull/1009) swapped two MIME methods (6 existing tests stayed green; 4 new assertions caught it), and pre-draft review for [#1010](https://github.com/zazzcode/zazzles/pull/1010) tested 3 subset swaps leaving all 104 keys unchanged. | A table, registry or switch maps keys to different meanings or consumers. |
| Review lead · `pr-review` | *"Could the same example make both the proof and the implementation pass for the wrong reason? Trace which path supplied each answer."* | [#1009 Pass 1](https://github.com/zazzcode/zazzles/pull/1009#issuecomment-8235023307) showed direct recognition could be disabled while a shared fallback kept every assertion green. | Two code paths or a fallback/cache can produce the same answer. |
| Spec · `pr-review` | *"Trace it to an observable result, then try to make that result lie. Start in a state different from the expected end state."* | [#1010 Pass 1](https://github.com/zazzcode/zazzles/pull/1010#issuecomment-8236140407) found two broken driver rules surviving 16 tests because starting with a cursor let a fallback return the input unchanged; starting with a connection exposed both. | A parser, classifier or validator can return its input or prior state unchanged. |
| Spec · `pr-review` | *"Start with the first return that can prevent it from running. Keep the candidate name fixed and vary only the context."* | A pre-draft Python template-constructor contract review exposed an early return on a bound variable that bypassed module-assignment lookup while keeping the returned type identical. | A cache, binding or early return can short-circuit a branch. |
| Fresh Pass 2 · `pr-review-fix-loop` | *"Choose a different control from Pass 1; reconstruct one decision-relevant number from raw labels before reading the summary."* | [#1007 Pass 2](https://github.com/zazzcode/zazzles/pull/1007#issuecomment-8234406802) grouped raw timings by recorded order label instead of odd/even position, exposing 8 of 24 misassigned runs in a Pass 1 repair diagnostic. | A repair adds new evidence, timing analysis or aggregation logic. |
| Fresh Pass 2 · `pr-review-fix-loop` | *"Choose a boundary between two remedies; reorder inputs or undo one repair in isolation."* | [#1009 Pass 2](https://github.com/zazzcode/zazzles/pull/1009#issuecomment-8235690768) reordered loop inputs and showed the old test silently exercised the wrong receiver (`files` instead of `other`). | Two repairs share a fixture, helper or table loop. |
| Fixer · `pr-fix-findings` | *"Inspect the repair as a new diff; where a test assumes one match, try zero and two."* | [#1010 Pass 2](https://github.com/zazzcode/zazzles/pull/1010#issuecomment-8237037209) caught a 3rd copied test walk that picked the last call; checking 0/2 calls prevented nested calls from hiding a broken rule ([#1010 Pass 3](https://github.com/zazzcode/zazzles/pull/1010#issuecomment-8237706038)). | Any repair adds a test helper, selector or new explanation. |
| Standards & Lead · `pr-review` (docs) | *"Start at an older entry point and follow it literally; compare each implied permission against the latest owner decision."* | [#1015 Pass 1](https://github.com/zazzcode/zazzles/pull/1015#issuecomment-8237905599) caught two stale launch briefs 415 commits behind, a mismatched comparison base, and a settled owner decision reopened as open. | A documentation or plan update changes workflow order, bases or authority. |

## What to avoid and how to limit duplication

- **Do not set a finding quota or target pass count in reviewer briefs.** Ask for the cheapest
  discriminating control; a clean confirmation on a stronger control prevents unnecessary work
  (on [#1010 Pass 2](https://github.com/zazzcode/zazzles/pull/1010#issuecomment-8237037209),
  checking the wider suite before asking for a new test showed existing renderer tests already
  caught the variant).
- **Assign shared expensive reproductions before dispatch.** In #1007 Pass 2, Standards, Spec
  and the lead all ran `go tool nm` on the same four binaries; assigning binary/command replay
  to Standards, raw data reconstruction to Spec, and cross-remedy seams to the lead eliminated
  that overlap in Pass 3 and on #1009/#1010.
- **Keep evidence limits in view.** These observations come from four PRs in one initiative
  without a randomized control group; they demonstrate what checks each wording elicited, not a
  measured reduction in total elapsed minutes.
