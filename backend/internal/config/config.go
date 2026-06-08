package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost        string
	DBPort        int
	DBUser        string
	DBPassword    string
	DBName        string
	RedisAddr     string
	JWTSecret     string
	EncryptionKey string
	ServerPort    string
	CORSOrigins   string
	SmtpHost      string
	SmtpPort      int
	SmtpUser      string
	SmtpPass      string
	SmtpFrom      string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Printf("[config] .env file not loaded: %v", err)
	}
	return &Config{
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnvInt("DB_PORT", 5432),
		DBUser:        getEnv("DB_USER", "dbsync"),
		DBPassword:    getEnv("DB_PASSWORD", "dbsync_pass"),
		DBName:        getEnv("DB_NAME", "dbsync"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		JWTSecret:     getEnv("JWT_SECRET", "change-me-in-production"),
		EncryptionKey: getEnv("ENCRYPTION_KEY", ""),
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		CORSOrigins:   getEnv("CORS_ORIGINS", "*"),
		SmtpHost:      getEnv("SMTP_HOST", ""),
		SmtpPort:      getEnvInt("SMTP_PORT", 587),
		SmtpUser:      getEnv("SMTP_USER", ""),
		SmtpPass:      getEnv("SMTP_PASS", ""),
		SmtpFrom:      getEnv("SMTP_FROM", "noreply@dbsync.local"),
	}
}

func (c *Config) DSN() string {
	if c.DBName == "" {
		return "database_sync.db"
	}
	// Add .db extension if missing and not in-memory
	if c.DBName != ":memory:" && len(c.DBName) < 3 || c.DBName[len(c.DBName)-3:] != ".db" {
		return c.DBName + ".db"
	}
	return c.DBName
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
