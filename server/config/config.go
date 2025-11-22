package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Version string          `yaml:"version"`
	Server  ServerConfig    `yaml:"server"`
	Network NetworkConfig   `yaml:"network"`
	Security SecurityConfig `yaml:"security"`
	Torrent TorrentConfig   `yaml:"torrent"`
}

type ServerConfig struct {
	DataDir     string `yaml:"data_dir"`
	LogLevel    string `yaml:"log_level"`
	PIDFile     string `yaml:"pid_file"`
}

type NetworkConfig struct {
	Port            int    `yaml:"port"`
	TunnelInterface string `yaml:"tunnel_interface"`
	IPRange         string `yaml:"ip_range"`
	DNS             []string `yaml:"dns"`
}

type SecurityConfig struct {
	CertDir         string `yaml:"cert_dir"`
	CAFile          string `yaml:"ca_file"`
	CertFile        string `yaml:"cert_file"`
	KeyFile         string `yaml:"key_file"`
	UsersDB         string `yaml:"users_db"`
	PasswordAuth    bool   `yaml:"password_auth"`
	RequireCert     bool   `yaml:"require_cert"`
}

type TorrentConfig struct {
	DHTPort         int      `yaml:"dht_port"`
	BootstrapNodes  []string `yaml:"bootstrap_nodes"`
	PeerIDPrefix    string   `yaml:"peer_id_prefix"`
	MaxConnections  int      `yaml:"max_connections"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Set defaults
	if cfg.Version == "" {
		cfg.Version = "0.1.0"
	}

	return &cfg, nil
}

func (c *Config) Save(path string) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

func DefaultConfig() *Config {
	return &Config{
		Version: "0.1.0",
		Server: ServerConfig{
			DataDir:  "/var/lib/torrentvpn",
			LogLevel: "info",
			PIDFile:  "/var/run/torrentvpn.pid",
		},
		Network: NetworkConfig{
			Port:            8443,
			TunnelInterface: "tun0",
			IPRange:         "10.8.0.0/24",
			DNS:             []string{"1.1.1.1", "8.8.8.8"},
		},
		Security: SecurityConfig{
			CertDir:      "/etc/torrentvpn/certs",
			CAFile:       "/etc/torrentvpn/certs/ca.crt",
			CertFile:     "/etc/torrentvpn/certs/server.crt",
			KeyFile:      "/etc/torrentvpn/certs/server.key",
			UsersDB:      "/var/lib/torrentvpn/users.db",
			PasswordAuth: false,
			RequireCert:  true,
		},
		Torrent: TorrentConfig{
			DHTPort: 6881,
			BootstrapNodes: []string{
				"router.bittorrent.com:6881",
				"dht.transmissionbt.com:6881",
			},
			PeerIDPrefix:   "TVPN",
			MaxConnections: 50,
		},
	}
}
