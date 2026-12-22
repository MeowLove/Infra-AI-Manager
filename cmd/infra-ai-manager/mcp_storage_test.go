//go:build mcp

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMCPRequiresInitializedInventory(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "not-initialized")
	checks := []struct {
		name string
		run  func() error
	}{
		{name: "stdio server", run: func() error { return runMCP(dataDir) }},
		{name: "one-shot command", run: func() error { return runMCPCommand(dataDir, []string{"list"}) }},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			err := check.run()
			if !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("expected missing inventory error, got %v", err)
			}
			for _, instruction := range []string{"data directory", "Start the GUI once", "-data-dir <directory>"} {
				if !strings.Contains(err.Error(), instruction) {
					t.Errorf("missing %q in error: %v", instruction, err)
				}
			}
			if _, err := os.Stat(dataDir); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("MCP created the missing data directory: %v", err)
			}
		})
	}
}
