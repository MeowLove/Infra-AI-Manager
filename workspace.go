package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Workspace metadata lives outside SQLite so existing inventories need no migration.
type workspaceIdentity struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	MCPName string `json:"mcp_name"`
}

func readWorkspaceIdentity(dataDir string) (workspaceIdentity, error) {
	absolute, err := filepath.Abs(dataDir)
	if err != nil {
		return workspaceIdentity{}, err
	}
	// Resolve aliases when available so the same existing directory has one identity.
	if resolved, err := filepath.EvalSymlinks(absolute); err == nil {
		absolute = resolved
	}
	hash := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(absolute))))
	id := hex.EncodeToString(hash[:])
	name := filepath.Base(absolute)
	if strings.EqualFold(name, "data") {
		name = filepath.Base(filepath.Dir(absolute))
	}
	identity := workspaceIdentity{ID: id, Name: name, MCPName: "infra_" + id[:12]}
	data, err := os.ReadFile(filepath.Join(absolute, "workspace.json"))
	if errors.Is(err, os.ErrNotExist) {
		return identity, nil
	}
	if err != nil {
		return workspaceIdentity{}, fmt.Errorf("read workspace metadata: %w", err)
	}
	var metadata struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &metadata); err != nil {
		return workspaceIdentity{}, fmt.Errorf("invalid workspace.json: %w", err)
	}
	if strings.TrimSpace(metadata.Name) == "" || len([]rune(metadata.Name)) > 80 || strings.ContainsAny(metadata.Name, "\r\n\x00") {
		return workspaceIdentity{}, errors.New("invalid workspace.json identity")
	}
	identity.Name = metadata.Name
	return identity, nil
}

func writeWorkspaceJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".workspace-*.tmp")
	if err != nil {
		return err
	}
	temporary := file.Name()
	defer os.Remove(temporary)
	if _, err = file.Write(append(data, '\n')); err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temporary, path)
}
