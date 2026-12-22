//go:build gui

package main

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRestoreRejectsOldSchemaBeforeReplacingInventory(t *testing.T) {
	store, directory := openTestStore(t)
	saveTestServer(t, store, Server{ID: "preserved-server", NameEn: "preserved.example.test", NameZh: "保留测试", PrimaryIPType: "ipv4"})
	if err := store.DB.Close(); err != nil {
		t.Fatal(err)
	}
	backupPath := filepath.Join(t.TempDir(), "old.sqlite")
	backup, err := sql.Open("sqlite", sqliteDSN(backupPath))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := backup.Exec("CREATE TABLE fixture (value TEXT); PRAGMA user_version = 19"); err != nil {
		t.Fatal(err)
	}
	backup.Close()
	if err := restoreDatabase(directory, backupPath); err == nil {
		t.Fatal("restore accepted an old database schema")
	}
	reopened, err := OpenReadOnlyStore(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.DB.Close()
	if _, err := reopened.GetServer(context.Background(), "preserved-server"); err != nil {
		t.Fatal("rejected restore changed the active inventory", err)
	}
}

func TestWorkspaceDescriptionValidationAndBackup(t *testing.T) {
	store, directory := openTestStore(t)
	saveTestServer(t, store, Server{ID: "workspace-server", NameEn: "workspace.example.test", NameZh: "工作区测试", PrimaryIPType: "ipv4"})
	saveTestAuthorization(t, store, "synthetic-workspace-code", []string{"workspace-server"}, nil)
	if err := store.SaveWorkspaceDescription(context.Background(), "Private infrastructure", ""); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveWorkspaceDescription(context.Background(), "stale", ""); !errors.Is(err, errWorkspaceDescriptionChanged) {
		t.Fatal("stale description overwrote database", err)
	}
	for _, value := range []string{strings.Repeat("界", 241), "two\nlines", "nul\x00value"} {
		if err := store.SaveWorkspaceDescription(context.Background(), value, "Private infrastructure"); err == nil {
			t.Fatal("invalid description saved")
		}
	}
	if _, err := store.DB.Exec("UPDATE workspace_metadata SET description = ?", "invalid\nline"); err == nil {
		t.Fatal("database accepted multiline description")
	}
	if _, err := store.DB.Exec("INSERT INTO workspace_metadata(singleton, description) VALUES (2, '')"); err == nil {
		t.Fatal("database accepted second workspace metadata row")
	}
	grantsList, err := store.listMCPAuthorizations(context.Background(), time.Now())
	if err != nil || len(grantsList) != 1 || grantsList[0].Scopes[0].Name != "workspace.example.test" {
		t.Fatal("authorization scope omitted English server name", err)
	}
	descriptionBackup, err := store.CreateBackup(context.Background(), "manual")
	if err != nil {
		t.Fatal(err)
	}
	store.DB.Close()
	if err := restoreDatabase(directory, filepath.Join(store.BackupDir, descriptionBackup.Name)); err != nil {
		t.Fatal(err)
	}
	restored, err := OpenStore(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.DB.Close()
	description, err := restored.WorkspaceDescription(context.Background())
	if err != nil || description != "Private infrastructure" {
		t.Fatal("restored backup lost description", err)
	}
}
