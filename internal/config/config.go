// Package config handles loading and managing snoop configuration.
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds all configuration values for snoop.
type Config struct {
	Host         string   `yaml:"host"`
	Port         int      `yaml:"port"`
	Output       string   `yaml:"output"`
	SaveFile     string   `yaml:"save_file"`
	NoColor      bool     `yaml:"no_color"`
	MaxBody      int64    `yaml:"max_body"`
	IgnorePaths  []string `yaml:"ignore_paths"`
	ResponseCode int      `yaml:"response_code"`
	ResponseBody string   `yaml:"response_body"`
	CORS         bool     `yaml:"cors"`
}

// Default returns a Config populated with default values.
func Default() *Config {
	return &Config{
		Host:         "127.0.0.1",
		Port:         9000,
		Output:       "pretty",
		MaxBody:      2048,
		ResponseCode: 200,
	}
}

// Load reads a YAML config file from path and merges it with defaults.
func Load(path string) (*Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file %q: %w", path, err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file %q: %w", path, err)
	}

	return cfg, nil
}
