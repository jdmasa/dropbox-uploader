# ADR-0006: Shell thumbnails in helper processes; recover panics

Status: Accepted · 2026-10-24 (01e6269), 2026-12-02 (1e2500e)
Issues/PRs: [#4](../../../../issues/4), [#13](../../../../issues/13)

## Context
HEIC/RAW/video thumbnails use the Windows thumbnail provider, which loads third-party codecs that can crash or hang. goexif also panics on some malformed EXIF thumbnails (four crashes seen in one tester's crash.txt).

## Decision
Run shell thumbnails in helper processes (the same exe with --thumbnail-worker) with a timeout; a failure shows a generic icon. Recover goexif panics and build the thumbnail another way; recover any panic while serving a preview.

## Consequences
Slightly slower first thumbnail; the app survives bad files. New decoders must follow the same pattern.
