# ADR-0001: Go + Wails + WebView2

Status: Accepted · 2026-10-08 (9691ed7)
Issues/PRs: -

## Context
Users want a simple Windows app that uploads photos/videos without syncing. The official client syncs everything; the website times out on big videos.

## Decision
Write a native desktop app in Go with Wails v2 and a plain HTML/CSS/JS UI. No local web server; no frameworks. Pure-Go Windows build so it can be cross-compiled from macOS.

## Consequences
Small single exe, easy CI. WebView2 is required (the installer provides it). The UI runs in Chromium, so frontend features are limited by the oldest supported WebView2 (ADR-0004). Windows-only code needs *_other.go stubs to keep tests running on macOS/Linux.
