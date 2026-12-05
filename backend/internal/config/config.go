package config

import "os"

// Config holds server configuration loaded from environment variables with sensible defaults.
type Config struct {
	Port         string
	DBPath       string
	JWTSecret    string
	FrontendDist string
}

// Load reads runtime settings from the environment.
func Load() Config {
	return Config{
		Port:         getEnv("PORT", "8080"),
		DBPath:       getEnv("DB_PATH", "data/app.db"),
		JWTSecret:    getEnv("APP_SECRET", "tabiat-dam-olish-dev-secret-change-me"),
		FrontendDist: getEnv("FRONTEND_DIST", "../frontend/dist"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
