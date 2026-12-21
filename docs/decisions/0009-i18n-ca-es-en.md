# ADR-0009: Catalan default, Spanish and English

Status: Accepted · 2026-10-09 (8f06dab)
Issues/PRs: [#1](../../../../issues/1)

## Context
Users are mostly Catalan speakers; some prefer Spanish.

## Decision
All UI text is in frontend/src/i18n.js with a language selector (choice remembered). Go returns err.* keys that the UI translates; Go-side dialogs, notification and the sign-in page use internal/i18n. The installer follows the Windows language. Catalan is the default and reference wording.

## Consequences
Any new string needs all three languages. Never return human sentences from Go to the UI.
