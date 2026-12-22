//go:build gui

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func workspaceTestRequest(t *testing.T, app *appServer, method, path string, value any, revision string) *httptest.ResponseRecorder {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(method, "http://127.0.0.1"+path, strings.NewReader(string(data)))
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set("Content-Type", "application/json")
	if revision != "" {
		request.Header.Set("X-Workspace-Revision", revision)
	}
	response := httptest.NewRecorder()
	app.ServeHTTP(response, request)
	return response
}

func testWorkspaceApplication(t *testing.T) (*appServer, string, string) {
	t.Helper()
	store, first := openTestStore(t)
	_, second := openTestStore(t)
	first, _ = canonicalWorkspaceDir(first)
	second, _ = canonicalWorkspaceDir(second)
	app := newAppHandler(store).(*appServer)
	app.configPath = filepath.Join(t.TempDir(), "config.json")
	_, err := updateApplicationConfig(app.configPath, func(config *applicationConfig) error {
		config.DefaultWorkspaceDescription = "Private test infrastructure"
		config.Workspaces = []workspaceConfig{{ID: "company", Description: "Company test infrastructure", DataDir: second}}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.store.DB.Close() })
	return app, first, second
}

func TestConfigurationDefaultsAndConcurrentUpdates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	config, err := readApplicationConfig(path)
	if err != nil || config.Language != "en" || config.DefaultWorkspaceID != "" || len(config.Workspaces) != 0 {
		t.Fatalf("unexpected defaults: %+v, %v", config, err)
	}
	var group sync.WaitGroup
	for index := 0; index < 8; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			_, err := updateApplicationConfig(path, func(config *applicationConfig) error {
				config.DefaultWorkspaceDescription += "x"
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		}()
	}
	group.Wait()
	config, err = readApplicationConfig(path)
	if err != nil || config.DefaultWorkspaceDescription != "xxxxxxxx" {
		t.Fatal("concurrent config updates were lost", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "data_dir") {
		t.Fatal("default directory was persisted", err)
	}
	if _, err := updateApplicationConfig(path, func(config *applicationConfig) error { config.Language = "xx"; return nil }); err == nil {
		t.Fatal("invalid language saved")
	}
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := updateApplicationConfig(path, func(*applicationConfig) error { return nil }); err == nil {
		t.Fatal("invalid config overwritten")
	}
	data, _ = os.ReadFile(path)
	if string(data) != "{" {
		t.Fatal("malformed config lost")
	}
}

func TestSameWindowWorkspaceSwitchAndMCPIsolation(t *testing.T) {
	app, first, second := testWorkspaceApplication(t)
	saveTestServer(t, app.store, Server{ID: "same-id", NameEn: "first.test", NameZh: "默认测试", PrimaryIPType: "ipv4"})
	other, err := OpenStore(second)
	if err != nil {
		t.Fatal(err)
	}
	saveTestServer(t, other, Server{ID: "same-id", NameEn: "second.test", NameZh: "公司测试", PrimaryIPType: "ipv4"})
	other.DB.Close()
	saveTestAuthorization(t, app.store, "synthetic-default-code", []string{"same-id"}, nil)
	mcp, err := newReadOnlyMCPServerWithConfig(first, app.configPath)
	if err != nil {
		t.Fatal(err)
	}
	defer mcp.store.DB.Close()
	app.pendingImports["old-token"] = pendingImport{}
	app.authorizationCodes["old-code"] = temporaryAuthorizationCode{}
	response := workspaceTestRequest(t, app, http.MethodPost, "/api/workspaces/switch", map[string]string{"key": "extra:company"}, "1")
	if response.Code != http.StatusNoContent {
		t.Fatal(response.Body.String())
	}
	if app.store.DataDir != second || app.defaultDataDir != first || len(app.pendingImports) != 0 || len(app.authorizationCodes) != 0 {
		t.Fatal("switch retained previous workspace state")
	}
	current, err := app.currentWorkspace()
	if err != nil || current.ID != "company" || current.Description != "Company test infrastructure" {
		t.Fatal("wrong switched identity", err)
	}
	stale := workspaceTestRequest(t, app, http.MethodPost, "/api/applications", map[string]string{"name": "stale"}, "1")
	if stale.Code != http.StatusConflict {
		t.Fatal("stale write crossed workspaces")
	}
	result, err := mcp.callTool(context.Background(), json.RawMessage(`{"name":"list_servers","arguments":{}}`))
	if err != nil || !strings.Contains(result.Content[0]["text"], "first.test") {
		t.Fatal("GUI switch retargeted MCP", err)
	}
	companyMCP, err := newReadOnlyMCPServerWithConfig(second, app.configPath)
	if err != nil {
		t.Fatal(err)
	}
	defer companyMCP.store.DB.Close()
	if companyMCP.workspace.MCPName != "infra-ai-manager-company" || mcp.workspace.MCPName != "infra-ai-manager" {
		t.Fatal("incorrect binding names")
	}
	identity, err := companyMCP.callTool(context.Background(), json.RawMessage(`{"name":"get_workspace","arguments":{}}`))
	if err != nil || !strings.Contains(identity.Content[0]["text"], "Company test infrastructure") {
		t.Fatal("MCP description omitted", err)
	}
	unlock := json.RawMessage(`{"name":"unlock_credentials","arguments":{"code":"synthetic-default-code"}}`)
	if _, err := mcp.callTool(context.Background(), unlock); err != nil {
		t.Fatal(err)
	}
	if _, err := companyMCP.callTool(context.Background(), unlock); err == nil {
		t.Fatal("authorization crossed inventories")
	}
	config := workspaceCodexConfig(current, filepath.Join(t.TempDir(), "infra-ai-manager.exe"))
	if !strings.Contains(config, "# Infra AI Manager Workspace description: Company test infrastructure") || !strings.Contains(config, "[mcp_servers.infra-ai-manager-company]") {
		t.Fatal("template missing identity or description")
	}
	response = workspaceTestRequest(t, app, http.MethodPost, "/api/workspaces/switch", map[string]string{"key": "default"}, "2")
	if response.Code != http.StatusNoContent || app.store.DataDir != first {
		t.Fatal("failed to return to default")
	}
	for _, directory := range []string{first, second} {
		store, err := OpenReadOnlyStore(directory)
		if err != nil {
			t.Fatal(err)
		}
		var version int
		err = store.DB.QueryRow("PRAGMA user_version").Scan(&version)
		store.DB.Close()
		if err != nil || version != 18 {
			t.Fatal("schema changed")
		}
	}
}

func TestWorkspaceCRUDValidationAndFailureRecovery(t *testing.T) {
	app, first, second := testWorkspaceApplication(t)
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		response := workspaceTestRequest(t, app, method, "/api/workspaces/default", workspaceConfig{DataDir: second}, "")
		if response.Code != http.StatusBadRequest {
			t.Fatal("default directory changed or registration deleted")
		}
	}
	for _, input := range []workspaceConfig{
		{ID: "company", DataDir: first}, {ID: "bad space", DataDir: first}, {ID: "", DataDir: second},
		{ID: "duplicate-path", DataDir: second}, {ID: "default-duplicate", DataDir: first},
		{ID: "missing", DataDir: filepath.Join(t.TempDir(), "missing")},
	} {
		response := workspaceTestRequest(t, app, http.MethodPost, "/api/workspaces", input, "")
		if response.Code != http.StatusBadRequest {
			t.Fatalf("invalid workspace accepted: %s", input.ID)
		}
	}
	response := workspaceTestRequest(t, app, http.MethodPut, "/api/workspaces/default", workspaceConfig{ID: "home", Description: "Private infrastructure"}, "")
	if response.Code != http.StatusNoContent {
		t.Fatal(response.Body.String())
	}
	current, _ := app.currentWorkspace()
	if current.ID != "home" || current.MCPName != "infra-ai-manager-home" {
		t.Fatal("default ID was not updated")
	}
	response = workspaceTestRequest(t, app, http.MethodPost, "/api/workspaces/switch", map[string]string{"key": "extra:company"}, "")
	if response.Code != http.StatusNoContent {
		t.Fatal(response.Body.String())
	}
	missing := filepath.Join(t.TempDir(), "missing")
	response = workspaceTestRequest(t, app, http.MethodPut, "/api/workspaces/extra:company", workspaceConfig{ID: "company-new", DataDir: missing}, "")
	if response.Code != http.StatusBadRequest || app.store.DataDir != second {
		t.Fatal("failed directory change damaged active workspace")
	}
	_, third := openTestStore(t)
	third, _ = canonicalWorkspaceDir(third)
	response = workspaceTestRequest(t, app, http.MethodPut, "/api/workspaces/extra:company", workspaceConfig{ID: "company-new", Description: "Changed description", DataDir: third}, "")
	if response.Code != http.StatusNoContent || app.store.DataDir != third {
		t.Fatal("active directory edit did not switch safely", response.Body.String())
	}
	response = workspaceTestRequest(t, app, http.MethodDelete, "/api/workspaces/extra:company-new", nil, "")
	if response.Code != http.StatusNoContent || app.store.DataDir != first {
		t.Fatal("deleting active registration failed to return to default")
	}
	if _, err := os.Stat(filepath.Join(third, "servers.sqlite")); err != nil {
		t.Fatal("registration removal deleted inventory")
	}
	config, _ := readApplicationConfig(app.configPath)
	if len(config.Workspaces) != 0 || config.DefaultWorkspaceID != "home" {
		t.Fatal("unexpected final config")
	}
	response = workspaceTestRequest(t, app, http.MethodPut, "/api/settings", map[string]string{"language": "ru"}, "")
	config, _ = readApplicationConfig(app.configPath)
	if response.Code != http.StatusOK || config.Language != "ru" || config.DefaultWorkspaceID != "home" {
		t.Fatal("language update replaced workspace settings")
	}
}

func TestWorkspaceSwitchWaitsForRequestsAndRejectsStaleConfig(t *testing.T) {
	app, _, second := testWorkspaceApplication(t)
	app.runtimeMu.RLock()
	finished := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		finished <- workspaceTestRequest(t, app, http.MethodPost, "/api/workspaces/switch", map[string]string{"key": "extra:company"}, "1")
	}()
	select {
	case <-finished:
		app.runtimeMu.RUnlock()
		t.Fatal("switch raced an active inventory request")
	case <-time.After(20 * time.Millisecond):
	}
	app.runtimeMu.RUnlock()
	if response := <-finished; response.Code != http.StatusNoContent || app.store.DataDir != second {
		t.Fatal("switch failed after request finished")
	}
	request := httptest.NewRequest(http.MethodPut, "http://127.0.0.1/api/workspaces/default", strings.NewReader(`{"id":"home"}`))
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("If-Match", "stale")
	response := httptest.NewRecorder()
	app.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "Configuration changed") {
		t.Fatal("stale config overwrote newer settings")
	}
	config, _ := readApplicationConfig(app.configPath)
	if config.DefaultWorkspaceID != "" {
		t.Fatal(fmt.Sprintf("unexpected ID %q", config.DefaultWorkspaceID))
	}
}

func TestGUIOverrideUsesRegisteredWorkspaceIdentity(t *testing.T) {
	app, _, second := testWorkspaceApplication(t)
	app.defaultDataDir = second
	app.dataDirOverride = true
	config, err := readApplicationConfig(app.configPath)
	if err != nil {
		t.Fatal(err)
	}
	records, err := app.workspaceRecords(config)
	if err != nil || len(records) != 1 || records[0].ID != "company" || !records[0].IsDefault {
		t.Fatal("registered startup directory was duplicated or lost its identity", err)
	}
	response := workspaceTestRequest(t, app, http.MethodPut, "/api/workspaces/default", workspaceConfig{ID: "company-new", Description: "Updated company description"}, "")
	if response.Code != http.StatusNoContent {
		t.Fatal(response.Body.String())
	}
	config, err = readApplicationConfig(app.configPath)
	if err != nil || config.DefaultWorkspaceID != "" || config.Workspaces[0].ID != "company-new" || config.Workspaces[0].Description != "Updated company description" {
		t.Fatal("startup override updated the wrong identity", err)
	}
	identity, err := workspaceIdentityFor(config, second)
	if err != nil || identity.MCPName != "infra-ai-manager-company-new" {
		t.Fatal("GUI and MCP identities differ for registered startup override", err)
	}
}
