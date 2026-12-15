# 04 — Flow page

Parent: [Source remediation workflow](README.md). Content of `docs/source-remediation-flow.md`, slice 4. One page in
owner voice, about 250 lines. It is the only user page that describes the loop; it links to tool pages for every command
detail and repeats none. `docs/automation.md` links here for remediation and holds CI and schedules.

## 1. Sections and what each must say

| Section | Must say |
| --- | --- |
| **What you get** | Audit finds vulnerable dependencies; Code Scan finds weaknesses in your source on the entry kinds it supports; Remediation Skills let your coding agent repair both in draft pull requests that you review and merge. Nothing merges without you |
| **What it costs** (first section of the owner's part) | Your coding agent's own usage is the main cost and Zazzles does not measure it. Judged scans add decision-model requests; the page shows measured figures (section 2) and says they depend on the application. The workflow sets no limit on judged requests, because a limit leaves findings unjudged. Cost follows the number of entries scanned and how often; the provider's own spending limit is the place for a money limit. Audit makes no decision-model calls |
| **Where your results are** | The scan report's HTML in the run folder; `REPORT.md` in the review log directory at the private place your workflow settings name; the drafts on your host |
| **How to merge a stack** | Merge with merge commits, branch by branch, starting with the shared-code draft whose base is your integration branch. After each merge, retarget the next draft's base to the integration branch. A squash merge makes the agent merge the integration branch into the drafts above it. Never force-push |
| **The loop** | The steps of [02 §2](02-the-loop.md#2-steps) in owner voice: who does each and what you see after it. The scan and binding run in a full clone (02 §3); agents may use worktrees |
| **Rules nobody can switch off** | [02 §8](02-the-loop.md#8-rules-a-team-cannot-change), in plain words |
| **Install once** | Install into the application; commit `.zazzles/standards/`, `.zazzles/specs/`, `settings.yaml` and `policies/`; keep `runs/` private. Link: `docs/agent/installing.md` |
| **Decide before the first run** | Fill `remediation-workflow.md` (where the log lives first) and `project-preferences.md`, or accept the defaults. Which entries the scanner does not enter, and that a clean report says nothing about them |
| **Read the scan report** | Statuses, why a confirmed finding can still be safe, and the Shared code section with its sentences: sharing is not proof that one repair is enough; middleware is not listed until 06c. Link: `docs/scan/interpreting-results.md` |
| **Read the review log** | The sections of `REPORT.md` ([04 §4.6](../../scan/remediation-strategies/04-attempt-limit-and-review-log.md#46-what-the-owner-reads)) in plain words; read questions first, then gave up, then earlier items not in this report |
| **Answer questions** | Each question has what happens now, up to three options and a recommendation. Answer with `review answer` in your own words and one decision: `change`, `leave`, `more_attempts`; or ask your agent to enter exactly your words. An agent never answers for you. `leave` keeps the finding in every report. Only your answer adds attempts beyond three |
| **Every week** | Read the scheduled results; read `REPORT.md`; answer questions; merge or close drafts; start the next run. A new scanner build or model can report differently on unchanged code |
| **When something goes wrong** | A judged scan that stops exits 1 and keeps what it judged; no other provider is tried. A draft that breaks something: revert it with a new commit; the log keeps the attempts. No log where one should be: the lead stops and asks you; restore it, never start a new one. An agent that keeps changing safe code: the attempt limit stops it |
| **What your team can change** | The settings of [03](03-team-settings.md), and that the order of work and the attempt limit are not among them |

## 2. Cost figures the page may use

Decision-model requests of one full judged scan, build `38642830`, `gpt-6-luna`, 2026-12-15, read from each run's
judgment line on stderr (`transport_attempts`). The page names languages, not applications, and quotes no price.

| Application language | Requests |
| --- | ---: |
| JavaScript (Next.js) | 168 |
| PHP | 254 |
| Python (Flask) | 61 |
| JavaScript (Express) | 18 |

## 3. Not in the page

Agent model choice, pilot evaluation, sample names, the signed dependency controller's internals, CI and schedules
(`docs/automation.md`), and anything about improving Zazzles itself.
