# ADR-0012: Issues, PRs and releases stay linked

Status: Accepted · 2026-12-21
Issues/PRs: #1 to #21

## Context
Until v0.3.3 work went straight to main with no issues or PRs, so tester feedback and its effect on the code lived only in chat history.

## Decision
Every tester report becomes a GitHub issue (beta-feedback label, template, milestone per release). Changes go through a PR with Closes #N. Release notes list issues and PRs. History was backfilled: issues #1-#15, closed 'retrospective' PRs #16-#21 (opened from temporary branches, not merged, branches deleted), milestones v0.2.0-v0.3.3, release notes updated. docs/feedback-log.md is the index.

## Consequences
Retrospective issue text for the October focus group is reconstructed from commit messages, not original wording. Closed retrospective PRs do not auto-close issues; they were closed manually.
