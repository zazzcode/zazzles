# Usage inventory

For every remediation unit, examine the package to change and every vulnerable member. Bound
source inspection to the project and workspace plus shared code it calls. Capture the evidence in
the `Usage` column of `.zazzles/runs/<run-id>/plan.md` or in notes keyed to the unit ID.

| Usage | Evidence to record |
| --- | --- |
| Imports | File and line for static imports, requires, dynamic loading, aliases and wrapper modules. Follow wrappers to the application boundary. |
| APIs and configuration | Called exports, options, configuration keys and framework hooks. Record the file, line and behavior a maintainer can observe. |
| Framework-served | Implicit routes and features exposed or invoked by the framework, such as an image service. Check enabling and disabling configuration. |
| Build-time only | The command, plugin, lint path or test harness that uses the package on developer input. |
| Transitive only | The package comes through a parent and has no application import in the inspected scope. Record the relevant caller of the parent or its tool boundary. |

Record the searches and gaps when evidence is incomplete. For each breaking change, compare the
publisher's description with these sites and record what would need to change. For readiness,
check that existing tests reach the application boundary and assert the affected behavior. A
mock of the library or a check that only proves a module loads is insufficient.

Use this inventory for tiering and readiness. Keep the audit's severity and every affected
member in the plan, regardless of the usage classification.
