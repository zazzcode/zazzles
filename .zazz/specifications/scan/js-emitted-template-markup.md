# Emitted HTML in EJS and Handlebars

[Issue 784](https://github.com/zazzcode/zazzles/issues/784) describes an output in script that looks like ordinary text because a previous field opened the script. The owner requests the same correction across applicable readers. The comparison with [Jinja](https://github.com/zazzcode/zazzles/issues/752) and [the other template reader](https://github.com/zazzcode/zazzles/issues/785) uses an ordinary paragraph, direct script and a script opener emitted by an earlier field. Java has no binding for these formats.

## Acceptance

1. Keep the same request field and the script context when an earlier raw EJS or Handlebars field emits an opening tag. Verify both JS and TS.
2. An escaped opening tag leaves the next field in text. A literal script and ordinary HTML keep their current results.
3. If earlier raw output is uncertain, retain the later field and explain its uncertain placement. Never execute templates.

## Scope and implementation

One branch `fix-784-js-emitted-template-markup` against `stage`. Estimated 7 counted files. The syntax owner is `scan/internal/langjs`. Use the shared `parse.RenderedHTML` and `parse.HTMLOutputContext` to track what was emitted before an output. `parse.Assemble` consumes existing `analysis.CandidateUse`, `analysis.Dependency` and `analysis.Gap` records without format or judgment changes.

Trust direct literal local properties only. Track escaped and raw output separately. Preserve Pug's syntax-specific handling. Only the shared markup code from #777 enters this branch. It has no Python changes.

Reader and checks in `scan/internal/langjs/xss_templates.go`, `scan/internal/langjs/xss_template_expressions.go`, `scan/internal/langjs/template_emitted_html_test.go`, `scan/internal/parse/html_context.go`, `scan/internal/parse/core_api.go`, `scan/internal/parse/rendered_html_test.go`.

## Verification

Reproduce using the new `TestTemplateEmittedHTML` cases before changing the reader. Run the focused test under the race detector, the package, shared parser and documentation tests, vet, the unchanged scan CLI architecture baseline and the draft checks. No paid run. The owner reviews and merges.

## Third attempt after review

The owner authorized reassessment after two attempts. The reader must keep original offsets for evidence, omit comment text from emitted HTML, and decline to infer that executable code is silent. Check delimiters after assembling fields. The new `TestTemplateEmittedHTMLPieces` cases in `scan/internal/langjs/template_output_pieces_test.go` cover all three second-pass findings. Revised estimate 8 counted files.
