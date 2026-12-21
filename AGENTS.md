# AGENTS.md

Guidance for AI agents (and humans) working on **Dropbox Uploader**: a Windows desktop app, written in Go with [Wails v2](https://wails.io) and a plain HTML/CSS/JS frontend, that uploads photos and videos to Dropbox without syncing anything back. User-facing documentation is in [README.md](README.md). Deeper project knowledge is in [docs/](docs/README.md); read it before changing behaviour, because many odd-looking choices were made on purpose.

## Who uses it

Non-technical users (family/small group) on a mix of Windows 7 SP1 to Windows 11, 32- and 64-bit PCs, often with external disks and multi-GB videos. Default UI language is **Catalan**. A small group of beta testers reports problems; their feedback drives the roadmap (see [docs/feedback-log.md](docs/feedback-log.md)). The maintainer is the only developer and communicates with testers.

## Commands

```sh
go test -race ./internal/...          # unit tests (what CI runs)
GOOS=windows go vet ./internal/...    # CI also vets the Windows build
cd frontend && npm install && npm run build   # needed once: main.go embeds frontend/dist
wails dev                              # live-reload dev build
wails build -platform windows/amd64 -ldflags "-X main.dropboxAppKey=KEY"
```

- `frontend/dist` is git-ignored but `//go:embed all:frontend/dist` needs it to exist to compile the root package.
- The Windows build is pure Go and can be cross-built from macOS. **Nothing Windows-specific can be run on the maintainer's Mac**: WebView2, shell thumbnails, the installer and keep-awake are only exercised in CI builds and by testers. Say so plainly in summaries ("not tested on Windows") rather than implying it was verified.
- A real Dropbox login is needed to exercise the UI end to end; agents usually can't. Rely on unit tests and be explicit about what was not run.

## Layout

| Path | Purpose |
|---|---|
| `main.go` | Window options, single-instance lock, crash/log files, `--thumbnail-worker` entry |
| `app.go` | Every method bound to the UI (Wails bindings): login, listing, organise, queue, updates |
| `internal/dbx` | Minimal Dropbox API v2 client (PKCE, listing, upload sessions, batch commit, organise, content hash) |
| `internal/uploader` | Queue, worker pool, chunking, retries, batch finisher, persistence |
| `internal/localfs` | Local listing, thumbnails (Go decoders + Windows shell provider in helper processes) |
| `internal/media` | Serves local files/thumbnails to the window, in Range pieces |
| `internal/update` | GitHub Releases version check |
| `internal/i18n`, `frontend/src/i18n.js` | Go-side texts / all UI texts (ca, es, en) |
| `build/windows/installer/installer.nsi` | Custom NSIS installer (in-place upgrade) |
| `.github/workflows/build.yml` | Test, build 32/64-bit, installer, release on tag |

More detail: [docs/architecture.md](docs/architecture.md).

## Rules that are easy to break

1. **Windows 7 SP1 / 8.1 and 32-bit must keep working.** Builds use the go-legacy-win7 toolchain and the frontend targets Chromium 109. Don't use APIs, CSS or JS newer than that without a fallback, and don't add dependencies that need newer Windows. ([ADR-0004](docs/decisions/0004-windows-7-support.md))
2. **Never hold a whole local file in memory.** Local files reach the window through `internal/media` in pieces of at most 8 MB; Wails buffers entire responses on Windows and multi-GB videos crashed the app. ([ADR-0007](docs/decisions/0007-serve-media-in-8mb-pieces.md))
3. **Third-party decoders must not take the app down.** Shell thumbnails run in helper processes; `goexif` panics are recovered; any panic while serving a preview is recovered. Wrap new decoders the same way. ([ADR-0006](docs/decisions/0006-thumbnails-in-helper-processes.md))
4. **Strings are translated in all three languages.** UI text goes in `frontend/src/i18n.js` (ca, es, en). Go errors returned to the UI are `err.*` keys, not sentences. Go-side dialogs go in `internal/i18n`. Catalan is the default and the reference wording. ([ADR-0009](docs/decisions/0009-i18n-ca-es-en.md))
5. **Same name, different content must ask, never silently rename.** Identical content (Dropbox content hash) is skipped; same name with different size prompts Replace / Keep both / Don't upload. ([ADR-0005](docs/decisions/0005-ask-before-overwriting.md))
6. **Tags are plain `vX.Y.Z`.** CI rejects anything else; the installer, exe properties and update check compare three numbers. Pushing a tag publishes a release.
7. **Log file is opened first** in `main.go`; a GUI app has no valid stderr and `io.MultiWriter` stops at the first failing writer. ([ADR-0010](docs/decisions/0010-diagnostics-files.md))
8. **No secrets in the repo.** The Dropbox App key is public (PKCE, no secret) and injected at build time via `DROPBOX_APP_KEY`. Refresh tokens live only on the user's PC. Never put tester names, emails, or their log contents into issues, commits or docs.
9. **New Dropbox permissions force a reconnect prompt.** If you add a scope, document it in README's setup section and rely on the `missing_scope` flow. ([ADR-0011](docs/decisions/0011-sign-in-and-permissions.md))

## Working agreements

- **Feedback becomes an issue first.** Whenever the maintainer relays new beta-tester feedback (even pasted raw, in Catalan), do this *before* changing code, without waiting to be asked:
  1. Split the message into distinct problems/requests; one GitHub issue each (`gh issue create`), labels `beta-feedback` + `bug` or `enhancement`, milestone = the release it is expected in (create the milestone if missing).
  2. Use the template in `.github/ISSUE_TEMPLATE/beta-feedback.md`: **Source** (date, paraphrased and translated to English; no names, emails, paths with usernames or log contents), **Cause** (after diagnosis), **Fix**, **How to verify**.
  3. If the cause is not yet known, open it anyway and say "Under investigation"; update the body when diagnosed.
  4. Add a row to [docs/feedback-log.md](docs/feedback-log.md).
  5. The fix PR says `Closes #N`; after release, link the release in the issue and append "Issues and pull requests" to the release notes.
  Issues are in the public repo: write them accordingly.
- **Branch and PR for changes**, with `Closes #N` in the PR body, so issues close on merge. History before v0.3.3 was committed straight to `main`; issues #1-#15 and closed PRs #16-#21 were added retroactively ([ADR-0012](docs/decisions/0012-issue-pr-release-traceability.md)).
- **Don't push, tag or publish without being asked.** Pushing a tag ships to users. Ask first, and say what will happen.
- Commit messages: a short summary line, then bullets explaining the *why* (cause and fix). Look at `git log` for the style.
- After a release, append "Issues and pull requests" to the release notes and update [docs/feedback-log.md](docs/feedback-log.md) and any affected ADR.
- Update README for user-visible behaviour, and docs/ for decisions. Don't duplicate README content in docs/.
- Tester-facing replies are written in **Catalan**, short and non-technical; ask the tester for `crash.txt` and `log.txt` (account menu → *Open log folder*) when diagnosing.
