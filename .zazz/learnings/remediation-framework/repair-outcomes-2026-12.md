# Repair outcomes, December 2026

**Finding.** Agents remove the reported injection reliably. They leave record access open when nothing tells them to look,
and they break ordinary input when they invent a limit the project never stated.

## Two runs on one application

Clean Opus engineers, packets from bound scans, independent Opus verifiers. Same original revision.

| Measure | First run | Second run |
| --- | --- | --- |
| Known vulnerable scenarios that reach an engineer | 61 of 79 | 72 of 79. The other 7 are cookie settings with no check |
| Items verified | 14 other, 52 NoSQL | 14 other, 55 NoSQL |
| Left unchanged and confirmed safe | 5 | 57 |
| Repairs incomplete | 7 | 9, one of which also broke ordinary input |
| Ordinary behavior broken | 1 | 2 |
| Safe code changed | Not recorded | 4 of 14 falsely confirmed routes, harmlessly |

The second run had triage, packets and new guidance. It did not have advice that follows the model's answer. A third run
with that advice was stopped before it finished, so its effect on repairs is **not measured**.

## Why repairs stay incomplete

- The engineer fixes the type of a value. The route still lets an ordinary value pick another caller's record.
- In six of the nine incomplete repairs, a comparable route in the same project showed the intended limit. The other three
  were not checked for one.
- Engineers given the same guide acted differently: one copied the limit from the comparable route, another recorded an
  open question. Guidance must say which to do.
- Both regressions came from an allowed list narrower than what callers already send.

## What the engineers reported about the tools

- The advice was the same for every NoSQL finding and fitted few of them. Fixed for MongoDB and SQL text findings.
- Confirmed findings of some kinds carried the text meant for Review items. Fixed.
- Nothing said how sure the scanner was. Specified as the first strategy slice.
- The source guide is long and mostly addresses the lead.
- A coverage hold on every item gave the engineer nothing to do.
- Items grouped under one operation needed different repairs.

## Comparison of saved runs

After the repairs, 242 of 435 original rows matched because their code had not changed, 14 were ambiguous, and 179 were
missing beside 173 new ones. JavaScript handlers are saved without a name, so a repaired operation never relates to its
original. Verification rests on behavior tests and a rescan until that is solved.

## Not measured

Other languages, other applications, Mongoose, unattended use of the attempt limit, and cost for each verified repair.
