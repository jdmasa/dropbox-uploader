# Support playbook

1. **Ask the version.** Account menu shows it (since v0.3.2). v0.3.0 has no update check; send the Setup installer link. Prefer the installer over the portable exe: it upgrades in place, so two copies can't coexist.
2. **Ask for the logs** (account menu → *Open log folder*): `crash.txt`, `log.txt`, `wails.log`. Before v0.3.3 `log.txt` was always empty.
3. **Read them:**
   - `crash.txt`: Go crash/panic with stack. "out of memory" with a `<video>`/media frame points to media serving; a panic inside `goexif` points to a malformed JPEG.
   - `wails.log`: WebView2 layer; "Not enough storage" means the window process ran out of memory.
   - `log.txt`: app events, upload retries, API errors.
4. **Open an issue** (template: beta-feedback) before fixing; record in [feedback-log.md](feedback-log.md).
5. **Reply to the tester in Catalan**, short, no jargon, with the release link and what to try.

## Known behaviours (not bugs)

- Windows 7/8.1: no drag-in from Explorer, no completion toast, HEIC shows an icon without a HEIF codec.
- "Windows protected your PC": the app is not code-signed; More info → Run anyway.
- Same-name file with different content: the app asks; identical content is skipped silently ("Already in Dropbox").
