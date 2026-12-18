package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestPrimaryIPSelection(t *testing.T) {
	for _, test := range []struct {
		name, kind, ipv4, ipv6, private, want string
	}{
		{"IPv6 preference", "ipv6", "192.0.2.10", "2001:db8::10", "", "2001:db8::10"},
		{"IPv4 preference", "ipv4", "192.0.2.10", "2001:db8::10", "", "192.0.2.10"},
		{"private preference", "private", "192.0.2.10", "", "10.0.0.10", "10.0.0.10"},
		{"private IPv6", "private", "", "", "fd00::10", "fd00::10"},
		{"missing selected IP", "ipv6", "192.0.2.10", "", "", ""},
		{"invalid selected IP", "ipv4", "WARP mapping", "2001:db8::10", "", ""},
		{"wrong address family", "ipv4", "2001:db8::10", "", "", ""},
		{"legacy automatic", "", "WARP mapping", "2001:db8::10", "", "2001:db8::10"},
		{"trim address", "ipv6", "", " 2001:db8::10 ", "", "2001:db8::10"},
		{"IPv6 zone", "ipv6", "", "fe80::1%eth0", "", "fe80::1%eth0"},
		{"empty IPv6 zone", "ipv6", "", "fe80::1%", "", ""},
		{"IPv6 URL fragment", "ipv6", "", "::1]/path#[", "", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := Server{PrimaryIPType: test.kind, PublicIPv4: test.ipv4, PublicIPv6: test.ipv6, PrivateIP: test.private}
			if got := server.PrimaryIP(); got != test.want {
				t.Fatalf("PrimaryIP() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestPrimaryIPPersistenceAndMCPResolution(t *testing.T) {
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.DB.Close()
	ctx := context.Background()
	server, err := store.SaveServer(ctx, Server{
		ID: "srv-address-test", Name: "Address test", PrimaryIPType: "IPv6", PublicIPv4: "WARP mapping",
		PublicIPv6: "2001:db8::10", OperatingSystem: "Windows Server",
		AccessMethods: []ServerAccessMethod{
			{ID: "primary-test", Protocol: "SSH", AddressMode: "primary", Port: "1022", Username: "test-user", Password: "test-secret", Enabled: true, Primary: true},
			{ID: "custom-test", Protocol: "RDP", AddressMode: "custom", Host: "gateway.example.test", Port: "3389", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if server.PrimaryIPType != "ipv6" {
		t.Fatal("primary IP type was not normalized")
	}
	assertTargets := func(server Server, primaryHost string) {
		t.Helper()
		metadata := serverMetadata(server)
		access := serverAccessMetadata(server, "")
		for index, method := range server.AccessMethods {
			want := "gateway.example.test"
			if method.AddressMode == "primary" {
				want = primaryHost
			}
			if metadata.AccessMethods[index].Host != want || access.AccessMethods[index].Host != want {
				t.Fatal("metadata and authorized access did not resolve the same address")
			}
		}
		if metadata.AccessMethods[0].Protocol != "SSH" {
			t.Fatal("operating system changed the existing protocol")
		}
	}
	assertTargets(server, "2001:db8::10")
	server.PublicIPv6 = "2001:db8::20"
	server, err = store.SaveServer(ctx, server)
	if err != nil {
		t.Fatal(err)
	}
	assertTargets(server, "2001:db8::20")
	result, err := (&mcpServer{store: store}).callTool(ctx, json.RawMessage(`{"name":"list_servers","arguments":{}}`))
	if err != nil {
		t.Fatal(err)
	}
	var listed []serverListResult
	if err := json.Unmarshal([]byte(result.Content[0]["text"]), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].PrimaryIPType != "ipv6" || listed[0].AccessMethods[0].Host != "2001:db8::20" {
		t.Fatal("list_servers omitted primary IP information")
	}
	server.AccessMethods[0].AddressMode = "invalid"
	server.Name = "Rejected edit"
	if _, err := store.SaveServer(ctx, server); err == nil {
		t.Fatal("invalid address mode accepted")
	}
	preserved, err := store.GetServer(ctx, server.ID)
	if err != nil || preserved.Name != "Address test" || len(preserved.AccessMethods) != 2 {
		t.Fatal("failed save did not preserve the previous record and connections")
	}
	if _, err := store.SaveServerAccessMethod(ctx, ServerAccessMethod{ServerID: server.ID, Protocol: "WinRM", AddressMode: "invalid"}); err == nil {
		t.Fatal("individual access method accepted invalid address mode")
	}
	server.PrimaryIPType = "invalid"
	if _, err := store.SaveServer(ctx, server); err == nil {
		t.Fatal("invalid primary IP type accepted")
	}
}

func TestSchemaV11PreservesCustomTargetsAndBackup(t *testing.T) {
	dataDir := t.TempDir()
	store, err := OpenStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_, err = store.SaveServer(ctx, Server{ID: "srv-legacy-target", Name: "Legacy target", PublicIPv4: "192.0.2.10",
		AccessMethods: []ServerAccessMethod{{ID: "legacy-target", Protocol: "SSH", Host: "gateway.example.test", Enabled: true, Primary: true}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB.Exec(`ALTER TABLE servers DROP COLUMN primary_ip_type;
		ALTER TABLE server_access_methods DROP COLUMN address_mode;
		PRAGMA user_version = 11`); err != nil {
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
	server, err := migrated.GetServer(ctx, "srv-legacy-target")
	if err != nil || server.PrimaryIPType != "" || len(server.AccessMethods) != 1 {
		t.Fatal("migration lost legacy data")
	}
	method := server.AccessMethods[0]
	if method.AddressMode != "custom" || effectiveAccessHost(server, method) != "gateway.example.test" {
		t.Fatal("migration changed an existing target")
	}
	backups, err := filepath.Glob(filepath.Join(dataDir, "backups", "manual-pre-migration-v11-*.sqlite"))
	if err != nil || len(backups) != 1 {
		t.Fatal("migration backup missing")
	}
	backup, err := sql.Open("sqlite", sqliteReadOnlyDSN(backups[0]))
	if err != nil {
		t.Fatal(err)
	}
	defer backup.Close()
	if err := integrityCheck(ctx, backup); err != nil {
		t.Fatal(err)
	}
	var version int
	if err := backup.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil || version != 11 {
		t.Fatal("backup did not preserve the pre-migration schema")
	}
}
