package main

import (
	"errors"
	"net/netip"
	"strings"
)

type Server struct {
	ID                   string               `json:"id"`
	NameEn               string               `json:"name_en"`
	NameZh               string               `json:"name_zh"`
	Status               string               `json:"status"`
	Type                 string               `json:"type"`
	Purpose              string               `json:"purpose"`
	Environment          string               `json:"environment"`
	Tags                 []string             `json:"tags"`
	PrimaryIPType        string               `json:"primary_ip_type"`
	PublicIPv4           string               `json:"public_ipv4"`
	PublicIPv6           string               `json:"public_ipv6"`
	PrivateIP            string               `json:"private_ip"`
	AccessMethods        []ServerAccessMethod `json:"access_methods,omitempty"`
	HostServerID         string               `json:"host_server_id"`
	Provider             string               `json:"provider"`
	Region               string               `json:"region"`
	RackPosition         string               `json:"rack_position"`
	Owner                string               `json:"owner"`
	SerialNumber         string               `json:"serial_number"`
	MACAddress           string               `json:"mac_address"`
	PurchaseWarrantyInfo string               `json:"purchase_warranty_info"`
	OperatingSystem      string               `json:"operating_system"`
	OSVersion            string               `json:"os_version"`
	CPU                  string               `json:"cpu"`
	CPUModel             string               `json:"cpu_model"`
	MemoryMB             string               `json:"memory_mb"`
	DiskGB               string               `json:"disk_gb"`
	BackupLocation       string               `json:"backup_location"`
	LastVerified         string               `json:"last_verified"`
	Notes                string               `json:"notes"`
	PrivateNotes         string               `json:"private_notes"`
	CreatedAt            string               `json:"created_at"`
	UpdatedAt            string               `json:"updated_at"`
	References           []ResourceReference  `json:"references"`
	WriterActive         bool                 `json:"writer_active"`
}

func (s Server) PrimaryIP() string {
	for _, candidate := range []struct{ kind, value string }{
		{s.PrimaryIPType, map[string]string{"ipv4": s.PublicIPv4, "ipv6": s.PublicIPv6, "private": s.PrivateIP}[s.PrimaryIPType]},
	} {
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
	case "ipv4":
		return "ipv4", nil
	case "ipv6":
		return "ipv6", nil
	case "private", "内网ip", "内网 ip":
		return "private", nil
	default:
		return "", errors.New("Primary IP type must be ipv4, ipv6 or private")
	}
}

func normalizeAddressMode(mode, host string) (string, error) {
	switch strings.TrimSpace(mode) {
	case "primary", "custom":
		return strings.TrimSpace(mode), nil
	default:
		return "", errors.New("Connection address source must be primary or custom")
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
	Private       bool   `json:"is_private"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

func (s Server) withoutSecrets() Server {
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
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	Status          string              `json:"status"`
	Purpose         string              `json:"purpose"`
	Environment     string              `json:"environment"`
	Tags            []string            `json:"tags"`
	ServerID        string              `json:"server_id"`
	ServerNameEn    string              `json:"server_name_en"`
	ServerNameZh    string              `json:"server_name_zh"`
	URL             string              `json:"url"`
	Port            string              `json:"port"`
	AdminUsername   string              `json:"admin_username"`
	AdminSecret     string              `json:"admin_secret"`
	DeploymentMode  string              `json:"deployment_mode"`
	Platform        string              `json:"platform"`
	DataDirectory   string              `json:"data_directory"`
	ConfigDirectory string              `json:"config_directory"`
	Dependencies    string              `json:"dependencies"`
	BackupMethod    string              `json:"backup_method"`
	BackupLocation  string              `json:"backup_location"`
	AutoUpdate      string              `json:"auto_update"`
	Runbook         string              `json:"runbook"`
	LastVerified    string              `json:"last_verified"`
	Notes           string              `json:"notes"`
	PrivateNotes    string              `json:"private_notes"`
	CreatedAt       string              `json:"created_at"`
	UpdatedAt       string              `json:"updated_at"`
	References      []ResourceReference `json:"references"`
	WriterActive    bool                `json:"writer_active"`
}

func (a Application) withoutSecrets() Application {
	a.AdminSecret = ""
	return a
}

type ServerSummary struct {
	ID              string `json:"id"`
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
	OperatingSystem string `json:"operating_system"`
	OSVersion       string `json:"os_version"`
}

type ApplicationSummary struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	Purpose  string `json:"purpose"`
	ServerID string `json:"server_id"`
	URL      string `json:"url"`
	Port     string `json:"port"`
}

type ImportPreview struct {
	Token            string        `json:"token"`
	Servers          []Server      `json:"servers"`
	Applications     []Application `json:"applications"`
	Warnings         []string      `json:"warnings"`
	ServerCount      int           `json:"server_count"`
	ApplicationCount int           `json:"application_count"`
}
