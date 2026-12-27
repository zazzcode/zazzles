# Python inline template arguments

[Issue 766](https://github.com/zazzcode/zazzles/issues/766) covers one repair in `scan/internal/langpy`.
The defect without syntax: **a template text and its data disappear when the call gives them by name or
unpacked from a mapping instead of by position.** The render call is read once, and the template compiler
and the HTML output use the same text and the same values.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## Acceptance

1. Read positional and named source consistently for both HTML and template-source records. A data argument alone cannot supply the source.
2. Resolve a literal or assigned dictionary passed with `**`, including beside a named source. Preserve the output's filter and ordinary autoescape.
3. Keep a gap at the render call on its own route when the mapping is not fully read. Preserve the values that were read.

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
dictionary and occurs again before the call ends leaves the mapping open, whatever its type: the
dictionary holds the object, and any use can change it. Occurrences in a function inside always count.
So do those in the same statement of the function as the call, because a loop can run them first.
Imports, functions and builtins are no variables here.

What follows from "keep and add":

- An output of a name that no read mapping holds takes the value of the open mapping itself.
- "Open" is applied where the output is recorded, so it holds for a field at any depth.
- An entry of which nothing is known (no source, no constant) gives the gap where the template writes it.
- `source` is taken from any read mapping. A mapping whose text is not known, or that is not read, stays the possible template text as a whole.
- Request data next to a text that is not known gives the gap `template_parse_unresolved` on the route, also in the plain form.

**When a record of `stage` is replaced.** `stage` takes the first argument for the template text, also when
it is `**data` and the text is given as `source=` or as a key. Its `template_injection_candidate` and raw
XSS record are replaced only when the text is a known constant **and** the outputs of that text are
recorded with every source of the first argument. Those records name the same request data at the same
call. They say how the template writes it: raw with `|safe`, escaped as for `q=q`, or `unknown` with the
gap when the mapping is open. A text that is known and given by name cannot come from the data. In every
other case (unknown text, an expression, a loop, a value that is not written) the record of `stage` stays.
A kept XSS record never says `encoded`: that nothing escapes a template text is all that is known there.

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

- The name is another variable in a class body, a function inside, a parameter or a comprehension of the
  same function. The mapping is reported as open although it did not change (review 3 found the class body).
- The function only reads an entry, `ctx['q']`. What it reads can be changed through that.
- The name is only the name of an argument, `log(ctx=1)`, or the mapping is grouped, `**(ctx)`.
- A variable in the dictionary is only read between the dictionary and the end of the call, as in `log(q)`.
  In 16,928 Python files of a local package installation, 47 dictionaries pass the name rule. Any later
  occurrence of any name would open 22 of them, and this rule about 5 (11 %), measured with a script
  that approximates it. The rule does not ask whether the value is a text: none of the 5 was one that a
  literal or a conversion shows, and the scanner does not tell a list of request values from one value.
- The dictionary is a parameter, belongs to the function around or to the module, or is built by a call, a
  merge or several assignments. The assignment has to be in the function of the call itself.
- The module calls `exec`, `eval`, `globals`, `locals`, `vars` or `setattr`. A change through a frame object is not seen.
- An object in the dictionary that changes through another name is missed, as it is for `q=value`.
- A request value that a known text does not write keeps the template record of `stage` when the mapping is
  the first argument. That is a false record that `stage` has too.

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

One PR against `stage`, 9 counted files. Synthetic programs based on the issue in `TestPythonInlineArguments*`.
Reproduce the failure first, then run the regression under the race detector, the Python package suite, vet and documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).

`TestPythonInlineArgumentsAgreeWithNamedForm` searches instead of listing. It builds 567 programs: 21 ways
to give the data, 9 texts (7 known, 2 not known) and 3 places for the text. Each is compared with the program
that gives the text by position and the data by name. No program may credit an escape that the named form
does not have, lose a raw value or a source without the gap at the call, or leave nothing. 213 fail on
`stage`, 80 on `0ae5486fc`, none now. `TestPythonInlineArgumentsKeepsTemplateRecord` holds the rule for the records of `stage`.

## Implementation and review change log

- Passes 1 and 2 indexed possible changes by the definition of the dictionary and looked it up through scopes.
- Pass 3 found another scope. The lookup is removed and the rule above replaces it.
- Pass 4 kept the name rule and found lost records, nested fields, `+=` on a list and an inner assignment.
  The check now covers what the dictionary is made of, and records of `stage` stay unless they are replaced as stated.
