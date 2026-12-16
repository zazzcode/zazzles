# Keep outside keys away from object prototypes

This weakness exists only in JavaScript and TypeScript, whose objects inherit from shared prototypes, so this card names
them in every section. Python and PHP have no such prototypes; their entries below say what reaches a like effect there.

Strategy `guard-object-keys` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A key from outside the code reaches a prototype lookup and a later write. An attacker adds or changes a property that
every object inherits, which can turn on a flag such as `isAdmin`, change options other code reads, or crash a service.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

**Harmless input.** In a test that runs the code in the same process, send `{"__proto__":{"zqPolluted":"yes"}}`,
`{"constructor":{"prototype":{"zqPolluted":"yes"}}}`, and for path forms `__proto__.zqPolluted`. Assert whether
`({}).zqPolluted` is `"yes"`, then delete `Object.prototype.zqPolluted` so other tests stay clean.

**Protections that count**, at every level of the walk or merge: a fixed list of permitted keys; a rejection of
`__proto__`, `constructor` and `prototype` after a check that the key is a string; an own-property check that skips
every key the target does not already own; containers created with `Object.create(null)` or a `Map` at every level; a
library version without the flaw. A check of `__proto__` alone, a check at the top level only, or an own-property check
that creates the key when it is missing do not count.

## Repair

- Prefer not to merge or walk outside keys at all: copy the named fields the route expects, as in
  [copy-named-fields](copy-named-fields.md).
- When free keys are a feature, such as user settings, keep them in a `Map` or in `Object.create(null)` objects at
  every level, and reject the three names at every level after checking that each key is a string.
- For a library merge or set function, a newer version is a dependency change: hold it unless authorized, or replace the
  call with guarded code.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- Blocking `__proto__` only: `{"constructor":{"prototype":{"zqPolluted":"yes"}}}` still pollutes.
- Checking the top level only: `{"a":{"__proto__":{"zqPolluted":"yes"}}}` pollutes during the nested merge.
- Comparing path parts with `'__proto__'` when a part can be an array: `[["__proto__"], "zqPolluted"]` passes and still
  names that key in the lookup.
- `Object.assign({}, parsed)` with `{"__proto__":{"zqPolluted":"yes"}}`: no global change, but the copy now inherits
  `zqPolluted`. Spread syntax copies the key as a plain own property instead.
- An allowed set narrower than ordinary keys: a settings key such as `font-size` stops working. That is a regression.

## Find the intended limit

- The keys callers send: client forms and code, default settings, the stored document's shape, and sibling routes that
  write the same object.
- Where the merged object goes: when it is saved or used for decisions, the reach question asks whether a plain key can
  still set another user's data or a field such as a role. Name them as [copy-named-fields](copy-named-fields.md) says.
- When the sources disagree or show nothing, the disposition is `needs_owner`. Ask: "Which keys may this request set?"

## Prove it

- Attack inputs: each input above, by body and by path form, on every route that reaches the merge or walk. Assert
  that `({}).zqPolluted` stays `undefined` and that the result object does not inherit it.
- Ordinary inputs: nested settings and every key form callers send, with the same stored result as before.
- Unaffected control: a sibling route that writes the same object behaves as before.
- Check each caller on its own. Remove the new guard once and see the attack test fail.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A repair that the protection catalog does not list can still be correct. A rescan may then still report the item, and
the behavior tests decide.

**JavaScript and TypeScript.** Usual API: a hand-written merge or path walk, Lodash `merge` or `set`. Safe form below.
The scanner reads guards of a few listed shapes only. Trap: `JSON.parse` keeps `__proto__` as a plain own key, so the
parsed object looks harmless; the later merge or assignment is where the prototype changes.

```js
const BLOCKED = new Set(['__proto__', 'constructor', 'prototype']);
function setPath(target, parts, value) {
  if (!Array.isArray(parts) || parts.length === 0) throw new Error('invalid path');
  let node = target;
  for (let i = 0; i < parts.length; i++) {
    const key = parts[i];
    if (typeof key !== 'string' || BLOCKED.has(key)) throw new Error('invalid key');
    if (i === parts.length - 1) { node[key] = value; return target; }
    const next = Object.hasOwn(node, key) ? node[key] : undefined;
    if (typeof next !== 'object' || next === null) node[key] = Object.create(null);
    node = node[key];
  }
  return target;
}
module.exports = { setPath };
```

**Python.** No note is needed for prototypes: Python objects have none that a key reaches, and `d["__proto__"]` is a
plain dictionary key. A merge that walks request-chosen names with `getattr` and `setattr` can still reach `__class__`
and, through `__init__.__globals__`, module globals (checked on Python 3.14): copy named fields as
[copy-named-fields](copy-named-fields.md) says.

**PHP.** No note is needed: PHP arrays are values and its objects have no prototype, so `$a['__proto__']` is a plain key
and a write below it changes no other array or object (checked on PHP 8.6). A request that chooses property names is
the pattern of [copy-named-fields](copy-named-fields.md).
