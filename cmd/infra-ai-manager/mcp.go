package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type mcpResponse struct {
	JSONRPC string       `json:"jsonrpc"`
	ID      any          `json:"id"`
	Result  any          `json:"result,omitempty"`
	Error   *mcpRPCError `json:"error,omitempty"`
}

type mcpRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpToolResult struct {
	Content []map[string]string `json:"content"`
	IsError bool                `json:"isError,omitempty"`
}

type serverListResult struct {
	ID              string                    `json:"id"`
	NameEn          string                    `json:"name_en"`
	NameZh          string                    `json:"name_zh"`
	Status          string                    `json:"status"`
	Type            string                    `json:"type"`
	Purpose         string                    `json:"purpose"`
	Environment     string                    `json:"environment"`
	Tags            []string                  `json:"tags"`
	PrimaryIPType   string                    `json:"primary_ip_type"`
	PublicIPv4      string                    `json:"public_ipv4"`
	PublicIPv6      string                    `json:"public_ipv6"`
	PrivateIP       string                    `json:"private_ip"`
	Provider        string                    `json:"provider"`
	Region          string                    `json:"region"`
	OperatingSystem string                    `json:"operating_system"`
	OSVersion       string                    `json:"os_version"`
	CPU             string                    `json:"cpu"`
	MemoryMB        string                    `json:"memory_mb"`
	DiskGB          string                    `json:"disk_gb"`
	Applications    []serverApplicationResult `json:"applications"`
}

type serverApplicationResult struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	Purpose string `json:"purpose"`
}

type serverMetadataResult struct {
	ID              string                    `json:"id"`
	NameEn          string                    `json:"name_en"`
	NameZh          string                    `json:"name_zh"`
	Status          string                    `json:"status"`
	Type            string                    `json:"type"`
	Purpose         string                    `json:"purpose"`
	Environment     string                    `json:"environment"`
	Tags            []string                  `json:"tags"`
	PrimaryIPType   string                    `json:"primary_ip_type"`
	PublicIPv4      string                    `json:"public_ipv4"`
	PublicIPv6      string                    `json:"public_ipv6"`
	PrivateIP       string                    `json:"private_ip"`
	HostServerID    string                    `json:"host_server_id"`
	Provider        string                    `json:"provider"`
	Region          string                    `json:"region"`
	RackPosition    string                    `json:"rack_position"`
	MACAddress      string                    `json:"mac_address"`
	OperatingSystem string                    `json:"operating_system"`
	OSVersion       string                    `json:"os_version"`
	CPU             string                    `json:"cpu"`
	CPUModel        string                    `json:"cpu_model"`
	MemoryMB        string                    `json:"memory_mb"`
	DiskGB          string                    `json:"disk_gb"`
	LastVerified    string                    `json:"last_verified"`
	Notes           string                    `json:"notes"`
	CreatedAt       string                    `json:"created_at"`
	UpdatedAt       string                    `json:"updated_at"`
	Applications    []serverApplicationResult `json:"applications"`
	References      []ResourceReference       `json:"references"`
}

type serverAccessResult struct {
	ID            string                     `json:"id"`
	NameEn        string                     `json:"name_en"`
	NameZh        string                     `json:"name_zh"`
	PrimaryIPType string                     `json:"primary_ip_type"`
	PublicIPv4    string                     `json:"public_ipv4"`
	PublicIPv6    string                     `json:"public_ipv6"`
	PrivateIP     string                     `json:"private_ip"`
	AccessMethods []serverAccessMethodResult `json:"access_methods"`
}

type serverAccessMethodResult struct {
	ID            string `json:"id"`
	Protocol      string `json:"protocol"`
	AuthMode      string `json:"auth_mode"`
	AddressMode   string `json:"address_mode"`
	Host          string `json:"host"`
	Port          string `json:"port"`
	Username      string `json:"username"`
	Domain        string `json:"domain"`
	Primary       string `json:"primary"`
	Password      string `json:"password"`
	PublicKey     string `json:"public_key"`
	PrivateKey    string `json:"private_key"`
	KeyPassphrase string `json:"key_passphrase"`
	LastVerified  string `json:"last_verified"`
	Notes         string `json:"notes"`
}

type applicationListResult struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Status       string   `json:"status"`
	Purpose      string   `json:"purpose"`
	Environment  string   `json:"environment"`
	Tags         []string `json:"tags"`
	ServerID     string   `json:"server_id"`
	ServerNameEn string   `json:"server_name_en"`
	ServerNameZh string   `json:"server_name_zh"`
}

type applicationMetadataResult struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	Status          string              `json:"status"`
	Purpose         string              `json:"purpose"`
	Environment     string              `json:"environment"`
	Tags            []string            `json:"tags"`
	ServerID        string              `json:"server_id"`
	ServerNameEn    string              `json:"server_name_en"`
	ServerNameZh    string              `json:"server_name_zh"`
	URL             string              `json:"url"`
	Port            string              `json:"port"`
	DeploymentMode  string              `json:"deployment_mode"`
	Platform        string              `json:"platform"`
	DataDirectory   string              `json:"data_directory"`
	ConfigDirectory string              `json:"config_directory"`
	Dependencies    string              `json:"dependencies"`
	BackupMethod    string              `json:"backup_method"`
	AutoUpdate      string              `json:"auto_update"`
	Runbook         string              `json:"runbook"`
	LastVerified    string              `json:"last_verified"`
	Notes           string              `json:"notes"`
	CreatedAt       string              `json:"created_at"`
	UpdatedAt       string              `json:"updated_at"`
	References      []ResourceReference `json:"references"`
}

type applicationAccessResult struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	ServerID      string `json:"server_id"`
	ServerNameEn  string `json:"server_name_en"`
	ServerNameZh  string `json:"server_name_zh"`
	URL           string `json:"url"`
	Port          string `json:"port"`
	AdminUsername string `json:"admin_username"`
	AdminSecret   string `json:"admin_secret"`
}

type credentialUnlockResult struct {
	Status       string `json:"status"`
	ExpiresIn    string `json:"expires_in"`
	ExpiresAt    string `json:"expires_at"`
	Instructions string `json:"instructions"`
}

const mcpAuthorizationWorkflow = "Authorization applies to this MCP process. For each new Agent session or restarted MCP process, call unlock_credentials with the same active user-provided code. On AUTHORIZATION_REQUIRED, reuse that code and retry the credential request once. Ask the user for a code only if none is available, or the available code cannot authorize the requested resource. The expiry time is fixed at generation. Follow the specific error guidance if a retry fails."

const mcpAuthorizationSuccessInstructions = "Use retrieved credentials only for the current task. Before taking remote action, verify that the user authorized the target and the specific operation. " +
	"Delete temporary copies of credentials you created for this task when the task ends or the authorization becomes invalid, whichever comes first. If needed again, retrieve them through MCP with valid authorization. " +
	mcpAuthorizationWorkflow

const mcpSearchGuidance = "Search ignores case and accepts substrings. Every space-separated term must match a searchable field. Word terms of 4-128 letters or digits tolerate one insertion, deletion, replacement or adjacent transposition within a word of up to 256 characters. Punctuation uses literal matching. Environment and tag filters match complete values and ignore case. "

type mcpServer struct {
	store           *Store
	workspace       workspaceIdentity
	authorizationMu sync.Mutex
	authorizedUntil time.Time
	authorizationID string
}

func runMCP(dataDir string) error {
	server, err := newReadOnlyMCPServer(dataDir)
	if err != nil {
		return err
	}
	defer server.store.DB.Close()
	return serveStdioMCP(context.Background(), os.Stdin, os.Stdout, server.handle)
}

func serveStdioMCP(ctx context.Context, input io.Reader, output io.Writer, handler func(context.Context, mcpRequest) (any, *mcpRPCError, bool)) error {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	writer := bufio.NewWriter(output)
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		var request mcpRequest
		if err := json.Unmarshal(scanner.Bytes(), &request); err != nil {
			if err := writeMCPResponse(writer, mcpResponse{JSONRPC: "2.0", ID: nil, Error: &mcpRPCError{Code: -32700, Message: "Parse error"}}); err != nil {
				return err
			}
			continue
		}
		if request.JSONRPC != "2.0" || request.Method == "" {
			if len(request.ID) != 0 {
				if err := writeMCPResponse(writer, mcpResponse{JSONRPC: "2.0", ID: requestID(request.ID), Error: &mcpRPCError{Code: -32600, Message: "Invalid request"}}); err != nil {
					return err
				}
			}
			continue
		}
		result, rpcError, notification := handler(ctx, request)
		if notification || len(request.ID) == 0 || string(request.ID) == "null" {
			continue
		}
		response := mcpResponse{JSONRPC: "2.0", ID: requestID(request.ID), Result: result, Error: rpcError}
		if err := writeMCPResponse(writer, response); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read MCP input: %w", err)
	}
	return nil
}

func writeMCPResponse(writer *bufio.Writer, response mcpResponse) error {
	encoded, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("encode MCP response: %w", err)
	}
	if _, err := writer.Write(append(encoded, '\n')); err != nil {
		return fmt.Errorf("write MCP response: %w", err)
	}
	return writer.Flush()
}

func requestID(raw json.RawMessage) any {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil
	}
	return value
}

func (s *mcpServer) handle(ctx context.Context, request mcpRequest) (any, *mcpRPCError, bool) {
	if strings.HasPrefix(request.Method, "notifications/") {
		return nil, nil, true
	}
	switch request.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(request.Params, &params)
		version := params.ProtocolVersion
		if version == "" {
			version = "2025-11-25"
		}
		return map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]string{"name": "infra-ai-manager", "version": appVersion},
			"instructions": fmt.Sprintf("Workspace %q. Codex binding %q. All tools query this fixed workspace. Confirm the workspace with get_workspace and use the binding specified by the task or project rules. Ask the user when workspace ownership is ambiguous. Description %q. ", s.workspace.Name, s.workspace.MCPName, s.workspace.Description) +
				"Use list_servers or list_applications for summaries. Use search_servers or search_applications for matching records and operational details. Results include environment and tags. " + mcpSearchGuidance +
				"On an empty result, shorten the query or remove filters. For multiple matches, inspect IDs, names and resource relationships to identify the intended resource. Use server_id to limit application results to a server. " +
				"Metadata queries need no credential code. When credentials are required, identify the resource first and use its exact ID when available. Call unlock_credentials with an active user-provided desktop code covering that resource, then call get_server_access or get_application_access. This MCP reads inventory and credentials only. Use separately authorized tools for remote actions. " + mcpAuthorizationWorkflow,
		}, nil, false
	case "ping":
		return map[string]any{}, nil, false
	case "tools/list":
		return map[string]any{"tools": mcpToolDefinitions()}, nil, false
	case "tools/call":
		result, err := s.callTool(ctx, request.Params)
		if err != nil {
			return mcpToolResult{Content: []map[string]string{{"type": "text", "text": err.Error()}}, IsError: true}, nil, false
		}
		return result, nil, false
	default:
		return nil, &mcpRPCError{Code: -32601, Message: "Method not found"}, false
	}
}

func mcpToolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "get_workspace",
			"description": "Return this MCP instance's fixed workspace ID, name, description and Codex binding name. Confirm the workspace matches the task before inventory or credential queries. Each configured instance has its own data directory and credential authorization.",
			"inputSchema": objectSchema(map[string]any{}, nil),
		},
		{
			"name":        "list_servers",
			"description": "List server identity, status, type, purpose, environment, tags, IP settings, provider, region, OS/version, CPU core count, memory and disk. Each server includes minimal summaries of its linked applications with ID, name, status and purpose. Use search_servers for matching and operational details. Private fields and access methods are excluded.",
			"inputSchema": objectSchema(map[string]any{"environment": stringSchema("Optional exact environment filter, case-insensitive"), "tag": stringSchema("Optional exact tag filter, case-insensitive")}, nil),
		},
		{
			"name":        "search_servers",
			"description": "Search server operational details. " + mcpSearchGuidance + "Each match includes environment, tags and minimal summaries of linked applications. Matching uses the server fields, including shared reference labels and paths. Owner, serial number, purchase/warranty information, backup location, private notes and access methods are excluded from matching and results.",
			"inputSchema": objectSchema(map[string]any{"query": stringSchema("Case-insensitive search terms from server name, ID, IP, purpose, environment, tag, shared reference path or operational details. Every space-separated term must match. Use list_servers when no query is known."), "environment": stringSchema("Optional exact environment filter, case-insensitive"), "tag": stringSchema("Optional exact tag filter, case-insensitive")}, []string{"query"}),
		},
		{
			"name":        "list_applications",
			"description": "List application identity, status, purpose, environment, tags and associated server identity. Use search_applications for matching and operational details.",
			"inputSchema": objectSchema(map[string]any{"server_id": stringSchema("Optional server ID to limit results"), "environment": stringSchema("Optional exact environment filter, case-insensitive"), "tag": stringSchema("Optional exact tag filter, case-insensitive")}, nil),
		},
		{
			"name":        "search_applications",
			"description": "Search application operational details including URLs, deployment, directories, dependencies, backup method, runbook, environment and tags. " + mcpSearchGuidance + "Omit query to list all operational details that match the filters. Administrator credentials and private notes are excluded from matching and results.",
			"inputSchema": objectSchema(map[string]any{
				"query":       stringSchema("Optional case-insensitive, typo-tolerant search terms from visible application operational details. Every space-separated term must match. Omit to list details."),
				"server_id":   stringSchema("Optional server ID to limit results"),
				"environment": stringSchema("Optional exact environment filter, case-insensitive"),
				"tag":         stringSchema("Optional exact tag filter, case-insensitive"),
			}, nil),
		},
		{
			"name":        "unlock_credentials",
			"description": "Unlock credential queries until the desktop code's expiry time (default 15 minutes, range 10-720 minutes). Returns expires_at and expires_in. " + mcpAuthorizationWorkflow,
			"inputSchema": objectSchema(map[string]any{"code": stringSchema("Existing active desktop code provided by the user for this task; reuse it after an MCP restart or in a new Agent session")}, []string{"code"}),
		},
		{
			"name":        "get_server_access",
			"description": "Return enabled non-private connection methods, usernames and secrets for one uniquely matched server in the authorization scope. Private methods are always excluded, including address matching. Each SSH method includes auth_mode. Provide a full server name, ID or IP. Optionally filter protocol. " + mcpAuthorizationWorkflow,
			"inputSchema": objectSchema(map[string]any{"query": stringSchema("Full hostname, server ID, or public/private IPv4 or IPv6 address"), "protocol": stringSchema("Optional protocol filter such as SSH, RDP, VNC, Web Console, WinRM, or Other")}, []string{"query"}),
		},
		{
			"name":        "get_application_access",
			"description": "Return login details for one uniquely matched application whose ID is included in the authorization scope. Prefer the application ID returned by search_applications. " + mcpAuthorizationWorkflow,
			"inputSchema": objectSchema(map[string]any{"query": stringSchema("Use the exact application ID returned by search_applications. Otherwise, searches permitted application operational metadata and requires exactly one match.")}, []string{"query"}),
		},
	}
}

func objectSchema(properties map[string]any, required []string) map[string]any {
	schema := map[string]any{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func stringSchema(description string) map[string]string {
	return map[string]string{"type": "string", "description": description}
}

func (s *mcpServer) callTool(ctx context.Context, raw json.RawMessage) (mcpToolResult, error) {
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return mcpToolResult{}, errors.New("tool call arguments are invalid")
	}
	var args map[string]string
	if len(params.Arguments) > 0 {
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			return mcpToolResult{}, errors.New("tool call arguments must be strings")
		}
	}
	var value any
	switch params.Name {
	case "get_workspace":
		value = s.workspace
	case "list_servers":
		servers, err := s.store.ListServers(ctx, "", "")
		if err != nil {
			return mcpToolResult{}, err
		}
		applications, err := s.store.ListApplications(ctx, "", "")
		if err != nil {
			return mcpToolResult{}, err
		}
		applicationsByServer := make(map[string][]serverApplicationResult)
		for _, application := range applications {
			if application.ServerID == "" {
				continue
			}
			applicationsByServer[application.ServerID] = append(applicationsByServer[application.ServerID], serverApplicationResult{
				ID: application.ID, Name: application.Name, Status: application.Status, Purpose: application.Purpose,
			})
		}
		items := make([]serverListResult, 0, len(servers))
		for _, server := range servers {
			if !matchesResourceFilters(server.Environment, server.Tags, args) {
				continue
			}
			items = append(items, serverListResult{
				Environment: server.Environment, Tags: server.Tags,
				ID: server.ID, NameEn: server.NameEn, NameZh: server.NameZh, Status: server.Status, Type: server.Type, Purpose: server.Purpose, PrimaryIPType: server.PrimaryIPType,
				PublicIPv4: server.PublicIPv4, PublicIPv6: server.PublicIPv6, PrivateIP: server.PrivateIP,
				Provider: server.Provider, Region: server.Region, OperatingSystem: server.OperatingSystem, OSVersion: server.OSVersion,
				CPU: server.CPU, MemoryMB: server.MemoryMB, DiskGB: server.DiskGB,
				Applications: applicationsByServer[server.ID],
			})
		}
		value = items
	case "search_servers":
		query := strings.TrimSpace(args["query"])
		if query == "" {
			return mcpToolResult{}, errors.New("search_servers requires a query. Use list_servers to see all servers")
		}
		servers, err := s.store.ListServers(ctx, "", "")
		if err != nil {
			return mcpToolResult{}, err
		}
		applications, err := s.store.ListApplications(ctx, "", "")
		if err != nil {
			return mcpToolResult{}, err
		}
		applicationsByServer := make(map[string][]serverApplicationResult)
		for _, application := range applications {
			if application.ServerID == "" {
				continue
			}
			applicationsByServer[application.ServerID] = append(applicationsByServer[application.ServerID], serverApplicationResult{
				ID: application.ID, Name: application.Name, Status: application.Status, Purpose: application.Purpose,
			})
		}
		items := make([]serverMetadataResult, 0, len(servers))
		for _, server := range servers {
			detail := serverMetadata(server)
			detail.Applications = applicationsByServer[server.ID]
			if matchesResourceFilters(server.Environment, server.Tags, args) && matchesServerMetadata(detail, query) {
				items = append(items, detail)
			}
		}
		value = items
	case "list_applications":
		applications, err := s.store.ListApplications(ctx, "", strings.TrimSpace(args["server_id"]))
		if err != nil {
			return mcpToolResult{}, err
		}
		items := make([]applicationListResult, 0, len(applications))
		for _, application := range applications {
			if !matchesResourceFilters(application.Environment, application.Tags, args) {
				continue
			}
			items = append(items, applicationListResult{
				Environment: application.Environment, Tags: application.Tags,
				ID: application.ID, Name: application.Name, Status: application.Status, Purpose: application.Purpose,
				ServerID: application.ServerID, ServerNameEn: application.ServerNameEn, ServerNameZh: application.ServerNameZh,
			})
		}
		value = items
	case "search_applications":
		applications, err := s.store.ListApplications(ctx, "", strings.TrimSpace(args["server_id"]))
		if err != nil {
			return mcpToolResult{}, err
		}
		items := make([]applicationMetadataResult, 0, len(applications))
		query := strings.TrimSpace(args["query"])
		for _, application := range applications {
			detail := applicationMetadata(application)
			if matchesResourceFilters(application.Environment, application.Tags, args) && (query == "" || matchesApplicationMetadata(detail, query)) {
				items = append(items, detail)
			}
		}
		value = items
	case "unlock_credentials":
		authorizationID, expiresAt, err := s.store.verifyMCPAuthorization(ctx, mcpCodeHash(strings.TrimSpace(args["code"])), time.Now())
		if err != nil {
			return mcpToolResult{}, err
		}
		if authorizationID == "" {
			if !expiresAt.IsZero() {
				return mcpToolResult{}, errMCPAuthorizationExpired
			}
			return mcpToolResult{}, errMCPAuthorizationCodeUnavailable
		}
		s.authorizationMu.Lock()
		s.authorizationID = authorizationID
		s.authorizedUntil = expiresAt
		s.authorizationMu.Unlock()
		value = credentialUnlockResult{
			Status: "authorized", ExpiresIn: time.Until(expiresAt).Round(time.Second).String(),
			ExpiresAt: expiresAt.Format(time.RFC3339), Instructions: mcpAuthorizationSuccessInstructions,
		}
	case "get_server_access":
		if _, err := s.credentialAuthorization(); err != nil {
			return mcpToolResult{}, err
		}
		servers, err := s.store.ListServersByAccessQuery(ctx, args["query"])
		if err != nil {
			return mcpToolResult{}, err
		}
		if len(servers) != 1 {
			return mcpToolResult{}, fmt.Errorf("matched %d servers. Use search_servers to find the full hostname, server ID, or IP", len(servers))
		}
		server := servers[0]
		if err := s.checkAuthorizationScope(ctx, "server", server.ID); err != nil {
			return mcpToolResult{}, err
		}
		value = serverAccessMetadata(server, strings.TrimSpace(args["protocol"]))
	case "get_application_access":
		if _, err := s.credentialAuthorization(); err != nil {
			return mcpToolResult{}, err
		}
		query := strings.TrimSpace(args["query"])
		if query == "" {
			return mcpToolResult{}, errors.New("get_application_access requires a query. Use search_applications to find the application ID")
		}
		applications := make([]Application, 0, 1)
		if application, err := s.store.GetApplication(ctx, query); err == nil {
			applications = append(applications, application)
		} else if !errors.Is(err, ErrNotFound) {
			return mcpToolResult{}, err
		} else {
			candidates, listErr := s.store.ListApplications(ctx, "", "")
			if listErr != nil {
				return mcpToolResult{}, listErr
			}
			for _, candidate := range candidates {
				if matchesApplicationMetadata(applicationMetadata(candidate), query) {
					applications = append(applications, candidate)
				}
			}
		}
		if len(applications) != 1 {
			return mcpToolResult{}, fmt.Errorf("matched %d applications. Use search_applications to find the application ID", len(applications))
		}
		application := applications[0]
		if err := s.checkAuthorizationScope(ctx, "application", application.ID); err != nil {
			return mcpToolResult{}, err
		}
		value = applicationAccessResult{
			ID: application.ID, Name: application.Name, ServerID: application.ServerID,
			ServerNameEn: application.ServerNameEn, ServerNameZh: application.ServerNameZh, URL: application.URL, Port: application.Port,
			AdminUsername: application.AdminUsername, AdminSecret: application.AdminSecret,
		}
	default:
		return mcpToolResult{}, fmt.Errorf("unknown tool %q", params.Name)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return mcpToolResult{}, fmt.Errorf("encode tool result: %w", err)
	}
	return mcpToolResult{Content: []map[string]string{{"type": "text", "text": string(encoded)}}}, nil
}

func (s *mcpServer) credentialAuthorization() (string, error) {
	s.authorizationMu.Lock()
	defer s.authorizationMu.Unlock()
	if s.authorizationID == "" {
		return "", errMCPAuthorizationRequired
	}
	if !time.Now().Before(s.authorizedUntil) {
		return "", errMCPAuthorizationExpired
	}
	return s.authorizationID, nil
}

func (s *mcpServer) checkAuthorizationScope(ctx context.Context, kind, resourceID string) error {
	authorizationID, err := s.credentialAuthorization()
	if err != nil {
		return err
	}
	return s.store.checkMCPAuthorizationScope(ctx, authorizationID, time.Now(), kind, resourceID)
}

func serverMetadata(server Server) serverMetadataResult {
	return serverMetadataResult{
		Environment: server.Environment, Tags: server.Tags, References: sharedReferences(server.References),
		ID: server.ID, NameEn: server.NameEn, NameZh: server.NameZh, Status: server.Status, Type: server.Type, Purpose: server.Purpose, PrimaryIPType: server.PrimaryIPType,
		PublicIPv4: server.PublicIPv4, PublicIPv6: server.PublicIPv6, PrivateIP: server.PrivateIP,
		HostServerID: server.HostServerID,
		Provider:     server.Provider, Region: server.Region, RackPosition: server.RackPosition,
		MACAddress:      server.MACAddress,
		OperatingSystem: server.OperatingSystem, OSVersion: server.OSVersion,
		CPU: server.CPU, CPUModel: server.CPUModel,
		MemoryMB: server.MemoryMB, DiskGB: server.DiskGB,
		LastVerified: server.LastVerified, Notes: server.Notes,
		CreatedAt: server.CreatedAt, UpdatedAt: server.UpdatedAt,
	}
}

// Match only fields from the operational response whitelist. GUI search remains independent.
func matchesServerMetadata(server serverMetadataResult, query string) bool {
	return searchValuesMatch(query,
		server.Environment, strings.Join(server.Tags, " "), referenceSearchText(server.References),
		server.ID, server.NameEn, server.NameZh, server.Status, server.Type, server.Purpose,
		server.PrimaryIPType, server.PublicIPv4, server.PublicIPv6, server.PrivateIP,
		server.HostServerID, server.Provider, server.Region, server.RackPosition, server.MACAddress,
		server.OperatingSystem, server.OSVersion, server.CPU, server.CPUModel, server.MemoryMB, server.DiskGB,
		server.LastVerified, server.Notes, server.CreatedAt, server.UpdatedAt,
	)
}

func matchesApplicationMetadata(application applicationMetadataResult, query string) bool {
	return searchValuesMatch(query,
		application.Environment, strings.Join(application.Tags, " "), referenceSearchText(application.References),
		application.ID, application.Name, application.Status, application.Purpose,
		application.ServerID, application.ServerNameEn, application.ServerNameZh,
		application.URL, application.Port, application.DeploymentMode, application.Platform,
		application.DataDirectory, application.ConfigDirectory, application.Dependencies,
		application.BackupMethod, application.AutoUpdate, application.Runbook,
		application.LastVerified, application.Notes, application.CreatedAt, application.UpdatedAt,
	)
}

func effectiveAccessHost(server Server, method ServerAccessMethod) string {
	if method.AddressMode == "primary" {
		return server.PrimaryIP()
	}
	return method.Host
}

func serverAccessMetadata(server Server, protocol string) serverAccessResult {
	methods := make([]serverAccessMethodResult, 0, len(server.AccessMethods))
	for _, method := range server.AccessMethods {
		if !method.Enabled || method.Private || (protocol != "" && !strings.EqualFold(method.Protocol, protocol)) {
			continue
		}
		methods = append(methods, serverAccessMethodResult{
			ID: method.ID, Protocol: method.Protocol, AuthMode: method.AuthMode, AddressMode: method.AddressMode, Host: effectiveAccessHost(server, method), Port: method.Port,
			Username: method.Username, Domain: method.Domain, Primary: fmt.Sprintf("%t", method.Primary),
			Password: method.Password, PublicKey: method.PublicKey, PrivateKey: method.PrivateKey,
			KeyPassphrase: method.KeyPassphrase, LastVerified: method.LastVerified, Notes: method.Notes,
		})
	}
	return serverAccessResult{
		ID: server.ID, NameEn: server.NameEn, NameZh: server.NameZh, PrimaryIPType: server.PrimaryIPType, PublicIPv4: server.PublicIPv4, PublicIPv6: server.PublicIPv6,
		PrivateIP: server.PrivateIP, AccessMethods: methods,
	}
}

func applicationMetadata(application Application) applicationMetadataResult {
	return applicationMetadataResult{
		Environment: application.Environment, Tags: application.Tags, References: sharedReferences(application.References),
		ID: application.ID, Name: application.Name, Status: application.Status, Purpose: application.Purpose,
		ServerID: application.ServerID, ServerNameEn: application.ServerNameEn, ServerNameZh: application.ServerNameZh, URL: application.URL, Port: application.Port,
		DeploymentMode: application.DeploymentMode, Platform: application.Platform,
		DataDirectory: application.DataDirectory, ConfigDirectory: application.ConfigDirectory,
		Dependencies: application.Dependencies, BackupMethod: application.BackupMethod,
		AutoUpdate: application.AutoUpdate, Runbook: application.Runbook,
		LastVerified: application.LastVerified, Notes: application.Notes,
		CreatedAt: application.CreatedAt, UpdatedAt: application.UpdatedAt,
	}
}

func matchesResourceFilters(environment string, tags []string, args map[string]string) bool {
	if filter := strings.TrimSpace(args["environment"]); filter != "" && !strings.EqualFold(environment, filter) {
		return false
	}
	filter := strings.TrimSpace(args["tag"])
	if filter == "" {
		return true
	}
	for _, tag := range tags {
		if strings.EqualFold(tag, filter) {
			return true
		}
	}
	return false
}
