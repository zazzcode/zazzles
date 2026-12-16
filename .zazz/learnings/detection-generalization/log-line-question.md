# One question about a whole log line

**Finding.** When Go cannot see that the rest of a log line is harmless, the decision model can clear about two thirds of the harmless
lines, and it cleared none of 57 lines that were not. Go rules for the same task let a secret through in two reviews and in 28 of 1,908 random
lines. The question is tested and not built: none of 13 saved applications has such a line.

2026-12-16. OpenAI `gpt-6-luna`, one answer per case, 101 paid requests. The cases are generated; labels, pass rules and the wording were
written before the first request. Supports the division of work in the
[scan design](../../standards/scan-design.md): Go collects the code and the model judges it.

## The task

A log call writes a harmless fact about a credential, such as its length, and other values beside it. Is one of these a credential too?

```python
x = {"a": {}}
q = x.copy()
q["a"]["t"] = key                            # changes x as well; q["a"] = key would not
logging.info("sent %s, key length %s", x, len(key))
```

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

- **The model follows a value through code that Go rules kept missing:** a second name, a reference, a loop item, a nested function, an
  exception message, a child logger.
- **Confidence is low also in right answers.** Cleared harmless lines have 0.38 to 0.71 for "harmless only"; the highest on a line that is not
  harmless is 0.29. A floor of 0.40 keeps 27 of the 44. A floor of 0.95, as the database requests have, would clear none.
- **What it does not clear** is mostly a fact taken from an object that has the credential (`len(s.headers)`, `key.startswith("sk-")`, a masked
  copy). These stay in Review, which is the safe side.

## Limits

- 0 of 57 does not prove zero. The true rate can be up to about 5%.
- The cases had all the code. A line with code that was not read is never Protected, whatever the answer.
- One wording and one model.

## What to do with it

Build it when scans have such lines. Count again when the log rules of pull request 258 and the project's own list of sensitive
names (pull request 260) are both merged, because more log lines count then. It needs a new protocol version, the
floor of 0.40 and both saved-result readers.
