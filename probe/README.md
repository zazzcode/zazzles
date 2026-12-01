# Endpoint Probe

[Zazzles modules](../README.md#modules) · [Endpoint Probe user docs](../docs/probe/README.md)

**Status:** in work. This directory will hold **Endpoint Probe**, read-only checks of the externally
visible security settings of endpoints you own or are authorized to test. It starts with TLS
versions and configuration, expired certificates and certificate trust-chain problems, and reports
the endpoint, the observed evidence and how to fix and verify each issue. Later checks can cover
other settings, such as HTTP security configuration.

A coding agent with [Remediation Skills](../agent/README.md) can fix its findings like those of any
other module. [What Endpoint Probe will do](../README.md#endpoint-probe)
