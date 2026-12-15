# 19 — Which fields the request may write

Branch `scan-field-writes`, base `scan-record-access`. Wave 5. Patterns 19 and 20.
Parent: [plan](README.md) · [shared contract](contract.md)

Shorter: it needs the written fields of [15](15-record-operations.md) and part B of [17](17-experiment-access-and-fields.md).

## 1. Capability

Code Scan shows when the request chooses the names of the fields that are written, or supplies a field that the caller should not decide, in any store and in three languages.

## 2. Behavior

1. **Names chosen by the request** (mass assignment, existing kind and questions). Neutral rule: a set of names whose origin is the request arrives as field names at a write. Forms: the whole body or a spread of it into a record; `Model(**data)`, `setattr` in a loop, `obj[k] = v`, `$obj->$k`, `Object.assign`; names joined into an `UPDATE … SET` or `INSERT`
   column list; a spread into an element of a list in memory. The write is an operation of 15 or an assignment to an object that a later operation stores.
2. **Limits that Go lists**: a literal list that the names are tested against, removal of literal names, a later field with a fixed value, a schema that keeps only known names (as source, not judged by name). `key_allow_list` and `key_existence_check` stay; a removal list is `key_deny_list`, a new kind that never protects alone.
3. **Fields of the target**: from the model definition of 15, from the column list of the project's own statements, or from the fields that the code reads of the same container. Their role: credential and login identifier from [20](20-credential-storage.md); privilege when a check in the project reads this field to decide access; else the name hint of today.
4. **A named field** (existing kind `authorization_candidate`, facet `function_level`): a create or change whose written field takes a request value, when the field has a proven privilege role, or when part B of 17 passed and answered `decides_privilege`.
5. **Policy.** The mass assignment policy of today. Without known fields the record stays in Review, as today.
6. The ORM method lists in `langjs/mass_assignment.go` are removed when 15 gives the same records. Symfony forms, the serializer and payload mapping stay.

## 3. Cost

Mass assignment: one request for each operation with chosen names, expected 0 to 4 for a typical application. Named fields: no request when the role is proven and for writes without a name hint; otherwise one for each write, expected 2 to 8. Counts in the pull request.

## 4. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Each form of 2.1 in the languages that have it, with a free twin, an allow list, a deny list, and a fixed field after the spread |
| AC-2 | SQL column lists from request names give both claims: SQL text and mass assignment |
| AC-3 | `role` and `level` from the request into an insert, an update and a list in memory, and the same fields set by the code |
| AC-4 | An invented ORM: the record exists, Review |
| AC-5 | No lost record; the register's number goes down |

## 5. Measurement

The check set of part B through the scanner, and all new mass assignment records: at most 120 requests, standard pass rule.

## 6. What stays specific, and why

Three Symfony mappings whose rules live in metadata that is not read. finale-rest. An unknown mapper gives Review through 2.1 when the whole body goes in.

## 7. Change log

- 2026-12-15 · Drafted. About 30 counted files.
