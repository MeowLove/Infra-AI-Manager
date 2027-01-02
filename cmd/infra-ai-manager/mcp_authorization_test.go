//go:build gui

package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestMCPAuthorizationProcessRecovery(t *testing.T) {
	store, dataDir := openTestStore(t)
	ctx := context.Background()
	server := saveTestServer(t, store, Server{ID: "srv-process", NameEn: "process.example.test", NameZh: "进程授权测试", PrimaryIPType: "ipv4"})
	denied := saveTestServer(t, store, Server{ID: "srv-denied-process", NameEn: "denied.example.test", NameZh: "范围外测试", PrimaryIPType: "ipv4"})
	application, err := store.SaveApplication(ctx, Application{
		ID: "app-process", Name: "process-test",
		References: []ResourceReference{{Kind: "file", Path: "./restricted-reference.txt"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	minutes := 360
	code := "synthetic-process-code"
	authorization, err := store.createMCPAuthorization(ctx, mcpCodeHash(code), time.Now().Add(-20*time.Minute), mcpAuthorizationSelection{
		ServerIDs: []string{server.ID}, ApplicationIDs: []string{application.ID}, DurationMinutes: &minutes,
	})
	if err != nil {
		t.Fatal(err)
	}
	call := func(mcp *mcpServer, name string, args map[string]string) mcpToolResult {
		t.Helper()
		params, err := json.Marshal(map[string]any{"name": name, "arguments": args})
		if err != nil {
			t.Fatal(err)
		}
		value, rpcError, notification := mcp.handle(ctx, mcpRequest{Method: "tools/call", Params: params})
		if rpcError != nil || notification {
			t.Fatal("unexpected RPC envelope")
		}
		return value.(mcpToolResult)
	}
	reads := []struct{ tool, query string }{{"get_server_access", server.ID}, {"get_application_access", application.ID}}
	var processes []*mcpServer
	for range 3 {
		mcp, err := newReadOnlyMCPServer(dataDir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { mcp.store.DB.Close() })
		processes = append(processes, mcp)
		for _, read := range reads {
			result := call(mcp, read.tool, map[string]string{"query": read.query})
			if !result.IsError || !strings.HasPrefix(result.Content[0]["text"], "AUTHORIZATION_REQUIRED:") || !strings.Contains(result.Content[0]["text"], "existing active code") {
				t.Fatal("new MCP process did not instruct the Agent to reuse the existing active code")
			}
		}
		result := call(mcp, "unlock_credentials", map[string]string{"code": code})
		var unlocked credentialUnlockResult
		if result.IsError || json.Unmarshal([]byte(result.Content[0]["text"]), &unlocked) != nil {
			t.Fatal("existing six-hour code failed to unlock a new MCP process after twenty minutes")
		}
		if unlocked.Status != "authorized" || unlocked.ExpiresAt != authorization.ExpiresAt.Format(time.RFC3339) || unlocked.ExpiresIn == "" || !strings.HasSuffix(unlocked.Instructions, mcpAuthorizationWorkflow) {
			t.Fatal("unlock result omitted its deadline or recovery guidance")
		}
		if !strings.HasPrefix(unlocked.Instructions, "Use retrieved credentials only for the current task. Before taking remote action, verify that the user authorized the target and the specific operation. "+
			"Delete temporary copies of credentials you created for this task when the task ends or the authorization becomes invalid, whichever comes first. If needed again, retrieve them through MCP with valid authorization. ") {
			t.Fatal("unlock instructions must start with task scope, remote authorization, and temporary credential cleanup guidance")
		}
		for _, read := range reads {
			if result := call(mcp, read.tool, map[string]string{"query": read.query}); result.IsError {
				t.Fatalf("%s failed after reusing the active code", read.tool)
			}
		}
		if result := call(mcp, "get_application_access", map[string]string{"query": "restricted-reference"}); !result.IsError {
			t.Fatal("application credential discovery matched an unshared reference")
		}
		if result := call(mcp, "get_server_access", map[string]string{"query": denied.ID}); !result.IsError || !strings.HasPrefix(result.Content[0]["text"], "AUTHORIZATION_SCOPE_MISMATCH:") {
			t.Fatal("scope mismatch was not identified")
		}
		if result := call(mcp, "unlock_credentials", map[string]string{"code": "incorrect-synthetic-code"}); !result.IsError || !strings.HasPrefix(result.Content[0]["text"], "AUTHORIZATION_CODE_UNAVAILABLE:") {
			t.Fatal("unverifiable code was not identified")
		}
		if result := call(mcp, "get_server_access", map[string]string{"query": server.ID}); result.IsError {
			t.Fatal("failed unlock replaced an existing active authorization")
		}
	}
	processes[0].authorizedUntil = time.Now().Add(-time.Second)
	for _, read := range reads {
		result := call(processes[0], read.tool, map[string]string{"query": read.query})
		if !result.IsError || !strings.HasPrefix(result.Content[0]["text"], "AUTHORIZATION_EXPIRED:") {
			t.Fatal("process deadline was not identified as expired")
		}
	}
	if _, err := store.DB.Exec(`UPDATE mcp_authorizations SET expires_at = ? WHERE id = ?`, time.Now().Add(-time.Second).Unix(), authorization.ID); err != nil {
		t.Fatal(err)
	}
	if result := call(processes[1], "unlock_credentials", map[string]string{"code": code}); !result.IsError || !strings.HasPrefix(result.Content[0]["text"], "AUTHORIZATION_EXPIRED:") {
		t.Fatal("expired stored code was not identified")
	}
	if result := call(processes[1], "get_server_access", map[string]string{"query": server.ID}); !result.IsError || !strings.HasPrefix(result.Content[0]["text"], "AUTHORIZATION_EXPIRED:") {
		t.Fatal("database expiry was not identified while process deadline was still active")
	}
	if _, err := store.DB.Exec(`UPDATE mcp_authorizations SET expires_at = ? WHERE id = ?`, authorization.ExpiresAt.Unix(), authorization.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.revokeMCPAuthorization(ctx, authorization.ID); err != nil {
		t.Fatal(err)
	}
	for _, mcp := range processes[1:] {
		for _, read := range reads {
			result := call(mcp, read.tool, map[string]string{"query": read.query})
			if !result.IsError || !strings.HasPrefix(result.Content[0]["text"], "AUTHORIZATION_REVOKED:") {
				t.Fatal("revocation did not propagate to another unlocked MCP process")
			}
		}
	}
	if result := call(processes[2], "unlock_credentials", map[string]string{"code": code}); !result.IsError || !strings.HasPrefix(result.Content[0]["text"], "AUTHORIZATION_CODE_UNAVAILABLE:") {
		t.Fatal("deleted code was not identified as unavailable")
	}
}

func TestMCPAuthorizationGuidance(t *testing.T) {
	mcp := &mcpServer{}
	value, rpcError, notification := mcp.handle(context.Background(), mcpRequest{Method: "initialize"})
	if rpcError != nil || notification {
		t.Fatal("initialize failed")
	}
	instructions := value.(map[string]any)["instructions"].(string)
	for _, text := range []string{"get_workspace", "list_applications", "Every space-separated", "environment", "tag", "exact", "Metadata", "separately authorized"} {
		if !strings.Contains(strings.ToLower(instructions), strings.ToLower(text)) || !strings.Contains(strings.ToLower(mcpCommandHelp), strings.ToLower(text)) {
			t.Errorf("initialize or CLI workflow omitted %q", text)
		}
	}
	for _, text := range []string{"same active user-provided code", "AUTHORIZATION_REQUIRED", "retry the credential request once"} {
		if !strings.Contains(instructions, text) || !strings.Contains(mcpCommandHelp, text) {
			t.Errorf("initialize or CLI guidance omitted %q", text)
		}
		for _, tool := range mcpToolDefinitions() {
			if tool["name"] == "unlock_credentials" || tool["name"] == "get_server_access" || tool["name"] == "get_application_access" {
				if !strings.Contains(tool["description"].(string), text) {
					t.Errorf("%s omitted %q", tool["name"], text)
				}
			}
		}
	}
}
