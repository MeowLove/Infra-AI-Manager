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
	ID          string `json:"id"`
	Description string `json:"description"`
	DataDir     string `json:"data_dir"`
}

type applicationConfig struct {
	Language                    string            `json:"language"`
	DefaultWorkspaceID          string            `json:"default_workspace_id"`
	DefaultWorkspaceDescription string            `json:"default_workspace_description"`
	Workspaces                  []workspaceConfig `json:"workspaces"`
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
	config := applicationConfig{Language: "en", Workspaces: []workspaceConfig{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return config, nil
	}
	if err != nil {
		return config, err
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return config, fmt.Errorf("invalid config.json: %w", err)
	}
	return config, validateApplicationConfig(config)
}

func validateApplicationConfig(config applicationConfig) error {
	if config.Language != "en" && config.Language != "zh-Hans" && config.Language != "ru" {
		return errors.New("Unsupported language")
	}
	if err := validateWorkspaceFields(config.DefaultWorkspaceID, config.DefaultWorkspaceDescription, true); err != nil {
		return err
	}
	ids := map[string]bool{config.DefaultWorkspaceID: true}
	directories := make(map[string]bool)
	for _, workspace := range config.Workspaces {
		if err := validateWorkspaceFields(workspace.ID, workspace.Description, false); err != nil {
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

func validateWorkspaceFields(id, description string, isDefault bool) error {
	if !(isDefault && id == "") && !workspaceIDPattern.MatchString(id) {
		return errors.New("Use 1–48 lowercase letters, digits, hyphens or underscores for the workspace ID, starting with a letter or digit")
	}
	if len([]rune(description)) > 240 || strings.ContainsAny(description, "\r\n\x00") {
		return errors.New("Workspace descriptions must be a single line of up to 240 characters")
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

func workspaceIdentityFor(config applicationConfig, dataDir string) (workspaceIdentity, error) {
	directory, err := canonicalWorkspaceDir(dataDir)
	if err != nil {
		return workspaceIdentity{}, err
	}
	id, description := config.DefaultWorkspaceID, config.DefaultWorkspaceDescription
	for _, workspace := range config.Workspaces {
		registered, err := canonicalWorkspaceDir(workspace.DataDir)
		if err != nil {
			return workspaceIdentity{}, err
		}
		if strings.EqualFold(directory, registered) {
			id, description = workspace.ID, workspace.Description
			break
		}
	}
	name, binding := id, "infra-ai-manager"
	if id == "" {
		name = "Default workspace"
	} else {
		binding += "-" + id
	}
	return workspaceIdentity{ID: id, Name: name, Description: description, MCPName: binding}, nil
}

func readWorkspaceIdentity(dataDir string) (workspaceIdentity, error) {
	path, err := applicationConfigPath()
	if err != nil {
		return workspaceIdentity{}, err
	}
	config, err := readApplicationConfig(path)
	if err != nil {
		return workspaceIdentity{}, err
	}
	return workspaceIdentityFor(config, dataDir)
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
