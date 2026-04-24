package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Export       ExportConfig    `yaml:"export"`
	Filter       FilterConfig    `yaml:"filter"`
	Scheduler    SchedulerConfig `yaml:"scheduler"`
	Repositories []RepoConfig    `yaml:"repositories"`
}

type ExportConfig struct {
	OutputDir   string `yaml:"output_dir"`
	DateRange   string `yaml:"date_range"`   // yesterday | today | all | custom
	CustomStart string `yaml:"custom_start"` // YYYY-MM-DD
	CustomEnd   string `yaml:"custom_end"`   // YYYY-MM-DD
}

// FilterConfig: emails OR within list, names OR within list, between them AND.
// If a list is empty it is not applied.
type FilterConfig struct {
	AuthorEmails []string `yaml:"author_emails"`
	AuthorNames  []string `yaml:"author_names"`
}

type SchedulerConfig struct {
	Enabled    bool   `yaml:"enabled"`
	Cron       string `yaml:"cron"`     // standard 5-field cron
	Timezone   string `yaml:"timezone"` // IANA name, e.g. "Asia/Shanghai"
	RunOnStart bool   `yaml:"run_on_start"`
}

type RepoConfig struct {
	Name             string `yaml:"name"`
	Type             string `yaml:"type"` // "git" | "svn"
	Path             string `yaml:"path"`
	Branch           string `yaml:"branch"` // git only; empty = default branch
	Enabled          bool   `yaml:"enabled"`
	UpdateBeforeRead bool   `yaml:"update_before_read"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := validate(&cfg); err != nil {
		return nil, err
	}
	applyDefaults(&cfg)
	return &cfg, nil
}

func validate(cfg *Config) error {
	if cfg.Export.OutputDir == "" {
		return fmt.Errorf("export.output_dir is required")
	}
	for i, r := range cfg.Repositories {
		if r.Name == "" {
			return fmt.Errorf("repositories[%d].name is required", i)
		}
		if r.Type != "git" && r.Type != "svn" {
			return fmt.Errorf("repositories[%d] %q: type must be git or svn, got %q", i, r.Name, r.Type)
		}
		if r.Path == "" {
			return fmt.Errorf("repositories[%d] %q: path is required", i, r.Name)
		}
	}
	return nil
}

func applyDefaults(cfg *Config) {
	if cfg.Export.DateRange == "" {
		cfg.Export.DateRange = "yesterday"
	}
	if cfg.Scheduler.Timezone == "" {
		cfg.Scheduler.Timezone = "Local"
	}
	if cfg.Scheduler.Cron == "" {
		cfg.Scheduler.Cron = "0 9 * * *"
	}
}
