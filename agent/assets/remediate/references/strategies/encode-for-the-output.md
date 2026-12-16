# Encode for the output context

Strategy `encode-for-the-output` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

Untrusted text reaches browser markup or script without the encoding its context needs. An attacker runs script in
another user's browser and acts with that user's session or reads what the page shows.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

**Harmless input**, by where the value lands: `<i>zq</i>` in text, `" data-zq="1` in a quoted attribute,
`javascript:void(0)` in a link, `</script><i>zq</i>` in script. Parse the response: no new element or attribute.

**Protections that count**, on every path to this output: escaped template output or a fitting encoder, only in text, in
a quoted attribute that holds no URL, script or style, or in a quoted URL attribute after fixed text that starts with
`/` and a letter or digit or sets the scheme and host; a URL scheme allow-list after parsing, then encoding; script data
as one complete serialized expression with `<` escaped; an allow-list sanitizer where markup is intended, in text only.
Type checks, length limits, removing `<script>`, or encoding in an event handler, style, unquoted attribute or a URL
whose start the value chooses do not count: the browser decodes entities there before it uses the value.

## Repair

- Name the context of each place the value lands: text, quoted attribute, URL, script, style, unquoted attribute.
- Use the renderer's escaped output and remove the raw marker. Encode when writing output, never when storing input.
- Text, and quoted attributes without a URL, script or style: encode `&`, `<`, `>`, `"` and `'`. Quote every attribute.
- URLs: parse, allow only the schemes the project uses (usually `http`, `https`, `mailto`, or relative), then encode.
- Script: keep values out of code. Pass data as a complete serialized expression with `<` escaped, or in a data
  attribute. Never place outside values in event handlers or style.
- Formatted text is a separate decision: an allow-list sanitizer only when the project shows it wants formatting.
- Follow the indexed standard for "Repairing reflected text or changing a shared renderer" (starter `text-output.md`).
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- Removing `<script>`: `<img src=x onerror=console.log(1)>` needs no script tag.
- Entity encoding in a link: `javascript:void(0)` passes unchanged and runs on click.
- Entity encoding in an event handler: `');console.log(1);('` arrives encoded, is decoded, and runs.
- Encoding in an unquoted attribute: `x onmouseover=console.log(1)` adds an attribute, because spaces stay.
- Escaping quotes for a script string without escaping `<`: `</script><i>zq</i>` closes the element.
- One output fixed, another raw: the same stored value on a second page or in an email still renders markup.
- Browser code that reads the text and writes it back as markup: `&lt;i&gt;` becomes `<i>` again.
- Encoding on input: `Tom & Jerry` shows as `Tom &amp; Jerry` on pages that escape again. That is a regression.

## Find the intended limit

- Is markup intended? Look at the field's editor, seeds and fixtures, help text, and other pages that show the same
  value. Escaped everywhere else means plain text here too.
- Which URL schemes and hosts do the project's own links use? Keep those working.
- For a stored value, the reach question asks who can write it: find every write path and who may call it.
- When the project shows both plain and formatted use, the disposition is `needs_owner`. Ask: "Should this field
  allow formatting, and which elements and attributes?"

## Prove it

- Attack inputs: the harmless input for every context the value reaches, through every write path of a stored value.
- Ordinary inputs: `Tom & Jerry`, `O'Brien "Jr."`, `a < b`, non-Latin text and an empty value render literally, once.
- Unaffected control: another page that uses the same renderer looks the same as before.
- Check each caller and each output on its own. Remove the encoding once and see the attack test fail.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A repair that the protection catalog does not list can still be correct. A rescan may then still report the item, and
the behavior tests decide.

**JavaScript and TypeScript.** Usual API: a template engine or a component library. Safe forms: EJS `<%= %>`
(`xss.js.ejs-escaped-output`), Handlebars `{{ }}` (`xss.js.handlebars-escaped-output`), a React text child
(`xss.js.react-text-child`), `escapeHtml` from escape-html (`xss.js.escape-html`), and script data as below
(`xss.js.json-script-escape`). A rescan records them when written exactly as the catalog states; this helper is not one.
Trap: EJS `<%- %>`, Handlebars `{{{ }}}` and `dangerouslySetInnerHTML` are raw.

```js
function dataScript(value) {
  return `<script>const data = ${JSON.stringify(value ?? null).replace(/</g, '\\u003c')};</script>`;
}
module.exports = { dataScript };
```

**Python.** Usual API: Jinja templates through Flask, or `html.escape`. Safe form: Flask autoescapes templates ending in
`.html`, `.htm`, `.xml`, `.xhtml` and `.svg`; `html.escape` encodes all five characters by default. Trap:
`Markup(value)` or the `|safe` filter turns escaping off for that value.

```python
import html
def greeting(name):
    return "<p>Hello, " + html.escape(name) + "</p>"
```

**PHP.** Usual API: `echo` with `htmlspecialchars`. Safe form: pass the flags and charset explicitly. A rescan records
the encoding; the decision model judges the context. Trap: before PHP 8.1 the default flags left `'` unencoded, so a
single-quoted attribute could be closed.

```php
<?php
function greeting(string $name): string {
    return '<p>Hello, ' . htmlspecialchars($name, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8') . '</p>';
}
```
