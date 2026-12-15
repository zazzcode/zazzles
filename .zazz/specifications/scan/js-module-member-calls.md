# Follow a function called through its module

## Capability and authorization

Owner direction, 2026-12-15: scan known applications, find what Code Scan misses, and fix the causes as general
patterns. The first scans showed that a JavaScript or TypeScript function called through its module object is not
followed, so every query, command or other operation inside it has no record at all. Branch
`scan-js-module-member-calls`.

A missing record is the worst kind of gap after a wrong Protected: nothing in the report points to it.

## Required reading

[Agent rules](../../../AGENTS.md#authorization-and-delivery), [scan design](../../standards/scan-design.md),
[testing](../../standards/testing.md), [code structure](../../standards/code-structure.md) and
[database injection](../../../docs/scan/analysis/database-injection.md).

## Problem

A small Express application with one concatenated SQL query in a second file, scanned offline with `e888efd1`:

| Export in `store.js` | Call in `app.js` | SQL record |
|---|---|---|
| `exports.find = find` | `const store = require('./store')`, `store.find(x)` | Yes |
| `module.exports = { find }` | `const { find } = require('./store')`, `find(x)` | Yes |
| `module.exports = { find }` | `const store = require('./store')`, `store.find(x)` | **No** |
| `module.exports = { find: find }` | the same | **No** |
| `const find = async (x) => ...`, `module.exports = { find }` | the same | **No** |
| `export { find }` | `import * as store from './store.js'`, `store.find(x)` | **No** |

`moduleSet.resolve` (`scan/internal/langjs/modules.go`) finds the property of the exported object and returns it as
it is written, a name. It does not go on to the function that the name stands for. `exportedMember`
(`commonjs.go`) does, and is used for destructured and default imports only.

## Behavior

1. **Same function, one lookup.** A call resolves to the same function whether the caller destructures the name,
   uses a default import or calls it through the module object. One lookup serves all of them. A call that resolved
   before this change (same file, destructured, default import) keeps exactly its earlier behavior and records.
2. **Forms followed.** The exported value is an object literal, or a top-level `const` that holds one, or an ES
   module's `export { name }` and `export { name as other }`. The member is an inline function, a method, or a name
   of a top-level function declaration or `const` function in that module.
3. **Re-exports.** `module.exports = require('./x')`, `export * from './x'`, `export { name } from './x'` and an
   exported object whose member is a module (`{ users: require('./users') }`, then `db.users.find(x)`) lead to the
   function in the other file. A cycle or a chain longer than the existing helper depth ends without a target.
   `module.exports = require('./x')`, and an object literal assigned to `module.exports`, are followed only when that
   assignment is the module's single reference to `module.exports`, `exports`, `module[...]` or a top-level `this`:
   any other write in that module, a member of either at any depth, an alias, or either passed to a call such as
   `Object.assign` gives no new target. A write from another module, such as `require('./store').find = ...`, is
   not seen (a known limit).
4. **No guess.** A spread or computed key written after the member, a duplicate key, an accessor, a member or export
   assigned again, or a name that is not a single function keeps today's result. A call through the module object
   has no target and stays an unresolved call; a destructured or default-import caller keeps the target it had. A
   spread or computed key written before the member is replaced by it, so the member is followed. A namespace
   import of an ES module never reaches a member of its default export through the new path.
5. **Nothing else moves.** Existing bounds, gaps and helper limits stay. No question, request format, schema or
   status rule changes. A record that exists today keeps its facts.
6. **Following adds, the value stays.** A call that only the new lookup resolves (the earlier resolution gave no
   function to enter) enters the helper, so the operations inside it are recorded. The call's value is the one a call
   that is not followed gets: a may-dependency on every argument with `unknown_transfer`, no members, plus at the top
   level the dependency sources of the followed return value that it lacks. Summaries, the call index and namespace
   callees keep the earlier resolution. An object method is entered only through the new lookup, and `this` in it is
   an unresolved value.

Out of scope: functions built by a call, class instances (`module.exports = new Store()`), bodies of inline callbacks
(zazzcode/zazzles#224), and other languages. Python and PHP resolve module functions by other rules.

## Acceptance

Fixtures are synthetic and name no sample application.

| Criterion | Evidence |
|---|---|
| Every form of behavior 2 and 3 gives the same SQL record as the destructured form, with the operation in the other file | A table test through the whole offline scan |
| The same holds for a command and a file operation, so the fix is not about SQL | The same test |
| A query with bound values behind a module call gives the same bound evidence as the direct form | The same test |
| Every form of behavior 4 resolves to nothing, and none crashes or loops | A table test |
| Handlers resolve as before; a handler named through a module object is found where the new lookup reaches it | Existing route tests, plus one case |
| No record that exists today disappears or loses a fact | The lead compares offline scans of the saved applications before and after; each difference is explained |
| Full test suite, vet, format, Markdown lint | Commands in [contributing](../../../docs/contributing.md#verification) |

The paid check is small: one judged route for each application whose records change, with the pass rule written before
the run. Answer keys are read last.

## Change log

- 2026-12-15: Created by the lead from a missed finding in the first round of application scans, reproduced with six
  synthetic applications.
- 2026-12-15: One lookup. `moduleMember` (`scan/internal/langjs/module_members.go`) replaces `exportedMember`. A
  destructured name, a named or default import, a call through the module object and a member module
  (`db.users.find`) all use it. `module.exports = store`, where `store` is a top-level object literal that is never
  reassigned, and `module.exports = require('./x')` are now recorded on the module.
- 2026-12-15: Order decides a spread or computed key. One written after the member may replace it, so the member has
  no target. One written before it is replaced by the member, so the member keeps its target. This is how the
  language evaluates an object literal, not a guess, and it keeps the destructured record of `{ ...base, find }`.
- 2026-12-15: A duplicate key gives the shared lookup no target, although the language takes the last one.
- 2026-12-15: A write that may replace the member or the export ends the lookup: `module.exports.find = …`,
  `exports.find = …` or `holder.find = …` anywhere in the defining module, `module.exports` assigned more than once,
  a reassigned function name, and `store.find = …` or `store[k] = …` in the calling module.
- 2026-12-15: A namespace import (`import * as`) reaches the members of the exported object only when
  `module.exports` holds it. Today's fallback for a namespace or require binding is kept unchanged after the lookup:
  the named export as written, then the property as written. A named import (`import { find }`) still reaches a
  member of an ES default export object, as it did before.
- 2026-12-15: Object methods (`{ async find(x) {} }`) are supported callees, so the helper flow enters them.
- 2026-12-15: A re-export chain ends after three hops, the helper depth. Two `export *` that give different functions
  for the name give none.
- 2026-12-15: Left out: `export { find as default }`, an imported name exported again
  (`import { find } from './x'; export { find }`), `export * as ns from`, `exports.find = find` where `find` is a
  `const` function, a member module more than one level deep or reached through an ES namespace, and
  `module.exports = require('./x').member`. Each keeps no target. The report's scope line, "re-exports … remain
  uncertain", is unchanged: other re-exports and dynamic imports still are.
- 2026-12-15: The prototype pollution capability row `PP-N12` now lists only the re-export forms still not
  followed.
- 2026-12-15: Behavior 4 corrected after review. A destructured, named or default-import caller keeps the target it
  had where the shared lookup refuses: the first property of an object literal assigned to the export, as before. A
  spread or computed key written before the member does not block it.
- 2026-12-15: Regression found by the lead's offline comparison: three output records (two renders, one JSON
  response) disappeared once their database helper was followed. The cause is older than the lookup. A followed
  helper whose return value ends in a call the scanner does not model, here a query's result, was taken as a precise
  value with no dependencies (`enterHelper`, `scan/internal/langjs/helper_flow.go`), so the destructured and
  same-file forms had already lost such records on `6ea4139d`. Such a return value now also carries what the
  arguments carry, with the call transfer and an `unknown_transfer` gap, as a call the scanner does not follow does.
  The returned value and its gaps are kept. Only a call in the helper's own body counts; the same gap carried in by
  an argument does not. Inline expansion and the summary witness share the rule. No driver is named and no verdict
  changes. A query result read and written in the handler itself, with no helper, still has no record; that older
  gap is left for its own change.
- 2026-12-15: Validation records of fields that now reach a followed query are not lost facts: the existing rule
  (`finishValidation`, `scan/internal/langjs/query_shape.go`) reports a field only when it reaches no query, and the
  query's record names the field's validation gap. The offline comparison found this for all 12 such records.
- 2026-12-15: Narrowed after the lead's paid check. Carrying every argument of the helper turned a proven prototype
  write into Review: a lookup such as `users.find((u) => u.name === auth.name)` returns an element of its receiver,
  and `auth` is only compared inside the callback. A helper's result now carries only what enters the unmodeled call
  itself: its direct argument values, and the dependencies of what a callback passed to it returns when the callback
  returns one expression that the language does not define as a boolean (a comparison, `instanceof`, `in`, `!`, a
  boolean literal, or `&&` and `||` of these). A callback with any other body contributes nothing. A receiver needs
  no rule: a call whose receiver carries a dependency is not an unmodeled result. `pool.query(sql, [id])` still
  carries `id`, and `template.replace(re, (_, k) => String(data[k]))` still carries `data`. The offline comparison
  of six applications against `6ea4139d` shows no lost dependency source and no status change; `nodejs-goof` is
  unchanged.
- 2026-12-15: First independent review of PR 231 (pass 1 at `25aa05c1`). B1 and B3: the rule that listed what a
  callback may contribute and evaluated it in a copy of the flow is removed; that copy shared state with the rest of
  the scan and could record a stored write for another route. Behavior 6 now states the rule: unknown by default,
  with the broad fallback, and only the two proven forms narrower. A promise, a `then` continuation, a client wrapper
  and a block-bodied callback keep the response record that a call the scanner does not follow had. The prototype
  write behind a lookup by comparison keeps its `6ea4139d` facts.
- 2026-12-15: B2: a re-export or an exported object literal is followed only when its assignment is the module's single
  reference to `module.exports` or `exports` (behavior 3). Destructured, named and default-import callers that had a
  target keep it through the earlier first-property rule. Own named exports therefore never compete with a followed
  re-export.
- 2026-12-15: O1: `this` in an entered object method is an `unknown_value` gap, not an empty value.
- 2026-12-15: O2, known limit, older than this change: `exports.find = b` written after `module.exports = { ... }` is
  still preferred, although at run time it changes an object that is no longer exported.
- 2026-12-15: O4: the Juice Shop file upload record now sits on the entry of the route's last handler, which is what
  `uploadEntry` asks for when that handler resolves. It now resolves because the handler is exported through an
  `export { ... }` clause, which the lookup follows; before, it fell back to the first entry with a request context.
- 2026-12-15: Earlier entries about narrowing by the callback's returned expression are superseded by behavior 6.
- 2026-12-15: Lead check after review 1: four helper results lost their page record because the unmodeled
  construction was found by syntax at the return statement only (a promise held in a variable, assigned later,
  under a ternary, or inside an object). An unmodeled construction that runs a callback now gives an
  `unknown_call_result` gap inside a helper's flow, the result is searched for such gaps at any depth of members, and
  what the fallback carries is added to every member. Outside followed helpers no record changes.
- 2026-12-15: Review pass 2 of PR 231 at `8f6dc009`. N1: the exception "a call without a function argument carries
  its direct arguments" is removed; a function passed by name or inside an object literal was not seen as a function
  argument, and the page record was lost. Only the inline comparison callback stays narrower (behavior 6). O5: a call
  on a local that receives an unmodeled value leaves it with the local. O6: `module[...]` and a top-level `this`
  count as export references; a write from another module is a known limit (behavior 3).
- 2026-12-15: What the fallback carries is the arguments' dependencies and gaps, not their member structure. Carrying
  whole argument values copied their members into every member of the result and made one saved application take two
  minutes instead of one second. A value a local receives adds only sources and unmodeled results the local does not
  already hold, so a local that already depends on a source gets no second path to it.
- 2026-12-15: Review pass 3 of PR 231 at `d59c59ce` found exponential time in the walks over nested members, a
  local that lost the uncertainty gap, and locals filled by `Object.assign`, a merge or an alias that still lost the
  output record. Three passes each found one more form because the change tried to prove what a helper's result
  holds. Decision (lead): following a call that was not followed before adds what is found inside the helper and
  changes nothing about the call's value (behavior 6); calls followed before keep their behavior exactly. Removed:
  `helper_unmodeled.go`, the construction gap, the locals rule, the member walks and the comparison exception. A
  property test scans the same applications with the lookup switched off and on: every record stays, with the same
  or more dependency sources and no status closer to Protected; only validation records fold.
- 2026-12-15: Known limit and follow-up: a destructured or same-file helper that returns the result of an unmodeled
  query (or a promise, `then`, wrapper or local built from one) gives that result no dependencies, so the page output
  that writes it has no record. This is older than this change and was the case on `6ea4139d`. The forms of
  `TestHelperUnmodeledResultShapes` (nine sources by fifteen result shapes) are its acceptance cases, to run
  destructured and in the same file.
- 2026-12-15: Known limits: a helper whose body is very expensive to analyze costs as much through the module object as
  it already did destructured; a response written in a callback the helper calls back (`greet(x, (e, r) =>
  res.send(...))`) has no record, as before.
- 2026-12-15: Review pass 4 of PR 231 at `c5e18ba3`, H1: the holder object of `const store = { ... };
  module.exports = store` was written into the exports table, which `resolveBase`, `exportedMember` and
  `sql_text_pieces` also read, so the call counted as followed before and took the precise result. Everything new
  about exports now lives in fields only the new lookup reads (`exportHolder`, `requireExport`); `resolveBase` and
  `exportedMember` are the stage code, unchanged, and every older reader sees the stage table. The switch is now a
  field on the module set (`lookupOff`) that also drops that content, and `TestModuleLookupOffEqualsStage` checks
  that with it off all 142 cases give exactly the records of the stage build (`testdata/module_lookup_stage.json`,
  written by `bin/scan-before-stage` over the cases `TestWriteLookupCases` writes).
