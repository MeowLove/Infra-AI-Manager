# Project Instructions

## Scope and language

- Keep this standalone Infra AI Manager project's files inside this repository.
- Use English for canonical documentation and project instructions. Keep `README_CN.md` and `AGENTS_CN.md` aligned with their English counterparts.
- Keep affected READMEs, `docs/MCP-REFERENCE.md` and tests aligned when features, interfaces or security boundaries change.

## Architecture

- Preserve the separate `gui` and `mcp` Go build-tag entry points.
- GUI manages inventory and backups. MCP opens SQLite read-only. Remote actions belong to separately authorized tools.
- Keep the default workspace at executable-adjacent `data/`. GUI `-data-dir` selects the initial workspace. Each MCP process remains bound to its startup workspace.
- Store workspace IDs, registrations and interface preferences in `config.json`, and workspace descriptions in SQLite.
- Preserve short-lived desktop credential authorization scopes, expiry, revocation and private-field exclusions across MCP and CLI. Expose only explicitly shared local-reference path metadata through MCP.
- Validate record-lock owner tokens in the same transaction as inventory writes. Reject writes from stale workspace pages.
- Use English source messages and fallback in `cmd/infra-ai-manager/web/locales.json`. Keep Chinese and Russian translation keys and placeholders aligned with English. Preserve user-authored workspace IDs and descriptions during localization.

## Data protection

- Keep runtime configuration, SQLite/WAL/SHM, backups, WebView2 data, logs and generated binaries local and Git-ignored.
- Keep real infrastructure identities, credentials and authorization codes out of source control. Use synthetic inventory in tests, logs and handoff notes.
- Use `schemaVersion` as the database schema contract. Existing databases and restore sources must match it. Initialize new databases transactionally and preserve verified backup and restore recovery behavior.

## Verification

- For Go changes, run affected build-tag tests and matching `go vet` checks. Shared Go changes require both `gui` and `mcp` checks.
- For frontend changes, run `node --check cmd/infra-ai-manager/web/app.js`, `node --check cmd/infra-ai-manager/web/i18n.js` and `node --test tests/*.test.cjs`. Inspect affected GUI layouts and interactions when feasible.
- For changes to executable behavior or build inputs, run `scripts/build.ps1` before pushing and verify both executables in `release/`.
- When preparing a release, run `scripts/package-release.ps1` and verify the ZIP contents, documentation links and reported version.
- Before committing, run `git diff --check` and review staged paths for runtime data, binaries and unrelated files.

## Changes and GitHub synchronization

- After verified substantive changes, promptly commit and push to the target branch.
- Before pushing, confirm the branch, remote state and included files. Preserve unrelated working-tree changes.
