package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const (
	webView2ReminderThreshold int64 = 500 * 1024 * 1024
	webView2ReminderInterval        = 30 * 24 * time.Hour
	webView2ReminderSchema          = `CREATE TABLE IF NOT EXISTS webview2_storage_reminder (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		last_shown_unix INTEGER NOT NULL
	)`
)

type webView2Storage struct {
	Directory      string `json:"directory"`
	Bytes          int64  `json:"bytes"`
	ThresholdBytes int64  `json:"threshold_bytes"`
	ReminderDue    bool   `json:"reminder_due"`
}

func prepareWebView2Profile(dataDir string) (string, error) {
	profileDir := filepath.Join(dataDir, "webview2", "profile")
	if err := os.MkdirAll(profileDir, 0o700); err != nil {
		return "", fmt.Errorf("create WebView2 profile directory: %w", err)
	}
	return profileDir, nil
}

func inspectWebView2Storage(ctx context.Context, dataDir string) (webView2Storage, error) {
	storage := webView2Storage{
		Directory: filepath.Join(dataDir, "webview2"), ThresholdBytes: webView2ReminderThreshold,
	}
	err := filepath.WalkDir(storage.Directory, func(path string, entry fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		info, err := entry.Info()
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		storage.Bytes += info.Size()
		return nil
	})
	return storage, err
}

func (s *Store) claimWebView2StorageReminder(ctx context.Context, bytes int64, now time.Time) (bool, error) {
	if bytes <= webView2ReminderThreshold {
		return false, nil
	}
	result, err := s.DB.ExecContext(ctx, `INSERT INTO webview2_storage_reminder (id, last_shown_unix)
		VALUES (1, ?) ON CONFLICT(id) DO UPDATE SET last_shown_unix = excluded.last_shown_unix
		WHERE last_shown_unix <= ?`, now.Unix(), now.Add(-webView2ReminderInterval).Unix())
	if err != nil {
		return false, fmt.Errorf("save WebView2 storage reminder: %w", err)
	}
	count, err := result.RowsAffected()
	return count == 1, err
}
