# ADR-0004: Support Windows 7 SP1 / 8.1 and 32-bit

Status: Accepted · 2026-10-09 (8f06dab)
Issues/PRs: [#1](../../../../issues/1), [#16](../../../../pull/16)

## Context
Target users still have old PCs. Official Go dropped Windows 7/8/8.1 in 1.21; WebView2 stops at version 109 on those systems.

## Decision
Build with the go-legacy-win7 toolchain (pinned in build.yml as LEGACY_GO), ship a 32-bit build, target Chromium 109 in Vite, and degrade gracefully: no Explorer drag-and-drop on WebView2 < 113, no toasts before Windows 10, HEIC shows an icon without a codec. Windows 8.0 is not supported.

## Consequences
Every new frontend feature and dependency must be checked against Chromium 109. CI depends on a third-party Go fork; bump LEGACY_GO deliberately. The 32-bit shell thumbnail call needed a SIZE argument fix.
