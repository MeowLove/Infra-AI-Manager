//go:build gui

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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
	if server.NameEn == "" || server.NameZh == "" {
		t.Fatal("saveTestServer requires English and Chinese names")
	}
	if server.PrimaryIPType == "" {
		t.Fatal("saveTestServer requires an explicit primary IP type")
	}
	saved, err := store.SaveServer(context.Background(), server)
	if err != nil {
		t.Fatalf("SaveServer() error = %v", err)
	}
	return saved
}

func TestOpenStoreRejectsExistingSchemaWithoutMigration(t *testing.T) {
	dataDir := t.TempDir()
	store, err := OpenStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB.Exec(`CREATE TABLE preserved_data (value TEXT); INSERT INTO preserved_data VALUES ('kept'); PRAGMA user_version = 14`); err != nil {
		t.Fatal(err)
	}
	if err := store.DB.Close(); err != nil {
		t.Fatal(err)
	}
	if opened, err := OpenStore(dataDir); err == nil {
		_ = opened.DB.Close()
		t.Fatal("opened a non-current database schema")
	}
	readOnly, err := sql.Open("sqlite", sqliteReadOnlyDSN(filepath.Join(dataDir, "servers.sqlite")))
	if err != nil {
		t.Fatal(err)
	}
	defer readOnly.Close()
	var value string
	if err := readOnly.QueryRow(`SELECT value FROM preserved_data`).Scan(&value); err != nil || value != "kept" {
		t.Fatalf("database content changed after rejection: value=%q err=%v", value, err)
	}
	var version int
	if err := readOnly.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil || version != 14 {
		t.Fatalf("schema version changed after rejection: version=%d err=%v", version, err)
	}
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
		ID: "srv-test", NameEn: "test-server", NameZh: "测试服务器", Purpose: "只读元数据测试", PrimaryIPType: "ipv4",
		AccessMethods: []ServerAccessMethod{{ID: "access-test", Protocol: "SSH", AddressMode: "custom", Host: "server.example.test", Username: "admin", Password: "admin-only-secret", PublicKey: "ssh-ed25519 public-key", PrivateKey: "private-key-secret", KeyPassphrase: "key-passphrase-secret", Enabled: true, Primary: true}},
	})
	if _, err := store.SaveApplication(context.Background(), Application{
		ID: "app-test", Name: "测试应用", Status: "运行中", Purpose: "测试用途", ServerID: "srv-test", AdminUsername: "app-admin", AdminSecret: "app-only-secret",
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
	if !strings.Contains(serverText, `"applications":[{"id":"app-test","name":"测试应用","status":"运行中","purpose":"测试用途"}]`) {
		t.Fatal("search_servers omitted the linked application summary")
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
	if !strings.Contains(listText, `"applications":[{"id":"app-test","name":"测试应用","status":"运行中","purpose":"测试用途"}]`) {
		t.Fatal("list_servers omitted the linked application summary")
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
	if len(definitions) != 8 {
		t.Fatalf("MCP tool count = %d, want 8 read and authorization tools", len(definitions))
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

func TestMCPPrivacyBoundariesAndApplicationTiers(t *testing.T) {
	store, _ := openTestStore(t)
	server := saveTestServer(t, store, Server{
		NameEn: "privacy-tier-server", NameZh: "隐私分层服务器", PrimaryIPType: "ipv4",
		Owner: "private-owner-marker", SerialNumber: "private-serial-marker", PurchaseWarrantyInfo: "private-warranty-marker",
		Notes: "visible-server-note", PrivateNotes: "private-server-note-marker",
		AccessMethods: []ServerAccessMethod{
			{Protocol: "SSH", AddressMode: "custom", Host: "198.51.100.77", Port: "22", Username: "private-user-marker", Password: "private-password-marker", Enabled: true, Private: true},
			{Protocol: "RDP", AddressMode: "custom", Host: "192.0.2.77", Port: "3389", Username: "visible-user", Password: "visible-password", Enabled: true},
		},
	})
	application, err := store.SaveApplication(context.Background(), Application{
		ID: "app-privacy-tier", Name: "Privacy tier app", Status: "active", Purpose: "visible-app-purpose",
		ServerID: server.ID, URL: "https://privacy-tier.example.test", Port: "443", AdminUsername: "app-admin-marker",
		AdminSecret: "app-secret-marker", Notes: "visible-app-note", PrivateNotes: "private-app-note-marker",
	})
	if err != nil {
		t.Fatal(err)
	}
	hasPrivateMethod := false
	for _, method := range server.AccessMethods {
		hasPrivateMethod = hasPrivateMethod || method.Private
	}
	if server.PrivateNotes != "private-server-note-marker" || application.PrivateNotes != "private-app-note-marker" || !hasPrivateMethod {
		t.Fatal("private fields did not persist through save and reload")
	}

	mcp := &mcpServer{store: store}
	call := func(name string, args map[string]string) (string, error) {
		t.Helper()
		params, marshalErr := json.Marshal(map[string]any{"name": name, "arguments": args})
		if marshalErr != nil {
			return "", marshalErr
		}
		result, callErr := mcp.callTool(context.Background(), params)
		if callErr != nil {
			return "", callErr
		}
		return result.Content[0]["text"], nil
	}
	for _, query := range []string{"private-owner-marker", "private-serial-marker", "private-warranty-marker", "private-server-note-marker", "198.51.100.77", "private-password-marker"} {
		result, callErr := call("search_servers", map[string]string{"query": query})
		if callErr != nil || result != "[]" {
			t.Fatalf("search_servers matched a protected value, err=%v", callErr)
		}
	}
	detail, err := call("search_servers", map[string]string{"query": "visible-server-note"})
	if err != nil || !strings.Contains(detail, "visible-server-note") || strings.Contains(detail, "private-") || strings.Contains(detail, "198.51.100.77") {
		t.Fatal("server operational detail violated the private-field boundary")
	}
	appOverview, err := call("list_applications", nil)
	if err != nil || !strings.Contains(appOverview, "visible-app-purpose") || strings.Contains(appOverview, "privacy-tier.example.test") || strings.Contains(appOverview, "app-admin-marker") {
		t.Fatal("application overview did not follow its field tier")
	}
	appDetail, err := call("search_applications", map[string]string{"query": "visible-app-purpose"})
	if err != nil || !strings.Contains(appDetail, "privacy-tier.example.test") || strings.Contains(appDetail, "app-admin-marker") || strings.Contains(appDetail, "app-secret-marker") || strings.Contains(appDetail, "private-app-note-marker") {
		t.Fatal("application operational detail violated the private-field boundary")
	}
	for _, query := range []string{"private-app-note-marker", "app-secret-marker", "app-admin-marker"} {
		result, callErr := call("search_applications", map[string]string{"query": query})
		if callErr != nil || result != "[]" {
			t.Fatalf("search_applications matched a protected value, err=%v", callErr)
		}
	}

	code := "privacy-tier-code"
	saveTestAuthorization(t, store, code, []string{server.ID}, []string{application.ID})
	if _, err := call("unlock_credentials", map[string]string{"code": code}); err != nil {
		t.Fatal(err)
	}
	serverAccess, err := call("get_server_access", map[string]string{"query": server.ID})
	if err != nil || strings.Contains(serverAccess, "private-password-marker") || strings.Contains(serverAccess, "198.51.100.77") || !strings.Contains(serverAccess, "visible-password") {
		t.Fatal("authorized server credential result included a private method or omitted a public one")
	}
	if _, err := call("get_server_access", map[string]string{"query": "198.51.100.77"}); err == nil {
		t.Fatal("private access-method host located a server for credential retrieval")
	}
	appAccess, err := call("get_application_access", map[string]string{"query": application.ID})
	if err != nil || !strings.Contains(appAccess, "app-admin-marker") || !strings.Contains(appAccess, "app-secret-marker") || strings.Contains(appAccess, "private-app-note-marker") {
		t.Fatal("authorized application credential result did not follow its field tier")
	}
}

func TestMCPAuthorizationScopesAndRevocation(t *testing.T) {
	store, _ := openTestStore(t)
	savedAllowed := saveTestServer(t, store, Server{ID: "srv-allowed", NameEn: "allowed-server", NameZh: "授权服务器", PrimaryIPType: "ipv4", PublicIPv4: "192.0.2.70", AccessMethods: []ServerAccessMethod{{Protocol: "SSH", AddressMode: "primary", Username: "allowed", Password: "allowed-secret", Enabled: true}}})
	savedDenied := saveTestServer(t, store, Server{ID: "srv-denied", NameEn: "denied-server", NameZh: "未授权服务器", PrimaryIPType: "ipv4", PublicIPv4: "192.0.2.71"})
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

func TestMCPAuthorizationDuration(t *testing.T) {
	store, _ := openTestStore(t)
	server := saveTestServer(t, store, Server{ID: "srv-duration", NameEn: "duration-server", NameZh: "时长测试", PrimaryIPType: "ipv4"})
	now := time.Now().UTC().Truncate(time.Second)
	selection := mcpAuthorizationSelection{ServerIDs: []string{server.ID}}
	authorization, err := store.createMCPAuthorization(context.Background(), mcpCodeHash("default-duration"), now, selection)
	if err != nil || !authorization.ExpiresAt.Equal(now.Add(15*time.Minute)) {
		t.Fatalf("default authorization expiry = %v, error = %v", authorization.ExpiresAt, err)
	}
	for _, minutes := range []int{10, 15, 60, 73, 360, 720, -1, 0, 9, 721, int(^uint(0) >> 1)} {
		selection.DurationMinutes = &minutes
		authorization, err := store.createMCPAuthorization(context.Background(), mcpCodeHash(time.Duration(minutes).String()), now, selection)
		if minutes < 10 || minutes > 720 {
			if !errors.Is(err, errInvalidMCPAuthorizationDuration) {
				t.Errorf("duration %d error = %v", minutes, err)
			}
			continue
		}
		if err != nil || !authorization.ExpiresAt.Equal(now.Add(time.Duration(minutes)*time.Minute)) {
			t.Errorf("duration %d expiry = %v, error = %v", minutes, authorization.ExpiresAt, err)
		}
		id, expires, err := store.verifyMCPAuthorization(context.Background(), mcpCodeHash(time.Duration(minutes).String()), now.Add(time.Minute))
		if err != nil || id != authorization.ID || !expires.Equal(authorization.ExpiresAt) {
			t.Errorf("duration %d verification changed expiry or failed: %v", minutes, err)
		}
		if err := store.checkMCPAuthorizationScope(context.Background(), authorization.ID, authorization.ExpiresAt.Add(-time.Second), "server", server.ID); err != nil {
			t.Errorf("duration %d expired early: %v", minutes, err)
		}
		if err := store.checkMCPAuthorizationScope(context.Background(), authorization.ID, authorization.ExpiresAt, "server", server.ID); err == nil {
			t.Errorf("duration %d accepted a credential read at expiry", minutes)
		}
	}
}

func TestMCPAuthorizationCleanup(t *testing.T) {
	for _, trigger := range []string{"cleanup", "generation", "failed generation"} {
		t.Run(trigger, func(t *testing.T) {
			store, _ := openTestStore(t)
			ctx := context.Background()
			server := saveTestServer(t, store, Server{ID: "srv-cleanup", NameEn: "cleanup-server", NameZh: "清理测试", PrimaryIPType: "ipv4"})
			application, err := store.SaveApplication(ctx, Application{ID: "app-cleanup", Name: "cleanup-app"})
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC().Truncate(time.Second)
			selection := mcpAuthorizationSelection{ServerIDs: []string{server.ID}, ApplicationIDs: []string{application.ID}}
			active, err := store.createMCPAuthorization(ctx, mcpCodeHash("active-cleanup"), now, selection)
			if err != nil {
				t.Fatal(err)
			}
			expired, err := store.createMCPAuthorization(ctx, mcpCodeHash("expired-cleanup"), now.Add(-15*time.Minute), selection)
			if err != nil {
				t.Fatal(err)
			}
			if id, _, err := store.verifyMCPAuthorization(ctx, mcpCodeHash("expired-cleanup"), now); err != nil || id != "" {
				t.Fatalf("expired authorization verification error = %v", err)
			}
			if err := store.checkMCPAuthorizationScope(ctx, expired.ID, now, "server", server.ID); err == nil {
				t.Fatal("expired authorization allowed a credential read before cleanup")
			}
			listed, err := store.listMCPAuthorizations(ctx, now)
			if err != nil || len(listed) != 1 || listed[0].ID != active.ID {
				t.Fatalf("active authorization listing failed: %v", err)
			}
			if err := store.cleanupExpiredMCPAuthorizations(ctx, now.Add(-time.Second)); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := store.DB.QueryRow(`SELECT COUNT(*) FROM mcp_authorizations`).Scan(&count); err != nil || count != 2 {
				t.Fatalf("cleanup removed an authorization before expiry: count %d, error %v", count, err)
			}
			wantExpired := 0
			switch trigger {
			case "cleanup":
				if err := store.cleanupExpiredMCPAuthorizations(ctx, now); err != nil {
					t.Fatal(err)
				}
			case "generation":
				if _, err := store.createMCPAuthorization(ctx, mcpCodeHash("new-cleanup"), now, selection); err != nil {
					t.Fatal(err)
				}
			case "failed generation":
				selection.ServerIDs = []string{"missing-server"}
				if _, err := store.createMCPAuthorization(ctx, mcpCodeHash("failed-cleanup"), now, selection); !errors.Is(err, ErrNotFound) {
					t.Fatalf("invalid scope error = %v", err)
				}
				wantExpired = 1
			}
			for _, table := range []string{"mcp_authorizations", "mcp_authorized_servers", "mcp_authorized_applications"} {
				column := "authorization_id"
				if table == "mcp_authorizations" {
					column = "id"
				}
				query := `SELECT COUNT(*) FROM ` + table + ` WHERE ` + column + ` = ?`
				if err := store.DB.QueryRow(query, expired.ID).Scan(&count); err != nil || count != wantExpired {
					t.Errorf("%s expired row count = %d, want %d, error = %v", table, count, wantExpired, err)
				}
				if err := store.DB.QueryRow(query, active.ID).Scan(&count); err != nil || count != 1 {
					t.Errorf("%s active row count = %d, error = %v", table, count, err)
				}
			}
		})
	}
}

func TestMCPAuthorizationAPIDurationValidation(t *testing.T) {
	store, _ := openTestStore(t)
	server := saveTestServer(t, store, Server{ID: "srv-api-duration", NameEn: "api-duration", NameZh: "接口时长测试", PrimaryIPType: "ipv4"})
	handler := newAppHandler(store)
	for _, duration := range []string{"", "15", "60", "360", "720", "10", "73", "0", "9", "721", "-1", "10.5", `"60"`} {
		body := `{"server_ids":["` + server.ID + `"]`
		if duration != "" {
			body += `,"duration_minutes":` + duration
		}
		body += `}`
		request := httptest.NewRequest(http.MethodPost, "/api/mcp/authorization", strings.NewReader(body))
		request.RemoteAddr = "127.0.0.1:12345"
		request.Host = "localhost"
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		before := time.Now().Truncate(time.Second)
		handler.ServeHTTP(response, request)
		var minutes int
		invalid := duration != "" && (json.Unmarshal([]byte(duration), &minutes) != nil || minutes < 10 || minutes > 720)
		if invalid {
			if response.Code != http.StatusBadRequest {
				t.Errorf("duration %q status = %d, want 400", duration, response.Code)
			}
			continue
		}
		if duration == "" {
			minutes = 15
		}
		if response.Code != http.StatusOK {
			t.Fatalf("duration %q status = %d", duration, response.Code)
		}
		var result mcpAuthorization
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.ExpiresAt.Before(before.Add(time.Duration(minutes)*time.Minute)) || result.ExpiresAt.After(time.Now().Add(time.Duration(minutes)*time.Minute)) {
			t.Errorf("duration %q generated an incorrect expiry", duration)
		}
	}
}

func TestMCPAuthorizationAPIAllowsMultipleScopedCodesAndRevocation(t *testing.T) {
	store, _ := openTestStore(t)
	first := saveTestServer(t, store, Server{ID: "srv-api-one", NameEn: "authorization-one", NameZh: "授权一", PrimaryIPType: "ipv4"})
	second := saveTestServer(t, store, Server{ID: "srv-api-two", NameEn: "authorization-two", NameZh: "授权二", PrimaryIPType: "ipv4"})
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
	listedCodes := make(map[string]string, len(authorizations))
	for _, authorization := range authorizations {
		listedCodes[authorization.ID] = authorization.Code
	}
	if listedCodes[firstCode["id"]] != firstCode["code"] || listedCodes[secondCode["id"]] != secondCode["code"] {
		t.Fatal("active authorization list did not return the codes held in process memory")
	}

	revokeRequest := httptest.NewRequest(http.MethodDelete, "/api/mcp/authorizations/"+firstCode["id"], nil)
	revokeRequest.RemoteAddr = "127.0.0.1:12345"
	revokeRequest.Host = "localhost"
	revokeResponse := httptest.NewRecorder()
	handler.ServeHTTP(revokeResponse, revokeRequest)
	if revokeResponse.Code != http.StatusNoContent {
		t.Fatalf("revoke authorization status = %d, want 204", revokeResponse.Code)
	}
	listRequest = httptest.NewRequest(http.MethodGet, "/api/mcp/authorizations", nil)
	listRequest.RemoteAddr = "127.0.0.1:12345"
	listRequest.Host = "localhost"
	listResponse = httptest.NewRecorder()
	handler.ServeHTTP(listResponse, listRequest)
	authorizations = nil
	if err := json.Unmarshal(listResponse.Body.Bytes(), &authorizations); err != nil {
		t.Fatalf("decode authorization list after revoke: %v", err)
	}
	for _, authorization := range authorizations {
		if authorization.ID == firstCode["id"] || authorization.Code == firstCode["code"] {
			t.Fatal("revoked authorization code remained available in the GUI list")
		}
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

func TestServerAccessMethodsSupportMultipleProtocolsAndCredentialFiltering(t *testing.T) {
	store, _ := openTestStore(t)
	server := saveTestServer(t, store, Server{
		ID: "srv-multi", NameEn: "multi-protocol-server", NameZh: "多协议服务器", PrimaryIPType: "ipv4", PublicIPv4: "192.0.2.40",
		AccessMethods: []ServerAccessMethod{
			{ID: "access-ssh", Protocol: "SSH", AddressMode: "custom", Host: "192.0.2.40", Port: "22", Username: "linux", Password: "ssh-secret", Enabled: true, Primary: true},
			{ID: "access-rdp", Protocol: "RDP", AddressMode: "custom", Host: "192.0.2.40", Port: "3389", Username: "Administrator", Password: "rdp-secret", Domain: "EXAMPLE", Enabled: true},
			{ID: "access-disabled", Protocol: "VNC", AddressMode: "custom", Host: "192.0.2.40", Port: "5900", Password: "hidden-secret", Enabled: false},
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
	if searchText != "[]" {
		t.Fatal("operational search matched access-method data")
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
	helpText := strings.Join(strings.Fields(string(contents)), " ")
	if !strings.Contains(helpText, "infra-ai-manager-mcp.exe help") {
		t.Fatal("help output omitted command usage")
	}
	for _, instruction := range []string{"Compare its ID and mcp_name with the task", "Keep resource lookup, unlock and credential reads on that binding", "retry once", "Perform only user-authorized operations"} {
		if !strings.Contains(helpText, instruction) {
			t.Errorf("help output omitted %q", instruction)
		}
	}
	if strings.Contains(helpText, "服务器") || strings.Contains(helpText, "凭据") {
		t.Fatal("MCP help should use English text")
	}
	if err := output.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestMCPCommandListAndPasswd(t *testing.T) {
	store, dataDir := openTestStore(t)
	saveTestServer(t, store, Server{
		ID: "srv-cli", NameEn: "cli-test-server", NameZh: "CLI 测试服务器", PublicIPv4: "192.0.2.5", Purpose: "命令行测试",
		PrimaryIPType: "ipv6", PublicIPv6: "2001:db8::5",
		AccessMethods: []ServerAccessMethod{{Protocol: "SSH", AddressMode: "primary", Port: "22", Enabled: true, Primary: true, Password: "cli-password", PrivateKey: "cli-private-key"}},
	})
	saveTestServer(t, store, Server{
		ID: "srv-ip", NameEn: "ip-match-server", NameZh: "IP 精确匹配服务器", PrimaryIPType: "ipv4", PublicIPv4: "198.51.100.24", PrivateIP: "ZeroTier: 10.0.0.24",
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
		strings.Count(text, `"address_mode":"primary"`) != 1 ||
		strings.Count(text, `"host":"2001:db8::5"`) != 1 {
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

func TestDatabaseTablesUseCoreFirstColumnOrder(t *testing.T) {
	store, _ := openTestStore(t)
	tests := []struct {
		table string
		want  []string
	}{
		{
			table: "servers",
			want: []string{
				"id", "name_en", "name_zh", "status", "type", "purpose", "public_ipv4", "public_ipv6", "private_ip",
				"host_server_id", "provider", "region", "rack_position", "owner", "serial_number", "mac_address", "purchase_warranty_info", "operating_system", "os_version", "cpu", "cpu_model",
				"memory_mb", "disk_gb", "backup_location", "last_verified", "notes", "private_notes", "created_at", "updated_at", "primary_ip_type", "environment",
			},
		},
		{
			table: "applications",
			want: []string{
				"id", "name", "status", "purpose", "server_id", "url", "port", "admin_username", "admin_secret",
				"deployment_mode", "platform", "data_directory", "config_directory", "dependencies", "backup_method",
				"auto_update", "runbook", "last_verified", "notes", "private_notes", "created_at", "updated_at", "environment", "backup_location",
			},
		},
		{
			table: "server_access_methods",
			want: []string{
				"id", "server_id", "protocol", "auth_mode", "host", "port", "username", "domain", "enabled",
				"is_primary", "is_private", "password", "public_key", "private_key", "key_passphrase", "last_verified", "notes",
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

func TestServerCPUModelPersistsAndCanBeSearched(t *testing.T) {
	store, _ := openTestStore(t)
	saved := saveTestServer(t, store, Server{
		NameEn: "cpu-model-test", NameZh: "CPU 型号测试", PrimaryIPType: "ipv4",
		CPU: "8", CPUModel: "AMD EPYC 9654",
	})
	if saved.CPU != "8" || saved.CPUModel != "AMD EPYC 9654" {
		t.Fatalf("saved CPU fields = cores %q, model %q", saved.CPU, saved.CPUModel)
	}
	matches, err := store.ListServers(context.Background(), "EPYC 9654", "")
	if err != nil || len(matches) != 1 || matches[0].ID != saved.ID {
		t.Fatalf("CPU model search returned %d servers, err=%v", len(matches), err)
	}
	metadata := serverMetadata(saved)
	if metadata.CPU != "8" || metadata.CPUModel != "AMD EPYC 9654" {
		t.Fatalf("MCP CPU fields = cores %q, model %q", metadata.CPU, metadata.CPUModel)
	}
}

func TestServerAssetFieldsPersistAndCanBeSearched(t *testing.T) {
	store, _ := openTestStore(t)
	saved := saveTestServer(t, store, Server{
		NameEn: "asset-fields-test", NameZh: "资产字段测试", PrimaryIPType: "ipv4",
		SerialNumber: "SN-TEST-123", MACAddress: "02:00:00:00:00:01",
		PurchaseWarrantyInfo: "Purchased 2026; warranty through 2028", RackPosition: "Rack A / U12",
	})
	for _, query := range []string{"SN-TEST-123", "02:00:00:00:00:01", "warranty through 2028", "Rack A / U12"} {
		matches, err := store.ListServers(context.Background(), query, "")
		if err != nil || len(matches) != 1 || matches[0].ID != saved.ID {
			t.Fatalf("asset field search returned %d servers for query, err=%v", len(matches), err)
		}
	}
	metadata := serverMetadata(saved)
	if metadata.MACAddress != saved.MACAddress || metadata.RackPosition != saved.RackPosition {
		t.Fatal("MCP metadata did not preserve allowed server asset fields")
	}
}

func TestMCPMetadataUsesCoreFirstFieldOrder(t *testing.T) {
	serverJSON, err := json.Marshal(serverMetadata(Server{
		ID: "srv-order", NameEn: "Order test", NameZh: "Order test", Status: "active", Type: "cloud", Purpose: "primary workload", PrimaryIPType: "ipv4",
		PublicIPv4: "192.0.2.20", Provider: "Example", OperatingSystem: "Linux", Notes: "maintenance note",
		AccessMethods: []ServerAccessMethod{{ID: "access-order", Protocol: "SSH", AuthMode: "key", Host: "192.0.2.20", Port: "22", Username: "root", PrivateKey: "must-not-appear"}},
	}))
	if err != nil {
		t.Fatalf("encode ordered server metadata: %v", err)
	}
	serverText := string(serverJSON)
	serverKeys := []string{`"id"`, `"name_en"`, `"name_zh"`, `"status"`, `"type"`, `"purpose"`, `"primary_ip_type"`, `"public_ipv4"`, `"provider"`, `"operating_system"`, `"notes"`, `"created_at"`}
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
		ServerID: "srv-order", ServerNameEn: "Order test", URL: "https://example.test",
		DeploymentMode: "Docker", Notes: "maintenance note",
	}))
	if err != nil {
		t.Fatalf("encode ordered application metadata: %v", err)
	}
	applicationText := string(applicationJSON)
	applicationKeys := []string{`"id"`, `"name"`, `"status"`, `"purpose"`, `"server_id"`, `"server_name_en"`, `"server_name_zh"`, `"url"`, `"port"`, `"deployment_mode"`, `"notes"`, `"created_at"`}
	previousIndex = -1
	for _, key := range applicationKeys {
		index := strings.Index(applicationText, key)
		if index <= previousIndex {
			t.Fatalf("application metadata field %s is missing or out of order: %s", key, applicationText)
		}
		previousIndex = index
	}
}

func TestMCPStoreIsReadOnly(t *testing.T) {
	store, dataDir := openTestStore(t)
	saveTestServer(t, store, Server{ID: "srv-test", NameEn: "read-only-test", NameZh: "只读测试", PrimaryIPType: "ipv4"})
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
	if server.NameZh != "只读测试" {
		t.Fatalf("server name = %q, want unchanged value", server.NameZh)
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
		ID: "srv-test", NameEn: "test-server", NameZh: "测试服务器", PrimaryIPType: "ipv4",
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
	server := saveTestServer(t, store, Server{ID: "srv-test", NameEn: "restore-test", NameZh: "恢复测试", Status: "在用", PrimaryIPType: "ipv4"})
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
		Servers:      []Server{{ID: "srv-import", NameEn: "import-server", NameZh: "导入服务器", PrimaryIPType: "ipv4"}},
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
	if server.NameEn != "import-server" || server.NameZh != "导入服务器" {
		t.Fatal("import did not preserve the bilingual server names")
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
		ID: "user-server-id", NameEn: "api-server", NameZh: "接口服务器", PrimaryIPType: "ipv4",
		AccessMethods: []ServerAccessMethod{{ID: "user-access-id", Protocol: "SSH", AddressMode: "primary", Port: "22", Enabled: true, Primary: true}},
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

	updatedBody := `{"id":"attempted-change","name_en":"api-server-updated","name_zh":"接口服务器更新","primary_ip_type":"ipv4"}`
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
		strings.NewReader(`{"id":"attempted-access-change","protocol":"SSH","address_mode":"primary","port":"2222","enabled":true,"primary":true}`))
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
			{ID: "source-parent", NameEn: "parent-host", NameZh: "父宿主机", PrimaryIPType: "ipv4"},
			{ID: "source-child", NameEn: "child-host", NameZh: "子服务器", PrimaryIPType: "ipv4", HostServerID: "source-parent",
				SerialNumber: "SN-IMPORT-123", MACAddress: "02:00:00:00:00:02", PurchaseWarrantyInfo: "Warranty through 2029", RackPosition: "Rack B / U08"},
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
	if child.HostServerID != parent.ID || child.NameZh != "子服务器" || child.SerialNumber != "SN-IMPORT-123" ||
		child.MACAddress != "02:00:00:00:00:02" || child.PurchaseWarrantyInfo != "Warranty through 2029" || child.RackPosition != "Rack B / U08" {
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

func TestParseServerRowsAcceptsBilingualNamesAndPrimaryIPType(t *testing.T) {
	servers, warnings, err := parseServerRows(map[int]map[int]string{
		1: {1: "ID", 2: "英文名称", 3: "中文名称", 4: "状态", 5: "主要 IP 类型", 6: "CPU 型号", 7: "CPU 核心数", 8: "序列号", 9: "MAC 地址", 10: "采购与保修信息", 11: "机柜位置"},
		2: {1: "source-server", 2: "edge-node", 3: "边缘节点", 4: "在用", 5: "IPv4", 6: "AMD EPYC 9654", 7: "96", 8: "SN-123", 9: "02:00:00:00:00:01", 10: "Purchased in 2026", 11: "Rack A / U12"},
	})
	if err != nil {
		t.Fatalf("parseServerRows() error = %v", err)
	}
	if len(warnings) != 0 || len(servers) != 1 || servers[0].NameEn != "edge-node" || servers[0].NameZh != "边缘节点" ||
		servers[0].CPUModel != "AMD EPYC 9654" || servers[0].CPU != "96" || servers[0].SerialNumber != "SN-123" ||
		servers[0].MACAddress != "02:00:00:00:00:01" || servers[0].PurchaseWarrantyInfo != "Purchased in 2026" || servers[0].RackPosition != "Rack A / U12" {
		t.Fatalf("parsed servers = %#v, warnings = %#v", servers, warnings)
	}
}

func TestParseServerRowsRejectsSingleNameFormat(t *testing.T) {
	_, _, err := parseServerRows(map[int]map[int]string{
		1: {1: "ID", 2: "名称", 3: "状态"},
		2: {1: "source-server", 2: "server name", 3: "active"},
	})
	if err == nil {
		t.Fatal("server import accepted the single-name format")
	}
}

func TestRestoreRejectsInvalidBackupWithoutChangingDatabase(t *testing.T) {
	store, dataDir := openTestStore(t)
	server := saveTestServer(t, store, Server{ID: "srv-test", NameEn: "preserve-state", NameZh: "保持现状", Status: "在用", PrimaryIPType: "ipv4"})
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
