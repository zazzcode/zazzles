# Emitted HTML in Twig

[Issue 785](https://github.com/zazzcode/zazzles/issues/785) describes an output in script that looks like ordinary text because a previous field opened the script. [Issue 784](https://github.com/zazzcode/zazzles/issues/784) is the same defect in EJS and Handlebars. Its [contract](js-emitted-template-markup.md) owns the shared walk `parse.HTMLPlacement`. This change is stacked on it, uses the walk and adds one comparison of two places to it.

## Acceptance

1. An opening script tag that a raw Twig field writes has the same effect as the literal tag. The later field keeps its request value and its span.
2. An escaped opening tag leaves the next field in text, with the escape before or after `raw`.
3. After output that was not read, the later escaped field stays, with an explicit limit and without credit. A paragraph, a direct script and a raw field keep their results.
4. One action that renders a template twice has the context of each render in its paths. The record speaks for the weakest path.
5. A field in a branch, a loop, a block or an included template keeps its credit when its place is known there.
6. No field record or request value of `stage` disappears. Credits change only as this contract says. Eight expectations of existing tests change with it, in [a draft of their own](#the-strict-rule-for-raw-fields).

## Scope and implementation

Branch `fix-785-php-emitted-twig-markup` on `fix-784-js-emitted-template-markup`. The package `scan/internal/langphp` owns the Twig syntax. `scan/internal/parse` gets one method, `HTMLPlacement.SamePlace`, and nothing in it changes. `scan/internal/langjs` does not change.

| File | Part |
|---|---|
| `scan/internal/langphp/twig_template.go` | one reading of a template: its pieces, its bodies and its blocks |
| `scan/internal/langphp/twig_layout.go` | the walk over the pieces of a whole render, which gives each field its place |
| `scan/internal/langphp/twig_write.go` | what an expression is known to write |
| `scan/internal/langphp/twig.go` | the render call, the regions of a template and the records of its fields |
| `scan/internal/langphp/twig_expr.go`, `twig_functions.go` | the value of an expression, now with what it writes |
| `scan/internal/langphp/symfony_controller.go`, `symfony_project.go` | the strings of a render call; the packages of `composer.json` |
| `scan/internal/langphp/values.go`, `flow.go`, `calls.go`, `call_methods.go`, `class_index.go` | the mark `unread` of a value with an alternative that was not read |
| `scan/internal/langphp/sql.go`, `xss.go` | a stored value in a raw field without a known place; one shared reason text |

Tests: `twig_emitted_html_test.go`, `twig_layout_test.go`, `twig_known_test.go`, `twig_fields_test.go` and `twig_generated_test.go` in the same package. User guides: [XSS analysis](../../../docs/scan/analysis/xss.md#where-a-template-field-appears) and [Twig coverage](../../../docs/scan/detection-capabilities/twig.md).

## Verification

The focused tests under the race detector, the packages `scan/...` and `tools/docguard`, vet, and the architecture baseline of the scan CLI. On this branch alone the eight cases below and the baseline fail. They pass together with the approved test change. No paid run. The owner reviews and merges.

## Approach

Three attempts used a type of their own with a guard for each form that a review found. They are replaced by the rule of issue 784: follow what the page writes while each piece is known, and credit no escaping from the first piece that is not.

**Read, then place.** Each template is evaluated once, in the order of `stage`. That gives the records and a list of pieces: text, fields, branches, loops, blocks and included templates. When the whole render is read, one walk goes over the pieces in the order of the output and gives each field its place. A field that the walk does not reach, or reaches at two different places, has none.

**One list.** `twigRegions` makes the one list of text and tags of a template, and everything uses it. A tag without its end, a line comment in a tag and an interpolated string end the known part, because Twig can end such a tag at another place.

**What an expression writes** (`twigWrite`). The zero value is "not read". An expression is known in one of these ways:

- Its exact text: a string in the template, or a string that the render call gives directly in its array. A later part of the array without a literal key, or a project global of the same name, takes that away. A string with an escape sequence is not exact.
- It has no markup character: an explicit escape with a known strategy, a comparison, or a number or boolean of the variable `loop` in a `for`.
- It is an ordinary string or number, so autoescape escapes it. A literal, a request value and a stored value are, when **every** alternative of the value was read. A `Twig\Markup` object is not escaped, and code that was not read or a session can give one.
- It is any number of complete elements, or none: a function in [the table of packages](#functions-of-packages).

**Every alternative.** The PHP reader gives an empty value for an expression that it does not read, and it dropped that side when it joined two values. Now such a side leaves the mark `unread` on the result. So does a side without content, such as an object, a rendered view or a value of the environment, and the result of a call that the reader did not follow. A string that PHP makes (`.`, quotes, a heredoc, a cast) has no mark, because it is never an object. An array keeps apart that one element was not read and that any name can have another value. Only the Twig reader reads the mark, so no other record changes.

**What a name holds.** A name is known until Twig can give it another value:

- A name before a single `=` in any tag counts as assigned, also in a condition or in an argument. When something else is before the `=`, as in `{start} = vars`, no name is known after it.
- `{% with %}` and the names of an `include` are read whole, as one list with fixed names. Otherwise no name is known in the body or in the included template. With `only` in a `with`, no name of the outer scope is known in the body.

Twig decides what it escapes, and the reader follows it: a string in the template is written as it is, `raw` does not undo an explicit escape, and an explicit escape also escapes a `Markup` object. Checked with Twig 3.21.1 and 3.31.1.

**Bodies.** One rule decides, from the state of the walk and not from the tag: a body is safe when it leaves the place as it was, or when it starts and ends in plain text. `HTMLPlacement.SamePlace` compares the places and leaves out what the walk keeps for itself, such as the last characters of a script. So a branch in an inline script keeps the page after it. A body with `</script>`, a comment opener or a part of a tag is at another place.

- Each branch of an `if` is walked from the place before it. When one does not come back, the place after it is lost.
- The body of a `for` must also hold when it runs again (`HTMLPlacement.Repeats`). If not, no field of the body has a place. The result for one place is kept, so nested loops take linear time.
- `with`, `spaceless`, `apply spaceless` and a block add nothing of their own. The text of `verbatim` is literal output.
- A comment, `set`, `autoescape`, `import`, `from` and the definition of a macro write nothing. Any other tag, `apply` with another filter included, ends the known part.
- A name that a body sets is not known after it, and in a loop not before the assignment either.

No whitespace marker is emulated.

**Blocks.** The walk starts at the topmost parent. At a block it takes the body of the template nearest to the rendered one, as Twig does. So a block starts where the parent has it, and everything before it must be known. Only the body that is written counts, not the old one of the parent. The chain of parents has the depth limit of the reader.

- The walk loses the place for `parent()`, a parent whose name is not a literal or that is not found, `use` and `embed`.
- A `block()` function anywhere in the render can write a block at a second place, so then no field in a block has one. The same holds for a block in a captured text.
- The text of a child outside its blocks runs before the parent, and a block runs with the names of the parent. A name that another template of the chain can set is not known.
- `renderBlock` writes one block and not the text before it, so its fields have no place.

**Another template.** The records of an included template or of a block of a child show only their own markup. So their fields have a place only when it starts in plain text, and the place after it is known only when it comes back. The exact strings of the including template are not used, because `only` and `with` can replace them.

**The record.** An escaped value without a known place has the context `unknown`, no credit and the limit `render_protection_unresolved`. A raw output, and an operation that is not modeled, keep the context and the protection of `stage`. Encoding before a stored write counts only in a known place, so `linkStorage` does not credit it in such a raw field. The whole URL of a link that `stage` reports as raw stays raw, also when the walk reads the place in another way. When a field that wrote markup is too far away for the excerpt of the record, the place is not claimed. A record of several renders has the context, the protection and the reason of its weakest path: raw, then unknown, then encoded.

**The five questions.**

1. The pattern: the place of a value in a page depends on output that a template writes before it.
2. The rule: follow the output while each piece is known. Cases: a raw literal opener, a string of the template, a `Markup` object, a tag split by a trimmed newline, a template that is included after an opener.
3. The walk over the markup is the same for every language. The Twig part says only what a tag or an expression writes. It is needed because Twig has its own rules for that.
4. The simplest version gives no place after any field. It would lose the script context of the issue and all fields of the fixtures in the next section.
5. The record has the context `unknown` and the limit, and the report shows both.

## The strict rule for raw fields

After a raw field of unknown content, no later escaped field has a known place, whether or not the raw field has a record of its own. This is the rule of the JavaScript reader (issue 784). An earlier version of this draft had an exception for a raw field that writes one request value and nothing else. Review pass 3 showed that the value does not prove this: a heredoc with markup and a value with an unread alternative passed. The owner decided on 2026-12-27: "strict rule for #788, approve the fixture changes".

Eight records of two fixtures change. Eight cases of `TestSymfonyCoverageTwig` (CV-31, 32, 34 to 37, 39 and 42) and `TestArchitectureBaseline` have the old expectations. The new ones are in a draft of their own, stacked on this one, because [existing tests are protected during a repair](../../standards/testing.md#protect-existing-tests-during-a-repair).

| Fixture | Field after the raw one | `stage` | Strict rule |
|---|---|---|---|
| `symfony/coverage`, `tw.html.twig` | `{{ asset('uploads/' ~ q) }}`; `{{ q }}` in `href="/go/…"` | url, encoded (2) | unknown, unknown |
| | `{{ q }}` in `src="…"`, `src="/js/…"`, `href="java…"` | url, unknown (3) | unknown, unknown |
| | `{{ q }}` in `autoescape 'js'` | html_text, unknown | unknown, unknown |
| | `{{ q }}` in `value="…"` | html_attribute, encoded | unknown, unknown |
| `symfony/twig-raw`, `raw.html.twig` | `{{ q\|e }}` | html_text, encoded | unknown, unknown |

## Functions of packages

The table `twigMarkupFunctions` has two names, `encore_entry_script_tags` and `encore_entry_link_tags` of `symfony/webpack-encore-bundle`. [General detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first) asks what code that names a library must answer:

- **The pattern:** a template function that returns finished markup.
- **The rule without the name:** such output is not read. The fields after it stay as records, with the context `unknown` and the limit. Nothing is found by a name.
- **What a name adds:** precision only. Fields after the call keep their place.
- **Why the general steps cannot do it:** the function is in a package that is not part of the project, so its code is not read. What it writes stands neither in the template nor in the project. A question to the decision model comes after the reader has given the fields their places. Without the two names no page of the sample application vuln-symfony has a place, because its base template calls one.

An entry counts only when it is proven. The `require` section of the project's `composer.json` has the package. No class in the scanned code declares a function of that name, with `new TwigFunction` or with `#[AsTwigFunction]`. A declaration whose name is not read can have any name. The same check applies to every built-in filter and function that the reader knows. The result counts as any number of complete elements, or none, so the place stays only in plain text. In a script, a style, a title, a tag or an attribute it is lost. This was read in the source of symfony/webpack-encore-bundle 2.x.

A separate proposal about declaring such facts for every language is being written. Nothing of it is built here.

## Limits

- Sample application vuln-symfony, offline: none of the 15 escaped fields keeps the credit of `stage`. All are `unknown`, and the 3 raw fields stay raw. Its base template calls `encore_entry_script_tags`, but its `composer.json` does not require the package, so the function is not proven. In a copy that requires the package, or without that call, 9 of the 15 keep their credit. The other 6: two in a loop with output that can be markup (a stored raw value, `template_from_string`), two in a loop with a field between the attributes of a tag, one after flash messages, which can be `Markup` objects, and one after a raw name that this render call does not give.
- A branch, a loop or a field between the attributes of a tag, such as `<option {% if a %}selected{% endif %}>`, ends the known part. That is the rule of the shared walk.
- Ordinary output that is not read, so the fields after it have no known place: `importmap()`, form functions and other functions that return markup; `{{ 1 + 2 }}`, `round`, `abs`, `max()`, `random()` and `cycle()`; `{{ app.user.username }}`; `{% trans %}`; `{%- include('x') %}`, the tag with parentheses. A field inside `{% set t %}…{% endset %}` has no place either, because the text can be written anywhere.
- `{% autoescape false %}{{ r }}{%~ endautoescape %}{{ q }}`: `stage` did not read a tag with `~` and reported `q` as raw. Twig escapes it, and it is now encoded in its place. This is the one form in which a raw record of `stage` does not stay raw.
- `{% block title q %}` with a value in the short form has only the record of the render call, as on `stage`. So has a string with an interpolation, `{{ "#{q}" }}`.
- The default value of a request read, `get('q', '<b>')`, is part of the request value. PHP code that changes a variable by reference, as `$svc->fill($x)` can, is not seen.
- A template that is included once by a literal name and once by a list or a condition keeps the place of the literal include, as on `stage`.
- `{{ q\|escape\|raw }}` stays raw as on `stage`, although Twig writes it escaped. For the fields after it, it counts as escaped.
- `{{ q\|raw\|nl2br }}` keeps the credit of `stage`, although Twig does not escape it. An escaped field whose own value can be a `Markup` object keeps its credit too ([issue 819](https://github.com/zazzcode/zazzles/issues/819)). Both are the credit of a field for its own value, not for its place.
- The scheme of a URL that starts with an earlier field, as in `href="{{ base }}/{{ q }}"`, is judged as on `stage`.
- `do` and other tags that write nothing are not listed, so they end the known part.
- `new Markup($request…)` in the code of the application drops the request value, as on `stage`: such a field has no record.
- A Twig extension of a package that replaces a built-in filter or function is not seen. Neither is a tag of an extension that sets a name in a child template. Code that writes by itself during an expression, other delimiters and a page that a script rewrites are not followed.

## Generated checks

`TestTwigGeneratedPages` builds 800 pages from a fixed seed, a third of them with a parent, and renders each in three routes: with a paragraph, with a script opener, and with both in one action. The pages have raw request fields, names that a `with` or an assignment changes, bodies in a script, and the functions of Encore. It checks that no page stops the reader, that each record has its request value and its span, that each `{{ q|raw }}` has a raw record, that nothing after an unread piece, in a loop that holds one, or in a block without a known place is credited, and that two renders give the paths of both and the weakest of them as the record. It does not know what Twig writes. Whether a branch or a loop leaves markup open also depends on what is around it, so the test claims that only where the page starts with such a body. A local comparison with the real Twig did that, and its numbers are in the pull request.

## Comparison with the other readers

The defect without syntax: the place of a value in a page depends on output that is written before it. The table with the probes of every reader is in the [contract of issue 784](js-emitted-template-markup.md#comparison-with-the-other-readers). In it, the Twig row is this change. The other forms in PHP are [issue 792](https://github.com/zazzcode/zazzles/issues/792). They need the same walk and an ordered list of the pieces that code writes.
