# Infra AI Manager

[简体中文](README_CN.md) · [Official website](https://www.cxthhhhh.com/2026/12/28/infra-ai-manager-v3.html) · [Download](https://github.com/MeowLove/Infra-AI-Manager/releases) · [Release notes](CHANGELOG.md) · [MCP reference](docs/MCP-REFERENCE.md)

**v3.6.0 · Windows desktop · SQLite schema 20**

Infra AI Manager keeps server inventories, application details and connection credentials in local workspaces. Manage records in the desktop app, connect an AI client to the intended workspace, and grant temporary access to selected credentials when a task needs them.

Read the [Infra AI Manager v3 product introduction](https://www.cxthhhhh.com/2026/12/28/infra-ai-manager-v3.html) for the product model, workspace architecture and AI-assisted operations workflow.

## What you can manage

- **Servers and applications** with deployment details, connection methods, linked records, environments and tags.
- **Independent workspaces** for personal, company or project infrastructure, each with its own database, description, backups and credential grants.
- **Searchable inventory views** with filters, sorting, linked-record navigation and a saved list/card preference for each page.
- **Local reference paths and backup locations** with native file/folder selection and optional MCP sharing for individual references.
- **Coordinated editing** with database-backed record locks and an explicit takeover action for abandoned editors.
- **Scoped AI access** through a read-only MCP server and temporary desktop-issued credential codes.
- **Local backups and Excel import**, plus English, Simplified Chinese and Russian interfaces. English is the initial default.

## Desktop screenshots

Click a thumbnail to view the full-size screenshot.

<table>
  <tr>
    <td><a href="docs/img/Demo-Servers.jpg"><img src="docs/img/Demo-Servers.jpg" alt="Server inventory" width="360"></a><br><strong>Servers</strong></td>
    <td><a href="docs/img/Demo-Application.jpg"><img src="docs/img/Demo-Application.jpg" alt="Application inventory" width="360"></a><br><strong>Applications</strong></td>
  </tr>
  <tr>
    <td><a href="docs/img/Demo-AI-Authorization.jpg"><img src="docs/img/Demo-AI-Authorization.jpg" alt="AI authorization" width="360"></a><br><strong>AI authorization</strong></td>
    <td><a href="docs/img/Demo-Backup-Recovery.jpg"><img src="docs/img/Demo-Backup-Recovery.jpg" alt="Backups and recovery" width="360"></a><br><strong>Backups and recovery</strong></td>
  </tr>
  <tr>
    <td><a href="docs/img/Demo-Workspaces.jpg"><img src="docs/img/Demo-Workspaces.jpg" alt="Workspace registration and switching" width="360"></a><br><strong>Workspaces</strong></td>
    <td></td>
  </tr>
</table>

## Get started

1. Download the Windows amd64 ZIP and extract it into a writable local folder.
2. Keep `infra-ai-manager.exe` and `infra-ai-manager-mcp.exe` together. The desktop app requires Microsoft Edge WebView2 Runtime.
3. Start `infra-ai-manager.exe`. It creates `config.json` and the default workspace at `data/` beside the executable.
4. Add servers and applications. Use **Workspaces** to describe the current inventory or create additional workspaces.
5. To connect an AI client, copy the current workspace's generated MCP configuration and follow the setup below.

The current release initializes and opens SQLite schema 20 inventories. Existing databases and restore sources must use schema 20.

## Workspaces and configuration

### Create, register and switch

The compact workspace control stays in the page header and shows the current name and a single-line description. Hover to read the full text or click to open workspace management. Narrow windows place the control below the page heading. Switching workspaces shows a confirmation for about four seconds. The native window title also includes the workspace name and description. In the registration form, choose whether to register an existing inventory or create a new one, then use the single action button.

- **Default workspace** always points to `data/` beside the executable. You can edit its ID and database description. Its directory is fixed.
- **Create new workspace** initializes an empty or new directory and registers it under a unique ID. Select **Switch workspace** to enter it.
- **Register existing workspace** validates and registers a directory containing an existing schema 20 inventory.
- Additional registrations support ID and directory edits. Removing a registration preserves its inventory files. Removing the active registration switches the GUI to the default workspace.

Workspace IDs determine MCP binding names. IDs use 1–48 lowercase letters, digits, hyphens or underscores, starting with a letter or digit. The default workspace also accepts an empty ID. Additional workspace directories must be absolute paths.

Descriptions explain the inventory's purpose, such as “Personal infrastructure” or “Company production infrastructure”. They support up to 240 characters on one line and are stored in the workspace database. Edit the active description separately from its registration. Descriptions travel with database backups and are available to both GUI and MCP.

### Configuration beside the executable

`config.json` stores installation-wide language, page display preferences, workspace IDs and additional directory registrations. The fixed default directory is derived from the executable location. This example names the default workspace `personal` and registers a company workspace.

```json
{
  "language": "en",
  "default_workspace_id": "personal",
  "workspaces": [
    { "id": "company", "data_dir": "D:\\Infrastructure\\Company" }
  ],
  "views": {
    "servers": "list",
    "applications": "list",
    "ai_authorization": "cards"
  }
}
```

Supported language values are `en`, `zh-Hans` and `ru`. Each view accepts `list` or `cards`. The GUI saves these settings automatically. Configuration updates use a shared `config.json.lock` file and atomic replacement. The empty lock file remains on disk, while the operating-system lock is held only during a configuration update.

The language selector lists English, Chinese and Russian in that order. English source messages define the shared browser and native GUI catalog, with English as the fallback. Chinese and Russian provide translations keyed by those English messages. Inventory content and workspace descriptions retain their authored language.

### Select a workspace at startup

Ordinary GUI startup opens the fixed default workspace. Use `-data-dir` to select a different initial inventory.

```powershell
.\infra-ai-manager.exe -data-dir 'D:\Infrastructure\Company'
```

A registered directory uses its configured ID. An unregistered directory opens as a temporary workspace and can be registered in the GUI. The fixed default entry and executable-adjacent `config.json` remain available with this startup option. The GUI retains the WebView2 profile chosen at startup throughout that window's workspace switches.

## Connect AI through MCP

### Generate configuration for the intended workspace

Open **Workspaces**, switch to the intended inventory, and copy its generated Codex configuration. The template uses absolute executable and data-directory paths, with a description comment and a workspace-specific binding name.

| Workspace ID | MCP binding |
| --- | --- |
| Empty default ID | `infra-ai-manager` |
| `personal` | `infra-ai-manager-personal` |
| `company` | `infra-ai-manager-company` |

Keep both executables beside the same `config.json` so they resolve the same IDs and registrations. Restart the affected MCP server after changing its configuration, workspace ID or description.

### Codex

Merge the generated TOML into `%USERPROFILE%\.codex\config.toml`. A trusted project's `.codex/config.toml` can hold project-specific MCP settings. For example, these two entries connect separate personal and company inventories. Adjust every path and use IDs registered in the desktop app.

```toml
# Infra AI Manager Workspace description: Personal infrastructure
[mcp_servers.infra-ai-manager-personal]
command = "C:\\Infra-AI-Manager\\infra-ai-manager-mcp.exe"
args = ["-data-dir", "C:\\Infra-AI-Manager\\data"]

# Infra AI Manager Workspace description: Company production infrastructure
[mcp_servers.infra-ai-manager-company]
command = "C:\\Infra-AI-Manager\\infra-ai-manager-mcp.exe"
args = ["-data-dir", "D:\\Infrastructure\\Company"]
```

For the first entry, set the default workspace ID to `personal`. Keeping that ID empty produces the binding `infra-ai-manager` in the generated template. Each MCP process opens one fixed inventory. GUI workspace switches apply to the GUI window. The AI client launches the configured executable as a local STDIO server.

Review the client's effective enabled MCP servers for each project. Every connected instance exposes its permitted inventory metadata to the Agent. Project instructions guide workspace selection, and client enablement controls which inventories are connected. Current configuration options are described in the [official Codex MCP guide](https://developers.openai.com/codex/mcp/).

### Other local MCP clients

Use a client that can launch a local STDIO MCP server. Set its command to the absolute path of `infra-ai-manager-mcp.exe`, and pass `-data-dir` with the intended workspace directory. Clients that use `mcpServers` JSON, such as Claude Desktop, accept an entry of this form in their MCP configuration.

```json
{
  "mcpServers": {
    "infra-ai-manager-company": {
      "command": "C:\\Infra-AI-Manager\\infra-ai-manager-mcp.exe",
      "args": ["-data-dir", "D:\\Infrastructure\\Company"]
    }
  }
}
```

Merge the entry with the client's existing settings, then restart the MCP connection. Starting the executable without a CLI command runs the STDIO server and waits for MCP requests.

### Help the Agent choose a workspace

Initialization identifies the fixed workspace by name, ID and Codex binding. Before inventory or credential queries, call `get_workspace` on the selected binding and compare its `id` and `mcp_name` with the task. Keep lookup, unlock and credential retrieval on that same binding because resource IDs and authorization belong to its database. Ask the user when the intended workspace is missing or ambiguous. Workspace descriptions are Agent-visible routing text, so keep them non-sensitive. Specify the intended binding in the task or project instructions. A project instruction can stay this short.

```text
Use infra-ai-manager-company for this project's managed servers and applications. Confirm the workspace with get_workspace before querying. Retrieve credentials only within the desktop authorization scope, and use separately authorized tools for remote actions.
```

When several inventories are connected and ownership is unclear, the Agent should ask the user which workspace applies. Tool definitions describe their inputs. Credential errors give recovery steps for the current authorization state.

### Query metadata and authorize credentials

1. Confirm the workspace with `get_workspace`.
2. Use `list_servers` or `list_applications` for an overview, and `search_servers` or `search_applications` for operational details. Search ignores case and accepts remembered fragments. Every space-separated term must match a searchable field, in any order. These tools accept exact, case-insensitive `environment` and `tag` filters. Metadata queries are available immediately to connected clients.
3. When credentials are needed, open **AI Authorization** in that workspace. Search by name, ID, purpose, IP or other inventory fields. Server matching also includes linked application metadata. All space-separated terms must match. Switch between list and card views as needed.
4. Select the servers and applications whose credentials are required. Selection persists across searches. Review the complete selection, choose a validity period and generate a code. Server and application credential scopes are selected separately.
5. Give the code to the Agent. It calls `unlock_credentials`, then `get_server_access` or `get_application_access` using an exact resource identifier. Prefer IDs returned by inventory queries.

Start with a few remembered terms, such as `prod finance`, which can match `Production` and `Finance` in separate fields. Search also tolerates one inserted, deleted, replaced or adjacent-transposed character in word terms of 4–128 characters. For example, `prodution` matches `production`. Punctuation and short terms use literal substring matching. If no records match, shorten the query or remove a filter. If several records match, inspect their IDs, names, environment and tags to identify the intended resource. Application queries can use `server_id` to narrow results. Search results preserve their existing JSON array format.

The default validity is 15 minutes. Presets include 1, 6 and 12 hours, and custom validity accepts 10–720 minutes. Expiry starts when the code is generated. Active authorizations show resource scopes and expiry, and support revocation.

Each MCP process has its own unlock state. In a new Agent session or after an MCP restart, reuse the active code already provided by the user for that task. On `AUTHORIZATION_REQUIRED`, call `unlock_credentials` with that code and retry the credential query once. Follow the returned guidance if recovery fails. Expired, revoked or insufficiently scoped codes require an applicable active authorization.

The GUI keeps copyable codes in memory until expiry, revocation or exit. SQLite stores their hashes, scopes and deadlines. An issued code remains valid after the GUI closes until expiry or revocation. Reopening the GUI retains the stored grant details. Tool parameters, returned fields and error handling are documented in the [MCP reference](docs/MCP-REFERENCE.md).

### Information exposed to AI

| Information | Access |
| --- | --- |
| Workspace identity, server/application summaries and permitted operational details | Available to connected MCP clients |
| Enabled, non-private server connection methods and application administrator credentials | Requires a valid code covering the resource |
| Private notes, server owner, serial number, purchase/warranty details, backup locations and unshared references | Kept in the desktop inventory |
| Server connection methods marked private | Kept in the desktop inventory, including after credential authorization |
| Local references explicitly shared with MCP | Path metadata included in operational search results |

MCP opens SQLite read-only. Its credential unlock response reminds the Agent to verify that the user authorized the remote target and operation. The Agent removes temporary credential copies it created when the task ends or authorization becomes invalid, whichever comes first, and retrieves credentials again through MCP with valid authorization if needed. Remote sessions and referenced-file access use separately authorized tools. The live database and its backups contain plaintext passwords and keys. Protect their storage and share authorization codes only with the intended client.

## Daily desktop use

### Search, filter and navigate

Server and application lists support text search, environment/tag filters, sorting and list/card views. Lists, AI authorization and MCP searches ignore case, accept substrings and match all space-separated terms across searchable fields. Word terms of 4–128 characters tolerate one typo. Literal matches are highlighted, and matching field labels explain additional matches. Environment and tag filters match complete values and ignore case. Each list retains its search, filters and sort order during the session. **Reset** clears them and restores name-ascending order.

Server rows show linked application counts and open the filtered application list. Application rows navigate to their linked server. List views support horizontal scrolling in narrow windows. AI authorization has its own display preference and preserves resource selection when changing views. Server names in active authorization scopes use the English inventory field across interface languages.

### Edit records and record local paths

- Multiline fields include purpose, notes, purchase/warranty information, dependencies, backup method and runbook. Enter inserts a line break in these fields. Save with the button or Ctrl / Cmd + Enter.
- Opening a server or application editor acquires a database-backed record lock. Closing the editor, normal exit and workspace switching release the session's locks. After an unexpected exit, **Unlock and edit** offers a confirmed takeover. The previous editor must reopen the record before saving.
- Each record accepts an optional environment and optional comma-separated tags. Use one environment, such as `production` or `staging`, and multiple tags for categories such as `finance`, `database` or `monitoring`. Servers and applications each store their own values. Each value supports up to 48 characters, and each record accepts up to 32 tags. Each record can also hold file/folder references with labels and an individual **Share this path with MCP** setting, initially off.
- **Choose folder** records a backup location. **Choose path** selects a reference. Local paths use the executable directory as their relative base where the filesystem permits it. Cross-drive paths stay absolute. Preserve referenced files separately when moving or backing up the inventory.
- Excel import provides a preview, generates IDs for new records and reconnects imported relationships. Optional metadata includes environments, tags, backup locations and local references.

### Maintain connection methods

Connections support SSH, RDP, VNC, Web Console, WinRM and Other. Each method can follow the server's primary IP or use a custom address. Set a valid address for the selected primary IP type before generating commands for methods that follow it.

Key import fills the editor field, and saving the server persists it. Key export writes the current field contents. Keep the separately stored passphrase with your credential records. Key-only SSH commands include a local private-key path placeholder. Replace it with the actual key file path before use.

## Backups and recovery

**Backups/Restore** creates manual snapshots and lists downloadable SQLite backups. The app creates daily snapshots, retains the latest 14 daily backups, and creates a separate snapshot before record deletion. A record's backup-location field documents that resource's backup destination. Inventory snapshots are stored in the workspace's `backups/` directory.

Use `-check` to inspect database integrity. Before restoring, close all GUI and MCP processes using the target workspace. Replace these example paths with the intended inventory and backup.

```powershell
.\infra-ai-manager.exe -data-dir 'D:\Infrastructure\Company' -check
.\infra-ai-manager.exe -data-dir 'D:\Infrastructure\Company' -restore 'D:\Backups\inventory.sqlite'
```

Recovery uses the offline `-restore` command. It validates the backup and staged copy, preserves existing database and journal files with a `.pre-restore-...` suffix, and verifies the restored database. A failed replacement attempts to return the preserved files.

Back up `config.json` separately to preserve workspace IDs, directory registrations and preferences. Workspace descriptions and reference metadata are included in database snapshots. Copy the referenced files separately.

**Backups/Restore** also shows WebView2 storage size and location. The GUI reuses the startup workspace's `webview2/profile/`. Usage above 500 MiB triggers a startup reminder at most once per 30 days. Close the relevant desktop windows and wait for WebView2 processes to exit before maintaining that profile.

## Data layout and architecture

| Location | Content |
| --- | --- |
| `<exe-dir>/config.json` | Language, display preferences, default workspace ID and additional registrations |
| `<exe-dir>/config.json.lock` | Shared configuration-write lock file |
| `<exe-dir>/data/` | Fixed default workspace |
| `<data-dir>/servers.sqlite` | Schema 20 inventory, description, tags, references, record locks, credential grants and backup/reminder metadata |
| `<data-dir>/backups/` | SQLite snapshots |
| `<startup-data-dir>/webview2/profile/` | Persistent GUI browser profile |

The Go `gui` build embeds the frontend, shared locale catalog and loopback HTTP API in one desktop executable. It manages one writable workspace at a time. Workspace switching validates the target and rejects writes from stale pages. The `mcp` build exposes JSON-RPC over STDIO and one-shot CLI queries, with a fixed read-only inventory per process.

## Cross-platform porting

The application uses Go for inventory and MCP logic, with an embedded HTML, CSS and JavaScript interface displayed in a native WebView. The frontend and most shared application logic can be reused when porting to another operating system. The MCP service is a separate Go entry point.

The current GUI implementation and packaged desktop release target Windows. Its native window uses Microsoft Edge WebView2 through `go-webview2`, and file and folder selection use Windows APIs. Building a macOS or Linux GUI therefore requires a platform-compatible WebView integration, native file and folder dialogs, platform-specific startup and error handling, and an adapted build and packaging process. Go's cross-compilation alone does not provide those platform integrations. Contributors can implement and test these adaptations while reusing the existing frontend and shared Go code.

## Build and package

Build on Windows with Go 1.26 or later, PowerShell and Node.js. Run these commands from the repository root.

```powershell
go vet -tags gui ./...
go vet -tags mcp ./...
node --check cmd/infra-ai-manager/web/app.js
node --check cmd/infra-ai-manager/web/i18n.js
node --test tests/*.test.cjs
.\scripts\build.ps1
.\release\infra-ai-manager-mcp.exe version
.\scripts\package-release.ps1
```

The build script runs both build-tag test suites and builds both executables into `release/`. It uses pinned `go-winres` to generate Windows icon resources. The packaging script rebuilds the programs, checks their documented version and creates `release/Infra-AI-Manager-v3.6.0-windows-amd64.zip` with a SHA-256 result. The ZIP contains the two executables, both READMEs, changelog, license, MCP reference and five screenshots covering servers, applications, AI authorization, backup and recovery, and workspaces.

```text
cmd/infra-ai-manager/    Go source, Go tests and embedded web/ resources
scripts/                Build and release scripts
docs/                   MCP reference and screenshots
tests/                  Frontend JavaScript tests
release/                Local build and release outputs
```

Scripts resolve repository paths from their own location. Build outputs and local runtime data are Git-ignored. Run `.\release\infra-ai-manager-mcp.exe help` for CLI commands and filters. See the [MCP reference](docs/MCP-REFERENCE.md) for the full query contract.

## License

Distributed under the GNU General Public License v3.0. See [LICENSE](LICENSE).
