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
	dataDir, listenAddress, checkMode, migrateMode, restorePath, err := parseGUIArgs(os.Args[1:])
	if err != nil {
		fail(err.Error(), true)
		return
	}

	switch {
	case restorePath != "":
		err = restoreDatabase(dataDir, restorePath)
		if err == nil {
			fmt.Println("数据库恢复完成。原数据库文件已保留为 .pre-restore 文件。")
		}
	case checkMode:
		err = checkDataDirectory(dataDir)
		if err == nil {
			fmt.Println("SQLite integrity_check: ok")
		}
	case migrateMode:
		var store *Store
		store, err = OpenStore(dataDir)
		if err == nil {
			_ = store.DB.Close()
			fmt.Println("SQLite schema migration and integrity check: ok")
		}
	default:
		err = runDesktopApp(dataDir, listenAddress)
	}
	if err != nil {
		fail(err.Error(), checkMode || migrateMode || restorePath != "")
	}
}

func parseGUIArgs(arguments []string) (dataDir, listenAddress string, check, migrate bool, restore string, err error) {
	listenAddress = "127.0.0.1:0"
	for index := 0; index < len(arguments); index++ {
		switch arguments[index] {
		case "-data-dir":
			index++
			if index >= len(arguments) {
				return "", "", false, false, "", errors.New("-data-dir 需要目录")
			}
			dataDir = arguments[index]
		case "-listen":
			index++
			if index >= len(arguments) {
				return "", "", false, false, "", errors.New("-listen 需要地址")
			}
			listenAddress = arguments[index]
		case "-check":
			check = true
		case "-migrate":
			migrate = true
		case "-restore":
			index++
			if index >= len(arguments) {
				return "", "", false, false, "", errors.New("-restore 需要备份路径")
			}
			restore = arguments[index]
		case "-h", "--help", "-help":
			return "", "", false, false, "", errors.New("用法：infra-ai-manager.exe [-data-dir 目录] [-listen 127.0.0.1:0] [-check] [-migrate] [-restore 备份文件]")
		default:
			return "", "", false, false, "", fmt.Errorf("未知参数 %q", arguments[index])
		}
	}
	if modes := boolCount(check, migrate, restore != ""); modes > 1 {
		return "", "", false, false, "", errors.New("-check、-migrate 和 -restore 只能选择一个")
	}
	return dataDir, listenAddress, check, migrate, restore, nil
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
	store, err := OpenStore(dataDir)
	if err != nil {
		return fmt.Errorf("打开台账失败。可用 -check 检查数据库，或用 -restore 从备份恢复: %w", err)
	}
	defer store.DB.Close()

	if _, err := store.CreateBackup(context.Background(), "daily"); err != nil {
		log.Printf("每日备份未创建: %v", err)
	}
	listener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		return fmt.Errorf("启动本地网页服务失败: %w", err)
	}
	address := listener.Addr().String()
	server := &http.Server{
		Addr:              address,
		Handler:           newAppHandler(store),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	url := "http://" + address
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go maintainDailyBackups(ctx, store)
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.Serve(listener)
	}()
	profileRoot := filepath.Join(store.DataDir, "webview2")
	if err := os.MkdirAll(profileRoot, 0o700); err != nil {
		return fmt.Errorf("create WebView2 profile directory: %w", err)
	}
	profileDir, err := os.MkdirTemp(profileRoot, fmt.Sprintf("%d-", os.Getpid()))
	if err != nil {
		return fmt.Errorf("create WebView2 profile: %w", err)
	}
	defer os.RemoveAll(profileDir)
	view := newDesktopWindow(profileDir)
	if view == nil {
		return errors.New("无法启动 Edge WebView2。请确认 Microsoft Edge WebView2 Runtime 已安装")
	}
	view.Navigate(url)
	go func() {
		select {
		case <-ctx.Done():
			view.Terminate()
		case <-serveErr:
			view.Terminate()
		}
	}()
	view.Run()
	view.Destroy()
	shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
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

func maintainDailyBackups(ctx context.Context, store *Store) {
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := store.CreateBackup(ctx, "daily"); err != nil {
				log.Printf("每日备份未创建: %v", err)
			}
		}
	}
}
