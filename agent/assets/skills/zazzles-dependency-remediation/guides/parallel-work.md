# Parallel work and checkouts

Use this when planning lanes and concurrency, and again when starting agents. Roles and model
choice are in `guides/roles.md`.

- **Parallel readers.** Investigators, spec reviewers, PR reviewers and the closeout reviewer
  change nothing in the target. Start as many as the tool allows, one per group or item, each with
  its own directory and result file. Specification drafting and isolated previews on disposable
  copies may overlap too.
- **Serial implementation.** Items run one at a time on the integration branch in apply order, one
  implementer per checkout. A committer may choose separate checkouts at plan approval; they share nothing the
  plan does not name.
- **Resource lanes.** Heavy checks run one browser or integration suite at a time across the host,
  enforced with a lock, and with a cap on concurrent installs. Record container resource use with
  each heavy lane. Harness scripts take their container prefix and image from environment
  variables, and teardown removes volumes.
- **Say it in the plan.** The integration section's "May run concurrently" table lists which
  gates, investigations, specification drafts and reviews may overlap, each lane's scope, whether
  extra checkouts are allowed and what they share, and any cap on concurrent agents.
- **Shared files.** Under the serial model two items editing one file in order is no conflict; each
  owns its own statements and later items see the result on the integration head. Name one owning
  item per hand-edited file only for work that runs concurrently.
