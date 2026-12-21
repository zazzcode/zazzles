# Audit 21 — CycloneDX inventory

**Owner request · December 20, 2026.** Ship a standard machine-readable SBOM beside
the Zazzles evidence and recommendations. Preserve the enhanced files and Agent contract.
Use the [CycloneDX 1.7 JSON reference](https://cyclonedx.org/docs/1.7/json/) and
[ECMA-424](https://ecma-international.org/publications-and-standards/standards/ecma-424/).

| Branch | Parent | Estimated files | Acceptance |
| --- | --- | ---: | --- |
| audit-cyclonedx | audit-report-samples | 12–20 | Produce a deterministic inventory in the staged output. Test schema interoperability, complete bundle replay, absence of inputs and replacement. |
| audit-decision-guidance | audit-cyclonedx | 16–23 | Distinguish an inconclusive search from an unavailable fix. Verify report language against saved assessments. |
| audit-example-catalog | audit-decision-guidance | 24–40 | Publish inventories for seven applications and align the user guides, Pages and example links with available evidence. |

## Contract

1. Write `sbom.cdx.json` as a managed file on full bundle publication, including raw
   replay and refresh. Reconstruct it offline on report generation from validated raw evidence.
   A findings-only export cannot establish an inventory. Withhold the SBOM and avoid stale files.
2. Include the application, source identity and versioned packages regardless of advisory status.
   Use the captured npm and pnpm inventories, Composer packages and Python inputs. Honor the
   requested scope, exclude skipped projects and preserve distinct projects and versions.
   Label unresolved coverage. Never claim installation, full graph coverage or a clean result
   from a manifest. No registry, provider or additional target reads on replay.
3. Sort deterministically, emit unique component references and ecosystem package URLs,
   and omit credentials, raw paths outside the project, commands, advisories and remediation
   details. Keep evidence, recommendations, decisions and verified digests in Zazzles files.
4. Check JSON with the official schema, compare full-run and replay bytes, and include
   a non-affected component. Verify replacement, incomplete inputs and unsupported ecosystems.
   Confirm that generated examples state their source revision and inventory limits.
5. Keep the public catalog focused on Juice Shop, vuln-nextjs, VulnerableSymfony,
   ThreatByte, Capital, DVWA and Damn Vulnerable GraphQL Application. Link existing results
   only. Inventory coverage and availability of an Audit or Scan report are independent.
   Link project names to their home repositories. Keep pinned source links separate.
   Every inventory has a script-free HTML view generated from the public SBOM. Clearly
   disclose absent Audit evidence. Preserve historical files and internal fixtures
   for existing links and tests.

## Implementation and verification

The inventory writer uses the existing lock and pin readers and the captured Composer package
lists. It runs inside the staged publication and never reads HTML or reclassifies a finding.
The initial CLI test failed on the absent SBOM. The new tests cover deterministic output,
production and development filtering, Composer branch versions, omitted records, scoped package URLs, duplicate records, missing inventories, byte-identical
replay, offline regeneration and stale-file removal. Audit, Agent intake, control, comparison
and CLI tests and Go vet passed. The seven example inventories passed the official
[JSON Schema](https://github.com/CycloneDX/specification/blob/1.7/schema/bom-1.7.schema.json)
using a local Draft 7 validator. Retain the explicit unknown composition until graph completeness
can be established independently.
