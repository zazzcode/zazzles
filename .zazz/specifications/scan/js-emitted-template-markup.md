# Emitted HTML in EJS and Handlebars

[Issue 784](https://github.com/zazzcode/zazzles/issues/784) describes an output in script that looks like ordinary text because a previous field opened the script. The owner requests the same correction across applicable readers. The comparison with [Jinja](https://github.com/zazzcode/zazzles/issues/752) and [the other template reader](https://github.com/zazzcode/zazzles/issues/785) uses an ordinary paragraph, direct script and a script opener emitted by an earlier field. Java has no binding for these formats.

## Acceptance

1. Keep the same request field and the script context when an earlier raw EJS or Handlebars field emits an opening tag. Verify both JS and TS.
2. An escaped opening tag leaves the next field in text. A literal script and ordinary HTML keep their current results.
3. If earlier raw output is uncertain, retain the later field and explain its uncertain placement. Never execute templates.

## Scope and implementation

One branch `fix-784-js-emitted-template-markup` against `stage`. Estimated 7 counted files. The syntax owner is `scan/internal/langjs`. Use the shared `parse.HTMLPlacement` to track what was emitted before an output. `parse.Assemble` consumes existing `analysis.CandidateUse`, `analysis.Dependency` and `analysis.Gap` records without format or judgment changes.

Trust direct literal local properties only. Track escaped and raw output separately. Preserve Pug's syntax-specific handling. This branch has no Python changes.

Reader and checks in `scan/internal/langjs/xss_templates.go`, `scan/internal/langjs/xss_template_expressions.go`, `scan/internal/langjs/template_emitted_html_test.go`, `scan/internal/parse/html_context.go`, `scan/internal/parse/core_api.go`, `scan/internal/parse/rendered_html_test.go`.

## Verification

Reproduce using the new `TestTemplateEmittedHTML` cases before changing the reader. Run the focused test under the race detector, the package, shared parser and documentation tests, vet, the unchanged scan CLI architecture baseline and the draft checks. No paid run. The owner reviews and merges.

## Third attempt after review

The owner authorized reassessment after two attempts. The reader must keep original offsets for evidence, omit comment text from emitted HTML, and decline to infer that executable code is silent. Check delimiters after assembling fields. The new `TestTemplateEmittedHTMLPieces` cases in `scan/internal/langjs/template_output_pieces_test.go` cover all three second-pass findings. Revised estimate 8 counted files.

## Fourth attempt: another approach

The third review found the third form of one problem: the walk took source text for output. EJS removes a newline after `-%>`, so
`</scr<%- mid -%>` and `ure>` on the next line give `</scripture>`, and the walk saw a closed script. Each earlier repair had added a
guard for one such form. The [stop rule](../../standards/pr-process.md#review-passes-run-in-series) applies. The owner asked for a
general rule that every template reader can share (2026-12-27).

**The rule.** `parse.HTMLPlacement` in `scan/internal/parse/html_placement.go` replaces `RenderedHTML` and its guards. It reads
emitted markup with the tokenizer states of the HTML standard and knows no template language. A reader gives it one call per
piece of output: `Text` for known characters, `Escaped` for a value without markup characters, `Lose` for output that was not read.
Two pieces join only in text, inside a quoted attribute value and in a script or style body, and only when the body does not end
in a part of a closing tag or of `<!--`. In every other state the placement of all later fields is unknown. So the reader does
not copy what an engine does with whitespace, comments or delimiters. It needs no list of those forms.

**The five questions.**

1. The pattern: the place of a value in a page depends on output that a template writes before it.
2. The rule above. Cases: a raw literal opener (EJS and Handlebars), a tag split by a trimmed newline, a quoted delimiter inside a
   field, and a comment inside a tag name.
3. It holds for every reader: the walk has no engine syntax. Each reader says only what a tag writes. Twig
   ([issue 785](https://github.com/zazzcode/zazzles/issues/785)) and Jinja ([issue 752](https://github.com/zazzcode/zazzles/issues/752))
   take the same type in their own pull requests.
4. The simplest version gives no placement after any raw field. It would lose the script context of the original case, which the
   literal in the render call proves.
5. It fails to `unknown` with the limit `render_protection_unresolved`, which the report shows. It never fails to Protected.

**What changes for the cases of the earlier attempts.** A comment inside a split tag name (`{{{mid}}}{{! note}}ipt>`) now gives no
placement instead of script: the claim is narrower. A complete lookalike (`</scripture>`) now keeps the script, because the
tokenizer reads the whole name. The tests of this pull request state both. No test that was on `stage` changes.

**Limits.** The walk reads bytes as written. A character set that the browser reads in another way, and a page that a script
rewrites in the browser, are not followed. EJS code other than the opening of one iterator, and every Handlebars block, still lose the
placement.

Tests: `TestHTMLPlacement*` in `scan/internal/parse/html_placement_test.go`, and the trimmed, quoted and nested cases of
`TestTemplateEmittedHTMLPieces`, in JavaScript and TypeScript. Estimate 10 counted files.
