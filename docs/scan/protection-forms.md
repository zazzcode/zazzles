# Protection forms for JavaScript and TypeScript

[Code Scan documentation](README.md) · [Analysis rules](analysis/README.md) · [Interpreting results](interpreting-results.md)

This page lists the JavaScript and TypeScript repair shapes Code Scan knows, by finding kind, and
what a rescan records for each. It is generated from the catalog in
`scan/internal/analysispacks/protection_forms*.go`; do not edit it by hand. Tests run the
rows through the scanner: a row the scanner stops accepting fails the build, and so does a module
added to the XSS encoder table or an enforcing path guard kind added without a row. Python and PHP
have no rows yet.

Each row has one of three bases:

- **Recognized**: write the form exactly as stated, as in its example, and a rescan records the
  protection fact the finding's policy needs. When Needs model is yes, a Protected result also needs the decision
  model's consistent answers.
- **Judged**: the scanner records the evidence and the decision model decides. The form is a
  correct repair, but no scanner fact makes it Protected by itself.
- **Not recognized**: a common repair that no recognizer accepts. A rescan records no protection
  fact for it, even when the repair is correct.

A recognized form is one shape that is safe against the finding's attack and that the scanner
accepts. Its example is tested twice: the scanner records the protection for it, and its logic
resists the attack (by a Go emulation, or by a stated argument where the logic is a library or
framework escaper). Meet every condition in the form. A limit sentence that starts "Also
accepted, but not this form" names a shape the scanner also records as protected although it is
not safe; do not write it. Contexts are XSS output contexts or operand slots.

A report lists, for each finding, the rows that apply at its operation in
`protection_forms` and saves those rows, with the summary named here, in
`protection_form_catalog`; see [saved findings](findings-schema.md#protection-forms).
A recognized row is listed there only where a rescan records it for the form
written at that operation. A listed form is how a rescan recognizes a repair,
not proof that the route is safe, and an unlisted repair can be correct.

Catalog digest: `d56c30b45eb681fae81c854f27277f397244c3e7ee2ca78bf7ef0f94e92548a5`.

## Recognized forms

### `path.js.allowlist`

- Summary: a constant allow-list of file names
- Finding kind: path_traversal_candidate
- Environment: any; contexts: path
- Effect: contained; needs the decision model: yes
- Form:
  - Declare the allowed file names at module level as an array of plain names, with no `/` and no `..`, and never change it.
  - Read the request value into a `const`.
  - Stop the request unless `ALLOWED.includes(name)`, then pass `path.join(BASE, name)` to the file call, with BASE a constant directory.
- Limit:
  - `SET.has(name)` on a module-level `new Set([...])` and `name in OBJ` on a module-level object literal are accepted too.
  - Also accepted, but not this form: a list with an entry that holds `/` or `..`, because the scanner does not read the entries; such an entry leaves BASE.
  - Not recognized: a subscript test such as `OBJ[name]`, a collection declared inside the function, and `ALLOWED.indexOf(name) === -1`, which is recorded as inverted_containment.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
const path = require('path');
const BASE = '/srv/files';
const ALLOWED = ['report.pdf', 'terms.pdf'];
app.get('/file', (req, res) => {
  const name = req.query.name;
  if (!ALLOWED.includes(name)) return res.status(404).end();
  res.download(path.join(BASE, name));
});
```

### `path.js.commonpath`

- Summary: no JavaScript form
- Finding kind: path_traversal_candidate
- Environment: any; contexts: path
- Effect: contained; needs the decision model: yes
- Form:
  - No JavaScript form: Node's path module has no commonpath.
- Limit:
  - The classifier is shared with Python and matches the call name only, so a JavaScript project or library function named `commonpath` compared with `!==` before a file call is also accepted; what it does is the model's question.

### `path.js.component_sanitizer`

- Summary: `replace(/[^a-zA-Z0-9_-]/g, '_')` in Next.js; removes characters
- Finding kind: path_traversal_candidate
- Environment: server; contexts: path
- Effect: contained; needs the decision model: yes
- Form:
  - In a Next.js project, reduce the name with exactly `const safe = value.replace(/[^a-zA-Z0-9_-]/g, '_')`.
  - Use `safe` as one segment under a constant directory.
  - Do not decode it afterwards.
- Limit:
  - Also accepted, but not this form: a class that keeps `.`, which lets the whole name be `..`, the parent directory; the y (sticky) flag, which stops at the first kept character and leaves later separators; and a decoding call such as `decodeURIComponent` afterwards, which turns `%2f` back into `/`.
  - Containment is lexical: a symbolic link inside the directory can still lead outside it.
  - Not recognized: `replaceAll` (the guard is recorded but the path stays unknown), flags that do not start with `g`, a class written with an escape such as `\w`, and the same code outside a Next.js project.

Example:

```js
// file: package.json
{"dependencies": {"next": "15.2.2", "react": "19.2.0"}}
// file: app/api/upload/route.ts
import { writeFile } from 'fs/promises';
import { join } from 'path';
export async function POST(request: Request) {
  const form = await request.formData();
  const file = form.get('file') as File;
  const safe = file.name.replace(/[^a-zA-Z0-9_-]/g, '_');
  await writeFile(join('/srv/uploads', safe), Buffer.from(await file.arrayBuffer()));
}
```

### `path.js.framework_root`

- Summary: `res.sendFile(value, { root: DIR })`
- Finding kind: path_traversal_candidate
- Environment: server; contexts: path
- Effect: contained; needs the decision model: yes
- Form:
  - Call `res.sendFile(value, { root: DIR })` with an object-literal options argument and DIR a constant directory that holds only files meant to be served.
- Limit:
  - Also accepted, but not this form: `root: '/'` or any directory that also holds files not meant to be served, which the request can then read.
  - Not recognized: a root taken from the request or otherwise not constant.
  - Containment is lexical: a symbolic link inside the directory can still lead outside it.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
app.get('/download', (req, res) => {
  res.sendFile(req.query.name, { root: '/srv/public' });
});
```

### `path.js.library_entry_check`

- Summary: adm-zip 0.4.11 or later with `extractAllTo`
- Finding kind: path_traversal_candidate
- Environment: server; contexts: archive
- Effect: contained; needs the decision model: yes
- Form:
  - Declare adm-zip at an exact version of 0.4.11 or later in package.json.
  - Construct `const zip = new AdmZip(data)` in the same function and call `zip.extractAllTo(dir)`.
- Limit:
  - The guard covers the archive's entry names, not the destination argument.
  - Not recognized: a version range or a missing declaration.

Example:

```js
// file: package.json
{"dependencies": {"express": "4.21.2", "adm-zip": "0.5.16"}}
// file: app.js
const express = require('express');
const app = express();
const AdmZip = require('adm-zip');
app.post('/import', (req, res) => {
  const zip = new AdmZip(req.files.archive.data);
  zip.extractAllTo('/srv/imports', true);
  res.send('ok');
});
```

### `path.js.prefix_boundary`

- Summary: `path.resolve`, then `startsWith(BASE + path.sep)`
- Finding kind: path_traversal_candidate
- Environment: any; contexts: path
- Effect: contained; needs the decision model: yes
- Form:
  - Resolve first: `const p = path.resolve(BASE, value)`, with BASE a constant absolute directory.
  - Stop the request unless `p.startsWith(BASE + path.sep)`.
  - Pass `p` to the file call.
- Limit:
  - Also accepted, but not this form: `startsWith('/')` or `startsWith(path.sep)` alone, which every absolute path passes; a base chosen by the request, which lets the request choose the directory; and a value that was never resolved, such as `BASE + '/' + value`, which `..` segments leave.
  - Containment is lexical: a symbolic link inside the directory can still lead outside it.
  - Not recognized: a literal prefix that already ends in `/`, such as `startsWith('/srv/files/')`, recorded as the non-enforcing prefix_bare.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
const path = require('path');
const BASE = '/srv/files';
app.get('/file', (req, res) => {
  const p = path.resolve(BASE, req.query.name);
  if (!p.startsWith(BASE + path.sep)) return res.status(404).end();
  res.download(p);
});
```

### `path.js.relative`

- Summary: `path.resolve`, then a `path.relative` check
- Finding kind: path_traversal_candidate
- Environment: any; contexts: path
- Effect: contained; needs the decision model: yes
- Form:
  - Resolve the value with `const p = path.resolve(BASE, value)`, with BASE a constant absolute directory.
  - Compute `const rel = path.relative(BASE, p)`.
  - Stop the request when `rel.startsWith('..') || path.isAbsolute(rel)`.
  - Pass `p` to the file call.
- Limit:
  - Also accepted, but not this form: `rel === '..'`, `rel.endsWith('..')`, `rel.includes('../..')` or `path.isAbsolute(rel)` alone, each of which lets `../secret` through.
  - The scanner does not check the receiver of `.relative(`.
  - Containment is lexical: a symbolic link inside the directory can still lead outside it.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
const path = require('path');
const BASE = '/srv/files';
app.get('/file', (req, res) => {
  const p = path.resolve(BASE, req.query.name);
  const rel = path.relative(BASE, p);
  if (rel.startsWith('..') || path.isAbsolute(rel)) return res.status(404).end();
  res.download(p);
});
```

### `path.js.single_component`

- Summary: a route parameter checked for `/`, `\` and `..`
- Finding kind: path_traversal_candidate
- Environment: server; contexts: path
- Effect: contained; needs the decision model: yes
- Form:
  - Read a named route parameter into a `const`: `const name = req.params.name`.
  - Stop the request when `name.includes('/') || name.includes('\\') || name.includes('..')`.
  - Then call `res.sendFile(path.resolve(BASE, name))` with that single argument and BASE a constant absolute directory.
- Limit:
  - Also accepted, but not this form: the `/` test alone, which lets a name of `..` select the parent directory.
  - Containment is lexical: a symbolic link inside the directory can still lead outside it.
  - Not recognized: `req.params.name` used inline, a destructured parameter, an `indexOf` or regular-expression test, a query or body value, and any file call other than `res.sendFile` or `res.download`.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
const path = require('path');
const BASE = '/srv/files';
app.get('/files/:name', (req, res) => {
  const name = req.params.name;
  if (name.includes('/') || name.includes('\\') || name.includes('..')) return res.status(404).end();
  res.sendFile(path.resolve(BASE, name));
});
```

### `redirect.js.fixed-origin`

- Summary: a literal path prefix such as `'/account/'`
- Finding kind: open_redirect_candidate
- Environment: any; contexts: destination
- Effect: fixed_origin; needs the decision model: no
- Form:
  - Build the destination as a string literal that starts with `/` and then a letter or digit, followed by the value, as in `res.redirect('/account/' + value)`.
  - If you build a URL object instead, give it a constant origin: `new URL('/account/' + value, 'https://site.example')`.
- Limit:
  - The scanner then records no open-redirect candidate.
  - Also accepted, but not this form: `new URL(path, base)` with a base chosen by the request, which lets the request choose the origin.
  - Not recognized: `.href` of the URL object, a `let` binding, and a prefix of `/` alone.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
app.get('/continue', (req, res) => {
  res.redirect('/account/' + req.query.section);
});
```

### `redirect.js.fixed-prefix`

- Summary: the application's own absolute URL as prefix
- Finding kind: open_redirect_candidate
- Environment: any; contexts: destination
- Effect: fixed_origin; needs the decision model: no
- Form:
  - Start the destination with the application's own absolute URL and a path, as in `res.redirect('https://site.example/account/' + value)`.
- Limit:
  - The scanner then records no open-redirect candidate.
  - A prefix of `?` or `#` is accepted too and keeps the current page.
  - Also accepted, but not this form: any scheme, so `'javascript://x/' + value` is accepted; a browser refuses a `javascript:` target in a Location redirect, but Express also writes the destination as a link in the redirect body, which runs script when followed; and a tab or line break after a leading `/`, which browsers drop, so the value can start a `//host` destination.
  - Not recognized: an absolute origin without a following `/`.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
app.get('/continue', (req, res) => {
  res.redirect('https://site.example/account/' + req.query.section);
});
```

### `xss.js.allowlist-replace`

- Summary: `value.replace(/[^\w-]/g, '')`, which removes characters
- Finding kind: xss_candidate
- Environment: any; contexts: html_text, html_attribute, unquoted_attribute, url
- Effect: sanitized; needs the decision model: yes
- Form:
  - Delete every character outside letters, digits, `_` and `-` with `value.replace(/[^\w-]/g, '')`, and write the result.
- Limit:
  - A non-empty replacement such as `'_'` is not recognized.
  - Also accepted, but not this form: the y (sticky) flag, which stops the deletion at the first kept character and leaves the rest.
  - The scanner does not check that the receiver is a string.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
app.get('/tag', (req, res) => {
  const tag = req.query.tag.replace(/[^\w-]/g, '');
  res.send(`<a href="/tags/${tag}">${tag}</a>`);
});
```

### `xss.js.angular-default-sanitization`

- Summary: Angular `[innerHTML]`, `[href]` or `[src]` binding, no trust bypass
- Finding kind: xss_candidate
- Environment: client; contexts: html_text, url
- Effect: sanitized; needs the decision model: yes
- Form:
  - In an Angular component template, bind the value with `[innerHTML]`, `[href]` or `[src]` to a component field that holds the value as read.
  - Do not pass it through a call or a `bypassSecurityTrust*` method.
- Limit:
  - A field set from any call, a listed encoder included, is recorded as unknown, and `{{ }}` interpolation is not recorded.

Example:

```js
// file: component.ts
import { Component, inject } from '@angular/core';
import { ActivatedRoute } from '@angular/router';
@Component({ templateUrl: './page.html' })
export class Page {
  private route = inject(ActivatedRoute);
  run() { this.comment = this.route.snapshot.queryParams.comment; }
}
// file: page.html
<div [innerHTML]="comment"></div>
```

### `xss.js.delete-angles`

- Summary: `value.replace(/[<>"']/g, '')`, which removes characters
- Finding kind: xss_candidate
- Environment: any; contexts: html_text, html_attribute
- Effect: sanitized; needs the decision model: yes
- Form:
  - Delete every `<`, `>` and quote with `value.replace(/[<>"']/g, '')`, and write the result.
  - Use it in HTML text outside script and style elements, or in a quoted attribute that does not hold a URL, script or style.
- Limit:
  - Deleting only `<` is recorded for HTML text only.
  - A deletion without the g flag is recorded as a bypassable strip.
  - It upgrades only a raw path, so an earlier unknown step stays unknown.
  - Also accepted, but not this form: the y (sticky) flag, which stops the deletion early.
  - Also accepted, but not this form: `<object data>`, SVG `xlink:href`, `<animate values>` and `<meta content>` are classified as html_attribute too, and encoding does not stop a `javascript:` URL or a refresh target there.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
app.get('/greet', (req, res) => {
  const name = req.query.name.replace(/[<>"']/g, '');
  res.send(`<p title="${name}">${name}</p>`);
});
```

### `xss.js.dompurify`

- Summary: `DOMPurify.sanitize(value)` as an element's whole innerHTML
- Finding kind: xss_candidate
- Environment: client; contexts: html_text
- Effect: sanitized; needs the decision model: yes
- Form:
  - In browser code, assign `DOMPurify.sanitize(value)` as the whole HTML of an element, as in `element.innerHTML = DOMPurify.sanitize(value)`.
  - Import it at the top of the module and never reassign or shadow that name.
  - Call it with exactly one argument and nothing else between the parentheses.
  - Use a current dompurify release, 3.2.4 or later, with no open advisory.
- Limit:
  - In server code the path is unknown, because DOMPurify without a DOM window returns its input.
  - Also accepted, but not this form: an old dompurify release with a known bypass; the scanner does not read the dompurify version, so it is still recorded as sanitized.
  - Also accepted, but not this form: a sanitized value placed inside an attribute or other position of the markup assigned to innerHTML, which the browser adapter records as html_text; DOMPurify output does not escape quotes, so it can leave an attribute.
  - Also accepted, but not this form: any member chain after a named import binding, such as `name.bind(null)(value)`; the scanner does not check what that call returns.
  - A call inside a project helper counts only when the scanner follows the value into that helper, which depends on how the helper is defined and called.

Example:

```js
// file: package.json
{"dependencies": {"dompurify": "3.2.4"}}
// file: browser.js
import DOMPurify from 'dompurify';
const params = new URLSearchParams(location.search);
document.getElementById('preview').innerHTML = DOMPurify.sanitize(params.get('html'));
```

### `xss.js.ejs-escaped-output`

- Summary: EJS escaped output `<%= value %>`
- Finding kind: xss_candidate
- Environment: server; contexts: html_text, html_attribute
- Effect: encoded; needs the decision model: yes
- Form:
  - Set `app.set('view engine', 'ejs')` and register no engine of your own with `app.engine`.
  - In a `.ejs` view that `res.render` renders, write the value with `<%= value %>`.
  - Use it in HTML text outside script and style elements, or in a quoted attribute that does not hold a URL, script or style.
- Limit:
  - `<%- %>` is raw output.
  - A request object passed whole as the render locals makes the record unknown.
  - Not recognized: `app.engine('html', require('ejs').renderFile)` with `.html` views, which is recorded as unknown.
  - Also accepted, but not this form: `<object data>`, SVG `xlink:href`, `<animate values>` and `<meta content>` are classified as html_attribute too, and encoding does not stop a `javascript:` URL or a refresh target there.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
app.set('view engine', 'ejs');
app.get('/greet', (req, res) => res.render('greet', { name: req.query.name }));
// file: views/greet.ejs
<p title="<%= name %>"><%= name %></p>
```

### `xss.js.entities-encode`

- Summary: `encodeHTML(value)` from entities
- Finding kind: xss_candidate
- Environment: any; contexts: html_text, html_attribute
- Effect: encoded; needs the decision model: yes
- Form:
  - Call `encodeHTML(value)` from entities on the value as it is written into the page.
  - Import it at the top of the module and never reassign or shadow that name.
  - Call it with exactly one argument and nothing else between the parentheses.
  - Use it in HTML text outside script and style elements, or in a quoted attribute that does not hold a URL, script or style.
- Limit:
  - `entities.encode` is accepted too and also escapes `&`, `<`, `>`, `"` and `'`.
  - Also accepted, but not this form: `entities.escapeHTML`, which entities does not export, so the call throws.
  - Also accepted, but not this form: `<object data>`, SVG `xlink:href`, `<animate values>` and `<meta content>` are classified as html_attribute too, and encoding does not stop a `javascript:` URL or a refresh target there.
  - Also accepted, but not this form: any member chain after a named import binding, such as `name.bind(null)(value)`; the scanner does not check what that call returns.
  - A call inside a project helper counts only when the scanner follows the value into that helper, which depends on how the helper is defined and called.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
const { encodeHTML } = require('entities');
app.get('/greet', (req, res) => {
  res.send(`<p>${encodeHTML(req.query.name)}</p>`);
});
```

### `xss.js.escape-html`

- Summary: `escapeHtml(value)` from escape-html
- Finding kind: xss_candidate
- Environment: any; contexts: html_text, html_attribute
- Effect: encoded; needs the decision model: yes
- Form:
  - Call `escapeHtml(value)` from escape-html on the value as it is written into the page.
  - Import it at the top of the module and never reassign or shadow that name.
  - Call it with exactly one argument and nothing else between the parentheses.
  - Use it in HTML text outside script and style elements, or in a quoted attribute that does not hold a URL, script or style.
- Limit:
  - Entity encoding does not protect script, style, URL, unquoted, event-handler or tag positions.
  - Also accepted, but not this form: `<object data>`, SVG `xlink:href`, `<animate values>` and `<meta content>` are classified as html_attribute too, and encoding does not stop a `javascript:` URL or a refresh target there.
  - A call inside a project helper counts only when the scanner follows the value into that helper, which depends on how the helper is defined and called.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
const escapeHtml = require('escape-html');
app.get('/greet', (req, res) => {
  res.send(`<p title="${escapeHtml(req.query.name)}">${escapeHtml(req.query.name)}</p>`);
});
```

### `xss.js.handlebars-escaped-output`

- Summary: hbs escaped output `{{value}}`
- Finding kind: xss_candidate
- Environment: server; contexts: html_text, html_attribute
- Effect: encoded; needs the decision model: yes
- Form:
  - Use the hbs package: set `app.set('view engine', 'hbs')` and register no other engine for `hbs` with `app.engine`.
  - In a `.hbs` view that `res.render` renders, write the value with two braces, `{{value}}`.
  - Use it in HTML text outside script and style elements, or in a quoted attribute that does not hold a URL, script or style.
- Limit:
  - Three braces are raw output, and a Handlebars SafeString on the path makes the record raw.
  - A request object passed whole as the render locals makes the record unknown.
  - Not recognized: express-handlebars, registered as `app.engine('handlebars', engine())` or `app.engine('hbs', engine())`, which is recorded as unknown.
  - Also accepted, but not this form: `<object data>`, SVG `xlink:href`, `<animate values>` and `<meta content>` are classified as html_attribute too, and encoding does not stop a `javascript:` URL or a refresh target there.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
app.set('view engine', 'hbs');
app.get('/greet', (req, res) => res.render('greet', { name: req.query.name }));
// file: views/greet.hbs
<p title="{{name}}">{{name}}</p>
```

### `xss.js.he-encode`

- Summary: `he.encode(value)`
- Finding kind: xss_candidate
- Environment: any; contexts: html_text, html_attribute
- Effect: encoded; needs the decision model: yes
- Form:
  - Call `he.encode(value)` on the value as it is written into the page.
  - Import it at the top of the module and never reassign or shadow that name.
  - Call it with exactly one argument and nothing else between the parentheses.
  - Use it in HTML text outside script and style elements, or in a quoted attribute that does not hold a URL, script or style.
- Limit:
  - Also accepted, but not this form: `he.encodeHTML` and `he.escapeHTML`, which he does not export, so the call throws.
  - `he.escape`, which he exports, is not recognized.
  - Also accepted, but not this form: `<object data>`, SVG `xlink:href`, `<animate values>` and `<meta content>` are classified as html_attribute too, and encoding does not stop a `javascript:` URL or a refresh target there.
  - Also accepted, but not this form: any member chain after a named import binding, such as `name.bind(null)(value)`; the scanner does not check what that call returns.
  - A call inside a project helper counts only when the scanner follows the value into that helper, which depends on how the helper is defined and called.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
const he = require('he');
app.get('/greet', (req, res) => {
  res.send(`<p>${he.encode(req.query.name)}</p>`);
});
```

### `xss.js.isomorphic-dompurify`

- Summary: `DOMPurify.sanitize(value)` from isomorphic-dompurify
- Finding kind: xss_candidate
- Environment: any; contexts: html_text
- Effect: sanitized; needs the decision model: yes
- Form:
  - Call `DOMPurify.sanitize(value)` from isomorphic-dompurify and put the result in HTML text outside script and style elements.
  - Import it at the top of the module and never reassign or shadow that name.
  - Call it with exactly one argument and nothing else between the parentheses.
  - Use a current isomorphic-dompurify release whose dompurify dependency is 3.2.4 or later, with no open advisory.
- Limit:
  - Sanitized markup is safe only as HTML text.
  - Also accepted, but not this form: an old dompurify release with a known bypass; the scanner does not read the dompurify version, so it is still recorded as sanitized.
  - Also accepted, but not this form: in browser code, a sanitized value inside an attribute of the markup assigned to innerHTML, recorded as html_text; the output does not escape quotes.
  - Also accepted, but not this form: any member chain after a named import binding, such as `name.bind(null)(value)`; the scanner does not check what that call returns.
  - A call inside a project helper counts only when the scanner follows the value into that helper, which depends on how the helper is defined and called.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
const DOMPurify = require('isomorphic-dompurify');
app.post('/preview', (req, res) => {
  res.send(`<div>${DOMPurify.sanitize(req.query.html)}</div>`);
});
```

### `xss.js.json-script-escape`

- Summary: `JSON.stringify(value)` with every `<` escaped, as a script expression
- Finding kind: xss_candidate
- Environment: any; contexts: script
- Effect: encoded; needs the decision model: yes
- Form:
  - Write `JSON.stringify(value).replace(/</g, '\\u003c')` in a `<script>` element as a complete JavaScript expression, as in `const data = …;`.
  - Do not put it inside quotes, inside `JSON.parse('…')` or inside a template literal.
  - Write the replacement with two backslashes so the page receives the six characters \u003c.
- Limit:
  - Also accepted, but not this form: the same text inside single or double quotes, in `JSON.parse('…')` or in a template literal, where a quote or backtick in the value ends the string and runs script.
  - Also accepted, but not this form: a single-backslash `'\u003c'`, which JavaScript reads as `<` and so escapes nothing; a y (sticky) flag, which stops after the first match; and any call between `JSON.stringify` and the replacement, such as `.slice(1, -1)`, which can remove the JSON quotes.

Example:

```js
// file: app.js
const express = require('express');
const app = express();
app.get('/page', (req, res) => {
  const data = JSON.stringify(req.query.q).replace(/</g, '\\u003c');
  res.send(`<script>const data = ${data};</script>`);
});
```

### `xss.js.react-text-child`

- Summary: the value as a React element child
- Finding kind: xss_candidate
- Environment: client; contexts: html_text
- Effect: encoded; needs the decision model: yes
- Form:
  - In a React component, show the value as the child of an element other than `<script>` or `<style>`, as in `<p>{value}</p>`.
- Limit:
  - `dangerouslySetInnerHTML` is raw output, and attribute values such as `href={value}` are not covered.
  - In a Next.js client module this form produces no record at all.
  - Also accepted, but not this form: a child of `<script>` or `<style>`, recorded as encoded HTML text; when React renders on the server, that text runs as script or style.

Example:

```js
// file: browser.jsx
import React from 'react';
const name = new URLSearchParams(location.search).get('name');
export const Greeting = () => <p>{name}</p>;
```

### `xss.js.sanitize-html`

- Summary: `sanitizeHtml(value)` from sanitize-html 2.17.4 or later
- Finding kind: xss_candidate
- Environment: any; contexts: html_text
- Effect: sanitized; needs the decision model: yes
- Form:
  - Call `sanitizeHtml(value)` with default options and put the result in HTML text outside script and style elements.
  - Import it at the top of the module and never reassign or shadow that name.
  - Call it with exactly one argument and nothing else between the parentheses.
  - Declare sanitize-html at an exact version of 2.17.4 or later in package.json.
- Limit:
  - An exact version before 1.4.3, or exactly 2.17.3, makes the path ineffective.
  - Also accepted, but not this form: a version range, which the scanner does not resolve, so an installed release with a bypass is still recorded as sanitized.
  - Sanitized markup is safe only as HTML text.
  - A call inside a project helper counts only when the scanner follows the value into that helper, which depends on how the helper is defined and called.

Example:

```js
// file: package.json
{"dependencies": {"express": "4.21.2", "sanitize-html": "2.17.4"}}
// file: app.js
const express = require('express');
const app = express();
const sanitizeHtml = require('sanitize-html');
app.post('/preview', (req, res) => {
  res.send(`<div>${sanitizeHtml(req.query.html)}</div>`);
});
```

### `xss.js.vue-text-interpolation`

- Summary: Vue text interpolation `{{ value }}`
- Finding kind: xss_candidate
- Environment: client; contexts: html_text
- Effect: encoded; needs the decision model: yes
- Form:
  - In a Vue single-file component, show the value as element text with `{{ value }}`, not inside a script or style element.
- Limit:
  - `v-html` is raw output.
  - Interpolation outside HTML text is not recorded.

Example:

```js
// file: view.vue
<script setup>
const name = new URLSearchParams(location.search).get('name');
</script>
<template><p>{{ name }}</p></template>
```

## Judged forms

### `command.js.guard-contracts`

- Summary: a rejecting control before the process call
- Finding kind: command_execution_candidate
- Environment: server; contexts: not specific
- Effect: model_judged; needs the decision model: yes
- Form:
  - A control that dominates the process call on every request-derived operand path and stops the request for values it does not allow; the scanner records the control and, for a recognised guard (numeric test, integer conversion, anchored or unanchored regex, allow-list membership), what it accepts.
- Limit:
  - The scanner never decides adequacy: Protected needs every applicable facet answered protected or constrained with complete coverage, and an allow-list contract is recognised by its call text, not by the list's content.

### `nosql.js.mongodb-data-only`

- Summary: request values only as scalar data
- Finding kind: nosql_query_candidate
- Environment: server; contexts: not specific
- Effect: model_judged; needs the decision model: yes
- Form:
  - A native MongoDB driver operation (receiver derived from the mongodb package) where each request value arrives only as a compared primitive, an operand of $eq, $in or $literal, a number, one complete literal or one of the alternatives the code lists.
- Limit:
  - Protection rests on the model answering request_control data_only and operation database_query; the scanner's operand facts are evidence, not a protection fact.

### `redirect.js.parsed-origin-compare`

- Summary: `new URL(value)` with its origin compared to a fixed value
- Finding kind: open_redirect_candidate
- Environment: any; contexts: destination
- Effect: model_judged; needs the decision model: yes
- Form:
  - `new URL(value, base)` or `new URL(value)` whose `origin` or `host` is compared with a fixed value on a branch that returns or throws before the redirect of the same value; the scanner records the guarded path and any predicate bypass facts.
- Limit:
  - Protected needs the model's parsed_origin_check answer with complete coverage and no recorded predicate bypass, such as a comparison with a request value.

### `sql.js.bound-parameters`

- Summary: request values only as bound parameters
- Finding kind: sql_query_candidate
- Environment: any; contexts: sql_parameters
- Effect: bound_parameter; needs the decision model: yes
- Form:
  - A SQL statement-text record (contract sql-text-v1) whose request values reach only the sql_parameters slot, the arguments passed apart from the statement text, with no interpolation in that text.
- Limit:
  - Bound values keep the record from being Confirmed on an injection answer alone, and Protected needs the model's runs_sql and data_only answers.

### `ssrf.js.host-allowlist`

- Summary: a parsed URL checked against a host allow-list
- Finding kind: ssrf_candidate
- Environment: server; contexts: destination
- Effect: model_judged; needs the decision model: yes
- Form:
  - The same destination value parsed as a URL with its scheme and host compared against trusted constants on a branch that stops the request before the outbound call, with redirects disabled or unable to leave the permitted hosts.
- Limit:
  - The scanner records the guarded paths; whether the check restricts the host, and how redirects are configured, are the model's answers.

## Forms not recognized

### `redirect.js.table-lookup`

- Summary: a destination looked up in a constant table
- Finding kind: open_redirect_candidate
- Environment: any; contexts: not specific
- Effect: none; needs the decision model: no
- Form:
  - A destination read from a constant object or `Map` by a request key.
- Limit:
  - The lookup is not read as a fixed set of destinations; the path stays raw or unknown.

### `xss.js.encoder-with-options`

- Summary: a listed encoder called with options
- Finding kind: xss_candidate
- Environment: any; contexts: not specific
- Effect: none; needs the decision model: no
- Form:
  - A listed encoder or sanitizer called with more than one argument, such as an options object, or with a comment between the parentheses.
- Limit:
  - The recognizer reads only the default behaviour of a one-argument call.

### `xss.js.script-serializer`

- Summary: a script serializer package
- Finding kind: xss_candidate
- Environment: any; contexts: not specific
- Effect: none; needs the decision model: no
- Form:
  - A serializer package for script context, not a project file, other than the `JSON.stringify` row, for example `serialize-javascript`.
- Limit:
  - No recognizer reads a serializer package; the path stays unknown.

### `xss.js.unlisted-sanitizer`

- Summary: an unlisted sanitizer or encoder package
- Finding kind: xss_candidate
- Environment: any; contexts: not specific
- Effect: none; needs the decision model: no
- Form:
  - A sanitizer or encoder package, not a project file, that no recognized row names, for example `xss`.
- Limit:
  - No recognizer reads an unlisted package; the path stays unknown.
