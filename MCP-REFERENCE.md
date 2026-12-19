# Infra AI Manager MCP Reference

This document is the review sheet for the read-only MCP interface. The MCP
process uses JSON-RPC over stdin/stdout. One-shot CLI commands print the inner
JSON value directly. MCP tool calls return the same value in
`result.content[0].text`. JSON properties follow a stable order that starts
with identity and operational fields, then connection details, then secondary
inventory and maintenance fields.

## CLI commands

| Command | Input and matching | Output |
| --- | --- | --- |
| `help`, `-h`, `--help` | No query | English usage and tool summary. |
| `version` | No query | Print the application version. |
| `list` | No query | Every server with `name_en`, `name_zh`, `status`, `type`, `purpose`, `primary_ip_type`, `public_ipv4`, `public_ipv6`, `private_ip`, then enabled non-secret `access_methods` (`id`, `protocol`, `auth_mode`, `host`, `port`, `domain`, `primary`, `notes`). No account, password, or key fields. |
| `search <query>` | Case-insensitive substring over server names in both languages, ID, purpose, provider, region, IP text fields, and access-method protocol, authentication mode, host, or port. | Server metadata in this order: `id`, `name_en`, `name_zh`, `status`, `type`, `purpose`, `primary_ip_type`, IP addresses, enabled non-secret `access_methods`, host server, provider, region, owner, operating system and resources, backup and verification data, notes, timestamps. Access methods use `id`, `protocol`, `auth_mode`, `host`, `port`, `domain`, `primary`, `notes`. Account, password, public key, private key, and key passphrase fields are omitted. Use `passwd` for credentials. |
| `passwd <hostname\|server-id\|IP> --code <code> [--protocol <protocol>]` | Case-insensitive exact hostname or server ID, or one complete IPv4/IPv6 address. Address matching also checks labeled and multi-line private-IP fields and access-method hosts. Purpose, provider, region, partial IP fragments, and arbitrary metadata do not match. Exactly one server is required. `--protocol` optionally filters `SSH`, `RDP`, `VNC`, `WinRM`, `Web Console`, or `Other`. | Returns server identity (`id`, `name_en`, `name_zh`) and addresses, then enabled access methods. Each method lists `id`, `protocol`, `auth_mode`, `host`, `port`, `username`, `domain`, `primary`, `password`, `public_key`, `private_key`, `key_passphrase`, `last_verified`, and `notes`. `auth_mode` for SSH is `password`, `key`, or `password_and_key`. Requires a valid desktop code. |
| `apps [query]` | Optional case-insensitive substring over application name, ID, purpose, URL, or related server names in both languages. | Application metadata in this order: `id`, `name`, `status`, `purpose`, `server_id`, `server_name_en`, `server_name_zh`, `url`, `port`, deployment and platform details, maintenance details, notes, timestamps. Account and password fields are omitted. This is the CLI equivalent of `search_applications`. |
| `app-passwd <application-id\|name> --code <code>` | Prefer an exact application ID from `apps`. A name query must match exactly one application. | Application URL, port, username, and secret after desktop authorization. This is the CLI equivalent of `get_application_access`. |

`--data-dir <dir>` may be placed before the command for any CLI command. It
selects the directory containing `servers.sqlite`.

The desktop application generates server, application, and connection-method IDs. Server records expose separate `name_en` and `name_zh` values, CPU model as `cpu_model`, and core count as `cpu`. Applications include related server names as `server_name_en` and `server_name_zh`. Connections include `address_mode` before `host`. Its value is `primary` or `custom`. Server responses include the required `primary_ip_type` before their IP fields, with `ipv4`, `ipv6`, or `private`. For `primary` connections, `host` is resolved from the current server address. An unavailable or invalid primary IP produces an empty `host`. Agents should request an address correction before connecting. Custom hosts retain their saved value.

## MCP protocol methods

`initialize`, `ping`, `notifications/*`, and `tools/list` are protocol control
messages. `tools/call` dispatches one of the six tools below. The control
messages do not read credentials. `initialize` describes the tools and tells
the Agent to use metadata searches first, then ask the user for a desktop
authorization code that includes the requested resource.

| Tool | Required input | Matching and returned fields |
| --- | --- | --- |
| `list_servers` | None | Same server summary fields and order as CLI `list`, including `name_en`, `name_zh`, `cpu_model`, `cpu`, and enabled non-secret `access_methods` with `auth_mode`. |
| `search_servers` | `query` | Same metadata substring search and ordered server metadata fields as CLI `search`. It also matches CPU model and access-method protocol, authentication mode, host, or port. Credential fields are never present. |
| `search_applications` | Optional `query`, optional `server_id` | `query` is a case-insensitive substring over application name, ID, purpose, URL, and related server names in both languages. `server_id` restricts by exact server ID. Returns application metadata only: `id`, `name`, `status`, `purpose`, `server_id`, `server_name_en`, `server_name_zh`, `url`, `port`, `deployment_mode`, `platform`, `data_directory`, `config_directory`, `dependencies`, `backup_method`, `auto_update`, `runbook`, `last_verified`, `notes`, `created_at`, and `updated_at`. `admin_username` and `admin_secret` are omitted. |
| `unlock_credentials` | `code` | Verifies a short-lived code generated by the desktop app. A successful response is `{"status":"authorized","expires_in":"5 minutes"}` for this MCP process. The code's server and application scope is enforced on every credential read. |
| `get_server_access` | `query`, optional `protocol` | Requires an authorization whose server scope includes the matched server. Uses the exact hostname, server ID, or full IP matching described for CLI `passwd`. Requires exactly one result and returns server identity (`id`, `name_en`, `name_zh`) and addresses followed by enabled access methods in connection, account, credential, and verification order. `protocol` filters the returned methods. |
| `get_application_access` | `query` | Requires an authorization whose application scope includes the matched application. Searches application metadata and requires exactly one result. Returns `id`, `name`, `server_id`, `server_name_en`, `server_name_zh`, `url`, `port`, `admin_username`, and `admin_secret` in that order. |

An empty query is rejected by credential tools. Zero matches and multiple
matches return an error that asks the Agent to refine the query. The MCP
process opens SQLite read-only and has no create, update, delete, import,
backup, restore, or SSH execution tool.

## Recommended Agent workflow

1. Call `list_servers` for an overview.
2. Call `search_servers` to identify one server and inspect its non-secret metadata and connection methods.
3. Call `search_applications` to find application metadata. Account and password fields are omitted.
4. Ask the user for a five-minute code that includes the requested server or application.
5. Call `unlock_credentials`.
6. Call `get_server_access` or `get_application_access`. For servers, provide a full hostname, server ID, or complete IP address. Add `protocol` when one connection method is required.
7. Use the returned details with the Agent's own SSH, RDP, VNC, WinRM, or web tools. This MCP does not open remote sessions.
