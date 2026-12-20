# Infra AI Manager MCP Reference

The MCP process uses JSON-RPC over stdin/stdout. One-shot CLI commands print
the JSON value directly. MCP tool calls return the same value in
result.content[0].text.

## Information tiers

| Tier | Tool | Returned fields |
| --- | --- | --- |
| Server overview | list_servers / CLI list | All basic fields: id, name_en, name_zh, status, type, purpose. Network overview: primary_ip_type, public_ipv4, public_ipv6, private_ip, provider, region. Resources: operating_system, os_version, cpu, memory_mb, disk_gb. |
| Server operational detail | search_servers / CLI search <query> | Basic fields plus all network/location fields except owner, including MAC address, all system/resource fields including cpu_model, last_verified, notes, and record timestamps. It excludes owner, serial_number, purchase_warranty_info, backup_location, private_notes, and every access-method field. |
| Application overview | list_applications / CLI apps | id, name, status, purpose, server_id, server_name_en, server_name_zh. |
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

| Tool | Input | Behavior |
| --- | --- | --- |
| list_servers | None | Lists server overview fields. |
| search_servers | Required query | Case-insensitive substring search over fields returned by server operational detail. Sensitive fields and access methods do not participate in matching. |
| list_applications | Optional server_id | Lists application overview fields. |
| search_applications | Optional query, optional server_id | Searches all returned application operational-detail fields. Private notes and administrator credentials do not participate in matching. The server filter uses the exact server ID. |
| unlock_credentials | Required code | Verifies an active desktop code and authorizes this MCP process for its resource scope until the code's expiry time. The user chooses 15 minutes (default), 1 hour, 6 hours, 12 hours, or a custom integer from 10 to 720 minutes at generation. |
| get_server_access | Required query, optional protocol | Requires a uniquely matched server and a code whose server scope includes it. The query must be an exact server name or ID, or a complete IP address. Private access methods are never returned. |
| get_application_access | Required query | Requires a uniquely matched application and a code whose application scope includes it. An exact application ID is recommended. |

Credential retrieval also works through the CLI after supplying the desktop
code:

```text
infra-ai-manager-mcp.exe passwd <hostname|server-id|IP> --code <code> [--protocol SSH]
infra-ai-manager-mcp.exe app-passwd <application-id|name> --code <code>
```

The apps command lists application overviews without a query and returns
operational details when a query is provided. The MCP process opens SQLite
read-only. It does not modify inventory or execute remote sessions.
