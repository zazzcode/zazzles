# Remediation strategy

The [workflow architecture](../../docs/agent/how-it-works.md) defines how a coding
agent selects strategies and verifies dependency repairs. The [implementation contracts](../specifications/agent/README.md)
cover evidence, approval and delivery. Extend the workflow to additional finding sources
only when the adapter can preserve original identity and verify the final revision.
