package main

type Server struct {
	ID               string               `json:"id"`
	Name             string               `json:"name"`
	Status           string               `json:"status"`
	Type             string               `json:"type"`
	Purpose          string               `json:"purpose"`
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

type ServerAccessMethod struct {
	ID            string `json:"id"`
	ServerID      string `json:"server_id"`
	Protocol      string `json:"protocol"`
	AuthMode      string `json:"auth_mode"`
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
	Status          string `json:"status"`
	Type            string `json:"type"`
	Purpose         string `json:"purpose"`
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
