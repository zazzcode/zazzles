# Read the CycloneDX inventory

[Dependency Audit](../README.md) · [Files in a run](../how-it-works.md#files-in-a-run)

Open `sbom.cdx.json` in a tool that supports [CycloneDX 1.7 JSON](https://cyclonedx.org/docs/1.7/json/).
CycloneDX is an [OWASP project](https://owasp.org/www-project-cyclonedx/) standardized as
[ECMA-424](https://ecma-international.org/publications-and-standards/standards/ecma-424/).
Audit writes this software bill of materials beside the Zazzles files in a full run folder.
No extra switch, registry request or decision model is required.

Use the inventory to exchange package versions with other tools. It includes packages
without reported advisories. For example, Capital's inventory contains 1,482 component
records: 16 from its Python requirements and 1,466 from its Yarn lockfile. Its saved audit
reports 106 affected package versions, 103 of them in the Yarn frontend. These quantities
answer different questions.

| Question | File to use |
| --- | --- |
| Which versions were represented in the captured inputs? | `sbom.cdx.json` contains package URLs, versions, project, input and scope. |
| What was affected and what was checked? | `findings.json` and `evidence.json` carry the findings and coverage. |
| Which changes were considered and why did an option fail? | `remediation.json` carries candidate evaluations, alternatives and gaps when requested. |
| Which installations would a step clear? | `remediation-plan.html` has the count of each step. `dependencies.jsonl` records incremental plan credit where available. |
| What should I review next? | `remediation-plan.html` has the steps. `report.html` has the findings and the supporting records. |

[Compare all eleven sample inventories](../../samples/dependency-audit/README.md).

## Scope and confidence

Audit reads supported npm and pnpm lock inventories, Composer packages, resolved Maven
packages and captured Python inputs. Production scope omits known development packages. Development scope includes only
entries marked for development. An omission count flags records that could not be represented safely. Separate inputs and projects
can produce multiple records for the same package URL. Component references identify entries
in this document. Do not use the number of entries as an installation or advisory count.

Unresolved Python conditions or extras can prevent Audit from including a pinned version.
Look for `marker_unbound` in the input coverage. A known inactive condition excludes that
package without introducing a coverage gap.

Inspect the metadata properties for input digests, unrecognized versions and unavailable
inventories. The composition is marked unknown. A lock or requirement lists versions without
proving which packages are installed or deployed. Unsupported sources, local packages,
conditional dependencies and missing inputs can leave gaps. The export contains no inferred
dependency graph, license attestations, advisory records or proof of a completed repair.
A Maven inventory lists each package that the modules resolve to once for each version. With a
[supplied inventory](running.md#java-inventory-from-the-build), the source is that file, with its SHA-256.
A Yarn inventory lists each registry package in `yarn.lock` once. A git or URL package is
listed with `zazzles:origin` (`git` or `url`) and, for git, `zazzles:commit`, but with no package
URL, because it is no registry release. OSV-Scanner matches it by name and version, or by
commit for git, when it can; its own dependencies are not read. `file:`, `portal:` and `link:`
packages are the application's own source and are left out, as workspace members are; the
registry packages they bring in are listed.

## Regeneration and sharing

Keep the original folder. A full run, external import, raw replay or full-bundle refresh
generates the inventory. [Regenerating HTML offline](saved-audits.md#replay-or-render-without-a-network)
also rebuilds it when the raw bundle passes verification. A findings-only export cannot
reconstruct the inventory and omits the file. Managed replacement clears a stale export.

The public sample inventories come from the audit runs of the samples. They can be
used without the private raw run folders. Review application names, package names, revision,
project paths and input digests before sharing a private inventory.
