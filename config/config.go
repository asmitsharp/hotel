package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port         string
	GinMode      string
	CacheTTLMins int
}

func Load() *Config {
	cacheTTL := 15
	if val := os.Getenv("CACHE_TTL_MINS"); val != "" {
		if parsed, err := strconv.Atoi(val); err == nil {
			cacheTTL = parsed
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	ginMode := os.Getenv("GIN_MODE")
	if ginMode == "" {
		ginMode = "debug"
	}

	return &Config{
		Port:         port,
		GinMode:      ginMode,
		CacheTTLMins: cacheTTL,
	}
}
