# Keep secrets and personal data out of logs and responses

Strategy `keep-secrets-out-of-output` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

Credentials, personal data, sensitive stored fields or internal server state reach a log or a response. Whoever reads
the log or the response learns passwords, tokens, hashes or personal details, or server details that help an attack.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.
In this table a confirmed data exposure counts as confirmed. Show with a harmless marker, before and after, that the
output no longer holds it, for each caller, and that the event or response still serves its purpose.

**Harmless input.** A unique marker such as `zq-secret-7f3` as the submitted password or token, or seeded into the
stored field the item names. Capture every log argument and the serialized response, and search them for the marker.
For internal state, trigger the error path and look for stack frames, file paths and environment values.

**Protections that count**, on every path before the log call or the response: a fixed message; an explicit list of
fields to log or return; the whole value replaced by a constant marker; a generic error body with the detail kept in
server logs. Deleting one field, a mask that keeps part of the value, a helper whose body you have not read, or a check
of an environment setting the deployment does not set do not count.

## Repair

- Logs: follow the indexed standard for "Reviewing or remediating logs that can include submitted data" (starter
  `sensitive-data-logging.md`). Log a fixed message or approved fields, never the request, its body or its headers.
- Responses: build each response from an explicit list of the fields this caller needs, also for nested related
  records. Never serialize a whole stored record.
- Errors: return a fixed message and status. Keep the detail in the server log, without secrets.
- Diagnostics and debug output: remove them from reachable routes. A deployed debug setting is a separate claim: see
  [secure-the-setting](secure-the-setting.md).
- Keep the event useful: an outcome, a count or an opaque reference the project already uses.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- Deleting `password` from the record: a seeded marker in `passwordHash`, `resetToken` or `apiKey` still appears.
- Trimming the main record while a nested record, such as the author or owner, still carries its secret field.
- Masking all but the last characters: the marker's suffix `7f3` still appears.
- Redacting the success path only: a failed login with the marker still logs the whole body.
- Hiding stack traces behind an environment setting: with the deployment's default setting the trace still appears.
- Removing a field the client reads: the profile page loses the name. That is a regression.

## Find the intended limit

- Response shapes: another route that returns the same record with fewer fields, a serializer or view model, API
  documentation, and the fields the project's own pages and clients actually read.
- Logs: events in sibling handlers, the project's logging standard, and what operators need for this event.
- The reach question: whether a plain identifier in this request returns another user's record at all. If so, see
  [limit-records-to-the-caller](limit-records-to-the-caller.md) too.
- When the sources disagree or show nothing, the disposition is `needs_owner`. Ask: "Which fields of this record may
  this caller see?" or "Which fields may this event record?"

## Prove it

- Attack inputs: the marker through the success path, the rejection path and the error path, on every transport the
  route logs. Assert that no log argument, serialized output or response body holds it, in whole or in part.
- Ordinary inputs: the client and any downstream call still receive every field their contract needs, and the event is
  still emitted once per attempt.
- Unaffected control: a sibling route that returns or logs the same record behaves as before.
- Check each caller on its own. Restore the old output once and see the attack test fail.
- Report the source correction apart from any review of logs already written, their retention and credential rotation.
  Never state that those happened.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A repair that the protection catalog does not list can still be correct. A rescan may then still report the item, and
the behavior tests decide.

**JavaScript and TypeScript.** Usual API: `console`, winston, `res.json`. Safe form below. Trap: Express's built-in
error handler sends `err.stack` to the client unless `NODE_ENV` is `production`.

```js
function publicUser(user) {
  return { id: user.id, name: user.name };
}
function logLogin(logger, userId, ok) {
  logger.info('[auth] login attempt', { userId, ok });
}
module.exports = { publicUser, logLogin };
```

**Python.** Usual API: `logging`, a framework's JSON response. Safe form below. Trap: `vars(user)` and `user.__dict__`
return every attribute, the password hash included.

```python
import logging
log = logging.getLogger(__name__)
def public_user(user):
    return {"id": user.id, "name": user.name}
def log_login(user_id, ok):
    log.info("[auth] login attempt user_id=%s ok=%s", user_id, ok)
```

**PHP.** Usual API: `error_log`, `echo json_encode(...)`. Safe form below. Trap: `json_encode` of a fetched row sends
every column, and of an object every public property.

```php
<?php
function public_user(array $row): array {
    return ['id' => $row['id'], 'name' => $row['name']];
}
function log_login(int $userId, bool $ok): void {
    error_log(sprintf('[auth] login attempt user_id=%d ok=%d', $userId, $ok ? 1 : 0));
}
```
