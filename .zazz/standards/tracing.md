---
last_updated_at: 2026-12-16
---

# Tracing: how far code is followed

This standard governs how far Code Scan follows code between an input and a dangerous call, and what it may conclude from it. It holds for every
language. Copy [how far to trace](#how-far-to-trace) into the brief of each agent that changes or reviews detection. Facts and statuses are
in [scan design](scan-design.md), questions in [requests to the decision model](decision-model-requests.md).

## How far to trace

Tracing finds the dangerous call, the input that reaches it and the code between them. It MUST NOT be used to prove in Go
that a value is safe (owner direction, 2026-12-16).

1. **Start at the dangerous call.** When the call itself makes the value safe, stop there. `db.execute("... WHERE email = ?", [email])` is
   protected for SQL, although nothing was sanitized.
2. **Otherwise trace back only to collect the code** between the input and the call: the handler, the functions on the way, sanitizing and
   validation.
3. **The model decides** whether that code allows an exploit, with a closed question about the operation, such as "Can an input change this
   command?".
4. **Code that was not read is shown as a limit**, and the result is then never Protected.

Validation protects when what it lets through cannot break out of the place of use. The allowed characters decide, not the name of the check.
For a value inside quotes in SQL text, a general email check lets `o'brien@example.com` through and does not protect. A check that allows
only `[A-Za-z0-9._-]`, one `@` and a domain does. So the model MUST see the check itself and the place of use. The check counts only when it
covers the whole value, runs on every way to the call, stops the request when it fails, and the checked value is the one that is used.

A protection holds for its own claim only. A bound parameter does not protect the same value in HTML, and does not decide whose
order a user may read.

**Warning sign:** a change needs a list of all the ways in which code can do something, such as change a variable or send a value, and a
review finds one more way. Stop, and do not add that way. Ask whether the call itself shows the answer, or whether a closed question to the model settles it.

### Desired ✅

```text
logging.info("posted, key length %s", len(key)): the line itself shows that everything in it is harmless. Protected.
logging.info("posted %s, key length %s", payload, len(key)): it does not. Review, and the model gets the code.
# .zazz/specifications/scan/python-log-calls.md, rule 1
```

### Not desired ❌

```text
A list of every form that can change payload, about 1,900 lines of Go for three languages. Two reviews in a row found
one more form: payload["hook"] = key, then for m in payload["messages"]: m["auth"] = key.
# removed in pull request 258
```

## Following more code only adds records

When the scanner starts to follow code that it did not follow before, the change MUST only add records. Every earlier
record stays, with the same or more request sources, and none moves closer to Protected. A call that was followed before
keeps its behavior, and a newly followed call keeps the value it had while it was not followed. A record may be replaced
only by a named other record that carries the same fact. Less uncertainty about a value can hide a weakness elsewhere
([following more code](../learnings/detection-generalization/following-calls.md), 2026-12-15). Show it with the scanner run
with the change off and on
([how to compare](../learnings/detection-generalization/experiment-method.md#compare-with-the-change-off-and-on)).

### Desired ✅

```text
Every record of the scan with the lookup off is still there with it on, with the same or more sources and no status
closer to Protected. Only a validation record may fold into the new operation record of its field.
# scan/internal/langjs/module_lookup_property_test.go (PR #231)
```
