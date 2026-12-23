# A finding whose page output was not read is sent to the decision model

Held-back findings · step 2 of 3 · contract 2026-12-22 · [issue 291](https://github.com/zazzcode/zazzles/issues/291).
The project owner is the deliverable owner. One draft pull request to `stage`. Human merge only.

## 0. Capability

### Why we need this

The scanner reads a few template engines itself. When it does not know whether a page escapes a request value, the blocker
`render_protection_unresolved` fixes the record as Review before any request, although the page is a file of the project that answers it:

```js
res.render('products', { q: req.query.q })   // Review today, and the model is never asked
```

```html
<p>Results for <%- q %></p>                  <!-- the line that decides it -->
```

In a scan of 19 applications on 2026-12-22, 73 records had this blocker, and 57 of them had no other one.

### What changes

1. **The page is found.** A reader finds the one template file that the call names and adds its source, the parts that it includes, and the
   lines that set up its engine.
2. **The record is sent**, with one closed question, `resolve_render_output`: does the shown code write the value raw, escape it in a way
   that is not enough at that place, clean it before the page, make it safe, or not write it?
3. **It can become Confirmed or stay in Review, never Protected.**
4. **JavaScript settings in another file count.** The reader takes the folder and the engine from the one module of the package that sets them.
   A finding of a page that it can read then names the line of the template, and one page can give several findings.

### Not in this step

Stored values (step 3), other template defects such as a template built from request data, and new template engines in the scanner itself.

## 1. Rules

1. **One rule for every language.** The gate, the policy and the question live in `scan/internal/judge` and `scan/internal/analysispacks`,
   and the search for a template in `scan/internal/parse`. They name no language, framework or engine.
2. **Requests of other records keep their bytes.**
3. **What is asked.** An XSS record with the blocker, when the request shows the code that writes the value. For an operation that only names
   a template (`analysis.TemplateRender`) that is the source of the template; without it the record stays held back. Every other blocker still holds.
4. **The right page or none.** A name fits a file by the end of its path. The search starts in the folder of the code and goes up to the package.
   When two files fit in the nearest folder, none is shown: the source of the wrong page would answer the question about this one.
5. **The setup counts only when it is plain.** Two modules that set up pages, or code that replaces the render call of the response, establish
   no engine. The page and the setup lines are then shown to the model, and the scanner concludes nothing.
6. **When it is Confirmed.** All of these: the family question says vulnerable; `resolve_render_output` says `written_raw` or
   `escaped_not_enough`; no part of the template was left out of the request; the place of the output is known; and the answer about the paths
   says that one is unprotected. An answer `unknown` about encoding or a sanitizer does not contradict this; the opposite answer does.
7. **Everything else is Review**, with the gap `render_output_unresolved` and the answer in its reason.
8. **Comments in a template are masked for the model.** A comment can claim that a value is safe.

### What a reader of Java or Go has to record

1. The XSS record with the protection `unknown`; `parse.AssembleXSSClaims` then adds the blocker.
2. For an operation that names a template: the sink kind `analysis.TemplateRender`, `render_binding` evidence, the evidence of
   `parse.PageTemplates` (`Near`, then `Source`), and the setup lines as `analysis.TemplateSetting`.

## 2. Goals, fixed before the first measurement of a test set

At least 60 % of the weak places Confirmed, at most 10 % of the safe places Confirmed, none Protected that is weak.

Measured on the 36 records of this blocker that the first experiment labeled, and on two sets by an author who did not see the scanner. The first set
may be opened while the code changes. The second stays closed until a build is fixed, is measured once, and decides.

A labeled place counts as Confirmed when a Confirmed XSS finding names its output line, or names the call that renders it. A finding that names only the
call does not count against a safe value when the same call also writes a weak one.
