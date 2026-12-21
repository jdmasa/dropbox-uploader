# ADR-0010: Diagnostic files

Status: Accepted · 2026-10-24, 2026-12-02
Issues/PRs: [#5](../../../../issues/5), [#14](../../../../issues/14)

## Context
Testers can't run a debugger. We could not diagnose crashes, and log.txt stayed empty because MultiWriter stopped at the invalid stderr of the GUI app.

## Decision
Write crash.txt (Go crash output via debug.SetCrashOutput, with a start line per launch), log.txt (rotated, file written first), and wails.log. The account menu has Open log folder. The README lists them.

## Consequences
Support starts with these three files (see support-playbook.md). Logs must never contain tokens.
