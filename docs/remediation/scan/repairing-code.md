# Repairing code

[How the remediation agent works](../README.md) · [Your own code](README.md)

## Check that the weakness is real

**What the agent does.** It opens the instructions for the kind of weakness, such as "keep values apart
from the query text". It tries a harmless input on the old code, also for a confirmed finding. Then it
chooses the repair that these instructions and your standards describe.

**Why.** The input that shows the weakness becomes the test for the repair. It also shows when the code is
already safe.

**Example.** A search for `O'Hara` gives a database error. The name became part of the query. After the
repair, the search finds the person.

**In the pull request.** You see the cause, the chosen repair and the standard that applies.

**Can you change it?** Your standards decide which library and pattern the repair uses. If a standard would
leave the weakness open, the agent repairs the weakness and reports the conflict.

[The repair strategies](../../scan/interpreting-results.md#repair-strategy) ·
[Instructions for the agent](../../../agent/assets/remediate/references/strategies/index.md)

## Find every caller

**What the agent does.** A caller is code that uses the weak place, such as a route or a background job.
Before a repair of shared code, the agent lists every caller. It searches the code too, because the report
does not know all of them.

**Why.** A repair can be right for one caller and wrong for another. A caller that nobody listed is not
tested.

**Example.** The report names three routes that use a function. The agent also finds a nightly job that
calls it.

**In the pull request.** Every caller has its own check, also callers that were safe before.

**Can you change it?** No.

[Instructions for the agent](../../../agent/assets/remediate/references/shared-code.md#find-every-caller-first)

## Repair shared code once

**What the agent does.** If all callers need the same repair, it repairs the shared place once. This gets
its own draft and comes first. If callers need different things, the agent repairs them one by one, or adds
a safe function and moves the callers to it.

**Why.** Ten copies of the same repair are hard to review and easy to forget later.

**Example.** Ten routes build a file path with the same helper. The agent repairs the helper and tests all
ten routes.

**In the pull request.** The shared repair is one draft with a test for each caller. Repairs that build on it
follow after its review.

**Can you change it?** Your preferences can list places that nobody may edit, such as generated code. A
finding there becomes a question for you.

[Instructions for the agent](../../../agent/assets/remediate/references/shared-code.md)

## Check what an ordinary request can reach

**What the agent does.** For every caller it asks one more question: can an ordinary request still reach
data that it should not? It looks for the intended limit in your code, for example in a similar route. If
your code shows one clear limit, the agent adds it with its own test.

**Why.** A safe query can still return the data of another user.

**Example.** The query for `/orders/17` is repaired. Any signed-in user can still open order 17. A similar
route checks the owner of the order, so the agent adds the same check.

**In the pull request.** You see the added limit and the route that it came from. If your code shows no clear
limit, the first repair stays in the draft, and you get a question with two or three possible answers.

**Can you change it?** Yes. Write in your preferences who may read and change which records, and commit it
before the work starts. The agent adds the limit that you state. It calls the finding
repaired only if another place in your project shows the same limit. If your answer allows more than your code
shows, you get a question.

[Instructions for the agent](../../../agent/assets/remediate/references/sources.md#check-what-a-plain-value-reaches)

## Keep ordinary input working

**What the agent does.** Before it limits input, it collects the values that your project really uses. It
looks at pages, stored data, documents and similar routes. All of them must still work after the repair.

**Why.** A repair that refuses real users is a new fault.

**Example.** A list can be sorted by name, date and price. The repair allows exactly these three. A list
with only name and date would break a page.

**In the pull request.** Each different kind of ordinary input has a test. If your project does not show all of
them, the text says which input is now refused and asks you.

**Can you change it?** Yes. Say in your preferences how input is checked and what must stay the same for
existing users.

[Instructions for the agent](../../../agent/assets/remediate/references/sources.md#keep-ordinary-input-working)

## Stop after three failed attempts

**What the agent does.** It records every attempt to repair a finding. After three failed attempts it stops.
The count holds for all runs and all agents together. It takes back its own changes for this finding and
keeps what is proven.

**Why.** Endless attempts cost time and make the code worse. After three, a person should look at it.

**Example.** Three different repairs of an upload each broke another page. The agent undoes its changes and
reports what it tried.

**In the pull request.** A failed attempt is not proposed as a fix. The report at the end of the run lists
what waits for you.

**Can you change it?** You cannot change the number in advance. You can answer in your own words that the
agent should change something else, leave the finding, or try again.

[Instructions for the agent](../../../agent/assets/remediate/references/sources.md#limit-attempts-and-report-to-the-owner)
