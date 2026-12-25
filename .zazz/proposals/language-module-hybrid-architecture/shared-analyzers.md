# Sharing an analyzer rule

[Hybrid Architecture](README.md) starts from the [existing analyzer standard](../../standards/analyzers.md). An analyzer may span multiple packages. Its language-specific producers can stay where they are. Move only the smallest decision that has the same inputs, meaning and obligations in each language.

## Inventory one decision at a time

For each candidate, give the current files and symbols, the callers, the input facts and their interpretation, observable outputs, coverage and the owner of each change. Read the implementation before judging duplication. Compare examples that should agree and examples that should differ.

| Example | Keep local | Candidate for sharing |
| --- | --- | --- |
| Declaration lookup | Which scopes count and which binding wins | How a consumer preserves several plausible declarations |
| Source selection | Which syntax encloses an expression | How already identified source ranges are ordered and deduplicated |
| Callable returns | Which expressions can supply the result | The existing walk over the supplied forms |

These examples guide the inventory. Verify each candidate on the pinned base. A shared rule that needs different answers for equivalent facts needs a better contract or a narrower scope. Prefer the current owner until that difference is understood.

## Coordinate with Fable

The owner has assigned Fable two analyzer specifications related to Capital. Their exact titles, revisions and ownership boundaries are unconfirmed here. The [Python checks proposal](../python-checks.md) gives background. It cannot establish which tasks those two specs cover.

Before choosing a pilot, locate the latest tracked specs and owner handoff. Record the following for **each** in the implementation spec.

| Record | Initial status | Required decision |
| --- | --- | --- |
| Fable specification 1 | Awaiting verified reference | Pin path and revision, analyzer owner, affected producers, shared facts, outputs and tests |
| Fable specification 2 | Awaiting verified reference | Pin the same details and identify any overlapping contract or files |

Map each overlap to one implementation owner and one test owner. A shared dependency may have its own behavior-preserving PR. Leave analyzer behavior with its assigned spec. If a reference is missing, continue the baseline and inventory, reserve uncertain areas and resolve ownership before implementing anything overlapping. Recheck revisions before integration. Michael coordinates Fable's review.

## A small decision record

For each extraction, show one example that the shared rule handles, one that must stay local and one where the reader has insufficient information. State which existing owner consumes the answer. Count every new type, translation, branch and test needed to keep the result working. Take that record to the [independent review](migration-strategy.md#independent-decision).
