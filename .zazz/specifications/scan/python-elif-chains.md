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

1. Every `elif` and the `else` are followed. A branch keeps the conditions that lead to it: the earlier ones failed, its own holds.
2. A later condition is evaluated like the first, so a call inside it is recorded.
3. The code after the chain runs with the state of every branch that does not end. If all branches end, it is not read.
4. A condition that is always true ends the chain, and one that is always false is skipped, as for `if`.
5. The same holds in the two other places that read an `if`: route registration in a factory, and the check that a guard always exits.
6. Equal gaps of a guard are kept once when branches join. Before, the list grew with every join, and a long chain became slow.

Records of the first two branches, requests to the decision model and saved reports keep their form.

## Limits

A guard whose own condition stands in an `elif` is still not named as a guard of the code in that branch. The condition is in the
context of the record.

## Tests and acceptance

- `langpy/elif_test.go`: 13 forms of a chain, the conditions of a late branch, and a chain of 300 branches. `guard_climb_test.go`: two
  forms of a guard with a chain. Those that describe lost branches fail on the code before.
- All 13 saved applications before and after: no record lost, new or changed. None of them has a vulnerability in a late branch.
- No paid requests. The change adds records of kinds that the model already gets.
