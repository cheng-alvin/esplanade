package config

import (
	"strings"
	"testing"
)

func TestBatteryConfigDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Battery.MaxPayloadBytes != 1024 {
		t.Errorf("MaxPayloadBytes = %d, want 1024", cfg.Battery.MaxPayloadBytes)
	}
	if cfg.Battery.MaxFutureSkew != 5*60*1e9 { // 5m in nanoseconds
		t.Errorf("MaxFutureSkew = %v, want 5m", cfg.Battery.MaxFutureSkew)
	}
	if cfg.Battery.StaleAfter != 10*60*1e9 {
		t.Errorf("StaleAfter = %v, want 10m", cfg.Battery.StaleAfter)
	}
	if cfg.Battery.RecordTTL != 24*60*60*1e9 {
		t.Errorf("RecordTTL = %v, want 24h", cfg.Battery.RecordTTL)
	}
	if cfg.Battery.SweepInterval != 60*1e9 {
		t.Errorf("SweepInterval = %v, want 1m", cfg.Battery.SweepInterval)
	}
	if cfg.Battery.OwnershipCacheTTL != 30*1e9 {
		t.Errorf("OwnershipCacheTTL = %v, want 30s", cfg.Battery.OwnershipCacheTTL)
	}
	if cfg.Battery.RateLimitPerSec != 1 {
		t.Errorf("RateLimitPerSec = %v, want 1", cfg.Battery.RateLimitPerSec)
	}
	if cfg.Battery.RateLimitBurst != 5 {
		t.Errorf("RateLimitBurst = %d, want 5", cfg.Battery.RateLimitBurst)
	}
}

func TestBatteryConfigEnvOverrides(t *testing.T) {
	tests := []struct {
		name        string
		envVars     map[string]string
		wantErr     bool
		errContains string
		check       func(t *testing.T, cfg *Config)
	}{
		{
			name: "MaxPayloadBytes",
			envVars: map[string]string{"ESPLANADE_BATTERY_MAX_PAYLOAD_BYTES": "2048"},
			check: func(t *testing.T, cfg *Config) {
				if cfg.Battery.MaxPayloadBytes != 2048 {
					t.Errorf("MaxPayloadBytes = %d, want 2048", cfg.Battery.MaxPayloadBytes)
				}
			},
		},
		{
			name: "MaxFutureSkew",
			envVars: map[string]string{"ESPLANADE_BATTERY_MAX_FUTURE_SKEW": "10m"},
			check: func(t *testing.T, cfg *Config) {
				if cfg.Battery.MaxFutureSkew.String() != "10m0s" {
					t.Errorf("MaxFutureSkew = %v, want 10m", cfg.Battery.MaxFutureSkew)
				}
			},
		},
		{
			name: "StaleAfter",
			envVars: map[string]string{"ESPLANADE_BATTERY_STALE_AFTER": "15m"},
			check: func(t *testing.T, cfg *Config) {
				if cfg.Battery.StaleAfter.String() != "15m0s" {
					t.Errorf("StaleAfter = %v, want 15m", cfg.Battery.StaleAfter)
				}
			},
		},
		{
			name: "RecordTTL",
			envVars: map[string]string{"ESPLANADE_BATTERY_RECORD_TTL": "48h"},
			check: func(t *testing.T, cfg *Config) {
				if cfg.Battery.RecordTTL.String() != "48h0m0s" {
					t.Errorf("RecordTTL = %v, want 48h", cfg.Battery.RecordTTL)
				}
			},
		},
		{
			name: "SweepInterval",
			envVars: map[string]string{"ESPLANADE_BATTERY_SWEEP_INTERVAL": "30s"},
			check: func(t *testing.T, cfg *Config) {
				if cfg.Battery.SweepInterval.String() != "30s" {
					t.Errorf("SweepInterval = %v, want 30s", cfg.Battery.SweepInterval)
				}
			},
		},
		{
			name: "OwnershipCacheTTL",
			envVars: map[string]string{"ESPLANADE_BATTERY_OWNERSHIP_CACHE_TTL": "60s"},
			check: func(t *testing.T, cfg *Config) {
				if cfg.Battery.OwnershipCacheTTL.String() != "1m0s" {
					t.Errorf("OwnershipCacheTTL = %v, want 1m", cfg.Battery.OwnershipCacheTTL)
				}
			},
		},
		{
			name: "RateLimitPerSec",
			envVars: map[string]string{"ESPLANADE_BATTERY_RATE_LIMIT_PER_SEC": "2.5"},
			check: func(t *testing.T, cfg *Config) {
				if cfg.Battery.RateLimitPerSec != 2.5 {
					t.Errorf("RateLimitPerSec = %v, want 2.5", cfg.Battery.RateLimitPerSec)
				}
			},
		},
		{
			name: "RateLimitBurst",
			envVars: map[string]string{"ESPLANADE_BATTERY_RATE_LIMIT_BURST": "10"},
			check: func(t *testing.T, cfg *Config) {
				if cfg.Battery.RateLimitBurst != 10 {
					t.Errorf("RateLimitBurst = %d, want 10", cfg.Battery.RateLimitBurst)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}
			cfg, err := Load()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.check != nil {
				tt.check(t, cfg)
			}
		})
	}
}

func TestBatteryConfigInvalidValue(t *testing.T) {
	t.Setenv("ESPLANADE_BATTERY_MAX_PAYLOAD_BYTES", "banana")
	_, err := Load()
	if err == nil {
		t.Fatal("expected error for invalid value")
	}
	if !strings.Contains(err.Error(), "ESPLANADE_BATTERY_MAX_PAYLOAD_BYTES") {
		t.Errorf("error %v should mention env var name", err)
	}
}

func TestBatteryConfigNonPositive(t *testing.T) {
	tests := []struct {
		name    string
		envVars map[string]string
	}{
		{"MaxPayloadBytes", map[string]string{"ESPLANADE_BATTERY_MAX_PAYLOAD_BYTES": "0"}},
		{"RateLimitPerSec", map[string]string{"ESPLANADE_BATTERY_RATE_LIMIT_PER_SEC": "0"}},
		{"RateLimitBurst", map[string]string{"ESPLANADE_BATTERY_RATE_LIMIT_BURST": "0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}
			_, err := Load()
			if err == nil {
				t.Fatal("expected error for non-positive value")
			}
		})
	}
}

func TestBatteryConfigStaleAfterVsRecordTTL(t *testing.T) {
	t.Setenv("ESPLANADE_BATTERY_STALE_AFTER", "48h")
	t.Setenv("ESPLANADE_BATTERY_RECORD_TTL", "24h")
	_, err := Load()
	if err == nil {
		t.Fatal("expected error for stale_after >= record_ttl")
	}
	if !strings.Contains(err.Error(), "ESPLANADE_BATTERY_STALE_AFTER") {
		t.Errorf("error %v should mention stale_after", err)
	}
}