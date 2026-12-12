# Plan a dependency replacement

When a dependency has no suitable maintained fix, identify what the project relies on and choose
how to preserve that behavior. Keep every affected path visible while the team decides.

## Recognize a replacement in the preview

Read the qualified Audit maintenance signals. A year without a published
release, explicit abandonment or deprecation prompts a replacement assessment.
An old installed version alone says little about a project's current activity.
Compare the maintained upgrade path with a substitute library and a small
application-owned implementation. Include API compatibility, long-term ownership,
removal of transitive copies and rollback cost.

Use `replace` or `remove-component` for a replacement route. The finding stays
open through [design and coverage](remediation-specs.md#preview-review-sequence).
Verify the removed dependency across all affected workspaces and rerun behavior
checks. Record a missing runtime or service as a specific recovery requirement.

## Establish the options

Start with the affected copy, its controlling package, and the releases and advisory ranges that
support your conclusion. Missing audit candidates leave an investigation open. A maintained fix
that requires a new runtime, peer or service belongs in a migration option with named
prerequisites.

Inventory application calls, defaults, configuration, build and deployment tasks, and indirect
or dynamic uses. Then compare the approaches that meet those needs.

| Approach | Consider it when |
| --- | --- |
| Remove a dependency | Supported entry points and tasks have no dependency on it. |
| Use a platform or framework API | The declared runtimes support it and its behavior matches the requirements. |
| Switch to a maintained library | It covers the used functionality and fits the project's runtime, peer, licensing and security requirements. |
| Write application code | The required behavior is small, testable and has an identified maintainer. Use supported APIs for security-sensitive work. |
| Migrate the runtime or service | A maintained upgrade clears the affected copies and the intermediate combinations can be checked. |

Choose the smallest maintainable change that preserves the agreed behavior. For a larger
migration, map the old and new entry points and data formats, identify the rollout and rollback
steps, and list the paths that will remain affected. The committer decides whether any behavior
can change or a feature can be retired.

## Schedule and verify

Plan compatible dependency upgrades first and keep substantial replacements in standalone work
items. Record urgent exceptions and prerequisites with their owners. A replacement design ends
at approval and has no pull request. Prove the current behavior using the frozen baseline. Add a
separate focused test item if a required behavior lacks proof. Then approve the refactor on its
own and repeat the same behavior checks, build and advisory comparison. Verify each intended
removal against the new installed paths and report any residual paths with their owners.

The installed playbook gives the agent the decision checks, review steps and evidence requirements.
See [No-upgrade replacement playbook](../../agent/assets/skills/zazzles-dependency-remediation/playbooks/no-upgrade-replacement.md).
