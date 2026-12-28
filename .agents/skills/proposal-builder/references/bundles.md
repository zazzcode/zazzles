# Group decisions around one journey

Use a bundle when several questions share context but the owner can answer
one without answering the others. Keep a single question and its alternatives
in one proposal. A bundle organizes discussion. Delivery scope determines
whether a later initiative is useful.

## Shared context

Follow local names and layout. If no layout is prescribed, suggest a stable
topic name and a short overview with links to each decision. For a conversation
or unsaved draft, use headings. Keep existing records at their current locations.

State the outcome, scope and shared constraints once. Walk through the actors,
inputs, changes of state and handoffs. Include at least one failed or partial
path. Identify the question each step depends on. Give every decision its
own comparison, owner, status, rationale and return link to the overview.
Use the [template](../template.md) as needed.

## Example of a partial publication

This illustrative service and portal share one reporting workflow.

1. A build worker submits results and a build identifier. The service accepts
   two of three reports and records which report is missing.
2. A reviewer opens that build in the portal. If partial results are visible,
   the reviewer can start investigating. Missing coverage stays visible.
3. The worker retries. The service must distinguish a duplicate from a new
   report before the reviewer can rely on the completed set.

| Decision | Example state | Dependency |
| --- | --- | --- |
| How should retries identify a duplicate? | Accepted. The owner chose a stable report identifier to avoid double counting. | The service can recognize a retry independently of the display policy. |
| Should reviewers see partial results? | Draft. Compare earlier investigation with the risk of mistaken sign-off. | Both options need a reliable signal of completeness. |

Keep details in the individual records. Verify any status shown in the overview
against its source. Accepting the retry rule leaves visibility undecided.
If the service cannot signal completeness, flag the blocked display choice.
Recheck dependent decisions when a shared assumption changes. Report which
questions can proceed independently and which need an owner decision.
