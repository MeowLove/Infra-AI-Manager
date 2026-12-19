//go:build gui

package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func openTestStore(t *testing.T) (*Store, string) {
	t.Helper()
	dataDir := t.TempDir()
	store, err := OpenStore(dataDir)
	if err != nil {
		t.Fatalf("OpenStore() error = %v", err)
	}
	t.Cleanup(func() {
		_ = store.DB.Close()
	})
	return store, dataDir
}

func saveTestServer(t *testing.T, store *Store, server Server) Server {
	t.Helper()
	saved, err := store.SaveServer(context.Background(), server)
	if err != nil {
		t.Fatalf("SaveServer() error = %v", err)
	}
	return saved
}

func saveTestAuthorization(t *testing.T, store *Store, code string, serverIDs, applicationIDs []string) {
	t.Helper()
	if _, err := store.createMCPAuthorization(context.Background(), mcpCodeHash(code), time.Now(), mcpAuthorizationSelection{ServerIDs: serverIDs, ApplicationIDs: applicationIDs}); err != nil {
		t.Fatalf("createMCPAuthorization() error = %v", err)
	}
}

func TestMCPMetadataHidesCredentialsAndAccessRequiresTemporaryAuthorization(t *testing.T) {
	store, _ := openTestStore(t)
	saveTestServer(t, store, Server{
		ID: "srv-test", Name: "测试服务器", Purpose: "只读元数据测试", AdminUsername: "admin", AdminPassword: "admin-only-secret",
		SSHPublicKey:  "ssh-ed25519 public-key",
		SSHPrivateKey: "private-key-secret", SSHKeyPassphrase: "key-passphrase-secret",
	})
	if _, err := store.SaveApplication(context.Background(), Application{
		ID: "app-test", Name: "测试应用", AdminUsername: "app-admin", AdminSecret: "app-only-secret",
	}); err != nil {
		t.Fatalf("SaveApplication() error = %v", err)
	}
	mcp := &mcpServer{store: store}

	serverParams, err := json.Marshal(map[string]any{"name": "search_servers", "arguments": map[string]string{"query": "测试服务器"}})
	if err != nil {
		t.Fatal(err)
	}
	serverResult, err := mcp.callTool(context.Background(), serverParams)
	if err != nil {
		t.Fatalf("search_servers error = %v", err)
	}
	serverText := serverResult.Content[0]["text"]
	if strings.Contains(serverText, "admin-only-secret") ||
		strings.Contains(serverText, "private-key-secret") || strings.Contains(serverText, "key-passphrase-secret") ||
		strings.Contains(serverText, "public-key") || strings.Contains(serverText, `"admin_username"`) ||
		strings.Contains(serverText, `"admin_password"`) || strings.Contains(serverText, `"ssh_private_key"`) {
		t.Fatal("search_servers exposed credentials without authorization")
	}
	if !strings.Contains(serverText, "测试服务器") {
		t.Fatal("search_servers omitted server metadata")
	}
	listParams, _ := json.Marshal(map[string]any{"name": "list_servers", "arguments": map[string]string{}})
	listResult, err := mcp.callTool(context.Background(), listParams)
	if err != nil {
		t.Fatalf("list_servers error = %v", err)
	}
	listText := listResult.Content[0]["text"]
	if !strings.Contains(listText, "测试服务器") || strings.Contains(listText, "private-key-secret") || strings.Contains(listText, "admin_username") {
		t.Fatal("list_servers returned credentials or omitted the server name")
	}

	applicationParams, err := json.Marshal(map[string]any{"name": "search_applications", "arguments": map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	applicationResult, err := mcp.callTool(context.Background(), applicationParams)
	if err != nil {
		t.Fatalf("search_applications error = %v", err)
	}
	applicationText := applicationResult.Content[0]["text"]
	if strings.Contains(applicationText, "app-admin") || strings.Contains(applicationText, "app-only-secret") {
		t.Fatal("search_applications exposed credentials without authorization")
	}

	definitions := mcpToolDefinitions()
	if len(definitions) != 6 {
		t.Fatalf("MCP tool count = %d, want 6 read and authorization tools", len(definitions))
	}

	code := "abc123"
	saveTestAuthorization(t, store, code, []string{"srv-test"}, []string{"app-test"})
	serverParams, _ = json.Marshal(map[string]any{"name": "get_server_access", "arguments": map[string]string{"query": "测试服务器"}})
	if _, err := mcp.callTool(context.Background(), serverParams); err == nil {
		t.Fatal("get_server_access succeeded without temporary authorization")
	}
	unlockParams, _ := json.Marshal(map[string]any{"name": "unlock_credentials", "arguments": map[string]string{"code": code}})
	if _, err := mcp.callTool(context.Background(), unlockParams); err != nil {
		t.Fatalf("unlock_credentials error = %v", err)
	}
	serverParams, _ = json.Marshal(map[string]any{"name": "get_server_access", "arguments": map[string]string{"query": "测试服务器"}})
	accessResult, err := mcp.callTool(context.Background(), serverParams)
	if err != nil {
		t.Fatalf("get_server_access error = %v", err)
	}
	if !strings.Contains(accessResult.Content[0]["text"], "admin-only-secret") ||
		!strings.Contains(accessResult.Content[0]["text"], "private-key-secret") ||
		!strings.Contains(accessResult.Content[0]["text"], "key-passphrase-secret") {
		t.Fatal("authorized get_server_access omitted credentials")
	}
	purposeParams, _ := json.Marshal(map[string]any{"name": "get_server_access", "arguments": map[string]string{"query": "只读元数据测试"}})
	if _, err := mcp.callTool(context.Background(), purposeParams); err == nil {
		t.Fatal("get_server_access accepted a purpose query")
	}
}

func TestMCPAuthorizationScopesAndRevocation(t *testing.T) {
	store, _ := openTestStore(t)
	savedAllowed := saveTestServer(t, store, Server{ID: "srv-allowed", Name: "授权服务器", PublicIPv4: "192.0.2.70", AdminUsername: "allowed", AdminPassword: "allowed-secret"})
	savedDenied := saveTestServer(t, store, Server{ID: "srv-denied", Name: "未授权服务器", PublicIPv4: "192.0.2.71", AdminUsername: "denied", AdminPassword: "denied-secret"})
	application, err := store.SaveApplication(context.Background(), Application{ID: "app-scoped", Name: "授权应用", ServerID: savedAllowed.ID, AdminUsername: "app-admin", AdminSecret: "app-secret"})
	if err != nil {
		t.Fatalf("SaveApplication() error = %v", err)
	}
	code := "scoped-code"
	authorization, err := store.createMCPAuthorization(context.Background(), mcpCodeHash(code), time.Now(), mcpAuthorizationSelection{Label: "test", ServerIDs: []string{savedAllowed.ID}, ApplicationIDs: []string{application.ID}})
	if err != nil {
		t.Fatalf("createMCPAuthorization() error = %v", err)
	}
	mcp := &mcpServer{store: store}
	unlockParams, _ := json.Marshal(map[string]any{"name": "unlock_credentials", "arguments": map[string]string{"code": code}})
	if _, err := mcp.callTool(context.Background(), unlockParams); err != nil {
		t.Fatalf("unlock_credentials error = %v", err)
	}
	allowedParams, _ := json.Marshal(map[string]any{"name": "get_server_access", "arguments": map[string]string{"query": savedAllowed.ID}})
	if _, err := mcp.callTool(context.Background(), allowedParams); err != nil {
		t.Fatalf("scoped server access error = %v", err)
	}
	deniedParams, _ := json.Marshal(map[string]any{"name": "get_server_access", "arguments": map[string]string{"query": savedDenied.ID}})
	if _, err := mcp.callTool(context.Background(), deniedParams); err == nil {
		t.Fatal("server outside authorization scope was accepted")
	}
	applicationParams, _ := json.Marshal(map[string]any{"name": "get_application_access", "arguments": map[string]string{"query": application.ID}})
	if _, err := mcp.callTool(context.Background(), applicationParams); err != nil {
		t.Fatalf("scoped application access error = %v", err)
	}
	if err := store.revokeMCPAuthorization(context.Background(), authorization.ID); err != nil {
		t.Fatalf("revokeMCPAuthorization() error = %v", err)
	}
	if _, err := mcp.callTool(context.Background(), allowedParams); err == nil {
		t.Fatal("revoked authorization remained usable")
	}
}

func TestMCPAuthorizationAPIAllowsMultipleScopedCodesAndRevocation(t *testing.T) {
	store, _ := openTestStore(t)
	first := saveTestServer(t, store, Server{ID: "srv-api-one", Name: "授权一"})
	second := saveTestServer(t, store, Server{ID: "srv-api-two", Name: "授权二"})
	handler := newAppHandler(store)
	issue := func(serverID string) map[string]string {
		body, _ := json.Marshal(mcpAuthorizationSelection{Label: serverID, ServerIDs: []string{serverID}})
		request := httptest.NewRequest(http.MethodPost, "/api/mcp/authorization", strings.NewReader(string(body)))
		request.RemoteAddr = "127.0.0.1:12345"
		request.Host = "localhost"
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("issue authorization for %s: status %d", serverID, response.Code)
		}
		var result map[string]string
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatalf("decode issued authorization: %v", err)
		}
		return result
	}
	firstCode := issue(first.ID)
	secondCode := issue(second.ID)
	if firstCode["id"] == secondCode["id"] || firstCode["code"] == secondCode["code"] {
		t.Fatal("separately issued authorization codes were not unique")
	}

	listRequest := httptest.NewRequest(http.MethodGet, "/api/mcp/authorizations", nil)
	listRequest.RemoteAddr = "127.0.0.1:12345"
	listRequest.Host = "localhost"
	listResponse := httptest.NewRecorder()
	handler.ServeHTTP(listResponse, listRequest)
	var authorizations []mcpAuthorization
	if err := json.Unmarshal(listResponse.Body.Bytes(), &authorizations); err != nil {
		t.Fatalf("decode authorization list: %v", err)
	}
	if listResponse.Code != http.StatusOK || len(authorizations) != 2 {
		t.Fatalf("listed authorization count = %d, status = %d, want 2 active codes", len(authorizations), listResponse.Code)
	}

	revokeRequest := httptest.NewRequest(http.MethodDelete, "/api/mcp/authorizations/"+firstCode["id"], nil)
	revokeRequest.RemoteAddr = "127.0.0.1:12345"
	revokeRequest.Host = "localhost"
	revokeResponse := httptest.NewRecorder()
	handler.ServeHTTP(revokeResponse, revokeRequest)
	if revokeResponse.Code != http.StatusNoContent {
		t.Fatalf("revoke authorization status = %d, want 204", revokeResponse.Code)
	}
	if id, _, err := store.verifyMCPAuthorization(context.Background(), mcpCodeHash(firstCode["code"]), time.Now()); err != nil {
		t.Fatal(err)
	} else if id != "" {
		t.Fatal("revoked authorization code remained valid")
	}
	if id, _, err := store.verifyMCPAuthorization(context.Background(), mcpCodeHash(secondCode["code"]), time.Now()); err != nil || id == "" {
		t.Fatalf("unrevoked authorization code was not preserved: id=%q err=%v", id, err)
	}
}

func TestLegacyMCPAuthorizationMigrationPreservesActiveCodeScope(t *testing.T) {
	store, dataDir := openTestStore(t)
	server := saveTestServer(t, store, Server{ID: "srv-legacy-auth", Name: "旧授权服务器"})
	code := "legacy-auth-code"
	if _, err := store.DB.Exec(`INSERT INTO mcp_authorization (id, code_hash, expires_at) VALUES (1, ?, ?)`, mcpCodeHash(code), time.Now().Add(time.Minute).UTC().Format(time.RFC3339)); err != nil {
		t.Fatalf("insert legacy authorization: %v", err)
	}
	if _, err := store.DB.Exec(`ALTER TABLE servers DROP COLUMN primary_ip_type;
		ALTER TABLE server_access_methods DROP COLUMN address_mode;
		PRAGMA user_version = 10`); err != nil {
		t.Fatalf("set legacy schema version: %v", err)
	}
	if err := store.DB.Close(); err != nil {
		t.Fatalf("close pre-migration database: %v", err)
	}

	migrated, err := OpenStore(dataDir)
	if err != nil {
		t.Fatalf("open migrated database: %v", err)
	}
	t.Cleanup(func() { _ = migrated.DB.Close() })
	var version int
	if err := migrated.DB.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil || version != schemaVersion {
		t.Fatalf("migrated schema version = %d, err=%v, want %d", version, err, schemaVersion)
	}
	authorizationID, _, err := migrated.verifyMCPAuthorization(context.Background(), mcpCodeHash(code), time.Now())
	if err != nil || authorizationID == "" {
		t.Fatalf("legacy authorization was not retained: id=%q err=%v", authorizationID, err)
	}
	if err := migrated.checkMCPAuthorizationScope(context.Background(), authorizationID, time.Now(), "server", server.ID); err != nil {
		t.Fatalf("legacy authorization did not preserve server scope: %v", err)
	}
}

func TestServerAccessMethodsSupportMultipleProtocolsAndCredentialFiltering(t *testing.T) {
	store, _ := openTestStore(t)
	server := saveTestServer(t, store, Server{
		ID: "srv-multi", Name: "多协议服务器", PublicIPv4: "192.0.2.40",
		AccessMethods: []ServerAccessMethod{
			{ID: "access-ssh", Protocol: "SSH", Host: "192.0.2.40", Port: "22", Username: "linux", Password: "ssh-secret", Enabled: true, Primary: true},
			{ID: "access-rdp", Protocol: "RDP", Host: "192.0.2.40", Port: "3389", Username: "Administrator", Password: "rdp-secret", Domain: "EXAMPLE", Enabled: true},
			{ID: "access-disabled", Protocol: "VNC", Host: "192.0.2.40", Port: "5900", Password: "hidden-secret", Enabled: false},
		},
	})
	if len(server.AccessMethods) != 3 {
		t.Fatalf("saved access method count = %d, want 3", len(server.AccessMethods))
	}
	mcp := &mcpServer{store: store}
	searchParams, _ := json.Marshal(map[string]any{"name": "search_servers", "arguments": map[string]string{"query": "3389"}})
	searchResult, err := mcp.callTool(context.Background(), searchParams)
	if err != nil {
		t.Fatalf("search_servers by access port: %v", err)
	}
	searchText := searchResult.Content[0]["text"]
	if !strings.Contains(searchText, "RDP") || !strings.Contains(searchText, "3389") || strings.Contains(searchText, "rdp-secret") || strings.Contains(searchText, "hidden-secret") {
		t.Fatalf("unexpected non-secret access metadata: %s", searchText)
	}
	code := "multi-code"
	saveTestAuthorization(t, store, code, []string{server.ID}, nil)
	unlockParams, _ := json.Marshal(map[string]any{"name": "unlock_credentials", "arguments": map[string]string{"code": code}})
	if _, err := mcp.callTool(context.Background(), unlockParams); err != nil {
		t.Fatalf("unlock_credentials error = %v", err)
	}
	accessParams, _ := json.Marshal(map[string]any{"name": "get_server_access", "arguments": map[string]string{"query": "192.0.2.40", "protocol": "RDP"}})
	accessResult, err := mcp.callTool(context.Background(), accessParams)
	if err != nil {
		t.Fatalf("get_server_access RDP: %v", err)
	}
	accessText := accessResult.Content[0]["text"]
	if !strings.Contains(accessText, "rdp-secret") || !strings.Contains(accessText, "Administrator") || strings.Contains(accessText, "ssh-secret") || strings.Contains(accessText, "hidden-secret") {
		t.Fatalf("unexpected RDP access result: %s", accessText)
	}
}

func TestMCPCommandHelpAndValidation(t *testing.T) {
	output, err := os.CreateTemp(t.TempDir(), "mcp-cli-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	originalStdout := os.Stdout
	os.Stdout = output
	defer func() { os.Stdout = originalStdout }()
	if err := runMCPCommand("", []string{"help"}); err != nil {
		t.Fatalf("help command: %v", err)
	}
	if err := runMCPCommand("", []string{"unknown"}); err == nil {
		t.Fatal("unknown CLI command was accepted")
	}
	if _, err := output.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	contents, err := io.ReadAll(output)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(contents), "infra-ai-manager-mcp.exe help") {
		t.Fatal("help output omitted command usage")
	}
	if strings.Contains(string(contents), "服务器") || strings.Contains(string(contents), "凭据") {
		t.Fatal("MCP help should use English text")
	}
	if err := output.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestMCPCommandListAndPasswd(t *testing.T) {
	store, dataDir := openTestStore(t)
	saveTestServer(t, store, Server{
		ID: "srv-cli", Name: "CLI 测试服务器", PublicIPv4: "192.0.2.5", Purpose: "命令行测试",
		PrimaryIPType: "ipv6", PublicIPv6: "2001:db8::5",
		AdminUsername: "admin", AdminPassword: "cli-password", SSHPrivateKey: "cli-private-key",
		AccessMethods: []ServerAccessMethod{{Protocol: "SSH", AddressMode: "primary", Port: "22", Enabled: true, Primary: true, Password: "cli-password", PrivateKey: "cli-private-key"}},
	})
	saveTestServer(t, store, Server{
		ID: "srv-ip", Name: "IP 精确匹配服务器", PublicIPv4: "198.51.100.24", PrivateIP: "ZeroTier: 10.0.0.24",
	})
	ipMatches, err := store.ListServersByAccessQuery(context.Background(), "198.51.100.24")
	if err != nil || len(ipMatches) != 1 || ipMatches[0].ID != "srv-ip" {
		t.Fatalf("full IP lookup = %#v, err=%v", ipMatches, err)
	}
	partialMatches, err := store.ListServersByAccessQuery(context.Background(), "198.51.100")
	if err != nil || len(partialMatches) != 0 {
		t.Fatalf("partial IP lookup = %#v, err=%v", partialMatches, err)
	}
	code := "cli-code"
	if _, err := store.SaveApplication(context.Background(), Application{ID: "app-cli", Name: "CLI 测试应用", AdminUsername: "app-admin", AdminSecret: "app-password"}); err != nil {
		t.Fatalf("SaveApplication() error = %v", err)
	}
	saveTestAuthorization(t, store, code, []string{"srv-cli"}, []string{"app-cli"})
	if err := store.DB.Close(); err != nil {
		t.Fatalf("close writable database: %v", err)
	}

	output, err := os.CreateTemp(t.TempDir(), "mcp-cli-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	originalStdout := os.Stdout
	os.Stdout = output
	defer func() { os.Stdout = originalStdout }()
	if err := runMCPCommand(dataDir, []string{"list"}); err != nil {
		t.Fatalf("list command: %v", err)
	}
	if err := runMCPCommand(dataDir, []string{"passwd", "CLI 测试服务器", "--code", code}); err != nil {
		t.Fatalf("passwd command: %v", err)
	}
	if err := runMCPCommand(dataDir, []string{"apps"}); err != nil {
		t.Fatalf("apps command: %v", err)
	}
	if err := runMCPCommand(dataDir, []string{"app-passwd", "app-cli", "--code", code}); err != nil {
		t.Fatalf("app-passwd command: %v", err)
	}
	if _, err := output.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	contents, err := io.ReadAll(output)
	if err != nil {
		t.Fatal(err)
	}
	text := string(contents)
	if strings.Count(text, `"primary_ip_type":"ipv6"`) != 2 ||
		strings.Count(text, `"address_mode":"primary"`) < 2 ||
		strings.Count(text, `"host":"2001:db8::5"`) != 2 {
		t.Fatal("CLI list/passwd omitted primary IP selection or resolved connection host")
	}
	if !strings.Contains(text, "CLI 测试服务器") || !strings.Contains(text, "命令行测试") ||
		!strings.Contains(text, "cli-password") || !strings.Contains(text, "cli-private-key") {
		t.Fatal("CLI output omitted server metadata or authorized credentials")
	}
	if !strings.Contains(text, "CLI 测试应用") || !strings.Contains(text, "app-password") {
		t.Fatal("CLI output omitted application metadata or authorized credentials")
	}
	if err := output.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestSchemaV2MigratesSSHKeyFieldsWithoutLosingExistingCredentials(t *testing.T) {
	store, dataDir := openTestStore(t)
	saveTestServer(t, store, Server{ID: "srv-migration", Name: "迁移测试", AdminPassword: "keep-this-password"})
	if _, err := store.DB.Exec(`ALTER TABLE servers DROP COLUMN ssh_key_passphrase`); err != nil {
		t.Fatalf("prepare v2 schema: %v", err)
	}
	if _, err := store.DB.Exec(`ALTER TABLE servers DROP COLUMN ssh_private_key`); err != nil {
		t.Fatalf("prepare v2 schema: %v", err)
	}
	if _, err := store.DB.Exec(`ALTER TABLE servers DROP COLUMN ssh_public_key`); err != nil {
		t.Fatalf("prepare v2 schema: %v", err)
	}
	if _, err := store.DB.Exec(`PRAGMA user_version = 2`); err != nil {
		t.Fatalf("mark v2 schema: %v", err)
	}
	if err := store.DB.Close(); err != nil {
		t.Fatalf("close v2 database: %v", err)
	}

	migrated, err := OpenStore(dataDir)
	if err != nil {
		t.Fatalf("migrate v2 database: %v", err)
	}
	defer migrated.DB.Close()
	server, err := migrated.GetServer(context.Background(), "srv-migration")
	if err != nil {
		t.Fatalf("read migrated server: %v", err)
	}
	if server.AdminPassword != "keep-this-password" {
		t.Fatal("migration changed an existing password")
	}
	methods, err := migrated.ListServerAccessMethods(context.Background(), "srv-migration")
	if err != nil {
		t.Fatalf("read migrated access methods: %v", err)
	}
	if len(methods) != 1 || methods[0].Protocol != "SSH" || methods[0].Password != "keep-this-password" {
		t.Fatalf("legacy SSH access was not migrated correctly: %#v", methods)
	}
	server.LoginMethod = "SSH 密钥"
	server.SSHPublicKey = "ssh-ed25519 public"
	server.SSHPrivateKey = "private key text"
	server.SSHKeyPassphrase = "private key passphrase"
	if _, err := migrated.SaveServer(context.Background(), server); err != nil {
		t.Fatalf("save SSH key fields: %v", err)
	}
}

func TestSchemaV7RemovesLegacyAgentFields(t *testing.T) {
	store, dataDir := openTestStore(t)
	saveTestServer(t, store, Server{ID: "srv-agent-migration", Name: "Agent 字段迁移"})
	for _, statement := range []string{
		`ALTER TABLE servers ADD COLUMN agent_username TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE servers ADD COLUMN agent_password TEXT NOT NULL DEFAULT ''`,
		`UPDATE servers SET agent_username = 'legacy-agent', agent_password = 'legacy-secret' WHERE id = 'srv-agent-migration'`,
		`PRAGMA user_version = 7`,
	} {
		if _, err := store.DB.Exec(statement); err != nil {
			t.Fatalf("prepare v6 schema: %v", err)
		}
	}
	if err := store.DB.Close(); err != nil {
		t.Fatalf("close v7 database: %v", err)
	}

	migrated, err := OpenStore(dataDir)
	if err != nil {
		t.Fatalf("migrate v7 database: %v", err)
	}
	defer migrated.DB.Close()
	for _, column := range []string{"agent_username", "agent_password"} {
		hasColumn, err := migrated.DB.QueryContext(context.Background(), "PRAGMA table_info(servers)")
		if err != nil {
			t.Fatalf("inspect migrated server columns: %v", err)
		}
		found := false
		for hasColumn.Next() {
			var columnID, notNull, primaryKey int
			var name, columnType string
			var defaultValue any
			if err := hasColumn.Scan(&columnID, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
				hasColumn.Close()
				t.Fatalf("read migrated server column: %v", err)
			}
			if name == column {
				found = true
			}
		}
		hasColumn.Close()
		if found {
			t.Fatalf("legacy column %q remains after migration", column)
		}
	}
}

func TestDatabaseTablesUseCoreFirstColumnOrder(t *testing.T) {
	store, _ := openTestStore(t)
	tests := []struct {
		table string
		want  []string
	}{
		{
			table: "servers",
			want: []string{
				"id", "name", "status", "type", "purpose", "public_ipv4", "public_ipv6", "private_ip",
				"host_server_id", "provider", "region", "owner", "operating_system", "os_version", "cpu",
				"memory_mb", "disk_gb", "ssh_port", "login_method", "admin_username", "admin_password",
				"ssh_key_notes", "ssh_public_key", "ssh_private_key", "ssh_key_passphrase", "backup_location",
				"last_verified", "notes", "created_at", "updated_at", "primary_ip_type", "name_en", "name_zh",
			},
		},
		{
			table: "applications",
			want: []string{
				"id", "name", "status", "purpose", "server_id", "url", "port", "admin_username", "admin_secret",
				"deployment_mode", "platform", "data_directory", "config_directory", "dependencies", "backup_method",
				"auto_update", "runbook", "last_verified", "notes", "created_at", "updated_at",
			},
		},
		{
			table: "server_access_methods",
			want: []string{
				"id", "server_id", "protocol", "auth_mode", "host", "port", "username", "domain", "enabled",
				"is_primary", "password", "public_key", "private_key", "key_passphrase", "last_verified", "notes",
				"created_at", "updated_at", "address_mode",
			},
		},
	}
	for _, test := range tests {
		rows, err := store.DB.QueryContext(context.Background(), "PRAGMA table_info("+test.table+")")
		if err != nil {
			t.Fatalf("inspect %s columns: %v", test.table, err)
		}
		var got []string
		for rows.Next() {
			var columnID, notNull, primaryKey int
			var name, columnType string
			var defaultValue any
			if err := rows.Scan(&columnID, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
				rows.Close()
				t.Fatalf("read %s columns: %v", test.table, err)
			}
			got = append(got, name)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			t.Fatalf("iterate %s columns: %v", test.table, err)
		}
		rows.Close()
		if !reflect.DeepEqual(got, test.want) {
			t.Fatalf("%s column order does not match the expected order", test.table)
		}
	}
}

func TestMCPMetadataUsesCoreFirstFieldOrder(t *testing.T) {
	serverJSON, err := json.Marshal(serverMetadata(Server{
		ID: "srv-order", Name: "Order test", Status: "active", Type: "cloud", Purpose: "primary workload",
		PublicIPv4: "192.0.2.20", Provider: "Example", OperatingSystem: "Linux", Notes: "maintenance note",
		AccessMethods: []ServerAccessMethod{{ID: "access-order", Protocol: "SSH", AuthMode: "key", Host: "192.0.2.20", Port: "22", Username: "root", PrivateKey: "must-not-appear"}},
	}))
	if err != nil {
		t.Fatalf("encode ordered server metadata: %v", err)
	}
	serverText := string(serverJSON)
	serverKeys := []string{`"id"`, `"name"`, `"name_en"`, `"name_zh"`, `"status"`, `"type"`, `"purpose"`, `"public_ipv4"`, `"access_methods"`, `"provider"`, `"operating_system"`, `"notes"`, `"created_at"`}
	previousIndex := -1
	for _, key := range serverKeys {
		index := strings.Index(serverText, key)
		if index <= previousIndex {
			t.Fatalf("server metadata field %s is missing or out of order: %s", key, serverText)
		}
		previousIndex = index
	}
	if strings.Contains(serverText, "must-not-appear") || strings.Contains(serverText, `"private_key"`) {
		t.Fatal("server metadata included a private key")
	}

	applicationJSON, err := json.Marshal(applicationMetadata(Application{
		ID: "app-order", Name: "Order test app", Status: "active", Purpose: "user-facing service",
		ServerID: "srv-order", ServerName: "Order test", URL: "https://example.test",
		DeploymentMode: "Docker", Notes: "maintenance note",
	}))
	if err != nil {
		t.Fatalf("encode ordered application metadata: %v", err)
	}
	applicationText := string(applicationJSON)
	applicationKeys := []string{`"id"`, `"name"`, `"status"`, `"purpose"`, `"server_id"`, `"server_name"`, `"server_name_en"`, `"server_name_zh"`, `"url"`, `"port"`, `"deployment_mode"`, `"notes"`, `"created_at"`}
	previousIndex = -1
	for _, key := range applicationKeys {
		index := strings.Index(applicationText, key)
		if index <= previousIndex {
			t.Fatalf("application metadata field %s is missing or out of order: %s", key, applicationText)
		}
		previousIndex = index
	}
}

func TestSchemaV8MigrationReordersFieldsAndPreservesLinkedRecords(t *testing.T) {
	store, dataDir := openTestStore(t)
	parent := saveTestServer(t, store, Server{ID: "srv-migration-parent", Name: "迁移父服务器"})
	child := saveTestServer(t, store, Server{
		ID: "srv-migration-child", Name: "迁移子服务器", HostServerID: parent.ID,
		PublicIPv4: "192.0.2.12",
		AccessMethods: []ServerAccessMethod{
			{ID: "access-migration-ssh", Protocol: "SSH", AuthMode: "key", Host: "192.0.2.12", Port: "2222", Username: "root", PrivateKey: "migration-key", Enabled: true, Primary: true},
			{ID: "access-migration-rdp", Protocol: "RDP", Host: "192.0.2.12", Port: "3389", Username: "Administrator", Password: "migration-password", Enabled: true},
		},
	})
	sshAccessID, rdpAccessID := child.AccessMethods[0].ID, child.AccessMethods[1].ID
	if _, err := store.SaveApplication(context.Background(), Application{
		ID: "app-migration", Name: "迁移应用", Status: "运行中", ServerID: child.ID,
		URL: "https://inventory.example.test", AdminUsername: "app-admin", AdminSecret: "app-secret",
	}); err != nil {
		t.Fatalf("save migration test application: %v", err)
	}

	// Recreate the schema-v8 physical column order while preserving the test rows.
	tx, err := store.DB.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("begin schema-v8 fixture setup: %v", err)
	}
	if _, err := tx.Exec(`PRAGMA defer_foreign_keys = ON`); err != nil {
		t.Fatalf("defer fixture foreign keys: %v", err)
	}
	for _, statement := range []string{
		`CREATE TABLE servers_v8 AS SELECT id, name, status, type, purpose, owner, provider, region, host_server_id,
			public_ipv4, public_ipv6, private_ip, ssh_port, login_method, admin_username, admin_password,
			ssh_key_notes, ssh_public_key, ssh_private_key, ssh_key_passphrase, operating_system, os_version,
			cpu, memory_mb, disk_gb, backup_location, last_verified, notes, created_at, updated_at FROM servers`,
		`CREATE TABLE applications_v8 AS SELECT id, name, status, purpose, server_id, url, port, admin_username,
			admin_secret, deployment_mode, platform, data_directory, config_directory, dependencies, backup_method,
			auto_update, runbook, last_verified, notes, created_at, updated_at FROM applications`,
		`CREATE TABLE server_access_methods_v8 AS SELECT id, server_id, protocol, auth_mode, host, port, username,
			password, domain, public_key, private_key, key_passphrase, enabled, is_primary, last_verified, notes,
			created_at, updated_at FROM server_access_methods`,
		`DROP TABLE server_access_methods`,
		`DROP TABLE applications`,
		`DROP TABLE servers`,
		`ALTER TABLE servers_v8 RENAME TO servers`,
		`ALTER TABLE applications_v8 RENAME TO applications`,
		`ALTER TABLE server_access_methods_v8 RENAME TO server_access_methods`,
		`PRAGMA user_version = 8`,
	} {
		if _, err := tx.Exec(statement); err != nil {
			_ = tx.Rollback()
			t.Fatalf("prepare schema-v8 migration fixture: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit schema-v8 fixture: %v", err)
	}
	if err := store.DB.Close(); err != nil {
		t.Fatalf("close schema-v8 fixture: %v", err)
	}

	migrated, err := OpenStore(dataDir)
	if err != nil {
		t.Fatalf("migrate schema-v8 database: %v", err)
	}
	defer migrated.DB.Close()

	var version int
	if err := migrated.DB.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil || version != schemaVersion {
		t.Fatal("schema-v8 database was not upgraded to the current version")
	}
	childAfterMigration, err := migrated.GetServer(context.Background(), child.ID)
	if err != nil || childAfterMigration.HostServerID != parent.ID || len(childAfterMigration.AccessMethods) != 2 {
		t.Fatal("server hierarchy or access methods changed during migration")
	}
	if childAfterMigration.NameEn != child.Name || childAfterMigration.NameZh != child.Name {
		t.Fatal("migration did not preserve the legacy server name in both language fields")
	}
	if childAfterMigration.AccessMethods[0].ID != sshAccessID || childAfterMigration.AccessMethods[0].PrivateKey != "migration-key" ||
		childAfterMigration.AccessMethods[1].ID != rdpAccessID || childAfterMigration.AccessMethods[1].Password != "migration-password" {
		t.Fatal("server access method values changed during migration")
	}
	application, err := migrated.GetApplication(context.Background(), "app-migration")
	if err != nil || application.ServerID != child.ID || application.AdminSecret != "app-secret" {
		t.Fatal("application relationship or access values changed during migration")
	}
	foreignKeys, err := migrated.DB.Query(`PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatalf("check migrated foreign keys: %v", err)
	}
	if foreignKeys.Next() {
		foreignKeys.Close()
		t.Fatal("migration produced a foreign key violation")
	}
	if err := foreignKeys.Err(); err != nil {
		foreignKeys.Close()
		t.Fatalf("read migrated foreign key check: %v", err)
	}
	foreignKeys.Close()
	backups, err := os.ReadDir(filepath.Join(dataDir, "backups"))
	if err != nil || len(backups) == 0 {
		t.Fatal("migration did not preserve a pre-migration backup")
	}
}

func TestMCPStoreIsReadOnly(t *testing.T) {
	store, dataDir := openTestStore(t)
	saveTestServer(t, store, Server{ID: "srv-test", Name: "只读测试"})
	if err := store.DB.Close(); err != nil {
		t.Fatalf("close writable database: %v", err)
	}

	readOnly, err := OpenReadOnlyStore(dataDir)
	if err != nil {
		t.Fatalf("OpenReadOnlyStore() error = %v", err)
	}
	defer readOnly.DB.Close()
	if _, err := readOnly.DB.Exec(`UPDATE servers SET name = '已修改' WHERE id = 'srv-test'`); err == nil {
		t.Fatal("read-only MCP database accepted an update")
	}
	server, err := readOnly.GetServer(context.Background(), "srv-test")
	if err != nil {
		t.Fatalf("GetServer() from read-only database: %v", err)
	}
	if server.Name != "只读测试" {
		t.Fatalf("server name = %q, want unchanged value", server.Name)
	}
}

func TestConcurrentStoreStartupInitializesSchema(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "shared-data")
	stores := make(chan *Store, 2)
	errorsFound := make(chan error, 2)
	for range 2 {
		go func() {
			store, err := OpenStore(dataDir)
			if err != nil {
				errorsFound <- err
				return
			}
			stores <- store
		}()
	}
	for range 2 {
		select {
		case err := <-errorsFound:
			t.Fatalf("concurrent OpenStore() error = %v", err)
		case store := <-stores:
			if err := store.DB.Close(); err != nil {
				t.Fatalf("close concurrent store: %v", err)
			}
		}
	}
}

func TestLocalAPIRejectsNonLoopbackAndRedactsListCredentials(t *testing.T) {
	store, _ := openTestStore(t)
	saveTestServer(t, store, Server{
		ID: "srv-test", Name: "测试服务器", AdminPassword: "admin-only-secret",
	})
	handler := newAppHandler(store)

	blocked := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8765/api/servers", nil)
	blocked.RemoteAddr = "198.51.100.9:4321"
	blockedResponse := httptest.NewRecorder()
	handler.ServeHTTP(blockedResponse, blocked)
	if blockedResponse.Code != http.StatusForbidden {
		t.Fatalf("non-loopback status = %d, want %d", blockedResponse.Code, http.StatusForbidden)
	}

	request := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8765/api/servers", nil)
	request.RemoteAddr = "127.0.0.1:4321"
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("loopback status = %d, want %d", response.Code, http.StatusOK)
	}
	if strings.Contains(response.Body.String(), "admin-only-secret") {
		t.Fatal("server list returned a credential")
	}
}

func TestBackupAndRestoreRecoverEarlierDatabaseState(t *testing.T) {
	store, dataDir := openTestStore(t)
	server := saveTestServer(t, store, Server{ID: "srv-test", Name: "恢复测试", Status: "在用"})
	backup, err := store.CreateBackup(context.Background(), "manual")
	if err != nil {
		t.Fatalf("CreateBackup() error = %v", err)
	}
	backupPath := filepath.Join(dataDir, "backups", backup.Name)
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(backupPath + suffix); !os.IsNotExist(err) {
			t.Fatalf("verified standalone backup has sidecar %q", suffix)
		}
	}
	server.Status = "停用"
	if _, err := store.SaveServer(context.Background(), server); err != nil {
		t.Fatalf("update server before restore: %v", err)
	}
	if err := store.DB.Close(); err != nil {
		t.Fatalf("close database before restore: %v", err)
	}

	if err := restoreDatabase(dataDir, backupPath); err != nil {
		t.Fatalf("restoreDatabase() error = %v", err)
	}
	if err := checkDataDirectory(dataDir); err != nil {
		t.Fatalf("checkDataDirectory() after restore = %v", err)
	}

	restored, err := OpenStore(dataDir)
	if err != nil {
		t.Fatalf("OpenStore() after restore: %v", err)
	}
	defer restored.DB.Close()
	got, err := restored.GetServer(context.Background(), server.ID)
	if err != nil {
		t.Fatalf("GetServer() after restore: %v", err)
	}
	if got.Status != "在用" {
		t.Fatalf("restored status = %q, want %q", got.Status, "在用")
	}

	preservedFiles, err := filepath.Glob(filepath.Join(dataDir, "servers.sqlite.pre-restore-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(preservedFiles) != 1 {
		t.Fatalf("preserved current database files = %d, want 1", len(preservedFiles))
	}
}

func TestDailyBackupWorksBeforeRetentionLimit(t *testing.T) {
	store, _ := openTestStore(t)
	backup, err := store.CreateBackup(context.Background(), "daily")
	if err != nil {
		t.Fatalf("CreateBackup(daily) error = %v", err)
	}
	if backup.Kind != "daily" {
		t.Fatalf("backup kind = %q, want %q", backup.Kind, "daily")
	}
}

func TestImportAllowsUnlinkedRecordsAndPreservesCredentials(t *testing.T) {
	store, _ := openTestStore(t)
	result, err := store.CommitImport(context.Background(), ImportBundle{
		Servers:      []Server{{ID: "srv-import", Name: "导入服务器", AdminUsername: "admin", AdminPassword: "admin-secret"}},
		Applications: []Application{{ID: "app-import", Name: "未关联应用", AdminUsername: "app-admin", AdminSecret: "app-secret"}},
	})
	if err != nil {
		t.Fatalf("CommitImport() error = %v", err)
	}
	if result.ServersAdded != 1 || result.ApplicationsAdded != 1 {
		t.Fatalf("import counts = (%d, %d), want (1, 1)", result.ServersAdded, result.ApplicationsAdded)
	}

	servers, err := store.ListServers(context.Background(), "导入服务器", "")
	if err != nil {
		t.Fatalf("ListServers() after import: %v", err)
	}
	if len(servers) != 1 || servers[0].ID == "srv-import" {
		t.Fatal("imported server should receive a generated ID")
	}
	server := servers[0]
	if server.HostServerID != "" {
		t.Fatal("import should allow unlinked server")
	}
	if server.AdminUsername != "admin" || server.AdminPassword != "admin-secret" {
		t.Fatal("import did not preserve server administrator credentials")
	}

	applications, err := store.ListApplications(context.Background(), "未关联应用", "")
	if err != nil {
		t.Fatalf("ListApplications() after import: %v", err)
	}
	if len(applications) != 1 || applications[0].ID == "app-import" {
		t.Fatal("imported application should receive a generated ID")
	}
	application := applications[0]
	if application.ServerID != "" || application.AdminSecret != "app-secret" {
		t.Fatal("import did not preserve an unlinked application and its credentials")
	}
}

func TestCreateAPIUsesGeneratedImmutableRecordIDsAndBilingualServerNames(t *testing.T) {
	store, _ := openTestStore(t)
	handler := newAppHandler(store)

	serverBody, err := json.Marshal(Server{
		ID: "user-server-id", NameEn: "api-server", NameZh: "接口服务器",
		AccessMethods: []ServerAccessMethod{{ID: "user-access-id", Protocol: "SSH", Port: "22", Enabled: true, Primary: true}},
	})
	if err != nil {
		t.Fatalf("encode server payload: %v", err)
	}
	serverRequest := httptest.NewRequest(http.MethodPost, "/api/servers", strings.NewReader(string(serverBody)))
	serverRequest.RemoteAddr = "127.0.0.1:12345"
	serverRequest.Host = "localhost"
	serverRequest.Header.Set("Content-Type", "application/json")
	serverResponse := httptest.NewRecorder()
	handler.ServeHTTP(serverResponse, serverRequest)
	if serverResponse.Code != http.StatusCreated {
		t.Fatalf("create server status = %d, want %d: %s", serverResponse.Code, http.StatusCreated, serverResponse.Body.String())
	}
	var server Server
	if err := json.Unmarshal(serverResponse.Body.Bytes(), &server); err != nil {
		t.Fatalf("decode created server: %v", err)
	}
	if server.ID == "user-server-id" || !strings.HasPrefix(server.ID, "srv_") || server.NameEn != "api-server" || server.NameZh != "接口服务器" {
		t.Fatal("server creation did not generate an ID or preserve both names")
	}
	if len(server.AccessMethods) != 1 || server.AccessMethods[0].ID == "user-access-id" || !strings.HasPrefix(server.AccessMethods[0].ID, "access_") {
		t.Fatal("server access method did not receive a generated ID")
	}

	applicationBody := `{"id":"user-application-id","name":"test app","server_id":"` + server.ID + `"}`
	applicationRequest := httptest.NewRequest(http.MethodPost, "/api/applications", strings.NewReader(applicationBody))
	applicationRequest.RemoteAddr = "127.0.0.1:12345"
	applicationRequest.Host = "localhost"
	applicationRequest.Header.Set("Content-Type", "application/json")
	applicationResponse := httptest.NewRecorder()
	handler.ServeHTTP(applicationResponse, applicationRequest)
	if applicationResponse.Code != http.StatusCreated {
		t.Fatalf("create application status = %d, want %d: %s", applicationResponse.Code, http.StatusCreated, applicationResponse.Body.String())
	}
	var application Application
	if err := json.Unmarshal(applicationResponse.Body.Bytes(), &application); err != nil {
		t.Fatalf("decode created application: %v", err)
	}
	if application.ID == "user-application-id" || !strings.HasPrefix(application.ID, "app_") || application.ServerID != server.ID {
		t.Fatal("application creation did not generate an ID or preserve its server relationship")
	}

	updatedBody := `{"id":"attempted-change","name_en":"api-server-updated","name_zh":"接口服务器更新"}`
	updateRequest := httptest.NewRequest(http.MethodPut, "/api/servers/"+server.ID, strings.NewReader(updatedBody))
	updateRequest.RemoteAddr = "127.0.0.1:12345"
	updateRequest.Host = "localhost"
	updateRequest.Header.Set("Content-Type", "application/json")
	updateResponse := httptest.NewRecorder()
	handler.ServeHTTP(updateResponse, updateRequest)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("update server status = %d, want %d: %s", updateResponse.Code, http.StatusOK, updateResponse.Body.String())
	}
	var updated Server
	if err := json.Unmarshal(updateResponse.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode updated server: %v", err)
	}
	if updated.ID != server.ID || updated.NameEn != "api-server-updated" || updated.NameZh != "接口服务器更新" {
		t.Fatal("server update changed its generated ID or lost the bilingual names")
	}
	accessUpdateRequest := httptest.NewRequest(http.MethodPut, "/api/servers/"+server.ID+"/access-methods/"+server.AccessMethods[0].ID,
		strings.NewReader(`{"id":"attempted-access-change","protocol":"SSH","port":"2222","enabled":true,"primary":true}`))
	accessUpdateRequest.RemoteAddr = "127.0.0.1:12345"
	accessUpdateRequest.Host = "localhost"
	accessUpdateRequest.Header.Set("Content-Type", "application/json")
	accessUpdateResponse := httptest.NewRecorder()
	handler.ServeHTTP(accessUpdateResponse, accessUpdateRequest)
	if accessUpdateResponse.Code != http.StatusOK {
		t.Fatalf("update access method status = %d, want %d: %s", accessUpdateResponse.Code, http.StatusOK, accessUpdateResponse.Body.String())
	}
	var updatedAccessMethod ServerAccessMethod
	if err := json.Unmarshal(accessUpdateResponse.Body.Bytes(), &updatedAccessMethod); err != nil || updatedAccessMethod.ID != server.AccessMethods[0].ID {
		t.Fatal("access method update changed its generated ID")
	}
	applicationUpdateRequest := httptest.NewRequest(http.MethodPut, "/api/applications/"+application.ID,
		strings.NewReader(`{"id":"attempted-application-change","name":"test app updated","server_id":"`+server.ID+`"}`))
	applicationUpdateRequest.RemoteAddr = "127.0.0.1:12345"
	applicationUpdateRequest.Host = "localhost"
	applicationUpdateRequest.Header.Set("Content-Type", "application/json")
	applicationUpdateResponse := httptest.NewRecorder()
	handler.ServeHTTP(applicationUpdateResponse, applicationUpdateRequest)
	if applicationUpdateResponse.Code != http.StatusOK {
		t.Fatalf("update application status = %d, want %d: %s", applicationUpdateResponse.Code, http.StatusOK, applicationUpdateResponse.Body.String())
	}
	var updatedApplication Application
	if err := json.Unmarshal(applicationUpdateResponse.Body.Bytes(), &updatedApplication); err != nil || updatedApplication.ID != application.ID {
		t.Fatal("application update changed its generated ID")
	}
	linked, err := store.GetApplication(context.Background(), application.ID)
	if err != nil || linked.ServerID != server.ID {
		t.Fatal("server update broke the application relationship")
	}
}

func TestImportGeneratesIDsAndRemapsServerRelationships(t *testing.T) {
	store, _ := openTestStore(t)
	result, err := store.CommitImport(context.Background(), ImportBundle{
		Servers: []Server{
			{ID: "source-parent", NameEn: "parent-host", NameZh: "父宿主机"},
			{ID: "source-child", NameEn: "child-host", NameZh: "子服务器", HostServerID: "source-parent"},
		},
		Applications: []Application{{ID: "source-app", Name: "linked app", ServerID: "source-child"}},
	})
	if err != nil {
		t.Fatalf("CommitImport() error = %v", err)
	}
	if result.ServersAdded != 2 || result.ApplicationsAdded != 1 {
		t.Fatalf("import counts = (%d, %d), want (2, 1)", result.ServersAdded, result.ApplicationsAdded)
	}
	servers, err := store.ListServers(context.Background(), "", "")
	if err != nil {
		t.Fatalf("ListServers() after import: %v", err)
	}
	serverByName := make(map[string]Server, len(servers))
	for _, server := range servers {
		serverByName[server.NameEn] = server
	}
	parent, parentFound := serverByName["parent-host"]
	child, childFound := serverByName["child-host"]
	if !parentFound || !childFound || parent.ID == "source-parent" || child.ID == "source-child" {
		t.Fatal("imported servers did not receive generated IDs")
	}
	if child.HostServerID != parent.ID || child.NameZh != "子服务器" {
		t.Fatal("server hierarchy or bilingual names were not remapped and preserved")
	}
	applications, err := store.ListApplications(context.Background(), "linked app", "")
	if err != nil {
		t.Fatalf("ListApplications() after import: %v", err)
	}
	if len(applications) != 1 || applications[0].ID == "source-app" || applications[0].ServerID != child.ID {
		t.Fatal("imported application ID or server relationship was not remapped")
	}
}

func TestParseServerRowsAcceptsBilingualNamesWithoutLegacyNameColumn(t *testing.T) {
	servers, warnings, err := parseServerRows(map[int]map[int]string{
		1: {1: "ID", 2: "英文名称", 3: "中文名称", 4: "状态"},
		2: {1: "source-server", 2: "edge-node", 3: "边缘节点", 4: "在用"},
	})
	if err != nil {
		t.Fatalf("parseServerRows() error = %v", err)
	}
	if len(warnings) != 0 || len(servers) != 1 || servers[0].NameEn != "edge-node" || servers[0].NameZh != "边缘节点" {
		t.Fatalf("parsed servers = %#v, warnings = %#v", servers, warnings)
	}
}

func TestRestoreRejectsInvalidBackupWithoutChangingDatabase(t *testing.T) {
	store, dataDir := openTestStore(t)
	server := saveTestServer(t, store, Server{ID: "srv-test", Name: "保持现状", Status: "在用"})
	badBackup := filepath.Join(t.TempDir(), "broken.sqlite")
	if err := os.WriteFile(badBackup, []byte("not a sqlite database"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := restoreDatabase(dataDir, badBackup); err == nil {
		t.Fatal("restoreDatabase() accepted an invalid backup")
	}
	got, err := store.GetServer(context.Background(), server.ID)
	if err != nil {
		t.Fatalf("GetServer() after rejected restore: %v", err)
	}
	if got.Status != "在用" {
		t.Fatalf("database changed after rejected restore: status = %q", got.Status)
	}
}
