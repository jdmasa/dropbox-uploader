# ADR-0011: Sign-out revokes the token; reconnect on missing scope

Status: Accepted · 2026-10-24, 2026-12-02
Issues/PRs: [#3](../../../../issues/3), [#15](../../../../issues/15)

## Context
Adding sharing scopes made old tokens fail with 401 missing_scope, which looked like being logged out. Separately, Disconnect only forgot the token locally, so the next sign-in reused the Dropbox browser session without asking for credentials.

## Decision
On missing_scope ask once to reconnect. Disconnect calls auth/token/revoke, and the next authorization passes force_reauthentication=true.

## Consequences
Any new scope needs README and Dropbox console updates and results in a one-time reconnect for existing users.
