package config

import (
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
	"gopkg.in/yaml.v3"
)

func Load() (*Config, error) {
	cfg := defaults()

	if data, err := os.ReadFile("config.yaml"); err == nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parsing config.yaml: %w", err)
		}
	}

	// Environment variables (prefixed with ESPLANADE_) override the
	// values prescribed above by the unmarshalled YAML data.
	if err := env.ParseWithOptions(cfg, env.Options{
		Prefix: "ESPLANADE_",
	}); err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}

	return cfg, nil
}
