//go:build gui

package main

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
)

func (a *appServer) handleRecordWriter(w http.ResponseWriter, r *http.Request) {
	kind, id := r.PathValue("kind"), r.PathValue("id")
	if _, err := resourceOwnerColumn(kind); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var input struct {
		Force bool   `json:"force"`
		Token string `json:"token"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid edit lock request")
		return
	}
	if r.Method == http.MethodDelete {
		if err := a.store.ReleaseWriter(r.Context(), kind, id, input.Token); err != nil {
			writeStoreError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	token, err := a.store.AcquireWriter(r.Context(), kind, id, a.writerSession, input.Force)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "writer_active": true})
}

func executableDirectory() (string, error) {
	path, err := os.Executable()
	return filepath.Dir(path), err
}

func portableLocalPath(base, selected string) (string, error) {
	if !filepath.IsAbs(selected) {
		return "", errors.New("The selected local path must be absolute")
	}
	selected = filepath.Clean(selected)
	if relative, err := filepath.Rel(base, selected); err == nil {
		if relative == "." {
			return ".", nil
		}
		return "." + string(filepath.Separator) + relative, nil
	}
	return selected, nil
}

func (a *appServer) handleSelectLocalPath(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Kind string `json:"kind"`
	}
	if err := decodeJSON(r, &input); err != nil || (input.Kind != "file" && input.Kind != "folder") {
		writeError(w, http.StatusBadRequest, "Select a file or folder")
		return
	}
	if a.selectLocalPath == nil {
		writeError(w, http.StatusServiceUnavailable, "Local path selection is available in the desktop app")
		return
	}
	selected, err := a.selectLocalPath(input.Kind)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if selected == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	base, err := executableDirectory()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	path, err := portableLocalPath(base, selected)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": path, "base_directory": base})
}
