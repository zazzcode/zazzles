# Emitted HTML in Twig

[Issue 785](https://github.com/zazzcode/zazzles/issues/785) describes an output in script that looks like ordinary text because a previous field opened the script. [Issue 784](https://github.com/zazzcode/zazzles/issues/784) is the same defect in EJS and Handlebars. Its [contract](js-emitted-template-markup.md) owns the shared walk `parse.HTMLPlacement`. This change is stacked on it and uses the walk as it is.

## Acceptance

1. An opening script tag that a raw Twig field writes has the same effect as the literal tag. The later field keeps its request value and its span.
2. An escaped opening tag leaves the next field in text, with the escape before or after `raw`.
3. After output that was not read, the later escaped field stays, with an explicit limit and without credit. A paragraph, a direct script and a raw field keep their results.
4. One action that renders a template twice has the context of each render in its paths. The record speaks for the weakest path.
5. No record, request value or test of `stage` changes, except the credits that this contract withdraws and the differences under "Limits".

## Scope and implementation

Branch `fix-785-php-emitted-twig-markup` on `fix-784-js-emitted-template-markup`. The package `scan/internal/langphp` owns the Twig syntax. Nothing in `scan/internal/parse` or `scan/internal/langjs` changes.

| File | Part |
|---|---|
| `scan/internal/langphp/twig_page.go` | the page that is written, and what an expression is known to write |
| `scan/internal/langphp/twig.go` | the tags of a template, the records of its fields, included templates |
| `scan/internal/langphp/twig_expr.go`, `twig_functions.go` | the value of an expression, now with what it writes |
| `scan/internal/langphp/symfony_controller.go` | the strings of a render call |
| `scan/internal/langphp/sql.go`, `xss.go` | a stored value in a raw field without a known place; one shared reason text |

Tests: `twig_emitted_html_test.go` and `twig_generated_test.go` in the same package. User guides: [XSS analysis](../../../docs/scan/analysis/xss.md#where-a-template-field-appears) and [Twig coverage](../../../docs/scan/detection-capabilities/twig.md).

## Verification

The focused tests under the race detector, the packages `scan/...` and `tools/docguard`, vet, and the unchanged architecture baseline of the scan CLI. No paid run. The owner reviews and merges.

## Approach

Three attempts used a type of their own with a guard for each form that a review found. They are replaced by the rule of issue 784: follow what the page writes while each piece is known, and credit no escaping from the first piece that is not.

**One reading.** `twigRegions` makes the one list of text and tags. The walk, the records and the tag handling use it. A tag without its end, a line comment in a tag and an interpolated string end the known part, because Twig can end such a tag at another place.

**What an expression writes** (`twigWrite`). The zero value is "not read". An expression is known in one of these ways:

- Its exact text: a string in the template, or a string that the render call gives directly in its array. A later part of the array without a literal key, or a project global of the same name, takes that away. A string with an escape sequence is not exact.
- It has no markup character: an explicit escape with a known strategy, a number or a comparison.
- It is an ordinary string or number, so autoescape escapes it. A literal, a request value and a stored value are, when no code in between was not read. A `Twig\Markup` object is not escaped, and such code or a session can give one.

Twig decides what it escapes, and the reader follows it: a string in the template is written as it is, `raw` does not undo an explicit escape, and an explicit escape also escapes a `Markup` object. Checked with Twig 3.21.1 and 3.31.1.

**Tags.** A comment, `set` of one name and `autoescape` write nothing. `set` replaces only its own name. Every other tag ends the known part. No whitespace marker is emulated.

**Included templates.** A child starts at the place of the include, when that is plain text that no field opened. Its records show only its own markup, so no other place could be shown. The exact strings of the parent are not used there, because `only` and `with` can replace them. In the parent of `extends` nothing is known about a name, because the rest of the child runs first. An `include` function inside a larger expression has no place.

**The record.** An escaped value without a known place has the context `unknown`, no credit and the limit `render_protection_unresolved`. A raw output, and an operation that is not modeled, keep the context and the protection of `stage`. Encoding before a stored write counts only in a known place, so `linkStorage` does not credit it in such a raw field. The whole URL of a link that `stage` reports as raw stays raw, also when the walk reads the place in another way. When a field that wrote markup is too far away for the excerpt of the record, the place is not claimed. A record of several renders has the context, the protection and the reason of its weakest path: raw, then unknown, then encoded.

**The five questions.**

1. The pattern: the place of a value in a page depends on output that a template writes before it.
2. The rule: follow the output while each piece is known. Cases: a raw literal opener, a string of the template, a `Markup` object, a tag split by a trimmed newline, a template that is included after an opener.
3. The walk is the same for every language. The Twig part says only what a tag or an expression writes. It is needed because Twig has its own rules for that.
4. The simplest version gives no place after any field. It would lose the script context of the issue and all fields of the fixtures in the next section.
5. The record has the context `unknown` and the limit, and the report shows both.

## Fields with their own input record

The strict rule of the JavaScript reader says that a raw field of unknown content ends the known part, also when it has its own record. It was built first and measured. It changes eight records of two fixtures. Eight cases of `TestSymfonyCoverageTwig` (CV-31, 32, 34 to 37, 39 and 42) and `TestArchitectureBaseline` then fail on `stage` expectations. No other fixture changes, `doctrine-storage` included.

| Fixture | Field after the raw one | `stage` | Strict rule |
|---|---|---|---|
| `symfony/coverage`, `tw.html.twig` | `{{ asset('uploads/' ~ q) }}`; `{{ q }}` in `href="/go/…"` | url, encoded (2) | unknown, unknown |
| | `{{ q }}` in `src="…"`, `src="/js/…"`, `href="java…"` | url, unknown (3) | unknown, unknown |
| | `{{ q }}` in `autoescape 'js'` | html_text, unknown | unknown, unknown |
| | `{{ q }}` in `value="…"` | html_attribute, encoded | unknown, unknown |
| `symfony/twig-raw`, `raw.html.twig` | `{{ q\|e }}` | html_text, encoded | unknown, unknown |

So there is one exception: **a raw field that writes one request value and nothing else does not move the fields after it.** The report has that field as a raw finding, and each input is assessed on its own. The value must come from the request through assignments only. A raw field with an application value, a stored value, or a request value that the template or the code joined with text or changed, ends the known part. The owner decides whether to keep the exception or to change these fixtures, so that both readers have the strict rule.

## Limits

- A field in or after `block`, `extends`, `include`, `if`, `for`, `macro`, `embed` or an unknown tag has no known place. Most pages of a Symfony application have all their fields in blocks. There, every escaped field loses the credit that `stage` gives. In the sample application vuln-symfony that is 15 of 15 escaped fields. The 3 raw fields stay raw.
- The exception above: a submitted raw value can open a script around later fields, and those keep their credit. The default text of a request read, `get('q', '<script>')`, is part of the request value.
- `{{ q\|escape\|raw }}` stays raw as on `stage`, although Twig writes it escaped. For the fields after it, it counts as escaped.
- `{{ q\|raw\|nl2br }}` keeps the credit of `stage`, although Twig does not escape it. An escaped field whose own value can be a `Markup` object keeps its credit too. Both are the credit of a field for its own value, not for its place.
- The scheme of a URL that starts with an earlier field, as in `href="{{ base }}/{{ q }}"`, is judged as on `stage`.
- `import`, `from`, `do` and other tags that write nothing are not listed, so they end the known part.
- A Twig extension that replaces a built-in filter or function is seen only when it extends `AbstractExtension` in the project. Code that writes by itself during an expression, other delimiters and a page that a script rewrites are not followed.

## Generated checks

`TestTwigGeneratedPages` builds 800 pages from a fixed seed and renders each in three routes: with a paragraph, with a script opener, and with both in one action. It checks that no page stops the reader, that each record has its request value and its span, that each `{{ q\|raw }}` has a raw record, that nothing after an unread piece is credited, and that two renders give the paths of both and the weakest of them as the record. It does not know what Twig writes. A local comparison with the real Twig did that, and its numbers are in the pull request.

## Comparison with the other readers

The defect without syntax: the place of a value in a page depends on output that is written before it. The table with the probes of every reader is in the [contract of issue 784](js-emitted-template-markup.md#comparison-with-the-other-readers). In it, the Twig row is this change. The other forms in PHP are [issue 792](https://github.com/zazzcode/zazzles/issues/792). They need the same walk and an ordered list of the pieces that code writes.
