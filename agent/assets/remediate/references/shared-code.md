# Shared code

[Code Scan handoff](sources.md) · [All strategies](strategies/index.md)

Use this guide when the weak place of an item has more than one caller: a function, query, template, wrapper or
middleware that several entries reach. The strategy card says how the pattern is repaired. This guide says where to
apply it and how to prove every caller. Sharing is a fact; whether one repair is enough is a judgment, and it is yours.

## What a v2 packet tells you

Ask for `zazzles.agent.scan-packet/v2` ([how to select](sources.md#plan-and-select)).

- **`home`** is the one place an item belongs to. `shared` names a card: a function, or one operation, that several
  entries reach. Plan its repair once, then check every caller. `settings` names a group of settings; `route` is the
  entry's own problem; `unknown` means the report records no cards.
- **`cards`** has the function, its places, how many entries stand behind it with which outcomes, and its `problems`,
  each with the work IDs this response holds. `functions[].other_members` is other work in the same function.
- **`members`** has one row for every record named in the response. Only `selected: true` is your work. Request the
  packet of any other caller and read it before you change the place.
- **`context_complete: false`** means a list was cut. Get [the rest of that list](sources.md#read-packet-v2) before you
  say that you know every caller: `card_ids` brings a card's callers only. `entries_total` and `outcomes` always cover
  the whole report. `impact_entries` counts the affected entries, not the caller list: start with those.
- **`places[].entries`** can hold an entry without a member, and `siblings_without` names every entry in the same folders
  without a listed wrapper. They may bypass it: read and prove them like any other caller. Both can be IDs without a row
  in `entries`: find the route by `id` in `findings.json`, as for v1 below.
- **`protections`** lists lines that run for an entry. A line that runs is not shown to protect. Read the record's own
  `protection_answer`, which holds for its own claim only.
- `shared_code_notes` limits these lists as described below. None of them is complete: search the code.

## What the packet tells you

This is packet v1.

- Each packet's `shared_places` names the places in the code that its use is listed at: an operation, a function the
  input passes through (`value_step`) or a wrapper the framework analysis recorded. `[]` means none is listed, unless
  `shared_code_notes` says that some places or entries are not shown.
- The response's `shared_places` holds each of those places once: its location, title, counts and every entry that
  reaches it, with each listed use's `work_id`, `finding_id` and status. `selected: false` marks a caller outside your
  selection. Request its packet and read it before you change the place.
- A wrapper entry with `uses: []` and an entry in `siblings_without` have no item at the place. A request by
  `entry_ids` returns their other items, if any, or only `entries_without_items`, without a route or file. Find them by
  `id` in the `entries` records of `findings.json` (`name`, `http.method`, `http.path`, `location.span.file`) or in the
  "Shared code" section of `findings.html`; the entries with a different listed wrapper are listed only there. They may
  bypass the wrapper: read and prove them like any other caller.
- For a function the input passes through, `input_source_here` says where the scanner recorded the input: `inside` the
  place, `outside` it, or `mixed`. It is not where the code reads it, and it decides nothing.
- `shared_code_notes` states the limits of the list: which entries are listed, whether middleware is listed, whether
  the run covered only selected entries or analyzer families, and whether places of a role this build does not know
  are left out. Read them before you rely on a count or an empty list. That no middleware is listed proves nothing
  about an entry. An entry that is not listed, or that has no finding, is not shown to be safe.
- `shared_code_recorded: false` means the build that wrote the report records no list, and `shared_places` is null.
  Then use `group`, `same_operation` and `linked` and the "Shared code" section of `findings.html`, if it has one.
- None of these lists is complete: search the code.

## Find every caller first

Before deciding, list every caller of the shared place in the code: the function name and its imports, dynamic calls
(a name built at runtime, a table of handlers), decorators, file includes and requires, the template name, and the
registration and configuration of a wrapper or middleware. Include callers without a finding, background jobs, scripts
and tests. Record the list with the searches that found it. A caller found only in the code is proved like any other.

## One repair at the shared place is enough when

every caller needs the same contract there: the same kind of value, the same allowed set, the same limit on records and
the same output context. Compare, per caller, what it passes, what it expects back and what it may reach.

An item can sit at several places. A repair at one place covers only the values that pass through it. Check every
place of the item and every value that reaches its operation.

## Callers need different repairs when

- the shared function is right for some callers and wrong for others;
- the limit depends on the caller: owner, tenant, role or public data;
- the function receives a structure the caller already built, such as a filter, a statement or a markup fragment.
  Then repair where the structure is built, or give the shared function a safe contract (fixed names, typed values, a
  parameter for the limit) that each caller fills, and move the callers one by one.

## Two parts

A repair at the shared place can close the injection while each caller still owes its own limit on records. Answer
the [reach question](sources.md#check-what-a-plain-value-reaches) for every caller. Record both parts per item. An item
is `repaired` only when both are done.

## Particular places

- **Wrapper and middleware.** Check which entries register it, its order against the handler and other middleware, and
  the entries that do not record it: they may bypass it or use another. The report lists the entries in the same
  folders with no listed wrapper and, apart from them, those with a different listed wrapper, also a weaker one; read
  both. An entry whose wrapper no other entry records counts as one with no listed wrapper. A new global control or a
  changed global order changes a trust boundary: it needs `zazzles-spec-builder` and the owner, as `SKILL.md` says.
- **Output functions and templates.** Encode where the output context is known, once. A page frame that prints markup
  the callers build cannot encode that markup; the code that inserts the untrusted value encodes it.
- **A safe function beside the old one.** When changing the shared function would break callers, add a safe one, move
  the callers step by step with their tests, and remove the old one when no caller remains. Each step is a draft.

## Order and delivery

1. The shared repair comes first, in its own draft, with a test per caller, reviewed and fixed on its final head before
   anything is stacked on it. Callers that need their own repairs wait for it.
2. The lead assigns the shared file to one engineer. Others do not edit it until that draft is reviewed. Items in
   unrelated files continue.
3. After the shared draft, rescan the affected entries before caller work. A finding that disappears is not closed; it
   is proved like the others below.
4. To roll back, revert the shared draft with a new commit. Caller drafts stacked on it are held and carried forward by
   merging.

## Proof

Every caller has its own check: callers with a finding, callers without one, and callers safe today. Use the attack
input where a caller has one, and ordinary input for all. Items close one by one through independent verification,
never as a group, also when one commit repaired them.

## Language notes

The searches for callers differ by language. Search for the definition's name and for every way it is loaded.

- **JavaScript and TypeScript.** `import` and `require` of the module, re-exports, and handlers registered by
  reference, such as `router.get(path, handler)`.
- **Python.** `import` and `from … import`, decorators that wrap the function, and names looked up with `getattr`.
- **PHP.** `include` and `require` of the file, `use` statements, and callables passed as strings or arrays.
