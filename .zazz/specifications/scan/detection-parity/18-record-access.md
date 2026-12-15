# 18 — Permission for a record that the request chooses

Branch `scan-record-access`, base `scan-record-operations`. Wave 4, after [15](15-record-operations.md), [16](16-entry-access.md) and the result of [17](17-experiment-access-and-fields.md). Pattern 17.
Parent: [plan](README.md) · [shared contract](contract.md)

Shorter: section 8 of 17 decides which row of its table is built. The parts that do not depend on it are fixed here.

## 1. Capability

When a request value chooses the record that is read and sent, changed or deleted, Code Scan shows a claim about permission, beside the claim about injection. The rule is the same for SQL with any driver, document databases, ORMs and lists in memory, in JavaScript, Python and PHP.

## 2. Behavior

1. **When a record is made.** An operation of 15 with action `change` or `delete`, or `read` whose result is sent, and at least one selector with origin `request`. Not for `create`. Not when the only request selector is compared with a credential column together with an account name: that is a login. A search without a
   selector on an identity, such as `name LIKE ?` on a list, is a record only if a selected or sent column is a credential.
2. **What Go can settle without a request.** No request selector: no record. An entry that can accept no request: no record. The same operation from several entries with equal checks: one request, shared by digest.
3. **Kind and facts.** `authorization_candidate` with facet `object_level`, and `data_exposure` for a read. New optional facts: `selected_by`, `other_conditions`, `checks`, each with evidence. Guards of today are filled from them: `ownership_check` in the form `query_scope` for a condition with origin `caller` in the same
   `AND` list, or `result_comparison` for a comparison of the result with the caller.
4. **Contract.** `record-access-v1`, neutral, with one semantics text that names no library. Records of `php-authorization-operation-v1` and `node-authorization-operation-v1` keep contract and request.
5. **Policy.** The table of 17, section 8. In every case: a limit that Go did not read bars Protected; answers that contradict the listed facts are Review.
6. **Two claims on one call** are linked as `linkIndependentClaims` does today, so that a repair sees both.
7. **Moving the old code.** The Sequelize, Mongoose, collection and plain PHP recognizers (`langjs/authorization.go`, `authorization_reads.go`, `langphp/authorization_plain.go`, the Doctrine part of `langphp/authorization.go`) are compared record by record with the general operations. Where the general way finds the same operation with the same
   guards, the old recognizer is removed and its records keep their old contract only if the measurement says so. Participation (`authorization_participation.go`) and generated endpoints stay.

## 3. Cost

One request at most for each distinct operation with a request selector. From the saved reports: distinct SQL and document calls that take a request value are 0 to 29 in eleven of the twelve saved applications and 75 in the twelfth.
Expected for a typical application: 5 to 20 more requests, together with ORM calls and lists in memory (an estimate). The
median request is under 4,000 characters, a quarter of a general one. The pull request gives the counts. No new walk: the facts exist.

## 4. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | The note application of 15, with no check, a condition on the caller in the statement, a comparison after the read, a role check before the handler, a check that logs only, and a condition that the request can replace, in three languages and each store kind |
| AC-2 | An invented ORM and an invented driver give the record, at least Review |
| AC-3 | Logins, public searches and creates give no record |
| AC-4 | No stubbed answer makes a record Protected without a listed, cited condition |
| AC-5 | Injection records and their requests are byte-identical |
| AC-6 | `recorddiff`: no lost record. Removed recognizers are listed with the register's new number |
| AC-7 | The Agent reader, the packet and the strategy index accept the new contract and select the strategy for limiting records to the caller |

## 5. Measurement

After the build: the check records of 17 again, through the scanner. At most 160 requests. Pass: the rule of 17, within the movement of its neutral control.

## 6. Documents

[Authorization guide](../../../../docs/scan/analysis/authorization.md), the [capability page](../../../../docs/scan/detection-capabilities/missing-authorization.md), the installed source handoff with its install test, the answer meanings.

## 7. What stays specific, and why

Symfony access rules and Doctrine mappings, because they are configuration and metadata. finale-rest endpoints, because no code of the project performs the operation. Everything else goes through 15; an unknown library gives Review.

## 8. Out of scope

Ranking and comparison oracles (issue 207); filters of sibling entries; rows reached over two tables.

## 9. Size and change log

About 45 counted files; split the removal of old recognizers into 18b when it passes 50.

- 2026-12-15 · Drafted.
