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
		return ImportResult{}, fmt.Errorf("导入前备份失败，未导入任何记录: %w", err)
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return ImportResult{}, fmt.Errorf("开始导入事务失败: %w", err)
	}
	result := ImportResult{Warnings: append([]string(nil), bundle.Warnings...)}
	serverIDs := make(map[string]string, len(bundle.Servers))
	for _, server := range bundle.Servers {
		if server.ID != "" && strings.TrimSpace(server.NameEn+server.NameZh+server.Name) != "" {
			var exists int
			err := tx.QueryRowContext(ctx, `SELECT 1 FROM servers WHERE id = ?`, server.ID).Scan(&exists)
			if err != nil && err != sql.ErrNoRows {
				tx.Rollback()
				return ImportResult{}, fmt.Errorf("检查服务器导入 ID 失败: %w", err)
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
			return ImportResult{}, fmt.Errorf("检查应用导入 ID 失败: %w", err)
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
		if server.ID == "" || strings.TrimSpace(server.NameEn+server.NameZh+server.Name) == "" {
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
				result.Warnings = append(result.Warnings, fmt.Sprintf("服务器 %q 的宿主机 ID 不存在，已保留服务器并清空宿主机关联。", server.ID))
				server.HostServerID = ""
			} else if checkErr != nil {
				tx.Rollback()
				return ImportResult{}, fmt.Errorf("核验宿主机关联失败: %w", checkErr)
			}
		}
		added, insertErr := insertServerIfNew(ctx, tx, server)
		if insertErr != nil {
			tx.Rollback()
			return ImportResult{}, insertErr
		}
		if added {
			if err := ensureLegacyAccessMethodTx(ctx, tx, server); err != nil {
				tx.Rollback()
				return ImportResult{}, err
			}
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
					result.Warnings = append(result.Warnings, fmt.Sprintf("应用 %q 的所属服务器不存在，已保留应用并清空服务器关联。", application.Name))
					application.ServerID = ""
				} else if checkErr != nil {
					tx.Rollback()
					return ImportResult{}, fmt.Errorf("核验应用服务器关联失败: %w", checkErr)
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
		return ImportResult{}, fmt.Errorf("提交导入事务失败: %w", err)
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
	if server.SSHPort == "" {
		server.SSHPort = "22"
	}
	if server.LoginMethod == "" {
		server.LoginMethod = "SSH 密码"
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO servers (
		id, name, status, type, purpose, primary_ip_type, owner, provider, region, host_server_id,
		public_ipv4, public_ipv6, private_ip, ssh_port, login_method, admin_username, admin_password,
		ssh_key_notes, ssh_public_key, ssh_private_key, ssh_key_passphrase,
		operating_system, os_version, cpu, memory_mb, disk_gb, backup_location, last_verified, notes,
		created_at, updated_at, name_en, name_zh
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''),
		?, ?, ?, ?, ?, ?, ?,
		?, ?, ?, ?,
		?, ?, ?, ?, ?, ?, ?, ?,
		?, ?, ?, ?)
	ON CONFLICT(id) DO NOTHING`,
		server.ID, firstNonEmpty(server.NameEn, server.NameZh, server.Name), server.Status, server.Type, server.Purpose, server.PrimaryIPType, server.Owner, server.Provider,
		server.Region, server.HostServerID, server.PublicIPv4, server.PublicIPv6, server.PrivateIP,
		server.SSHPort, server.LoginMethod, server.AdminUsername, server.AdminPassword,
		server.SSHKeyNotes, server.SSHPublicKey, server.SSHPrivateKey, server.SSHKeyPassphrase,
		server.OperatingSystem, server.OSVersion, server.CPU, server.MemoryMB, server.DiskGB,
		server.BackupLocation, server.LastVerified, server.Notes, now, now,
		firstNonEmpty(server.NameEn, server.Name), firstNonEmpty(server.NameZh, server.Name),
	)
	if err != nil {
		return false, fmt.Errorf("导入服务器 %q 失败", server.ID)
	}
	count, err := result.RowsAffected()
	return count > 0, err
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func insertApplicationIfNew(ctx context.Context, tx *sql.Tx, application Application) (bool, error) {
	now := utcNow()
	result, err := tx.ExecContext(ctx, `INSERT INTO applications (
		id, name, status, purpose, server_id, url, port, admin_username, admin_secret,
		deployment_mode, platform, data_directory, config_directory, dependencies, backup_method,
		auto_update, runbook, last_verified, notes, created_at, updated_at
	) VALUES (?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO NOTHING`,
		application.ID, application.Name, application.Status, application.Purpose, application.ServerID,
		application.URL, application.Port, application.AdminUsername, application.AdminSecret,
		application.DeploymentMode, application.Platform, application.DataDirectory,
		application.ConfigDirectory, application.Dependencies, application.BackupMethod,
		application.AutoUpdate, application.Runbook, application.LastVerified, application.Notes, now, now,
	)
	if err != nil {
		return false, fmt.Errorf("导入应用 %q 失败", application.ID)
	}
	count, err := result.RowsAffected()
	return count > 0, err
}
