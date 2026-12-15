# Limit records and functions to the caller

Strategy `limit-records-to-the-caller` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

An ordinary request can act on a record or use a function meant for someone else. The caller reads, changes or
deletes another account's data, or performs an action reserved for another role, with a well-formed request.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

The scanner cannot reliably tell when an ownership check is missing. A missing finding on a sibling operation says
nothing. Check every operation on the same data yourself.

Harmless inputs, with two test accounts A and B: signed in as A, send B's record identifier to read, update, delete
and export it; send it with no sign-in; and as an ordinary account, call a function only administrators use. B's data
in the answer, or a change to B's record, shows the effect.

Protections that count: on every path, before any effect or response, the record is selected with the caller's identity
in the same query, also when a project-wide scope, policy or database row rule adds that condition on this path, or it
is loaded and compared with the caller's identity and the request stops otherwise; a record the project shows as open to
every caller, such as a published flag in the same query; and, for a function, a role check that runs first. The
identity comes from the server-side session or a verified token. These do not count: sign-in alone, a hidden link or
button, an identifier that is hard to guess, a check of an owner value the request itself sends, a check after the
write, and a check on the list route only.

## Repair

- Select the record with the owner, tenant or membership condition in the same query as its identifier. When the
  record must be loaded first, compare its owner with the caller and stop before any effect or response.
- Take the caller's identity and role from the server-side session or verified token, never from the body, query,
  path or a header the client sets.
- Apply the same condition to every operation on the resource: read, list, update, delete, export, files and counts.
- Refuse a record the caller may not reach as sibling routes refuse it. Where they show nothing, answer as for a
  missing record, so the answer does not confirm that it exists.
- When a fixed condition and request-built parts meet in one filter, apply the fixed condition last, as
  [build-structure-in-code](build-structure-in-code.md) says.
- When the response also returns credentials or sensitive stored fields, repair that as well with
  [keep-secrets-out-of-output](keep-secrets-out-of-output.md).
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- The read checked, the update and delete not: B's identifier sent to the update still changes B's record.
- The check compares the record's owner with an owner value in the body: A sends B's identifier and B's owner value.
- The check runs after the write: the change to B's record stays even though the answer is an error.
- The list filtered by owner, the detail route by identifier only: B's identifier on the detail route still works.
- The injection or type of the identifier repaired: an ordinary identifier of B's record still returns it.
- The owner condition joined by "or" with a request-built condition: an always-true request condition widens it.
- The role checked on the page but not on the server operation: the direct request still works.
- The owner condition built from an identity that can be missing: some layers then drop it and match every record.

## Find the intended limit

- Who may reach the record: compare routes on the same table or collection that fix the owner, tenant or membership;
  the list route's filter; and the fields a sibling response leaves out.
- A record is open to every caller only when the code or data shows it, such as a "published" flag in the query or a
  page that lists it publicly. A written rule counts only as the reach question below says; a guess from the route's
  name is not evidence. Without evidence it is `needs_owner`.
- Who may use the function: administrative routes, role checks on sibling operations, and seeds that create roles.
- Answer the [reach question](../sources.md#check-what-a-plain-value-reaches) for each caller and each operation. One
  consistent limit: apply it with its own failing test, and name the route it came from. Sources that disagree, or a
  sharing model the project does not show: keep what it shows, set `needs_owner`, ask with the plausible answers
  (owner only, owner's team, every signed-in account) and keep an expected-fail test of what is still reachable.

## Prove it

- Attack inputs: as A, B's identifier on every operation; no sign-in; an ordinary account on an administrative
  function; B's owner value in the body. Each reaches B or the function on the original code. After the repair each
  is refused as sibling routes refuse, and B's record is unchanged.
- Ordinary inputs: A on A's own records for every operation, and the sharing the project shows, such as public items.
- Unaffected control: an administrator, where the project allows it, still reaches the record; B reaches B's own.
- Read the stored record after each write attempt. Prove each caller and each operation on its own.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A rescan may still report a correct repair; behavior tests decide. Owner conditions by layer:
[JavaScript and TypeScript](data-layers-javascript.md), [Python](data-layers-python.md), [PHP](data-layers-php.md).

**JavaScript and TypeScript.** Put the owner in the finder's `where`. Trap: `findByPk(req.params.id)` alone selects
any record. Safe:

```js
async function handler(req, res) {
  const doc = await Doc.findOne({ where: { id: req.params.id, ownerId: req.user.id } });
  if (!doc) return res.status(404).end();
}
```

**Python.** Add the owner to the same `filter` call. Trap: `get(pk=pk)` alone selects any record. Code Scan's record
access analysis does not cover Python, so a rescan neither finds nor confirms the repair; behavior tests decide. Safe:

```python
doc = Doc.objects.filter(pk=pk, owner=request.user).first()
if doc is None:
    raise Http404()
```

**PHP.** Bind the session's account identifier beside the record identifier. Trap: an owner identifier read from
`$_POST` is chosen by the caller. Safe:

```php
<?php
$stmt = $pdo->prepare('SELECT * FROM docs WHERE id = ? AND owner_id = ?');
$stmt->execute([$id, $_SESSION['user_id']]);
```
