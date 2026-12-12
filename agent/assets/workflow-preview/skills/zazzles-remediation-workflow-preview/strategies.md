# Strategy index

Start with the path that preserves the most application behavior. Advance to the next pattern
when the evidence shows the current one cannot clear the finding.

| Pattern | Approach | Evidence that decides |
|---|---|---|
| Clearing release works without source changes | Try a refresh or a patch, minor or major upgrade. If a nested copy survives, identify the controlling parent and try a compatible parent change. | The exact advisory clears across installed paths, the candidate adds no regression, and the ordinary checks pass. Open [resolution](strategies/resolve.md). |
| Clearing release changes a used API or runtime | Inventory callers, estimate the adaptation and design the smallest supported migration. Open tests-only work for uncovered behavior, then review and approve the migration spec. | The same normal and error assertions pass before and after and the exact affected placements clear. Open [migration](strategies/migration.md). |
| Maintained clearing release is unavailable | Compare verified removal, platform functionality, a maintained library and a small local module. Include compatibility, maintenance and rollback. | Show why each earlier route cannot work, then prove the replacement retains the caller contract and eliminates the affected code. Open [migration](strategies/migration.md). |

Use [evidence qualification](strategies/evidence.md) for detector, scope or source uncertainty.
Use [recovery](strategies/recovery.md) for failed checks, exhausted reviews or interrupted work.
A missing result stays open until the evidence identifies the right pattern.

Read Audit maintenance evidence for the exact package. Consider replacement when
Audit reports 365 days or more since the last known publication, publisher abandonment
or deprecation of the installed version. Check known clearing releases and the caller
contract before selecting the route. Age of the installed version alone does not establish
publication inactivity. Keep a missing last publication date unknown.

The transition controller recognizes these route values.

- Dependency-only routes are `refresh`, `upgrade`, `parent-upgrade`, `override` and
  `remove-unused`.
- Caller migration routes are `migrate` and `runtime-migration`.
- Component replacement routes are `replace` and `remove-component`.

If a trial on a dependency-only route discovers a required source or behavior change, record
that diagnosis with the trial. The controller opens the same design and proof workflow.
