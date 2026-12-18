# Infra AI Manager

Infra AI Manager is a local inventory for servers, applications, and connection methods. A Windows desktop application manages records and backups. A separate, read-only MCP server lets Codex, Claude, and other AI agents search inventory data and retrieve credentials after a short-lived user authorization.

[简体中文](README_CN.md)

The MCP server does not modify inventory records or open remote sessions. The AI agent uses the connection details with its own approved tools.

## Features

- Windows desktop GUI using Microsoft Edge WebView2
- Portable SQLite database stored beside the application
- Multiple connection methods per server, including SSH, RDP, VNC, WinRM, and web consoles
- Select a server's primary IP type and let individual connections follow it or use a custom address
- Separate MCP and one-shot CLI executables
- Read-only MCP inventory tools with multiple, scoped, time-limited credential authorizations
- Local database integrity checks, backups, and restore support

## Run

Download and extract the Windows release package. Start `infra-ai-manager.exe` to open the desktop interface. Configure your MCP host to start `infra-ai-manager-mcp.exe` using standard stdio transport.

The desktop GUI creates and initializes its `data` directory beside the executable. The MCP server is read-only and requires an existing `servers.sqlite`. Start the GUI once to initialize the database, or configure the MCP host with `-data-dir <directory>` pointing to the directory containing the database. Keep the GUI and MCP executables pointed at the same data directory.

Run `infra-ai-manager-mcp.exe help` for one-shot CLI commands. With no arguments, it waits for MCP JSON-RPC messages on stdin and writes protocol responses to stdout. For a custom database location, set the MCP host's `args` to `["-data-dir", "<directory>"]`, pointing to the directory that contains `servers.sqlite`.

### Connection addresses

Choose public IPv4, public IPv6, or private IP as the server's primary IP type. The selected field must contain one valid IP address. A connection using **Server primary IP** follows changes to that address. A connection using **Custom address** keeps its own IP, hostname, or web-console URL. If the selected primary address is missing or invalid, the GUI displays a prompt and cannot copy a connection command until the address is corrected. MCP and CLI return an empty connection `host` in that case.

Existing connections migrate to **Custom address** to preserve their saved targets. Switch a connection to **Server primary IP** when it should follow the server setting. Existing servers initially use automatic selection of the first valid public IPv4, public IPv6, or private IP. Select an explicit type to control which address is used.

When adding a connection, Windows suggests RDP on port 3389. Other operating systems suggest SSH on port 22. You can select any supported protocol. Changing the operating system preserves existing connection protocols. IPv6 endpoints include brackets where the connection format requires them.

### WebView2 storage

The desktop GUI reuses `<data-dir>/webview2/profile/` across launches. Multiple desktop windows using the same data directory share this profile. The **Backups/Restore** page shows the total logical file size and location of the `webview2` directory, including historical per-launch subdirectories.

At startup, usage above 500 MiB triggers a dismissible reminder. SQLite stores the last reminder time, with an interval of at least 30 days shared across launches and concurrent windows. Storage inspection runs separately from inventory loading. A failed inspection can be retried by reopening the storage page.

For manual cleanup, close all desktop windows using that data directory and wait for their WebView2 processes to exit. Move historical `<process-id>-<random>` subdirectories to a controlled backup location before verifying the application again. Rebuilding `profile/` resets browser caches, preferences, and local storage. Limit cleanup to the displayed `webview2` directory.

### Codex configuration

```toml
[mcp_servers.infra-ai-manager]
command = "C:\\path\\to\\infra-ai-manager-mcp.exe"
args = []
```

### Claude Desktop configuration

```json
{
  "mcpServers": {
    "infra-ai-manager": {
      "command": "C:\\path\\to\\infra-ai-manager-mcp.exe",
      "args": []
    }
  }
}
```

## Credential handling

SQLite and its backups contain plaintext passwords and key material. The MCP process opens the database read-only. Ordinary list and search tools omit credentials and remain available without a code. In the desktop application's **AI Authorization** page, select one or more servers and applications for each five-minute code. Provide the code to the Agent when requested. A server selection grants server connection credentials only. Application credentials require their own application selection. Multiple codes can remain active at the same time, and each can be revoked immediately. Treat the data directory and backups as sensitive.

Search resources by name or ID, select the required cards, and review the selection totals. An optional purpose helps identify the authorization later. Choose **Generate authorization code**, then **Copy authorization code**. The code appears only in the current view. The active authorizations list shows the scope and expiry time, with an action to revoke each code.

See [MCP-REFERENCE.md](MCP-REFERENCE.md) for exact commands, query matching, tool inputs, and returned fields.

## Build from source

Requirements are Go 1.26 or later and Windows with the WebView2 Runtime for the desktop GUI.

```powershell
go test -tags gui ./...
go test -tags mcp ./...
go vet -tags gui ./...
go vet -tags mcp ./...
node --check web/app.js
node --test tests/*.test.cjs
./build.ps1
```

The build script writes executables to `release/` inside the repository root, regardless of the current working directory. That directory is ignored by Git because binaries are generated artifacts. Runtime data is stored beside each executable in `release/data/` when launched from the build output.

Build tags keep the MCP executable independent of WebView2 and the GUI write API.

## License

Infra AI Manager is distributed under the GNU General Public License v3.0. See [LICENSE](LICENSE).
