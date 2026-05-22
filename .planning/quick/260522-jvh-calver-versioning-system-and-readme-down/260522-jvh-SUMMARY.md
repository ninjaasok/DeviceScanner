---
status: complete
quick_id: 260522-jvh
date: 2026-05-22
---

# Quick Task 260522-jvh: CalVer Versioning + README Download Instructions

## Completed

1. **CalVer version system** — Replaced hardcoded `const Version = "0.1.0-dev"` with `var` fields injected via `-ldflags`:
   - `main.Version` — CalVer format `YYYY.MM.DD` (default: today's date)
   - `main.GitCommit` — Short commit hash
   - `main.BuildDate` — UTC build timestamp
   - `--version` now shows: `DeviceScanner 2026.05.22 (commit: abc1234, built: 2026-05-22T12:00:00Z)`

2. **Makefile updated** — `make build` now auto-injects version, commit, and build date via ldflags. Supports `VERSION` override: `make build VERSION=2026.05.22`

3. **README updated** — Added:
   - Versioning section with CalVer table
   - Installation section: download pre-built binary from GitHub Releases + build from source
   - Usage section with --cli, --json, --version examples
   - Make targets reference
