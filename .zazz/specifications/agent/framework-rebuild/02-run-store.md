# 02 Run storage and control

## Capability and scope

Requires 01.

## Implementation contract

Define an immutable pinned genesis and signed, chained events. Atomically publish a single event per sequence with exclusive creation. Conflicts require reread. Reject stale duplicate writes and expose their recorded result through status. Sign and record together under an exclusive lock.

## Acceptance

An interrupted unpublished record never becomes state. Corruption and stale revisions fail. Concurrent contenders cannot both advance. Fresh processes read the same decisions without repeating assignments.
