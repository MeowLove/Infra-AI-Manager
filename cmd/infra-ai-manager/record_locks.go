package main

import (
	"context"
	"database/sql"
	"errors"
)

var (
	errRecordLocked = errors.New("This record is open in another editor")
	errWriterLost   = errors.New("The edit lock was released or taken over. Reopen the record before saving")
)

type writerTokenContextKey struct{}

func withWriterToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, writerTokenContextKey{}, token)
}

// Take the SQLite write lock before checking ownership, so takeover and saving serialize.
func beginRecordWrite(ctx context.Context, db *sql.DB, kind, id string) (*sql.Tx, error) {
	column, err := resourceOwnerColumn(kind)
	if err != nil {
		return nil, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE "+kind+" SET id = id WHERE id = ?", id); err != nil {
		tx.Rollback()
		return nil, err
	}
	var owner string
	err = tx.QueryRowContext(ctx, "SELECT token FROM record_edit_locks WHERE "+column+" = ?", id).Scan(&owner)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return nil, err
	}
	token, _ := ctx.Value(writerTokenContextKey{}).(string)
	if token != "" && token != owner {
		tx.Rollback()
		return nil, errWriterLost
	}
	if owner != "" && token == "" {
		tx.Rollback()
		return nil, errRecordLocked
	}
	return tx, nil
}

func (s *Store) AcquireWriter(ctx context.Context, kind, id, session string, force bool) (string, error) {
	column, err := resourceOwnerColumn(kind)
	if err != nil {
		return "", err
	}
	token, err := newID("writer")
	if err != nil {
		return "", err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "UPDATE "+kind+" SET id = id WHERE id = ?", id)
	if err != nil {
		return "", err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return "", err
	}
	if count != 1 {
		return "", ErrNotFound
	}
	if force {
		if _, err := tx.ExecContext(ctx, "DELETE FROM record_edit_locks WHERE "+column+" = ?", id); err != nil {
			return "", err
		}
	}
	result, err = tx.ExecContext(ctx, "INSERT INTO record_edit_locks ("+column+", token, session_id, created_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING", id, token, session, utcNow())
	if err != nil {
		return "", err
	}
	count, err = result.RowsAffected()
	if err != nil {
		return "", err
	}
	if count != 1 {
		return "", errRecordLocked
	}
	return token, tx.Commit()
}

func (s *Store) ReleaseWriter(ctx context.Context, kind, id, token string) error {
	column, err := resourceOwnerColumn(kind)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, "DELETE FROM record_edit_locks WHERE "+column+" = ? AND token = ?", id, token)
	return err
}

func (s *Store) releaseSessionWriters(ctx context.Context, session string) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM record_edit_locks WHERE session_id = ?", session)
	return err
}
