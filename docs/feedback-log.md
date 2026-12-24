# Feedback log

Every tester report, in order, mapped to GitHub. Add a row for each new report (see AGENTS.md → Working agreements). Tester identities are never recorded.

| Date | Report (paraphrased) | Issue | PR | Release |
|---|---|---|---|---|
| before v0.2.0 | Needs Catalan/Spanish/English and to run on old Windows PCs | [#1](../../../issues/1) | [#16](../../../pull/16) | v0.2.0, v0.2.1 |
| Oct 2026 (focus group; wording not preserved) | Organise Dropbox in-app: select, move/copy, rename, share link | [#2](../../../issues/2) | [#17](../../../pull/17) | v0.3.0 |
| | Reconnect prompt when a permission is missing | [#3](../../../issues/3) | #17 | v0.3.0 |
| | Codec crashes/hangs close the app | [#4](../../../issues/4) | #17 | v0.3.0 |
| | Crash reports; untranslated WebView2 dialogs | [#5](../../../issues/5) | #17 | v0.3.0 |
| | External disk stalls make uploads fail | [#6](../../../issues/6) | #17 | v0.3.0 |
| | New-folder dialog unclear about destination | [#7](../../../issues/7) | #17 | v0.3.0 |
| Oct 2026 | Updating should not need an uninstall; know when a new version exists | [#8](../../../issues/8) | [#18](../../../pull/18) | v0.3.0 |
| Oct 2026 | Grid/list toggle on the Dropbox panel | [#9](../../../issues/9) | [#19](../../../pull/19) | v0.3.1 |
| 2026-11-30 | Updated Excel saved as "(1)" with no warning | [#10](../../../issues/10) | [#20](../../../pull/20) | v0.3.2 |
| 2026-11-30 / 12-02 | "Stays at 3.0" after reinstall; can't tell the version | [#11](../../../issues/11) | #20 | v0.3.2 |
| 2026-11-30 | 0.3.1 "unstable" (large-video out-of-memory) | [#12](../../../issues/12) | [#21](../../../pull/21) | v0.3.3 |
| 2026-11-30 | App sometimes closes (EXIF panic) | [#13](../../../issues/13) | #21 | v0.3.3 |
| 2026-12-02 | `log.txt` empty, could not attach | [#14](../../../issues/14) | #21 | v0.3.3 |
| 2026-12-02 | Disconnect then reopen: no password asked | [#15](../../../issues/15) | #21 | v0.3.3 |
| 2026-12-21 | USB drives only appear after restart; .mpg missing from file picker and no thumbnail; disconnect reported not working | [#23](../../../issues/23) | [#24](../../../pull/24) | v0.3.4 |
| 2026-12-24 | Request: delete files/folders from Dropbox inside the app | [#26](../../../issues/26) | [#27](../../../pull/27) | v0.3.5 |

## Still to confirm with the tester

- v0.3.3 on the folder of large `.mpg` videos (untested on Windows when released). Next report: `.mpg` no longer crashes but has no thumbnail (no MPEG-2 codec on Windows 10/11).
- Whether "disconnect doesn't work" ([#23](../../../issues/23)) was a frozen window caused by `.mpg` previews; no code defect was found.
- The tester was on v0.3.0 (no update check): they need the Setup installer link manually.
