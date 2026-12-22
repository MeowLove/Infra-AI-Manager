package main

import (
	"context"
	"errors"
	"fmt"
)

func (s *Store) migrateInventorySchema(ctx context.Context) error {
	unlock, err := lockApplicationConfig(s.DBPath + ".migration.lock")
	if err != nil {
		return err
	}
	defer unlock()
	var version int
	if err := s.DB.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == schemaVersion {
		return nil
	}
	if version != 18 && version != 19 {
		return errors.New("The database schema changed before migration. Reopen the workspace")
	}
	if _, err := s.CreateBackup(ctx, "manual"); err != nil {
		return fmt.Errorf("backup before schema 20 migration: %w", err)
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	statements := make([]string, 0)
	if version == 18 {
		statements = append(statements, workspaceMetadataSchema, "INSERT INTO workspace_metadata (singleton, description) VALUES (1, '')")
	}
	statements = append(statements,
		"ALTER TABLE servers ADD COLUMN environment TEXT NOT NULL DEFAULT ''",
		"ALTER TABLE applications ADD COLUMN environment TEXT NOT NULL DEFAULT ''",
		"ALTER TABLE applications ADD COLUMN backup_location TEXT NOT NULL DEFAULT ''")
	statements = append(statements, resourceSchema...)
	statements = append(statements, "PRAGMA user_version = 20")
	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("migrate workspace to schema 20: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit schema 20 migration: %w", err)
	}
	return nil
}
