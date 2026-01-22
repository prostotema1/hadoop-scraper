package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type HTTPConfig struct {
	ListenAddr string `yaml:"listen_addr"`
}

type Target struct {
	URL    string            `yaml:"url"`
	Labels map[string]string `yaml:"labels,omitempty"`
}

type TargetsConfig struct {
	NameNodes       []Target `yaml:"namenodes"`
	DataNodes       []Target `yaml:"datanodes"`
	ResourceManager Target   `yaml:"resourcemanager"`
	NodeManagers    []Target `yaml:"nodemanagers"`
}

type LoggingConfig struct {
	Level string `yaml:"level"`
}

type Config struct {
	ClusterName    string        `yaml:"cluster_name"`
	ScrapeInterval time.Duration `yaml:"scrape_interval"`
	Timeout        time.Duration `yaml:"timeout"`
	Targets        TargetsConfig `yaml:"targets"`
	HTTP           HTTPConfig    `yaml:"http"`
	Logging        LoggingConfig `yaml:"logging"`
}

func LoadConfig(path string) (*Config, error) {
	f, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(f, &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	// set defaults
	if cfg.ScrapeInterval == 0 {
		cfg.ScrapeInterval = 15 * time.Second
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Second
	}
	if cfg.HTTP.ListenAddr == "" {
		cfg.HTTP.ListenAddr = ":9000"
	}
	if cfg.Logging.Level == "" {
		cfg.Logging.Level = "info"
	}
	return &cfg, nil
}
