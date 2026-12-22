# Project Instructions

## Scope and language

- This repository is the standalone Infra AI Manager project.
- Write project files only inside this repository.
- Use English for canonical documentation and user-facing project instructions. Keep `README_CN.md` aligned with `README.md` when behavior, setup, or security guidance changes.
- Never add real server names, addresses, usernames, passwords, private keys, authorization codes, production database files, or backups to source control.

## Architecture

- Preserve the separate `gui` and `mcp` Go build-tag entry points.
- The GUI may manage inventory records and local backups. MCP must remain read-only for inventory and must not execute SSH, RDP, or other remote sessions.
- Credential retrieval requires the existing short-lived desktop authorization flow.
- Keep data beside the executable by default and preserve `-data-dir` behavior for portable deployments.
- Maintain GUI translations in the shared embedded `web/locales.json` catalog, keeping English, Simplified Chinese and Russian keys and placeholders aligned. Preserve user-authored workspace IDs and descriptions when rendering localized interfaces.

## Data protection

- Treat `CXT-IAM/` as a local-only build and personal-use directory. Keep its executables, inventory data, backups, and runtime state out of GitHub.
- Build personal-use binaries into `CXT-IAM/` only when this does not overwrite its existing data. Keep source changes in the repository root.
- Treat SQLite, WAL/SHM files, backups, WebView2 user data, logs, and release executables as local runtime artifacts.
- Keep runtime data and generated binaries excluded through `.gitignore`.
- Before schema migrations, preserve the existing verified backup and transactional migration behavior.
- Do not print real inventory rows or credentials in test output, logs, or handoff notes.

## Verification

- For Go changes, run the affected build-tag tests and matching `go vet` checks.
- For browser UI JavaScript changes, run `node --check web/app.js` and inspect the resulting GUI when feasible.
- After feature changes and before pushing, run `build.ps1` to test and build both GUI and MCP executables, then verify both files in `release/`.
- Run `git diff --check` on changed paths before committing.
- Review the staged file list and ensure runtime data, binaries, and unrelated files are absent before pushing.

## Changes and GitHub synchronization

- After making substantive progress or changing important files and passing the necessary checks, promptly commit and push to the target branch.
- Before pushing, confirm the target branch, remote state, and files included in the commit, and preserve other working-tree changes.
