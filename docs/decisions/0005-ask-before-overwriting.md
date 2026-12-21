# ADR-0005: Ask before overwriting same-name files

Status: Accepted · 2026-11-30 (dd3fa8c)
Issues/PRs: [#10](../../../../issues/10), [#20](../../../../pull/20)

## Context
A tester uploads an updated Excel every time. The app only detected identical content, so a changed file was committed with autorename and Dropbox silently saved 'name (1).xlsx'. Photos already in Dropbox were reported correctly, which made the Excel behaviour confusing.

## Decision
Before queueing, look in the destination for same-name files of a different size and ask once per batch: Replace (commit mode overwrite; Dropbox keeps the previous version), Keep both, Don't upload, or Cancel. Replace is the default button. Identical content is still skipped silently. The choice is stored per item and shown in the list: Replaced / Uploaded as … / Not uploaded.

## Consequences
Same size but different content does not trigger the dialog and is kept as both (as before); detecting it would need hashing every candidate. If that bites, revisit with hash comparison.
