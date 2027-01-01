# Mockups of the Code Scan remediation plan

Draft mockups illustrating the proposed Code Scan Remediation Plan page before work starts (Stage 1) and mid-flight
after a Wave 1 targeted rescan updates progress in place (Stage 2). Both pages reuse the styling, header, summary
cards, flowchart path, and amber **Decision required** disclosures from the
[remediation plan page standard](../../../../standards/remediation-plan-page.md) and add Code Scan's tiered waves,
uniform 2-PR spec/fix workflow, per-item disposition table, and live progress JSON.

Open either page directly in a browser: each is a single offline file with no network requests.

| Page | What it shows | Its data | Used by |
|---|---|---|---|
| [Tiered plan: maple-shop (before work)](tiered-plan-maple-shop.html) | Stage 1 plan with embedded `remediation-work` JSON, 4 recommended remediation phases (**Phase 1 Foundation**: Tier 0 Settings + Tier 1 Middleware & shared code including a registered `function` entry and promoted `/admin/*` candidate → Phase 1 merge & rescan checkpoint → **Phase 2 High-Risk Ingress & Browser**: HTTP, GraphQL, gRPC, Client/Browser → **Phase 3 Poor Practice Only** → **Phase 4 Review-Only "Look closer"**), interactive checkboxes with copyable Agent prompt bar, and open decisions tracker | Synthetic (`maple-shop` is made up) | [Proposal](../../../../proposals/code-scan-remediation-plan.md), [Slice 03](../03-plan-html-page.md) |
| [Tiered plan: maple-shop (in progress)](tiered-plan-maple-shop-in-progress.html) | Stage 2 live progress on the **same** plan updated in place from `remediation-work.json`: Phase 1 Units 1 & 2 merged and verified, `rescan-01` marking stacked Unit 6 (`GET /orders/:id`) as **Cleared by rescan**, Unit 5 (`POST /login`) awaiting spec approval with spec-time decisions synced to **Decision required** and an inline Finding & Review disposition table (`Confirmed → Repair`, `Disproved → No change`, and `F-02` set to **Defer**), Unit 7 (`GraphQL updateProfile`) with fix PR ready, and the combined open/decided Decisions log | Synthetic (`maple-shop`, PR numbers, spec paths, decisions and rescan outcomes are made up) | [Proposal](../../../../proposals/code-scan-remediation-plan.md), [Slice 02](../02-work-record-and-cli.md), [Slice 03](../03-plan-html-page.md), [Slice 04](../04-spec-gate-workflow-and-skills.md) |

When an approved version replaces a draft, replace the file and keep its name. A mockup MUST state in its opening
banner what is synthetic and MUST NOT contain local home paths, private names, or secrets.
