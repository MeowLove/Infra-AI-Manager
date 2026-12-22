//go:build gui

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestWorkspaceRegistrationAndMCPIsolation(t *testing.T) {
	registry := filepath.Join(t.TempDir(), "workspaces")
	firstStore, firstDir := openTestStore(t)
	secondStore, secondDir := openTestStore(t)
	for _, store := range []*Store{firstStore, secondStore} {
		saveTestServer(t, store, Server{ID: "shared-id", NameEn: "example.test", NameZh: "隔离测试", PrimaryIPType: "ipv4"})
	}
	saveTestAuthorization(t, firstStore, "synthetic-first-code", []string{"shared-id"}, nil)
	first, err := registerWorkspace(registry, firstDir, "Personal test")
	if err != nil {
		t.Fatal(err)
	}
	second, err := registerWorkspace(registry, secondDir, "Company test")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID || first.MCPName == second.MCPName {
		t.Fatal("independent data directories share identity")
	}
	updated, err := registerWorkspace(registry, firstDir, "Renamed test")
	if err != nil || updated.ID != first.ID || updated.MCPName != first.MCPName {
		t.Fatalf("rename changed binding: %v", err)
	}
	workspaces, err := listWorkspaces(registry, secondDir)
	if err != nil || len(workspaces) != 2 {
		t.Fatalf("registry count = %d, err=%v", len(workspaces), err)
	}
	for _, store := range []*Store{firstStore, secondStore} {
		var version int
		if err := store.DB.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 18 {
			t.Fatalf("schema changed: %d, %v", version, err)
		}
	}
	for index, directory := range []string{firstDir, secondDir} {
		server, err := newReadOnlyMCPServer(directory)
		if err != nil {
			t.Fatal(err)
		}
		defer server.store.DB.Close()
		result, err := server.callTool(context.Background(), json.RawMessage(`{"name":"get_workspace","arguments":{}}`))
		if err != nil || !strings.Contains(result.Content[0]["text"], server.workspace.Name) {
			t.Fatalf("workspace identity unavailable: %v", err)
		}
		_, err = server.callTool(context.Background(), json.RawMessage(`{"name":"unlock_credentials","arguments":{"code":"synthetic-first-code"}}`))
		if (index == 0 && err != nil) || (index == 1 && err == nil) {
			t.Fatalf("authorization crossed directories: index=%d, error=%v", index, err)
		}
		initialized, rpcErr, _ := server.handle(context.Background(), mcpRequest{Method: "initialize"})
		if rpcErr != nil || !strings.Contains(initialized.(map[string]any)["instructions"].(string), server.workspace.Name) {
			t.Fatal("initialize omitted workspace identity")
		}
	}
	config := workspaceCodexConfig(updated, `C:\Example App\infra-ai-manager.exe`)
	if !strings.Contains(config, "[mcp_servers."+first.MCPName+"]") || !strings.Contains(config, `"-data-dir"`) {
		t.Fatal("generated configuration omitted fixed binding")
	}
}

func TestWorkspaceValidationAndConcurrentRegistration(t *testing.T) {
	registry := filepath.Join(t.TempDir(), "workspaces")
	_, directory := openTestStore(t)
	if _, err := registerWorkspace(registry, directory, " "); err == nil {
		t.Fatal("empty name accepted")
	}
	missing := filepath.Join(t.TempDir(), "missing")
	if _, err := registerWorkspace(registry, missing, "Missing"); err == nil {
		t.Fatal("uninitialized directory accepted")
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatal("failed registration created a data directory")
	}
	var group sync.WaitGroup
	for index := 0; index < 4; index++ {
		_, directory := openTestStore(t)
		group.Add(1)
		go func() {
			defer group.Done()
			if _, err := registerWorkspace(registry, directory, "Concurrent test"); err != nil {
				t.Error(err)
			}
		}()
	}
	group.Wait()
	workspaces, err := listWorkspaces(registry, directory)
	if err != nil || len(workspaces) != 5 {
		t.Fatalf("concurrent registration lost entries: %d, %v", len(workspaces), err)
	}
	path := filepath.Join(directory, "workspace.json")
	invalid := []byte(`{"name":`)
	if err := os.WriteFile(path, invalid, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := registerWorkspace(registry, directory, "Replacement"); err == nil {
		t.Fatal("malformed metadata overwritten")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != string(invalid) {
		t.Fatal("original malformed metadata was lost")
	}
}
