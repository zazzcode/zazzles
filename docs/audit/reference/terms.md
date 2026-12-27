# Reading Audit terminology

[Dependency Audit](../README.md)

## What is counted?

| Term | How to read it |
|---|---|
| Project and member | In a workspace, the project owns the shared lockfile. Multiple members can reach the same dependency copy. Python projects can also use pinned requirements. A Maven project is a `pom.xml` with the modules it lists. |
| Advisory | A published vulnerability identifier with possible aliases. One advisory can affect several versions or copies. |
| Advisory association | One advisory paired with one affected copy or package-version record. Two advisories on one copy yield two associations. |
| Package version | A library name and version. Several installed locations can share that version. |
| Affected copy | An installed instance affected by at least one advisory. A single copy affected by two advisories still contributes one affected copy. |
| Record precision | An affected package name and version are known. Python, Composer and Maven comparisons count these records separately from npm, pnpm and Yarn copies. |
| Scope | Production or development and test. An advisory can count in both scopes and only once in the project total. |
| Coverage | Which inputs or copies the evidence supports. Check the context. A complete plan over known copies does not establish complete discovery. |

[Repository totals](../findings-schema.md#repository-totals) · [Query all units](../query.md#summary) · [Comparison precision](compare.md#output)

## What does a change mean?

| Term | How to read it |
|---|---|
| Direct and transitive | A direct dependency appears in your declarations. A transitive dependency arrives through another package. |
| Controller | The dependency declaration you can change to affect one or more copies. |
| Selector | A constraint on the versions a dependency can resolve to. |
| Lowest fix | The lowest verified release that addresses the relevant advisories for the installed version. Check unresolved advisories. |
| Plan target | The version the proposed actions would install. It can differ from the lowest fix. |
| Route | A way to address an affected copy, such as an in-range refresh or a parent change. |
| Decision set | Rows and residual groups singled out for further review. [Membership rules](../query.md#deps) |
| Residual | A copy left open after the proposed actions. Shared groups prevent double counting. |
| Bundle and companion | A bundle is the saved run folder. The companion is `remediation.json`, when present. |

[Read a report](../guides/results.md) · [Review a plan](../guides/recommendations.md) · [Inspect output files](../how-it-works.md#files-in-a-run)
