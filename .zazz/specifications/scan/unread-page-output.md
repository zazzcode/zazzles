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
<p>Results for <%- q %></p>
```

In a scan of 19 applications on 2026-12-22, 73 records had this blocker, and 57 of them had no other one.

### What changes

1. **The page is found.** A reader finds the one template file that the call names and adds its source, the parts that it includes, and the
   lines that set up its engine.
2. **The record is sent**, with one closed question, `resolve_render_output`: does the shown code write the value raw, escape it in a way
   that is not enough at that place, clean it before the page, make it safe, or not write it?
3. **It can become Confirmed or stay in Review, never Protected.**
4. **What the scanner read before, it reads in the same way.** This step adds the page to records that were held back. It changes no
   record whose output the scanner established. One kind of record is new: a render call of a known route whose page is found, and whose engine the
   scanner does not read, gave nothing before.

### Not in this step

Stored values (step 3), other template defects such as a template built from request data, and new template engines in the scanner itself.

## 1. Rules

1. **One rule for every language.** The gate, the policy and the question live in `scan/internal/judge` and `scan/internal/analysispacks`,
   and the search for a template in `scan/internal/parse`. They name no language, framework or engine.
2. **Requests of other records keep their bytes.**
3. **What is asked.** An XSS record with the blocker, when the request shows the code that writes the value, the source of the value is established, and the
   response is known to be a page. For an operation that only names
   a template (`analysis.TemplateRender`) that is the source of the template; without it the record stays held back. Every other blocker still holds.
4. **The right page or none**, by one rule for every language (`parse.PageTemplates.Page`):
   - When the reader tied a template folder to the route, the file with exactly this name in it.
   - Else all files of the application whose path ends with the name are candidates. The application is the nearest folder above that declares its packages.
   - A candidate that lies deeper in a folder with the name of another candidate's template folder is left out, because its name there is longer:
     beside `views/index`, the file `views/users/index` is `users/index`. So are files of tests, and plain HTML beside a template.
   - One candidate has to remain. A page that is a program (`.jsx`, `.tsx`) counts as a candidate and is never shown.

   A name in a page is a part of it only after a word that includes, or after the sign of a partial. It is searched in the folder of the templates and
   beside the page, then by the same rule. A layout counts only in the folder of the page.
5. **Settings are evidence, never a fact.** They can belong to another application, so they do not choose the page and the scanner concludes nothing
   from them. The setup lines, and code that replaces the render call of a response, are shown to the model. What a test sets up is not shown,
   unless the route is in such a folder itself. When a limit cuts a call about engines, folders or escaping, or a helper that the page uses, the record
   stays held back. Filters and helpers are shown when the page uses their name; the others count for nothing.
6. **When it is Confirmed.** All of these: the family question says vulnerable; `resolve_render_output` says `written_raw` or
   `escaped_not_enough`; none of the shown parts of the template, its settings and its helpers was left out of the request for its size; the place of the output is known; and the answer about the paths
   says that one is unprotected. An answer `unknown` about encoding or a sanitizer does not contradict this; the opposite answer does. With
   `escaped_not_enough` at least one of the two has to be known, because the answer judges one of them.
7. **Everything else is Review**, whatever the other questions say, with the gap `render_output_unresolved` and the answer in its reason.
8. **A result that is not shown is not raw.** When the output writes the result of a project function whose code is not in the request, the question asks for
   `cannot_tell`.
9. **Comments in a template are masked for the model** when that hides no code. A comment can claim that a value is safe. A comment of the page that
   can hold an output or a script stays, and so does a form that is not known: the question says that a comment establishes nothing.
10. **A long page is shown in parts.** Over 12 KB, only the lines around the names that the page gets are shown, and at most four included parts.
    An unsafe answer then rests on a line that is shown.

### What a reader of Java or Go has to record

1. The XSS record with the protection `unknown`; `parse.AssembleXSSClaims` then adds the blocker.
2. For an operation that names a template: the sink kind `analysis.TemplateRender`, `render_binding` evidence, the evidence of
   `parse.PageTemplates` (`Page`, then `Source`), and the setup lines as `analysis.TemplateSetting`.

## 2. Goals, fixed before the first measurement of a test set

At least 60 % of the weak places Confirmed, at most 10 % of the safe places Confirmed, none Protected that is weak.

Measured on the 36 records of this blocker that the first experiment labeled, and on two sets by an author who did not see the scanner. The first set
may be opened while the code changes. The second stays closed until a build is fixed, is measured once, and decides.

A labeled place counts as Confirmed when a Confirmed XSS finding names its output line, or names the call that renders it. A finding that names only the
call does not count against a safe value when the same call also writes a weak one.

## 3. Acceptance

| # | Proof |
| --- | --- |
| 1 | A record is sent when the request shows the page, and stays held back without it or with another blocker (`judge/render_output_test.go`) |
| 2 | One case for each condition of rule 6 and for each answer of rule 7 (same file) |
| 3 | Hand-built records with files of every supported language and of Java and Go pass the gate and the policy in the same way |
| 4 | The request of every other record is byte-identical, over the sample suite (free comparison) |
| 5 | The right page or none, its parts, masked comments and long pages (`parse/page_templates_test.go`); the setup rule of each reader (`langjs` and `langpy`, `page_templates_test.go`) |
| 6 | A replay of the saved answer gives the same result |

## 4. Results

All runs on 2026-12-22 with `gemini-decision-1`.

| Records | Weak Confirmed (goal 60 %) | Safe Confirmed (goal 10 %) |
| --- | --- | --- |
| The 36 labeled records of the first experiment | 12 of 15 (80 %) | 0 of 21 |
| First set, open while the code changed | 14 of 23 (61 %) | 2 of 29 (7 %) |
| **Second set, closed until the build was fixed, measured once** | **7 of 23 (30 %): missed** | **1 of 29 (3 %)** |

The table shows the final build. The second set decided on an earlier build, with 7 of 23 and 1 of 29. Changes came after it was opened: two corrections that a scan of the
samples led to (rule 8 and the last sentence of rule 6), and the fixes of review passes 1 to 3. One wording of the remark about settings gave 5 of 23 on the second set and was replaced
by the wording that gives 7 of 23. So the second set no longer proves the final build; no set that the author had not seen does. No weak place was Protected.

**The second set misses the goal for weak places.** For 15 of its 23 weak places there is no record at all, so there was nothing to hold back or to send. For the
other 8, 7 are Confirmed. The scanner does not see a page call in these forms:

| Form | Weak places without a record |
| --- | --- |
| `reply.view('board', { … })` of an application whose routes are in a plugin | 3 |
| A function of the project that gets the page name and the values, `page(ctx, 'list.mst', { … })` | 2 |
| A route decorator that names the page, with a handler that returns the values | 3 |
| A template function that gets only the name of the page, `mako_template('estimate', model=model)` | 2 |
| PHP template objects and view functions, `$smarty->display('cake.tpl')`, `view('songs.show', …)` | 5 |

The first set has six such places too (plain PHP, Twig of a framework that is not read, and a Django include that renames a value). Finding them is new detection and gets
its own pull request. The rule for it exists here in part: a call that names one page of the project and hands request values to it.

Known errors of the model in these runs: an escape call in a `match` branch and a check of the scheme in a helper, both in the request, were not seen; a serializer
package was not taken as a cleaner of a script value in two places. A cleaner of a handlebars helper was not seen in one record with two safe
places; builds with an almost equal request differ there. A weak link in the second set stays in Review because the scanner recorded text as the
place of the output and the model answered a link.

Over the same 19 applications a scan without a model gives the same findings, status and place as before this step: none is lost and none is new. Over 19 applications, 5,166 requests kept their bytes and 56 records that were held back are now sent.

## 5. Files

- `scan/internal/judge`: `render_output.go` (new), `client.go`, `trace.go`, `resolution.go`, `policy.go`, `xss.go`
- `scan/internal/langphp/symfony_controller.go`: a response whose content type is not known says so
- `scan/internal/analysispacks/render_output.go`, `scan/internal/analysis/template_evidence.go`, `scan/internal/parse/page_templates.go` (new)
- `scan/internal/langjs` and `scan/internal/langpy`: `page_templates.go` (new) and the render calls that use it
- `scan/internal/report`: the finding text and the repair guidance of such a record
- Not touched: `agent/internal/codescan`, `internal/scanmeaning`
