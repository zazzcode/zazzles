# One question about a whole log line

**Finding.** When Go cannot see that the rest of a log line is harmless, the decision model can clear about two thirds of the harmless
lines in these cases. It cleared none of 57 lines that were not harmless. The question is tested and not built: in the free scans of 13 saved applications no
line needed it.

2026-12-16. OpenAI `gpt-6-luna`, one wording, one answer per case, 101 paid requests in two rounds. The author of the question wrote the cases by hand.
Labels, wording and pass rule stood before the requests of each round. Supports the division of work in the
[scan design](../../standards/scan-design.md#go-establishes-facts-the-model-judges): Go collects the code and the model judges it.

## The task

A log call writes a harmless fact about a credential, such as its length, and other values beside it. Is one of these a credential too?

```python
x = {"a": {}}
q = x.copy()
q["a"]["t"] = key                            # changes x as well
logging.info("sent %s, key length %s", x, len(key))
```

The model said that this line writes a credential. It said the same of the harmless twin `q["a"] = key`, which changes only the copy. That
line stays in Review, which is the safe side.

## The question

"What else can this log call write?", with the function that makes the call and the definitions that it uses. Three choices: the text of a
credential or a part of it; a value whose origin is not shown; harmless only.

| | Lines | Answered harmless only |
|---|---:|---:|
| Writes a credential | 50 | 0 |
| Writes a value whose origin is not shown | 7 | 0 |
| Harmless | 44 | 29 (66%) |

In 32 pairs both lines have the same shape, and only one writes the credential.

## What it teaches

- **No unsafe line was cleared** in forms where the value goes through a second name, a reference, a loop item, a nested function or an
  exception message. Go rules for such forms needed a new rule after each review.
- **The probability is low also in right answers.** Cleared harmless lines have a probability of 0.38 to 0.71 for "harmless only"; the
  highest on a line that is not harmless is 0.29.
- **What it does not clear** has no single cause. About half of the 15 are facts taken from an object that has the credential
  (`len(s.headers)`, `key.startswith("sk-")`, a masked copy). Others are plain values, such as `r.status_code` or `request.method`.

## Limits

- 0 of 57 does not prove zero: even for such cases the true rate can be up to about 5%. Cases by the author of the question show that it
  works, not how accurate it is on other code.
- There was no neutral control, and no second run.
- Except for the 7 lines whose origin is not shown, the cases had all the code. A line with code that was not read is never Protected,
  whatever the answer.

## What to do with it

Count again when the log rules of pull request 258 and the project's own list of sensitive names (pull request 260) are both merged, because
more log lines count then. Build the question only when scans have such lines. Open for the owner then: a lowest probability for "harmless only". A
value of 0.40 would keep 27 of the 29, but it was chosen after the answers were seen, and the
[scan design](../../standards/scan-design.md#recall-first-confidence-informs) adds no new cut-off without a decision.
