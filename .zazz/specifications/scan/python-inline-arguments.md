# Python inline template arguments

[Issue 766](https://github.com/zazzcode/zazzles/issues/766) covers one repair in `scan/internal/langpy`.
The defect without syntax: **a template text and its data disappear when the call gives them by name or
unpacked from a mapping instead of by position.** The render call is read once, and the template compiler
and the HTML output use the same text and the same values.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## Acceptance

1. Read positional and named source consistently for both HTML and template-source records. A data argument alone cannot supply the source (`TestPythonInlineArguments`).
2. Resolve a literal or assigned dictionary passed with `**`, including beside a named source. Preserve the output's filter and ordinary autoescape (`TestPythonInlineArgumentsOnlyDictionary`).
3. Keep a gap at the render call on its own route when the mapping is not fully read. Preserve the values that were read (`TestPythonInlineArgumentsOtherHandler`, `TestPythonInlineArgumentsEntries`).

## The rule

Keep and add. The values that the reader has for a mapping always go to the template. When the mapping is
not fully read, each of them can also be something else: raw stays raw, an escaped output becomes
`unknown`, and the route gets the gap `template_binding_unresolved` at the call.

A mapping is fully read in two forms only:

1. a dictionary with literal keys, written in the call;
2. a name that the function around the call has only as **one** statement `name = {...}` with literal keys, and as `**name`.

Any other occurrence of the name in that function leaves the mapping open, in whatever scope and form it
stands. There is no lookup of scopes and no list of ways to change a dictionary.

The same check holds for **what the dictionary is made of**. A variable that is written in the
dictionary and occurs again where it can run before the call leaves the mapping open, whatever its type:
the dictionary holds the object, and any use can change it. That is up to the end of the statement of the
call, or of the `for` or `while` around it, and anywhere in a function inside. An `else` branch, an
`except` and code after the call do not count. Imports, functions and builtins are no variables here.

Such a use changes an object and not which object the entry is. So an output that escapes the **whole**
entry (`{{ q }}`, no field, no `|safe`, autoescape on) stays escaped, with the gap. The page escapes the
text of the object, whatever is in it: a text and a number cannot change, and of a list or a dictionary
the text of the container is escaped, also when an element is markup. An object of a call that is not
read can say itself that it is markup (`__html__`), so it becomes `unknown`. So does every entry when the
name of the mapping has another use, because an entry can then be replaced.

What follows from "keep and add":

- An output of a name that no read mapping holds takes the value of the open mapping itself. A name that is a field of
  an open mapping also gets what the mapping holds beyond its fields: `{'q': ''} | request.args`.
- "Open" is applied where the output is recorded, so it holds for a field at any depth.
- An entry of which nothing is known (no source, no constant) gives the gap where the template writes it. A name
  that is in no mapping, such as `request.path` or a loop variable, says nothing about a mapping that is read.
- `source` is taken from any read mapping. A mapping whose text is not known, or that is not read, stays the possible template text as a whole.

**The template text.** The rule for the mapping holds for the text. It is known in two forms only:

1. a string literal, literals next to each other, or literals joined with `+` (not a mix of both), written in the call or as a key of a read mapping;
2. a name with exactly **one** binding, to such a text. For a name of the function, no other binding stands in
   that function. For a name of the file, none stands anywhere in the file, and no code of the project
   assigns to an attribute of that name. An `import *` counts as a binding of every name of the file, wherever it stands.

The reader has a literal as the source spells it, so an escape could hide a tag. A literal that is not raw and has
a backslash is known only when the text that Python has shows the same page: every `{{ … }}` and `{% … %}` is
the same, character by character, and every output stands in the same place of the HTML (text, attribute, script, …)
in both. An escape that the reader does not decode is not known.

A text cannot change, so reads do not count. Every form that is not known to only read a name is a binding, so
there is no list of ways to set one. The value that the reader has is not asked: it can be one of several texts
(`load() or T`), or what an unread call got and not what it returned. For any other text the outputs are
recorded where the reader has a constant, the records of `stage` stay, and the route gets the gap
`template_parse_unresolved`, also in the plain form. A text that is itself request data has its own records and no such gap.
Literals next to each other were not read before. Their outputs are now recorded in the plain form too.

**Why a check of the name and not of the value.** The value at the call has the fields, but not who else
holds the dictionary. The reader does not run class bodies, functions that it does not call, or unread
calls, so an identity on the value would miss changes made there. Reviews 1 to 3 each found one more
scope in which the earlier lookup by definition was wrong. An occurrence in the text needs no scope: a
wrong guess can cost precision and cannot hide a change.

## Design questions

1. **Pattern:** data handed to an operation in a container instead of one by one.
2. **Rule and cases:** the rule above. A literal in the call, a name that is only unpacked, and a name with
   any other use (changed, handed on, given a second name) in `TestPythonInlineArgumentsOnlyDictionary`.
3. **Other languages:** see the comparison below. `**` and `source=` are Python call syntax, so binding them belongs to this reader.
4. **Simplest version:** a gap for every named mapping. It loses the ordinary `ctx = {...}` followed by
   `**ctx`, which the issue expects to be read.
5. **Failure:** the route shows the gap at the call, and the output is never settled as escaped.

## Limits

Those that open a mapping are gaps, pinned in `TestPythonInlineArgumentsOnlyDictionary` or `TestPythonInlineArgumentsEntries`.
Those of the text are gaps too, pinned in `TestPythonInlineArgumentsWrittenText` or `TestPythonInlineArgumentsEscapedText`.

- Ordinary texts that are constant and are not accepted: the result of a call or a method (`dedent(T)`, `T.strip()`),
  a formatted text (`'a' % x`), a join with a name (`H + '<p>…'`), a name of a name (`t = T`), a constant that is imported
  from another file of the project, a text of the function around, and a name of the file that another function also
  uses for a variable of its own. The records are those of `stage`.
- A mix of both joins (`'a' + ('b' 'c')`), an entry of a container (`D['t']`), an attribute of a class (`Page.t`)
  and an f-string without values are constant and not accepted either.
- A name of the file is not known when the file has an `import *` anywhere, also when an unconditional `T = '…'` follows it.
- An escape inside a tag is not accepted, also when the page is the same: `{{ url_for(\'home\') }}` in a text with single
  quotes. Nor are escaped quotes around an output, `<a class=\"{{ q }}\">`: the reader does not see the attribute in the
  source spelling. Nor is a character by its name (`\N{…}`), an octal escape of one or two digits, or a line that goes on
  (`\` at its end) in a file with CR LF. By position the record stays the one of `stage`.
- A name that is set through a namespace object (`setattr(pages, 'CARD', …)`, `sys.modules[…].__dict__`) or through an
  alias of `exec` or `globals` is not seen.

- The name is another variable in a class body, a function inside, a parameter or a comprehension of the
  same function. The mapping is reported as open although it did not change (review 3 found the class body).
- The function only reads an entry, `ctx['q']`. What it reads can be changed through that.
- The name is only the name of an argument, `log(ctx=1)`, or the mapping is grouped, `**(ctx)`.
- A variable in the dictionary is only read between the dictionary and the call, as in `log(q)`. The route has
  the gap, and only an output that does not escape the whole entry becomes `unknown`. In 16,928 Python files
  of a local package installation, 47 dictionaries pass the name rule, and this opens about 5 of them (11 %),
  measured with a script that approximates the rule.
- A mapping unpacked inside another one, `{'q': '', **request.args}`: the reader does not have its value, so there is the gap and no record.
- An object in the dictionary that changes through another name is missed, as it is for `q=value`.
- A request value that a known text does not write keeps the template record of `stage` when the mapping is
  the first argument. That is a false record that `stage` has too.
- A helper of the project with `**kw` in its signature is outside this change ([issue 805](https://github.com/zazzcode/zazzles/issues/805)).

## Exception for the owner

"None moves closer to Protected" does not hold by the letter here. The owner accepted it on
2026-12-27 ("accept the correction for #779").

`stage` takes the first argument for the template text, also when it is `**data` and a known
text is given as `source=` or as a key. This change removes the `template_injection_candidate` there, and
the XSS record says what the template does with the data. Over the 990 generated programs, counted per
record and request read:

| Record of `stage` | Now | Count |
|---|---|---|
| XSS, raw | `encoded` | 56 |
| XSS, raw | `unknown`, with the gap | 52 |
| XSS, `unknown` | `encoded` | 8 |
| XSS, `encoded` | `unknown` | 132 |
| Template injection | removed, in 336 programs | – |

**A true raw can become `unknown`.** In 4 of the 52 the entry is replaced by markup after the dictionary is
built (`ctx['q'] = Markup(q)`, written with `{{ q }}` or `{{ q|e }}`). The page does not escape it, so the raw
of `stage` is true there. The reader does not follow the change, so the record is `unknown`, with the gap.

Every request read of `stage` is still in an XSS record of the same program. Apart from those 4, the correction is right for a
text that is really known: Flask takes `source` for the template and nothing else, so the data cannot be
in the template text, and an output of a read mapping says what the output for `q=q` says. For any other text the records of `stage` stay.

The new route gaps have two effects outside the record: coverage of an authored check needs a route
without gaps (`scan/internal/analysis/coverage_python.go`), so such a route no longer counts as covered,
and the gaps go to the decision model as `entry_gaps` (`scan/internal/judge/entry_context.go`). Both were
found by reading, not measured in a live scan.

## Cross-reader comparison

The defect without syntax: a call renders a template from a text and named values. The record, or the gap on the route, disappears
when the text or the values are passed in a less usual but accepted way. Offline probes at `bd9ac46cd`; the other readers are
unchanged from stage `a292a47c1`. Each probe ran the plain form as a control next to the variant.

| Reader | Operation | Same defect? | Tracked in |
|---|---|---|---|
| Python | `source=`, `**ctx` | Yes | This change |
| PHP | A named argument on any call, such as `render(view: …)` and `shell_exec(command: …)` | Yes, wider: the name of the argument is read instead of its value | [Issue 798](https://github.com/zazzcode/zazzles/issues/798) |
| PHP | Data as a spread array `[...$ctx]` or an unpacked argument list | Yes, without a gap | [Issue 799](https://github.com/zazzcode/zazzles/issues/799) |
| PHP | `$ctx`, `array_merge`, `compact`, `[...$ctx, 't' => 'x']` | No: the record is kept | – |
| JavaScript and TypeScript | `res.render(...args)`, template text through `.call` or `.apply` | Yes | [Issue 800](https://github.com/zazzcode/zazzles/issues/800) |
| JavaScript and TypeScript | `{...ctx}`, `ctx`, `{...req.query}`, `Object.assign` | No: the record is kept | – |
| JavaScript and TypeScript | Template text rendered with data in code, `ejs.render(text, data)` | Another defect: no record in the plain form either | [Issue 801](https://github.com/zazzcode/zazzles/issues/801) |
| Java | Handlebars text through `compile(TemplateSource)` or `compileInline` with delimiters | Yes | [Issue 802](https://github.com/zazzcode/zazzles/issues/802) |
| Java | Template data | Not applicable: the reader has no template XSS, and Java has no named arguments or unpacking | – |

A rule that the readers can share: arguments that a reader did not place on a parameter give a gap at the call, never nothing.
How arguments are written stays with each reader.

## Verification

One PR against `stage`, 10 counted files. Synthetic programs based on the issue in `TestPythonInlineArguments*`.
Reproduce the failure first, then run the regression under the race detector, the Python package suite, vet and documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).

`TestPythonInlineArgumentsAgreeWithNamedForm` searches instead of listing. It builds 990 programs: 26 ways
to give the data, 10 texts and 3 places for the text, and 14 more texts with 5 of the ways. Those are alternatives
(`or`, `if`/`else`, `if not t`, `try`, a second assignment, a fallback of the file, an element, an `import *` with a
fallback), an escaped tag, and the other known forms. Each is compared with the program
that gives the text by position and the data by name. No program may credit an escape that the named form
does not have, lose a raw value without the gap at the call, lose a request read, or leave nothing. A text that is
not known must have the gap in both, and the template record next to it when it is not given by position. One way to give the data is exempt from the third property:
`{'q': '', **request.args}`, which the reader does not have. For a text by position, a gap of the report for
an output that is not read (`{{ q + 1 }}`, a loop) is not nothing. 561 fail on `stage`, 30 on `dbeb992fd`, none now.
`TestPythonInlineArgumentsKeepsTemplateRecord` holds the rule for the records of `stage`.

## Implementation and review change log

- Passes 1 and 2 indexed possible changes by the definition of the dictionary and looked it up through scopes.
- Pass 3 found another scope. The lookup is removed and the rule above replaces it.
- Pass 4 kept the name rule and found lost records, nested fields, `+=` on a list and an inner assignment.
  The check now covers what the dictionary is made of, and records of `stage` stay unless they are replaced as stated.
- Pass 5 found that a text from an unread call counted as known. "Keep and add" now holds for the text too,
  request reads beyond the fields are kept, and a use that cannot run before the call opens nothing.
- Pass 6 found texts that are only one of several possible ones. The mark on the value is removed, and a text is
  known only where it is written in the code, by the rule of the mapping.
- Pass 7 found an `import *` before a conditional assignment and an escape that hides a tag. Both were credited as
  known, outside of what the owner accepted. The `import *` now counts wherever it stands, and an escape may not change the page.
- Pass 8 found an escape that moves an output from text into an attribute. Each output must now stand in the same place
  in both spellings. Escaped quotes around an output are a limit since then.
