// Package config reads the app's settings from environment variables.
package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	Addr          string // address the web server listens on, e.g. ":8080"
	DatabaseURL   string // PostgreSQL connection string
	SecretKey     string // random string used to anonymise visitor IDs
	AdminEmail    string // first admin account, created on first start
	AdminPassword string
	UploadDir     string // where cover images are saved
	Timezone      string // used for dates and the statistics page, e.g. "Asia/Jakarta"
	SecureCookies bool   // true when the site is served over HTTPS
	TrustProxy    bool   // true when running behind Caddy/Nginx, to read the real visitor IP
}

func Load() (Config, error) {
	c := Config{
		Addr:          env("ADDR", ":8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		SecretKey:     os.Getenv("SECRET_KEY"),
		AdminEmail:    os.Getenv("ADMIN_EMAIL"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		UploadDir:     env("UPLOAD_DIR", "./uploads"),
		Timezone:      env("TIMEZONE", "UTC"),
		SecureCookies: boolEnv("SECURE_COOKIES"),
		TrustProxy:    boolEnv("TRUST_PROXY"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is not set")
	}
	if len(c.SecretKey) < 32 {
		return c, errors.New("SECRET_KEY must be at least 32 characters (generate one with: openssl rand -hex 32)")
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func boolEnv(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}
