# Infra AI Manager MCP Reference

The MCP process uses JSON-RPC over stdin/stdout. One-shot CLI commands print
the JSON value directly. MCP tool calls return the same value in
result.content[0].text.

## Workspace configuration

Workspace IDs and directory registrations are read from executable-adjacent `config.json`. Descriptions are read from `workspace_metadata` in SQLite schema 20. This release requires schema 20. Initialize new inventories in the GUI before starting MCP. Each MCP process resolves its identity at startup and keeps its explicit inventory target. Restart the MCP client after configuration changes.

The GUI generates the following TOML structure. The Agent can read the description with `get_workspace`.

```toml
# Infra AI Manager Workspace description: Company infrastructure
[mcp_servers.infra-ai-manager-company]
command = "C:\\Infra-AI-Manager\\infra-ai-manager-mcp.exe"
args = ["-data-dir", "D:\\Infrastructure\\Company"]
```

The template uses the configured ID as the suffix. An empty default ID uses `[mcp_servers.infra-ai-manager]`. Keep both executables beside the same configuration file so GUI and MCP resolve the same identity. Protocol names, tool names, JSON field names and protocol guidance use English. Workspace descriptions preserve user-authored text.

## Information tiers

Each MCP process opens one fixed data directory and reads `config.json` beside its executable. `get_workspace` returns its configured `id`, display `name`, database `description`, and generated `mcp_name`. An unregistered directory has an empty ID and binding name. Register it in the GUI before generating its MCP template. Initialization identifies the workspace by name and binding. Binding names use `infra-ai-manager` for an empty default ID and `infra-ai-manager-<id>` for a configured ID. The GUI-generated template includes the description as a TOML comment and fixes the inventory with `-data-dir`. GUI switches leave existing MCP processes connected to their original inventories. Restart MCP after editing IDs or descriptions. Confirm the intended workspace before querying when the task or project rules require a particular inventory. Ask the user when ownership is unclear. Each connected MCP can expose its permitted metadata without a credential code. Credential authorization belongs to that inventory database and that MCP process.

| Tier | Tool | Returned fields |
| --- | --- | --- |
| Server overview | list_servers / CLI list | All basic fields including id, name_en, name_zh, status, type, purpose, environment and tags. Network overview includes primary_ip_type, public_ipv4, public_ipv6, private_ip, provider and region. Resources include operating_system, os_version, cpu, memory_mb and disk_gb. Each server also includes linked application summaries with id, name, status and purpose. |
| Server operational detail | search_servers / CLI search <query> | Basic fields plus all network/location fields except owner, including MAC address, all system/resource fields including cpu_model, last_verified, notes, and record timestamps. Each matching server also includes linked application summaries with id, name, status, and purpose. It excludes owner, serial_number, purchase_warranty_info, backup_location, private_notes, and every access-method field. |
| Application overview | list_applications / CLI apps | id, name, status, purpose, environment, tags, server_id, server_name_en and server_name_zh. |
| Application operational detail | search_applications / CLI apps <query> | Application overview fields plus url, port, deployment_mode, platform, data_directory, config_directory, dependencies, backup_method, auto_update, runbook, last_verified, notes, created_at, and updated_at. Administrator credentials and private_notes are excluded. |
| Server credentials | get_server_access / CLI passwd | Server identity and primary/public/private IP fields, followed by enabled non-private access methods. Each method returns id, protocol, auth_mode, address_mode, host, port, username, domain, primary, password, public_key, private_key, key_passphrase, last_verified, and notes. |
| Application credentials | get_application_access / CLI app-passwd | id, name, server_id, server_name_en, server_name_zh, url, port, admin_username, and admin_secret. |

Server owner, serial number, purchase and warranty information, backup
location, and private notes are never exposed or searchable by MCP/CLI.
Applications also have private notes, which are never exposed or searchable.
A server access method marked private is omitted in full from credential
results. Its host cannot be used to locate a server for credential retrieval.
These exclusions remain in force after authorization.

## MCP tools

All four inventory list/search tools accept optional `environment` and `tag` strings. Each filter is an exact, case-insensitive match. Both filters apply together with the query and associated-server filter. Each resource stores its own optional environment and tags. Overview and operational responses include `environment` and `tags`. Operational detail responses also include explicitly shared `references` with `label`, `kind`, `path` and `share_with_mcp`. Search matches shared reference labels and paths. Relative paths use the MCP executable directory. File access requires separately authorized tools. Unshared references and application backup locations remain GUI-only.

Search ignores case and matches substrings. Whitespace separates terms. Every term must match a searchable field, and terms may match different fields in any order. Word terms containing only letters or digits, with 4–128 characters, tolerate one insertion, deletion, replacement or adjacent transposition within a word of up to 256 characters. Short terms and terms containing punctuation use literal substring matching. Wildcard characters are literal. For example, `FIN prodution` can match the tag `Finance` and environment `Production`. The exact filters `environment: "production"` and `tag: "finance"` can narrow the same result. Results retain their JSON array format, including an empty array when nothing matches.

CLI `list`, `search` and `apps` accept the same filters through `--environment <value>` and `--tag <value>`.

```text
infra-ai-manager-mcp.exe list --environment production --tag finance
infra-ai-manager-mcp.exe search service --tag finance
infra-ai-manager-mcp.exe apps --environment staging
```

| Tool | Input | Behavior |
| --- | --- | --- |
| get_workspace | None | Returns the fixed workspace identity. It reads local workspace metadata without modifying SQLite. |
| list_servers | Optional environment, tag | Lists server overview fields and minimal summaries of applications linked to each server. |
| search_servers | Required query, optional environment, tag | Case-insensitive multi-term substring and bounded typo-tolerant search over the server operational fields. Linked application summaries are included in results. Matching uses the server's fields. |
| list_applications | Optional server_id, environment, tag | Lists application overview fields. |
| search_applications | Optional query, server_id, environment, tag | Uses the same text-matching rules over application operational fields. Omit query for all details matching the filters. The server filter uses the exact server ID. |
| unlock_credentials | Required code | Verifies an active desktop code and authorizes this MCP process for its resource scope until the code's expiry time. Returns status, expires_in, expires_at (RFC 3339), and instructions. Reuse the same active user-provided code in each new or restarted MCP process. The user chooses 15 minutes (default), 1 hour, 6 hours, 12 hours, or a custom integer from 10 to 720 minutes at generation. |
| get_server_access | Required query, optional protocol | Requires one server within the authorization scope. Supply its exact English or Chinese server name, its ID, or a complete IPv4 or IPv6 address. An access method's DNS hostname works only if it matches a server name or ID. Private access methods are excluded from both matching and results. |
| get_application_access | Required query | Requires a uniquely matched application and a code whose application scope includes it. An exact application ID is recommended. |

### Agent workflow

1. Call `get_workspace` to confirm the task's workspace and binding. When ownership is ambiguous, ask the user which connected inventory applies.
2. Read an overview with `list_servers` or `list_applications`. Search directly when the task supplies useful fragments. Metadata queries can run before credential authorization.
3. Use `search_servers` or `search_applications` for operational details. Combine remembered terms with exact environment/tag filters. For applications, use a returned server ID as `server_id` when appropriate.
4. On an empty result, shorten the query or relax filters. For multiple results, inspect IDs, names, environment, tags and resource relationships before selecting the intended resource. Use the returned ID for credential retrieval. Server credential lookup accepts an exact name, ID or complete IP. Application credential lookup prefers an exact ID and otherwise searches permitted application metadata, requiring one match.
5. When the task needs credentials, reuse an active code already supplied by the user for that task. The desktop authorization must cover the selected server or application. Server and application scopes are separate.
6. Call `unlock_credentials` for this MCP process, then retrieve only the needed credentials with `get_server_access` or `get_application_access`. The success instructions cover task scope, remote authorization, and temporary credential cleanup. Delete temporary copies of credentials you created for this task when the task ends or authorization becomes invalid, whichever comes first. If needed again, retrieve them through MCP with valid authorization. Follow the recovery table below if authorization fails.
7. Use separately authorized tools for remote operations or referenced-file access. MCP returns inventory data and shared path metadata. It reads SQLite read-only.

GUI server lists search server fields. GUI application lists search application fields and the associated server identity. The AI authorization page also searches linked application metadata when selecting servers. Each surface uses its permitted fields, with shared matching rules for text queries.

### Authorization recovery

Use a code already provided by the user for the current task. Each MCP process keeps its own unlock state. New Agent sessions and MCP restarts require `unlock_credentials` with that same active code. Unlocking preserves the absolute expiry set when the code was generated.

Tool failures use `isError: true` and a stable prefix in `content[0].text`.

| Prefix | Meaning and next action |
| --- | --- |
| AUTHORIZATION_REQUIRED | This process has no unlock state. Unlock with the existing active user-provided code and retry the credential request once. Ask the user for an active code if none is available in this task. |
| AUTHORIZATION_EXPIRED | The known process deadline or stored authorization has expired. Use another active user-provided code covering the resource, or request a new desktop authorization. |
| AUTHORIZATION_REVOKED | An authorization previously unlocked by this process was revoked or removed. Use another active user-provided code covering the resource, or request a replacement. |
| AUTHORIZATION_SCOPE_MISMATCH | The authorization omits this resource. Unlock with an active user-provided code covering it and retry once. Ask the user to authorize the resource if no suitable code is available. |
| AUTHORIZATION_CODE_UNAVAILABLE | The submitted code could not be verified. It may be incorrect, expired, or revoked. Verify the submitted value and use another active user-provided code or ask the user for one. Expired and revoked rows are deleted, so their former state may be unavailable during a fresh unlock. |

Follow the specific error guidance if the single recovery attempt fails. Use only codes the user has provided for this task. Keep code values out of logs and error messages.

Credential retrieval also works through the CLI after supplying the desktop
code:

```text
infra-ai-manager-mcp.exe passwd <hostname|server-id|IP> --code <code> [--protocol SSH]
infra-ai-manager-mcp.exe app-passwd <application-id|name> --code <code>
```

The apps command lists application overviews without a query and returns
operational details when a query is provided. The MCP process opens SQLite
read-only. It does not modify inventory or execute remote sessions.
