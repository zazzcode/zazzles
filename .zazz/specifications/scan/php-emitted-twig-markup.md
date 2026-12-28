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
| `scan/internal/langphp/twig_given.go` | which PHP values are text for sure, and what a render call gives its page |
| `scan/internal/langphp/twig.go` | the render call, the regions of a template and the records of its fields |
| `scan/internal/langphp/twig_expr.go`, `twig_functions.go` | the value of an expression, now with what it writes |
| `scan/internal/langphp/symfony_controller.go`, `symfony_project.go` | the strings of a render call; the packages of `composer.json` |
| `scan/internal/langphp/sql.go`, `xss.go` | a stored value in a raw field without a known place; one shared reason text |

Tests: `twig_emitted_html_test.go`, `twig_layout_test.go`, `twig_known_test.go`, `twig_fields_test.go` and `twig_generated_test.go` in the same package. User guides: [XSS analysis](../../../docs/scan/analysis/xss.md#where-a-template-field-appears) and [Twig coverage](../../../docs/scan/detection-capabilities/twig.md).

## Verification

The focused tests under the race detector, the packages `scan/...` and `tools/docguard`, vet, and the architecture baseline of the scan CLI. On this branch alone the eight cases below and the baseline fail. They pass together with the approved test change. No paid run. The owner reviews and merges.

## Approach

Three attempts used a type of their own with a guard for each form that a review found. They are replaced by the rule of issue 784: follow what the page writes while each piece is known, and credit no escaping from the first piece that is not.

**Read, then place.** Each template is evaluated once, in the order of `stage`. That gives the records and a list of pieces: text, fields, branches, loops, blocks and included templates. When the whole render is read, one walk goes over the pieces in the order of the output and gives each field its place. A field that the walk does not reach, or reaches at two different places, has none.

**One list.** `twigRegions` makes the one list of text and tags of a template, and everything uses it. A tag without its end, a line comment in a tag and an interpolated string end the known part, because Twig can end such a tag at another place.

**What an expression writes** (`twigWrite`). The zero value is "not read". An expression is known in one of these ways:

- Its exact text: a string in the template, or a string in the array of the render call. A later part of the array without a literal key takes that away. A string with an escape sequence is not exact.
- It has no markup character: an explicit escape with a known strategy, a comparison, or a number or boolean of the variable `loop` in a `for`.
- It is an ordinary string or number, so autoescape escapes it. A `Twig\Markup` object is not escaped, so a value counts only when the reader knows that it is text: [the rule for PHP values](#php-values).
- It is any number of complete elements, or none: a function in [the table of packages](#functions-of-packages).

### PHP values

Review passes 3 and 4 found the same problem in new forms. The reader marked a value as not read where it saw a write, and PHP has writes that it does not see. The stop rule applied: the mark is gone, and the question is turned around. **A value counts as text only when the reader read every mention of it.** Anything that is not named here does not count.

- **An expression** counts when it is a literal, a read of the request, a joined or quoted string, a cast to a string or a number, a function of PHP that always gives text (a short list), or an operator, a condition or an array whose every part counts. The default value of a request read must count too.
- **A name** counts when its function has one plain assignment of a value that counts, as a statement, and every other mention only reads it: in an expression, a condition, a `return`, an array, the render call or a function of the short list. A second assignment, destructuring (also of the name itself, which can take a reference to a part of it), a target of `foreach`, a reference, an argument of any other call, `global`, `static` and `unset` are other mentions. When the function has `extract`, `compact`, `$$name`, `eval` or an `include`, no name counts. The same holds in a file with a `use function`, because an import can give `extract` another name.
- **The array of a render call** must be written in the call or in the one assignment of its name. Each element is judged alone. An array inside it counts only as a whole.
- **A global** of the project's `twig.yaml` counts when the render call gives no value of that name. In Twig the value of the render call wins (`$context + $this->getGlobals()`, and checked with Twig 3.31.1).

**An extension of the project.** The result of its function or filter never counts as text, so the fields after it have no known place. Its own field keeps its record. An earlier version read the options and the method. Three reviews in a row found a new form in which that was wrong, the last one with named arguments, `TRUE` as an option and a method that a subclass replaces. By the stop rule the reading is deleted.

**What a name holds.** A name is known until Twig can give it another value:

- A name before a single `=` in any tag counts as assigned, also in a condition or in an argument. When something else is before the `=`, as in `{start} = vars`, no name is known after it.
- `{% with %}` and the names of an `include` are read whole, as one list with fixed names. A key with an escape sequence is not one. Otherwise no name is known in the body or in the included template. With `only` in a `with`, no name of the outer scope is known in the body.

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

**Every include.** An included template has a place only when every include of the render was read. Otherwise the reader does not know where else the template is written, and all fields of included templates are recorded without a place. An include was read when the reader evaluated it and found its template. These were not:

- a list of names, a condition, a variable, a name with an escape sequence, a namespace, or a file that is not found, in the tag and in the function `include()`;
- an `include()` in an expression that is not evaluated: in the names of a `with`, in a short block, in a string or in a form that the parser does not know. The reader compares the calls in the text of a tag with the calls that it evaluated;
- a `block()` that is not a call with one argument: `block('b', 'other.html.twig')` writes a block of another template;
- a parent that is not read, `use`, `embed`, and the macros of another file. The macros of the own file are read;
- a tag that is not modeled, and a tag whose end is not found.

`source()` writes the text of a template and does not run it, so it is no include. A template that is written inside itself has no place either.

**The record.** An escaped value without a known place has the context `unknown`, no credit and the limit `render_protection_unresolved`. The scheme of an address is fixed only by text that is written for sure before the field in the same attribute value. A branch, a loop, a captured text or an included template does not give such text, and neither does the text after it. A raw output, and an operation that is not modeled, keep the context and the protection of `stage`. Encoding before a stored write counts only in a known place, so `linkStorage` does not credit it in such a raw field. The whole URL of a link that `stage` reports as raw stays raw, also when the walk reads the place in another way. When a field that wrote markup is too far away for the excerpt of the record, the place is not claimed. A record of several renders has the context, the protection and the reason of its weakest path: raw, then unknown, then encoded.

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

An entry counts only when it is proven. The `require` section of the project's `composer.json` has the package. No class in the scanned code declares a function of that name, with `new TwigFunction`, its old names or `#[AsTwigFunction]`. A declaration whose first argument is not a literal name can have any name, and so can one of a class that the project derives from the class of Twig. The same check applies to every built-in filter and function that the reader knows. The result counts as any number of complete elements, or none, so the place stays only in plain text. In a script, a style, a title, a tag or an attribute it is lost. This was read in the source of symfony/webpack-encore-bundle 2.x.

The general way to declare such facts for every language is proposed in [pull request 850](https://github.com/zazzcode/zazzles/pull/850) ([issue 849](https://github.com/zazzcode/zazzles/issues/849)). The table is what it replaces. A checked row there would also decide [`path` and `url`](#limits), which the reader counts as text today. Nothing of it is built here.

## Limits

- Sample application vuln-symfony, offline: none of the 15 escaped fields keeps the credit of `stage`. All are `unknown`, and the 3 raw fields stay raw. Its base template calls `encore_entry_script_tags`, but its `composer.json` does not require the package, so the function is not proven. In a copy that requires the package, 2 of the 15 keep their credit: the first field of two pages. The other 13 come after another field of an entity, whose getter is a project method, or stand in a loop with one.
- A branch, a loop or a field between the attributes of a tag, such as `<option {% if a %}selected{% endif %}>`, ends the known part. That is the rule of the shared walk.
- Ordinary output that is not read, so the fields after it have no known place: `importmap()`, form functions and other functions that return markup; `{{ 1 + 2 }}`, `round`, `abs`, `max()`, `random()` and `cycle()`; `{{ app.user.username }}`; `{% trans %}`; `{%- include('x') %}`, the tag with parentheses. A field inside `{% set t %}…{% endset %}` has no place either, because the text can be written anywhere.
- `{% autoescape false %}{{ r }}{%~ endautoescape %}{{ q }}`: `stage` did not read a tag with `~` and reported `q` as raw. Twig escapes it, and it is now encoded in its place. This is the one form in which a raw record of `stage` does not stay raw. The owner accepted it on 2026-12-27: "yes - this is fine".
- `{% block title q %}` with a value in the short form has only the record of the render call, as on `stage`. So has a string with an interpolation, `{{ "#{q}" }}`.
- `path` and `url` count as text that cannot change the place of later fields. The engine does not escape their result when it marks it safe, which is the common case. The router percent-encodes the route and its parameters. The base URL and the host come from the request context, which is not read. `stage` credits the later fields too.
- The owner accepted the cost of the rule for PHP values on 2026-12-27: "accept the cost for #788, file the declared-types issue". [Issue 864](https://github.com/zazzcode/zazzles/issues/864) is the follow-up: a value with a declared scalar type can never be a `Markup` object.
- Ordinary PHP forms that do not count, although the reader could follow them ([issue 864](https://github.com/zazzcode/zazzles/issues/864) is about the ones with a declared type): a value that a project method returns, which includes every getter of an entity; a parameter of the action, as in `show(string $slug)`; a default with a later assignment, `$x = 'none'; if ($a) { $x = $r; }`; a name that is also an argument of a project or package method, as in `$logger->info($x)`; an array that two render calls get; an element beside an unread one in a nested array; `str_replace` and other functions of PHP that are not in the short list. The later fields are `unknown`.
- The default text of a request read, `get('q', '<b>')`, is part of the request value. A default that is not text does not count.
- Code that puts an object into the request, as `$request->query->set('q', $markup)` does, is not seen.
- Three places of a template are not seen, as on `stage`, and its fields keep the place that is seen:
  - a page that writes itself again by a computed name, by `{% include _self %}` or by `{% embed %}` with its own name. A template that includes itself by a literal name has no place;
  - a parent template that a child writes again by a computed name;
  - a template that PHP renders: by a function of the project such as `{{ widget('part.html.twig') }}`, by `renderView` with `{{ html|raw }}` in a script, or by code that joins it to `'<script>'`.
- The result of a function or a filter of a project extension does not count as text, also when its method always returns text. Whether a method of the project returns text is the question of [issue 864](https://github.com/zazzcode/zazzles/issues/864), and an extension method with a declared scalar return type belongs there.
- The rule for unread includes also takes places away where nothing is wrong: a page with one `{% include name %}`, one import of macros or one tag that is not modeled gives the fields of its included templates no place. The fields of the page itself and of its blocks keep theirs.
- `{{ q\|escape\|raw }}` stays raw as on `stage`, although Twig writes it escaped. For the fields after it, it counts as escaped.
- `{{ q\|raw\|nl2br }}` keeps the credit of `stage`, although Twig does not escape it. An escaped field whose own value can be a `Markup` object keeps its credit too ([issue 819](https://github.com/zazzcode/zazzles/issues/819)). Both are the credit of a field for its own value, not for its place.
- The scheme of a URL that starts with an earlier field, as in `href="{{ base }}/{{ q }}"`, is judged as on `stage`.
- `do` and other tags that write nothing are not listed, so they end the known part.
- `new Markup($request…)` in the code of the application drops the request value, as on `stage`: such a field has no record.
- A Twig extension of a package that replaces a built-in filter or function is not seen. Neither is a tag of an extension that sets a name in a child template. Code that writes by itself during an expression, other delimiters and a page that a script rewrites are not followed.

## Generated checks

`TestTwigGeneratedPages` builds 800 pages from a fixed seed, a third of them with a parent, and renders each in three routes: with a paragraph, with a script opener, and with both in one action. The PHP code of each page gives one name in one of 39 ways: a literal, one assignment, one assignment and another mention, or an array that is written or merged. The pages have raw request fields, names that a `with` or an assignment changes, bodies in a script, and the functions of Encore. It checks that no page stops the reader, that each record has its request value and its span, that each `{{ q|raw }}` has a raw record, that nothing after an unread piece or a PHP value that does not count, in a loop that holds one, or in a block without a known place is credited, and that two renders give the paths of both and the weakest of them as the record. It does not know what Twig writes. Whether a branch or a loop leaves markup open also depends on what is around it, so the test claims that only where the page starts with such a body. A local comparison with the real Twig did that, and its numbers are in the pull request. Its PHP code is fixed: every value is in the array of the render call.

## Comparison with the other readers

The defect without syntax: the place of a value in a page depends on output that is written before it. The table with the probes of every reader is in the [contract of issue 784](js-emitted-template-markup.md#comparison-with-the-other-readers). In it, the Twig row is this change. The other forms in PHP are [issue 792](https://github.com/zazzcode/zazzles/issues/792). They need the same walk and an ordered list of the pieces that code writes.
