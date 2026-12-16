# Every branch of a Python elif chain is followed

## Capability and authorization

Owner direction, 2026-12-15: small scanner fixes that need no paid requests may be done in this session, each with one branch, one
review and one draft pull request. This one was found in the review of the WSGI fix. It follows the
[shared contract](detection-parity/contract.md). Branch `scan-python-elif-chains`, target `stage`.

## Problem

Code Scan followed the `if` and the first `elif` of a chain. Every later `elif`, and an `else` after an `elif`, was not read. There was
no gap, so nothing showed that code was left out:

```python
if kind == "a":
    os.system("a " + q)      # recorded
elif kind == "b":
    os.system("b " + q)      # recorded
elif kind == "c":
    os.system("c " + q)      # lost
else:
    os.system("d " + q)      # lost
```

It affects every Python entry of every framework. A value that only a late branch sets was lost too, and a chain in which every branch
returns was read as if the code after it still ran.

**Cause:** the Python grammar lists all `elif` clauses and the `else` as alternatives of the one `if` statement. The scanner asked for
"the alternative" and got the first. An `elif` clause has no alternative of its own.

## Behavior

1. Every `elif` and the `else` are followed. A branch keeps the conditions that lead to it: the earlier ones failed, its own holds. Only
   the condition is recorded, not the clause with its body. Before, the body of the first `elif` counted as a check of each value that it
   uses, and its path was `guarded` without reason. So the evidence of records in a first `elif` changes.
2. A later condition is evaluated like the first, so a call inside it is recorded.
3. The code after the chain runs with the state of every branch that does not end. If all branches end, it is not read. It keeps the
   conditions that all open branches share, as in `if not valid: return` followed by two open branches.
4. A condition that is always true ends the chain, and one that is always false is skipped, as for `if`.
5. **The newly read code takes little from code that was read before.** It has its own limit of 96 helper calls for each entry: every
   condition of an `elif`, the branches after the first one, and the `else` behind them. The 24 calls of the other code stay as they are. At
   the new limit the entry gets the gap `work_limit`. The places for operands that send a configured value are separate in the same way: 48 for
   each value, and 48 more for late branches.
   **A list that is full gives up late branches first.** A value keeps 64 paths of request data and 32 of the configuration, and a path of the
   configuration keeps 48 steps. Each path that code of a late branch sets or returns is marked. When a list is full, marked paths are
   dropped before others.
   **Above one of these list limits a log record can still be lost, also one that was found before** (owner decision, 2026-12-16). Two things hold then:
   - The entry or the record says so: `dependency_limit` for request data, `work_limit` for configured values.
   - A log record is never Protected when a path of the logged value was left out. The content can be on that path. For configured values
     this holds for the whole entry: when one of these lists was full for a value that the entry logs or sends, a log of only a derived
     fact stays in Review. One rule covers the paths, the steps and the places for sends.
6. The gaps of an `elif` branch that ends, and of an `else` after an `elif`, stay on the entry.
7. Two other places read an `if`. Route registration in a factory takes the branch whose condition holds; an `elif` whose condition is not
   known may register its routes. The check that a guard always exits reads every branch.
8. **Long code stays fast.** Equal gaps of a guard are kept once. The gaps and the evidence of one value are kept once when there are more
   than 64, as JavaScript does. Before, they doubled with each branch that changed the value.
9. A record has at most 32 failed conditions of one chain, because every record of the chain repeats them. A log record of a
   configured value has all of them, because they tell that two branches exclude each other. Conditions
   of a helper that has returned exclude nothing: the code after the call runs in each of its branches. This also finds a log call after
   a helper that sends the value under a plain `if`, which was missed before. The first `elif` excludes nothing after its chain, as
   before. Only when the `if` before it never holds does it exclude like a plain `if`, also as before.

## Limits

- Path records read checks from the syntax tree. They do not name the condition of an `elif` as a check, so such a path is `raw`. The
  condition is in the context of the record.
- A chain with about 1,500 branches that each have an operation gives findings over the limit of 512 MiB, and the report is
  refused. A plain handler with as many operations in a row does not finish in a minute, before and after this change.
- A check in an early branch counts for the code after it, also when one way goes around it: a helper that returns the value unchecked for
  one case, or a value that is set again after the check. The same holds for plain `if`, before and after this change. Such a path is
  `guarded`, and the decision model sees the code.
- A log call after a chain is joined with the first `elif` that sends the value and returns, as before, and with a later one when an
  earlier branch stays open. Nested `if` and `else` do the second too. The log call cannot run after that branch.
- A log call is missed when a helper sends the value in a later `elif` or under a plain `if`, returns there, logs after it, and is called
  twice with different arguments. For plain `if` this was so before.
- Known ways to lose a log record that was found before, each with the gap: a configured value that is read after eight or more clauses that
  return, and changed about 14 times after it; a value that the `else` of a chain changes, logged together with one that is set in 64 ways (32 for
  a configured value); a configured value that 24 clauses change and that is sent twice before it is logged; a closure that a late
  branch defines, beside such a value.
- The gap of a limit on the entry makes a declared logging check of the same entry incomplete.
- JavaScript, TypeScript and PHP have the same limits, unchanged by this work, and do not always show them.
- A helper that logs the value in one branch and returns it in another gives a log record when its caller sends the result, although the
  two never happen together. This is new, and follows from point 9.
- A send after a chain is joined with a first `elif` that logs the value and returns, as before. The two never happen together.
- The bodies of `for … else`, `while … else` and `except*` are not read.

## Tests and acceptance

- `langpy/elif_test.go`: forms of a chain, the recorded conditions, what counts as a check, the limit of calls, branches that exclude each
  other, gaps of ended branches, factory routes, long chains and chains in a row. `guard_climb_test.go`: two forms of a guard with a chain.
  Tests for lost branches and wrong checks fail on the code before.
- All 13 saved applications before and after: no record lost, new or changed. None of them has a vulnerability in a late branch.
- 300 random programs, written once with `elif` and once with nested `if` and `else`: both forms give the same operations. The old code
  had more records only in code that cannot run.
- No paid requests. The change adds records of kinds that the model already gets.
