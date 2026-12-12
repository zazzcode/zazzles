# Contribute to Remediation Skills

Use the Go version in [go.mod](../../go.mod), Git, and a POSIX shell on macOS
or Linux. Run commands from the repository root. The
[repository contributor guide](../contributing.md) covers shared checks.

## Find the implementation

| Area | Responsibilities |
|---|---|
| [Command](../../agent/cmd/remediate/) and [CLI](../../agent/cli/) | Decode requests, bind evidence to the local run, and route actions through the controller. |
| [Intake](../../agent/internal/intake/) | Inventory committed Git inputs, qualify Audit scope coverage, and keep precise association IDs and strategy facts. |
| [Comparison](../../agent/internal/comparison/) | Read the public Audit comparison stream, index relationships, split on confirmed overflow, and reconcile every target. |
| [Control](../../agent/internal/control/) | Replay signed transitions, authorize private-ref promotion, reconcile interrupted work, and check local and draft evidence. |
| [Installer](../../agent/install/) and [skill](../../agent/assets/remediate/) | Build and verify tools, manage the target installation, and give the coding agent focused operational guidance. |

Keep workflow policy and evidence mechanics deterministic in Go. Put judgment
guidance in the skill's focused references. Use the public Audit CLI boundary
for replay and comparison. Keep source-specific identity and evidence in its
adapter and preserve the exact association set through every comparison.
The [architecture guide](how-it-works.md) describes the current contracts.

## Run focused checks

```sh
go test -race ./agent/...
go vet ./agent/...
go test ./agent/cli -run '^TestSignedAuditJourney$' -count=1
go run ./tools/mdlint -all docs/agent
go run ./tools/mdlint -all agent
sh -n agent/install/install.sh
sh -n agent/install/launcher.sh
```

`TestSignedAuditJourney` uses real local Git and the public Audit CLI with a
synthetic offline detector, frozen feed, and behavior observations. It covers
the signed plan, private reference, independent verification, and integrated
completion without provider credentials. Use temporary repositories and
deterministic fixtures for boundary tests. Check that rejected requests leave
the state and effects intact. Include stale heads or captures, incomplete
scope, overlapping paths, changed candidates, and unsuccessful negative
controls when changing those boundaries.

When changing comparison, verify the same exact union under permuted inputs,
shared children, duplicate or missing targets, stale pins, and a failing
child. Record descriptive and qualified outcomes separately. For installer or
documentation changes, exercise the installed command from a fresh target
with the source checkout absent from its runtime inputs. Keep any local
captures, private keys, and application evidence out of committed fixtures.

To run the signed journey through the target launcher, use a new disposable
target and the trusted source checkout as the test driver. The launcher runs
in fresh processes with the target as home and a minimal system path.

```sh
target=$(mktemp -d)
agent/install/install.sh install --target "$target"
agent/install/install.sh verify --target "$target"
go test ./agent/cli -count=1 -run '^TestSignedAuditJourney$' -args \
  -installed-tool "$target/.zazzles/bin/remediate"
agent/install/install.sh remove --target "$target"
```

Measure the cost of validating a shared 1,000-finding proposal independently
of Audit and Git I/O with this benchmark. Compare allocation totals and elapsed
time on the same machine.

```sh
go test ./agent/internal/control -run '^$' -bench '^BenchmarkSharedProposal$' -benchmem
```
