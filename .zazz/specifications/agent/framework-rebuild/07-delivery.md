# 07 Review and draft delivery

## Capability and scope

Requires 06.

## Implementation contract

Capture a reviewed head, destination, base, files and body digest. Bind independent review and external authority separately. Use read-before-create and exact readback via an injected host interface. Unknown or conflicting remote state stops that action.

## Acceptance

Fake-host interruption after intent, ref, draft and readback produces at most one exact ref and draft. Drift, wrong identity and missing grants prevent writes.

## Draft preflight

A draft packet names a destination, branch, base ref and revision, candidate head,
body SHA-256, exact paths and finding IDs. It can be reviewed only after a combined
run proof or after the named findings have been verified on that exact head.
Keep implementation eligibility separate from delivery. Require an independent
review of the packet and a separate operator decision bound to the same digest.

The first delivery command reads a saved host observation and returns an explicit
hold, create-branch, create-draft or verified-readback decision. Host lookup errors
and incomplete observations hold every write. Existing refs and drafts must match
the packet exactly. Exercise this contract with a fake host before introducing a live
provider or automatic outbound action.
