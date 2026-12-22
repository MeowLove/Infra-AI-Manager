# Infra AI Manager

[简体中文](README_CN.md) · [Product blog](https://www.cxthhhhh.com/2026/12/21/infra-ai-manager-v2-0-0.html) · [Downloads](https://github.com/MeowLove/Infra-AI-Manager/releases) · [Release notes](CHANGELOG.md) · [MCP reference](MCP-REFERENCE.md)

**Version documented here: v3.0.0**

Infra AI Manager is a local inventory for servers, applications, and connection methods. Use the Windows desktop app to manage records and backups. Use the separate MCP executable to query the inventory from Codex, Claude Desktop, or another MCP client.

## Product overview

Read the official [Infra AI Manager v2 product introduction](https://www.cxthhhhh.com/2026/12/21/infra-ai-manager-v2-0-0.html) for an overview of the second-generation product and its usage scenarios.

The screenshots below show the main desktop views.

### Server inventory

![Infra AI Manager server inventory](img/Demo-Servers.jpg)

### Application inventory

![Infra AI Manager application inventory](img/Demo-Application.jpg)

### AI credential authorization

![Infra AI Manager AI authorization](img/Demo-AI-Authorization.jpg)

### Backup and recovery

![Infra AI Manager backup and recovery](img/Demo-Backup-Recovery.jpg)

## Install or upgrade

| File | Use |
| --- | --- |
| `infra-ai-manager.exe` | Desktop app for inventory, backups, and credential authorization. Requires the Microsoft Edge WebView2 Runtime. |
| `infra-ai-manager-mcp.exe` | Read-only MCP server over stdio, with one-shot CLI commands in the same executable. |

**First install.** Extract the Windows package to a writable local folder. Keep both executables together and start the desktop app. It creates `data/servers.sqlite` beside the executable.

**Upgrade with SQLite schema 18.** Save a backup from **Backups/Restore**, close the desktop app, and stop the MCP processes that use the inventory. Replace both executables in place and retain your data directories and `config.json`. Reopen the GUI to confirm the inventory loads, then restart the MCP client.

**Custom startup directory.** Both executables support `-data-dir`. A normal GUI launch uses `data/` beside the executable as its default workspace and reads additional workspace registrations from `config.json`. Passing `-data-dir` explicitly overrides the GUI session's default directory. The GUI shows this override on the workspace page. For daily use, register other inventories in the GUI and switch there. MCP uses its own `-data-dir` to stay bound to one inventory independently of GUI switches.

If the GUI startup override points to an already registered inventory, that session shows it once as the default workspace and uses its registered ID and description. Editing its identity updates that registration. Its directory stays read-only for the session.

```powershell
.\infra-ai-manager.exe -data-dir 'D:\Infra-AI-Manager\data'
```

## Use the desktop app

### Interface language

The GUI supports English, Simplified Chinese, and Russian. English is the initial default. The language selector saves `language` to `config.json` beside the executable. All workspaces in that installation share the setting. The next launch reads the configured language. The language selection is independent of WebView2 cookies. Browser labels, accessibility text, validation, application error messages and native startup messages use the shared embedded `web/locales.json` catalog. Startup reminders wait for the configured language to load. User-authored inventory content, workspace IDs and descriptions retain their original text. System diagnostic details retain their source text. Browser-provided controls, including date pickers, follow the runtime localization. MCP and CLI protocol guidance remains in English.

### Workspaces

Select the workspace entry in the sidebar to view, add, edit, remove registrations, or switch inventories in the same window. The default workspace always appears. Its data directory is derived from startup and is read-only in the GUI. Its ID may be empty and its description is editable. Additional workspaces require a unique ID and an existing inventory directory. Removing a registration preserves its inventory files. Removing the active registration returns the window to the default workspace. Editing an active directory validates and opens the replacement before completing the switch.

The GUI automatically creates `config.json` beside the executable at first launch. Its default contents are shown below. The default workspace directory is implicit. Each additional entry contains `id`, `description`, and an absolute `data_dir`. IDs accept 1–48 lowercase letters, digits, hyphens or underscores, starting with a letter or digit. Descriptions are a single line of up to 240 characters. GUI and MCP read the same descriptions. Each data directory retains its own SQLite inventory, backups and credential authorizations. A GUI session keeps the WebView2 profile from its startup directory while switching inventories. SQLite schema 18 is unchanged. Preserve `config.json` separately from SQLite backups. Configuration writes use file locking and atomic replacement. `config.json.lock` is the local lock file.

```json
{
  "language": "en",
  "default_workspace_id": "",
  "default_workspace_description": "",
  "workspaces": []
}
```

To initialize an additional inventory, launch the GUI once with `-data-dir <new-directory>`, close that window, start normally, then register the directory. Workspace registration reads and validates the target database. Each switch clears pending import previews and the GUI's copyable authorization-code cache. Existing database grants continue until expiry or revocation. Open MCP processes keep their own fixed inventory and authorization state.

The workspace page generates a Codex MCP template for the current inventory with an explicit `-data-dir`. Its description comment uses `# Infra AI Manager Workspace description: <description>`. An empty default ID produces `[mcp_servers.infra-ai-manager]`. ID `company` produces `[mcp_servers.infra-ai-manager-company]`. Merge the desired entries into your Codex configuration. You can use project-scoped `.codex/config.toml` for a trusted project. Review the effective enabled servers when a project should access only one inventory. Regenerate the template after changing an ID or directory, and restart the MCP client after changing configuration or descriptions.

MCP initialization identifies its fixed workspace and description. The `get_workspace` tool returns `id`, `name`, `description`, and `mcp_name`. Project rules can specify which binding to use. The Agent should confirm the workspace when task ownership is ambiguous. Inventory metadata is available to each connected MCP without a credential code. Credential codes and resource scopes belong to their inventory database.

### Inventory

- **Servers** tracks hardware, network and asset details, and connection methods. New servers require English and Chinese names.
- **Applications** tracks deployment and maintenance details and can link each application to a server.
- Search updates as you type. All space-separated terms must match searchable fields. Server filters cover status, type, provider, region, and rack position. Application filters cover status, linked server, and deployment mode. Available values come from the current inventory, including missing values when present.
- Matching text is highlighted in visible fields. Results matched through details hidden from the list show the matching field name.
- Search, filters, and sort order are retained independently for each list during the session. Name sorting uses natural order with Chinese collation. **Recently updated** sorts newest first. Missing sort values appear last. **Reset** clears search and filters and restores name-ascending order.
- Server rows show the linked application count and open the filtered application list. Application rows open the linked server. The lists switch to labeled cards on narrow windows.

The app generates stable record IDs. Inventory imports use source IDs to reconnect imported records and assign new IDs to those records.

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

Restart the AI client after saving the configuration. Run `.\infra-ai-manager-mcp.exe help` for CLI usage. See the [MCP reference](MCP-REFERENCE.md) for commands, query matching, and returned fields.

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

`-restore` checks the backup before replacing the current database and preserves prior files with a `.pre-restore-...` suffix.

### WebView2 storage

The desktop app reuses `<data-dir>/webview2/profile/` across launches. **Backups/Restore** shows the total size and location of the `webview2` directory, including older per-launch folders. Usage above 500 MiB triggers a startup reminder, with at least 30 days between reminders. Reopen **Backups/Restore** to retry a failed storage inspection.

Before moving older WebView2 folders to a backup location, close desktop windows using the profile and wait for their WebView2 processes to exit. Rebuilding `profile/` resets browser caches, preferences, and local storage. Keep cleanup within the displayed `webview2` directory.

## Architecture

The `gui` build embeds the browser interface, locale catalog and local HTTP API in one desktop executable. WebView2 connects to a loopback listener. The GUI opens one writable inventory at a time. A workspace switch waits for active requests, validates the target database, changes the store and rejects writes from stale pages. The native window title follows the workspace and configured language.

The `mcp` build serves JSON-RPC over stdio and supports one-shot CLI queries. Each process opens one inventory read-only at startup and keeps that target throughout its lifetime. The GUI's current selection applies to that window. Each MCP process separately verifies its temporary credential authorization against its inventory database.

| State | Canonical location | Scope |
| --- | --- | --- |
| Interface language, default workspace ID/description, extra workspace registrations | `config.json` beside both executables | One installation |
| Inventory records, credential grants, backup/reminder metadata | `<data-dir>/servers.sqlite`, schema 18 | One workspace |
| SQLite snapshots | `<data-dir>/backups/` | One workspace |
| WebView2 runtime profile | `<startup-data-dir>/webview2/profile/` | GUI startup directory |
| English, Chinese and Russian application messages | Embedded `web/locales.json` | Both native and browser GUI |

Normal GUI startup derives the default directory from the executable location. An explicit GUI `-data-dir` supplies that session's default directory and profile location. The executable-adjacent configuration continues to provide language, registrations and workspace identities. Additional registrations are resolved by canonical directory path. This release stores workspace IDs and descriptions in `config.json`. SQLite snapshots contain database state. Keep the installation configuration with your backups to preserve the current workspace identities and directory registrations.

## Build and package

On Windows, use Go 1.26 or later and PowerShell. Node.js is required for the frontend checks. The build script uses the pinned `go-winres` tool to generate the embedded Windows icon from `web/logo.png`. Go downloads the tool if it is absent from the module cache.

```powershell
go vet -tags gui ./...
go vet -tags mcp ./...
node --check web/app.js
node --check web/i18n.js
node --test tests/*.test.cjs
.\build.ps1
.\release\infra-ai-manager-mcp.exe version
.\package-release.ps1
```

`build.ps1` runs Go tests for both build tags and writes both executables to `release/`. `package-release.ps1` rebuilds the programs, checks that the MCP version is `v3.0.0`, and creates the ZIP plus its SHA-256 output.

Frontend checks verify catalog key and placeholder parity across all supported languages, direct translation calls, static accessibility labels, application-owned GUI error messages, parameter preservation and validation feedback. GUI-tagged Go tests also verify that native messages and embedded browser assets consume the shared catalog.

The script packages only the following files at the archive root:

- `release/infra-ai-manager.exe` and `release/infra-ai-manager-mcp.exe`
- `README.md`, `README_CN.md`, `CHANGELOG.md`, `MCP-REFERENCE.md`, and `LICENSE`

The script leaves other files under `release/` out of the ZIP. Check the file list and copy the printed SHA-256 value to the release record before uploading.

## License

Infra AI Manager is distributed under the GNU General Public License v3.0. See [LICENSE](LICENSE).
