# Explain Code Scan evidence to reviewers and coding agents

## Scope and rationale

The [rescan verification contract](08-rescan-verification.md) describes how to
follow each caller through a repair. A reader starting from the project
introduction also needs to know what to save, what an agent can retrieve
and when a finding stays open. Explain those decisions in the project README,
the documentation indexes, the technical overview, the Scan usage and
interpretation guides, the Agent guides and one saved-evidence benchmark.

Keep detection, report formats, the controller, sample artifacts and
authorization unchanged. The benchmark describes measured local I/O.
Actual model charges depend on which evidence a caller sends to a provider.

## Acceptance and checks

1. A reader can follow the [project introduction](../../../../README.md#code-scan)
   to the saved evidence workflow. It explains static analysis, optional
   judgment and the scope of each read-only command. The five-endpoint
   example keeps the three excluded callers unresolved and identifies
   the coverage and behavior evidence needed to verify a repair.
2. The [Agent guide](../../../../docs/agent/code-scan-evidence.md#navigate-and-query-privately)
   supports focused retrieval by entry, caller and finding. Preserve the
   native report, manifest and independent records. Explain why grouped
   callers and entries with no recorded uses still need review.
   Exercise the offline GraphQL example. Check one selected resolver and
   preserve the distinction between file scope, entry selection, binding
   and full integrated verification.
3. The [benchmark](../../../../docs/scan/saved-evidence-benchmark.md) distinguishes
   measured bytes from model usage. Check reported values against the saved
   replay, including startup, preparation, repeated reads and scope checks.
   Distinguish the experimental index from the available commands.
4. Check the parent-relative file list and Markdown diff, lint the specifications
   and changed documents, resolve links and anchors, and check the examples
   against the reviewed CLI. Restrict changes to this contract and user docs.

## Implementation and review change log

The owner requested focused lookup and caller verification in the public
summary. Keep the measured results in a single guide so readers can check
the cost rationale and limitations together. Recheck the links and the
reported measurements when the guide changes.
