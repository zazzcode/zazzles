# 18 Permission for a record that the request chooses

Branch `scan-record-access`, base `scan-record-operations`. Package 2, wave 3, after [15](15-record-operations.md), [16](16-entry-access.md) and the result of [17](17-experiment-access-and-fields.md). Pattern 17.
Parent: [package 2](README.md) · [shared contract](../contract.md)

Section 8 of 17 decides which row of its table is built. The lead writes that choice into this file, and has it reviewed, before the branch starts. The parts that do not depend on it are fixed here.

## 1. Capability

When a request value chooses the record that is read and sent, changed or deleted, Code Scan shows a claim about permission, beside the claim about injection. The rule is the same for SQL with any driver, document databases, ORMs and lists in memory, in JavaScript, Python and PHP.

## 2. Behavior

1. **When a record is made.** An operation of 15 with action `change` or `delete`, or `read` whose result is sent, and at least one selector with origin `request`. Not for `create`. Not when the only request selector is compared with a credential column together with an account name: that is a login. A search whose
   request selectors are all compared with another operator than `=` or `IN`, such as `name LIKE ?` on a list, is a record only if a
   selected or sent column is a credential. A **credential column** here is proven by use, without names: it is compared in the same
   statement with an account name and an empty result refuses the request, or its value is passed to a password check of the language
   (`password_verify`, `hmac.compare_digest`, `crypto.timingSafeEqual`). [20](../package-3-check-families/20-credential-storage.md) later
   uses the same proof.
2. **What Go can settle without a request.** No request selector: no record. An entry that can accept no request: no record. The same operation from several entries with equal checks: one request, shared by digest.
3. **Kind and facts.** `authorization_candidate` with facet `object_level`, and `data_exposure` for a read. New optional facts: `selected_by`, `other_conditions`, `checks` (from `EntryFacts.Checks` of 16 and the checks inside), each with evidence. Guards of today are filled from them: `ownership_check` in the form `query_scope` for a condition with origin `caller` in the same
   `AND` list, or `result_comparison` for a comparison of the result with the caller.
4. **Contract.** New records take `record-access-v1`, neutral, with one semantics text that names no library.
5. **Policy.** The table of 17, section 8. In every case: a limit that Go did not read bars Protected; answers that contradict the listed facts are Review; a `Checks` list of 16 that is missing or not `complete` bars Protected. This rule only blocks, and it applies only to the records of this specification. Records of today keep their policy and their reading of `Access`.
6. **Two claims on one call** are linked as `linkIndependentClaims` does today, so that a repair sees both.
7. **Moving the old code.** The Sequelize, Mongoose, collection and plain PHP recognizers (`langjs/authorization.go`, `authorization_reads.go`, `langphp/authorization_plain.go`, the Doctrine part of `langphp/authorization.go`) are compared record by record with the general operations. Where the general way finds the same operation with the same
   guards, the old recognizer is removed; its records keep their contract (`php-authorization-operation-v1`, `node-authorization-operation-v1`) and request bytes. A move to `record-access-v1` is a later change with its own paid check. Participation (`authorization_participation.go`) and generated endpoints stay.

## 3. Cost

One request at most for each distinct operation with a request selector. From the saved reports: distinct SQL and document calls that take a request value are 0 to 29 in eleven of the twelve saved applications and 75 in the twelfth.
Expected for a typical application: 5 to 20 more requests, together with ORM calls and lists in memory (an estimate). The
median request is under 4,000 characters, a quarter of a general one. The pull request gives the counts. No new walk: the facts exist.

## 4. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | The note application of 15, with no check, a condition on the caller in the statement, a comparison after the read, a role check before the handler, a check that logs only, and a condition that the request can replace, in three languages and each store kind |
| AC-2 | An invented ORM and an invented driver give the record, at least Review. A model declared by a call (`sequelize.define`) gives the same record as a class model |
| AC-3 | Logins, public searches and creates give no record |
| AC-4 | No stubbed answer makes a record Protected without a listed, cited condition |
| AC-5 | Injection records and their requests are byte-identical |
| AC-6 | `recorddiff`: no lost record. Removed recognizers are listed with the register's new number |
| AC-7 | The Agent reader, the packet and the strategy index accept the new contract and select the strategy for limiting records to the caller |
| AC-8 | With stubbed answers at 0.99, a record whose entry has no complete `Checks` is never Protected |

AC-1 to AC-4 and AC-8 are package and judge tests with stubbed answers; AC-5 and AC-6 are `recorddiff` and `recorddiff --requests` on all saved applications; AC-7 is reader tests.

## 5. Measurement

After the build: the check set A of 17 again, through the scanner. At most 120 requests. Pass: the pooled rule of 17, section 7, within the movement of its neutral control.

## 6. Documents

[Authorization guide](../../../../../docs/scan/analysis/authorization.md), the [capability page](../../../../../docs/scan/detection-capabilities/missing-authorization.md) (it stops saying that only class models are read), the installed source handoff with its install test, the answer meanings.

## 7. What stays specific, and why

Symfony access rules and Doctrine mappings, because they are configuration and metadata. finale-rest endpoints, because no code of the project performs the operation. Everything else goes through 15; an unknown library gives Review.

## 8. Out of scope

Ranking and comparison oracles (issue 207); filters of sibling entries; rows reached over two tables.

## 9. Size and change log

About 45 counted files; split the removal of old recognizers into 18b when it passes 50.

- 2026-12-15 · Drafted.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
