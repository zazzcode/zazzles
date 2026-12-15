# Restrict stored upload types and names

Strategy `restrict-stored-files` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

An upload keeps a type or extension the client chose. An attacker stores a file that the server then runs as code, or
that browsers open as a page of this site with the attacker's script.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

**Harmless input.** Upload `zq.html` holding `<i>zq</i>` with the declared type `image/png`, and a file with the
extension the server runs as code that only prints `zq`. Write to a test directory. Then request each stored file where
the application serves it: assert the content type, and that `zq` was not printed by the server or rendered as markup.

**Protections that count**, on every path that stores or serves the file, one of: a stored name the server generates,
with an extension from a fixed list held in code and nothing kept from the client's name; or storage that nothing serves
or runs directly, with every route that returns the file setting a content type from a fixed list, never from the name.
Either way, listed types that browsers render as pages are served with `nosniff` and as downloads. A declared type,
forbidden extensions, a substring test on the name, or a content check do not count.

## Repair

- Generate the stored name on the server, such as a random identifier. Keep the client's name only as data in the
  record, and encode it where it is shown.
- Take the last extension, lower-cased, and look it up in a fixed list held in code. Store the extension from the list,
  never the client's text. Refuse anything not listed.
- Store outside every directory the web server serves or runs. Serve uploads through a route that sets the content type
  from the list, `X-Content-Type-Options: nosniff`, and a download disposition for types browsers render as pages.
- Path containment is a separate claim: see [contain-file-paths](contain-file-paths.md).
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- Checking the declared type: `zq.html` sent as `image/png` passes.
- A list of forbidden extensions: `zq.HTML`, `zq.htm`, `zq.svg` and `zq.xhtml` are not on it, and all can carry script.
- A substring test for `.jpg`: `zq.jpg.html` passes.
- A random name with the client's extension appended: `4f1c….html` still renders as a page.
- A content check that keeps the client's name: a valid image with markup after its data, named `zq.html`, passes.
- Some web servers act on every recognized extension in a name, not only the last: `zq.<server script>.jpg` can still
  run. Store the generated name only.
- An allowed set narrower than ordinary uploads: `photo.JPEG` stops working. That is a regression.

## Find the intended limit

- The types the feature needs: accept attributes and help text of upload forms, seeds and fixtures of stored files,
  code that reads the files later, and sibling upload routes.
- Where files are served: static directory settings, server configuration and the routes that return uploads.
- Who may open an upload: the reach question asks whether a plain stored name or identifier reaches another user's file.
- When the sources disagree or show nothing, the disposition is `needs_owner`. Ask: "Which file types may users upload
  here, and who may open them?"

## Prove it

- Attack inputs: every upload in "Looks fixed, is not". Request each stored file and assert the fixed content type, no
  server output and no rendered markup.
- Ordinary inputs: one upload per allowed type, with upper- and lower-case extensions, and the page that shows it.
- Unaffected control: a sibling upload or download route behaves as before.
- Check each caller on its own. Restore the old naming once and see the attack test fail.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A repair that the protection catalog does not list can still be correct. A rescan may then still report the item, and
the behavior tests decide.

**JavaScript and TypeScript.** Usual API: multer disk storage. Safe form: a `filename` callback returning the name
below. Trap: multer adds no extension, so appending `path.extname(file.originalname)` keeps the user's extension.

```js
const crypto = require('crypto');
const path = require('path');
const EXT = new Map([['.png', '.png'], ['.jpg', '.jpg'], ['.jpeg', '.jpg'], ['.pdf', '.pdf']]);
function storedName(originalName) {
  const ext = EXT.get(path.extname(originalName).toLowerCase());
  if (!ext) throw new Error('file type not allowed');
  return crypto.randomUUID() + ext;
}
module.exports = { storedName };
```

**Python.** Usual API: Werkzeug `FileStorage.save`. Safe form below. Trap: `secure_filename` keeps letters, digits, `.`,
`_` and `-`, so it keeps the client's extension.

```python
import os
import secrets
EXT = {".png": ".png", ".jpg": ".jpg", ".jpeg": ".jpg", ".pdf": ".pdf"}
def stored_name(original_name):
    ext = EXT.get(os.path.splitext(original_name)[1].lower())
    if ext is None:
        raise ValueError("file type not allowed")
    return secrets.token_hex(16) + ext
```

**PHP.** Usual API: `move_uploaded_file`. Safe form below. Trap: `$_FILES['f']['type']` comes from the browser and PHP
does not check it.

```php
<?php
function stored_name(string $original): string {
    $map = ['png' => 'png', 'jpg' => 'jpg', 'jpeg' => 'jpg', 'pdf' => 'pdf'];
    $ext = $map[strtolower(pathinfo($original, PATHINFO_EXTENSION))] ?? null;
    if ($ext === null) throw new ValueError('file type not allowed');
    return bin2hex(random_bytes(16)) . '.' . $ext;
}
```
