//go:build gui

package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type appServer struct {
	writerSession       string
	selectLocalPath     func(string) (string, error)
	runtimeMu           sync.RWMutex
	routes              http.Handler
	configPath          string
	defaultDataDir      string
	profileDataDir      string
	dataDirOverride     bool
	workspaceGeneration uint64
	workspaceChanged    func(string)
	store               *Store
	indexHTML           string
	appJS               string
	appCSS              string
	pendingMu           sync.Mutex
	pendingImports      map[string]pendingImport
	authorizationMu     sync.Mutex
	authorizationCodes  map[string]temporaryAuthorizationCode
}

type pendingImport struct {
	bundle    ImportBundle
	expiresAt time.Time
}

type temporaryAuthorizationCode struct {
	code      string
	expiresAt time.Time
}

func newAppHandler(store *Store) http.Handler {
	indexHTML, appJS, appCSS, err := loadWebAssets()
	if err != nil {
		panic(fmt.Errorf("load embedded web assets: %w", err))
	}
	application := &appServer{
		store: store, indexHTML: indexHTML, appJS: appJS, appCSS: appCSS,
		pendingImports: make(map[string]pendingImport), authorizationCodes: make(map[string]temporaryAuthorizationCode),
	}
	application.configPath, _ = applicationConfigPath()
	application.writerSession, err = newID("session")
	if err != nil {
		panic(err)
	}
	application.defaultDataDir, _ = canonicalWorkspaceDir(store.DataDir)
	application.profileDataDir = store.DataDir
	application.workspaceGeneration = 1
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", application.handleIndex)
	mux.HandleFunc("GET /assets/{name}", application.handleAsset)
	mux.HandleFunc("GET /api/health", application.handleHealth)
	mux.HandleFunc("GET /api/summary", application.handleSummary)
	mux.HandleFunc("POST /api/writers/{kind}/{id}", application.handleRecordWriter)
	mux.HandleFunc("DELETE /api/writers/{kind}/{id}", application.handleRecordWriter)
	mux.HandleFunc("POST /api/local-paths/select", application.handleSelectLocalPath)
	mux.HandleFunc("GET /api/workspaces", application.handleWorkspaces)
	mux.HandleFunc("POST /api/workspaces", application.handleSaveWorkspace)
	mux.HandleFunc("POST /api/workspaces/create", application.handleSaveWorkspace)
	mux.HandleFunc("PUT /api/workspace/description", application.handleWorkspaceDescription)
	mux.HandleFunc("PUT /api/workspaces/{key}", application.handleSaveWorkspace)
	mux.HandleFunc("DELETE /api/workspaces/{key}", application.handleSaveWorkspace)
	mux.HandleFunc("POST /api/workspaces/switch", application.handleSwitchWorkspace)
	mux.HandleFunc("GET /api/settings", application.handleSettings)
	mux.HandleFunc("PUT /api/settings", application.handleSettings)
	mux.HandleFunc("GET /api/webview2/storage", application.handleWebView2Storage)
	mux.HandleFunc("POST /api/webview2/storage-reminder", application.handleWebView2Storage)
	mux.HandleFunc("GET /api/servers", application.handleListServers)
	mux.HandleFunc("POST /api/servers", application.handleCreateServer)
	mux.HandleFunc("GET /api/servers/{id}", application.handleGetServer)
	mux.HandleFunc("PUT /api/servers/{id}", application.handleUpdateServer)
	mux.HandleFunc("DELETE /api/servers/{id}", application.handleDeleteServer)
	mux.HandleFunc("GET /api/servers/{id}/access-methods", application.handleListAccessMethods)
	mux.HandleFunc("POST /api/servers/{id}/access-methods", application.handleCreateAccessMethod)
	mux.HandleFunc("PUT /api/servers/{id}/access-methods/{methodID}", application.handleUpdateAccessMethod)
	mux.HandleFunc("DELETE /api/servers/{id}/access-methods/{methodID}", application.handleDeleteAccessMethod)
	mux.HandleFunc("GET /api/applications", application.handleListApplications)
	mux.HandleFunc("POST /api/applications", application.handleCreateApplication)
	mux.HandleFunc("GET /api/applications/{id}", application.handleGetApplication)
	mux.HandleFunc("PUT /api/applications/{id}", application.handleUpdateApplication)
	mux.HandleFunc("DELETE /api/applications/{id}", application.handleDeleteApplication)
	mux.HandleFunc("GET /api/backups", application.handleListBackups)
	mux.HandleFunc("POST /api/backups", application.handleCreateBackup)
	mux.HandleFunc("GET /api/backups/{name}", application.handleDownloadBackup)
	mux.HandleFunc("POST /api/import/preview", application.handleImportPreview)
	mux.HandleFunc("POST /api/import/commit", application.handleImportCommit)
	mux.HandleFunc("POST /api/mcp/authorization", application.handleMCPAuthorization)
	mux.HandleFunc("GET /api/mcp/authorizations", application.handleListMCPAuthorizations)
	mux.HandleFunc("DELETE /api/mcp/authorizations/{id}", application.handleRevokeMCPAuthorization)
	application.routes = application.localOnly(mux)
	return application
}

func (a *appServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	r = r.WithContext(withWriterToken(r.Context(), r.Header.Get("X-Writer-Token")))
	if r.Method != http.MethodGet && (strings.HasPrefix(r.URL.Path, "/api/workspace") || r.URL.Path == "/api/settings") {
		a.runtimeMu.Lock()
		defer a.runtimeMu.Unlock()
	} else {
		a.runtimeMu.RLock()
		defer a.runtimeMu.RUnlock()
	}
	generation := fmt.Sprint(a.workspaceGeneration)
	w.Header().Set("X-Workspace-Revision", generation)
	if expected := r.Header.Get("X-Workspace-Revision"); expected != "" && expected != generation && r.Method != http.MethodGet {
		writeError(w, http.StatusConflict, "The workspace changed. Reload the page before saving")
		return
	}
	a.routes.ServeHTTP(w, r)
}

func (a *appServer) handleWebView2Storage(w http.ResponseWriter, r *http.Request) {
	storage, err := inspectWebView2Storage(r.Context(), a.profileDataDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to inspect WebView2 storage. Try again later.")
		return
	}
	if r.Method == http.MethodPost {
		storage.ReminderDue, err = a.store.claimWebView2StorageReminder(r.Context(), storage.Bytes, time.Now())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to save the WebView2 reminder state. Try again later.")
			return
		}
	}
	writeJSON(w, http.StatusOK, storage)
}

func (a *appServer) handleMCPAuthorization(w http.ResponseWriter, r *http.Request) {
	var selection mcpAuthorizationSelection
	if err := decodeJSON(r, &selection); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid authorization scope format")
		return
	}
	secret := make([]byte, 6)
	if _, err := rand.Read(secret); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to generate authorization code")
		return
	}
	code := hex.EncodeToString(secret)
	hash := sha256.Sum256([]byte(code))
	authorization, err := a.store.createMCPAuthorization(r.Context(), hex.EncodeToString(hash[:]), time.Now(), selection)
	if err != nil {
		if errors.Is(err, errEmptyMCPAuthorizationScope) {
			writeError(w, http.StatusBadRequest, "Select at least one server or application.")
			return
		}
		if errors.Is(err, errInvalidMCPAuthorizationDuration) {
			writeError(w, http.StatusBadRequest, "Authorization duration must be an integer from 10 to 720 minutes.")
			return
		}
		writeStoreError(w, err)
		return
	}
	a.authorizationMu.Lock()
	a.authorizationCodes[authorization.ID] = temporaryAuthorizationCode{code: code, expiresAt: authorization.ExpiresAt}
	a.authorizationMu.Unlock()
	time.AfterFunc(time.Until(authorization.ExpiresAt), func() {
		a.authorizationMu.Lock()
		delete(a.authorizationCodes, authorization.ID)
		a.authorizationMu.Unlock()
	})
	writeJSON(w, http.StatusOK, map[string]string{
		"id": authorization.ID, "code": code, "expires_at": authorization.ExpiresAt.Format(time.RFC3339),
	})
}

func (a *appServer) handleListMCPAuthorizations(w http.ResponseWriter, r *http.Request) {
	authorizations, err := a.store.listMCPAuthorizations(r.Context(), time.Now())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	a.authorizationMu.Lock()
	defer a.authorizationMu.Unlock()
	now := time.Now()
	for id, code := range a.authorizationCodes {
		if !code.expiresAt.After(now) {
			delete(a.authorizationCodes, id)
		}
	}
	for index := range authorizations {
		if code, ok := a.authorizationCodes[authorizations[index].ID]; ok {
			authorizations[index].Code = code.code
		}
	}
	writeJSON(w, http.StatusOK, authorizations)
}

func (a *appServer) handleRevokeMCPAuthorization(w http.ResponseWriter, r *http.Request) {
	if err := a.store.revokeMCPAuthorization(r.Context(), r.PathValue("id")); err != nil {
		writeStoreError(w, err)
		return
	}
	a.authorizationMu.Lock()
	delete(a.authorizationCodes, r.PathValue("id"))
	a.authorizationMu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (a *appServer) localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		remoteHost, _, err := net.SplitHostPort(r.RemoteAddr)
		remoteIP := net.ParseIP(remoteHost)
		if err != nil || remoteIP == nil || !remoteIP.IsLoopback() || !allowedLocalHost(r.Host) {
			http.Error(w, "The local service only accepts loopback connections", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			if origin := r.Header.Get("Origin"); origin != "" && !sameOrigin(origin, r.Host) {
				http.Error(w, "Request origin does not match", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func allowedLocalHost(host string) bool {
	hostname, _, err := net.SplitHostPort(host)
	if err != nil {
		hostname = host
	}
	if strings.EqualFold(hostname, "localhost") {
		return true
	}
	ip := net.ParseIP(strings.Trim(hostname, "[]"))
	return ip != nil && ip.IsLoopback()
}

func sameOrigin(origin, host string) bool {
	parsed, err := url.Parse(origin)
	return err == nil && parsed.Scheme == "http" && strings.EqualFold(parsed.Host, host)
}

func (a *appServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.WriteString(w, a.indexHTML)
}

func (a *appServer) handleAsset(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	var body, contentType string
	switch name {
	case "app.js":
		body, contentType = a.appJS, "text/javascript; charset=utf-8"
	case "styles.css":
		body, contentType = a.appCSS, "text/css; charset=utf-8"
	case "logo.png":
		body, contentType = appLogo, "image/png"
	default:
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.WriteString(w, body)
}

func (a *appServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := a.store.DB.PingContext(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "Cannot connect to SQLite")
		return
	}
	if err := integrityCheck(r.Context(), a.store.DB); err != nil {
		writeError(w, http.StatusServiceUnavailable, "SQLite integrity check failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *appServer) handleSummary(w http.ResponseWriter, r *http.Request) {
	var servers, applications int
	if err := a.store.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM servers`).Scan(&servers); err != nil {
		writeStoreError(w, err)
		return
	}
	if err := a.store.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM applications`).Scan(&applications); err != nil {
		writeStoreError(w, err)
		return
	}
	backups, err := a.store.ListBackups()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to read backup information")
		return
	}
	var latestBackup *Backup
	if len(backups) > 0 {
		latestBackup = &backups[0]
	}
	workspace, err := a.currentWorkspace()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	config, err := readApplicationConfig(a.configPath)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"servers": servers, "applications": applications, "version": appVersion,
		"data_directory": a.store.DataDir, "latest_backup": latestBackup,
		"workspace": workspace,
		"language":  config.Language,
		"views":     config.Views,
	})
}

func (a *appServer) handleListServers(w http.ResponseWriter, r *http.Request) {
	servers, err := a.store.ListServers(r.Context(), strings.TrimSpace(r.URL.Query().Get("q")), strings.TrimSpace(r.URL.Query().Get("status")))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	for index := range servers {
		servers[index] = servers[index].withoutSecrets()
	}
	writeJSON(w, http.StatusOK, servers)
}

func (a *appServer) handleCreateServer(w http.ResponseWriter, r *http.Request) {
	var server Server
	if err := decodeJSON(r, &server); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid server data")
		return
	}
	server.ID = ""
	for index := range server.AccessMethods {
		server.AccessMethods[index].ID = ""
	}
	saved, err := a.store.SaveServer(r.Context(), server)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (a *appServer) handleGetServer(w http.ResponseWriter, r *http.Request) {
	server, err := a.store.GetServer(r.Context(), r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, server)
}

func (a *appServer) handleUpdateServer(w http.ResponseWriter, r *http.Request) {
	var server Server
	if err := decodeJSON(r, &server); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid server data")
		return
	}
	id := r.PathValue("id")
	if _, err := a.store.GetServer(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	server.ID = id
	saved, err := a.store.SaveServer(r.Context(), server)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (a *appServer) handleDeleteServer(w http.ResponseWriter, r *http.Request) {
	if _, err := a.store.CreateBackup(r.Context(), "manual"); err != nil {
		writeError(w, http.StatusInternalServerError, "Pre-delete backup failed. The server was not deleted.")
		return
	}
	if err := a.store.DeleteServer(r.Context(), r.PathValue("id")); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *appServer) handleListAccessMethods(w http.ResponseWriter, r *http.Request) {
	methods, err := a.store.ListServerAccessMethods(r.Context(), r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, methods)
}

func (a *appServer) handleCreateAccessMethod(w http.ResponseWriter, r *http.Request) {
	var method ServerAccessMethod
	if err := decodeJSON(r, &method); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid access method data")
		return
	}
	method.ID = ""
	method.ServerID = r.PathValue("id")
	saved, err := a.store.SaveServerAccessMethod(r.Context(), method)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (a *appServer) handleUpdateAccessMethod(w http.ResponseWriter, r *http.Request) {
	var method ServerAccessMethod
	if err := decodeJSON(r, &method); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid access method data")
		return
	}
	method.ID = r.PathValue("methodID")
	method.ServerID = r.PathValue("id")
	saved, err := a.store.SaveServerAccessMethod(r.Context(), method)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (a *appServer) handleDeleteAccessMethod(w http.ResponseWriter, r *http.Request) {
	if _, err := a.store.CreateBackup(r.Context(), "manual"); err != nil {
		writeError(w, http.StatusInternalServerError, "Pre-delete backup failed. The access method was not deleted.")
		return
	}
	if err := a.store.DeleteServerAccessMethod(r.Context(), r.PathValue("id"), r.PathValue("methodID")); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *appServer) handleListApplications(w http.ResponseWriter, r *http.Request) {
	applications, err := a.store.ListApplications(r.Context(), strings.TrimSpace(r.URL.Query().Get("q")), strings.TrimSpace(r.URL.Query().Get("server_id")))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	for index := range applications {
		applications[index] = applications[index].withoutSecrets()
	}
	writeJSON(w, http.StatusOK, applications)
}

func (a *appServer) handleCreateApplication(w http.ResponseWriter, r *http.Request) {
	var application Application
	if err := decodeJSON(r, &application); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid application data")
		return
	}
	application.ID = ""
	saved, err := a.store.SaveApplication(r.Context(), application)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (a *appServer) handleGetApplication(w http.ResponseWriter, r *http.Request) {
	application, err := a.store.GetApplication(r.Context(), r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, application)
}

func (a *appServer) handleUpdateApplication(w http.ResponseWriter, r *http.Request) {
	var application Application
	if err := decodeJSON(r, &application); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid application data")
		return
	}
	id := r.PathValue("id")
	if _, err := a.store.GetApplication(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	application.ID = id
	saved, err := a.store.SaveApplication(r.Context(), application)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (a *appServer) handleDeleteApplication(w http.ResponseWriter, r *http.Request) {
	if _, err := a.store.CreateBackup(r.Context(), "manual"); err != nil {
		writeError(w, http.StatusInternalServerError, "Pre-delete backup failed. The application was not deleted.")
		return
	}
	if err := a.store.DeleteApplication(r.Context(), r.PathValue("id")); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *appServer) handleListBackups(w http.ResponseWriter, r *http.Request) {
	backups, err := a.store.ListBackups()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to read the backup list")
		return
	}
	writeJSON(w, http.StatusOK, backups)
}

func (a *appServer) handleCreateBackup(w http.ResponseWriter, r *http.Request) {
	backup, err := a.store.CreateBackup(r.Context(), "manual")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create and verify the backup")
		return
	}
	writeJSON(w, http.StatusCreated, backup)
}

func (a *appServer) handleDownloadBackup(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(r.PathValue("name"))
	if name != r.PathValue("name") || !strings.HasSuffix(name, ".sqlite") ||
		(!strings.HasPrefix(name, "daily-") && !strings.HasPrefix(name, "manual-")) {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(a.store.BackupDir, name)
	if _, err := os.Stat(path); err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.sqlite3")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	http.ServeFile(w, r, path)
}

func (a *appServer) handleImportPreview(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 25*1024*1024)
	if err := r.ParseMultipartForm(25 * 1024 * 1024); err != nil {
		writeError(w, http.StatusBadRequest, "The uploaded file exceeds 25 MB or the form is invalid")
		return
	}
	file, header, err := r.FormFile("workbook")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Select an .xlsx workbook")
		return
	}
	defer file.Close()
	if !strings.EqualFold(filepath.Ext(header.Filename), ".xlsx") {
		writeError(w, http.StatusBadRequest, "Only .xlsx workbooks are supported")
		return
	}
	temporaryFile, err := os.CreateTemp(a.store.DataDir, ".import-*.xlsx")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create the import staging file")
		return
	}
	temporaryPath := temporaryFile.Name()
	defer os.Remove(temporaryPath)
	if _, err := io.Copy(temporaryFile, file); err != nil {
		temporaryFile.Close()
		writeError(w, http.StatusBadRequest, "Failed to read the workbook")
		return
	}
	if err := temporaryFile.Close(); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to save the import staging file")
		return
	}
	bundle, err := readWorkbook(temporaryPath)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	tokenBytes := make([]byte, 24)
	if _, err := rand.Read(tokenBytes); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create the import confirmation token")
		return
	}
	token := hex.EncodeToString(tokenBytes)
	a.pendingMu.Lock()
	for existingToken, pending := range a.pendingImports {
		if time.Now().After(pending.expiresAt) {
			delete(a.pendingImports, existingToken)
		}
	}
	a.pendingImports[token] = pendingImport{bundle: bundle, expiresAt: time.Now().Add(15 * time.Minute)}
	a.pendingMu.Unlock()
	serverPreview := make([]ServerSummary, 0, len(bundle.Servers))
	for _, server := range bundle.Servers {
		serverPreview = append(serverPreview, ServerSummary{ID: server.ID, NameEn: server.NameEn, NameZh: server.NameZh, Status: server.Status, Type: server.Type, Provider: server.Provider, Region: server.Region, PrimaryIPType: server.PrimaryIPType, PublicIPv4: server.PublicIPv4, PublicIPv6: server.PublicIPv6, PrivateIP: server.PrivateIP})
	}
	applicationPreview := make([]ApplicationSummary, 0, len(bundle.Applications))
	for _, application := range bundle.Applications {
		applicationPreview = append(applicationPreview, ApplicationSummary{ID: application.ID, Name: application.Name, Status: application.Status, ServerID: application.ServerID, URL: application.URL})
	}
	warnings := append([]string(nil), bundle.Warnings...)
	warnings = append(warnings,
		"The program generates IDs for imported records and remaps their relationships.",
		"AI temporary test passwords in the workbook will not be imported.",
	)
	writeJSON(w, http.StatusOK, map[string]any{
		"token": token, "servers": serverPreview, "applications": applicationPreview,
		"server_count": len(bundle.Servers), "application_count": len(bundle.Applications), "warnings": warnings,
	})
}

func (a *appServer) handleImportCommit(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Token string `json:"token"`
	}
	if err := decodeJSON(r, &request); err != nil || strings.TrimSpace(request.Token) == "" {
		writeError(w, http.StatusBadRequest, "Invalid import confirmation token")
		return
	}
	a.pendingMu.Lock()
	pending, exists := a.pendingImports[request.Token]
	delete(a.pendingImports, request.Token)
	a.pendingMu.Unlock()
	if !exists || time.Now().After(pending.expiresAt) {
		writeError(w, http.StatusGone, "The import preview expired. Select the workbook again.")
		return
	}
	result, err := a.store.CommitImport(r.Context(), pending.bundle)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func decodeJSON(r *http.Request, target any) error {
	if r.Header.Get("Content-Type") != "application/json" {
		return errors.New("expected application/json")
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, 2*1024*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("request contains trailing data")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "Record not found")
	case errors.Is(err, errRecordLocked), errors.Is(err, errWriterLost):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, errInvalidEnvironment), errors.Is(err, errResourceLimit), errors.Is(err, errInvalidTag), errors.Is(err, errInvalidReference):
		writeError(w, http.StatusBadRequest, err.Error())
	case strings.Contains(err.Error(), "FOREIGN KEY constraint failed"):
		writeError(w, http.StatusConflict, "Other assets reference this record. Update those links first.")
	case strings.Contains(err.Error(), "Both English and Chinese server names are required"), strings.Contains(err.Error(), "Application name is required"), strings.Contains(err.Error(), "Access method protocol is required"), strings.Contains(err.Error(), "Invalid access method authentication mode"):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "Save failed. Check the record and database state.")
	}
}
