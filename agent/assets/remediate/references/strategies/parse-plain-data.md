# Parse outside bytes as plain data

Strategy `parse-plain-data` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

Bytes from outside the code reach a deserializer that can create objects whose types or behavior the data chooses. An
attacker runs code on the server while it loads the data, or plants objects whose methods act later.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

**Harmless input.** A document in the same format that names a type or function whose only effect is to create a marker
file in a temporary directory. When you cannot build one, a document that names any type the project defines: assert
whether an object of that type comes back. Never use a payload that reaches outside the test environment.

**Protections that count**, on every path before loading: a parser that yields only plain data (maps, lists, strings,
numbers, booleans, null, standard dates and bytes); a loader limited to those types, not one limited by a list of
classes, even an empty one; a signature with a key kept outside the code that only the server holds, checked in constant
time before loading, on data only the server wrote. Decoding, a format or header check, an unkeyed hash, a type check
after loading, or a caught error do not count.

## Repair

- Replace the loader with a plain-data parser of a format that cannot name types. Build the project's objects in code
  from the parsed fields, checking each one.
- When the server wrote the bytes and must read the old format back (a cookie, a cached or stored value), sign them
  with a key kept outside the code, compare signatures in constant time before loading, and refuse anything unsigned.
- Stored data in the old format needs a migration: follow the [refactor guide](../migration.md).
- A list of permitted classes is a last resort, not a repair, when a plain format can carry the data.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- Checking the encoding or the format's header: a crafted document with a valid header still loads its types.
- An unkeyed hash next to the data: the attacker computes the hash of their own document.
- A signing key in the source code, the repository or a response: the attacker signs their own document.
- A type check after loading: the object was built and its loading hooks already wrote the marker.
- A plain format that cannot carry what callers already store, such as dates or binary values, or old stored values
  that no longer load: an ordinary saved document fails. That is a regression.

## Find the intended limit

- Who writes these bytes: the server's own serializer, a client, another service. Only data the server wrote and signed
  may keep a format that names types.
- What the data holds: the fields of ordinary documents in fixtures, seeds, clients and stored values.
- After the repair, the parsed fields are still outside values: the reach question asks whether a plain identifier in
  them selects another user's record.
- When the sources disagree or show nothing, the disposition is `needs_owner`. Ask: "Is this data written only by the
  server, and must values already stored stay readable?"

## Prove it

- Attack inputs: the marker document, and a document naming a project type. Assert no marker file and no object of
  that type, through every route that loads the data.
- Ordinary inputs: each document form callers send or the project stored before, with the same result as before.
- Unaffected control: a sibling route that reads the same data behaves as before.
- Check each caller on its own. Restore the old loader once and see the attack test fail.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A repair that the protection catalog does not list can still be correct. A rescan may then still report the item, and
the behavior tests decide.

**JavaScript and TypeScript.** Usual API: `JSON.parse`, js-yaml. Safe form: `JSON.parse`, which a rescan does not
report, or js-yaml 4 `load`. Trap: js-yaml before 4.0.0 loaded `!!js/function` with `load`; 4.x moved those types to a
separate package.

```js
function parseSettings(text) {
  const data = JSON.parse(text);
  if (typeof data !== 'object' || data === null || Array.isArray(data)) throw new Error('invalid settings');
  const theme = data.theme ?? 'light', size = data.pageSize ?? 20;
  if (!['light', 'dark'].includes(theme) || !Number.isInteger(size)
    || size < 1 || size > 100) throw new Error('invalid settings');
  return { theme, pageSize: size };
}
```

**Python.** Usual API: `pickle`, PyYAML, `json`. Safe form: `json.loads` or `yaml.safe_load`; a rescan reports neither.
Trap: `pickle.loads` can run code while it loads, and so can `yaml.load` with an unsafe loader.

```python
import json
def parse_settings(text):
    data = json.loads(text)
    theme = "light" if not isinstance(data, dict) or data.get("theme") is None else data["theme"]
    size = 20 if not isinstance(data, dict) or data.get("pageSize") is None else data["pageSize"]
    if not isinstance(data, dict) or theme not in ("light", "dark") or type(size) is not int or not 1 <= size <= 100:
        raise ValueError("invalid settings")
    return {"theme": theme, "pageSize": size}
```

**PHP.** Usual API: `unserialize`, `json_decode`. Safe form: `json_decode` with `JSON_THROW_ON_ERROR`. Trap: the PHP
manual says not to pass untrusted input to `unserialize` whatever `allowed_classes` holds; a rescan may stop reporting
`['allowed_classes' => false]`, and it is still not the repair.

```php
<?php
function parse_settings(string $text): array {
    $data = json_decode($text, false, 32, JSON_THROW_ON_ERROR);
    [$theme, $size] = [$data->theme ?? 'light', $data->pageSize ?? 20];
    if (!$data instanceof stdClass || !in_array($theme, ['light', 'dark'], true)
        || !is_int($size) || $size < 1 || $size > 100) throw new ValueError('invalid settings');
    return ['theme' => $theme, 'pageSize' => $size];
}
```
