# Remediation Skills user documentation

[Zazzles documentation](../README.md) · [Remediation Skills module](../../agent/README.md) · [Remediation philosophy](../philosophy.md) · [Project introduction](../../README.md)

**Status:** In work.

Remediation Skills are skills, playbooks, guides and agent definitions you install in your
repository. They are not a separate program and run no model of their own. Your coding agent
follows them to fix security findings through pull requests you review. The module was previously
planned as Zazzles Agent, and before that as Fix.

## Scope

- Work with findings from any source: Code Scan, Dependency Audit and Endpoint Probe reports,
  other scanners' SARIF files, or a SAST tool's API.
- Fix every finding. Upgrade every dependency with a known vulnerability, or replace it with
  built-in features or in-app code when that is simpler, and fix every reported vulnerability and
  poor practice. Investigate Review items, where the evidence is incomplete, rather than guess.
- Split the work into pull requests that suit you. For example, open one pull request each for
  critical, high, medium and low CVEs so the most urgent changes merge first.
- Write tests on the current version first, where the code a change touches has none, so the
  change can be shown to keep behavior.
- Ask you before the decisions that are yours: how to split the pull requests, which tests to add,
  and before anything is pushed.
- Install under `.zazzles/` in your repository, with entry files for the coding agent tools found
  there.

Reachability analysis is often used to argue that a vulnerable dependency can wait because the
vulnerable code is never called. Security teams rarely accept that argument, and when a coding
agent does the work there is no reason to make it, so the skills upgrade every vulnerable
dependency instead.

## Related documentation

- [Remediation Skills module landing page](../../agent/README.md)
- [Dependency Audit user documentation](../audit/README.md)
- [Code Scan user documentation](../scan/README.md)
- [Implementation plan](../../.zazz/project/implementation-plan.md#product-goals-and-capability-boundaries)
