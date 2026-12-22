package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const workspaceMetadataSchema = `CREATE TABLE workspace_metadata (
	singleton INTEGER PRIMARY KEY CHECK (singleton = 1),
	description TEXT NOT NULL DEFAULT '' CHECK (
		length(description) <= 240 AND instr(description, char(0)) = 0
		AND instr(description, char(10)) = 0 AND instr(description, char(13)) = 0
	)
)`

var errWorkspaceDescriptionChanged = errors.New("The workspace description changed. Refresh the page and retry")

func validateWorkspaceDescription(description string) error {
	if len([]rune(description)) > 240 || strings.ContainsAny(description, "\r\n\x00") {
		return errors.New("Workspace descriptions must be a single line of up to 240 characters")
	}
	return nil
}

func (s *Store) WorkspaceDescription(ctx context.Context) (string, error) {
	var description string
	if err := s.DB.QueryRowContext(ctx, "SELECT description FROM workspace_metadata WHERE singleton = 1").Scan(&description); err != nil {
		return "", fmt.Errorf("read workspace description: %w", err)
	}
	return description, nil
}

func (s *Store) SaveWorkspaceDescription(ctx context.Context, description, expected string) error {
	if err := validateWorkspaceDescription(description); err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx, "UPDATE workspace_metadata SET description = ? WHERE singleton = 1 AND description = ?", description, expected)
	if err != nil {
		return fmt.Errorf("save workspace description: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return errWorkspaceDescriptionChanged
	}
	return nil
}
