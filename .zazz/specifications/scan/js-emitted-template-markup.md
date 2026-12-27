# Emitted HTML in EJS and Handlebars

[Issue 784](https://github.com/zazzcode/zazzles/issues/784) describes an output in script that looks like ordinary text because a previous field opened the script. The owner requests the same correction across applicable readers. The comparison with [Jinja](https://github.com/zazzcode/zazzles/issues/752) and [the other template reader](https://github.com/zazzcode/zazzles/issues/785) uses an ordinary paragraph, direct script and a script opener emitted by an earlier field. Java has no binding for these formats.

## Acceptance

1. Keep the same request field and the script context when an earlier raw EJS field emits an opening tag from a literal in the render call. In Handlebars a helper can win over that literal, so the later field has no known place and a limit says so. Verify both JS and TS.
2. An escaped opening tag leaves the next field in text. A literal script and ordinary HTML keep their current results.
3. If earlier raw output is uncertain, retain the later field and explain its uncertain placement. Never execute templates.

## Scope and implementation

One branch `fix-784-js-emitted-template-markup` against `stage`. The package `scan/internal/langjs` owns the template syntax. It tells the shared walk `parse.HTMLPlacement` what a page writes before a field, and records `analysis.CandidateUse` with `analysis.Dependency` and `analysis.Gap` as before. No format or judgment changes, and no Python changes. Pug keeps its own reader.

| File | Part |
|---|---|
| `scan/internal/parse/html_placement.go` | the walk over the emitted markup |
| `scan/internal/parse/html_context.go` | the meaning of an attribute name, shared by the walk and `HTMLOutputContext` |
| `scan/internal/langjs/template_tags.go` | the one list of the tags of a page, and the loop |
| `scan/internal/langjs/xss_templates.go`, `xss_template_expressions.go` | the fields, their values and their records |
| `scan/internal/langjs/analysis.go` | the call that settles the fields without a place |
| `scan/internal/langjs/xss_vue.go` | the pattern for the outputs of a Vue template, which only Vue uses now |
| `scan/internal/parse/core_api.go` | index of the shared functions |

Tests: `html_placement_test.go` in `scan/internal/parse`, and `template_emitted_html_test.go`, `template_output_pieces_test.go`,
`template_tags_test.go` and `template_generated_test.go` in `scan/internal/langjs`.

## Verification

Reproduce using the new `TestTemplateEmittedHTML` cases before changing the reader. Run the focused test under the race detector, the package, shared parser and documentation tests, vet, the unchanged scan CLI architecture baseline and the draft checks. No paid run. The owner reviews and merges.

## Approach

Three attempts added a guard for each form that a review found. The [stop rule](../../standards/pr-process.md#review-passes-run-in-series)
applies, and the owner asked for a general rule that every template reader can share (2026-12-27). The fourth attempt replaced the
guards by the walk. Its review (pass 4) found that the reader still gave source text to the walk when it misread a tag, and that
the walk joined pieces in two places where it should not. Review pass 5 found that older patterns still read the page a second time
and disagreed with the reader, which stopped the scan for one form. Now the page is read once. The rules below answer both reviews.

**The walk.** `parse.HTMLPlacement` reads emitted markup with the tokenizer states of the HTML standard. It knows no template
language, and neither `html_placement.go` nor `html_context.go` has a language-specific conditional, so none needs a justification
here. A reader gives it one call per piece of output: `Text` for known characters, `Escaped` for a value without markup
characters, `Lose` for output that was not read.

- Two pieces join only in text, inside a quoted attribute value and in a script or style body, and only when no tag, closing tag
  or comment opener is half read. This must also hold without the whitespace at the end of the piece, because an engine can remove it.
- In every other state the placement of all later fields is unknown.
- After a `<svg`, `<math` or `<select` start tag, the next start tag of `script`, `style`, `title`, `textarea`, `xmp`, `iframe`, `noembed`,
  `noframes` or `noscript` loses the placement. Inside SVG and MathML their bodies are markup, and a select can ignore their
  tags. Only the tree builder knows where these elements end.
- A script with an HTML comment opener and a later `<script` loses the placement at its closing tag. Any other script or style body ends at its
  closing tag.

**The reader.** `readTemplate` reads the delimiters of a page once, from left to right, and makes one list of tags. The syntax tree of
the expressions, the fields and the loop all use that list. Text reaches the walk only while every delimiter
before it belongs to a tag that the reader knows. At the first other one, the reader calls `Lose`: an escaped mustache (`\{{`), a
raw block, a brace inside a string, a comment without its end, `<%%`, or a stray `%>`. From there on it also takes
nothing for a comment, so no field can disappear in one. The fields are still recorded.

- A `}}` without an opener is plain text: the Handlebars lexer looks only for `{{` there, and inline scripts and styles have it.
  EJS removes a stray `%>` from the output (checked with 3.1.10: `<scr%>ipt>` writes a script opener), so it ends the known part.
- A comment writes nothing. Handlebars comments follow its lexer, with the `~` markers. `<%# %>` is the EJS form.
- EJS code can write, so it ends the known part of the page. The exception is a first loop `rows.forEach(function (r) { … })` or
  `rows.map` with no output before it, whose body starts and ends in plain text, also when it runs again
  (`HTMLPlacement.Repeats`). This is decided before a field of the body is recorded. Tests on `stage` need the exception. All outputs of
  the body must be escaped. A single raw output that is alone in the body keeps its own place, because a stage test needs
  `sanitized` for a value that was encoded before. It is never read as a literal, and it ends the known part of the page.
- A raw EJS field with a literal in the render call writes that literal. A render option wins over `app.locals` and `res.locals`.
- In Handlebars a helper wins over a render local, and a helper can be registered anywhere. A raw field is never read as a literal.
  An escaped field counts as escaped for the fields after it only when it is a plain name or path, the project has no helper of
  that name, and its value is a literal or a request value without any limit. A limit says that some code was not read, and that
  code can return a SafeString. This decides the place of later fields, not the credit of the field itself.
- The space around an expression is every Unicode space on both sides, so a form feed or a no-break space after the opening marker
  does not hide the field.
- `/`, `#` and `else` are control words only in Handlebars. In EJS an expression can start with a comment or a regular expression.
- When an output has no expression in the syntax tree, such as `<%- /* note */ q %>`, the render call keeps its own `unknown` record.

**The record.** `settleFields` settles a field without a place after the writes of stored values are linked. No encoder and no
sanitizer is credited there: the context is `unknown`, with the limit `render_protection_unresolved`. No place protects a raw value.
So a value that is raw, that has a bypassed sanitizer, or that a raw output writes after a call that was not read, keeps the
context and the protection that `stage` gives it. The limit is on the record itself, so two render calls of one page do not mix.

**The five questions.**

1. The pattern: the place of a value in a page depends on output that a template writes before it.
2. The rule: follow the output while each piece is known, and say "not known" from the first piece that is not. Cases: a raw literal
   opener, a tag split by a trimmed newline, a delimiter inside a string, and a loop that opens a script.
3. The walk has no engine syntax and holds for every reader. Each reader says only what a tag writes. Twig
   ([issue 785](https://github.com/zazzcode/zazzles/issues/785)) and Jinja ([issue 752](https://github.com/zazzcode/zazzles/issues/752))
   take the same type in their own pull requests.
4. The simplest version gives no placement after any raw field or code. It would lose the script context of the original EJS case,
   and the protected fields in a loop that tests on `stage` need.
5. Where the reader stops, the record has the context `unknown` and the limit, which the report shows.

**Claims of this pull request that changed.** A Handlebars field after a raw literal opener has no known place now; before, it was
in a script. A `<title>` in an SVG, and a script after a select, give no placement. A script with only an HTML comment keeps it. No test that was on `stage` changes.

## Limits

- A page that starts with an include, a block or EJS code has no placement for its escaped fields. On `stage` they were `encoded`.
- A stray `%>` in an EJS page, or a `{{` that opens no known tag in a Handlebars page, ends the known part of the page.
- A Handlebars page has no placement after a field whose value is not read, such as `{{title}}` with a value from a call.
- `stage` could not parse some pages, for example with a prose comment such as `{{! user bio }}`, and had one `unknown` record for
  the render call. Such a page is now read field by field. **Every field with a known place gets the credit that `stage` gives it on
  the same page without that part, including the existing wrong credits of `stage`.** There a record is closer to Protected than on
  `stage`. The owner decided on 2026-12-27: "accept the exception for #786, handle strict rule under #804". Three kinds of wrong
  credit are known:
  - An escaped Handlebars field whose value passes through code that was not read and can be a SafeString
    ([issue 804](https://github.com/zazzcode/zazzles/issues/804)).
  - A project helper that wins over a request local of the same name, where the value was read (issue 804).
  - A raw field whose value joins literal markup to an encoded value, such as `{body:'<script>'+escapeHtml(req.query.q)}` with
    `{{{body}}}` ([issue 791](https://github.com/zazzcode/zazzles/issues/791)).

  Four cases in `TestTemplateTags` name these issues and change with their repairs.
- A request value that no field of a page names has no record, although a layout or a partial can write it. On `stage` this is the
  same for `{{#> layout}}<p>{{q}}</p>{{/layout}}`.
- Only the first loop of an EJS page is read, and only before any other output or code. Its callback needs one parameter in parentheses.
- A helper call and a path with `/` or `-` end the known part of a Handlebars page after them.
- A page with a tag that does not parse as an expression, such as `{{> part}}` or `<%% %>`, has one `unknown` record for the
  render call, as on `stage`.
- A byte order mark (U+FEFF) inside a tag is not taken for a space. The render call then keeps its own `unknown` record.
- A helper that wins over an escaped local is seen only when the project defines it.
- The code inside an output tag is not checked for writing by itself, such as a call of `__append`. Text that code joins to an
  encoded value in a loop is not read either.
- An engine with other delimiters, a character set that the browser reads in another way, an element that the tree builder ignores
  (other than the text elements above), and a page that a script rewrites are not followed.

## Generated checks

`TestTemplateGeneratedPages` builds 1,200 pages from a fixed seed, in JavaScript and TypeScript: markup, script, style, comments, SVG,
select, each tag form of the reader, stray and escaped delimiters, outputs that start with a slash, loops, and literal, request and
unread values. It checks that no page stops the reader, that each record has its request value and its tag, that nothing after an
unread piece is credited, that a raw output of the request value stays raw, that each raw output with a request value outside a
comment has its own record when the page is read field by field, and that both languages agree. It does not know the real output of an engine, so it
cannot say that a credited place is right. A local comparison with the real engines did that, and its numbers are in the pull request.

## Comparison with the other readers

The defect without syntax: the place of a value in a page depends on output that is written before it. Two agents probed every
place where a reader takes the context of a field from the text before it, offline, at `c42f0f361`. Each probe had a paragraph
control and a control with a literal `<script>` directly before the field.

| Reader | Operation | Same defect? | Tracked in |
|---|---|---|---|
| JavaScript and TypeScript | EJS, Handlebars | Yes | This change |
| JavaScript and TypeScript | Pug pages | Yes, also for a literal `<script>` line | [Issue 790](https://github.com/zazzcode/zazzles/issues/790) |
| JavaScript and TypeScript | HTML built in code: template literal, `+`, `+=`, several `res.write`, Fetch `Response` | Yes | [Issue 791](https://github.com/zazzcode/zazzles/issues/791) |
| JavaScript and TypeScript | Vue, Angular, browser JSX | No: the context comes from the binding or the element | – |
| PHP | Twig | Yes | [Issue 785](https://github.com/zazzcode/zazzles/issues/785) |
| PHP | `<?= ?>` pages, `echo`, string building, `sprintf`, Symfony `Response`, a text that a route returns | Yes; two forms give no record | [Issue 792](https://github.com/zazzcode/zazzles/issues/792) |
| PHP | Blade | Not applicable: no reader, the page call is recorded as `unknown` | – |
| Python | `jinja2.Template` | Yes | [Issue 752](https://github.com/zazzcode/zazzles/issues/752) |
| Python | Flask `render_template` and `render_template_string`, `extends`, Jinja `Environment`, Django `render`, FastAPI `TemplateResponse` | Yes; Django and FastAPI give no record for the case | [Issue 793](https://github.com/zazzcode/zazzles/issues/793) |
| Python | HTML built in code: f-string, `+`, `+=`, `%`, `.format` | Yes | [Issue 794](https://github.com/zazzcode/zazzles/issues/794) |
| Java | – | Not applicable: the reader has no XSS or HTML output reading | – |

`parse.HTMLPlacement` has no template syntax, so every reader above can use it. A reader of template files gives it pieces as they
are. A reader of HTML built in code first needs an ordered list of pieces; the three readers already build one for SQL text
(`parse.SQLTextPiece`). That shared step is not built here. Each row has its own issue and its own repair.
