package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type ResourceReference struct {
	Label        string `json:"label"`
	Kind         string `json:"kind"`
	Path         string `json:"path"`
	ShareWithMCP bool   `json:"share_with_mcp"`
}

var (
	errInvalidEnvironment = errors.New("Environment must be a single line of up to 48 characters")
	errResourceLimit      = errors.New("Use up to 32 tags and 64 references per record")
	errInvalidTag         = errors.New("Tags must be single-line values of up to 48 characters without commas")
	errInvalidReference   = errors.New("Each reference requires a file or folder path and a single-line label of up to 240 characters")
)

var resourceSchema = []string{
	`CREATE TABLE IF NOT EXISTS resource_tags (
		server_id TEXT REFERENCES servers(id) ON DELETE CASCADE,
		application_id TEXT REFERENCES applications(id) ON DELETE CASCADE,
		tag TEXT NOT NULL CHECK(length(tag) BETWEEN 1 AND 48),
		CHECK ((server_id IS NOT NULL) != (application_id IS NOT NULL)),
		UNIQUE(server_id, tag), UNIQUE(application_id, tag)
	)`,
	`CREATE TABLE IF NOT EXISTS resource_references (
		server_id TEXT REFERENCES servers(id) ON DELETE CASCADE,
		application_id TEXT REFERENCES applications(id) ON DELETE CASCADE,
		position INTEGER NOT NULL,
		label TEXT NOT NULL, kind TEXT NOT NULL CHECK(kind IN ('file', 'folder')),
		path TEXT NOT NULL CHECK(length(path) > 0),
		share_with_mcp INTEGER NOT NULL DEFAULT 0 CHECK(share_with_mcp IN (0, 1)),
		CHECK ((server_id IS NOT NULL) != (application_id IS NOT NULL)),
		UNIQUE(server_id, position), UNIQUE(application_id, position)
	)`,
	`CREATE TABLE IF NOT EXISTS record_edit_locks (
		server_id TEXT REFERENCES servers(id) ON DELETE CASCADE UNIQUE,
		application_id TEXT REFERENCES applications(id) ON DELETE CASCADE UNIQUE,
		token TEXT NOT NULL UNIQUE, session_id TEXT NOT NULL, created_at TEXT NOT NULL,
		CHECK ((server_id IS NOT NULL) != (application_id IS NOT NULL))
	)`,
}

func splitResourceTags(value string) []string {
	return strings.FieldsFunc(value, func(character rune) bool {
		return character == ',' || character == '，' || character == '\n' || character == '\r'
	})
}

func resourceOwnerColumn(kind string) (string, error) {
	switch kind {
	case "servers":
		return "server_id", nil
	case "applications":
		return "application_id", nil
	default:
		return "", errors.New("Invalid resource type")
	}
}

func normalizeResourceDetails(environment string, tags []string, references []ResourceReference) (string, []string, error) {
	environment = strings.TrimSpace(environment)
	if len([]rune(environment)) > 48 || strings.ContainsAny(environment, "\r\n\x00") {
		return "", nil, errInvalidEnvironment
	}
	if len(tags) > 32 || len(references) > 64 {
		return "", nil, errResourceLimit
	}
	cleaned := make([]string, 0, len(tags))
	seen := make(map[string]bool)
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		if len([]rune(tag)) > 48 || strings.ContainsAny(tag, ",，\r\n\x00") {
			return "", nil, errInvalidTag
		}
		key := strings.ToLower(tag)
		if !seen[key] {
			cleaned = append(cleaned, tag)
			seen[key] = true
		}
	}
	for _, reference := range references {
		if (reference.Kind != "file" && reference.Kind != "folder") || strings.TrimSpace(reference.Path) == "" || strings.ContainsAny(reference.Path, "\r\n\x00") || len(reference.Path) > 32767 || len([]rune(reference.Label)) > 240 || strings.ContainsAny(reference.Label, "\r\n\x00") {
			return "", nil, errInvalidReference
		}
	}
	return environment, cleaned, nil
}

func saveResourceDetails(ctx context.Context, tx *sql.Tx, kind, id, environment string, tags []string, references []ResourceReference) error {
	column, err := resourceOwnerColumn(kind)
	if err != nil {
		return err
	}
	environment, tags, err = normalizeResourceDetails(environment, tags, references)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE "+kind+" SET environment = ? WHERE id = ?", environment, id); err != nil {
		return err
	}
	for _, table := range []string{"resource_tags", "resource_references"} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE "+column+" = ?", id); err != nil {
			return err
		}
	}
	for _, tag := range tags {
		if _, err := tx.ExecContext(ctx, "INSERT INTO resource_tags ("+column+", tag) VALUES (?, ?)", id, tag); err != nil {
			return err
		}
	}
	for index, reference := range references {
		if _, err := tx.ExecContext(ctx, "INSERT INTO resource_references ("+column+", position, label, kind, path, share_with_mcp) VALUES (?, ?, ?, ?, ?, ?)", id, index, reference.Label, reference.Kind, reference.Path, reference.ShareWithMCP); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) resourceDetails(ctx context.Context, kind, id string) ([]string, []ResourceReference, bool, error) {
	column, err := resourceOwnerColumn(kind)
	if err != nil {
		return nil, nil, false, err
	}
	tags := make([]string, 0)
	rows, err := s.DB.QueryContext(ctx, "SELECT tag FROM resource_tags WHERE "+column+" = ? ORDER BY tag COLLATE NOCASE", id)
	if err != nil {
		return nil, nil, false, err
	}
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			rows.Close()
			return nil, nil, false, err
		}
		tags = append(tags, tag)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, nil, false, err
	}
	references := make([]ResourceReference, 0)
	rows, err = s.DB.QueryContext(ctx, "SELECT label, kind, path, share_with_mcp FROM resource_references WHERE "+column+" = ? ORDER BY position", id)
	if err != nil {
		return nil, nil, false, err
	}
	for rows.Next() {
		var reference ResourceReference
		if err := rows.Scan(&reference.Label, &reference.Kind, &reference.Path, &reference.ShareWithMCP); err != nil {
			rows.Close()
			return nil, nil, false, err
		}
		references = append(references, reference)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, nil, false, err
	}
	var active bool
	err = s.DB.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM record_edit_locks WHERE "+column+" = ?)", id).Scan(&active)
	return tags, references, active, err
}

func sharedReferences(references []ResourceReference) []ResourceReference {
	shared := make([]ResourceReference, 0)
	for _, reference := range references {
		if reference.ShareWithMCP {
			shared = append(shared, reference)
		}
	}
	return shared
}

func referenceSearchText(references []ResourceReference) string {
	var text strings.Builder
	for _, reference := range references {
		fmt.Fprintf(&text, " %s %s", reference.Label, reference.Path)
	}
	return text.String()
}
