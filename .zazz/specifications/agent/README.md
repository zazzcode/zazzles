# Remediation framework

The [implementation contracts](framework-rebuild/README.md) define the workflow,
evidence and release criteria. The [architecture](../../../docs/agent/how-it-works.md)
explains the division of responsibility between the coding agent and Go tools.

## Delivery

[Result outcomes](result-outcomes/README.md) connects the six Code Scan outcomes to review history,
installed skills and independent verification. Start there for Sensitive Data Exposure work.

The [project HTML layout plan](../report-detail-views.md) covers the strict settings reader,
framework installer and owner instructions. Seed `reports.default_view` in the target repository
when requested. Switching views inside a report leaves the target untouched. Verify
both standalone and installed tools before documenting the new installer option.

Use the [acceptance matrix](framework-rebuild/acceptance.md) and
[release checks](framework-rebuild/12-release.md) to identify
unverified behavior. [Baseline intake](03-2-pilot-round-fixes.md) and
[parent relationships](03-1-parent-upgrades-and-closeout.md) define the Audit consumer boundary.
The [source remediation workflow](source-remediation-workflow/README.md) series specifies the loop for Code Scan
findings and the guide to running Audit and Code Scan in CI or on a schedule.
