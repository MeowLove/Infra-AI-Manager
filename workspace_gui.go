//go:build gui

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type workspaceRecord struct {
	workspaceIdentity
	Key       string `json:"key"`
	DataDir   string `json:"data_dir"`
	IsDefault bool   `json:"is_default"`
}

func configRevision(config applicationConfig) string {
	data, _ := json.Marshal(config)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func (a *appServer) workspaceRecords(config applicationConfig) ([]workspaceRecord, error) {
	defaultConfig := config
	if !a.dataDirOverride {
		defaultConfig.Workspaces = nil
	}
	identity, err := workspaceIdentityFor(defaultConfig, a.defaultDataDir)
	if err != nil {
		return nil, err
	}
	workspaces := []workspaceRecord{{workspaceIdentity: identity, Key: "default", DataDir: a.defaultDataDir, IsDefault: true}}
	for _, entry := range config.Workspaces {
		directory, err := canonicalWorkspaceDir(entry.DataDir)
		if err != nil {
			return nil, err
		}
		if strings.EqualFold(directory, a.defaultDataDir) {
			if a.dataDirOverride {
				continue
			}
			return nil, errors.New("The default workspace directory cannot be registered again")
		}
		identity, err := workspaceIdentityFor(config, directory)
		if err != nil {
			return nil, err
		}
		workspaces = append(workspaces, workspaceRecord{workspaceIdentity: identity, Key: "extra:" + entry.ID, DataDir: directory})
	}
	return workspaces, nil
}

func (a *appServer) currentWorkspace() (workspaceRecord, error) {
	activeDirectory, err := canonicalWorkspaceDir(a.store.DataDir)
	if err != nil {
		return workspaceRecord{}, err
	}
	config, err := readApplicationConfig(a.configPath)
	if err != nil {
		return workspaceRecord{}, err
	}
	workspaces, err := a.workspaceRecords(config)
	if err != nil {
		return workspaceRecord{}, err
	}
	for _, workspace := range workspaces {
		if strings.EqualFold(workspace.DataDir, activeDirectory) {
			return workspace, nil
		}
	}
	return workspaceRecord{
		workspaceIdentity: workspaceIdentity{Name: "Unregistered workspace", Description: "This registration changed in another window. Switch to a registered workspace."},
		Key:               "unregistered", DataDir: a.store.DataDir,
	}, nil
}

func workspaceCodexConfig(workspace workspaceRecord, executable string) string {
	command, _ := json.Marshal(filepath.Join(filepath.Dir(executable), "infra-ai-manager-mcp.exe"))
	directory, _ := json.Marshal(workspace.DataDir)
	return fmt.Sprintf("# Infra AI Manager Workspace description: %s\n[mcp_servers.%s]\ncommand = %s\nargs = [\"-data-dir\", %s]\n", workspace.Description, workspace.MCPName, command, directory)
}

func (a *appServer) handleSettings(w http.ResponseWriter, r *http.Request) {
	config, err := readApplicationConfig(a.configPath)
	if r.Method == http.MethodPut {
		var input struct {
			Language string `json:"language"`
		}
		if err := decodeJSON(r, &input); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid settings")
			return
		}
		config, err = updateApplicationConfig(a.configPath, func(config *applicationConfig) error {
			config.Language = input.Language
			return nil
		})
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if r.Method == http.MethodPut {
		a.updateWorkspaceTitle()
	}
	writeJSON(w, http.StatusOK, map[string]string{"language": config.Language})
}

func (a *appServer) handleWorkspaces(w http.ResponseWriter, r *http.Request) {
	config, err := readApplicationConfig(a.configPath)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	workspaces, err := a.workspaceRecords(config)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	current, err := a.currentWorkspace()
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	executable, err := os.Executable()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"current": current, "workspaces": workspaces, "codex_config": workspaceCodexConfig(current, executable),
		"config_path": a.configPath, "config_revision": configRevision(config), "data_dir_override": a.dataDirOverride,
	})
}

func prepareWorkspaceStore(directory string) (*Store, error) {
	directory, err := canonicalWorkspaceDir(directory)
	if err != nil {
		return nil, err
	}
	check, err := OpenReadOnlyStore(directory)
	if err != nil {
		return nil, err
	}
	check.DB.Close()
	store, err := OpenStore(directory)
	if err != nil {
		return nil, err
	}
	if err = store.cleanupExpiredMCPAuthorizations(context.Background(), time.Now()); err == nil {
		_, err = store.CreateBackup(context.Background(), "daily")
	}
	if err != nil {
		store.DB.Close()
		return nil, err
	}
	return store, nil
}

// The caller holds runtimeMu exclusively, so in-flight inventory requests finish first.
func (a *appServer) activateWorkspace(store *Store) {
	previous := a.store
	a.store = store
	a.workspaceGeneration++
	a.pendingImports = make(map[string]pendingImport)
	a.authorizationMu.Lock()
	a.authorizationCodes = make(map[string]temporaryAuthorizationCode)
	a.authorizationMu.Unlock()
	previous.DB.Close()
	a.updateWorkspaceTitle()
}

func (a *appServer) updateWorkspaceTitle() {
	if a.workspaceChanged == nil {
		return
	}
	if workspace, err := a.currentWorkspace(); err == nil {
		if workspace.Key == "unregistered" {
			a.workspaceChanged(desktopMessage("Unregistered workspace"))
			return
		}
		a.workspaceChanged(workspaceWindowName(workspace.workspaceIdentity))
	}
}

func (a *appServer) handleSwitchWorkspace(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Key string `json:"key"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid workspace")
		return
	}
	config, err := readApplicationConfig(a.configPath)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	workspaces, err := a.workspaceRecords(config)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	for _, workspace := range workspaces {
		if workspace.Key != input.Key {
			continue
		}
		if !strings.EqualFold(workspace.DataDir, a.store.DataDir) {
			store, err := prepareWorkspaceStore(workspace.DataDir)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			a.activateWorkspace(store)
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeError(w, http.StatusNotFound, "Workspace not found")
}

func (a *appServer) handleSaveWorkspace(w http.ResponseWriter, r *http.Request) {
	var input workspaceConfig
	if r.Method != http.MethodDelete {
		if err := decodeJSON(r, &input); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid workspace")
			return
		}
	}
	key := r.PathValue("key")
	var replacement *Store
	defer func() {
		if replacement != nil {
			replacement.DB.Close()
		}
	}()
	_, err := updateApplicationConfig(a.configPath, func(config *applicationConfig) error {
		if expected := r.Header.Get("If-Match"); expected != "" && expected != configRevision(*config) {
			return errors.New("Configuration changed. Refresh the workspace page and retry")
		}
		if key == "default" {
			if r.Method == http.MethodDelete || input.DataDir != "" {
				return errors.New("The default workspace directory is fixed")
			}
			if a.dataDirOverride {
				for index, workspace := range config.Workspaces {
					directory, err := canonicalWorkspaceDir(workspace.DataDir)
					if err != nil {
						return err
					}
					if strings.EqualFold(directory, a.defaultDataDir) {
						config.Workspaces[index].ID = input.ID
						config.Workspaces[index].Description = input.Description
						return validateApplicationConfig(*config)
					}
				}
			}
			config.DefaultWorkspaceID, config.DefaultWorkspaceDescription = input.ID, input.Description
			return validateApplicationConfig(*config)
		}
		previousDirectory := ""
		if r.Method == http.MethodPost {
			config.Workspaces = append(config.Workspaces, input)
		} else {
			index := -1
			for position, workspace := range config.Workspaces {
				if "extra:"+workspace.ID == key {
					index = position
					break
				}
			}
			if index < 0 {
				return errors.New("Workspace not found")
			}
			previousDirectory = config.Workspaces[index].DataDir
			if r.Method == http.MethodDelete {
				config.Workspaces = append(config.Workspaces[:index], config.Workspaces[index+1:]...)
			} else {
				config.Workspaces[index] = input
			}
		}
		if err := validateApplicationConfig(*config); err != nil {
			return err
		}
		if r.Method != http.MethodDelete {
			directory, err := canonicalWorkspaceDir(input.DataDir)
			if err != nil {
				return err
			}
			if strings.EqualFold(directory, a.defaultDataDir) {
				return errors.New("The default workspace directory cannot be registered again")
			}
		}
		if _, err := a.workspaceRecords(*config); err != nil {
			return err
		}
		target := input.DataDir
		if r.Method == http.MethodDelete {
			target = a.defaultDataDir
		}
		if r.Method != http.MethodDelete {
			check, err := OpenReadOnlyStore(target)
			if err != nil {
				return err
			}
			check.DB.Close()
		}
		previous, err := canonicalWorkspaceDir(previousDirectory)
		if err != nil {
			return err
		}
		if previousDirectory != "" && strings.EqualFold(previous, a.store.DataDir) && !strings.EqualFold(target, a.store.DataDir) {
			replacement, err = prepareWorkspaceStore(target)
			return err
		}
		return nil
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if replacement != nil {
		a.activateWorkspace(replacement)
		replacement = nil
	} else {
		a.updateWorkspaceTitle()
	}
	w.WriteHeader(http.StatusNoContent)
}
