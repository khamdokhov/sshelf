package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const version = "1"

// Connection represents one SSH connection.
type Connection struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	User         string `json:"user"`
	Host         string `json:"host"`
	Port         int    `json:"port"`
	IdentityFile string `json:"identity_file,omitempty"`
	Password     string `json:"password,omitempty"`
	Description  string `json:"description,omitempty"`
	Shortcut     string `json:"shortcut,omitempty"`
}

// Config is the root config file.
type Config struct {
	Version     string       `json:"version"`
	Connections []Connection `json:"connections"`
}

// Path returns the config directory and file path.
// On macOS and Linux: ~/.config/sshelf/connections.json
// On Windows: %AppData%/sshelf/connections.json
func Path() (dir, file string, err error) {
	if runtime.GOOS == "windows" {
		dir, err = os.UserConfigDir()
		if err != nil {
			return "", "", fmt.Errorf("config dir: %w", err)
		}
		dir = filepath.Join(dir, "sshelf")
	} else {
		var home string
		home, err = os.UserHomeDir()
		if err != nil {
			return "", "", fmt.Errorf("home dir: %w", err)
		}
		dir = filepath.Join(home, ".config", "sshelf")
	}
	file = filepath.Join(dir, "connections.json")
	return dir, file, nil
}

// Load reads config from disk. Returns empty config if file does not exist.
func Load() (*Config, error) {
	_, path, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{Version: version, Connections: nil}, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if c.Connections == nil {
		c.Connections = []Connection{}
	}
	return &c, nil
}

// Save writes config to disk. Creates config dir if needed.
func Save(c *Config) error {
	dir, path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// NewID returns a short id for a new connection.
func NewID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
