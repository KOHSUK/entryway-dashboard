package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Location Location `yaml:"location"`
	Weather  Weather  `yaml:"weather"`
	Display  Display  `yaml:"display"`
	Trash    Trash    `yaml:"trash"`
}

type Location struct {
	Latitude  float64 `yaml:"latitude"`
	Longitude float64 `yaml:"longitude"`
	Timezone  string  `yaml:"timezone"`
}

type Weather struct {
	CacheTTLMinutes int `yaml:"cache_ttl_minutes"`
}

type Display struct {
	RotationIntervalSeconds int `yaml:"rotation_interval_seconds"`
}

type Trash struct {
	Schedule []TrashEntry `yaml:"schedule"`
}

type TrashEntry struct {
	Weekday     int    `yaml:"weekday"`
	Type        string `yaml:"type"`
	WeekOfMonth []int  `yaml:"week_of_month"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return &cfg, nil
}

func (c *Config) validate() error {
	if c.Location.Timezone == "" {
		return fmt.Errorf("location.timezone is required")
	}
	if c.Display.RotationIntervalSeconds <= 0 {
		c.Display.RotationIntervalSeconds = 30
	}
	if c.Weather.CacheTTLMinutes <= 0 {
		c.Weather.CacheTTLMinutes = 30
	}
	return nil
}
