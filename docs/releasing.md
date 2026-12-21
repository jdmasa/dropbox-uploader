# Releasing

1. All fixes merged to `main`; `go test -race ./internal/...` passes; issues referenced in PRs.
2. Tag a plain `vX.Y.Z` (patch for fixes, minor for features) and push **only when the maintainer says so**; the tag publishes to users.
   ```sh
   git tag vX.Y.Z && git push origin main vX.Y.Z
   ```
3. CI builds Setup + portable 32/64-bit + SHA256SUMS and publishes the release.
4. Append to the release notes: `## Issues and pull requests` with issue and PR numbers; close the milestone; close issues with a link to the release.
5. Update [feedback-log.md](feedback-log.md).
6. Tell the maintainer what remains untested on Windows, and give them the release link for the tester.
