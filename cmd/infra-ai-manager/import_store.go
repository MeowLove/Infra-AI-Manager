//go:build gui

package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type ImportResult struct {
	ServersAdded      int      `json:"servers_added"`
	ApplicationsAdded int      `json:"applications_added"`
	Skipped           int      `json:"skipped"`
	Warnings          []string `json:"warnings"`
}

func (s *Store) CommitImport(ctx context.Context, bundle ImportBundle) (ImportResult, error) {
	if _, err := s.CreateBackup(ctx, "manual"); err != nil {
		return ImportResult{}, fmt.Errorf("Pre-import backup failed. No records were imported: %w", err)
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return ImportResult{}, fmt.Errorf("Failed to begin the import transaction: %w", err)
	}
	result := ImportResult{Warnings: append([]string(nil), bundle.Warnings...)}
	serverIDs := make(map[string]string, len(bundle.Servers))
	for _, server := range bundle.Servers {
		if server.ID != "" && strings.TrimSpace(server.NameEn+server.NameZh) != "" {
			var exists int
			err := tx.QueryRowContext(ctx, `SELECT 1 FROM servers WHERE id = ?`, server.ID).Scan(&exists)
			if err != nil && err != sql.ErrNoRows {
				tx.Rollback()
				return ImportResult{}, fmt.Errorf("Failed to check server import IDs: %w", err)
			}
			if err == nil {
				serverIDs[server.ID] = server.ID
				continue
			}
			id, err := newID("srv")
			if err != nil {
				tx.Rollback()
				return ImportResult{}, err
			}
			serverIDs[server.ID] = id
		}
	}
	applicationIDs := make(map[string]string, len(bundle.Applications))
	for _, application := range bundle.Applications {
		if application.ID == "" {
			continue
		}
		var exists int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM applications WHERE id = ?`, application.ID).Scan(&exists)
		if err != nil && err != sql.ErrNoRows {
			tx.Rollback()
			return ImportResult{}, fmt.Errorf("Failed to check application import IDs: %w", err)
		}
		if err == nil {
			applicationIDs[application.ID] = application.ID
			continue
		}
		id, err := newID("app")
		if err != nil {
			tx.Rollback()
			return ImportResult{}, err
		}
		applicationIDs[application.ID] = id
	}
	for _, server := range bundle.Servers {
		if server.ID == "" || strings.TrimSpace(server.NameEn+server.NameZh) == "" {
			result.Skipped++
			continue
		}
		oldID := server.ID
		server.ID = serverIDs[oldID]
		if mappedID, ok := serverIDs[server.HostServerID]; ok {
			server.HostServerID = mappedID
		} else if server.HostServerID != "" {
			var exists int
			checkErr := tx.QueryRowContext(ctx, `SELECT 1 FROM servers WHERE id = ?`, server.HostServerID).Scan(&exists)
			if checkErr == sql.ErrNoRows {
				result.Warnings = append(result.Warnings, fmt.Sprintf("Server %q references a missing host ID. The server was retained and its host link cleared.", server.ID))
				server.HostServerID = ""
			} else if checkErr != nil {
				tx.Rollback()
				return ImportResult{}, fmt.Errorf("Failed to verify host links: %w", checkErr)
			}
		}
		added, insertErr := insertServerIfNew(ctx, tx, server)
		if insertErr != nil {
			tx.Rollback()
			return ImportResult{}, insertErr
		}
		if added {
			result.ServersAdded++
		} else {
			result.Skipped++
		}
	}
	for _, application := range bundle.Applications {
		if application.ID == "" || strings.TrimSpace(application.Name) == "" {
			result.Skipped++
			continue
		}
		if application.ServerID != "" {
			if mappedID, ok := serverIDs[application.ServerID]; ok {
				application.ServerID = mappedID
			} else {
				var exists int
				checkErr := tx.QueryRowContext(ctx, `SELECT 1 FROM servers WHERE id = ?`, application.ServerID).Scan(&exists)
				if checkErr == sql.ErrNoRows {
					result.Warnings = append(result.Warnings, fmt.Sprintf("Application %q references a missing server. The application was retained and its server link cleared.", application.Name))
					application.ServerID = ""
				} else if checkErr != nil {
					tx.Rollback()
					return ImportResult{}, fmt.Errorf("Failed to verify application server links: %w", checkErr)
				}
			}
		}
		application.ID = applicationIDs[application.ID]
		added, insertErr := insertApplicationIfNew(ctx, tx, application)
		if insertErr != nil {
			tx.Rollback()
			return ImportResult{}, insertErr
		}
		if added {
			result.ApplicationsAdded++
		} else {
			result.Skipped++
		}
	}
	if err := tx.Commit(); err != nil {
		return ImportResult{}, fmt.Errorf("Failed to commit the import transaction: %w", err)
	}
	return result, nil
}

func insertServerIfNew(ctx context.Context, tx *sql.Tx, server Server) (bool, error) {
	var err error
	server.PrimaryIPType, err = normalizePrimaryIPType(server.PrimaryIPType)
	if err != nil {
		return false, err
	}
	now := utcNow()
	if server.Status == "" {
		server.Status = "在用"
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO servers (
		id, name_en, name_zh, status, type, purpose, primary_ip_type, owner, provider, region, rack_position,
		serial_number, mac_address, purchase_warranty_info, host_server_id,
		public_ipv4, public_ipv6, private_ip,
		operating_system, os_version, cpu, cpu_model, memory_mb, disk_gb, backup_location, last_verified, notes, private_notes,
		created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''),
		?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO NOTHING`,
		server.ID, server.NameEn, server.NameZh, server.Status, server.Type, server.Purpose, server.PrimaryIPType, server.Owner, server.Provider,
		server.Region, server.RackPosition, server.SerialNumber, server.MACAddress, server.PurchaseWarrantyInfo, server.HostServerID,
		server.PublicIPv4, server.PublicIPv6, server.PrivateIP,
		server.OperatingSystem, server.OSVersion, server.CPU, server.CPUModel, server.MemoryMB, server.DiskGB,
		server.BackupLocation, server.LastVerified, server.Notes, server.PrivateNotes, now, now,
	)
	if err != nil {
		return false, fmt.Errorf("Failed to import server %q", server.ID)
	}
	count, err := result.RowsAffected()
	if err == nil && count > 0 {
		err = saveResourceDetails(ctx, tx, "servers", server.ID, server.Environment, server.Tags, server.References)
	}
	return count > 0, err
}

func insertApplicationIfNew(ctx context.Context, tx *sql.Tx, application Application) (bool, error) {
	now := utcNow()
	result, err := tx.ExecContext(ctx, `INSERT INTO applications (
		id, name, status, purpose, server_id, url, port, admin_username, admin_secret,
		deployment_mode, platform, data_directory, config_directory, dependencies, backup_method,
		auto_update, runbook, last_verified, notes, private_notes, created_at, updated_at
	) VALUES (?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO NOTHING`,
		application.ID, application.Name, application.Status, application.Purpose, application.ServerID,
		application.URL, application.Port, application.AdminUsername, application.AdminSecret,
		application.DeploymentMode, application.Platform, application.DataDirectory,
		application.ConfigDirectory, application.Dependencies, application.BackupMethod,
		application.AutoUpdate, application.Runbook, application.LastVerified, application.Notes, application.PrivateNotes, now, now,
	)
	if err != nil {
		return false, fmt.Errorf("Failed to import application %q", application.ID)
	}
	count, err := result.RowsAffected()
	if err == nil && count > 0 {
		_, err = tx.ExecContext(ctx, "UPDATE applications SET backup_location = ? WHERE id = ?", application.BackupLocation, application.ID)
		if err == nil {
			err = saveResourceDetails(ctx, tx, "applications", application.ID, application.Environment, application.Tags, application.References)
		}
	}
	return count > 0, err
}
