# Sort release lists once

## Problem

`remediate outcome` took minutes for one review unit on an application with about 530 packages, on a busy computer.

## Measurement

Profiles of `outcome` on the saved captures of two test applications, 2026-12-23. `outcome` replays both captures to check
them, and a replay repeats Audit's search for upgrade plans. In the Next.js application 58% of all samples were spent sorting
release lists: `versions` sorted the same list again for each question, and each comparison parsed both versions.

| Captures | Before | After |
|---|---|---|
| Next.js application, first unit | 53.0 s, 66.6 s CPU | 14.8 s, 18.6 s CPU |
| Next.js application, last unit | 30.7 s, 38.0 s CPU | 11.8 s, 14.6 s CPU |
| NodeGoat | 17.5 s, 22.2 s CPU | 14.7 s, 18.3 s CPU |

One run each, on a computer with other work. The output was the same, byte for byte, for each pair.

## Change

The search keeps the sorted list of each release snapshot. Nothing is checked less and no result changes. The list belongs to
one search and to the exact releases it was made from.

What is left is spread over reading, checking against the schema and comparing the captures. None of it stands out, so it
stays.

## Acceptance

| AC | Case | Proof |
|---|---|---|
| 1 | A list is sorted once, two snapshots are not mixed up, and a release added later is seen | `TestReleasesAreSortedOnce` |
| 2 | Same results | The existing tests of Audit and `remediate`; the output comparison above |
