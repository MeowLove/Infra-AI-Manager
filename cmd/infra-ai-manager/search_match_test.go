package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSearchMatchingContract(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "tests", "search-cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name   string
		Query  string
		Values []string
		Match  bool
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, check := range cases {
		t.Run(check.Name, func(t *testing.T) {
			if actual := searchValuesMatch(check.Query, check.Values...); actual != check.Match {
				t.Fatalf("searchValuesMatch(%q, %q) = %v, want %v", check.Query, check.Values, actual, check.Match)
			}
		})
	}
}

func TestResourceSearchTermsAndPrivacy(t *testing.T) {
	ctx := context.Background()
	store := resourceTestStore(t)
	server, err := store.SaveServer(ctx, Server{
		NameEn: "search.example.test", NameZh: "搜索测试", PrimaryIPType: "ipv4",
		Environment: "Production", Tags: []string{"Finance"}, Owner: "confidential-owner",
		PrivateNotes: "confidential-server-note",
	})
	if err != nil {
		t.Fatal(err)
	}
	application, err := store.SaveApplication(ctx, Application{
		Name: "Search fixture", ServerID: server.ID, Environment: "Production", Tags: []string{"Finance"},
		PrivateNotes: "confidential-app-note", AdminSecret: "confidential-app-secret",
		References: []ResourceReference{{Kind: "file", Label: "Local", Path: "./confidential-reference.txt"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"FIN prod", "prodution FIN", "finance PRODUCTION"} {
		servers, err := store.ListServers(ctx, query, "")
		if err != nil || len(servers) != 1 {
			t.Fatalf("server query %q returned %d records, error %v", query, len(servers), err)
		}
		applications, err := store.ListApplications(ctx, query, server.ID)
		if err != nil || len(applications) != 1 {
			t.Fatalf("application query %q returned %d records, error %v", query, len(applications), err)
		}
		if !matchesServerMetadata(serverMetadata(server), query) || !matchesApplicationMetadata(applicationMetadata(application), query) {
			t.Fatalf("MCP missed %q", query)
		}
	}
	for _, query := range []string{"confidential", "confidentail", "%"} {
		if matchesServerMetadata(serverMetadata(server), query) || matchesApplicationMetadata(applicationMetadata(application), query) {
			t.Fatalf("MCP matched excluded metadata or wildcard %q", query)
		}
	}
	for _, query := range []string{"confidential-server-note", "confidential-app-secret", "%"} {
		servers, serverErr := store.ListServers(ctx, query, "")
		applications, applicationErr := store.ListApplications(ctx, query, "")
		if serverErr != nil || applicationErr != nil || len(servers)+len(applications) != 0 {
			t.Fatalf("GUI matched secret or wildcard %q", query)
		}
	}
}
