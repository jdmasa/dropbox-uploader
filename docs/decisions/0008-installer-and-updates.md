# ADR-0008: In-place installer and notify-only update check

Status: Accepted · 2026-10-24 (222afc8)
Issues/PRs: [#8](../../../../issues/8), [#18](../../../../pull/18)

## Context
Users upgrade by downloading a new exe. Uninstall-first is a barrier, killing the app mid-upload is harmful, and testers can't tell what version they have (one stayed on 3.0 across reinstalls). The app is not code-signed, so silent self-update is risky.

## Decision
Custom NSIS installer detects an existing install (says 'updating X to Y', skips the folder page), warns on downgrade, and asks the running app to close like its X button (forced only as last resort). The app checks GitHub Releases once per start and shows a New version button that opens the release page; it never downloads or installs. The version is shown in the account menu (v0.3.2). Tags must be plain vX.Y.Z.

## Consequences
Users still run the installer manually. v0.3.0 has no update check, so those users need a link. Prefer the Setup installer over the portable exe when supporting testers. Settings and queue survive updates.
