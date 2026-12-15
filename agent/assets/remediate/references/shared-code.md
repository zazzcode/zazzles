# Shared code

[Code Scan handoff](sources.md) · [All strategies](strategies/index.md)

Use this guide when the weak place of an item has more than one caller: a function, query, template, wrapper or
middleware that several entries reach. The strategy card says how the pattern is repaired. This guide says where to
apply it and how to prove every caller. Sharing is a fact; whether one repair is enough is a judgment, and it is yours.

## What the scan already tells you

- The "Shared code" section of `findings.html`, directly after the whole-report totals, and the `shared_code` list of
  `findings.json` name the places that two or more entries reach: an operation, a function the input passes through,
  and a wrapper the framework analysis recorded. Each place lists its entries, with a finding or without one.
- In the packet, `group` and `same_operation` name callers that share a representative or an operation, and `linked`
  names other claims on the same operation. They share code, not a repair.
- Only entries with a recorded use are listed. Middleware is not listed in reports of rule version 1. That no
  middleware is listed proves nothing about an entry. None of these lists is complete: search the code.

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
