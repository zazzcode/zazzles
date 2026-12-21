# CI/CD reports

[Documentation index](../README.md) · [Running scans](running-scans.md)

For what to run on pull requests and on a schedule, keeping reports private and the cost of
judged scans, see [Run in CI or on a schedule](../automation.md). In a public repository, never
upload these reports as artifacts: anyone can read them there.

A report lists known vulnerabilities that are not fixed yet, with the exact file and line. Keep
artifacts short-lived, let only your team open them, and never commit them back to the repository.
[Where to keep scan results](running-scans.md#run)

## CI/CD artifacts

Set `SCAN_FINDINGS_DIR` to a runner-local output root or pass `--output-dir`. Configure a
decision-provider key in the CI secret store and select that provider with `--judge`. A judged scan retries
transient provider failures and exits 0 when it runs to the end, even if some assessments are
incomplete. It exits 1 only when the decision-model account fails or the model stops responding,
after writing the available bundle; an earlier setup/parse failure may produce no bundle. See
[judged-scan reliability](decision-models.md#judged-scan-reliability). Upload artifacts even after a failed scan. This example assumes the scanner binary has been
built and the target is checked out at `target/` with its entry file at `server.ts`:

```yaml
- name: Scan target
  env:
    SCAN_FINDINGS_DIR: ${{ runner.temp }}/scan-findings
    GEMINI_API_KEY: ${{ secrets.GEMINI_API_KEY }}
    JUDGE_DECISION_MODEL: gemini-decision-1
  run: ./bin/scan --analyze --judge gemini --entry server.ts target

# Nothing checks that the repository is private. Set ZAZZLES_PRIVATE_ARTIFACTS only in a private repository.
- name: Save scan reports (private repositories only)
  if: ${{ always() && vars.ZAZZLES_PRIVATE_ARTIFACTS == 'true' }}
  uses: actions/upload-artifact@v7
  with:
    name: scan-findings-${{ github.run_id }}-${{ github.run_attempt }}
    path: ${{ runner.temp }}/scan-findings/
    if-no-files-found: warn
    retention-days: 7
```

For OpenAI, use the `OPENAI_API_KEY` secret, `JUDGE_DECISION_MODEL=gpt-6-luna`,
and `--judge openai`. Evidence-only development jobs can omit `--judge` to avoid paid requests.
Those jobs leave semantic assessments unrun. [Provider setup](decision-models.md#credentials-and-local-environment)

Download the artifact to open the HTML locally and retain JSON for agent analysis. Uploading an
artifact does not automatically import SARIF into a code-scanning service; use that service's SARIF
ingestion step separately when enabled. A job that fails on SARIF errors now fails on confirmed
vulnerabilities and confirmed data exposures ([levels](running-scans.md#sarif-output)). Review artifact access/retention because reports contain
source excerpts. Exit codes distinguish a completed run from a stopped judge. Finding severity
does not currently gate CI. See GitHub's
[artifact guide](https://docs.github.com/en/actions/tutorials/store-and-share-data) and
[upload action](https://github.com/actions/upload-artifact) for supported runner/edition requirements.

## Retain inputs for change verification

If a separate CI job reviews changes with `remediate scan-verify`, retain the
last reviewed base, fresh candidate bundle, exact execution pins and independent
review evidence in operator-managed private storage. Keep job records separate
from report artifacts so a copied report or a second rendering cannot substitute
for a fresh execution. Provide comparable requested scope and completed coverage.
A verification exit of 2 identifies in-mode work or holds. Exit 1 identifies an
invalid invocation and leaves stdout empty. Use the receipt to distinguish
existing debt, new work and coverage gaps. A new actionable caller,
increased exposure or lost protection holds the change check even when a
residual is accepted. Keep scanner job status, regression
review and signed remediation acceptance in their owning workflows.
[Change verification example](../agent/code-scan-evidence.md#change-against-the-last-reviewed-base)
