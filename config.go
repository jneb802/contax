package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

type Config struct {
	URL             string `toml:"url"`
	Username        string `toml:"username"`
	Password        string `toml:"password"`
	PasswordCmd     string `toml:"password_cmd"`
	AddressbookPath string `toml:"addressbook_path"`
}

func LoadConfig() (*Config, error) {
	cfg := &Config{}

	// Load from config file
	configDir, err := os.UserConfigDir()
	if err == nil {
		configPath := filepath.Join(configDir, "contax", "config.toml")
		if _, err := os.Stat(configPath); err == nil {
			if _, err := toml.DecodeFile(configPath, cfg); err != nil {
				return nil, fmt.Errorf("parsing config file: %w", err)
			}
		}
	}

	// Env vars override config file
	if v := os.Getenv("CONTAX_URL"); v != "" {
		cfg.URL = v
	}
	if v := os.Getenv("CONTAX_USERNAME"); v != "" {
		cfg.Username = v
	}
	if v := os.Getenv("CONTAX_PASSWORD"); v != "" {
		cfg.Password = v
	}
	if v := os.Getenv("CONTAX_PASSWORD_CMD"); v != "" {
		cfg.PasswordCmd = v
	}
	if v := os.Getenv("CONTAX_ADDRESSBOOK_PATH"); v != "" {
		cfg.AddressbookPath = v
	}

	// Resolve password from command if not set directly
	if cfg.Password == "" && cfg.PasswordCmd != "" {
		pass, err := runPasswordCmd(cfg.PasswordCmd)
		if err != nil {
			return nil, fmt.Errorf("running password_cmd: %w", err)
		}
		cfg.Password = pass
	}

	// Validate required fields
	if cfg.URL == "" {
		return nil, fmt.Errorf("url is required (set in config file or CONTAX_URL)")
	}
	if cfg.Username == "" {
		return nil, fmt.Errorf("username is required (set in config file or CONTAX_USERNAME)")
	}
	if cfg.Password == "" {
		return nil, fmt.Errorf("password is required (set password, password_cmd, or CONTAX_PASSWORD)")
	}

	return cfg, nil
}

func runPasswordCmd(cmd string) (string, error) {
	if cmd == "" {
		return "", fmt.Errorf("empty password_cmd")
	}
	out, err := exec.Command("sh", "-c", cmd).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
