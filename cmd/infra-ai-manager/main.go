//go:build gui

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func main() {
	dataDir, listenAddress, checkMode, restorePath, err := parseGUIArgs(os.Args[1:])
	if err != nil {
		fail(err.Error(), true)
		return
	}

	switch {
	case restorePath != "":
		err = restoreDatabase(dataDir, restorePath)
		if err == nil {
			fmt.Println(desktopMessage("Database restored. Previous database files were retained as .pre-restore files."))
		}
	case checkMode:
		err = checkDataDirectory(dataDir)
		if err == nil {
			fmt.Println("SQLite integrity_check: ok")
		}
	default:
		err = runDesktopApp(dataDir, listenAddress)
	}
	if err != nil {
		fail(err.Error(), checkMode || restorePath != "")
	}
}

func parseGUIArgs(arguments []string) (dataDir, listenAddress string, check bool, restore string, err error) {
	listenAddress = "127.0.0.1:0"
	for index := 0; index < len(arguments); index++ {
		switch arguments[index] {
		case "-data-dir":
			index++
			if index >= len(arguments) {
				return "", "", false, "", errors.New("-data-dir requires a directory")
			}
			dataDir = arguments[index]
		case "-listen":
			index++
			if index >= len(arguments) {
				return "", "", false, "", errors.New("-listen requires an address")
			}
			listenAddress = arguments[index]
		case "-check":
			check = true
		case "-restore":
			index++
			if index >= len(arguments) {
				return "", "", false, "", errors.New("-restore requires a backup path")
			}
			restore = arguments[index]
		case "-h", "--help", "-help":
			return "", "", false, "", errors.New("Usage: infra-ai-manager.exe [-data-dir directory] [-listen 127.0.0.1:0] [-check] [-restore backup-file]")
		default:
			return "", "", false, "", fmt.Errorf("Unknown argument %q", arguments[index])
		}
	}
	if modes := boolCount(check, restore != ""); modes > 1 {
		return "", "", false, "", errors.New("Choose either -check or -restore")
	}
	return dataDir, listenAddress, check, restore, nil
}

func boolCount(values ...bool) int {
	count := 0
	for _, value := range values {
		if value {
			count++
		}
	}
	return count
}

func fail(message string, commandLine bool) {
	message = desktopMessage(message)
	if commandLine {
		log.Print(message)
		os.Exit(1)
	}
	showDesktopError(message)
}

func checkDataDirectory(dataDir string) error {
	if dataDir == "" {
		dataDir = DefaultDataDir()
	}
	absoluteDir, err := filepath.Abs(dataDir)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return checkSQLiteFile(ctx, filepath.Join(absoluteDir, "servers.sqlite"))
}

func runDesktopApp(dataDir, listenAddress string) error {
	if err := validateLoopbackAddress(listenAddress); err != nil {
		return err
	}
	configPath, err := applicationConfigPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(configPath); errors.Is(err, os.ErrNotExist) {
		if _, err := updateApplicationConfig(configPath, func(*applicationConfig) error { return nil }); err != nil {
			return err
		}
	}
	if _, err := readApplicationConfig(configPath); err != nil {
		return err
	}
	dataDirOverride := dataDir != ""
	if dataDir == "" {
		dataDir = DefaultDataDir()
	}
	dataDir, err = canonicalWorkspaceDir(dataDir)
	if err != nil {
		return err
	}
	store, err := OpenStore(dataDir)
	if err != nil {
		return fmt.Errorf("Failed to open the inventory. Use -check to check the database or -restore to restore a backup: %w", err)
	}
	application := newAppHandler(store).(*appServer)
	application.defaultDataDir, err = canonicalWorkspaceDir(DefaultDataDir())
	if err != nil {
		store.DB.Close()
		return err
	}
	application.dataDirOverride = dataDirOverride
	defer func() { application.store.DB.Close() }()
	workspace, err := application.currentWorkspace()
	if err != nil {
		return err
	}
	if err := store.cleanupExpiredMCPAuthorizations(context.Background(), time.Now()); err != nil {
		log.Print(desktopMessage(fmt.Sprintf("Failed to clean up expired authorizations: %v", err)))
	}
	profileDir, err := prepareWebView2Profile(store.DataDir)
	if err != nil {
		return err
	}

	if _, err := store.CreateBackup(context.Background(), "daily"); err != nil {
		log.Print(desktopMessage(fmt.Sprintf("Daily backup was not created: %v", err)))
	}
	listener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		return fmt.Errorf("Failed to start the local web service: %w", err)
	}
	address := listener.Addr().String()
	server := &http.Server{
		Addr:              address,
		Handler:           application,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	url := "http://" + address
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go maintainWorkspaces(ctx, application)
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.Serve(listener)
	}()
	view := newDesktopWindow(profileDir)
	if view == nil {
		return errors.New("Failed to start Edge WebView2. Check that Microsoft Edge WebView2 Runtime is installed")
	}
	view.Navigate(url)
	view.SetTitle("Infra AI Manager · " + workspaceWindowName(workspace.workspaceIdentity))
	application.runtimeMu.Lock()
	windowClosed := make(chan struct{})
	application.selectLocalPath = func(kind string) (string, error) {
		type selection struct {
			path string
			err  error
		}
		result := make(chan selection, 1)
		view.Dispatch(func() {
			path, err := chooseLocalPath(view.Window(), kind)
			result <- selection{path: path, err: err}
		})
		select {
		case selected := <-result:
			return selected.path, selected.err
		case <-windowClosed:
			return "", nil
		}
	}
	application.workspaceChanged = func(name string) {
		view.Dispatch(func() { view.SetTitle("Infra AI Manager · " + name) })
	}
	application.runtimeMu.Unlock()
	go func() {
		select {
		case <-ctx.Done():
			view.Terminate()
		case <-serveErr:
			view.Terminate()
		}
	}()
	view.Run()
	close(windowClosed)
	view.Destroy()
	shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	defer func() { _ = application.store.releaseSessionWriters(context.Background(), application.writerSession) }()
	if err := server.Shutdown(shutdownContext); err != nil {
		return fmt.Errorf("Shut down the local service: %w", err)
	}

	return nil
}

func validateLoopbackAddress(address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("Invalid listen address: %w", err)
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip == nil || !ip.IsLoopback() {
		return errors.New("The web service can only bind to 127.0.0.1 or ::1")
	}
	return nil
}

func maintainWorkspaces(ctx context.Context, application *appServer) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	nextBackup := time.Now().Add(30 * time.Minute)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			application.runtimeMu.RLock()
			if err := application.store.cleanupExpiredMCPAuthorizations(ctx, time.Now()); err != nil {
				log.Print(desktopMessage(fmt.Sprintf("Failed to clean up expired authorizations: %v", err)))
			}
			if !time.Now().Before(nextBackup) {
				if _, err := application.store.CreateBackup(ctx, "daily"); err != nil {
				}
				nextBackup = time.Now().Add(30 * time.Minute)
			}
			application.runtimeMu.RUnlock()
		}
	}
}
