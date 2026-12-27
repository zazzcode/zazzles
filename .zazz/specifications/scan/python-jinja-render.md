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
