# Shared code and middleware in Language Modules

[Architecture](README.md) · [Evaluation](evaluation.md)

The scanner needs to tell a developer **where to repair a weakness, which callers were followed and which facts remain unknown**. A language module helps recover facts that depend on the language. It cannot decide that a callback runs on every route or that two callers deserve the same verdict.

## An example with three different relationships

Imagine two handlers call `store(value)`. The first passes a checked value. The second passes a different value. A third line hands `store` to another component. The helper contains two operations, and the scanner only follows the second caller to the second operation.

| Operation in the helper | First entry | Second entry | Registration line |
| --- | --- | --- | --- |
| First operation | Preserve the control and its scope | Evaluate the second input independently | Evidence of a handover |
| Second operation | No recorded result | Preserve this caller’s evidence | No route established by this line |

Count route callers and function entries separately. A handover can give the helper a function entry with recorded uses of its own. In that case two routes plus the function entry can make three callers. The handover itself establishes no invocation. An untied line without an object can remain only in the function entry’s `handed_over` evidence. [Registration selection](../../../scan/internal/parse/registrations.go#L298-L327) can discard it before the saved row or counter. Check both representations.

The [existing card contract](../../specifications/report-shared-code-middleware/03-shared-cards.md) groups a function reached from two or more distinct recorded entries. Keep both operation rows and each caller’s own result. Two calls from one entry still count as one entry. A missing result cannot establish safety. A control gets credit only when the applicable analyzer establishes it for that operation and invocation.

If the scanner misses the second entry, it may correctly show no shared card for the records it has. The discovery test should fail even if the reporting test passes. In the opposite case, the scanner can recover both entries and still attach a control to the wrong caller. Compare caller identities and operation locations alongside totals.

## What needs to survive

Use the following as observations for the experiment. First derive them from current records and source spans. A new saved field would require its own contract and reader tests.

| Question | Evidence to compare | If the answer is missing |
| --- | --- | --- |
| Which definition? | Project file and definition span, with the import, alias or binding that resolves it | Keep ambiguous names separate |
| Was it called or handed over? | Call site or registration location, recipient if known and existing entry relationships | Preserve uncertainty about execution |
| Which input reaches which operation? | Entry, invocation, argument, parameter, returned expression, selection, intervening writes and operation span | Name the missing relationship and retain the applicable review state |
| Which controls apply? | Check, branch, relevant value and caller context | Never transfer another caller’s protection |
| What should the reader see? | Shared function, operation rows, caller results and saved registration evidence | Compare saved and recomputed views against the same recorded relationships |

A producer can reuse one definition and its source text without sharing every decision. Before reusing a judgment, apply the [existing evidence and replay rules](../../architecture/trace-judgment.md). A matching operation line alone cannot establish equivalent input, controls or effect.

## What to measure for middleware

The [six-application study](../../learnings/report-shared-code-middleware/what-the-scans-showed.md) found three distinct causes of apparent misses. Only one application had the measured weak middleware. Treat these as hypotheses to reproduce.

1. **The line was lost.** Follow each candidate from collection through selection, saved registration and presentation. Compare the same handover with and without a finding. Include settings lists, aliases, earlier callbacks in a chain, unrelated callbacks and text that only resembles a callable name. Measure changes to route count, false handovers, retained lines and collection limits. The [candidate set](../../specifications/report-shared-code-middleware/06c-judge-candidates.md) and [saved rows](../../specifications/report-shared-code-middleware/06-middleware.md) have different purposes. Saving every candidate would change the contract.
2. **The input origin was missing.** A language reader can resolve the callback’s signature. Whether a parameter receives outside data may need an entry contract or evidence of a prior write. A saved object passed to a signal is a useful control against assuming every callback parameter is external. Preserve “Routes not established” when there is only a handover. The [earlier route experiment](../../learnings/report-shared-code-middleware/asking-the-model-for-routes.md) explains why guessing would mislead readers.
3. **The comparison used the wrong line.** Record both the caller and the operation in the evaluation key. Retain the strict location score and separately identify a correct repair location with a different caller location. The study found 12 such cases. Do not score them as new detections.

A middleware function can itself call shared code. Include its entry among callers only where the call was followed. Do not copy its finding to all routes on the same server. Keep today's [middleware display rules](../../../docs/scan/how-it-works/middleware.md) until a separate change is measured and approved.

## Where a decision model might help

A separate experiment about caller evidence is conditional on the matrix showing a judgment problem. Start with a known operation and one invocation. Consider a helper that returns its two arguments in reverse order. Compare callers selecting different members and a version with a later overwrite. Give the reader the actual arguments, parameter bindings, returned expressions, selection, later writes, controls and operation. If these are missing, establish the facts first. A longer prompt cannot recover an unseen caller.

| Alternative | Question to test offline | Failure to record |
| --- | --- | --- |
| Existing family request | What source is present today? | The wrong caller, an absent control or an incomplete operation |
| One operation with complete source | Can a reader tell whether this input changes the operation under the shown conditions? | A missing binding, an unknown effect or unnecessary harmless requests |
| One function and one family | Can a reader select among observed operation spans with explicit none, multiple and insufficient-evidence choices? | A wrong location, an omitted second operation or an invented claim |

Compare the alternatives separately with an offline recording transport. Keep the proven binding in Go. Ask about the operation’s effect. Never infer routes, replace a blocker with confidence or equate a negative answer with protection. In the [overruled-answer study](../../learnings/detection-generalization/overruled-answers.md), accepting every positive would have raised false positives from 17 to 36. Eleven of the 19 additional false classifications had a single reader.

Measure source completeness, correct invocation, missed operations, harmless requests, duplicates and bytes. Offline recording cannot establish Gemini accuracy. Any live comparison requires a separate decision, a fresh held-out set, a budget including repeats and retries, and the [request version and measurement rules](../../standards/decision-model-requests.md). Preserve the original questions and production defaults.

A function with no known operation poses a different problem. The [behavior study](../../learnings/detection-generalization/middleware-behavior-questions.md) found 19 of 21 held-out weaknesses but made a wrong claim on 8 of 39 functions. Keep [that proposed work](../../specifications/report-shared-code-middleware/14-middleware-behavior.md) separate and limited to Review. The 64 shared-code cases cannot establish its accuracy.
