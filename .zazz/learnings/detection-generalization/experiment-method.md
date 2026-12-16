# Experiment method: how a result becomes believable

**Finding.** Two habits made results usable: replay the saved answers through the scanner's own policy before paying, and compare
against a neutral change. The rules for new work are in [scan design](../../standards/scan-design.md#experiments-and-measurement) and
[requests to the decision model](../../standards/decision-model-requests.md#measure-a-change-to-a-request-or-question). This page holds where
they come from.

2026-11-25, with 2026-12-15 added.

## Replay offline first

**Replay the saved answers through the scanner's own policy, offline.** Serve saved answers from a local stub keyed by the request
digest. On the four README applications it reproduces 387 of 403 ledger outcomes, and the other 16 are explained. So any arm is
scored by its policy outcome, free, after one paid answer per record. The [baseline ledger](../../specifications/scan/detection-generalization/contract.md#7-detection-and-false-positive-accuracy-must-not-fall)
is the judge of true and false.

## Rules used

1. Write the criteria before the first request and do not change them. State what each result changes.
2. Ask with the exact count. One attempt, no retries, a hard stop, and prices in tokens.
3. Include a noise control: the same request with one neutral sentence. A difference smaller than that is not a result.
4. Report paired records, not only totals: lost in the arm and not in the control.
5. Pick development records by a rule, hold others back, and say which were sent before.
6. Identical requests answer identically (6 of 6), so repeats add nothing. New forms do. Later: 128 of 128 on Gemini.
7. Give each finding family and language its own row. A total hides a broken family.
8. Report what is not shown.

## Compare with the change off and on

Learned on 2026-12-15 from [following more calls](following-calls.md). The tests with single examples passed, and the change still lost
records. Two comparisons showed it:

- **Every saved application, before and after, without a model.** It showed three lost output records after the first version.
- **A table of generated forms, each with the change off and on.** Nine result forms showed four that still lost a record.

A property test now keeps this: it scans generated functions with the new lookup switched off and on, and requires that every record
stays, with the same or more sources and no status closer to Protected. It was added with the last version, so it guards the rule; the
losses were found by the two comparisons and by the review passes. One change in one language.

## Mistakes made, so they are not repeated

- No noise control in rounds 3 and 4; round 4's "nothing is safe to drop" was noise.
- Re-encoding a request as a map moved sections, which changed arms C, V and X.
- An arm dropped evidence by a list of kinds. That list is the per-framework knowledge we want to avoid.
- Records called unused had been sent before.
- A rule on false positives had no false positive in its records, so it passed trivially. It was removed.
- The key was passed as a process argument in an early probe script; it is now in the environment.
- Development records did not predict the result of one question ([record reach](record-reach.md#what-it-teaches)).

## What does not count as evidence

Forms the implementer wrote, and Juice Shop, vuln-nextjs, vuln-symfony and DVWA as held-out applications: their records have all been
used. On 2026-11-25 held-out applications were to come from a separate key session
([contract §3](../../specifications/scan/detection-generalization/contract.md#3-held-out-protocol)). *Replaced:* since 2026-11-27 the
owner does not require them. Results on development applications count, and must say that accuracy elsewhere is not measured.
