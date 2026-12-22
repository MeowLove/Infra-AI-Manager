package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

const mcpCommandHelp = `Infra AI Manager MCP

Read-only server and application inventory for Codex, Claude, and other agents.

USAGE
  infra-ai-manager-mcp.exe [-data-dir <dir>] [command]
  infra-ai-manager-mcp.exe help
  infra-ai-manager-mcp.exe version

  Start without a command to use MCP over stdio (JSON-RPC).
  help, -h, --help    Show this help
  version             Show the application version
  -data-dir <dir>     Override the data directory beside the executable

ONE-SHOT QUERIES
  list
    Show server identity, environment, tags, IP settings, provider, region,
    OS/version, CPU cores, memory and disk.

  search <query>
    Search visible operational metadata by server name, ID, IP, MAC, rack,
    purpose, provider, region, OS, resources, notes or verification date.
    Search ignores case and accepts substrings. Every space-separated term
    must match. Word terms of 4-128 letters or digits tolerate one insertion,
    deletion, replacement or adjacent transposition within a word of up to
    256 characters. Short terms and punctuation use literal matching.
    Owner, serial number, purchase/warranty information, backup location,
    private notes and access methods are excluded from matching and results.
    Use passwd to read server credentials.

  passwd <hostname|server-id|IP> --code <code>
    Read enabled non-private connection methods and credentials for one server.
    Private methods are excluded even with authorization.
    Supply a full hostname, server ID, or public/private IPv4 or IPv6 address.
    The query must match exactly one server included in the code's scope. Get
    the scoped code from the desktop app.
    Add --protocol SSH|RDP|VNC|"Web Console"|WinRM|Other to select one method.

  apps [query]
    Without a query, show identity, status, purpose and associated server.
    With a query, show operational details matched by name, ID, purpose, URL,
    environment, tags, or server name. It uses the same search rules as search.
    Credentials and private notes are excluded.

  app-passwd <application-id|name> --code <code>
    Read login details for one application included in the code's scope.
    Prefer the exact application ID shown by apps.

  Inventory commands list, search and apps accept --environment <value> and
  --tag <value> for exact case-insensitive filters. Filters combine with search
  terms. Search also matches
  environment, tags and explicitly shared reference paths. References contain
  path metadata only. Backup locations and unshared references remain GUI-only.

MCP TOOLS
  get_workspace           Read this process's workspace ID and description
  list_servers            List server summaries
  search_servers          Search server metadata
  list_applications       List application summaries
  search_applications     Search application metadata
  unlock_credentials      Use the desktop code to authorize this process
  get_server_access       Read credentials by full hostname, server ID, or IP
  get_application_access  Read login details for one application

RECOMMENDED AGENT WORKFLOW
  1. Call get_workspace and confirm the fixed workspace matches the task or
     project rules. Ask the user if ownership is unclear.
  2. Call list_servers or list_applications for an overview. Use search_servers
     or search_applications to find records and read operational details.
  3. Use remembered fragments as query terms. Search ignores case, accepts
     substrings and tolerates one typo in word terms of 4-128 characters.
     Every space-separated term must match a searchable field. Use exact
     environment and tag filters to narrow results.
     With no matches, shorten the query or relax filters. With multiple matches,
     inspect IDs, names and resource relationships to identify the target.
     MCP application tools also accept an exact server_id to limit results.
  4. Treat search results as metadata. Use an exact resource ID for credential
     lookups after confirming the resource and authorization scope.
  5. Reuse the active desktop code already provided by the user for this task.
     Ask for a code if none is available for the requested resource.
  6. Call unlock_credentials with that code in each new or restarted MCP process.
  7. Call get_server_access or get_application_access. For servers, use a full
     hostname, server ID, or complete IP address. Add protocol when needed.
  8. Use separately authorized SSH, RDP, VNC, WinRM, or web tools for remote
     actions. This MCP does not open remote sessions.

On AUTHORIZATION_REQUIRED, call unlock_credentials with the same active user-provided code
and retry the credential request once. Follow the specific error guidance if
the retry fails. Unlock responses include expires_at and expires_in.
AUTHORIZATION_EXPIRED indicates expiry. AUTHORIZATION_REVOKED indicates a
removed grant. AUTHORIZATION_SCOPE_MISMATCH needs a code covering the resource.
AUTHORIZATION_CODE_UNAVAILABLE means the submitted code could not be verified.

This MCP only reads inventory and credentials. It never opens or executes a
remote SSH, RDP, VNC, WinRM, or other session. Credential access is authorized
until the code's expiry time, measured from generation in the desktop app.
Private notes, server owner, serial number and purchase/warranty information
are never exposed. Private access methods cannot be retrieved with any code.
`

func runMCPCommand(dataDir string, arguments []string) error {
	command := strings.ToLower(arguments[0])
	if command == "version" {
		fmt.Println("Infra AI Manager " + appVersion)
		return nil
	}
	if command == "help" || command == "-h" || command == "--help" {
		fmt.Print(mcpCommandHelp)
		return nil
	}
	if command != "list" && command != "search" && command != "passwd" && command != "apps" && command != "app-passwd" {
		return fmt.Errorf("unknown command %q\n\n%s", arguments[0], mcpCommandHelp)
	}

	server, err := newReadOnlyMCPServer(dataDir)
	if err != nil {
		return err
	}
	defer server.store.DB.Close()

	var toolName string
	toolArgs := map[string]string{}
	if command == "list" || command == "search" || command == "apps" {
		filtered := []string{arguments[0]}
		for index := 1; index < len(arguments); index++ {
			argument := arguments[index]
			if argument != "--environment" && argument != "--tag" {
				filtered = append(filtered, argument)
				continue
			}
			key := strings.TrimPrefix(argument, "--")
			if index+1 >= len(arguments) || toolArgs[key] != "" || strings.TrimSpace(arguments[index+1]) == "" || strings.HasPrefix(arguments[index+1], "--") {
				return fmt.Errorf("%s requires one nonempty value", argument)
			}
			index++
			toolArgs[key] = arguments[index]
		}
		arguments = filtered
	}
	switch command {
	case "list":
		if len(arguments) != 1 {
			return errors.New("list does not accept additional arguments")
		}
		toolName = "list_servers"
	case "search":
		query := strings.TrimSpace(strings.Join(arguments[1:], " "))
		if query == "" {
			return errors.New("search requires a server name, ID, IP or visible operational field")
		}
		toolName = "search_servers"
		toolArgs["query"] = query
	case "passwd":
		queryParts := make([]string, 0, len(arguments)-1)
		code := ""
		protocol := ""
		for index := 1; index < len(arguments); index++ {
			if arguments[index] == "--code" {
				if index+1 >= len(arguments) || code != "" {
					return errors.New("passwd requires exactly one --code <code>")
				}
				code = arguments[index+1]
				index++
				continue
			}
			if arguments[index] == "--protocol" {
				if index+1 >= len(arguments) || protocol != "" {
					return errors.New("passwd requires at most one --protocol <protocol>")
				}
				protocol = arguments[index+1]
				index++
				continue
			}
			queryParts = append(queryParts, arguments[index])
		}
		query := strings.TrimSpace(strings.Join(queryParts, " "))
		if query == "" || strings.TrimSpace(code) == "" {
			return errors.New("usage: passwd <hostname|server-id|IP> --code <code>")
		}
		unlockArgs, _ := json.Marshal(map[string]any{"name": "unlock_credentials", "arguments": map[string]string{"code": code}})
		if _, err := server.callTool(context.Background(), unlockArgs); err != nil {
			return err
		}
		toolName = "get_server_access"
		toolArgs["query"] = query
		if strings.TrimSpace(protocol) != "" {
			toolArgs["protocol"] = strings.TrimSpace(protocol)
		}
	case "apps":
		toolName = "list_applications"
		if query := strings.TrimSpace(strings.Join(arguments[1:], " ")); query != "" {
			toolName = "search_applications"
			toolArgs["query"] = query
		}
	case "app-passwd":
		queryParts := make([]string, 0, len(arguments)-1)
		code := ""
		for index := 1; index < len(arguments); index++ {
			if arguments[index] == "--code" {
				if index+1 >= len(arguments) || code != "" {
					return errors.New("app-passwd requires exactly one --code <code>")
				}
				code = arguments[index+1]
				index++
				continue
			}
			queryParts = append(queryParts, arguments[index])
		}
		query := strings.TrimSpace(strings.Join(queryParts, " "))
		if query == "" || strings.TrimSpace(code) == "" {
			return errors.New("usage: app-passwd <application-id|name> --code <code>")
		}
		unlockArgs, _ := json.Marshal(map[string]any{"name": "unlock_credentials", "arguments": map[string]string{"code": code}})
		if _, err := server.callTool(context.Background(), unlockArgs); err != nil {
			return err
		}
		toolName = "get_application_access"
		toolArgs["query"] = query
	}

	params, err := json.Marshal(map[string]any{"name": toolName, "arguments": toolArgs})
	if err != nil {
		return fmt.Errorf("encode MCP query: %w", err)
	}
	result, err := server.callTool(context.Background(), params)
	if err != nil {
		return err
	}
	if result.IsError {
		return errors.New(result.Content[0]["text"])
	}
	for _, item := range result.Content {
		fmt.Println(item["text"])
	}
	return nil
}

func newReadOnlyMCPServer(dataDir string) (*mcpServer, error) {
	configPath, err := applicationConfigPath()
	if err != nil {
		return nil, err
	}
	return newReadOnlyMCPServerWithConfig(dataDir, configPath)
}

func newReadOnlyMCPServerWithConfig(dataDir, configPath string) (*mcpServer, error) {
	store, err := OpenReadOnlyStore(dataDir)
	if err != nil {
		return nil, err
	}
	config, err := readApplicationConfig(configPath)
	if err != nil {
		store.DB.Close()
		return nil, err
	}
	workspace, err := workspaceIdentityFor(config, filepath.Join(filepath.Dir(configPath), "data"), store.DataDir)
	if err == nil {
		workspace.Description, err = store.WorkspaceDescription(context.Background())
	}
	if err != nil {
		store.DB.Close()
		return nil, err
	}
	return &mcpServer{store: store, workspace: workspace}, nil
}
