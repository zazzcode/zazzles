# Fix packages and runtimes

[How the remediation agent works](../README.md) · [Shared rules](../shared/README.md) · [Your own code](../scan/README.md)

This work starts from a [Dependency Audit](../../audit/README.md). Audit lists the packages with known
weaknesses and suggests versions. The agent tries the changes and proves them.

| Step | Page | Answers |
|---|---|---|
| 1 | [Before an upgrade](before-an-upgrade.md) | What must work before anything is upgraded? |
| 2 | [Choosing an upgrade](choosing-an-upgrade.md) | Which version does the agent take, and why? |
| 3 | [Checking an upgrade](checking-an-upgrade.md) | What changed in the application, and what counts as fixed? |

These shared rules apply too: [before a change](../shared/before-a-change.md),
[proof](../shared/proof.md) and [pull requests](../shared/pull-requests.md).

To see how Audit finds a package and suggests a version, read the [Audit rules](../../audit/rules.md).
For the commands, follow [Run a dependency remediation](../../agent/running-a-remediation.md).
