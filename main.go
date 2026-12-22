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
			fmt.Println(desktopMessage("数据库恢复完成。原数据库文件已保留为 .pre-restore 文件。"))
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
				return "", "", false, "", errors.New("-data-dir 需要目录")
			}
			dataDir = arguments[index]
		case "-listen":
			index++
			if index >= len(arguments) {
				return "", "", false, "", errors.New("-listen 需要地址")
			}
			listenAddress = arguments[index]
		case "-check":
			check = true
		case "-restore":
			index++
			if index >= len(arguments) {
				return "", "", false, "", errors.New("-restore 需要备份路径")
			}
			restore = arguments[index]
		case "-h", "--help", "-help":
			return "", "", false, "", errors.New("用法：infra-ai-manager.exe [-data-dir 目录] [-listen 127.0.0.1:0] [-check] [-restore 备份文件]")
		default:
			return "", "", false, "", fmt.Errorf("未知参数 %q", arguments[index])
		}
	}
	if modes := boolCount(check, restore != ""); modes > 1 {
		return "", "", false, "", errors.New("-check 和 -restore 只能选择一个")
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
		return fmt.Errorf("打开台账失败。可用 -check 检查数据库，或用 -restore 从备份恢复: %w", err)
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
		log.Print(desktopMessage(fmt.Sprintf("清理过期授权失败: %v", err)))
	}
	profileDir, err := prepareWebView2Profile(store.DataDir)
	if err != nil {
		return err
	}

	if _, err := store.CreateBackup(context.Background(), "daily"); err != nil {
		log.Print(desktopMessage(fmt.Sprintf("每日备份未创建: %v", err)))
	}
	listener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		return fmt.Errorf("启动本地网页服务失败: %w", err)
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
		return errors.New("无法启动 Edge WebView2。请确认 Microsoft Edge WebView2 Runtime 已安装")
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
		return fmt.Errorf("关闭本地服务: %w", err)
	}

	return nil
}

func validateLoopbackAddress(address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("监听地址格式无效: %w", err)
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip == nil || !ip.IsLoopback() {
		return errors.New("网页服务只允许绑定到 127.0.0.1 或 ::1")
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
				log.Print(desktopMessage(fmt.Sprintf("清理过期授权失败: %v", err)))
			}
			if !time.Now().Before(nextBackup) {
				if _, err := application.store.CreateBackup(ctx, "daily"); err != nil {
					log.Print(desktopMessage(fmt.Sprintf("每日备份未创建: %v", err)))
				}
				nextBackup = time.Now().Add(30 * time.Minute)
			}
			application.runtimeMu.RUnlock()
		}
	}
}
