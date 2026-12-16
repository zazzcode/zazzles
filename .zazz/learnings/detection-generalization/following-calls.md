# Following more code: only add records

**Finding (2026-12-15).** When the scanner follows a call that it did not follow before, the safe change is to record what is inside
the function and to leave the value of the call as it was. Three versions that tried to prove what the function's result contains
each lost a record or a finding in one more form, and the third took exponential time.

This supports the rule [following more code only adds records](../../standards/scan-design.md#following-more-code-only-adds-records).
The change is in [PR #231](https://github.com/zazzcode/zazzles/pull/231). Five independent review passes are posted there; the last one
passed (2026-12-15).

## What happened

The scanner did not follow a JavaScript function called through its module object, so the queries inside it had no record. Following it
recorded all four known queries that were missed. But output records elsewhere disappeared: the result of the followed function
now counted as known and harmless, although it came from a call that the scanner does not understand.

| Step | Tried | What went wrong |
|---|---|---|
| First version | Use the function's own result as the value of the call | Three output records lost, one of them a known stored weakness |
| Correction | Let the result carry every argument | A confirmed finding fell to Review: an argument was only compared, and now counted as a source |
| Correction | Carry only what the function's code passes on | Review 1: records lost behind promises and callbacks with several statements |
| Correction | Treat the result as unknown, except for proven forms | The lead's table of nine result forms: four still lost the record. Review 2: one more form, a named or wrapped callback. One application took two minutes instead of one second until the copied values were reduced |
| Correction | Search the whole result for unknown parts | Review 3: exponential time, and two more blocking findings |
| **Kept** | **Enter the function and record what is inside. The call keeps the value that a call which is not followed gets. Calls followed before stay exactly as they were** | Review 4: one more form, fixed (below). Lead's check of the fix: 31 result and export forms, none lost. Twelve applications: no record lost ([below](#how-firm-it-is)). Paid check with the rule written first: passed, 10 requests |

## What it teaches

- **A value that looks better known can hide a weakness.** Less uncertainty about a result removed records elsewhere.
- **A value that carries more is not harmless either.** It can turn a confirmed finding into Review.
- **A rule that lists what a result may contain is never complete.** This is the same experience as
  [extracting intent from syntax](false-confirmations.md#extracting-intent-from-syntax): each review finds one more form.
- **Single examples passed each time.** Comparing with the change off and on showed the losses
  ([experiment method](experiment-method.md#compare-with-the-change-off-and-on)).

## How firm it is

One change in one language, with five independent review passes, the last one passed, and 31 generated result and export
forms. All twelve applications were used in development. The paid check was small (`gpt-6-luna`). The fourth review compared the
kept version with the scanner before it on about 260 cases: one form still lost a record, because the new lookup wrote into a table
that the older lookup reads too. The rule held; its implementation had to be separated from the older code. A test now requires
142 cases to give exactly the records of the `stage` scanner with the new lookup switched off
([fix for review pass 4](https://github.com/zazzcode/zazzles/pull/231)).

The twelve applications were scanned without a model, with and without the change, on the same `stage`. No record was lost except
twelve input validation records of one application: they became part of the new query records of the same field, and no status
changed (source: the comparisons posted on [PR #231](https://github.com/zazzcode/zazzles/pull/231)).

Not settled: the older ways of following a call (the same file, a name taken out of the module) still lose an output record when the
function returns the result of a call the scanner does not understand. A limit on the work for each handler does not exist yet.
