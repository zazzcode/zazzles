# Contain file paths under a fixed root

Strategy `contain-file-paths` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A value from outside the code chooses a file path that can leave the intended directory. An attacker reads, overwrites
or deletes files the route never meant to touch: configuration, keys, code, or another user's files.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

**Harmless input.** Put a marker file one level above the root. Send `../` plus its name, its absolute path, and
`%2e%2e%2f` plus its name when the code decodes. Point writes and deletes at a temporary directory only.

**Protections that count**, on the same value on every path before the file operation: a fixed list of plain names; one
name, after the last decode, refused when empty or holding `/`, `\`, `:`, `..` or a NUL byte, then joined to the
constant root; a resolved path that starts with the root plus a separator, or whose path relative to the root neither
starts with a climb nor is absolute; a framework root option set to a constant directory of served files. Joining,
normalizing, removing `..`, a prefix test without a separator, a cast, a length limit or a later error handler do not.

## Repair

- Prefer not to accept a path. Map an identifier to a file the server chose, from a fixed list or a stored record.
- Otherwise fix the root: a constant absolute directory, resolved once. Join the value, resolve the result, and reject
  unless it is below the root plus a separator. Resolve symbolic links too when links in the directory can point out.
- Check after the last decode, and pass the checked variable itself to the file call. For a write, the file does not
  exist yet: check its resolved parent directory, then add one checked name.
- For a name the caller invents, follow [Keep ordinary input working](../sources.md#keep-ordinary-input-working). Reject
  with the route's ordinary not-found response, without the resolved path.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- Removing `../` in one pass: `....//secret` becomes `../secret`.
- Rejecting `..` while an absolute value can replace the root: `/etc/hostname` still works.
- A prefix test without a separator: under root `/srv/files`, `../files-old/secret` passes.
- A check before a decode: `%2e%2e%2fsecret` passes the check and climbs after decoding.
- Checking a cleaned copy but opening the original, or another field still choosing the directory: `../secret` works.
- Containment repaired while all users share the root: another user's plain file name still works (reach question).
- An allowed set narrower than ordinary names: `Q3 report (final).pdf` stops working, a regression.

## Find the intended limit

- The directory: constants and configuration, the upload destination, static serving, and sibling routes on the same
  directory. Use the root they agree on.
- The ordinary names: every name the project writes there or links to (uploads, seeds, pages). Keep each form working.
- Ownership, for the reach question: a record mapping files to owners, a per-user directory, or a sibling route that
  filters by owner. Apply one consistent rule with its own failing test and name where it came from.
- When the sources disagree or show nothing, the disposition is `needs_owner`. Ask: "Which directory may this route
  use, and may one user reach another user's files there?"

## Prove it

- Attack inputs: the relative climb, the absolute path, the encoded climb, and another user's file name when files have
  owners. Assert that the marker file was not read, written or deleted.
- Ordinary inputs: one test per distinct ordinary name form, with the same response as before.
- Unaffected control: a sibling route on the same directory behaves as before. Check each caller on its own. Remove the
  new check once and see the attack test fail.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A repair that the protection catalog does not list can still be correct. A rescan may then still report the item, and
the behavior tests decide.

**JavaScript and TypeScript.** Usual API: `fs`, `path`. Safe form: `path.js.relative` or `path.js.prefix_boundary` as
the catalog states. The helper below is not a catalog form; it keeps `..hidden` and is lexical, so use `fs.realpathSync`
first when links can point out. Trap: `path.resolve(BASE, '/etc/hostname')` is absolute.

```js
const fs = require('fs'), path = require('path');
const BASE = path.resolve('/srv/files');
function readShared(name) {
  const p = path.resolve(BASE, name);
  const rel = path.relative(BASE, p);
  if (rel === '' || rel === '..' || rel.startsWith(`..${path.sep}`) || path.isAbsolute(rel)) throw new Error('missing');
  return fs.readFileSync(p);
}
```

**Python.** Usual API: `open`, `pathlib`. Safe form: `os.path.realpath`, then `os.path.commonpath`, with the root
resolved alike. Trap: `Path.is_relative_to` is lexical: `Path("/srv/files/../etc").is_relative_to("/srv/files")` is
`True`.

```python
import os
BASE = os.path.realpath("/srv/files")
def read_shared(name):
    p = os.path.realpath(os.path.join(BASE, name))
    if p == BASE or os.path.commonpath([BASE, p]) != BASE:
        raise FileNotFoundError(name)
    with open(p, "rb") as f: return f.read()
```

**PHP.** Usual API: `file_get_contents`, `fopen`, `include`. Safe form: `realpath`, then `str_starts_with` against the
root plus `DIRECTORY_SEPARATOR`. The decision model judges it. Trap: `realpath` returns `false` for a file that does not
exist, so a write must resolve the directory instead.

```php
<?php
function read_shared(string $name): string {
    $base = realpath('/srv/files') ?: throw new RuntimeException('root missing');
    $p = realpath($base . DIRECTORY_SEPARATOR . $name);
    if ($p === false || !str_starts_with($p, $base . DIRECTORY_SEPARATOR)) throw new RuntimeException('not found');
    return file_get_contents($p);
}
```
