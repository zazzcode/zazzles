# Python Jinja template output at render time

[Issue 752](https://github.com/zazzcode/zazzles/issues/752) covers one repair in `scan/internal/langpy`. A template can turn off escaping for individual fields. Use the inline reader’s field, filter, block and context rules for a verified Jinja template. Keep the rendered value flowing to the response and separate request data compiled as template source from render locals.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## Acceptance

1. A safe filter or disabled autoescape block keeps raw text even with constructor autoescape. A plain field with autoescape remains encoded. Preserve the default raw behavior and explicit false.
2. Unknown source text or settings leave uncertain output and evidence of the limit. Keep request-derived template source visible independently of escaping.
3. Keep the field binding and markup context of each output. Exercise different names and an unsupported expression.

## Verification

One PR against `stage`, estimated 7 counted files. Use synthetic programs based on the issue in `TestPythonJinjaRender`.
Reproduce the failure first, then run the regression under the race detector, the Python package suite, vet and documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).

The eighth file documents constructed templates in the Python guide. Stop after 128 substitutions and preserve unresolved data with a gap.

## Implementation and review change log

Pass 1 covers comments and tag spacing, rebindings and custom delimiters that can select another field, and the individual path contexts in mixed markup.

Pass 2 limits constructed template flags to literal booleans. Markup excludes comments and control tags. A response that embeds rendered HTML contributes the effective context used for each path.


## Additional review

The new `scan/internal/langpy/jinja_markup.go` follows constructed template outputs in order. Reuse filter behavior from `scan/internal/langpy/templates.go`. A literal emitted by an earlier field can start a script. Unknown source spelling or emitted markup must not give a later field credit for escaping. Keep explicit escaping distinct from trusting raw markup. In the shared record, ordinary HTML text already has a common context. Keep per-path placements for mixed and special contexts. No duplicate field is required for a plain HTML response.

The new `scan/internal/langpy/jinja_emitted_markup_test.go` checks raw, escaped and unknown earlier output, chained filters, and escaped delimiters. The unchanged `scan/internal/langpy/jinja_render_test.go` checks the original controls. Ten files in total. Analogous JS/TS and PHP findings are tracked separately in [#784](https://github.com/zazzcode/zazzles/issues/784) and [#785](https://github.com/zazzcode/zazzles/issues/785).

The Python syntax owner is `scan/internal/langpy`. The pipeline passes its `*analysis.AnalysisReport` to `parse.Assemble` with the existing `analysis.EntryPoint`, `analysis.Gap` and `analysis.CandidateUse` records. Shared report formats, existing tests, baselines and judgment rules are excluded.
Verify the criteria above and these additional cases with `go test -race ./scan/internal/langpy -run ^TestPythonJinjaRender -count=1`. Run the full Python suite and the scan CLI architecture baseline separately.

The comparison reproduced the same placement error in EJS and Handlebars on JS and TS and in PHP Twig. Shared `parse.RenderedHTML` lives with `HTMLOutputContext` in `scan/internal/parse/html_context.go`, listed in `scan/internal/parse/core_api.go` and checked by `scan/internal/parse/rendered_html_test.go`. It takes emitted literals and field values with known and escaped flags, never template syntax. Readers own those flags. The follow-up branches for #784 and #785 reuse the same helper. Java has no corresponding template reader for these formats. Keep the 1 MiB markup bound and account for comments and control tags within 256 tokens. The constructed page still has a separate limit of 128 substitutions. Thirteen files in total.

The existing CLI fixture at `internal/langpy/testdata/templates` changed solely by repeating `html_text` on the path. Compare the entire emitted candidate list before and after. Verify the architecture baseline without updating any fixture.

Pass 4 distinguishes an encoded literal from the text before encoding. For incomplete mappings, keep all dependencies with a gap, including values from nested dictionary expansion. Resolve Django on/off switches by the renderer binding. In Jinja these can be variables. Verify the unchanged Django controls and the new `scan/internal/langpy/jinja_render_bindings_test.go` with `TestPythonJinjaRenderBindings`. Fourteen files in total.

Pass 5 requires an operation that actually establishes its emitted bytes or page source. Argument text kept for tracing is insufficient. Verify field mappings again at each projection and ignore inactive switches while reading inline blocks. The new `scan/internal/langpy/jinja_verified_values_test.go` checks nested rendered text, a changed template, unknown and partial dictionaries, a complete nested dictionary and a switch inside a comment in `TestPythonJinjaRenderVerifiedValues`. Fifteen files in total.
