package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Host          string `yaml:"host" json:"host"`
	Port          int    `yaml:"port" json:"port"`
	MusicPath     string `yaml:"music_path" json:"music_path"`
	DatabasePath  string `yaml:"database_path" json:"database_path"`
	Token         string `yaml:"token" json:"token"`
	ScanOnStartup bool   `yaml:"scan_on_startup" json:"scan_on_startup"`
}

func Default() Config {
	return Config{
		Host:          "0.0.0.0",
		Port:          8080,
		MusicPath:     "./music",
		DatabasePath:  "./data/servlab.db",
		ScanOnStartup: true,
	}
}

func Load(path string) (Config, error) {
	cfg := Default()
	if strings.TrimSpace(path) == "" {
		return cfg, fmt.Errorf("config path is required")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	c.Host = strings.TrimSpace(c.Host)
	c.MusicPath = strings.TrimSpace(c.MusicPath)
	c.DatabasePath = strings.TrimSpace(c.DatabasePath)
	c.Token = strings.TrimSpace(c.Token)

	if c.Host == "" {
		c.Host = "0.0.0.0"
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	if c.MusicPath == "" {
		return fmt.Errorf("music_path is required")
	}
	if c.DatabasePath == "" {
		return fmt.Errorf("database_path is required")
	}
	if c.Token == "" {
		return fmt.Errorf("token is required")
	}
	return nil
}

func (c Config) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func (c Config) AbsoluteMusicPath() (string, error) {
	return filepath.Abs(c.MusicPath)
}
