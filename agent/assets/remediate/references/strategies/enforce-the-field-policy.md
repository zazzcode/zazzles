# Enforce the field policy on the server

Strategy `enforce-the-field-policy` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A declared rule for a request field is not enforced on the server. A caller who skips the page sends values the
application was not built for, which can corrupt records, break later logic or reach other users' views.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

**Harmless input.** A direct request, not through the page, that breaks the declared rule once: one character past
the maximum length, a list where one value is expected, a missing required field, or a value outside the allowed set.
Assert whether a side effect happened: a stored record, a sent message, a downstream call.

**Protections that count**: a server check of the declared rule on every path before any side effect, which returns the
agreed error, and only the checked value used afterwards. A rule in the page or its script, a check whose result is
ignored, a check after the write, a conversion that accepts partial or empty text (in some converters `12abc` or an
empty value becomes a number), or whose original text is passed on, or a check on another field or copy do not count.

## Repair

- Establish the rule from the project: form attributes, schemas, column definitions, documentation and existing tests.
  Never invent one: punctuation in free text is not invalid.
- Check at the server boundary, before side effects, with the project's validator and error format. Follow the indexed
  standard for "Defining or changing input validation and rejection behavior" (starter `input-validation.md`).
- Parse strictly: the whole value, the expected type, no trailing text. Pass only the parsed value on.
- Return the agreed error without echoing the value.
- Validation does not replace binding, encoding or containment. Keep those repairs where their cards put them.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- A lenient number conversion: in some converters `12abc` or an empty value becomes a valid number.
- A presence check only: an empty string or a list still passes.
- Checking the value, then storing the original: the over-long value is still saved.
- One route fixed while a sibling writes the same field: the update route still stores one character past the limit.
- A rule stricter than the project's own: `O'Brien` or a name in non-Latin script stops working. That is a regression.

## Find the intended limit

- Every place the rule is declared: forms, client code, schemas, column sizes and constraints, documentation, seeds.
  Every route that writes the field: create, update, import, administration.
- When declarations agree, enforce that rule. When they differ, enforce the narrowest one and keep every value seeds
  and callers already send; set `needs_owner` and name the inputs you now refuse. When there is none, do not add a
  rejection: set `needs_owner`.
- The reach question: when the field is an identifier or a role, whether a valid plain value still selects another
  user's record or a higher role.
- Ask: "What is the rule for this field on every route that writes it?"

## Prove it

- Attack inputs: each rule broken once by a direct request on every route that writes the field. Assert the agreed
  error and no side effect.
- Ordinary inputs: the smallest and largest valid values, typical values with punctuation and non-Latin text, and every
  value seeds or fixtures hold.
- Unaffected control: a field of the same form without a declared rule behaves as before.
- Check each caller on its own. Remove the new check once and see the attack test fail.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A repair that the protection catalog does not list can still be correct. A rescan may then still report the item, and
the behavior tests decide. Each example enforces the same rule: a whole number from 1 to 9999, sent as a number or
as one to four ASCII digits; anything else, a boolean included, is refused.

**JavaScript and TypeScript.** Usual API: the project's schema validator or a hand check. Safe form below. Trap:
`parseInt('12abc', 10)` is `12` and `Number('')` is `0`.

```js
function parseQuantity(value) {
  const s = typeof value === 'number' ? String(value) : value;
  if (typeof s !== 'string' || !/^[0-9]{1,4}$/.test(s) || Number(s) < 1) throw new Error('quantity must be 1 to 9999');
  return Number(s);
}
module.exports = { parseQuantity };
```

**Python.** Usual API: the project's form or schema library, or a hand check. Safe form below. Trap: `int(" 12 ")` and
`int("١٢")` both return `12`.

```python
import re
def parse_quantity(value):
    if isinstance(value, int) and not isinstance(value, bool):
        value = str(value)
    if not isinstance(value, str) or not re.fullmatch(r"[0-9]{1,4}", value) or int(value) < 1:
        raise ValueError("quantity must be 1 to 9999")
    return int(value)
```

**PHP.** Usual API: `filter_var`, `is_numeric` or a framework validator. Safe form below. Trap: `filter_var($v,
FILTER_VALIDATE_INT)` trims blanks and accepts `+12` and `true`; `is_numeric` accepts `"1e3"`.

```php
<?php
function parse_quantity(mixed $value): int {
    $s = is_int($value) ? (string) $value : $value;
    if (!is_string($s) || !preg_match('/\A[0-9]{1,4}\z/', $s) || (int) $s < 1) {
        throw new ValueError('quantity must be 1 to 9999');
    }
    return (int) $s;
}
```
