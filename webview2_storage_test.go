//go:build gui

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestWebView2ProfileIsReused(t *testing.T) {
	dataDir := t.TempDir()
	profile, err := prepareWebView2Profile(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if profile != filepath.Join(dataDir, "webview2", "profile") {
		t.Fatal("unexpected profile location")
	}
	marker := filepath.Join(profile, "test-marker")
	if err := os.WriteFile(marker, []byte("preserved"), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if reused, err := prepareWebView2Profile(dataDir); err != nil || reused != profile {
			t.Fatal("profile was not reused")
		}
	}
	entries, err := os.ReadDir(filepath.Dir(profile))
	if err != nil || len(entries) != 1 {
		t.Fatal("repeated startup created additional profile directories")
	}
	if content, err := os.ReadFile(marker); err != nil || string(content) != "preserved" {
		t.Fatal("profile contents were not preserved")
	}
}

func TestWebView2StorageIncludesLegacyFiles(t *testing.T) {
	dataDir := t.TempDir()
	storage, err := inspectWebView2Storage(context.Background(), dataDir)
	if err != nil || storage.Bytes != 0 {
		t.Fatal("missing WebView2 directory should have zero usage")
	}
	for _, directory := range []string{"profile", "1234-5678"} {
		path := filepath.Join(dataDir, "webview2", directory)
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "cache"), []byte("12345"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dataDir, "unrelated"), []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	storage, err = inspectWebView2Storage(context.Background(), dataDir)
	if err != nil || storage.Bytes != 10 || storage.ThresholdBytes != 500*1024*1024 {
		t.Fatal("WebView2 storage count or threshold is incorrect")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := inspectWebView2Storage(ctx, dataDir); err != context.Canceled {
		t.Fatal("storage inspection did not honor cancellation")
	}
}

func TestWebView2ReminderThresholdIntervalAndRestart(t *testing.T) {
	store, dataDir := openTestStore(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	for _, size := range []int64{0, webView2ReminderThreshold - 1, webView2ReminderThreshold} {
		if due, err := store.claimWebView2StorageReminder(ctx, size, now); err != nil || due {
			t.Fatal("reminder issued at or below threshold")
		}
	}
	if due, err := store.claimWebView2StorageReminder(ctx, webView2ReminderThreshold+1, now); err != nil || !due {
		t.Fatal("first reminder was not issued above threshold")
	}
	if err := store.DB.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.DB.Close()
	for _, elapsed := range []time.Duration{0, -time.Hour, webView2ReminderInterval - time.Second} {
		if due, err := reopened.claimWebView2StorageReminder(ctx, webView2ReminderThreshold+1, now.Add(elapsed)); err != nil || due {
			t.Fatal("reminder repeated before the interval elapsed")
		}
	}
	if due, err := reopened.claimWebView2StorageReminder(ctx, webView2ReminderThreshold+1, now.Add(webView2ReminderInterval)); err != nil || !due {
		t.Fatal("reminder was not issued after the interval elapsed")
	}
}

func TestWebView2ReminderIsClaimedOnceAcrossStores(t *testing.T) {
	store, dataDir := openTestStore(t)
	other, err := OpenStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	defer other.DB.Close()
	var group sync.WaitGroup
	results := make(chan bool, 8)
	for index := range 8 {
		group.Go(func() {
			current := store
			if index%2 == 1 {
				current = other
			}
			due, err := current.claimWebView2StorageReminder(context.Background(), webView2ReminderThreshold+1, time.Now())
			if err != nil {
				t.Error(err)
			}
			results <- due
		})
	}
	group.Wait()
	close(results)
	count := 0
	for due := range results {
		if due {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("issued %d reminders, want 1", count)
	}
}

func TestSchemaV9MigratesReminderStateWithBackup(t *testing.T) {
	store, dataDir := openTestStore(t)
	saveTestServer(t, store, Server{ID: "srv-profile-migration", Name: "Profile migration test"})
	if _, err := store.DB.Exec(`DROP TABLE webview2_storage_reminder;
		ALTER TABLE servers DROP COLUMN primary_ip_type;
		ALTER TABLE server_access_methods DROP COLUMN address_mode;
		PRAGMA user_version = 9`); err != nil {
		t.Fatal(err)
	}
	if err := store.DB.Close(); err != nil {
		t.Fatal(err)
	}
	migrated, err := OpenStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	defer migrated.DB.Close()
	if _, err := migrated.GetServer(context.Background(), "srv-profile-migration"); err != nil {
		t.Fatal("migration lost the server record")
	}
	if due, err := migrated.claimWebView2StorageReminder(context.Background(), webView2ReminderThreshold+1, time.Now()); err != nil || !due {
		t.Fatal("migration did not initialize reminder state")
	}
	backups, err := filepath.Glob(filepath.Join(dataDir, "backups", "manual-pre-migration-v9-*.sqlite"))
	if err != nil || len(backups) != 1 {
		t.Fatal("migration did not preserve its verified backup")
	}
}

func TestWebView2StorageAPIAndOriginProtection(t *testing.T) {
	store, _ := openTestStore(t)
	handler := newAppHandler(store)
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		path := "/api/webview2/storage"
		if method == http.MethodPost {
			path += "-reminder"
		}
		request := httptest.NewRequest(method, "http://127.0.0.1:8765"+path, nil)
		request.RemoteAddr = "127.0.0.1:12345"
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("storage API returned %d", response.Code)
		}
		if method == http.MethodPost {
			request.Header.Set("Origin", "https://example.test")
			response = httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != http.StatusForbidden {
				t.Fatal("cross-origin reminder mutation succeeded")
			}
		}
	}
}
