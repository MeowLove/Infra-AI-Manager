package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
)

func resourceTestStore(t *testing.T) *Store {
	t.Helper()
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.DB.Close() })
	return store
}

func TestRecordWriterOwnershipAndTakeover(t *testing.T) {
	ctx := context.Background()
	store := resourceTestStore(t)
	server, err := store.SaveServer(ctx, Server{NameEn: "lock.example.test", NameZh: "写锁测试", PrimaryIPType: "ipv4"})
	if err != nil {
		t.Fatal(err)
	}
	other, err := OpenStore(store.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	defer other.DB.Close()

	first, err := store.AcquireWriter(ctx, "servers", server.ID, "first", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.AcquireWriter(ctx, "servers", server.ID, "second", false); !errors.Is(err, errRecordLocked) {
		t.Fatal("second editor acquired an occupied record", err)
	}
	server.Notes = "first line\nsecond line"
	if _, err := other.SaveServer(ctx, server); !errors.Is(err, errRecordLocked) {
		t.Fatal("unowned save passed", err)
	}
	if err := other.DeleteServer(ctx, server.ID); !errors.Is(err, errRecordLocked) {
		t.Fatal("unowned deletion passed", err)
	}
	if _, err := store.SaveServer(withWriterToken(ctx, first), server); err != nil {
		t.Fatal("owner could not save", err)
	}
	if _, err := other.SaveServerAccessMethod(ctx, ServerAccessMethod{ServerID: server.ID, Protocol: "SSH"}); !errors.Is(err, errRecordLocked) {
		t.Fatal("access method bypassed record lock", err)
	}
	second, err := other.AcquireWriter(ctx, "servers", server.ID, "second", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SaveServer(withWriterToken(ctx, first), server); !errors.Is(err, errWriterLost) {
		t.Fatal("stale owner saved after takeover", err)
	}
	if err := store.ReleaseWriter(ctx, "servers", server.ID, first); err != nil {
		t.Fatal(err)
	}
	if err := store.releaseSessionWriters(ctx, "first"); err != nil {
		t.Fatal(err)
	}
	locked, err := store.GetServer(ctx, server.ID)
	if err != nil || !locked.WriterActive {
		t.Fatal("stale release removed the new owner's lock", err)
	}
	if _, err := other.SaveServer(withWriterToken(ctx, second), server); err != nil {
		t.Fatal(err)
	}
	if err := other.releaseSessionWriters(ctx, "second"); err != nil {
		t.Fatal(err)
	}
	if _, err := other.SaveServer(withWriterToken(ctx, second), server); !errors.Is(err, errWriterLost) {
		t.Fatal("released token could save", err)
	}
	if _, err := store.AcquireWriter(ctx, "servers", "missing", "first", true); !errors.Is(err, ErrNotFound) {
		t.Fatal("locked a missing record", err)
	}
}

func TestConcurrentRecordWritersAndCrashPersistence(t *testing.T) {
	ctx := context.Background()
	store := resourceTestStore(t)
	application, err := store.SaveApplication(ctx, Application{Name: "Lock fixture"})
	if err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	results := make(chan error, 6)
	for index := 0; index < cap(results); index++ {
		group.Go(func() {
			_, err := store.AcquireWriter(ctx, "applications", application.ID, "crashed", false)
			results <- err
		})
	}
	group.Wait()
	close(results)
	winners := 0
	for err := range results {
		if err == nil {
			winners++
		} else if !errors.Is(err, errRecordLocked) {
			t.Fatal("unexpected lock contention error", err)
		}
	}
	if winners != 1 {
		t.Fatal("expected exactly one lock owner")
	}
	store.DB.Close()
	reopened, err := OpenStore(store.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.DB.Close()
	if _, err := reopened.AcquireWriter(ctx, "applications", application.ID, "next", false); !errors.Is(err, errRecordLocked) {
		t.Fatal("crashed owner's lock was silently removed", err)
	}
	if _, err := reopened.SaveApplication(ctx, application); !errors.Is(err, errRecordLocked) {
		t.Fatal("application save bypassed the lock", err)
	}
	token, err := reopened.AcquireWriter(ctx, "applications", application.ID, "next", true)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.DeleteApplication(ctx, application.ID); !errors.Is(err, errRecordLocked) {
		t.Fatal("application deletion bypassed the lock", err)
	}
	if err := reopened.DeleteApplication(withWriterToken(ctx, token), application.ID); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := reopened.DB.QueryRow("SELECT COUNT(*) FROM record_edit_locks").Scan(&count); err != nil || count != 0 {
		t.Fatal("deletion did not cascade the lock", err)
	}
}

func TestResourceMetadataPersistenceAndMCPVisibility(t *testing.T) {
	ctx := context.Background()
	store := resourceTestStore(t)
	refs := []ResourceReference{
		{Label: "Internal fixture", Kind: "file", Path: ".\\private-reference.txt"},
		{Label: "Public fixture", Kind: "folder", Path: ".\\shared-reference", ShareWithMCP: true},
	}
	server, err := store.SaveServer(ctx, Server{
		NameEn: "metadata.example.test", NameZh: "元数据测试", PrimaryIPType: "ipv4",
		Environment: " production ", Tags: []string{" Finance ", "finance", "ops"}, References: refs,
		Purpose: "line one\nline two", BackupLocation: ".\\private-backup",
	})
	if err != nil {
		t.Fatal(err)
	}
	if server.Environment != "production" || len(server.Tags) != 2 || len(server.References) != 2 || server.Purpose != "line one\nline two" {
		t.Fatal("server metadata did not round-trip")
	}
	application, err := store.SaveApplication(ctx, Application{Name: "Metadata fixture", ServerID: server.ID, Environment: server.Environment, Tags: server.Tags, References: refs, BackupLocation: ".\\private-app-backup"})
	if err != nil || application.BackupLocation != ".\\private-app-backup" {
		t.Fatal("application metadata did not round-trip", err)
	}
	for _, query := range []string{"production", "Finance", "private-reference"} {
		servers, err := store.ListServers(ctx, query, "")
		if err != nil || len(servers) != 1 {
			t.Fatal("GUI server search missed metadata", err)
		}
		applications, err := store.ListApplications(ctx, query, "")
		if err != nil || len(applications) != 1 {
			t.Fatal("GUI application search missed metadata", err)
		}
	}
	for _, query := range []string{"private-reference", "private-app-backup", "private-backup"} {
		if matchesServerMetadata(serverMetadata(server), query) || matchesApplicationMetadata(applicationMetadata(application), query) {
			t.Fatal("MCP matched GUI-only metadata")
		}
	}
	if !matchesServerMetadata(serverMetadata(server), "shared-reference") || !matchesApplicationMetadata(applicationMetadata(application), "shared-reference") {
		t.Fatal("MCP missed shared references")
	}
	for _, value := range []any{serverMetadata(server), applicationMetadata(application)} {
		data, err := json.Marshal(value)
		if err != nil || strings.Contains(string(data), "private-") {
			t.Fatal("MCP exposed GUI-only paths", err)
		}
	}
	if !matchesResourceFilters(server.Environment, server.Tags, map[string]string{"environment": "PRODUCTION", "tag": "finance"}) || matchesResourceFilters(server.Environment, server.Tags, map[string]string{"tag": "fin"}) {
		t.Fatal("MCP metadata filters are not exact and case-insensitive")
	}
	server.Tags = []string{"new"}
	server.References = nil
	if _, err := store.SaveServer(ctx, server); err != nil {
		t.Fatal(err)
	}
	server.Tags = []string{"bad,tag"}
	server.NameEn = "should-not-save.example.test"
	if _, err := store.SaveServer(ctx, server); !errors.Is(err, errInvalidTag) {
		t.Fatal("invalid tag accepted", err)
	}
	preserved, err := store.GetServer(ctx, server.ID)
	if err != nil || preserved.NameEn != "metadata.example.test" || len(preserved.References) != 0 || len(preserved.Tags) != 1 || preserved.Tags[0] != "new" {
		t.Fatal("invalid write was not atomic", err)
	}
	if err := store.DeleteApplication(ctx, application.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteServer(ctx, server.ID); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"resource_tags", "resource_references"} {
		var count int
		if err := store.DB.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil || count != 0 {
			t.Fatal("metadata survived deletion", err)
		}
	}
}
