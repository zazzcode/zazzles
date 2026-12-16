# Escape patterns or compare plain values

Strategy `escape-or-compare-patterns` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

Text from outside the code supplies the syntax of a regular-expression pattern. The caller can widen a search to every
record, test hidden values one character at a time, or make the matcher work for a very long time.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

Harmless inputs, against test data: `.*`, which matches every record where an ordinary word matches a few; `^a`,
which matches by prefix where the route means plain text; and `a|b`. For the time effect, use a short
nested-quantifier pattern such as `(a+)+$` with subjects that grow by a few characters in a test environment, and
measure; never against a shared server.

Protections that count: on every path the value is compared as plain text without a pattern; or the value is checked or
converted to be text and every metacharacter of the engine's pattern syntax in it is escaped before it enters the
pattern; or the whole value is checked to hold only characters that are not metacharacters and the request stops
otherwise. These do not count: escaping some metacharacters, a length limit alone, a type check alone, and a list of
forbidden characters that leaves one out.

## Repair

- Prefer a plain comparison: equality, a prefix or a substring test that takes text, not a pattern.
- When the route needs a pattern, write the pattern in code and insert the value only after escaping every
  metacharacter for the engine that runs the pattern: the application's engine or the store's.
- Write anchors, case rules and other flags in code. A request never chooses a flag.
- An empty value, escaped, still matches every record. Decide from the project whether an empty search lists all
  records the caller may see or is refused.
- Check that the value is text before escaping it. An object or list goes to
  [build-structure-in-code](build-structure-in-code.md).
- A search over stored records still returns only what the caller may see: answer the reach question with
  [limit-records-to-the-caller](limit-records-to-the-caller.md).
- Follow the indexed project standard; the starter is `document-queries.md`.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- Only `.` and `*` escaped: `a|b` and `(a+)+$` still change the match.
- A length limit alone: `.*` is two characters and still matches every record.
- A list of allowed characters that refuses ordinary names with an apostrophe or parentheses: ordinary search breaks.
- The value escaped, but a flag or anchor still read from the request: a request-chosen flag still changes the match.
- The value escaped, but the search still runs over every owner's records: an ordinary word still returns another
  owner's record. That is the reach question below, not a finished repair.
- The pattern replaced by request text placed into an evaluated condition: another injection. See
  [remove-dynamic-code](remove-dynamic-code.md).

## Find the intended limit

- What the search means: the search boxes and filters of the pages, tests and documented parameters. Decide from them
  whether a match is exact, a prefix or a substring, and whether case matters.
- Which records it covers: compare list routes on the same data for an owner, tenant or visibility condition.
- Answer the [reach question](../sources.md#check-what-a-plain-value-reaches) for each caller.
- When the project shows no meaning of the search, keep the escaping repair and set `needs_owner`, stating which
  inputs now match differently and the two or three plausible meanings.

## Prove it

- Attack inputs: `.*`, `^`, `a|b`, a character class, a backslash, and the nested-quantifier pattern with a time
  limit in the test. Each changes the match or the time on the original code. After the repair each matches only
  records that contain it as literal text, within the time limit.
- Ordinary inputs: plain words, words with an apostrophe, parentheses or a dot, mixed case and an empty search.
- Unaffected control: another owner's records stay out of every search.
- Prove each caller of the changed code on its own. A rescan says whether the record remains; it does not judge.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A rescan may still report a correct repair; behavior tests decide.

**JavaScript and TypeScript.** For a pattern the application runs, `RegExp.escape` is available (checked on Node
24.21); check the project's runtime first. For a pattern sent to a document store, replace the metacharacters
explicitly. Trap: `new RegExp(req.query.q)` takes the request's syntax. Safe:

```js
async function handler(req, res) {
  if (typeof req.query.q !== "string") return res.status(400).end();
  const text = req.query.q.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const rows = await products.find({ name: { $regex: text, $options: "i" } }).toArray();
}
```

**Python.** Use `re.escape` on the value. Trap: `re.compile(value)` or `re.search(value, subject)` takes the request's
syntax. Code Scan records this pattern only for JavaScript document queries, so in Python a rescan neither finds nor
confirms the repair; behavior tests decide. Safe:

```python
import re
match = re.search(re.escape(term), subject, re.IGNORECASE)
```

**PHP.** Use `preg_quote` with the pattern's delimiter as the second argument. Trap: without the delimiter a `/` in
the value stays unescaped and the pattern fails to compile. Code Scan does not record this pattern in PHP; behavior
tests decide. Safe:

```php
<?php
$found = preg_match('/' . preg_quote($term, '/') . '/i', $subject);
```
