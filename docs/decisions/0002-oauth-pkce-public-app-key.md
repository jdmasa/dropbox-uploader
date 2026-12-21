# ADR-0002: OAuth PKCE with a public app key

Status: Accepted · 2026-10-08
Issues/PRs: -

## Context
The app is distributed to end users; a client secret can't be kept secret.

## Decision
Use OAuth 2 authorization-code flow with PKCE, loopback redirect http://localhost:53682/callback. The Dropbox App key is public and is injected at build time (-X main.dropboxAppKey, from the DROPBOX_APP_KEY repo variable) or pasted once on first run. Dropbox app status stays 'Development' (up to 500 users).

## Consequences
No secret to leak. Port 53682 must be free during sign-in. The refresh token is stored in %APPDATA%\DropboxUploader\config.json.
