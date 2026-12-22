package main

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
)

func TestExistingDatabaseRequiresCurrentSchema(t *testing.T) {
	for _, version := range []int{18, 19, 21} {
		t.Run(fmt.Sprint(version), func(t *testing.T) {
			directory := t.TempDir()
			path := filepath.Join(directory, "servers.sqlite")
			db, err := sql.Open("sqlite", sqliteDSN(path))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(fmt.Sprintf("CREATE TABLE fixture (value TEXT); INSERT INTO fixture VALUES ('preserved'); PRAGMA user_version = %d", version)); err != nil {
				t.Fatal(err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			for _, open := range []func(string) (*Store, error){OpenStore, OpenReadOnlyStore} {
				if store, err := open(directory); err == nil {
					store.DB.Close()
					t.Fatal("unsupported schema was accepted")
				}
			}
			if err := checkSQLiteFile(context.Background(), path); err == nil {
				t.Fatal("unsupported backup schema was accepted")
			}
			db, err = sql.Open("sqlite", sqliteReadOnlyDSN(path))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			var actualVersion, tableCount int
			var value string
			if err := db.QueryRow("PRAGMA user_version").Scan(&actualVersion); err != nil || actualVersion != version {
				t.Fatal("schema rejection changed database version", err)
			}
			if err := db.QueryRow("SELECT value FROM fixture").Scan(&value); err != nil || value != "preserved" {
				t.Fatal("schema rejection changed data", err)
			}
			if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table'").Scan(&tableCount); err != nil || tableCount != 1 {
				t.Fatal("schema rejection initialized inventory tables", err)
			}
		})
	}
}
