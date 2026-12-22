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
	Key                 string `json:"key"`
	DataDir             string `json:"data_dir"`
	IsDefault           bool   `json:"is_default"`
	NeedsInitialization bool   `json:"needs_initialization,omitempty"`
	Error               string `json:"error,omitempty"`
}

func configRevision(config applicationConfig) string {
	data, _ := json.Marshal(config)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func (a *appServer) workspaceRecords(config applicationConfig) ([]workspaceRecord, error) {
	identity, err := workspaceIdentityFor(config, a.defaultDataDir, a.defaultDataDir)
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
			return nil, errors.New("The default workspace directory cannot be registered again")
		}
		identity, err := workspaceIdentityFor(config, a.defaultDataDir, directory)
		if err != nil {
			return nil, err
		}
		workspaces = append(workspaces, workspaceRecord{workspaceIdentity: identity, Key: "extra:" + entry.ID, DataDir: directory})
	}
	for index := range workspaces {
		workspace := &workspaces[index]
		store, err := openReadOnlyStore(workspace.DataDir, true)
		if err != nil {
			if workspace.IsDefault && errors.Is(err, os.ErrNotExist) {
				workspace.NeedsInitialization = true
				continue
			}
			workspace.Error = err.Error()
			continue
		}
		var version int
		err = store.DB.QueryRow("PRAGMA user_version").Scan(&version)
		if err == nil && version >= 19 {
			workspace.Description, err = store.WorkspaceDescription(context.Background())
		}
		store.DB.Close()
		if err != nil {
			workspace.Error = err.Error()
		}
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
	identity, err := workspaceIdentityFor(config, a.defaultDataDir, activeDirectory)
	if err != nil {
		return workspaceRecord{}, err
	}
	identity.Description, err = a.store.WorkspaceDescription(context.Background())
	if err != nil {
		return workspaceRecord{}, err
	}
	current := workspaceRecord{workspaceIdentity: identity, Key: "unregistered", DataDir: activeDirectory}
	if strings.EqualFold(activeDirectory, a.defaultDataDir) {
		current.Key, current.IsDefault = "default", true
		return current, nil
	}
	for _, entry := range config.Workspaces {
		directory, err := canonicalWorkspaceDir(entry.DataDir)
		if err != nil {
			return workspaceRecord{}, err
		}
		if strings.EqualFold(directory, activeDirectory) {
			current.Key = "extra:" + entry.ID
			break
		}
	}
	return current, nil
}

func workspaceCodexConfig(workspace workspaceRecord, executable string) string {
	if workspace.MCPName == "" {
		return ""
	}
	command, _ := json.Marshal(filepath.Join(filepath.Dir(executable), "infra-ai-manager-mcp.exe"))
	directory, _ := json.Marshal(workspace.DataDir)
	return fmt.Sprintf("# Infra AI Manager Workspace description: %s\n[mcp_servers.%s]\ncommand = %s\nargs = [\"-data-dir\", %s]\n", workspace.Description, workspace.MCPName, command, directory)
}

func (a *appServer) handleSettings(w http.ResponseWriter, r *http.Request) {
	config, err := readApplicationConfig(a.configPath)
	if r.Method == http.MethodPut {
		var input struct {
			Language *string           `json:"language"`
			Views    map[string]string `json:"views"`
		}
		if err := decodeJSON(r, &input); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid settings")
			return
		}
		config, err = updateApplicationConfig(a.configPath, func(config *applicationConfig) error {
			if input.Language != nil {
				config.Language = *input.Language
			}
			if config.Views == nil {
				config.Views = make(map[string]string)
			}
			for section, mode := range input.Views {
				config.Views[section] = mode
			}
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
	writeJSON(w, http.StatusOK, map[string]any{"language": config.Language, "views": config.Views})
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
		"config_path": a.configPath, "config_revision": configRevision(config), "startup_selection": a.dataDirOverride,
	})
}

func prepareWorkspaceStore(directory string) (*Store, error) {
	directory, err := canonicalWorkspaceDir(directory)
	if err != nil {
		return nil, err
	}
	check, err := openReadOnlyStore(directory, true)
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

func (a *appServer) prepareRegisteredWorkspace(directory string) (*Store, error) {
	if strings.EqualFold(directory, a.defaultDataDir) {
		if _, err := os.Stat(filepath.Join(directory, "servers.sqlite")); errors.Is(err, os.ErrNotExist) {
			return createWorkspaceStore(directory)
		}
	}
	return prepareWorkspaceStore(directory)
}

// The caller holds runtimeMu exclusively, so in-flight inventory requests finish first.
func (a *appServer) activateWorkspace(store *Store) {
	previous := a.store
	_ = previous.releaseSessionWriters(context.Background(), a.writerSession)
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
			store, err := a.prepareRegisteredWorkspace(workspace.DataDir)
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

func (a *appServer) handleWorkspaceDescription(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Description string  `json:"description"`
		Expected    *string `json:"expected_description"`
	}
	if err := decodeJSON(r, &input); err != nil || input.Expected == nil {
		writeError(w, http.StatusBadRequest, "Invalid workspace description")
		return
	}
	if err := a.store.SaveWorkspaceDescription(r.Context(), input.Description, *input.Expected); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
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
	var targetStore *Store
	defer func() {
		if replacement != nil {
			replacement.DB.Close()
		}
		if targetStore != nil {
			targetStore.DB.Close()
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
			config.DefaultWorkspaceID = input.ID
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
		target := a.defaultDataDir
		if r.Method != http.MethodDelete {
			directory, err := canonicalWorkspaceDir(input.DataDir)
			if err != nil {
				return err
			}
			target = directory
			if strings.EqualFold(target, a.defaultDataDir) {
				return errors.New("The default workspace directory cannot be registered again")
			}
			// Initialization is explicit. Registration only opens an existing inventory.
			if r.URL.Path == "/api/workspaces/create" {
				targetStore, err = createWorkspaceStore(target)
			} else {
				targetStore, err = prepareWorkspaceStore(target)
			}
			if err != nil {
				return err
			}
		}
		previous, err := canonicalWorkspaceDir(previousDirectory)
		if err != nil {
			return err
		}
		if previousDirectory != "" && strings.EqualFold(previous, a.store.DataDir) && !strings.EqualFold(target, a.store.DataDir) {
			if targetStore != nil {
				replacement, targetStore = targetStore, nil
			} else {
				replacement, err = a.prepareRegisteredWorkspace(target)
				if err != nil {
					return err
				}
			}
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

func createWorkspaceStore(directory string) (*Store, error) {
	entries, err := os.ReadDir(directory)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if len(entries) != 0 {
		return nil, errors.New("Choose an empty or new directory to create a workspace")
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, err
	}
	// Exclusive reservation prevents concurrent creators from opening the same database.
	reservation, err := os.OpenFile(filepath.Join(directory, "servers.sqlite"), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := reservation.Close(); err != nil {
		return nil, err
	}
	return OpenStore(directory)
}
