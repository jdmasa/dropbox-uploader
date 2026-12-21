# ADR-0003: Upload sessions, 8 MB chunks, batch commit

Status: Accepted · 2026-10-08
Issues/PRs: -

## Context
Large videos time out in the browser; Dropbox returns too_many_write_operations when many files commit separately.

## Decision
Every file uses an upload session in 8 MB chunks with exponential-backoff retries (honouring Retry-After), offset correction, resume points persisted in queue.json, and commits via finish_batch_v2 in batches. Identical files are skipped by Dropbox content hash. Original modified time is preserved.

## Consequences
Resumable across restarts. Slightly more complex commit step (a finisher goroutine). Tests shrink ChunkSize to exercise it.
