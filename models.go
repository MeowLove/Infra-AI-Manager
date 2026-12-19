package main

import (
	"errors"
	"net/netip"
	"strings"
)

type Server struct {
	ID               string               `json:"id"`
	Name             string               `json:"name"`
	NameEn           string               `json:"name_en"`
	NameZh           string               `json:"name_zh"`
	Status           string               `json:"status"`
	Type             string               `json:"type"`
	Purpose          string               `json:"purpose"`
	PrimaryIPType    string               `json:"primary_ip_type"`
	PublicIPv4       string               `json:"public_ipv4"`
	PublicIPv6       string               `json:"public_ipv6"`
	PrivateIP        string               `json:"private_ip"`
	AccessMethods    []ServerAccessMethod `json:"access_methods,omitempty"`
	HostServerID     string               `json:"host_server_id"`
	Provider         string               `json:"provider"`
	Region           string               `json:"region"`
	Owner            string               `json:"owner"`
	OperatingSystem  string               `json:"operating_system"`
	OSVersion        string               `json:"os_version"`
	CPU              string               `json:"cpu"`
	MemoryMB         string               `json:"memory_mb"`
	DiskGB           string               `json:"disk_gb"`
	SSHPort          string               `json:"ssh_port"`
	LoginMethod      string               `json:"login_method"`
	AdminUsername    string               `json:"admin_username"`
	AdminPassword    string               `json:"admin_password"`
	SSHKeyNotes      string               `json:"ssh_key_notes"`
	SSHPublicKey     string               `json:"ssh_public_key"`
	SSHPrivateKey    string               `json:"ssh_private_key"`
	SSHKeyPassphrase string               `json:"ssh_key_passphrase"`
	BackupLocation   string               `json:"backup_location"`
	LastVerified     string               `json:"last_verified"`
	Notes            string               `json:"notes"`
	CreatedAt        string               `json:"created_at"`
	UpdatedAt        string               `json:"updated_at"`
}

func (s Server) PrimaryIP() string {
	for _, candidate := range []struct{ kind, value string }{
		{"ipv4", s.PublicIPv4}, {"ipv6", s.PublicIPv6}, {"private", s.PrivateIP},
	} {
		if s.PrimaryIPType != "" && s.PrimaryIPType != candidate.kind {
			continue
		}
		value := strings.TrimSpace(candidate.value)
		address, err := netip.ParseAddr(value)
		if err == nil && (candidate.kind == "private" || candidate.kind == "ipv4" && address.Is4() || candidate.kind == "ipv6" && address.Is6()) {
			return value
		}
	}
	return ""
}

func normalizePrimaryIPType(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "":
		return "", nil
	case "ipv4":
		return "ipv4", nil
	case "ipv6":
		return "ipv6", nil
	case "private", "内网ip", "内网 ip":
		return "private", nil
	default:
		return "", errors.New("主要 IP 类型必须是 ipv4、ipv6 或 private")
	}
}

func normalizeAddressMode(mode, host string) (string, error) {
	switch strings.TrimSpace(mode) {
	case "primary", "custom":
		return strings.TrimSpace(mode), nil
	case "":
		if strings.TrimSpace(host) == "" {
			return "primary", nil
		}
		return "custom", nil
	default:
		return "", errors.New("连接地址来源必须是 primary 或 custom")
	}
}

type ServerAccessMethod struct {
	ID            string `json:"id"`
	ServerID      string `json:"server_id"`
	Protocol      string `json:"protocol"`
	AuthMode      string `json:"auth_mode"`
	AddressMode   string `json:"address_mode"`
	Host          string `json:"host"`
	Port          string `json:"port"`
	Username      string `json:"username"`
	Domain        string `json:"domain"`
	Enabled       bool   `json:"enabled"`
	Primary       bool   `json:"primary"`
	Password      string `json:"password"`
	PublicKey     string `json:"public_key"`
	PrivateKey    string `json:"private_key"`
	KeyPassphrase string `json:"key_passphrase"`
	LastVerified  string `json:"last_verified"`
	Notes         string `json:"notes"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

func (s Server) withoutSecrets() Server {
	s.AdminPassword = ""
	s.SSHKeyNotes = ""
	s.SSHPublicKey = ""
	s.SSHPrivateKey = ""
	s.SSHKeyPassphrase = ""
	for index := range s.AccessMethods {
		s.AccessMethods[index] = s.AccessMethods[index].withoutSecrets()
	}
	return s
}

func (a ServerAccessMethod) withoutSecrets() ServerAccessMethod {
	a.Password = ""
	a.PublicKey = ""
	a.PrivateKey = ""
	a.KeyPassphrase = ""
	return a
}

type Application struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Status          string `json:"status"`
	Purpose         string `json:"purpose"`
	ServerID        string `json:"server_id"`
	ServerName      string `json:"server_name"`
	ServerNameEn    string `json:"server_name_en"`
	ServerNameZh    string `json:"server_name_zh"`
	URL             string `json:"url"`
	Port            string `json:"port"`
	AdminUsername   string `json:"admin_username"`
	AdminSecret     string `json:"admin_secret"`
	DeploymentMode  string `json:"deployment_mode"`
	Platform        string `json:"platform"`
	DataDirectory   string `json:"data_directory"`
	ConfigDirectory string `json:"config_directory"`
	Dependencies    string `json:"dependencies"`
	BackupMethod    string `json:"backup_method"`
	AutoUpdate      string `json:"auto_update"`
	Runbook         string `json:"runbook"`
	LastVerified    string `json:"last_verified"`
	Notes           string `json:"notes"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

func (a Application) withoutSecrets() Application {
	a.AdminSecret = ""
	return a
}

type ServerSummary struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	NameEn          string `json:"name_en"`
	NameZh          string `json:"name_zh"`
	Status          string `json:"status"`
	Type            string `json:"type"`
	Purpose         string `json:"purpose"`
	PrimaryIPType   string `json:"primary_ip_type"`
	PublicIPv4      string `json:"public_ipv4"`
	PublicIPv6      string `json:"public_ipv6"`
	PrivateIP       string `json:"private_ip"`
	Provider        string `json:"provider"`
	Region          string `json:"region"`
	SSHPort         string `json:"ssh_port"`
	OperatingSystem string `json:"operating_system"`
	OSVersion       string `json:"os_version"`
}

type ApplicationSummary struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Purpose    string `json:"purpose"`
	ServerID   string `json:"server_id"`
	ServerName string `json:"server_name"`
	URL        string `json:"url"`
	Port       string `json:"port"`
}

type ImportPreview struct {
	Token            string        `json:"token"`
	Servers          []Server      `json:"servers"`
	Applications     []Application `json:"applications"`
	Warnings         []string      `json:"warnings"`
	ServerCount      int           `json:"server_count"`
	ApplicationCount int           `json:"application_count"`
}
