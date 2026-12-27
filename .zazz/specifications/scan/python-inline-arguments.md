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

Three details follow from "keep and add":

- A list in the dictionary that is used again after the dictionary is built leaves it open, because the
  reader adds a later `append` to the list only.
- An entry of which nothing is known (no source, no constant) gives the gap where the template writes it.
- A mapping that is not read and is the first argument stays the possible template text as a whole.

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

Each is a gap and is pinned in `TestPythonInlineArgumentsOnlyDictionary` or `TestPythonInlineArgumentsEntries`.

- The name is another variable in a class body, a function inside, a parameter or a comprehension of the
  same function. The mapping is reported as open although it did not change (review 3 found the class body).
- The function only reads an entry, `ctx['q']`. What it reads can be changed through that.
- The dictionary is a parameter, belongs to the function around or to the module, or is built by a call, a
  merge or several assignments.
- The module calls `exec`, `eval`, `globals`, `locals`, `vars` or `setattr`. A change through a frame object is not seen.
- An object in the dictionary that changes later in a way that the reader does not model is missed, as it is for `q=value`.

## Cross-reader comparison

**Placeholder:** the lead fills in the comparison with the JavaScript/TypeScript, PHP and Java readers from the separate probe (766-X).

## Verification

One PR against `stage`, 6 counted files. Synthetic programs based on the issue in `TestPythonInlineArguments*`.
Reproduce the failure first, then run the regression under the race detector, the Python package suite, vet and documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).
A source given as `source=` or as a key of a fully read mapping is the only template text. `stage` also took the
unpacked data for a template there, and that `template_injection_candidate` is replaced by the record of the output that writes the data.

## Implementation and review change log

- Passes 1 and 2 indexed possible changes by the definition of the dictionary and looked it up through scopes.
- Pass 3 found another scope. The lookup is removed and the rule above replaces it.
