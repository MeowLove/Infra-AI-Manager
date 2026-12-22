package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

const (
	mcpAuthorizationDefaultMinutes = 15
	mcpAuthorizationMinMinutes     = 10
	mcpAuthorizationMaxMinutes     = 720
)

const deleteExpiredMCPAuthorizations = `DELETE FROM mcp_authorizations WHERE expires_at <= ?`

const mcpAuthorizationSchema = `CREATE TABLE IF NOT EXISTS mcp_authorizations (
	id TEXT PRIMARY KEY,
	label TEXT NOT NULL,
	code_hash TEXT NOT NULL UNIQUE,
	expires_at INTEGER NOT NULL
)`

const mcpServerScopeSchema = `CREATE TABLE IF NOT EXISTS mcp_authorized_servers (
	authorization_id TEXT NOT NULL REFERENCES mcp_authorizations(id) ON DELETE CASCADE,
	server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
	PRIMARY KEY (authorization_id, server_id)
)`

const mcpApplicationScopeSchema = `CREATE TABLE IF NOT EXISTS mcp_authorized_applications (
	authorization_id TEXT NOT NULL REFERENCES mcp_authorizations(id) ON DELETE CASCADE,
	application_id TEXT NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
	PRIMARY KEY (authorization_id, application_id)
)`

type mcpAuthorization struct {
	ID        string                  `json:"id"`
	Label     string                  `json:"label"`
	Code      string                  `json:"code,omitempty"`
	ExpiresAt time.Time               `json:"expires_at"`
	Scopes    []mcpAuthorizationScope `json:"scopes"`
}

type mcpAuthorizationScope struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Name string `json:"name"`
}

type mcpAuthorizationSelection struct {
	Label           string   `json:"label"`
	ServerIDs       []string `json:"server_ids"`
	ApplicationIDs  []string `json:"application_ids"`
	DurationMinutes *int     `json:"duration_minutes,omitempty"`
}

var errEmptyMCPAuthorizationScope = errors.New("select at least one server or application")
var errInvalidMCPAuthorizationDuration = errors.New("authorization duration must be an integer from 10 to 720 minutes")

var (
	errMCPAuthorizationRequired        = errors.New("AUTHORIZATION_REQUIRED: This MCP process has not been unlocked. Call unlock_credentials with the existing active code already provided by the user, then retry this credential request once. Each new or restarted MCP process needs its own unlock. Ask the user for an active code only if none is available in this task")
	errMCPAuthorizationExpired         = errors.New("AUTHORIZATION_EXPIRED: The credential authorization has reached its expiry time. Use another active user-provided code for this resource, or ask the user for a new desktop authorization")
	errMCPAuthorizationRevoked         = errors.New("AUTHORIZATION_REVOKED: The credential authorization was revoked or removed. Use another active user-provided code for this resource, or ask the user for a replacement desktop authorization")
	errMCPAuthorizationCodeUnavailable = errors.New("AUTHORIZATION_CODE_UNAVAILABLE: The supplied code could not be verified. It may be incorrect, expired, or revoked. Check that the code matches the one provided by the user. Use another active user-provided code for this resource, or ask the user for an active desktop authorization")
)

func mcpCodeHash(code string) string {
	hash := sha256.Sum256([]byte(code))
	return hex.EncodeToString(hash[:])
}

func (s *Store) createMCPAuthorization(ctx context.Context, codeHash string, now time.Time, selection mcpAuthorizationSelection) (mcpAuthorization, error) {
	if len(selection.ServerIDs)+len(selection.ApplicationIDs) == 0 {
		return mcpAuthorization{}, errEmptyMCPAuthorizationScope
	}
	minutes := mcpAuthorizationDefaultMinutes
	if selection.DurationMinutes != nil {
		minutes = *selection.DurationMinutes
	}
	if minutes < mcpAuthorizationMinMinutes || minutes > mcpAuthorizationMaxMinutes {
		return mcpAuthorization{}, errInvalidMCPAuthorizationDuration
	}
	id, err := newID("auth")
	if err != nil {
		return mcpAuthorization{}, err
	}
	expires := time.Unix(now.Add(time.Duration(minutes)*time.Minute).Unix(), 0).UTC()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return mcpAuthorization{}, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, deleteExpiredMCPAuthorizations, now.Unix()); err != nil {
		return mcpAuthorization{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO mcp_authorizations (id, label, code_hash, expires_at) VALUES (?, ?, ?, ?)`,
		id, selection.Label, codeHash, expires.Unix()); err != nil {
		return mcpAuthorization{}, err
	}
	for _, scope := range []struct {
		ids   []string
		query string
	}{
		{selection.ServerIDs, `INSERT OR IGNORE INTO mcp_authorized_servers SELECT ?, id FROM servers WHERE id = ?`},
		{selection.ApplicationIDs, `INSERT OR IGNORE INTO mcp_authorized_applications SELECT ?, id FROM applications WHERE id = ?`},
	} {
		seen := make(map[string]bool, len(scope.ids))
		for _, resourceID := range scope.ids {
			if seen[resourceID] {
				continue
			}
			seen[resourceID] = true
			result, err := tx.ExecContext(ctx, scope.query, id, resourceID)
			if err != nil {
				return mcpAuthorization{}, err
			}
			if count, err := result.RowsAffected(); err != nil {
				return mcpAuthorization{}, err
			} else if count != 1 {
				return mcpAuthorization{}, ErrNotFound
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return mcpAuthorization{}, err
	}
	return mcpAuthorization{ID: id, Label: selection.Label, ExpiresAt: expires}, nil
}

func (s *Store) cleanupExpiredMCPAuthorizations(ctx context.Context, now time.Time) error {
	_, err := s.DB.ExecContext(ctx, deleteExpiredMCPAuthorizations, now.Unix())
	return err
}

func (s *Store) listMCPAuthorizations(ctx context.Context, now time.Time) ([]mcpAuthorization, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT a.id, a.label, a.expires_at,
		COALESCE(scope.kind, ''), COALESCE(scope.id, ''), COALESCE(scope.name, '')
		FROM mcp_authorizations a LEFT JOIN (
		SELECT g.authorization_id, 'server' AS kind, s.id, s.name_en AS name
			FROM mcp_authorized_servers g JOIN servers s ON s.id = g.server_id
			UNION ALL
			SELECT g.authorization_id, 'application', p.id, p.name
			FROM mcp_authorized_applications g JOIN applications p ON p.id = g.application_id
		) scope ON scope.authorization_id = a.id
		WHERE a.expires_at > ?
		ORDER BY a.expires_at DESC, a.id, scope.kind DESC, scope.name COLLATE NOCASE, scope.id`, now.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	authorizations := make([]mcpAuthorization, 0)
	for rows.Next() {
		var authorization mcpAuthorization
		var scope mcpAuthorizationScope
		var expires int64
		if err := rows.Scan(&authorization.ID, &authorization.Label, &expires, &scope.Kind, &scope.ID, &scope.Name); err != nil {
			return nil, err
		}
		if n := len(authorizations); n == 0 || authorizations[n-1].ID != authorization.ID {
			authorization.ExpiresAt = time.Unix(expires, 0).UTC()
			authorization.Scopes = make([]mcpAuthorizationScope, 0)
			authorizations = append(authorizations, authorization)
		}
		if scope.Kind != "" {
			last := &authorizations[len(authorizations)-1]
			last.Scopes = append(last.Scopes, scope)
		}
	}
	return authorizations, rows.Err()
}

func (s *Store) revokeMCPAuthorization(ctx context.Context, id string) error {
	result, err := s.DB.ExecContext(ctx, `DELETE FROM mcp_authorizations WHERE id = ?`, id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) verifyMCPAuthorization(ctx context.Context, codeHash string, now time.Time) (string, time.Time, error) {
	var id string
	var expires int64
	err := s.DB.QueryRowContext(ctx, `SELECT id, expires_at FROM mcp_authorizations
		WHERE code_hash = ?`, codeHash).Scan(&id, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return "", time.Time{}, nil
	}
	if err != nil {
		return "", time.Time{}, fmt.Errorf("read credential authorization; open the updated desktop app to initialize or upgrade the database: %w", err)
	}
	expiresAt := time.Unix(expires, 0).UTC()
	if !now.Before(expiresAt) {
		return "", expiresAt, nil
	}
	return id, expiresAt, nil
}

func (s *Store) checkMCPAuthorizationScope(ctx context.Context, authorizationID string, now time.Time, kind, resourceID string) error {
	var allowed bool
	var expires int64
	err := s.DB.QueryRowContext(ctx, `SELECT a.expires_at,
		CASE ? WHEN 'server' THEN EXISTS (
			SELECT 1 FROM mcp_authorized_servers WHERE authorization_id = a.id AND server_id = ?
		) WHEN 'application' THEN EXISTS (
			SELECT 1 FROM mcp_authorized_applications WHERE authorization_id = a.id AND application_id = ?
		) ELSE 0 END
		FROM mcp_authorizations a WHERE a.id = ?`,
		kind, resourceID, resourceID, authorizationID).Scan(&expires, &allowed)
	if errors.Is(err, sql.ErrNoRows) {
		return errMCPAuthorizationRevoked
	}
	if err != nil {
		return fmt.Errorf("check credential authorization: %w", err)
	}
	if now.Unix() >= expires {
		return errMCPAuthorizationExpired
	}
	if !allowed {
		return fmt.Errorf("AUTHORIZATION_SCOPE_MISMATCH: This %s is outside the credential authorization scope. Call unlock_credentials with another active user-provided code that includes this resource, then retry once. Ask the user to authorize this resource if no suitable code is available", kind)
	}
	return nil
}
