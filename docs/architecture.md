# Architecture

## Overview

A Wails v2 desktop app: Go backend, WebView2 window, plain JS frontend (Vite build, Chromium 109 target). No browser and no local web server, except a temporary localhost port (53682) during the one-time Dropbox sign-in.

```
frontend (JS) ──Wails bindings──> app.go ──> internal/dbx      (Dropbox API)
      ▲                              │──> internal/uploader  (queue + workers)
      │ events (progress)            │──> internal/localfs   (listing, thumbnails)
      └── asset requests ──> internal/media (files/thumbnails in ≤8 MB pieces)
```

`app.go` is the only thing the UI calls. It holds the Dropbox client, the queue and config, and translates errors into `err.*` keys.

## Upload flow

1. The user selects local files/folders and a Dropbox destination.
2. `FindConflicts` lists the destination and compares same-name files by size. If any differ, the UI asks once for the batch: replace / keep both / skip (ADR-0005). The answer is passed to `Enqueue(paths, dest, onConflict)` and stored per item.
3. The queue (`internal/uploader`) runs 1-8 workers (default 4). Each file uses a Dropbox **upload session** in 8 MB chunks; every chunk retries with exponential backoff (1 s … 60 s, 8 attempts) and honours `Retry-After`. Wrong-offset errors are corrected automatically.
4. Before uploading, the file's Dropbox **content hash** is compared with the remote file's; identical files are marked skipped.
5. Finished sessions are committed in batches with `upload_session/finish_batch_v2` (avoids `too_many_write_operations`). Replace uses commit mode `overwrite`; keep-both uses autorename. The file's modified time is preserved.
6. Reads from the local file are retried for ~2 minutes, reopening the file, for stalled external disks.
7. The queue is persisted to `queue.json` with resume points, so uploads continue after a restart. The PC is kept awake while uploading; a notification is shown when done (Windows 10+).

## Dropbox panel

Listing, create folder, move/copy and delete (batch jobs polled until complete via `runBatch`; delete needs no extra scope, `files.content.write` covers it), rename and share links (`sharing.*` scopes) are in `internal/dbx/organize.go` and the matching `app.go` methods. Grid/list mode is stored separately per panel in config.

## Previews and media serving

- JPEG/PNG/GIF/WebP are decoded in Go with EXIF rotation (`goexif`, panics recovered).
- HEIC, RAW and video thumbnails come from the Windows shell thumbnail provider, executed in helper processes (`DropboxUploader.exe --thumbnail-worker`), with a timeout, so a crashing codec only loses that thumbnail.
- Videos without a thumbnail get a `<video>` preview. `internal/media` serves local files through Wails' asset handler and always answers Range requests with at most 8 MB.
- Thumbnails are cached in `%LOCALAPPDATA%\DropboxUploader\thumbs\`.

## Sign-in

OAuth 2 PKCE with a loopback redirect `http://localhost:53682/callback`; refresh token stored in `config.json`. Disconnect revokes the token at Dropbox and the next sign-in sends `force_reauthentication=true`. A `401 missing_scope` triggers a one-time reconnect prompt.

## Install, update, release

- Custom NSIS installer (`build/windows/installer/installer.nsi`): picks 32/64-bit, installs WebView2 if missing, detects an existing install and upgrades in place, closes the running app gracefully via its window class name.
- The app checks GitHub Releases once per start and shows a **New version** button that opens the release page. It never downloads or installs by itself.
- Pushing tag `vX.Y.Z` runs CI: tests, vet, build x64+x86 with go-legacy-win7, installer, SHA256SUMS, GitHub Release.

## Files on the user's PC

See README "Files on the user's PC". Settings and queue survive updates and uninstalls.

## Platform notes

Windows-only code lives in `*_windows.go` files with `*_other.go` stubs so the project builds and tests on macOS/Linux. On Windows < 10 drag-and-drop from Explorer (WebView2 < 113) and toasts are disabled.
