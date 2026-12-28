# How often a Zazzles review reached a fourth pass

On 2026-12-28, **9 of 15 recent merges** and **4 of 7 open drafts** had a review
labelled pass 4 or higher. The median highest number for the merges was 4.
A number tells us how far the conversation went. It cannot tell us how many
fixes failed. See [what kept the reviews going](../learnings/pr-review-fix-loop/README.md).

## What was counted

This snapshot covers 224 conversation comments. We used GitHub CLI 2.103.2
and inspected the review headings and response text. We checked the arithmetic
with one-off JavaScript and Python 3.9.6 calculations. No repository code or
container produced the counts. **Raw input for all counts was not saved**
as a permanent snapshot. The tables and linked comments are the retained
observations. Temporary notes held IDs, times and heading numbers.

The merged rows are the first 15 results of the first query. The drafts are
the seven open drafts in the second query. The groups overlap in time.
A draft can still gain passes. These commands show how the sample was selected.

```sh
gh pr list --repo zazzcode/zazzles --state merged --search 'sort:updated-desc' --limit 18 --json number,mergedAt,title
gh pr list --repo zazzcode/zazzles --state all --limit 45 --json number,title,state,comments,isDraft,baseRefName
gh pr view NUMBER --repo zazzcode/zazzles --json number,isDraft,comments,reviews,commits
```

To repeat the count, substitute each listed PR number for `NUMBER`.
Use conversation comments created before 03:00 UTC on December 28 for the
count, and the listed state at sampling later that day. Later edits can change
the text. The links point to the review at the highest number and to the first
handoff. This measures what someone can recover from the conversation alone.

- Take the largest pass number in a review heading for that PR. Exclude
  references to another PR. Count a numbered limited review, such as
  [the text review on #803](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8128666426).
  A confirmation under the same number, an unnumbered check, a fix or a hold
  adds no number. A missing earlier comment stays missing.
- For pass 1, check whether the findings and the response have separate
  comments or appear together. A response can describe a hold or a change
  to the description alone. Do not infer who did the work from the posting
  account or infer the start of editing from the posting times.

## Merged

| PR | Comments | Highest pass | First review and response |
| --- | ---: | ---: | --- |
| [#781](https://github.com/zazzcode/zazzles/pull/781) | 19 | [8](https://github.com/zazzcode/zazzles/pull/781#issuecomment-8134997738) | [Review](https://github.com/zazzcode/zazzles/pull/781#issuecomment-8111773288) and [outcome](https://github.com/zazzcode/zazzles/pull/781#issuecomment-8111839046) |
| [#765](https://github.com/zazzcode/zazzles/pull/765) | 6 | [3](https://github.com/zazzcode/zazzles/pull/765#issuecomment-8133829446) | [Review](https://github.com/zazzcode/zazzles/pull/765#issuecomment-8133390454) and [outcome](https://github.com/zazzcode/zazzles/pull/765#issuecomment-8133699601) |
| [#734](https://github.com/zazzcode/zazzles/pull/734) | 6 | [3](https://github.com/zazzcode/zazzles/pull/734#issuecomment-8133829173) | [Review](https://github.com/zazzcode/zazzles/pull/734#issuecomment-8133373456) and [outcome](https://github.com/zazzcode/zazzles/pull/734#issuecomment-8133699352) |
| [#754](https://github.com/zazzcode/zazzles/pull/754) | 6 | [3](https://github.com/zazzcode/zazzles/pull/754#issuecomment-8133720291) | [Review](https://github.com/zazzcode/zazzles/pull/754#issuecomment-8133459963) and [outcome](https://github.com/zazzcode/zazzles/pull/754#issuecomment-8133598172) |
| [#771](https://github.com/zazzcode/zazzles/pull/771) | 11 | [9](https://github.com/zazzcode/zazzles/pull/771#issuecomment-8129007715) | [Combined](https://github.com/zazzcode/zazzles/pull/771#issuecomment-8107610710) |
| [#779](https://github.com/zazzcode/zazzles/pull/779) | 22 | [10](https://github.com/zazzcode/zazzles/pull/779#issuecomment-8129654981) | [Review](https://github.com/zazzcode/zazzles/pull/779#issuecomment-8111367680) and [outcome](https://github.com/zazzcode/zazzles/pull/779#issuecomment-8111406020) |
| [#786](https://github.com/zazzcode/zazzles/pull/786) | 17 | [7](https://github.com/zazzcode/zazzles/pull/786#issuecomment-8129539240) | [Review](https://github.com/zazzcode/zazzles/pull/786#issuecomment-8120871901) and [outcome](https://github.com/zazzcode/zazzles/pull/786#issuecomment-8120926747) |
| [#824](https://github.com/zazzcode/zazzles/pull/824) | 7 | [5](https://github.com/zazzcode/zazzles/pull/824#issuecomment-8131045930) | [Combined](https://github.com/zazzcode/zazzles/pull/824#issuecomment-8128868623) |
| [#803](https://github.com/zazzcode/zazzles/pull/803) | 23 | [5](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8128666426) | [Review](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8125807227) and [outcome](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8126184116) |
| [#761](https://github.com/zazzcode/zazzles/pull/761) | 14 | [4](https://github.com/zazzcode/zazzles/pull/761#issuecomment-8131533285) | [Review](https://github.com/zazzcode/zazzles/pull/761#issuecomment-8129086571) and [outcome](https://github.com/zazzcode/zazzles/pull/761#issuecomment-8129722961) |
| [#760](https://github.com/zazzcode/zazzles/pull/760) | 9 | [5](https://github.com/zazzcode/zazzles/pull/760#issuecomment-8125566827) | [Review](https://github.com/zazzcode/zazzles/pull/760#issuecomment-8103805226) and [outcome](https://github.com/zazzcode/zazzles/pull/760#issuecomment-8104448023) |
| [#759](https://github.com/zazzcode/zazzles/pull/759) | 7 | [4](https://github.com/zazzcode/zazzles/pull/759#issuecomment-8129767775) | Starts at [pass 2](https://github.com/zazzcode/zazzles/pull/759#issuecomment-8128309535) |
| [#823](https://github.com/zazzcode/zazzles/pull/823) | 4 | [2](https://github.com/zazzcode/zazzles/pull/823#issuecomment-8128818189) | [Review](https://github.com/zazzcode/zazzles/pull/823#issuecomment-8128163874) and [outcome](https://github.com/zazzcode/zazzles/pull/823#issuecomment-8128510621) |
| [#817](https://github.com/zazzcode/zazzles/pull/817) | 6 | [3](https://github.com/zazzcode/zazzles/pull/817#issuecomment-8127670688) | [Review](https://github.com/zazzcode/zazzles/pull/817#issuecomment-8127421760) and [outcome](https://github.com/zazzcode/zazzles/pull/817#issuecomment-8127559907) |
| [#810](https://github.com/zazzcode/zazzles/pull/810) | 4 | [2](https://github.com/zazzcode/zazzles/pull/810#issuecomment-8126844468) | [Review](https://github.com/zazzcode/zazzles/pull/810#issuecomment-8126797994) and [outcome](https://github.com/zazzcode/zazzles/pull/810#issuecomment-8126805104) |

Seven reached a number above four. Of the 14 visible first passes, 12 have
separate comments and two combine review and repairs. **Six of the 12**
with separate comments still reached at least four. The first visible
review on #759 refers to earlier repairs. We cannot classify that handoff.

## Drafts

| PR | Comments | Highest pass | First review and response |
| --- | ---: | ---: | --- |
| [#859](https://github.com/zazzcode/zazzles/pull/859) | 2 | [None](https://github.com/zazzcode/zazzles/pull/859#issuecomment-8136803427) | No pass 1 |
| [#858](https://github.com/zazzcode/zazzles/pull/858) | 5 | [3](https://github.com/zazzcode/zazzles/pull/858#issuecomment-8136131575) | [Review](https://github.com/zazzcode/zazzles/pull/858#issuecomment-8134664758) and [outcome](https://github.com/zazzcode/zazzles/pull/858#issuecomment-8135229471) |
| [#853](https://github.com/zazzcode/zazzles/pull/853) | 8 | [3](https://github.com/zazzcode/zazzles/pull/853#issuecomment-8133760446) | [Review](https://github.com/zazzcode/zazzles/pull/853#issuecomment-8131359326) and [outcome](https://github.com/zazzcode/zazzles/pull/853#issuecomment-8132395908) |
| [#834](https://github.com/zazzcode/zazzles/pull/834) | 9 | [4](https://github.com/zazzcode/zazzles/pull/834#issuecomment-8134655300) | [Review](https://github.com/zazzcode/zazzles/pull/834#issuecomment-8129471330) and [outcome](https://github.com/zazzcode/zazzles/pull/834#issuecomment-8130125528) |
| [#777](https://github.com/zazzcode/zazzles/pull/777) | 13 | [6](https://github.com/zazzcode/zazzles/pull/777#issuecomment-8120734099) | [Review](https://github.com/zazzcode/zazzles/pull/777#issuecomment-8111040270) and [outcome](https://github.com/zazzcode/zazzles/pull/777#issuecomment-8111084100) |
| [#775](https://github.com/zazzcode/zazzles/pull/775) | 13 | [6](https://github.com/zazzcode/zazzles/pull/775#issuecomment-8120364414) | [Review](https://github.com/zazzcode/zazzles/pull/775#issuecomment-8110607851) and [outcome](https://github.com/zazzcode/zazzles/pull/775#issuecomment-8110643078) |
| [#774](https://github.com/zazzcode/zazzles/pull/774) | 13 | [6](https://github.com/zazzcode/zazzles/pull/774#issuecomment-8120103871) | [Review](https://github.com/zazzcode/zazzles/pull/774#issuecomment-8110411704) and [outcome](https://github.com/zazzcode/zazzles/pull/774#issuecomment-8110434948) |

All six visible first passes have separate responses. The two comments on
#859 describe experiments and refer to the work on #853. Neither records
a numbered review of #859.
