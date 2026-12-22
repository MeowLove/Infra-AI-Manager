# Infra AI Manager

[简体中文](README_CN.md) · [Product blog](https://www.cxthhhhh.com/2026/12/21/infra-ai-manager-v2-0-0.html) · [Downloads](https://github.com/MeowLove/Infra-AI-Manager/releases) · [Release notes](CHANGELOG.md) · [MCP reference](docs/MCP-REFERENCE.md)

**Version documented here: v3.3.0**

Infra AI Manager is a local inventory for servers, applications, and connection methods. Use the Windows desktop app to manage records and backups. Use the separate MCP executable to query the inventory from Codex, Claude Desktop, or another MCP client.

## Product overview

Read the official [Infra AI Manager v2 product introduction](https://www.cxthhhhh.com/2026/12/21/infra-ai-manager-v2-0-0.html) for an overview of the second-generation product and its usage scenarios.

The screenshots below show the main desktop views.

### Server inventory

![Infra AI Manager server inventory](docs/img/Demo-Servers.jpg)

### Application inventory

![Infra AI Manager application inventory](docs/img/Demo-Application.jpg)

### AI credential authorization

![Infra AI Manager AI authorization](docs/img/Demo-AI-Authorization.jpg)

### Backup and recovery

![Infra AI Manager backup and recovery](docs/img/Demo-Backup-Recovery.jpg)

## Installation

| File | Use |
| --- | --- |
| `infra-ai-manager.exe` | Desktop app for inventory, backups, and credential authorization. Requires the Microsoft Edge WebView2 Runtime. |
| `infra-ai-manager-mcp.exe` | Read-only MCP server over stdio, with one-shot CLI commands in the same executable. |

**First install.** Extract the Windows package to a writable local folder. Keep both executables together and start the desktop app. It creates `data/servers.sqlite` beside the executable.

This release uses SQLite schema 20. The GUI initializes new databases with this schema. Opening, registering, checking or restoring an existing database requires schema 20. MCP opens schema 20 inventories read-only. Schema 18 and 19 require a new workspace for this release.

**Custom startup directory.** Both executables support `-data-dir`. The default GUI workspace always uses `data/` beside the executable. The GUI argument selects the workspace opened initially. A registered directory uses its configured ID. An unregistered directory opens as a temporary workspace and can be registered on the workspace page. The fixed default entry remains available. MCP uses its own `-data-dir` to bind one inventory independently of GUI switches.

```powershell
.\infra-ai-manager.exe -data-dir 'D:\Infra-AI-Manager\data'
```

## Use the desktop app

### Interface language

The GUI supports English, Simplified Chinese, and Russian. English is the initial default. The language selector saves `language` to `config.json` beside the executable. All workspaces in that installation share the setting. The next launch reads the configured language. The language selection is independent of WebView2 cookies. Browser labels, accessibility text, validation, application error messages and native startup messages use the shared embedded `cmd/infra-ai-manager/web/locales.json` catalog. Startup reminders wait for the configured language to load. User-authored inventory content, workspace IDs and descriptions retain their original text. System diagnostic details retain their source text. Browser-provided controls, including date pickers, follow the runtime localization. MCP and CLI protocol guidance remains in English.

### Workspaces

Select the workspace entry in the sidebar to view registrations, switch inventories, and generate MCP configuration. Registration and description editors start collapsed. The fixed default directory is read-only in the GUI and its ID may be empty. Additional registrations require a unique ID and an absolute directory. Removing an active registration returns to the default workspace and preserves the removed inventory files. Editing an active directory validates and opens the replacement before completing the switch.

The top workspace control shows the current workspace name and its database description on every page. Select it to open workspace management. The native window title also includes both values and updates after description edits. Descriptions wrap in the page header and workspace list.

Use **Register existing workspace** to open and validate an existing inventory. Use **Create new workspace** to initialize an empty or new directory and register it. Creation keeps the current inventory open. Select **Switch workspace** to enter the new inventory. Creation rejects a nonempty directory. If initialization succeeds but configuration saving fails, the created database remains available for registration on retry. Selecting a missing fixed default initializes it when its directory is empty or new. A GUI startup argument retains its existing ability to initialize the selected directory.

The GUI creates `config.json` beside the executable at first launch. Each additional entry contains `id` and `data_dir`. IDs accept 1–48 lowercase letters, digits, hyphens or underscores, starting with a letter or digit. Language and display preferences apply to the installation. Configuration writes use file locking and atomic replacement. `config.json.lock` is the local lock file.

```json
{
  "language": "en",
  "default_workspace_id": "",
  "workspaces": [],
  "views": {
    "servers": "list",
    "applications": "list",
    "ai_authorization": "cards"
  }
}
```

Descriptions are single-line text of up to 240 characters, stored in the workspace's SQLite `workspace_metadata` table and included in database backups. Edit the active workspace description separately from its registration. GUI and MCP share the database description. Workspace IDs remain local configuration and determine MCP binding names.

Each directory retains its own inventory, backups and credential grants. Each switch clears pending import previews and the GUI's copyable authorization-code cache. Existing database grants continue until expiry or revocation. Open MCP processes keep their fixed inventory and authorization state. A GUI session retains its startup WebView2 profile when switching inventories.

The workspace page generates a Codex MCP template for the current inventory with an explicit `-data-dir`. Its description comment uses `# Infra AI Manager Workspace description: <description>`. An empty default ID produces `[mcp_servers.infra-ai-manager]`. ID `company` produces `[mcp_servers.infra-ai-manager-company]`. Merge the desired entries into your Codex configuration. You can use project-scoped `.codex/config.toml` for a trusted project. Review the effective enabled servers when a project should access only one inventory. Regenerate the template after changing an ID or directory, and restart the MCP client after changing configuration or descriptions.

MCP initialization identifies its fixed workspace and description. The `get_workspace` tool returns `id`, `name`, `description`, and `mcp_name`. Project rules can specify which binding to use. The Agent should confirm the workspace when task ownership is ambiguous. Inventory metadata is available to each connected MCP without a credential code. Credential codes and resource scopes belong to their inventory database.

### Inventory

- **Servers** tracks hardware, network and asset details, and connection methods. New servers require English and Chinese names.
- **Applications** tracks deployment and maintenance details and can link each application to a server.
- Search updates as you type. All space-separated terms must match searchable fields. Both inventories support environment and tag filters. Server filters also cover status, type, provider, region, and rack position. Application filters also cover status, linked server, and deployment mode. Available values come from the current inventory, including missing values when present. Search includes environments, tags and local reference labels and paths.
- Matching text is highlighted in visible fields. Results matched through details hidden from the list show the matching field name.
- Search, filters, and sort order are retained independently for each list during the session. Name sorting uses natural order with Chinese collation. **Recently updated** sorts newest first. Missing sort values appear last. **Reset** clears search and filters and restores name-ascending order.
- Server rows show the linked application count and open the filtered application list. Application rows open the linked server. Use the list/card controls to change each inventory view. List mode supports horizontal scrolling in narrow windows.

Servers, applications and AI authorization have independent list/card preferences saved in `config.json`. Switching the authorization view preserves checked resources and search results. Active grants show resource counts, expiry, countdown and expandable scope details. Server names use their English inventory field across GUI languages. Application names retain the stored name.

The app generates stable record IDs. Inventory imports use source IDs to reconnect imported records and assign new IDs to those records.

### Editing and local references

Purpose, notes, purchase/warranty information, application dependencies, backup method and runbook support multiline text. Press Enter for a new line in these fields. Click the save button or use Ctrl / Cmd + Enter to submit a form. Enter in a single-line input keeps the form open. Input-method composition remains available.

Opening an existing server or application editor acquires a database-backed write lock. `writer_active` reports whether a lock exists. Saving, deleting and changing server access methods check the owner token in the same transaction as the write. Closing an editor, exiting the GUI normally or switching workspaces releases this session's locks. After an unexpected exit, choose **Unlock and edit**, then confirm the risk to take over the record. Takeover invalidates the previous editor's token. That editor must reopen the record before saving.

Each record accepts an environment of up to 48 characters and up to 32 comma-separated tags of up to 48 characters each. Tags are trimmed and deduplicated without regard to case. List and card views show environment, tags and the edit-lock indicator.

Both servers and applications have a backup location. **Choose folder** stores a local path relative to the executable directory where the filesystem permits it, including `..` for a parent directory. Cross-drive paths remain absolute. These paths identify the recorded backup location. Inventory snapshots continue to use each workspace's `backups/` directory.

Each record can store up to 64 local references with a label, file/folder type, path and **Share this path with MCP** setting. Use **Choose path** to select a file or folder. The executable directory is the base for relative reference paths. References are GUI-only by default. Shared references are included in MCP operational search responses and search matching. MCP returns the path metadata. Reading a referenced file requires separately authorized tools. SQLite snapshots preserve reference metadata. Preserve the referenced files separately when moving or backing up the installation.

Excel import accepts optional `环境`, `标签`, `备份位置` and `资料引用` columns. Tags use commas or line breaks. `资料引用` contains a JSON array with `label`, `kind` (`file` or `folder`), `path` and optional `share_with_mcp` (default `false`). Imports preserve line breaks and validate metadata within the import transaction. Existing records are skipped. Write locks are acquired by editors and are excluded from imported metadata.

### Connection methods and keys

1. Choose a primary IP type for the server and enter one valid address of that type. Each connection can follow **Server primary IP** or use a **Custom address** such as an IP, hostname, or web-console URL. When the primary IP is invalid or missing, the GUI cannot generate a command for connections that follow it, and MCP and CLI report an empty `host`.
2. Select SSH, RDP, VNC, WinRM, or another supported protocol. New connections suggest RDP on port 3389 for Windows servers and SSH on port 22 for other servers. Changing the server OS preserves existing protocols.
3. Use **Import** or **Export** beside either key field. Import fills that field. **Save Server** writes it to the inventory. Export saves the current field contents. The separately stored passphrase stays out of the exported private key file.
4. For **key-only SSH**, the displayed and copied commands contain `-i "<私钥路径>"`. Replace the placeholder with the path to your local private key file before running the command.

## Connect an AI client

Use the full local path to the MCP executable. For a custom data directory, set `args` in either configuration to `["-data-dir", "D:\\Infra-AI-Manager\\data"]`, adjusting the path to match the desktop app.

### Codex

Add this entry to `%USERPROFILE%\.codex\config.toml`.

```toml
[mcp_servers.infra-ai-manager]
command = "C:\\Infra-AI-Manager\\infra-ai-manager-mcp.exe"
args = []
```

### Claude Desktop

Merge this entry into `%APPDATA%\Claude\claude_desktop_config.json` and preserve the existing settings.

```json
{
  "mcpServers": {
    "infra-ai-manager": {
      "command": "C:\\Infra-AI-Manager\\infra-ai-manager-mcp.exe",
      "args": []
    }
  }
}
```

Restart the AI client after saving the configuration. Run `.\infra-ai-manager-mcp.exe help` for CLI usage. See the [MCP reference](docs/MCP-REFERENCE.md) for commands, query matching, and returned fields.

### Authorize credential access

1. Open **AI Authorization** and search by name, ID, purpose, any public/private IP, provider, location, or other fields supported by the inventory lists. Server search also includes linked application metadata. Search is case-insensitive and every space-separated term must match. Cards show resource names and purposes, the server's primary IP, and matching field labels. Each list reports matching and total counts. **Select all matches** and **Invert matching selection** affect the visible servers. Selections persist across searches. Expand **Review selected resources** to check the complete selection, including hidden matches.
2. Review the selected resources and optionally enter a purpose. Choose **15 minutes** (the default), **1 hour**, **6 hours**, **12 hours**, or **Custom minutes** with an integer from **10 to 720**. Select **Generate authorization code**. Select servers and applications separately to grant their respective credential scopes.
3. Copy the code from the result or **Active authorizations**. The GUI process keeps the copyable code in memory until expiry, revocation, or exit. Multiple codes can be active. The list shows their scopes and expiry times and lets you revoke each one.
4. Give the code to the AI client. It calls `unlock_credentials` before `get_server_access` or `get_application_access` for a resource in scope.

The validity period starts when the code is generated. Unlocking or reading credentials uses the same expiry time. You can revoke an authorization before it expires. A longer duration allows credential reads for a longer period.

Unlock state belongs to each MCP process. A new Agent session or restarted MCP process must call `unlock_credentials` with the same active user-provided code. The unlock response includes the absolute `expires_at` time, remaining `expires_in`, and recovery instructions. On `AUTHORIZATION_REQUIRED`, the Agent should unlock with that existing code and retry the credential request once. It should request a code from the user when none is available for the task, or when the available code cannot authorize the requested resource. Follow the specific error guidance if a retry fails.

The database stores the code hash, expiry time, and resource scopes. The GUI deletes expired authorization records and their scopes at startup, every minute while running, and when generating a new authorization. After the GUI exits, an issued code remains usable until expiry or revocation. MCP checks the expiry time on each credential read. Expired records left while the GUI is closed are cleaned at the next GUI startup. The desktop process retains the copyable code only in memory, so reopening the GUI shows the active authorization's scope and expiry time.

Inventory list and search tools are available without a code and omit credentials. Private access methods and private notes stay in the desktop inventory. Server owner, serial number, purchase and warranty details, and backup location are also excluded from MCP. MCP accesses SQLite in read-only mode. Remote connections and actions require separately authorized tools.

Suggested instruction for your AI client's rules:

```text
When a task requires information about managed servers or applications, use the configured Infra AI Manager MCP binding specified by the task or project rules. Confirm its identity with get_workspace when needed. Ask the user when workspace ownership is ambiguous. Retrieve credentials only for resources authorized in that workspace's desktop app. In each new MCP process, call unlock_credentials with the active code already provided by the user for this task. On AUTHORIZATION_REQUIRED, reuse that code and retry the credential request once. Follow the specific error guidance if a retry fails. Ask the user for a code when none is available or the available code cannot authorize the requested resource. Use separately authorized tools for remote sessions or actions.
```

## Backups and local data

**Backups/Restore** lists SQLite backups and provides downloads. The app retains the latest 14 daily backups and creates a separate backup before record deletion. The live database and its backups contain plaintext passwords and keys. Store them in a location you control.

Before restoring, close the desktop app and the MCP processes using the inventory. Replace the example paths with your data directory and backup file. Run the first command to check the current database, or the second to restore the backup.

```powershell
& .\infra-ai-manager.exe -data-dir 'D:\Infra-AI-Manager\data' -check
& .\infra-ai-manager.exe -data-dir 'D:\Infra-AI-Manager\data' -restore 'D:\Backups\inventory.sqlite'
```

`-restore` validates the source and staged copy, preserves prior database and journal files with a `.pre-restore-...` suffix, then verifies the installed database. Failures attempt to return the preserved files. Restoration uses the offline command-line entry point because all GUI and MCP connections to the inventory must first close. Workspace descriptions follow the restored database. Keep `config.json` separately to preserve IDs, paths and interface preferences.

### WebView2 storage

The desktop app reuses `<data-dir>/webview2/profile/` across launches. **Backups/Restore** shows the total size and location of the `webview2` directory, including older per-launch folders. Usage above 500 MiB triggers a startup reminder, with at least 30 days between reminders. Reopen **Backups/Restore** to retry a failed storage inspection.

Before moving older WebView2 folders to a backup location, close desktop windows using the profile and wait for their WebView2 processes to exit. Rebuilding `profile/` resets browser caches, preferences, and local storage. Keep cleanup within the displayed `webview2` directory.

## Architecture

The `gui` build embeds the browser interface, locale catalog and local HTTP API in one desktop executable. WebView2 connects to a loopback listener. The GUI opens one writable inventory at a time. A workspace switch waits for active requests, validates the target database, changes the store and rejects writes from stale pages. The native window title follows the workspace and configured language.

The `mcp` build serves JSON-RPC over stdio and supports one-shot CLI queries. Each process opens one inventory read-only at startup and keeps that target throughout its lifetime. The GUI's current selection applies to that window. Each MCP process separately verifies its temporary credential authorization against its inventory database.

| State | Canonical location | Scope |
| --- | --- | --- |
| Interface language, display preferences, workspace IDs and extra registrations | `config.json` beside both executables | One installation |
| Workspace description, inventory records, environments, tags, references, edit locks, credential grants, backup/reminder metadata | `<data-dir>/servers.sqlite`, schema 20 | One workspace |
| SQLite snapshots | `<data-dir>/backups/` | One workspace |
| WebView2 runtime profile | `<startup-data-dir>/webview2/profile/` | GUI startup directory |
| English, Chinese and Russian application messages | Embedded `cmd/infra-ai-manager/web/locales.json` | Both native and browser GUI |

The default entry always resolves to executable-adjacent `data/`. GUI `-data-dir` selects the initial inventory and profile location. Configuration stores IDs and directory references. SQLite stores workspace descriptions and inventory metadata. New workspace initialization is transactional. All existing databases and restore sources must use schema 20. MCP opens schema 20 read-only and snapshots the configured identity and database description at startup.

Schema 20 adds `servers.environment`, `applications.environment` and `applications.backup_location`. `resource_tags` and `resource_references` use foreign keys with cascading deletion for their owning server or application. `record_edit_locks` stores one owner token, GUI session and creation time per locked record. The API derives `writer_active` from this table. SQLite serializes lock ownership changes and inventory writes, so forced takeover prevents stale saves. Lock ownership tokens remain inside the GUI editing protocol.

## Source layout

```text
cmd/infra-ai-manager/    Go source, Go tests and embedded web/ resources
scripts/                Build and release scripts
docs/                   MCP reference and screenshots
tests/                  Frontend JavaScript tests
release/                Local build and release outputs
```

Run the commands below from the repository root. Scripts resolve the repository from their own location. Generated Windows icon resources live in `cmd/infra-ai-manager/`, and both executables are written to root `release/`. Go source keeps the `gui` and `mcp` build tags.

## Build and package

On Windows, use Go 1.26 or later and PowerShell. Node.js is required for the frontend checks. The build script uses the pinned `go-winres` tool to generate the embedded Windows icon from `cmd/infra-ai-manager/web/logo.png`. Go downloads the tool if it is absent from the module cache.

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

`scripts/build.ps1` runs Go tests for both build tags and writes both executables to `release/`. `scripts/package-release.ps1` rebuilds the programs, checks that the MCP version is `v3.3.0`, and creates the ZIP plus its SHA-256 output.

Frontend checks verify catalog key and placeholder parity across all supported languages, direct translation calls, static accessibility labels, application-owned GUI error messages, parameter preservation and validation feedback. GUI-tagged Go tests also verify that native messages and embedded browser assets consume the shared catalog.

The Windows amd64 ZIP contains these files.

- `infra-ai-manager.exe` and `infra-ai-manager-mcp.exe` at the archive root
- `README.md`, `README_CN.md`, `CHANGELOG.md` and `LICENSE` at the archive root
- `docs/MCP-REFERENCE.md` and the four README screenshots under `docs/img/`

The script leaves other files under `release/` out of the ZIP. Check the file list and copy the printed SHA-256 value to the release record before uploading.

## License

Infra AI Manager is distributed under the GNU General Public License v3.0. See [LICENSE](LICENSE).
