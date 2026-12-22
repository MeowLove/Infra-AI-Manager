//go:build gui

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecordWriterAPIAndPortablePicker(t *testing.T) {
	store, _ := openTestStore(t)
	server := saveTestServer(t, store, Server{NameEn: "api-lock.example.test", NameZh: "接口锁测试", PrimaryIPType: "ipv4"})
	first := newAppHandler(store).(*appServer)
	second := newAppHandler(store).(*appServer)
	path := "/api/writers/servers/" + server.ID
	acquired := workspaceTestRequest(t, first, "POST", path, map[string]bool{"force": false}, "")
	if acquired.Code != http.StatusOK {
		t.Fatal("writer acquisition failed", acquired.Code)
	}
	var lock struct{ Token string }
	if err := json.Unmarshal(acquired.Body.Bytes(), &lock); err != nil || lock.Token == "" {
		t.Fatal("writer token missing", err)
	}
	if response := workspaceTestRequest(t, second, "POST", path, map[string]bool{"force": false}, ""); response.Code != http.StatusConflict {
		t.Fatal("conflicting editor accepted", response.Code)
	}
	if response := workspaceTestRequest(t, second, "POST", path, map[string]bool{"force": true}, ""); response.Code != http.StatusOK {
		t.Fatal("takeover failed", response.Code)
	}
	data, _ := json.Marshal(server)
	request := httptest.NewRequest("PUT", "http://127.0.0.1/api/servers/"+server.ID, strings.NewReader(string(data)))
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Writer-Token", lock.Token)
	response := httptest.NewRecorder()
	first.ServeHTTP(response, request)
	if response.Code != http.StatusConflict {
		t.Fatal("stale editor saved through API", response.Code)
	}

	base, err := executableDirectory()
	if err != nil {
		t.Fatal(err)
	}
	selected := filepath.Join(base, "reference fixtures", "资料.txt")
	first.selectLocalPath = func(kind string) (string, error) {
		if kind != "file" {
			t.Fatal("wrong picker kind")
		}
		return selected, nil
	}
	picked := workspaceTestRequest(t, first, "POST", "/api/local-paths/select", map[string]string{"kind": "file"}, "")
	var result struct{ Path string }
	if err := json.Unmarshal(picked.Body.Bytes(), &result); err != nil || picked.Code != http.StatusOK {
		t.Fatal("picker failed", err)
	}
	if filepath.Clean(filepath.Join(base, result.Path)) != selected || filepath.IsAbs(result.Path) {
		t.Fatal("picker did not preserve a relative path")
	}
	first.selectLocalPath = func(string) (string, error) { return "", nil }
	if response := workspaceTestRequest(t, first, "POST", "/api/local-paths/select", map[string]string{"kind": "folder"}, ""); response.Code != http.StatusNoContent {
		t.Fatal("cancelled picker did not return no content")
	}
	if path, err := portableLocalPath(base, filepath.Join(filepath.Dir(base), "fixture")); err != nil || !strings.Contains(path, "..") {
		t.Fatal("parent path was not relative", err)
	}
	if path, err := portableLocalPath(`C:\fixture`, `D:\fixture`); err != nil || path != `D:\fixture` {
		t.Fatal("cross-volume path changed", err)
	}
}

func TestMetadataImportAndSchema19Upgrade(t *testing.T) {
	ctx := context.Background()
	store, _ := openTestStore(t)
	refs, err := parseImportedReferences(`[{"label":"fixture","kind":"file","path":"./fixture.txt"}]`)
	if err != nil || len(refs) != 1 || refs[0].ShareWithMCP {
		t.Fatal("import reference parsing failed", err)
	}
	if _, err := parseImportedReferences(`[{"kind":"url","path":"invalid"}]`); err == nil {
		t.Fatal("invalid reference imported")
	}
	result, err := store.CommitImport(ctx, ImportBundle{
		Servers:      []Server{{ID: "source-server", NameEn: "import.example.test", NameZh: "导入测试", PrimaryIPType: "ipv4", Environment: "staging", Tags: []string{"import"}, References: refs, Purpose: "line 1\nline 2"}},
		Applications: []Application{{ID: "source-app", Name: "Import fixture", ServerID: "source-server", Environment: "staging", Tags: []string{"import"}, References: refs, BackupLocation: ".\\backup"}},
	})
	if err != nil || result.ServersAdded != 1 || result.ApplicationsAdded != 1 {
		t.Fatal("metadata import failed", err)
	}
	servers, err := store.ListServers(ctx, "import", "")
	if err != nil || len(servers) != 1 || len(servers[0].References) != 1 || servers[0].Environment != "staging" {
		t.Fatal("server import lost metadata", err)
	}
	apps, err := store.ListApplications(ctx, "import", "")
	if err != nil || len(apps) != 1 || apps[0].BackupLocation != ".\\backup" || len(apps[0].References) != 1 || apps[0].ServerID != servers[0].ID {
		t.Fatal("application import lost metadata or association", err)
	}
	if err := store.SaveWorkspaceDescription(ctx, "Schema 19 fixture", ""); err != nil {
		t.Fatal(err)
	}
	_, err = store.DB.Exec("DROP TABLE record_edit_locks; DROP TABLE resource_references; DROP TABLE resource_tags; ALTER TABLE servers DROP COLUMN environment; ALTER TABLE applications DROP COLUMN environment; ALTER TABLE applications DROP COLUMN backup_location; PRAGMA user_version = 19")
	if err != nil {
		t.Fatal(err)
	}
	store.DB.Close()
	migrated, err := OpenStore(store.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	defer migrated.DB.Close()
	description, err := migrated.WorkspaceDescription(ctx)
	if err != nil || description != "Schema 19 fixture" {
		t.Fatal("migration lost workspace description", err)
	}
	preserved, err := migrated.GetServer(ctx, servers[0].ID)
	if err != nil || preserved.Purpose != "line 1\nline 2" || preserved.Environment != "" || len(preserved.Tags) != 0 {
		t.Fatal("migration lost inventory or did not initialize metadata", err)
	}
	backups, err := migrated.ListBackups()
	if err != nil || len(backups) < 2 {
		t.Fatal("schema 19 pre-migration backup missing", err)
	}
}

func TestWorkspaceSwitchReleasesOnlyOwnLocks(t *testing.T) {
	app, _, _ := testWorkspaceApplication(t)
	ctx := context.Background()
	server := saveTestServer(t, app.store, Server{NameEn: "switch.example.test", NameZh: "切换锁测试", PrimaryIPType: "ipv4"})
	if _, err := app.store.AcquireWriter(ctx, "servers", server.ID, app.writerSession, false); err != nil {
		t.Fatal(err)
	}
	previous := app.store.DataDir
	response := workspaceTestRequest(t, app, "POST", "/api/workspaces/switch", map[string]string{"key": "extra:company"}, "")
	if response.Code != http.StatusNoContent {
		t.Fatal("workspace switch failed", response.Code)
	}
	store, err := OpenStore(previous)
	if err != nil {
		t.Fatal(err)
	}
	defer store.DB.Close()
	server, err = store.GetServer(ctx, server.ID)
	if err != nil || server.WriterActive {
		t.Fatal("workspace switch left its lock behind", err)
	}
}

func TestMCPToolMetadataFiltersAndReferenceSharing(t *testing.T) {
	store, _ := openTestStore(t)
	saveTestServer(t, store, Server{
		NameEn: "mcp-filter.example.test", NameZh: "工具筛选测试", PrimaryIPType: "ipv4", Environment: "production", Tags: []string{"finance"},
		References: []ResourceReference{{Kind: "file", Label: "Shared", Path: "./public-fixture.txt", ShareWithMCP: true}, {Kind: "file", Label: "Local", Path: "./local-fixture.txt"}},
	})
	server := &mcpServer{store: store}
	for _, check := range []struct {
		tool, query, environment, tag string
		count                         int
	}{
		{"list_servers", "", "PRODUCTION", "finance", 1},
		{"list_servers", "", "staging", "finance", 0},
		{"search_servers", "public-fixture", "production", "finance", 1},
		{"search_servers", "local-fixture", "production", "finance", 0},
		{"search_servers", "mcp-filter", "production", "fin", 0},
	} {
		raw, _ := json.Marshal(map[string]any{"name": check.tool, "arguments": map[string]string{"query": check.query, "environment": check.environment, "tag": check.tag}})
		result, err := server.callTool(context.Background(), raw)
		if err != nil {
			t.Fatal(err)
		}
		var items []map[string]any
		text := result.Content[0]["text"]
		if err := json.Unmarshal([]byte(text), &items); err != nil || len(items) != check.count || strings.Contains(text, "local-fixture") {
			t.Fatal("tool filter or shared reference contract failed", err)
		}
	}
}
