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

	if err := validateBattery(cfg.Battery); err != nil {
		return nil, err
	}

	return cfg, nil
}

func validateBattery(b BatteryConfig) error {
	if b.MaxPayloadBytes <= 0 {
		return fmt.Errorf("battery config: max_payload_bytes (%d) must be greater than 0", b.MaxPayloadBytes)
	}
	if b.MaxFutureSkew <= 0 {
		return fmt.Errorf("battery config: max_future_skew (%s) must be greater than 0", b.MaxFutureSkew)
	}
	if b.StaleAfter <= 0 {
		return fmt.Errorf("battery config: stale_after (%s) must be greater than 0", b.StaleAfter)
	}
	if b.RecordTTL <= 0 {
		return fmt.Errorf("battery config: record_ttl (%s) must be greater than 0", b.RecordTTL)
	}
	if b.SweepInterval <= 0 {
		return fmt.Errorf("battery config: sweep_interval (%s) must be greater than 0", b.SweepInterval)
	}
	if b.OwnershipCacheTTL <= 0 {
		return fmt.Errorf("battery config: ownership_cache_ttl (%s) must be greater than 0", b.OwnershipCacheTTL)
	}
	if !(b.RateLimitPerSec > 0) {
		return fmt.Errorf("battery config: rate_limit_per_sec (%g) must be greater than 0", b.RateLimitPerSec)
	}
	if b.RateLimitBurst <= 0 {
		return fmt.Errorf("battery config: rate_limit_burst (%d) must be greater than 0", b.RateLimitBurst)
	}
	if b.StaleAfter >= b.RecordTTL {
		return fmt.Errorf("battery config: stale_after (%s) must be less than record_ttl (%s)", b.StaleAfter, b.RecordTTL)
	}
	return nil
}
