# A password record is never cleared against its own evidence

## Capability and authorization

Owner direction, 2026-12-15: the first of the small scanner fixes. It is fix S2 of the detection parity plan
([standalone fixes](detection-parity/standalone-fixes.md#s2-password-record-protected-against-its-own-facts)) and follows its
[shared contract](detection-parity/contract.md). Branch `scan-password-record-basis`, one draft pull request to `stage`.

## Problem

```yaml
password_hashers:
    App\Entity\Member: md5        # the model answered "not a password": Protected
```

`passwordHashPolicy` (`scan/internal/judge/account.go`) made a record Protected when the model answered `not_password`, with any
probability. But a record exists only with evidence that the input is a password. `password_hash.basis` names it:

| Basis | Evidence |
| --- | --- |
| `credential_field` | The digest is stored in a field that the project uses as a credential |
| `sql_credential_column` | The digest reaches a column that a statement compares |
| `hasher_class` | The digest is the result of a password hasher class |
| `configuration` | The project's password hasher setting names the digest |

None of them comes from a variable name. So the answer contradicts the record, and a weak hash could be cleared.

## Behavior

1. `not_password` gives the gap `account_answers_inconsistent` for every basis, and the record stays in Review. No answer makes a
   password hash Protected.
2. Both readers of saved reports (`scan/internal/analysis/saved_protection.go`, `agent/internal/codescan/wire_protection.go`) have no
   support for a Protected password hash. They refuse an older report that shows one, as they refuse any Protected result without
   support. The way out is a new scan. Reading it on would pass on a weak hash as safe.
3. Confirmed results, questions, choices, requests, the protocol and saved fields do not change.

## Tests and acceptance

1. The policy with stubbed answers for each basis; both readers, with another kind of the same record as the positive control.
2. A replay of all saved judged scans without a request: no record moves toward Protected, and each changed status is listed.
3. The checks of the [contributor guide](../../../docs/contributing.md#verification).

No paid check: no request changes.
