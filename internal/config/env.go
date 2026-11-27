package config

import (
	"os"
	"strings"
)

// IsDevelopment reports whether APP_ENV is development.
func IsDevelopment() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "development")
}

// DBPath returns the SQLite file path.
func DBPath() string {
	if p := strings.TrimSpace(os.Getenv("DB_PATH")); p != "" {
		return p
	}
	return "./data/books.db"
}

// JWTSecret returns the signing secret (dev default only in development).
func JWTSecret() string {
	if s := strings.TrimSpace(os.Getenv("JWT_SECRET")); s != "" {
		return s
	}
	if IsDevelopment() {
		return "dev-jwt-secret-change-me"
	}
	return ""
}