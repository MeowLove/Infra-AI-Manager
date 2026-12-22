package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"

	_ "modernc.org/sqlite"
)

const schemaVersion = 20

type Store struct {
	DB        *sql.DB
	DataDir   string
	BackupDir string
	DBPath    string
}

type Backup struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	CreatedAt string `json:"created_at"`
	Kind      string `json:"kind"`
}

func DefaultDataDir() string {
	executable, err := os.Executable()
	if err == nil {
		return filepath.Join(filepath.Dir(executable), "data")
	}
	return filepath.Join(".", "data")
}

func OpenStore(dataDir string) (*Store, error) {
	if strings.TrimSpace(dataDir) == "" {
		dataDir = DefaultDataDir()
	}
	absoluteDir, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, fmt.Errorf("resolve data directory: %w", err)
	}
	if err := os.MkdirAll(absoluteDir, 0o700); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	backupDir := filepath.Join(absoluteDir, "backups")
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return nil, fmt.Errorf("create backup directory: %w", err)
	}
	dbPath := filepath.Join(absoluteDir, "servers.sqlite")
	db, err := sql.Open("sqlite", sqliteDSN(dbPath))
	if err != nil {
		return nil, fmt.Errorf("open SQLite database: %w", err)
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(0)
	store := &Store{DB: db, DataDir: absoluteDir, BackupDir: backupDir, DBPath: dbPath}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to SQLite database: %w", err)
	}
	if err := ensureWAL(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	if err := store.ensureSchema(ctx); err != nil {
		db.Close()
		return nil, err
	}
	if err := integrityCheck(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("SQLite integrity check failed: %w", err)
	}
	return store, nil
}

func OpenReadOnlyStore(dataDir string) (*Store, error) {
	return openReadOnlyStore(dataDir, false)
}

func openReadOnlyStore(dataDir string, allowLegacySchema bool) (*Store, error) {
	if strings.TrimSpace(dataDir) == "" {
		dataDir = DefaultDataDir()
	}
	absoluteDir, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, fmt.Errorf("resolve data directory: %w", err)
	}
	dbPath := filepath.Join(absoluteDir, "servers.sqlite")
	if info, err := os.Stat(dbPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("SQLite inventory not found in data directory %s. Start the GUI once to initialize servers.sqlite, or configure the MCP host with -data-dir <directory> pointing to the directory containing the existing database: %w", absoluteDir, err)
		}
		return nil, fmt.Errorf("check SQLite database: %w", err)
	} else if !info.Mode().IsRegular() {
		return nil, errors.New("SQLite database path is not a regular file")
	}
	db, err := sql.Open("sqlite", sqliteReadOnlyDSN(dbPath))
	if err != nil {
		return nil, fmt.Errorf("open read-only SQLite database: %w", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(0)
	store := &Store{
		DB: db, DataDir: absoluteDir, BackupDir: filepath.Join(absoluteDir, "backups"), DBPath: dbPath,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to read-only SQLite database: %w", err)
	}
	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		db.Close()
		return nil, fmt.Errorf("read SQLite schema version: %w", err)
	}
	if version != schemaVersion && !(allowLegacySchema && (version == 18 || version == 19)) {
		db.Close()
		if version == 18 || version == 19 {
			return nil, errors.New("Open this workspace in the v3.3.0 GUI to upgrade schema 18 or 19 to 20 before starting MCP")
		}
		return nil, fmt.Errorf("database schema version %d is unsupported; initialize a new database with the GUI", version)
	}
	if err := integrityCheck(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("SQLite integrity check failed: %w", err)
	}
	return store, nil
}

func sqliteDSN(path string) string {
	fileURL := sqliteFileURL(path)
	query := url.Values{}
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", "busy_timeout(5000)")
	query.Add("_pragma", "synchronous(FULL)")
	return fileURL + "?" + query.Encode()
}

func ensureWAL(ctx context.Context, db *sql.DB) error {
	delay := 25 * time.Millisecond
	for {
		var mode string
		err := db.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&mode)
		if err == nil {
			if strings.EqualFold(mode, "wal") {
				return nil
			}
			return fmt.Errorf("SQLite journal mode is %q, expected WAL", mode)
		}
		message := strings.ToLower(err.Error())
		if !strings.Contains(message, "locked") && !strings.Contains(message, "busy") {
			return fmt.Errorf("enable SQLite WAL mode: %w", err)
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return fmt.Errorf("enable SQLite WAL mode: %w", ctx.Err())
		case <-timer.C:
		}
		if delay < 500*time.Millisecond {
			delay *= 2
		}
	}
}

func sqliteReadOnlyDSN(path string) string {
	fileURL := sqliteFileURL(path)
	query := url.Values{}
	query.Add("mode", "ro")
	query.Add("_pragma", "busy_timeout(5000)")
	query.Add("_pragma", "query_only(1)")
	return fileURL + "?" + query.Encode()
}

func sqliteFileURL(path string) string {
	absolutePath, _ := filepath.Abs(path)
	normalizedPath := filepath.ToSlash(absolutePath)
	if filepath.VolumeName(absolutePath) != "" {
		normalizedPath = "/" + normalizedPath
	}
	return (&url.URL{Scheme: "file", Path: normalizedPath}).String()
}

func (s *Store) ensureSchema(ctx context.Context) error {
	var version int
	if err := s.DB.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("read SQLite schema version: %w", err)
	}
	if version == schemaVersion {
		return nil
	}
	if version == 18 || version == 19 {
		return s.migrateInventorySchema(ctx)
	}
	if version != 0 {
		return fmt.Errorf("database schema version %d is unsupported; use an empty data directory", version)
	}
	var existingTables int
	if err := s.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'").Scan(&existingTables); err != nil {
		return fmt.Errorf("inspect SQLite database: %w", err)
	}
	if existingTables != 0 {
		return errors.New("database is not empty; use an empty data directory")
	}

	statements := []string{
		`CREATE TABLE IF NOT EXISTS servers (
			id TEXT PRIMARY KEY,
			name_en TEXT NOT NULL,
			name_zh TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT '在用',
			type TEXT NOT NULL DEFAULT '',
			purpose TEXT NOT NULL DEFAULT '',
			public_ipv4 TEXT NOT NULL DEFAULT '',
			public_ipv6 TEXT NOT NULL DEFAULT '',
			private_ip TEXT NOT NULL DEFAULT '',
			host_server_id TEXT REFERENCES servers(id) DEFERRABLE INITIALLY DEFERRED,
			provider TEXT NOT NULL DEFAULT '',
			region TEXT NOT NULL DEFAULT '',
			rack_position TEXT NOT NULL DEFAULT '',
			owner TEXT NOT NULL DEFAULT '',
			serial_number TEXT NOT NULL DEFAULT '',
			mac_address TEXT NOT NULL DEFAULT '',
			purchase_warranty_info TEXT NOT NULL DEFAULT '',
			operating_system TEXT NOT NULL DEFAULT '',
			os_version TEXT NOT NULL DEFAULT '',
			cpu TEXT NOT NULL DEFAULT '',
			cpu_model TEXT NOT NULL DEFAULT '',
			memory_mb TEXT NOT NULL DEFAULT '',
			disk_gb TEXT NOT NULL DEFAULT '',
			backup_location TEXT NOT NULL DEFAULT '',
			last_verified TEXT NOT NULL DEFAULT '',
			notes TEXT NOT NULL DEFAULT '',
			private_notes TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			primary_ip_type TEXT NOT NULL,
			environment TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS applications (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT '在用',
			purpose TEXT NOT NULL DEFAULT '',
			server_id TEXT REFERENCES servers(id) DEFERRABLE INITIALLY DEFERRED,
			url TEXT NOT NULL DEFAULT '',
			port TEXT NOT NULL DEFAULT '',
			admin_username TEXT NOT NULL DEFAULT '',
			admin_secret TEXT NOT NULL DEFAULT '',
			deployment_mode TEXT NOT NULL DEFAULT '',
			platform TEXT NOT NULL DEFAULT '',
			data_directory TEXT NOT NULL DEFAULT '',
			config_directory TEXT NOT NULL DEFAULT '',
			dependencies TEXT NOT NULL DEFAULT '',
			backup_method TEXT NOT NULL DEFAULT '',
			auto_update TEXT NOT NULL DEFAULT '',
			runbook TEXT NOT NULL DEFAULT '',
			last_verified TEXT NOT NULL DEFAULT '',
			notes TEXT NOT NULL DEFAULT '',
			private_notes TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			environment TEXT NOT NULL DEFAULT '',
			backup_location TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS applications_server_id_idx ON applications(server_id)`,
		mcpAuthorizationSchema,
		mcpServerScopeSchema,
		mcpApplicationScopeSchema,
		`CREATE TABLE IF NOT EXISTS server_access_methods (
			id TEXT PRIMARY KEY,
			server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
			protocol TEXT NOT NULL DEFAULT 'SSH',
			auth_mode TEXT NOT NULL DEFAULT '',
			host TEXT NOT NULL DEFAULT '',
			port TEXT NOT NULL DEFAULT '',
			username TEXT NOT NULL DEFAULT '',
			domain TEXT NOT NULL DEFAULT '',
			enabled INTEGER NOT NULL DEFAULT 1,
			is_primary INTEGER NOT NULL DEFAULT 0,
			is_private INTEGER NOT NULL DEFAULT 0,
			password TEXT NOT NULL DEFAULT '',
			public_key TEXT NOT NULL DEFAULT '',
			private_key TEXT NOT NULL DEFAULT '',
			key_passphrase TEXT NOT NULL DEFAULT '',
			last_verified TEXT NOT NULL DEFAULT '',
			notes TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			address_mode TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS server_access_methods_server_id_idx ON server_access_methods(server_id)`,
		webView2ReminderSchema,
		strings.Replace(workspaceMetadataSchema, "CREATE TABLE", "CREATE TABLE IF NOT EXISTS", 1),
		`INSERT OR IGNORE INTO workspace_metadata (singleton, description) VALUES (1, '')`,
	}

	statements = append(statements, resourceSchema...)

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin database initialization: %w", err)
	}
	defer tx.Rollback()
	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("initialize SQLite schema: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", schemaVersion)); err != nil {
		return fmt.Errorf("set SQLite schema version: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit SQLite schema: %w", err)
	}
	return nil
}

func newID(prefix string) (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generate identifier: %w", err)
	}
	return prefix + "_" + hex.EncodeToString(bytes), nil
}

func utcNow() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func (s *Store) ListServers(ctx context.Context, search, status string) ([]Server, error) {
	const query = `SELECT ` + serverColumns + ` FROM servers
		WHERE (? = '' OR status = ?)
		AND (? = '' OR lower(name_en || ' ' || name_zh || ' ' || id || ' ' || purpose || ' ' || provider || ' ' || region || ' ' || rack_position || ' ' || serial_number || ' ' || mac_address || ' ' || purchase_warranty_info || ' ' || public_ipv4 || ' ' || public_ipv6 || ' ' || private_ip || ' ' || cpu_model) LIKE '%' || lower(?) || '%'
			OR lower(environment) LIKE '%' || lower(?) || '%'
			OR id IN (SELECT server_id FROM resource_tags WHERE lower(tag) LIKE '%' || lower(?) || '%')
			OR id IN (SELECT server_id FROM resource_references WHERE lower(label || ' ' || path) LIKE '%' || lower(?) || '%')
			OR id IN (SELECT server_id FROM server_access_methods WHERE lower(protocol || ' ' || auth_mode || ' ' || host || ' ' || port) LIKE '%' || lower(?) || '%'))
		ORDER BY name_en COLLATE NOCASE, id`
	rows, err := s.DB.QueryContext(ctx, query, status, status, search, search, search, search, search, search)
	if err != nil {
		return nil, fmt.Errorf("list servers: %w", err)
	}
	defer rows.Close()
	servers := make([]Server, 0)
	for rows.Next() {
		server, err := scanServer(rows)
		if err != nil {
			return nil, fmt.Errorf("read server: %w", err)
		}
		server.AccessMethods, err = s.listServerAccessMethods(ctx, server.ID)
		if err != nil {
			return nil, err
		}
		server.Tags, server.References, server.WriterActive, err = s.resourceDetails(ctx, "servers", server.ID)
		if err != nil {
			return nil, err
		}
		servers = append(servers, server)
	}
	return servers, rows.Err()
}

// ListServersByAccessQuery finds servers by an identity or address that is safe
// to use for a credential lookup. It deliberately excludes purpose and notes.
func (s *Store) ListServersByAccessQuery(ctx context.Context, query string) ([]Server, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []Server{}, nil
	}
	address, _ := netip.ParseAddr(query)
	servers, err := s.ListServers(ctx, "", "")
	if err != nil {
		return nil, err
	}
	matches := make([]Server, 0)
	for _, server := range servers {
		if strings.EqualFold(server.NameEn, query) || strings.EqualFold(server.NameZh, query) || strings.EqualFold(server.ID, query) ||
			(address.IsValid() && serverHasIP(server, address)) {
			matches = append(matches, server)
		}
	}
	return matches, nil
}

func serverHasIP(server Server, address netip.Addr) bool {
	fields := []string{server.PublicIPv4, server.PublicIPv6, server.PrivateIP}
	for _, method := range server.AccessMethods {
		if method.Enabled && !method.Private {
			fields = append(fields, effectiveAccessHost(server, method))
		}
	}
	for _, field := range fields {
		// Imported address fields can contain labels and several addresses on separate lines.
		tokens := strings.FieldsFunc(field, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune(".:%-_", r)
		})
		for _, token := range tokens {
			if candidate, err := netip.ParseAddr(token); err == nil && candidate == address {
				return true
			}
		}
	}
	return false
}

func (s *Store) GetServer(ctx context.Context, id string) (Server, error) {
	server, err := scanServer(s.DB.QueryRowContext(ctx, `SELECT `+serverColumns+` FROM servers WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Server{}, ErrNotFound
	}
	if err != nil {
		return Server{}, fmt.Errorf("get server: %w", err)
	}
	server.AccessMethods, err = s.listServerAccessMethods(ctx, server.ID)
	if err != nil {
		return Server{}, err
	}
	server.Tags, server.References, server.WriterActive, err = s.resourceDetails(ctx, "servers", server.ID)
	return server, err
}

func (s *Store) listServerAccessMethods(ctx context.Context, serverID string) ([]ServerAccessMethod, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, server_id, protocol, auth_mode, address_mode, host, port, username, domain,
		enabled, is_primary, is_private, password, public_key, private_key, key_passphrase, last_verified, notes, created_at, updated_at
		FROM server_access_methods WHERE server_id = ? ORDER BY is_primary DESC, protocol COLLATE NOCASE, id`, serverID)
	if err != nil {
		return nil, fmt.Errorf("list server access methods: %w", err)
	}
	defer rows.Close()
	methods := make([]ServerAccessMethod, 0)
	for rows.Next() {
		var method ServerAccessMethod
		var enabled, primary, private int
		if err := rows.Scan(&method.ID, &method.ServerID, &method.Protocol, &method.AuthMode, &method.AddressMode, &method.Host, &method.Port,
			&method.Username, &method.Domain, &enabled, &primary, &private, &method.Password, &method.PublicKey,
			&method.PrivateKey, &method.KeyPassphrase, &method.LastVerified, &method.Notes,
			&method.CreatedAt, &method.UpdatedAt); err != nil {
			return nil, fmt.Errorf("read server access method: %w", err)
		}
		method.Enabled = enabled != 0
		method.Primary = primary != 0
		method.Private = private != 0
		methods = append(methods, method)
	}
	return methods, rows.Err()
}

func (s *Store) ListServerAccessMethods(ctx context.Context, serverID string) ([]ServerAccessMethod, error) {
	if _, err := s.GetServer(ctx, serverID); err != nil {
		return nil, err
	}
	return s.listServerAccessMethods(ctx, serverID)
}

func (s *Store) SaveServerAccessMethod(ctx context.Context, method ServerAccessMethod) (ServerAccessMethod, error) {
	if _, err := s.GetServer(ctx, method.ServerID); err != nil {
		return ServerAccessMethod{}, err
	}
	tx, err := beginRecordWrite(ctx, s.DB, "servers", method.ServerID)
	if err != nil {
		return ServerAccessMethod{}, err
	}
	defer tx.Rollback()
	method.Protocol = strings.TrimSpace(method.Protocol)
	if method.Protocol == "" {
		return ServerAccessMethod{}, errors.New("访问方式协议不能为空")
	}
	method.AuthMode = strings.TrimSpace(method.AuthMode)
	method.AddressMode, err = normalizeAddressMode(method.AddressMode, method.Host)
	if err != nil {
		return ServerAccessMethod{}, err
	}
	if method.Protocol == "SSH" {
		if method.AuthMode == "" {
			method.AuthMode = "password"
		}
		if method.AuthMode != "password" && method.AuthMode != "key" && method.AuthMode != "password_and_key" {
			return ServerAccessMethod{}, errors.New("访问方式认证方式无效")
		}
	} else {
		method.AuthMode = ""
	}
	if method.ID == "" {
		id, err := newID("access")
		if err != nil {
			return ServerAccessMethod{}, err
		}
		method.ID = id
	} else {
		var exists int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM server_access_methods WHERE id = ? AND server_id = ?`, method.ID, method.ServerID).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return ServerAccessMethod{}, ErrNotFound
		}
		if err != nil {
			return ServerAccessMethod{}, err
		}
	}
	var createdAt string
	_ = tx.QueryRowContext(ctx, `SELECT created_at FROM server_access_methods WHERE id = ?`, method.ID).Scan(&createdAt)
	if createdAt == "" {
		createdAt = utcNow()
	}
	method.CreatedAt = createdAt
	method.UpdatedAt = utcNow()
	_, err = tx.ExecContext(ctx, `INSERT INTO server_access_methods
		(id, server_id, protocol, auth_mode, address_mode, host, port, username, domain, enabled, is_primary, is_private,
		password, public_key, private_key, key_passphrase, last_verified, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET server_id=excluded.server_id, protocol=excluded.protocol,
		auth_mode=excluded.auth_mode, address_mode=excluded.address_mode, host=excluded.host, port=excluded.port, username=excluded.username,
		domain=excluded.domain, enabled=excluded.enabled, is_primary=excluded.is_primary, is_private=excluded.is_private,
		password=excluded.password, public_key=excluded.public_key, private_key=excluded.private_key,
		key_passphrase=excluded.key_passphrase,
		last_verified=excluded.last_verified, notes=excluded.notes, updated_at=excluded.updated_at`,
		method.ID, method.ServerID, method.Protocol, method.AuthMode, method.AddressMode, method.Host, method.Port, method.Username,
		method.Domain, boolInt(method.Enabled), boolInt(method.Primary), boolInt(method.Private), method.Password, method.PublicKey,
		method.PrivateKey, method.KeyPassphrase, method.LastVerified, method.Notes, method.CreatedAt, method.UpdatedAt)
	if err != nil {
		return ServerAccessMethod{}, fmt.Errorf("save server access method: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return ServerAccessMethod{}, err
	}
	methods, err := s.listServerAccessMethods(ctx, method.ServerID)
	if err != nil {
		return ServerAccessMethod{}, err
	}
	for _, saved := range methods {
		if saved.ID == method.ID {
			return saved, nil
		}
	}
	return ServerAccessMethod{}, ErrNotFound
}

func (s *Store) DeleteServerAccessMethod(ctx context.Context, serverID, methodID string) error {
	tx, err := beginRecordWrite(ctx, s.DB, "servers", serverID)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `DELETE FROM server_access_methods WHERE id = ? AND server_id = ?`, methodID, serverID)
	if err != nil {
		return fmt.Errorf("delete server access method: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check access method deletion: %w", err)
	}
	if count == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

const serverColumns = `id, name_en, name_zh, status, type, purpose, primary_ip_type, public_ipv4, public_ipv6, private_ip, COALESCE(host_server_id, ''),
	provider, region, rack_position, owner, serial_number, mac_address, purchase_warranty_info, operating_system, os_version, cpu, cpu_model, memory_mb, disk_gb,
	backup_location, last_verified, notes, private_notes,
	created_at, updated_at, environment`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanServer(row rowScanner) (Server, error) {
	var server Server
	err := row.Scan(
		&server.ID, &server.NameEn, &server.NameZh, &server.Status, &server.Type, &server.Purpose, &server.PrimaryIPType,
		&server.PublicIPv4, &server.PublicIPv6, &server.PrivateIP, &server.HostServerID,
		&server.Provider, &server.Region, &server.RackPosition, &server.Owner,
		&server.SerialNumber, &server.MACAddress, &server.PurchaseWarrantyInfo, &server.OperatingSystem, &server.OSVersion,
		&server.CPU, &server.CPUModel, &server.MemoryMB, &server.DiskGB, &server.BackupLocation, &server.LastVerified,
		&server.Notes, &server.PrivateNotes, &server.CreatedAt, &server.UpdatedAt, &server.Environment,
	)
	return server, err
}

func (s *Store) SaveServer(ctx context.Context, server Server) (Server, error) {
	var err error
	server.PrimaryIPType, err = normalizePrimaryIPType(server.PrimaryIPType)
	if err != nil {
		return Server{}, err
	}
	server.NameEn = strings.TrimSpace(server.NameEn)
	server.NameZh = strings.TrimSpace(server.NameZh)
	if server.NameEn == "" || server.NameZh == "" {
		return Server{}, errors.New("服务器英文名和中文名均不能为空")
	}
	if server.ID == "" {
		id, err := newID("srv")
		if err != nil {
			return Server{}, err
		}
		server.ID = id
	}
	if server.Status == "" {
		server.Status = "在用"
	}
	var createdAt string
	_ = s.DB.QueryRowContext(ctx, `SELECT created_at FROM servers WHERE id = ?`, server.ID).Scan(&createdAt)
	if createdAt == "" {
		createdAt = utcNow()
	}
	server.CreatedAt = createdAt
	server.UpdatedAt = utcNow()
	tx, err := beginRecordWrite(ctx, s.DB, "servers", server.ID)
	if err != nil {
		return Server{}, fmt.Errorf("begin save server: %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO servers (
		id, name_en, name_zh, status, type, purpose, primary_ip_type, public_ipv4, public_ipv6, private_ip, host_server_id,
		provider, region, rack_position, owner, serial_number, mac_address, purchase_warranty_info, operating_system, os_version, cpu, cpu_model, memory_mb, disk_gb,
		backup_location, last_verified, notes, private_notes,
		created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''),
		?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		name_en=excluded.name_en, name_zh=excluded.name_zh,
		status=excluded.status, type=excluded.type, purpose=excluded.purpose,
		primary_ip_type=excluded.primary_ip_type,
		public_ipv4=excluded.public_ipv4, public_ipv6=excluded.public_ipv6, private_ip=excluded.private_ip,
		host_server_id=excluded.host_server_id, provider=excluded.provider, region=excluded.region, rack_position=excluded.rack_position, owner=excluded.owner,
		serial_number=excluded.serial_number, mac_address=excluded.mac_address, purchase_warranty_info=excluded.purchase_warranty_info,
		operating_system=excluded.operating_system, os_version=excluded.os_version, cpu=excluded.cpu, cpu_model=excluded.cpu_model,
		memory_mb=excluded.memory_mb, disk_gb=excluded.disk_gb,
		backup_location=excluded.backup_location,
		last_verified=excluded.last_verified, notes=excluded.notes, private_notes=excluded.private_notes, updated_at=excluded.updated_at`,
		server.ID, server.NameEn, server.NameZh, server.Status, server.Type, server.Purpose, server.PrimaryIPType,
		server.PublicIPv4, server.PublicIPv6, server.PrivateIP, server.HostServerID,
		server.Provider, server.Region, server.RackPosition, server.Owner, server.SerialNumber, server.MACAddress, server.PurchaseWarrantyInfo,
		server.OperatingSystem, server.OSVersion,
		server.CPU, server.CPUModel, server.MemoryMB, server.DiskGB,
		server.BackupLocation, server.LastVerified, server.Notes, server.PrivateNotes, server.CreatedAt, server.UpdatedAt,
	)
	if err != nil {
		_ = tx.Rollback()
		return Server{}, fmt.Errorf("save server: %w", err)
	}
	if server.AccessMethods != nil {
		if err := replaceServerAccessMethodsTx(ctx, tx, server.ID, server.AccessMethods); err != nil {
			_ = tx.Rollback()
			return Server{}, err
		}
	}
	if err := saveResourceDetails(ctx, tx, "servers", server.ID, server.Environment, server.Tags, server.References); err != nil {
		tx.Rollback()
		return Server{}, err
	}
	if err := tx.Commit(); err != nil {
		return Server{}, fmt.Errorf("commit server: %w", err)
	}
	return s.GetServer(ctx, server.ID)
}

func replaceServerAccessMethodsTx(ctx context.Context, tx *sql.Tx, serverID string, methods []ServerAccessMethod) error {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM server_access_methods WHERE server_id = ?`, serverID)
	if err != nil {
		return fmt.Errorf("read existing access method IDs: %w", err)
	}
	existingIDs := make(map[string]struct{})
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fmt.Errorf("read existing access method ID: %w", err)
		}
		existingIDs[id] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate existing access method IDs: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close existing access method IDs: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM server_access_methods WHERE server_id = ?`, serverID); err != nil {
		return fmt.Errorf("replace server access methods: %w", err)
	}
	for _, method := range methods {
		if strings.TrimSpace(method.Protocol) == "" {
			method.Protocol = "Other"
		}
		method.AuthMode = strings.TrimSpace(method.AuthMode)
		var err error
		method.AddressMode, err = normalizeAddressMode(method.AddressMode, method.Host)
		if err != nil {
			return err
		}
		if method.Protocol == "SSH" && method.AuthMode == "" {
			switch {
			case method.PrivateKey != "" && method.Password != "":
				method.AuthMode = "password_and_key"
			case method.PrivateKey != "":
				method.AuthMode = "key"
			default:
				method.AuthMode = "password"
			}
		}
		if method.Protocol != "SSH" {
			method.AuthMode = ""
		}
		if _, exists := existingIDs[method.ID]; !exists {
			id, err := newID("access")
			if err != nil {
				return err
			}
			method.ID = id
		}
		now := utcNow()
		if method.CreatedAt != "" {
			now = method.CreatedAt
		}
		if method.UpdatedAt == "" {
			method.UpdatedAt = utcNow()
		}
		enabled, primary := 0, 0
		if method.Enabled {
			enabled = 1
		}
		if method.Primary {
			primary = 1
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO server_access_methods
			(id, server_id, protocol, auth_mode, address_mode, host, port, username, domain, enabled, is_primary, is_private,
			password, public_key, private_key, key_passphrase, last_verified, notes, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, method.ID, serverID,
			method.Protocol, method.AuthMode, method.AddressMode, method.Host, method.Port, method.Username, method.Domain,
			enabled, primary, boolInt(method.Private), method.Password, method.PublicKey, method.PrivateKey, method.KeyPassphrase,
			method.LastVerified, method.Notes, now, method.UpdatedAt)
		if err != nil {
			return fmt.Errorf("save server access method: %w", err)
		}
	}
	return nil
}

func (s *Store) DeleteServer(ctx context.Context, id string) error {
	tx, err := beginRecordWrite(ctx, s.DB, "servers", id)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `DELETE FROM servers WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete server: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check server deletion: %w", err)
	}
	if count == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

func (s *Store) ListApplications(ctx context.Context, search, serverID string) ([]Application, error) {
	const query = `SELECT ` + applicationColumns + `, COALESCE(servers.name_en, ''), COALESCE(servers.name_zh, '')
		FROM applications LEFT JOIN servers ON servers.id = applications.server_id
		WHERE (? = '' OR applications.server_id = ?)
		AND (? = '' OR lower(applications.name || ' ' || applications.id || ' ' || applications.purpose || ' ' || applications.url || ' ' || applications.environment || ' ' || COALESCE(servers.name_en, '') || ' ' || COALESCE(servers.name_zh, '')) LIKE '%' || lower(?) || '%'
			OR applications.id IN (SELECT application_id FROM resource_tags WHERE lower(tag) LIKE '%' || lower(?) || '%')
			OR applications.id IN (SELECT application_id FROM resource_references WHERE lower(label || ' ' || path) LIKE '%' || lower(?) || '%'))
		ORDER BY applications.name COLLATE NOCASE, applications.id`
	rows, err := s.DB.QueryContext(ctx, query, serverID, serverID, search, search, search, search)
	if err != nil {
		return nil, fmt.Errorf("list applications: %w", err)
	}
	defer rows.Close()
	applications := make([]Application, 0)
	for rows.Next() {
		application, err := scanApplication(rows)
		if err != nil {
			return nil, fmt.Errorf("read application: %w", err)
		}
		application.Tags, application.References, application.WriterActive, err = s.resourceDetails(ctx, "applications", application.ID)
		if err != nil {
			return nil, err
		}
		applications = append(applications, application)
	}
	return applications, rows.Err()
}

func (s *Store) GetApplication(ctx context.Context, id string) (Application, error) {
	application, err := scanApplication(s.DB.QueryRowContext(ctx, `SELECT `+applicationColumns+`, COALESCE(servers.name_en, ''), COALESCE(servers.name_zh, '')
		FROM applications LEFT JOIN servers ON servers.id = applications.server_id WHERE applications.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Application{}, ErrNotFound
	}
	if err != nil {
		return Application{}, fmt.Errorf("get application: %w", err)
	}
	application.Tags, application.References, application.WriterActive, err = s.resourceDetails(ctx, "applications", application.ID)
	return application, err
}

const applicationColumns = `applications.id, applications.name, applications.status, applications.purpose,
	COALESCE(applications.server_id, ''), applications.url, applications.port, applications.admin_username,
	applications.admin_secret, applications.deployment_mode, applications.platform, applications.data_directory,
	applications.config_directory, applications.dependencies, applications.backup_method, applications.auto_update,
	applications.runbook, applications.last_verified, applications.notes, applications.private_notes, applications.created_at, applications.updated_at, applications.environment, applications.backup_location`

func scanApplication(row rowScanner) (Application, error) {
	var application Application
	err := row.Scan(
		&application.ID, &application.Name, &application.Status, &application.Purpose, &application.ServerID,
		&application.URL, &application.Port, &application.AdminUsername, &application.AdminSecret,
		&application.DeploymentMode, &application.Platform, &application.DataDirectory,
		&application.ConfigDirectory, &application.Dependencies, &application.BackupMethod,
		&application.AutoUpdate, &application.Runbook, &application.LastVerified, &application.Notes, &application.PrivateNotes,
		&application.CreatedAt, &application.UpdatedAt, &application.Environment, &application.BackupLocation, &application.ServerNameEn, &application.ServerNameZh,
	)
	return application, err
}

func (s *Store) SaveApplication(ctx context.Context, application Application) (Application, error) {
	application.Name = strings.TrimSpace(application.Name)
	if application.Name == "" {
		return Application{}, errors.New("应用名称不能为空")
	}
	if application.ID == "" {
		id, err := newID("app")
		if err != nil {
			return Application{}, err
		}
		application.ID = id
	}
	var createdAt string
	_ = s.DB.QueryRowContext(ctx, `SELECT created_at FROM applications WHERE id = ?`, application.ID).Scan(&createdAt)
	if createdAt == "" {
		createdAt = utcNow()
	}
	application.CreatedAt = createdAt
	application.UpdatedAt = utcNow()
	tx, err := beginRecordWrite(ctx, s.DB, "applications", application.ID)
	if err != nil {
		return Application{}, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO applications (
		id, name, status, purpose, server_id, url, port, admin_username, admin_secret,
		deployment_mode, platform, data_directory, config_directory, dependencies, backup_method,
		auto_update, runbook, last_verified, notes, private_notes, created_at, updated_at
	) VALUES (?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		name=excluded.name, status=excluded.status, purpose=excluded.purpose, server_id=excluded.server_id,
		url=excluded.url, port=excluded.port, admin_username=excluded.admin_username,
		admin_secret=excluded.admin_secret, deployment_mode=excluded.deployment_mode,
		platform=excluded.platform, data_directory=excluded.data_directory, config_directory=excluded.config_directory,
		dependencies=excluded.dependencies, backup_method=excluded.backup_method,
		auto_update=excluded.auto_update, runbook=excluded.runbook, last_verified=excluded.last_verified,
		notes=excluded.notes, private_notes=excluded.private_notes, updated_at=excluded.updated_at`,
		application.ID, application.Name, application.Status, application.Purpose, application.ServerID,
		application.URL, application.Port, application.AdminUsername, application.AdminSecret,
		application.DeploymentMode, application.Platform, application.DataDirectory,
		application.ConfigDirectory, application.Dependencies, application.BackupMethod,
		application.AutoUpdate, application.Runbook, application.LastVerified, application.Notes, application.PrivateNotes,
		application.CreatedAt, application.UpdatedAt,
	)
	if err != nil {
		return Application{}, fmt.Errorf("save application: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE applications SET backup_location = ? WHERE id = ?", application.BackupLocation, application.ID); err != nil {
		return Application{}, err
	}
	if err := saveResourceDetails(ctx, tx, "applications", application.ID, application.Environment, application.Tags, application.References); err != nil {
		return Application{}, err
	}
	if err := tx.Commit(); err != nil {
		return Application{}, err
	}
	return s.GetApplication(ctx, application.ID)
}

func (s *Store) DeleteApplication(ctx context.Context, id string) error {
	tx, err := beginRecordWrite(ctx, s.DB, "applications", id)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `DELETE FROM applications WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete application: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check application deletion: %w", err)
	}
	if count == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

func (s *Store) CreateBackup(ctx context.Context, kind string) (Backup, error) {
	if kind != "daily" && kind != "manual" {
		return Backup{}, errors.New("unsupported backup type")
	}
	if kind == "daily" {
		prefix := "daily-" + time.Now().UTC().Format("20060102")
		if entries, err := os.ReadDir(s.BackupDir); err == nil {
			for _, entry := range entries {
				if entry.IsDir() || !strings.HasPrefix(entry.Name(), prefix) || !strings.HasSuffix(entry.Name(), ".sqlite") {
					continue
				}
				path := filepath.Join(s.BackupDir, entry.Name())
				if err := checkSQLiteFile(ctx, path); err == nil {
					return backupMetadata(path, kind)
				}
			}
		}
	}
	var nonce [4]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return Backup{}, fmt.Errorf("create backup name: %w", err)
	}
	stamp := time.Now().UTC().Format("20060102-150405")
	name := fmt.Sprintf("%s-%s-%x.sqlite", kind, stamp, nonce[:])
	finalPath := filepath.Join(s.BackupDir, name)
	temporaryPath := filepath.Join(s.BackupDir, ".creating-"+name)
	_ = os.Remove(temporaryPath)
	quotedPath := strings.ReplaceAll(filepath.ToSlash(temporaryPath), "'", "''")
	if _, err := s.DB.ExecContext(ctx, "VACUUM INTO '"+quotedPath+"'"); err != nil {
		return Backup{}, fmt.Errorf("create consistent SQLite backup: %w", err)
	}
	if err := checkSQLiteFile(ctx, temporaryPath); err != nil {
		_ = os.Remove(temporaryPath)
		return Backup{}, fmt.Errorf("verify new SQLite backup: %w", err)
	}
	if err := os.Rename(temporaryPath, finalPath); err != nil {
		_ = os.Remove(temporaryPath)
		return Backup{}, fmt.Errorf("publish SQLite backup: %w", err)
	}
	if kind == "daily" {
		if err := s.pruneDailyBackups(14); err != nil {
			return Backup{}, fmt.Errorf("prune old daily backups: %w", err)
		}
	}
	return backupMetadata(finalPath, kind)
}

func (s *Store) pruneDailyBackups(keep int) error {
	entries, err := os.ReadDir(s.BackupDir)
	if err != nil {
		return err
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), "daily-") && strings.HasSuffix(entry.Name(), ".sqlite") {
			names = append(names, entry.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	if len(names) <= keep {
		return nil
	}
	for _, name := range names[keep:] {
		if err := os.Remove(filepath.Join(s.BackupDir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (s *Store) ListBackups() ([]Backup, error) {
	entries, err := os.ReadDir(s.BackupDir)
	if err != nil {
		return nil, fmt.Errorf("list backups: %w", err)
	}
	backups := make([]Backup, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sqlite") ||
			(!strings.HasPrefix(entry.Name(), "daily-") && !strings.HasPrefix(entry.Name(), "manual-")) {
			continue
		}
		backup, err := backupMetadata(filepath.Join(s.BackupDir, entry.Name()), strings.SplitN(entry.Name(), "-", 2)[0])
		if err == nil {
			backups = append(backups, backup)
		}
	}
	sort.Slice(backups, func(i, j int) bool { return backups[i].Name > backups[j].Name })
	return backups, nil
}

func backupMetadata(path, kind string) (Backup, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Backup{}, err
	}
	return Backup{Name: filepath.Base(path), Size: info.Size(), CreatedAt: info.ModTime().UTC().Format(time.RFC3339), Kind: kind}, nil
}

func integrityCheck(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, `PRAGMA integrity_check`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var results []string
	for rows.Next() {
		var result string
		if err := rows.Scan(&result); err != nil {
			return err
		}
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(results) != 1 || results[0] != "ok" {
		return fmt.Errorf("%s", strings.Join(results, "; "))
	}
	return nil
}

func checkSQLiteFile(ctx context.Context, path string) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", sqliteReadOnlyDSN(path))
	if err != nil {
		return err
	}
	defer db.Close()
	if err := integrityCheck(ctx, db); err != nil {
		return err
	}
	var version int
	if err := db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	if version < 0 || version > schemaVersion {
		return fmt.Errorf("backup schema version %d is unsupported", version)
	}
	return nil
}

var ErrNotFound = errors.New("record not found")
