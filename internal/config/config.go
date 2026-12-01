// Package config loads runtime configuration from environment variables.
package config

import (
	"os"
	"strconv"
)

// Config holds all runtime settings.
type Config struct {
	Host           string
	Port           int
	DBPath         string
	ChaosErrorRate float64 // percentage 0-100
	ChaosMinDelay  int     // milliseconds
	ChaosMaxDelay  int     // milliseconds
}

// Load reads configuration from the environment, falling back to defaults.
func Load() Config {
	cfg := Config{
		Host:           getenv("HOST", "localhost"),
		Port:           int(getnum("PORT", 3000)),
		DBPath:         getenv("DB_PATH", "db.sqlite"),
		ChaosErrorRate: getnum("CHAOS_ERROR_RATE", 10),
		ChaosMinDelay:  int(getnum("CHAOS_MIN_DELAY_MS", 200)),
		ChaosMaxDelay:  int(getnum("CHAOS_MAX_DELAY_MS", 2000)),
	}
	if cfg.ChaosErrorRate < 0 {
		cfg.ChaosErrorRate = 0
	}
	if cfg.ChaosErrorRate > 100 {
		cfg.ChaosErrorRate = 100
	}
	if cfg.ChaosMinDelay < 0 {
		cfg.ChaosMinDelay = 0
	}
	if cfg.ChaosMaxDelay < 0 {
		cfg.ChaosMaxDelay = 0
	}
	return cfg
}

func getenv(key, def string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return def
}

func getnum(key string, def float64) float64 {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseFloat(value, 64); err == nil {
			return parsed
		}
	}
	return def
}
