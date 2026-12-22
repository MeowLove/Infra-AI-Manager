//go:build gui

package main

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkspaceTitleIncludesDescriptionAndUpdatesAfterSave(t *testing.T) {
	for _, workspace := range []workspaceIdentity{
		{ID: "company", Name: "company", MCPName: "infra-ai-manager-company"},
		{Name: "Default workspace", MCPName: "infra-ai-manager"},
		{Name: "Unregistered workspace"},
	} {
		base := workspaceWindowName(workspace)
		workspace.Description = "服务器 <company>"
		if actual := workspaceWindowName(workspace); actual != base+" · "+workspace.Description {
			t.Fatal("workspace title did not retain its authored description")
		}
	}
	store, directory := openTestStore(t)
	application := newAppHandler(store).(*appServer)
	application.configPath = filepath.Join(directory, "config.json")
	var title string
	application.workspaceChanged = func(name string) { title = name }
	response := workspaceTestRequest(t, application, "PUT", "/api/workspace/description", map[string]string{
		"description": "Private infrastructure", "expected_description": "",
	}, "")
	if response.Code != http.StatusNoContent || !strings.HasSuffix(title, " · Private infrastructure") {
		t.Fatal("saving description did not refresh the native title")
	}
	response = workspaceTestRequest(t, application, "PUT", "/api/workspace/description", map[string]string{
		"description": "Company infrastructure", "expected_description": "",
	}, "")
	if response.Code == http.StatusNoContent || !strings.HasSuffix(title, " · Private infrastructure") {
		t.Fatal("stale description changed the title")
	}
}

func TestNativeGUIMessagesUseSharedCatalog(t *testing.T) {
	for _, test := range []struct{ locale, source, expected string }{
		{"en", "-data-dir requires a directory", "-data-dir requires a directory"},
		{"zh-Hans", "Default workspace", "默认工作区"},
		{"zh-Hans", "Server header row not found", "未找到服务器表头行"},
		{"ru", "Default workspace", "Рабочее пространство по умолчанию"},
		{"en", `Unknown argument "-unknown"`, `Unknown argument "-unknown"`},
		{"zh-Hans", `Open read-only SQLite database: C:\demo\servers.sqlite`, `以只读方式打开 SQLite 数据库: C:\demo\servers.sqlite`},
		{"ru", "Invalid config.json: unexpected EOF", "Недопустимый config.json: unexpected EOF"},
		{"unsupported", "-data-dir requires a directory", "-data-dir requires a directory"},
	} {
		if actual := translateGUIMessage(test.locale, test.source); actual != test.expected {
			t.Errorf("%s: got %q, want %q", test.locale, actual, test.expected)
		}
	}
	_, javascript, _, err := loadWebAssets()
	if err != nil || !strings.HasPrefix(javascript, "\"use strict\";\nconst localeCatalog = ") || !strings.Contains(javascript, `"Invalid config.json: {0}"`) {
		t.Fatal("shared catalog is missing from embedded browser assets", err)
	}
}

func TestNativeMessagesFallBackToEnglishSource(t *testing.T) {
	guiMessages["test-partial"] = map[string]string{"Edit server": "Example translation"}
	defer delete(guiMessages, "test-partial")
	for _, message := range []string{"Default workspace", `Unknown argument "示例"`} {
		if actual := translateGUIMessage("test-partial", message); actual != message {
			t.Errorf("fallback got %q, want %q", actual, message)
		}
	}
}
