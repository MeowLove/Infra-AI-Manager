package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type workspaceConfig struct {
	ID      string `json:"id"`
	DataDir string `json:"data_dir"`
}

type applicationConfig struct {
	Language           string            `json:"language"`
	DefaultWorkspaceID string            `json:"default_workspace_id"`
	Workspaces         []workspaceConfig `json:"workspaces"`
	Views              map[string]string `json:"views"`
}

type workspaceIdentity struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	MCPName     string `json:"mcp_name"`
}

var workspaceIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)

func applicationConfigPath() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(executable), "config.json"), nil
}

func canonicalWorkspaceDir(directory string) (string, error) {
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if errors.Is(err, os.ErrNotExist) {
		return filepath.Clean(absolute), nil
	}
	return resolved, err
}

func readApplicationConfig(path string) (applicationConfig, error) {
	config := applicationConfig{Language: "en", Workspaces: []workspaceConfig{}, Views: map[string]string{
		"servers": "list", "applications": "list", "ai_authorization": "cards",
	}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return config, nil
	}
	if err != nil {
		return config, err
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return config, fmt.Errorf("Invalid config.json: %w", err)
	}
	return config, validateApplicationConfig(config)
}

func validateApplicationConfig(config applicationConfig) error {
	if config.Language != "en" && config.Language != "zh-Hans" && config.Language != "ru" {
		return errors.New("Unsupported language")
	}
	for section, mode := range config.Views {
		if (section != "servers" && section != "applications" && section != "ai_authorization") || (mode != "list" && mode != "cards") {
			return errors.New("Invalid display preference")
		}
	}
	if err := validateWorkspaceID(config.DefaultWorkspaceID, true); err != nil {
		return err
	}
	ids := map[string]bool{config.DefaultWorkspaceID: true}
	directories := make(map[string]bool)
	for _, workspace := range config.Workspaces {
		if err := validateWorkspaceID(workspace.ID, false); err != nil {
			return err
		}
		if ids[workspace.ID] {
			return errors.New("Workspace IDs must be unique")
		}
		ids[workspace.ID] = true
		if !filepath.IsAbs(workspace.DataDir) {
			return errors.New("Enter an absolute workspace data directory")
		}
		directory, err := canonicalWorkspaceDir(workspace.DataDir)
		if err != nil {
			return err
		}
		key := strings.ToLower(directory)
		if directories[key] {
			return errors.New("This data directory is already registered")
		}
		directories[key] = true
	}
	return nil
}

func validateWorkspaceID(id string, isDefault bool) error {
	if !(isDefault && id == "") && !workspaceIDPattern.MatchString(id) {
		return errors.New("Use 1–48 lowercase letters, digits, hyphens or underscores for the workspace ID, starting with a letter or digit")
	}
	return nil
}

// All configuration writers lock, reload and atomically replace the shared file.
func updateApplicationConfig(path string, update func(*applicationConfig) error) (applicationConfig, error) {
	unlock, err := lockApplicationConfig(path + ".lock")
	if err != nil {
		return applicationConfig{}, err
	}
	defer unlock()
	config, err := readApplicationConfig(path)
	if err != nil {
		return config, err
	}
	if err := update(&config); err != nil {
		return config, err
	}
	if err := validateApplicationConfig(config); err != nil {
		return config, err
	}
	return config, writeWorkspaceJSON(path, config)
}

func workspaceIdentityFor(config applicationConfig, defaultDir, dataDir string) (workspaceIdentity, error) {
	directory, err := canonicalWorkspaceDir(dataDir)
	if err != nil {
		return workspaceIdentity{}, err
	}
	defaultDirectory, err := canonicalWorkspaceDir(defaultDir)
	if err != nil {
		return workspaceIdentity{}, err
	}
	id := config.DefaultWorkspaceID
	registered := strings.EqualFold(directory, defaultDirectory)
	for _, workspace := range config.Workspaces {
		registeredDirectory, err := canonicalWorkspaceDir(workspace.DataDir)
		if err != nil {
			return workspaceIdentity{}, err
		}
		if strings.EqualFold(directory, registeredDirectory) {
			id, registered = workspace.ID, true
			break
		}
	}
	name, binding := id, "infra-ai-manager"
	if !registered {
		return workspaceIdentity{Name: "Unregistered workspace"}, nil
	}
	if id == "" {
		name = "Default workspace"
	} else {
		binding += "-" + id
	}
	return workspaceIdentity{ID: id, Name: name, MCPName: binding}, nil
}

func writeWorkspaceJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".config-*.tmp")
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
