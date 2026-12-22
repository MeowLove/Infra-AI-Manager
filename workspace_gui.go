//go:build gui

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type workspaceRecord struct {
	workspaceIdentity
	DataDir string `json:"data_dir"`
}

func workspaceRegistryDir() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(executable), "workspaces"), nil
}

func currentWorkspace(dataDir string) (workspaceRecord, error) {
	absolute, err := filepath.Abs(dataDir)
	if err != nil {
		return workspaceRecord{}, err
	}
	absolute, err = filepath.EvalSymlinks(absolute)
	if err != nil {
		return workspaceRecord{}, err
	}
	identity, err := readWorkspaceIdentity(absolute)
	return workspaceRecord{workspaceIdentity: identity, DataDir: absolute}, err
}

func listWorkspaces(registryDir, dataDir string) ([]workspaceRecord, error) {
	current, err := currentWorkspace(dataDir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(registryDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	workspaces := []workspaceRecord{current}
	seen := map[string]bool{strings.ToLower(current.DataDir): true}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(registryDir, entry.Name()))
		if err != nil {
			return nil, err
		}
		var reference struct {
			DataDir string `json:"data_dir"`
		}
		if err := json.Unmarshal(data, &reference); err != nil || !filepath.IsAbs(reference.DataDir) {
			return nil, fmt.Errorf("invalid workspace reference %s", entry.Name())
		}
		workspace, err := currentWorkspace(reference.DataDir)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		key := strings.ToLower(workspace.DataDir)
		if !seen[key] {
			workspaces = append(workspaces, workspace)
			seen[key] = true
		}
	}
	sort.Slice(workspaces, func(i, j int) bool { return workspaces[i].Name < workspaces[j].Name })
	return workspaces, nil
}

func registerWorkspace(registryDir, dataDir, name string) (workspaceRecord, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 80 || strings.ContainsAny(name, "\r\n\x00") {
		return workspaceRecord{}, errors.New("工作区名称须为 1–80 个字符")
	}
	store, err := OpenReadOnlyStore(dataDir)
	if err != nil {
		return workspaceRecord{}, err
	}
	defer store.DB.Close()
	workspace, err := currentWorkspace(store.DataDir)
	if err != nil {
		return workspaceRecord{}, err
	}
	workspace.Name = name
	if err := os.MkdirAll(registryDir, 0700); err != nil {
		return workspaceRecord{}, err
	}
	if err := writeWorkspaceJSON(filepath.Join(workspace.DataDir, "workspace.json"), struct {
		Name string `json:"name"`
	}{name}); err != nil {
		return workspaceRecord{}, err
	}
	// One reference per directory avoids lost registrations from concurrent GUI processes.
	if err := writeWorkspaceJSON(filepath.Join(registryDir, workspace.ID+".json"), struct {
		DataDir string `json:"data_dir"`
	}{workspace.DataDir}); err != nil {
		return workspaceRecord{}, err
	}
	return workspace, nil
}

func workspaceCodexConfig(workspace workspaceRecord, executable string) string {
	// JSON strings use escaping compatible with TOML basic strings for Windows paths.
	command, _ := json.Marshal(filepath.Join(filepath.Dir(executable), "infra-ai-manager-mcp.exe"))
	directory, _ := json.Marshal(workspace.DataDir)
	return fmt.Sprintf("[mcp_servers.%s]\ncommand = %s\nargs = [\"-data-dir\", %s]\n", workspace.MCPName, command, directory)
}

func (a *appServer) handleWorkspaces(w http.ResponseWriter, r *http.Request) {
	registry, err := workspaceRegistryDir()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if r.Method == http.MethodPost {
		var input struct {
			Name    string `json:"name"`
			DataDir string `json:"data_dir"`
		}
		if err := decodeJSON(r, &input); err != nil || !filepath.IsAbs(input.DataDir) {
			writeError(w, http.StatusBadRequest, "请输入现有台账的绝对数据目录")
			return
		}
		workspace, err := registerWorkspace(registry, input.DataDir, input.Name)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, workspace)
		return
	}
	workspaces, err := listWorkspaces(registry, a.store.DataDir)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	current, err := currentWorkspace(a.store.DataDir)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	executable, err := os.Executable()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"current": current, "workspaces": workspaces, "codex_config": workspaceCodexConfig(current, executable)})
}

func (a *appServer) handleOpenWorkspace(w http.ResponseWriter, r *http.Request) {
	registry, err := workspaceRegistryDir()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	workspaces, err := listWorkspaces(registry, a.store.DataDir)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	for _, workspace := range workspaces {
		if workspace.ID != r.PathValue("id") {
			continue
		}
		store, err := OpenReadOnlyStore(workspace.DataDir)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		store.DB.Close()
		executable, err := os.Executable()
		if err != nil {
			writeStoreError(w, err)
			return
		}
		command := exec.Command(executable, "-data-dir", workspace.DataDir)
		if err := command.Start(); err != nil {
			writeStoreError(w, err)
			return
		}
		go command.Wait()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeError(w, http.StatusNotFound, "工作区不存在")
}
