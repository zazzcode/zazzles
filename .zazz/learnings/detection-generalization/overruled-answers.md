# When our rules overrule the model

[Learnings: general detection](README.md)

**Finding (2026-12-23).** Code Scan does not confirm a weakness when its own evidence is incomplete, even when the model answers "vulnerable". That is
right more often than it is wrong. If every such answer had been accepted, 9 more known weaknesses would have been detected, and the false positives
would have gone from 17 to 36. So the rules stay. What helps is to give the scanner the fact that it lacks.

**How firm it is.** One judged run of six applications with `gemini-decision-1`, 750 requests
([the runs](../../evaluation/code-scan-runs-20261223.md)). This page counts the saved answers again and sent no request. The verdicts are readings of the
source. Of the 19 false places, 8 were already marked safe or false before this count. The lead alone read the other 11, and nobody reviewed them. All six applications
were used during development, and 7 of the 10 real places are in one of them, our own Django lab.

Supports [confidence informs](../../standards/scan-design.md#recall-first-confidence-informs) and
[what Protected needs](../../standards/analyzers.md#what-protected-needs).

## The count

The model said "vulnerable", or "any address, no restriction", on 50 records at 35 places that Code Scan did not confirm.

| | Places |
|---|---:|
| Real, and new for the report | 10, of which 9 are known weaknesses |
| Real, and already confirmed through another record | 6 |
| False | 19 |

| | As it is | If every such answer were accepted |
|---|---:|---:|
| Known weaknesses detected, of 385 | 159 | 168 |
| False positives | 17 | 36 |
| Confirmed places that are real | 93% | 86% |

## Why the 19 are false

- **In 14 the code has a protection** that the answer missed: the value is reduced to a file name, characters are replaced, the text is escaped, it becomes a
  number, or it was compared with known values earlier in the program.
- **In 5 there is nothing to attack:** the value comes from the application itself, the start of the address is fixed, or the response is JSON.

## What does not separate right from wrong

**The certainty of the model.** This agrees with [the earlier measurement](false-confirmations.md#confidence) on another model.

| Certainty of the answer, at least | Real and new | False |
|---:|---:|---:|
| 0.5 | 10 | 18 |
| 0.7 | 4 | 6 |
| 0.8 | 3 | 3 |
| 0.9 | 2 | 2 |

**The reason for which a record was held back.** A record can have several reasons, so the rows overlap.

| Reason | Real and new | Already confirmed | False |
|---|---:|---:|---:|
| The path answers contradict the recorded facts | 3 | 1 | 6 |
| The framework is not known | 4 | 1 | 4 |
| It was not read who calls the function | 3 | 0 | 4 |

One group looks clean: in 3 places the *only* reason was that nobody was seen calling the function, and all 3 are real. Three places of one application are no
basis for a rule. [What they have in common](../report-shared-code-middleware/what-the-scans-showed.md#functions-that-the-framework-calls) is a better lead.

## What to do instead

1. **Do not loosen a rule for all records.** Look for the fact that was missing, and let the scanner read it.
2. **Three of the nine are file downloads** in which the value passes a `match`, an `if` with an `else`, or a lookup with a default. The scanner recorded no
   unprotected path there. Whether the branch is the cause was not checked in the scanner's code.
3. **Three more are functions that a framework calls.** See the link above.
4. **Look at Poor practice too.** At three more places the model saw a weak check, such as a comparison with the start of an address, and the record ended as Poor
   practice. All three are real weaknesses, two of them known. The same answer also stands on two places that are not weak, so this is no rule either.

## Not measured

- Another run or another model.
- Whether the model answers the same when it gets the missing fact. That needs a paid test of the records concerned.
