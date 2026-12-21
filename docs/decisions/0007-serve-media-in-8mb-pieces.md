# ADR-0007: Serve local media in pieces of at most 8 MB

Status: Accepted · 2026-12-02 (1e2500e)
Issues/PRs: [#12](../../../../issues/12), [#21](../../../../pull/21)

## Context
Videos without a Windows thumbnail get a <video> preview. WebView2 asks for 'bytes=0-'; Wails on Windows holds the whole response in memory, so multi-GB .mpg files ran the app (or the window process) out of memory. It affected 0.3.0 as well as 0.3.1.

## Decision
internal/media answers Range requests with at most 8 MB and a correct Content-Range; players request subsequent pieces themselves.

## Consequences
Bounded memory regardless of file size. Test covers a large-file range. Never return a whole local file from the asset handler. Still to confirm on Windows with the tester's real videos.
