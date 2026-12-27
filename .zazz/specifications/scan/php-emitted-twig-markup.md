# Emitted HTML in Twig

[Issue 785](https://github.com/zazzcode/zazzles/issues/785) describes an output in script that looks like ordinary text because a previous field opened the script. The owner requests the same correction across applicable readers. The comparison with [Jinja](https://github.com/zazzcode/zazzles/issues/752) and [the other template reader](https://github.com/zazzcode/zazzles/issues/784) uses an ordinary paragraph, direct script and a script opener emitted by an earlier field. Java has no binding for these formats.

## Acceptance

1. An opening script tag supplied by a raw Twig field has the same effect as the literal tag. Keep the request field and its source.
2. An escaped opening tag leaves the next output in ordinary text. Check explicit escaping before and after the raw filter.
3. Keep the field with an explicit limit when an earlier application-supplied expression without an output record can write unknown markup. Preserve the plain HTML, direct script and raw controls.

## Scope and implementation

One branch `fix-785-php-emitted-twig-markup` against `stage`. Estimated 8 counted files. The syntax owner is `scan/internal/langphp`. Use the shared `parse.RenderedHTML` and `parse.HTMLOutputContext` to track what was emitted before an output. `parse.Assemble` consumes existing `analysis.CandidateUse`, `analysis.Dependency` and `analysis.Gap` records without format or judgment changes.

Only direct literal arguments can establish text in a rendered dictionary. Keep emitted bytes separate from dependencies. Verify each built-in filter in order. Treat uncertain execution or whitespace as a placement limit. Compare the split-tag, comment and trim cases found in #784. Bring in only the shared tracker from #786, so these changes are independently reviewable.

Reader and checks in `scan/internal/langphp/twig.go`, `scan/internal/langphp/twig_expr.go`, `scan/internal/langphp/twig_emitted_html_test.go`, `scan/internal/langphp/symfony_controller.go`, `scan/internal/parse/html_context.go`, `scan/internal/parse/core_api.go`, `scan/internal/parse/rendered_html_test.go`.

## Verification

Reproduce using the new `TestTwigEmittedHTML` cases before changing the reader. Run the focused test under the race detector, the package, shared parser and documentation tests, vet, the unchanged scan CLI architecture baseline and the draft checks. No paid run. The owner reviews and merges.

## Verification boundary

The first approach let a raw input erase later, independent output records. It failed the original Symfony coverage, doctrine-storage and twig-raw architecture comparisons. The revised approach preserves the existing per-input model. It tracks missing layout contributions from fields that have no separate input assessment. It cannot simulate one submitted value rewriting the context of another. The [XSS guide](../../../docs/scan/analysis/xss.md#symfony) records that boundary. Estimated 9 counted files including the guide.

The local comparison used the same opening tag and simple paragraph on the Python, JS, TS and PHP readers. See [Python](https://github.com/zazzcode/zazzles/issues/752#issuecomment-8120738620) and [JS and TS](https://github.com/zazzcode/zazzles/issues/784#issuecomment-8121220943) for remaining gaps. Merging the new bug standard changed no source files.

## First review

Check quoted delimiters in attributes, a prior field outside the current line and the evidence bound, child templates (tag and function calls), tilde trim markers and an explicit HTML strategy. The second group of `TestTwigEmittedHTML` cases exercises those five findings. The reader must keep original source spans and leave uncertain placement visible.
