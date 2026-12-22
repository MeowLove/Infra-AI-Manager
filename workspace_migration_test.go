//go:build gui

package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func syntheticSchema18(t *testing.T) string {
	t.Helper()
	store, directory := openTestStore(t)
	saveTestServer(t, store, Server{ID: "migration-server", NameEn: "migration.example.test", NameZh: "迁移测试", PrimaryIPType: "ipv4"})
	saveTestAuthorization(t, store, "synthetic-migration-code", []string{"migration-server"}, nil)
	if _, err := store.DB.Exec("DROP TABLE record_edit_locks; DROP TABLE resource_references; DROP TABLE resource_tags; ALTER TABLE servers DROP COLUMN environment; ALTER TABLE applications DROP COLUMN environment; ALTER TABLE applications DROP COLUMN backup_location; DROP TABLE workspace_metadata; PRAGMA user_version = 18"); err != nil {
		t.Fatal(err)
	}
	if err := store.DB.Close(); err != nil {
		t.Fatal(err)
	}
	return directory
}

func TestWorkspaceSchema19MigrationPreservesInventoryAndBackup(t *testing.T) {
	directory := syntheticSchema18(t)
	if store, err := OpenReadOnlyStore(directory); err == nil {
		store.DB.Close()
		t.Fatal("read-only MCP accepted schema 18")
	}
	store, err := OpenStore(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer store.DB.Close()
	var servers, grants, version int
	if err := store.DB.QueryRow("SELECT COUNT(*) FROM servers").Scan(&servers); err != nil {
		t.Fatal(err)
	}
	if err := store.DB.QueryRow("SELECT COUNT(*) FROM mcp_authorizations").Scan(&grants); err != nil {
		t.Fatal(err)
	}
	store.DB.QueryRow("PRAGMA user_version").Scan(&version)
	if servers != 1 || grants != 1 || version != 20 {
		t.Fatal("migration changed existing records or failed to advance schema")
	}
	backups, err := store.ListBackups()
	if err != nil || len(backups) != 1 || backups[0].Kind != "manual" {
		t.Fatal("verified migration backup missing", err)
	}
	backup, err := sql.Open("sqlite", sqliteReadOnlyDSN(filepath.Join(store.BackupDir, backups[0].Name)))
	if err != nil {
		t.Fatal(err)
	}
	defer backup.Close()
	if err := backup.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 18 {
		t.Fatal("backup does not preserve schema 18", err)
	}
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
	if err != nil || len(grantsList) != 1 || grantsList[0].Scopes[0].Name != "migration.example.test" {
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

func TestWorkspaceMigrationFailureKeepsSchema18(t *testing.T) {
	for _, failure := range []string{"backup", "transaction"} {
		t.Run(failure, func(t *testing.T) {
			directory := syntheticSchema18(t)
			db, err := sql.Open("sqlite", sqliteDSN(filepath.Join(directory, "servers.sqlite")))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if failure == "backup" {
				if err := os.WriteFile(filepath.Join(directory, "backup-blocker"), []byte("test"), 0600); err != nil {
					t.Fatal(err)
				}
				store := &Store{DB: db, DBPath: filepath.Join(directory, "servers.sqlite"), BackupDir: filepath.Join(directory, "backup-blocker")}
				if err := store.migrateInventorySchema(context.Background()); err == nil {
					t.Fatal("migration proceeded without backup")
				}
			} else {
				if _, err := db.Exec("CREATE VIEW workspace_metadata AS SELECT 1 AS singleton, '' AS description"); err != nil {
					t.Fatal(err)
				}
				if opened, err := OpenStore(directory); err == nil {
					opened.DB.Close()
					t.Fatal("migration ignored schema conflict")
				}
			}
			var version, count int
			if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 18 {
				t.Fatal("failed migration changed schema version", err)
			}
			if err := db.QueryRow("SELECT COUNT(*) FROM servers").Scan(&count); err != nil || count != 1 {
				t.Fatal("failed migration changed inventory", err)
			}
		})
	}
}

func TestConcurrentWorkspaceMigration(t *testing.T) {
	directory := syntheticSchema18(t)
	var group sync.WaitGroup
	for index := 0; index < 4; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			store, err := OpenStore(directory)
			if err != nil {
				t.Error(err)
				return
			}
			store.DB.Close()
		}()
	}
	group.Wait()
}
