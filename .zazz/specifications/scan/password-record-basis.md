# A password record is never cleared against its own evidence

## Capability and authorization

Owner direction, 2026-12-15: the first of the small scanner fixes. It is fix S2 of the detection parity plan
([standalone fixes](detection-parity/standalone-fixes.md#s2-password-record-protected-against-its-own-facts)) and follows its
[shared contract](detection-parity/contract.md). Branch `scan-password-record-basis`, one draft pull request to `stage`.

## Problem

```yaml
password_hashers:
    App\Entity\Member:
        id: 'App\Security\Md5Hasher'   # the model answered "not a password": Protected
```

`passwordHashPolicy` (`scan/internal/judge/account.go`) made a record Protected when the model answered `not_password`, with any
probability. The record itself rests on something else, its `password_hash.basis`:

| Basis | What the code shows | Evidence of a password |
| --- | --- | --- |
| `configuration` | The password hasher setting names the digest or a class that uses it | Strong |
| `hasher_class` | A password hasher class returns the digest | Strong |
| `credential_field`, PHP | The digest is stored in a field that the project uses as a credential | Strong |
| `credential_field`, JavaScript | A model's setter stores the digest, in any field | Weak |
| `sql_credential_column` | A statement compares a column with the digest, or with a column that holds it | Weak |

For the strong ones the answer contradicts the code. For the weak ones it can be right, for example for a link that is looked up by
its digest. The answer alone cannot tell the two apart, and a weak hash that is shown as safe is worse than one more record in Review.

## Behavior

1. `not_password` gives the gap `account_answers_inconsistent` for every basis, and the record stays in Review. The text asks the
   reader to check whether the value is a password. No answer makes a password hash Protected.
2. Both readers of saved reports (`scan/internal/analysis/saved_protection.go`, `agent/internal/codescan/wire_protection.go`) have no
   support for a Protected password hash. They refuse an older report that shows one, as they refuse any Protected result without
   support, and the message says to scan the project again. This is an exception to the rule that older reports stay readable:
   reading it on would pass on a weak hash as safe.
3. Confirmed results, questions, choices, requests, the protocol and saved fields do not change.

## Not changed

Which digests are recorded. A lookup key in SQL still gives a record, with a recommendation for passwords.
[Credential storage](detection-parity/package-3-check-families/20-credential-storage.md) tightens the two weak forms.

## Tests and acceptance

1. The policy with stubbed answers for each basis; both readers, with another kind of the same record as the positive control.
2. A replay of all 63 saved judged scans without a request: no record moves toward Protected. One changes, from Protected to Review:
   basis `configuration`, a setting that names a hasher class with `md5`.
3. The checks of the [contributor guide](../../../docs/contributing.md#verification).

No paid check: no request changes.
