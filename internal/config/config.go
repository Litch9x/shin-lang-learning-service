package config

import "os"

type Config struct {
	AppPort    string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
}

func Load() *Config {
	return &Config{
		AppPort:    env("APP_PORT", "8082"),
		DBHost:     env("DB_HOST", "localhost"),
		DBPort:     env("DB_PORT", "5432"),
		DBUser:     env("DB_USER", "learning"),
		DBPassword: env("DB_PASSWORD", "learningpass"),
		DBName:     env("DB_NAME", "learning_db"),
		JWTSecret:  env("JWT_SECRET", "dev-secret-change-me"),
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
