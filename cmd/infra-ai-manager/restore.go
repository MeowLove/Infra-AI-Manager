//go:build gui

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func restoreDatabase(dataDir, backupPath string) error {
	if dataDir == "" {
		dataDir = DefaultDataDir()
	}
	absoluteDir, err := filepath.Abs(dataDir)
	if err != nil {
		return fmt.Errorf("Resolve data directory: %w", err)
	}
	absoluteBackup, err := filepath.Abs(backupPath)
	if err != nil {
		return fmt.Errorf("Resolve backup path: %w", err)
	}
	databasePath := filepath.Join(absoluteDir, "servers.sqlite")
	if filepath.Clean(absoluteBackup) == filepath.Clean(databasePath) {
		return fmt.Errorf("The restore source must differ from the current database file")
	}
	if err := os.MkdirAll(absoluteDir, 0o700); err != nil {
		return fmt.Errorf("Create data directory: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := checkSQLiteFile(ctx, absoluteBackup); err != nil {
		return fmt.Errorf("The backup failed integrity or version checks. The current database was preserved: %w", err)
	}

	restoreID, err := newID("restore")
	if err != nil {
		return err
	}
	stagingPath := filepath.Join(absoluteDir, "."+restoreID+".sqlite")
	if err := copyFile(stagingPath, absoluteBackup); err != nil {
		return fmt.Errorf("Stage backup for restore: %w", err)
	}
	defer os.Remove(stagingPath)
	if err := checkSQLiteFile(ctx, stagingPath); err != nil {
		return fmt.Errorf("Staged backup failed verification, current database is unchanged: %w", err)
	}

	stamp := time.Now().UTC().Format("20060102-150405") + "-" + restoreID
	var preserved []fileMove
	for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
		currentPath := databasePath + suffix
		if _, err := os.Stat(currentPath); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			rollbackMoves(preserved)
			return fmt.Errorf("Inspect current database file: %w", err)
		}
		preservedPath := currentPath + ".pre-restore-" + stamp
		if err := os.Rename(currentPath, preservedPath); err != nil {
			rollbackMoves(preserved)
			return fmt.Errorf("Preserve current database before restore: %w", err)
		}
		preserved = append(preserved, fileMove{from: preservedPath, to: currentPath})
	}

	if err := os.Rename(stagingPath, databasePath); err != nil {
		rollbackMoves(preserved)
		return fmt.Errorf("Install verified database backup: %w", err)
	}
	if err := checkSQLiteFile(ctx, databasePath); err != nil {
		_ = os.Remove(databasePath)
		rollbackMoves(preserved)
		return fmt.Errorf("Restored database failed final verification; prior files were returned: %w", err)
	}
	return nil
}

type fileMove struct {
	from string
	to   string
}

func rollbackMoves(moves []fileMove) {
	for index := len(moves) - 1; index >= 0; index-- {
		_ = os.Rename(moves[index].from, moves[index].to)
	}
}

func copyFile(destination, source string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()

	output, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	syncErr := output.Sync()
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	if syncErr != nil {
		return syncErr
	}
	return closeErr
}
